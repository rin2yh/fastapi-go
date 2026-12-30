//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p5"
	"unsafe"
)

func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jr, xM, b, xN, xO, e1, xP, aI, js, jt, xQ, e, xR, b5, xS, xT int32
	var xU, xV, xW, ju, xX, jv, xY, xZ, jw, x0, x1, bN, x2, x3, x4, x5 int32
	var x6, b6, x7, x8, x9, d, jx, ya, jy, yb, jz, b7, jA, jB, yc, yd int32
	var e2, ye, aJ, jC, jD, yf, f, yg, b8, yh, yi, yj, yk, yl, jE, ym int32
	var jF, yn, yo, jG, yp, yq, bO, yr, b9, ys, yt, yu, yv, jH, jI, yw int32
	var e3, ca, jJ, jK, yx, yy, aK, jL, jM, jN, e4, jO, jP, yz, e5, e6 int32
	var yA, cb, yB, yC, yD, yE, jQ, jR, yF, e7, cc, jS, jT, yG, yH, aL int32
	var jU, jV, yI, jW, e8, jX, jY, yJ, e9, fa, yK, cd, yL, yM, yN, yO int32
	var jZ, j0, yP, fb, ce, j1, j2, yQ, yR, j3, cf, yS, yT, yU, yV, j4 int32
	var fc, j5, j6, yW, fd, fe, j7, yX, cg, yY, j8, yZ, j9, y0, y1, bP int32
	var ch, ka, kb, y2, y3, kc, kd, ke, ci, cj, y4, y5, kf, U, kg, kh int32
	var ki, kj, ff, kk, y6, kl, y7, ck, fg, km, y8, y9, kn, ko, kp, za int32
	var V, zb, fh, zc, fi, aM, zd, aN, fj, kq, cl, kr, ze, aO, ks, kt int32
	var fk, ku, kv, zf, fl, zg, kw, kx, fm, zh, zi, zj, ky, cm, kz, kA int32
	var kB, zk, zl, zm, zn, zo, s, cn, zp, zq, kC, fn, zr, zs, zt, kD int32
	var fo, kE, kF, zu, fp, zv, zw, co, kG, kH, zx, zy, zz, kI, fq, kJ int32
	var kK, zA, fr, zB, zC, cp, kL, kM, kN, kO, zD, zE, zF, zG, zH, zI int32
	var zJ, t, bQ, zK, zL, kP, cq, zM, zN, zO, kQ, fs, kR, kS, zP, ft int32
	var zQ, zR, cr, kT, kU, zS, zT, zU, kV, fu, kW, kX, zV, fv, zW, zX int32
	var cs, kY, kZ, zY, zZ, z0, k0, fw, k1, k2, z1, fx, z2, z3, ct, k3 int32
	var k4, k5, k6, k7, z4, z5, z6, z7, z8, z9, Aa, Ab, Ac, i, aP, Ad int32
	var Ae, k8, fy, Af, Ag, Ah, k9, fz, la, lb, Ai, fA, bR, cu, Aj, cv int32
	var Ak, lc, Al, ld, Am, le, An, lf, Ao, Ap, u, cw, lg, lh, Aq, Ar int32
	var As, li, fB, lj, lk, At, fC, Au, Av, cx, ll, lm, ln, lo, Aw, Ax int32
	var Ay, Az, AA, AB, AC, v, lp, bS, AD, AE, lq, fD, AF, AG, AH, lr int32
	var fE, ls, lt, AI, fF, AJ, AK, cy, lu, lv, AL, AM, AN, lw, fG, lx int32
	var ly, AO, fH, AP, AQ, cz, lz, lA, lB, lC, AR, AS, AT, AU, AV, AW int32
	var AX, w, bT, AY, AZ, lD, cA, A0, A1, A2, lE, fI, lF, lG, A3, fJ int32
	var A4, A5, cB, lH, lI, A6, A7, A8, lJ, fK, lK, lL, A9, fL, Ba, Bb int32
	var cC, lM, lN, Bc, Bd, Be, lO, fM, lP, lQ, Bf, fN, Bg, Bh, cD, lR int32
	var lS, lT, lU, lV, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, j, aQ, Br int32
	var Bs, lW, Bt, Bu, lX, lY, lZ, cE, cF, Bv, Bw, l4, W, l5, l6, l7 int32
	var l8, fO, l9, Bx, ma, By, cG, fP, mb, Bz, BA, mc, md, me, BB, X int32
	var BC, fQ, BD, fR, aR, BE, aS, fS, mf, cH, mg, BF, aT, mh, mi, fT int32
	var mj, mk, BG, fU, BH, ml, mm, fV, BI, BJ, BK, mn, cI, mo, mp, BL int32
	var BM, mq, mr, ms, cJ, cK, BN, BO, mt, Y, mu, mv, mw, mx, fW, my int32
	var BP, mz, BQ, cL, fX, mA, BR, BS, mB, mC, mD, BT, Z, BU, fY, BV int32
	var fZ, aU, BW, aV, f0, mE, cM, mF, BX, aW, mG, mH, f1, mI, mJ, BY int32
	var f2, BZ, mK, mL, f3, B0, B1, B2, mM, cN, mN, mO, B3, B4, B5, mP int32
	var bU, mQ, mR, mS, B6, B7, x, mT, f4, f5, mU, mV, mW, mX, mY, B8 int32
	var B9, mZ, k, Ca, Cb, m0, Cc, Cd, m1, m2, m3, cO, cP, Ce, Cf, m4 int32
	var aa, m5, m6, m7, m8, f6, m9, Cg, na, Ch, cQ, f7, nb, Ci, Cj, nc int32
	var nd, ne, Ck, ab, Cl, f8, Cm, f9, aX, Cn, aY, ga, nf, cR, ng, Co int32
	var aZ, nh, ni, gb, nj, nk, Cp, gc, Cq, nl, nm, gd, Cr, Cs, Ct, nn int32
	var cS, no, np, Cu, Cv, Cw, nq, bV, nr, ns, nt, Cx, Cy, y, nu, ge int32
	var gf, nv, nw, nx, ny, nz, Cz, CA, nA, z, CB, CC, nB, cT, CD, CE int32
	var CF, CG, nC, gg, nD, nE, CH, gh, CI, CJ, cU, nF, nG, CK, CL, nH int32
	var nI, nJ, cV, cW, CM, CN, nK, ac, nL, nM, nN, nO, gi, nP, CO, nQ int32
	var CP, cX, gj, nR, CQ, CR, nS, nT, nU, CS, ad, CT, gk, CU, gl, a0 int32
	var CV, a1, gm, nV, cY, nW, CW, a2, nX, nY, gn, nZ, n0, CX, gp, CY int32
	var n1, n2, gq, CZ, C0, C1, n3, cZ, n4, n5, n6, C2, C3, C4, C5, C6 int32
	var A, c0, C7, C8, n7, c1, C9, Da, Db, Dc, n8, gr, n9, oa, Dd, gs int32
	var De, Df, c2, ob, oc, Dg, Dh, od, oe, of, c3, c4, Di, Dj, og, ae int32
	var oh, oi, oj, ok, gt, ol, Dk, om, Dl, c5, gu, on, Dm, Dn, oo, op int32
	var oq, Do, af, Dp, gv, Dq, gw, a3, Dr, a4, gx, or, c6, os, Ds, a5 int32
	var ot, ou, gy, ov, ow, Dt, gz, Du, ox, oy, gA, Dv, Dw, Dx, oz, c7 int32
	var oA, oB, oC, Dy, Dz, DA, DB, DC, B, c8, DD, DE, oD, bW, DF, DG int32
	var DH, DI, oE, gB, oF, oG, DJ, gC, DK, DL, c9, oH, oI, DM, DN, a6 int32
	var oJ, oK, oL, gD, oM, oN, DO, gE, DP, DQ, da, oO, oP, DR, DS, oQ int32
	var oR, oS, db, dc, DT, DU, oT, ag, oU, oV, oW, oX, gF, oY, DV, oZ int32
	var DW, dd, gG, o0, DX, DY, o1, o2, o3, DZ, ah, D0, gH, D1, gI, a7 int32
	var D2, a8, gJ, o4, de, o5, D3, a9, o6, o7, gK, o8, o9, D4, gL, D5 int32
	var pa, pb, gM, D6, D7, D8, pc, df, pd, pe, pf, D9, Ea, Eb, Ec, Ed int32
	var Ee, l, dg, Ef, Eg, pg, dh, Eh, Ei, Ej, Ek, ph, gN, pi, pj, El int32
	var gO, Em, En, di, pk, pl, Eo, Ep, pm, pn, po, dj, dk, Eq, Er, pp int32
	var ai, pq, pr, ps, pt, gP, pu, Es, pv, Et, dl, gQ, pw, Eu, Ev, px int32
	var py, pz, Ew, aj, Ex, gR, Ey, gS, ba, Ez, bb, gT, pA, dm, pB, EA int32
	var bc, pC, pD, gU, pE, pF, EB, gV, EC, pG, pH, gW, ED, EE, EF, pI int32
	var dn, pJ, pK, pL, EG, EH, EI, EJ, EK, C, do, EL, EM, pM, pN, EN int32
	var EO, EP, EQ, pO, gX, pP, pQ, ER, gY, ES, ET, dp, pR, pS, pT, EU int32
	var EV, EW, EX, EY, Q, dq, EZ, E0, pU, E1, E2, bd, pV, pW, pX, gZ int32
	var pY, pZ, E3, g0, E4, E5, dr, p0, p1, E6, E7, E8, E9, p2, bX, p3 int32
	var p4, p5, Fa, Fb, D, p6, g1, g2, p7, p8, p9, qa, qb, Fc, Fd, qc int32
	var E, Fe, Ff, qd, qe, Fg, Fh, Fi, Fj, qf, g3, qg, qh, Fk, g4, Fl int32
	var Fm, ds, qi, qj, qk, Fn, Fo, Fp, Fq, Fr, R, dt, Fs, Ft, ql, be int32
	var Fu, Fv, Fw, Fx, qm, g5, qn, qo, Fy, g6, Fz, FA, du, qp, qq, FB int32
	var FC, qr, qs, qt, dv, dw, FD, FE, qu, ak, qv, qw, qx, qy, g7, qz int32
	var FF, qA, FG, dx, g8, qB, FH, FI, qC, qD, qE, FJ, al, FK, g9, FL int32
	var ha, bf, FM, bg, hb, qF, dy, qG, FN, bh, qH, qI, hc, qJ, qK, FO int32
	var hd, FP, qL, qM, he, FQ, FR, FS, qN, dz, qO, qP, FT, FU, qQ, qR int32
	var qS, dA, dB, FV, FW, qT, am, qU, qV, qW, qX, hf, qY, FX, qZ, FY int32
	var dC, hg, q0, FZ, F0, q1, q2, q3, F1, an, F2, hh, F3, hi, bi, F4 int32
	var bj, hj, q4, dD, q5, F5, bk, q6, q7, hk, q8, q9, F6, hl, F7, ra int32
	var rb, hm, F8, F9, Ga, rc, dE, rd, re, rf, Gb, Gc, Gd, Ge, Gf, n int32
	var dF, Gg, Gh, rg, bl, Gi, Gj, Gk, Gl, rh, hn, ri, rj, Gm, ho, Gn int32
	var Go, dG, rk, rl, Gp, Gq, rm, rn, ro, dH, dI, Gr, Gs, rp, ao, rq int32
	var rr, rs, rt, hp, ru, Gt, rv, Gu, dJ, hq, rw, Gv, Gw, rx, ry, rz int32
	var Gx, ap, Gy, hr, Gz, hs, bm, GA, bn, ht, rA, dK, rB, GB, bo, rC int32
	var rD, hu, rE, rF, GC, hv, GD, rG, rH, hw, GE, GF, GG, rI, dL, rJ int32
	var rK, GH, GI, rL, rM, rN, dM, dN, GJ, GK, rO, aq, rP, rQ, rR, rS int32
	var hx, rT, GL, rU, GM, dO, hy, rV, GN, GO, rW, rX, rY, GP, ar, GQ int32
	var hz, GR, hA, bp, GS, bq, hB, rZ, dP, r0, GT, br, r1, r2, hC, r3 int32
	var r4, GU, hD, GV, r5, r6, hE, GW, GX, GY, r7, dQ, r8, r9, sa, GZ int32
	var G1, G2, G3, G4, o, dR, G5, G6, sb, dS, G7, G8, G9, sc, hF, sd int32
	var se, Ha, hG, Hb, Hc, dT, sf, sg, Hd, He, Hf, sh, hH, si, sj, Hg int32
	var hI, hJ, Hh, dU, Hi, Hj, Hk, Hl, sk, sl, Hm, hK, dV, sm, sn, Hn int32
	var Ho, bs, so, sp, sq, hL, sr, ss, Hp, hM, Hq, Hr, dW, st, su, sv int32
	var Hs, Ht, Hu, Hv, Hw, Hx, Hy, p, dX, Hz, HA, sw, bY, HB, HC, HD int32
	var sx, hN, sy, sz, HE, hO, HF, HG, dY, sA, sB, HH, HI, HJ, sC, hP int32
	var sD, sE, HK, hQ, S, HL, sF, sG, sH, sI, dZ, sJ, sK, HM, HN, HO int32
	var sL, hR, sM, sN, HP, hS, hT, HQ, d0, HR, HS, HT, HU, sO, sP, HV int32
	var hU, d1, sQ, sR, HW, HX, bt, sS, sT, sU, hV, sV, sW, HY, hW, HZ int32
	var H0, d2, sX, sY, sZ, H1, H2, H3, H4, H5, H6, H7, H8, H9, g, bZ int32
	var s0, Ia, Ib, s1, Ic, Id, s2, s3, s4, d3, d4, Ie, If, s5, as, s6 int32
	var s7, s8, s9, hX, ta, Ig, tb, Ih, d5, hY, tc, Ii, Ij, td, te, tf int32
	var Ik, at, Il, hZ, Im, h0, bu, In, bv, h1, tg, d6, th, Io, bw, ti int32
	var tj, h2, tk, tl, Ip, h3, Iq, tm, tn, h4, Ir, Is, It, to, d7, tp int32
	var tq, Iu, Iv, Iw, tr, b0, ts, tt, tu, Ix, Iy, F, tv, h5, h6, tw int32
	var tx, ty, tz, tA, Iz, IA, tB, G, tC, IB, IC, tD, ID, IE, tE, tF int32
	var tG, d8, d9, IF, IG, tH, au, tI, tJ, tK, tL, h7, tM, IH, tN, II int32
	var ea, h8, tO, IJ, IK, tP, tQ, tR, IL, av, IM, h9, IN, ia, bx, IO int32
	var by, ib, tS, eb, tT, IP, bz, tU, tV, ic, tW, tX, IQ, id, IR, tY int32
	var tZ, ie, IS, IT, IU, t0, ec, t1, t2, IV, IW, IX, t3, b1, t4, t5 int32
	var t6, IY, IZ, H, t7, ig, ih, t8, t9, ua, ub, uc, I0, I1, ud, I int32
	var I2, I3, ue, ii, I4, I5, I6, I7, uf, ij, ug, uh, I8, ik, T, I9 int32
	var ui, uj, uk, ul, ed, um, un, Ja, Jb, bA, uo, up, uq, il, ur, us int32
	var Jc, im, bB, in, ut, Jd, uu, Je, uv, ee, ef, uw, ux, Jf, Jg, Jh int32
	var Ji, Jj, Jk, J, eg, uy, Jl, Jm, uz, eh, Jn, Jo, Jp, uA, io, uB int32
	var uC, Jq, ip, Jr, Js, ei, uD, uE, Jt, Ju, Jv, uF, iq, uG, uH, Jw int32
	var ir, aw, is, Jx, Jy, Jz, uI, JA, uJ, ej, ek, uK, uL, JB, JC, JD int32
	var uM, it, uN, uO, JE, iu, el, iv, JF, em, JG, uP, JH, uQ, JI, uR int32
	var JJ, JK, ax, en, uS, uT, uU, uV, uW, JL, JM, JN, JO, JP, JQ, JR int32
	var JS, JT, q, bC, uX, JU, JV, uY, eo, JW, JX, JY, uZ, iw, u0, u1 int32
	var JZ, ix, J0, J1, ep, u2, u3, J2, J3, J4, u4, iy, u5, u6, J5, iz int32
	var J6, J7, eq, u7, u8, J8, J9, Ka, u9, iA, va, vb, Kb, iB, er, iC int32
	var Kc, es, Kd, vc, Ke, vd, Kf, ve, Kg, Kh, ay, et, vf, vg, vh, vi int32
	var vj, Ki, Kj, Kk, Kl, Km, Kn, Ko, Kp, Kq, r, vk, bD, vl, Kr, Ks int32
	var vm, iD, Kt, Ku, Kv, vn, iE, vo, vp, Kw, iF, Kx, Ky, eu, vq, vr int32
	var Kz, KA, KB, vs, iG, vt, vu, KC, iH, ev, iI, KD, ew, KE, vv, KF int32
	var vw, KG, vx, KH, KI, az, ex, vy, vz, vA, vB, KJ, KK, KL, KM, KN int32
	var KO, KP, K, b2, vC, KQ, KR, vD, iJ, KS, KT, KU, vE, iK, vF, vG int32
	var KV, iL, aA, iM, KW, KX, KY, vH, KZ, vI, ey, ez, vJ, vK, K0, K1 int32
	var K2, vL, iN, vM, vN, K3, iO, eA, iP, K4, eB, K5, vO, K6, vP, K7 int32
	var vQ, K8, K9, aB, eC, vR, vS, vT, vU, La, Lb, Lc, Ld, Le, Lf, Lg int32
	var L, b3, vV, Lh, Li, vW, eD, Lj, Lk, vX, vY, vZ, eE, eF, Ll, Lm int32
	var v0, aC, v1, v2, v3, v4, iQ, v5, Ln, v6, Lo, eG, iR, v7, Lp, Lq int32
	var v8, v9, wa, Lr, aD, Ls, iS, Lt, iT, bE, Lu, bF, iU, wb, eH, wc int32
	var Lv, bG, wd, we, iV, wf, wg, Lw, iW, Lx, wh, wi, iX, Ly, Lz, LA int32
	var wj, eI, wk, wl, LB, LC, LD, LE, wm, iY, wn, wo, LF, iZ, eJ, i0 int32
	var LG, eK, LH, wp, LI, wq, LJ, wr, LK, LL, aE, eL, ws, wt, wu, LM int32
	var LN, LO, LP, LQ, N, eM, wv, LR, LS, ww, eN, LT, LU, wx, wy, wz int32
	var eO, eP, LV, LW, wA, aF, wB, wC, wD, wE, i1, wF, LX, wG, LY, eQ int32
	var i2, wH, LZ, L0, wI, wJ, wK, L3, aG, L4, i3, L5, i4, bH, L6, bI int32
	var i5, eR, wL, wM, L7, bJ, wN, wO, i6, wP, wQ, Ma, i7, Mb, wR, wS int32
	var i8, Mc, Md, Me, wT, eS, wU, wV, Mf, Mg, Mh, Mi, wW, i9, wX, wY int32
	var Mj, ja, eT, jb, Mk, eU, Ml, wZ, Mm, w0, Mn, w1, Mo, Mp, aH, eV int32
	var w2, w3, w4, Mq, Mr, Ms, Mt, Mu, O, w5, eW, w6, Mv, Mw, w7, jc int32
	var Mx, My, bK, w8, w9, xa, jd, xb, xc, Mz, je, MA, MB, eX, xd, xe int32
	var MC, MD, bL, xf, xg, xh, jf, xi, xj, ME, jg, MF, MG, eY, xk, xl int32
	var MH, MI, bM, xm, xn, xo, jh, xp, xq, MJ, ji, MK, ML, eZ, xr, xs int32
	var MM, MN, MO, MP, MQ, MR, xt, b4, xu, xv, xw, MS, MT, P, xx, jj int32
	var jk, xy, xz, xA, xB, xC, MU, MV, xD, h, MW, MX, e0, xE, jl, xF int32
	var xG, MY, xH, MZ, jm, M0, jn, M1, jo, M2, xI, M3, jp, M4, xJ, M5 int32
	var xK, M6, jq, M7, xL, M8, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xW, x0, x5, yl, yp, yv, yE, yO, y1, za, zb, zc, zd, Ap, BB, BC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BD, BE, BT, BU, BV, BW, Ck, Cl, Cm, Cn, CS, CT, CU, CV, Do, Dp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dq, Dr, DZ, D0, D1, D2, Ew, Ex, Ey, Ez, FJ, FK, FL, FM, F1, F2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = F3, F4, Gx, Gy, Gz, GA, GP, GQ, GR, GS, Hl, HU, Ik, Il, Im, In
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = IL, IM, IN, IO, JK, Kh, KI, K9, Lr, Ls, Lt, Lu, LL, L3, L4, L5
	_, _, _ = L6, Mp, MX
	jr = 0
	xM = m.G0
	b = xM - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jr
	if l1 != 20198636 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = jr
b:
	m.G0 = b + 304
	return c
dm:
	xN = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	xO = Fn2158(m, l1, xN, b+300)
	a = m.M
	if !(0 <= xO) {
		c = -1
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if e1 == 0 {
		xP = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, xP, 16860062)
		a = m.M
		c = -1
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	js = *(*int32)(unsafe.Add(a, uint32(aI+788)))
	if uint32(js) <= uint32(b) {
		bN = e1
		goto bj
	}
	if uint32(b) < uint32(js+-16384) {
		bN = e1
		goto bj
	}
	jt = 16931392
	xQ = m.G0
	e = xQ - 112
	m.G0 = e
	xR = *(*int32)(unsafe.Add(a, uint32(aI+792)))
	if uint32(e) < uint32(xR) {
		goto dn
	}
	b5 = aI + 44
	xS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if xS != 0 {
		jv = 0
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = 1
	xT = *(*int32)(unsafe.Add(a, uint32(aI+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = jt
	xU = base.I32_div_s(xT-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = xU
	xV = *(*int32)(unsafe.Add(a, _consts[2]))
	xW = Fn4108(m, aI, xV, 16857192, e+16)
	a = m.M
	ju = -1
	xX = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = xX + ju
	jv = ju
do:
	m.G0 = e + 112
	if jv != 0 {
		goto a
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bN = x1
bj:
	x2 = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(x2+87))))
	if x3&1 != 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	x4 = *(*int32)(unsafe.Add(a, _consts[3]))
	x5 = Fn4103(m, x4, 16983642, b)
	a = m.M
a:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if e0 != 0 {
		goto dq
	}
	c = -1
	goto b
bk:
	M8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, M8, xL)
	a = m.M
	c = fn
	goto b
O:
	M7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, M7, jq)
	a = m.M
	c = cq
	goto b
bl:
	M6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, M6, xK)
	a = m.M
	c = fy
	goto b
bm:
	M5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, M5, xJ)
	a = m.M
	c = fD
	goto b
P:
	M4 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, M4, jp)
	a = m.M
	c = cA
	goto b
bn:
	M3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, M3, xI)
	a = m.M
	c = dS
	goto b
Q:
	M2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, M2, jo)
	a = m.M
	c = bY
	goto b
R:
	M1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, M1, jn)
	a = m.M
	c = eh
	goto b
S:
	M0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, M0, jm)
	a = m.M
	c = eo
	goto b
bo:
	MZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, MZ, xH)
	a = m.M
	c = iD
	goto b
bp:
	MY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, MY, xG)
	a = m.M
	c = iJ
	goto b
dn:
	xY = *(*int32)(unsafe.Add(a, uint32(aI+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = jt
	xZ = base.I32_div_s(xY-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = xZ
	jw = e + 32
	x0 = Fn12657(m, jw, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, jw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	x6 = m.G0
	b6 = x6 - 16
	m.G0 = b6
	x7 = Fn1653(m, bN, b6+12)
	a = m.M
	x8 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if x8 == 0 {
		d = x7
		goto dr
	}
	x9 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, x9, 16791302)
	a = m.M
	d = -1
dr:
	m.G0 = b6 + 16
	if d != -1 {
		goto ds
	}
	jx = 0
	ya = *(*int32)(unsafe.Add(a, _consts[1]))
	jy = *(*int32)(unsafe.Add(a, uint32(ya+88)))
	if jy == jx {
		jz = jx
		goto dt
	}
	yb = *(*int32)(unsafe.Add(a, uint32(jy+4)))
	jz = yb
dt:
	if jz != 0 {
		goto a
	}
ds:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if b7 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	jA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jA {
		goto T
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jB
	if jB != 0 {
		goto T
	}
	Fn2144(m, b7)
	a = m.M
T:
	yc = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	yd = Fn2158(m, l1, yc, b+300)
	a = m.M
	if !(0 <= yd) {
		c = -1
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if e2 == 0 {
		ye = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, ye, 16860016)
		a = m.M
		c = -1
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	jC = *(*int32)(unsafe.Add(a, uint32(aJ+788)))
	if uint32(jC) <= uint32(b) {
		bO = e2
		goto bq
	}
	if uint32(b) < uint32(jC+-16384) {
		bO = e2
		goto bq
	}
	jD = 16931392
	yf = m.G0
	f = yf - 112
	m.G0 = f
	yg = *(*int32)(unsafe.Add(a, uint32(aJ+792)))
	if uint32(f) < uint32(yg) {
		goto du
	}
	b8 = aJ + 44
	yh = *(*int32)(unsafe.Add(a, uint32(b8)))
	if yh != 0 {
		jF = 0
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = 1
	yi = *(*int32)(unsafe.Add(a, uint32(aJ+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = jD
	yj = base.I32_div_s(yi-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = yj
	yk = *(*int32)(unsafe.Add(a, _consts[2]))
	yl = Fn4108(m, aJ, yk, 16857192, f+16)
	a = m.M
	jE = -1
	ym = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ym + jE
	jF = jE
dv:
	m.G0 = f + 112
	if jF != 0 {
		goto a
	}
	yq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bO = yq
bq:
	yr = m.G0
	b9 = yr - 16
	m.G0 = b9
	ys = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(ys+87))))
	if yt&1 != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = bO
	yu = *(*int32)(unsafe.Add(a, _consts[3]))
	yv = Fn4103(m, yu, 16983642, b9)
	a = m.M
	e3 = -1
br:
	m.G0 = b9 + 16
	if e3 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ca == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jJ {
		goto U
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jK
	if jK != 0 {
		goto U
	}
	Fn2144(m, ca)
	a = m.M
U:
	yx = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	yy = Fn2158(m, l1, yx, b+300)
	a = m.M
	if 0 <= yy {
		goto dx
	}
	c = -1
	goto b
du:
	yn = *(*int32)(unsafe.Add(a, uint32(aJ+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jD
	yo = base.I32_div_s(yn-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = yo
	jG = f + 32
	yp = Fn12657(m, jG, 80, 16857148, f)
	a = m.M
	Fn4734(m, 16893317, jG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	jH = -1
	jI = Fn1655(m, bO)
	a = m.M
	if jI != jH {
		goto dy
	}
	yw = Fn4117(m)
	a = m.M
	if yw != 0 {
		e3 = jH
		goto br
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(b+296))) = jI
	e3 = 0
	goto br
dx:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if aK == 0 {
		goto dz
	}
	if aK != 20198636 {
		goto dA
	}
dz:
	if aK == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jL {
		goto V
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jM
	if jM != 0 {
		goto V
	}
	Fn2144(m, aK)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
j:
	yG = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	yH = Fn2158(m, l1, yG, b+300)
	a = m.M
	if 0 <= yH {
		goto dB
	}
	c = -1
	goto b
dA:
	jN = 0
	e4 = m.G0
	jO = *(*int32)(unsafe.Add(a, _consts[1]))
	jP = *(*int32)(unsafe.Add(a, uint32(jO+788)))
	if uint32(jP) <= uint32(e4) {
		e5 = jN
		goto bs
	}
	if uint32(e4) < uint32(jP+-16384) {
		e5 = jN
		goto bs
	}
	yz = Fn3723(m, jO, 16931392)
	a = m.M
	e5 = base.B2i32(yz != 0)
bs:
	m.G0 = e4
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	yA = m.G0
	cb = yA - 16
	m.G0 = cb
	yB = *(*int32)(unsafe.Add(a, uint32(e6+4)))
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(yB+87))))
	if yC&1 != 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = e6
	yD = *(*int32)(unsafe.Add(a, _consts[3]))
	yE = Fn4103(m, yD, 16983642, cb)
	a = m.M
	e7 = -1
bt:
	m.G0 = cb + 16
	if e7 != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cc == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jS {
		goto j
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jT
	if jT != 0 {
		goto j
	}
	Fn2144(m, cc)
	a = m.M
	goto j
dC:
	jQ = -1
	jR = Fn1655(m, e6)
	a = m.M
	if jR != jQ {
		goto dD
	}
	yF = Fn4117(m)
	a = m.M
	if yF != 0 {
		e7 = jQ
		goto bt
	}
dD:
	*(*int32)(unsafe.Add(a, uint32(b+292))) = jR
	e7 = 0
	goto bt
dB:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if aL == 0 {
		goto dE
	}
	if aL != 20198636 {
		goto dF
	}
dE:
	if aL == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jU {
		goto W
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jV
	if jV != 0 {
		goto W
	}
	Fn2144(m, aL)
	a = m.M
W:
	yI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = yI
k:
	yQ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	yR = *(*int32)(unsafe.Add(a, _consts[1]))
	j3 = Fn586(m, yR, l1, yQ)
	a = m.M
	switch j3 + 1 {
	case 0:
		c = j3
		goto b
	case 1:
		goto dG
	default:
	}
	cf = -1
	yS = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	yT = Fn2158(m, l1, yS, b+300)
	a = m.M
	if yT < 0 {
		c = cf
		goto b
	}
	yU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if yU != 0 {
		goto dH
	}
	yV = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, yV, 16875302)
	a = m.M
	c = cf
	goto b
dF:
	jW = 0
	e8 = m.G0
	jX = *(*int32)(unsafe.Add(a, _consts[1]))
	jY = *(*int32)(unsafe.Add(a, uint32(jX+788)))
	if uint32(jY) <= uint32(e8) {
		e9 = jW
		goto bu
	}
	if uint32(e8) < uint32(jY+-16384) {
		e9 = jW
		goto bu
	}
	yJ = Fn3723(m, jX, 16931392)
	a = m.M
	e9 = base.B2i32(yJ != 0)
bu:
	m.G0 = e8
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+300))
	yK = m.G0
	cd = yK - 16
	m.G0 = cd
	yL = *(*int32)(unsafe.Add(a, uint32(fa+4)))
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(yL+87))))
	if yM&1 != 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fa
	yN = *(*int32)(unsafe.Add(a, _consts[3]))
	yO = Fn4103(m, yN, 16983642, cd)
	a = m.M
	fb = -1
bv:
	m.G0 = cd + 16
	if fb != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ce == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < j1 {
		goto k
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = j2
	if j2 != 0 {
		goto k
	}
	Fn2144(m, ce)
	a = m.M
	goto k
dI:
	jZ = -1
	j0 = Fn1655(m, fa)
	a = m.M
	if j0 != jZ {
		goto dJ
	}
	yP = Fn4117(m)
	a = m.M
	if yP != 0 {
		fb = jZ
		goto bv
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(b+288))) = j0
	fb = 0
	goto bv
dG:
	zp = *(*int32)(unsafe.Add(a, uint32(l0+388)))
	zq = *(*int32)(unsafe.Add(a, _consts[1]))
	kC = Fn586(m, zq, l1, zp)
	a = m.M
	switch kC + 1 {
	case 0:
		c = kC
		goto b
	case 1:
		goto dK
	default:
	}
	fn = -1
	zr = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	zs = Fn2158(m, l1, zr, b+300)
	a = m.M
	if zs < 0 {
		c = fn
		goto b
	}
	zt = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if zt != 0 {
		goto dL
	}
	xL = 16860185
	goto bk
dH:
	j4 = 0
	fc = m.G0
	j5 = *(*int32)(unsafe.Add(a, _consts[1]))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5+788)))
	if uint32(j6) <= uint32(fc) {
		fd = j4
		goto bw
	}
	if uint32(fc) < uint32(j6+-16384) {
		fd = j4
		goto bw
	}
	yW = Fn3723(m, j5, 16931996)
	a = m.M
	fd = base.B2i32(yW != 0)
bw:
	m.G0 = fc
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+300))
	j7 = b + 284
	yX = m.G0
	cg = yX - 16
	m.G0 = cg
	yY = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	j8 = Fn585(m, fe, yY)
	a = m.M
	switch j8 + 1 {
	case 0:
		bP = j8
		goto l
	case 1:
		goto dM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j7))) = 1
	bP = 0
l:
	m.G0 = cg + 16
	if bP != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ch == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ka {
		goto X
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kb
	if kb != 0 {
		goto X
	}
	Fn2144(m, ch)
	a = m.M
X:
	y2 = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	y3 = Fn2158(m, l1, y2, b+300)
	a = m.M
	if y3 < 0 {
		c = cf
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if kc != 0 {
		fg = kc
		goto dN
	}
	kd = 0
	ke = 0
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[6])))
	if cj == ke {
		goto dO
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[6]))) = y4
	y5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[7]))) = y5 + -1
	Fn2197(m, cj)
	a = m.M
	U = cj
dP:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = 0
	kg = *(*int32)(unsafe.Add(a, _consts[5]))
	kh = *(*int32)(unsafe.Add(a, uint32(kg+3836)))
	ki = kh + 4
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	ff = U + -8
	*(*int32)(unsafe.Add(a, uint32(kj))) = ff
	kk = U + -4
	y6 = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = kj | y6&3
	*(*int32)(unsafe.Add(a, uint32(U+16))) = kd
	*(*int32)(unsafe.Add(a, uint32(U+8))) = kd
	kl = kg + 3824
	y7 = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = y7 + 1
	*(*int32)(unsafe.Add(a, uint32(ff))) = kh
	*(*int32)(unsafe.Add(a, uint32(ki))) = ff
	ck = U
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ck
	if ck == 0 {
		c = cf
		goto b
	}
	fg = ck
dN:
	km = *(*int32)(unsafe.Add(a, uint32(fg+4)))
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(km+87))))
	if y8&2 != 0 {
		goto dR
	}
	y9 = *(*int32)(unsafe.Add(a, _consts[0]))
	kn = *(*int32)(unsafe.Add(a, uint32(km+12)))
	ko = Fn12692(m, kn, 46)
	a = m.M
	if ko != 0 {
		goto dS
	}
	kp = kn
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kp
	za = Fn4103(m, y9, 16854132, b+16)
	a = m.M
	goto a
dM:
	yZ = *(*int32)(unsafe.Add(a, uint32(l0+424)))
	j9 = Fn585(m, fe, yZ)
	a = m.M
	switch j9 + 1 {
	case 0:
		bP = j9
		goto l
	case 1:
		goto dU
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j7))) = 2
	bP = 0
	goto l
dU:
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe
	y0 = *(*int32)(unsafe.Add(a, _consts[0]))
	y1 = Fn4103(m, y0, 16980660, cg)
	a = m.M
	bP = -1
	goto l
dV:
	ck = ke
	goto dQ
dO:
	kf = Fn4220(m, 20187664)
	a = m.M
	if kf == 0 {
		goto dV
	}
	U = kf
	goto dP
dR:
	V = *(*int32)(unsafe.Add(a, uint32(fg+8)))
	if uint32(V) < 1073741825 {
		goto dW
	}
	zb = Fn4137(m)
	a = m.M
	aN = 0
Y:
	if aN == 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if V < 1 {
		goto dX
	}
	kq = fj
	cl = 0
	kr = V
dY:
	ze = *(*int32)(unsafe.Add(a, uint32(kq+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(ze+cl)))
	ks = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ks {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ks + 1
dZ:
	kt = 0
	fk = m.G0
	ku = *(*int32)(unsafe.Add(a, _consts[1]))
	kv = *(*int32)(unsafe.Add(a, uint32(ku+788)))
	if uint32(kv) <= uint32(fk) {
		fl = kt
		goto bx
	}
	if uint32(fk) < uint32(kv+-16384) {
		fl = kt
		goto bx
	}
	zf = Fn3723(m, ku, 16931996)
	a = m.M
	fl = base.B2i32(zf != 0)
bx:
	m.G0 = fk
	if fl != 0 {
		goto a
	}
	zg = Fn3546(m, l0, aO, b+280, l3)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kw {
		goto by
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kx
	if kx != 0 {
		goto by
	}
	Fn2144(m, aO)
	a = m.M
by:
	if zg != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zh = *(*int32)(unsafe.Add(a, uint32(fm+8)))
	if V == zh {
		goto d0
	}
	zi = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, zi, 16884564)
	a = m.M
	goto a
dS:
	kp = ko + 1
	goto dT
dW:
	if V != 0 {
		goto d1
	}
	fh = 0
d2:
	if !(uint32(fh) < 4294967284) {
		zc = Fn4137(m)
		a = m.M
		aN = 0
		goto Y
	}
	fi = fh + 12
	aM = Fn4698(m, l3, fi)
	a = m.M
	if aM != 0 {
		goto d3
	}
	zd = Fn4137(m)
	a = m.M
	aN = 0
	goto Y
d1:
	fh = V<<2 + -4
	goto d2
d3:
	if fi == 0 {
		goto d4
	}
	base.MemoryFill(m, aM, int32(0), fi)
d4:
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = aM + 8
	*(*int32)(unsafe.Add(a, uint32(aM))) = V
	aN = aM
	goto Y
m:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	zk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	zl = *(*int32)(unsafe.Add(a, uint32(b)+292))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kB != 0 {
		goto d5
	}
	zn = 0
	zo = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, zo, 16875268)
	a = m.M
	cn = zn
bz:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cn
	if cn != 0 {
		c = 0
		goto b
	}
	goto a
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kz {
		goto m
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kA
	if kA != 0 {
		goto m
	}
	Fn2144(m, cm)
	a = m.M
	goto m
dX:
	if fj == 0 {
		goto m
	}
	cm = fj
	goto bA
d0:
	zj = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(aN+8+cl))) = zj
	ky = kr + -1
	if ky != 0 {
		kq = fm
		cl = cl + 4
		kr = ky
		goto dY
	}
	cm = fm
	goto bA
d5:
	s = Fn4698(m, l3, 36)
	a = m.M
	if s == 0 {
		cn = 0
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*int32)(unsafe.Add(a, uint32(s+32))) = zm
	*(*int32)(unsafe.Add(a, uint32(s+28))) = zl
	*(*int32)(unsafe.Add(a, uint32(s+24))) = zk
	*(*int32)(unsafe.Add(a, uint32(s+20))) = d
	*(*int32)(unsafe.Add(a, uint32(s+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(s+4))) = kB
	cn = s
	goto bz
dK:
	zK = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	zL = *(*int32)(unsafe.Add(a, _consts[1]))
	kP = Fn586(m, zL, l1, zK)
	a = m.M
	switch kP + 1 {
	case 0:
		c = kP
		goto b
	case 1:
		goto d6
	default:
	}
	cq = -1
	zM = *(*int32)(unsafe.Add(a, uint32(l0+820)))
	zN = Fn2158(m, l1, zM, b+300)
	a = m.M
	if zN < 0 {
		c = cq
		goto b
	}
	zO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if zO != 0 {
		goto d7
	}
	jq = 16875188
	goto O
dL:
	kD = 0
	fo = m.G0
	kE = *(*int32)(unsafe.Add(a, _consts[1]))
	kF = *(*int32)(unsafe.Add(a, uint32(kE+788)))
	if uint32(kF) <= uint32(fo) {
		fp = kD
		goto bB
	}
	if uint32(fo) < uint32(kF+-16384) {
		fp = kD
		goto bB
	}
	zu = Fn3723(m, kE, 16931422)
	a = m.M
	fp = base.B2i32(zu != 0)
bB:
	m.G0 = fo
	if fp != 0 {
		goto a
	}
	zv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zw = Fn3546(m, l0, zv, b+284, l3)
	a = m.M
	if zw != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if co == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	kG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kG {
		goto Z
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kH
	if kH != 0 {
		goto Z
	}
	Fn2144(m, co)
	a = m.M
Z:
	zx = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	zy = Fn2158(m, l1, zx, b+300)
	a = m.M
	if zy < 0 {
		c = fn
		goto b
	}
	zz = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if zz == 0 {
		xL = 16860232
		goto bk
	}
	kI = 0
	fq = m.G0
	kJ = *(*int32)(unsafe.Add(a, _consts[1]))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ+788)))
	if uint32(kK) <= uint32(fq) {
		fr = kI
		goto bC
	}
	if uint32(fq) < uint32(kK+-16384) {
		fr = kI
		goto bC
	}
	zA = Fn3723(m, kJ, 16931422)
	a = m.M
	fr = base.B2i32(zA != 0)
bC:
	m.G0 = fq
	if fr != 0 {
		goto a
	}
	zB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zC = Fn3546(m, l0, zB, b+280, l3)
	a = m.M
	if zC != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cp == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kL {
		goto aa
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kM
	if kM != 0 {
		goto aa
	}
	Fn2144(m, cp)
	a = m.M
aa:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+284))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+280))
	zD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	zE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	zF = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kN != 0 {
		goto d8
	}
	zG = 0
	zH = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, zH, 16860104)
	a = m.M
	bQ = zG
ab:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bQ
	if bQ != 0 {
		c = 0
		goto b
	}
	goto a
d8:
	if kO == 0 {
		zI = 0
		zJ = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, zJ, 16860145)
		a = m.M
		bQ = zI
		goto ab
	}
	t = Fn4698(m, l3, 36)
	a = m.M
	if t == 0 {
		bQ = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int32)(unsafe.Add(a, uint32(t+32))) = zF
	*(*int32)(unsafe.Add(a, uint32(t+28))) = zE
	*(*int32)(unsafe.Add(a, uint32(t+24))) = zD
	*(*int32)(unsafe.Add(a, uint32(t+20))) = d
	*(*int32)(unsafe.Add(a, uint32(t+8))) = kO
	*(*int32)(unsafe.Add(a, uint32(t+4))) = kN
	bQ = t
	goto ab
d6:
	Ad = *(*int32)(unsafe.Add(a, uint32(l0+544)))
	Ae = *(*int32)(unsafe.Add(a, _consts[1]))
	k8 = Fn586(m, Ae, l1, Ad)
	a = m.M
	switch k8 + 1 {
	case 0:
		c = k8
		goto b
	case 1:
		goto d9
	default:
	}
	fy = -1
	Af = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	Ag = Fn2158(m, l1, Af, b+300)
	a = m.M
	if Ag < 0 {
		c = fy
		goto b
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Ah != 0 {
		goto ea
	}
	xK = 16874955
	goto bl
d7:
	kQ = 0
	fs = m.G0
	kR = *(*int32)(unsafe.Add(a, _consts[1]))
	kS = *(*int32)(unsafe.Add(a, uint32(kR+788)))
	if uint32(kS) <= uint32(fs) {
		ft = kQ
		goto bD
	}
	if uint32(fs) < uint32(kS+-16384) {
		ft = kQ
		goto bD
	}
	zP = Fn3723(m, kR, 16931965)
	a = m.M
	ft = base.B2i32(zP != 0)
bD:
	m.G0 = fs
	if ft != 0 {
		goto a
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zR = Fn3546(m, l0, zQ, b+284, l3)
	a = m.M
	if zR != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cr == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kT {
		goto ac
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kU
	if kU != 0 {
		goto ac
	}
	Fn2144(m, cr)
	a = m.M
ac:
	zS = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	zT = Fn2158(m, l1, zS, b+300)
	a = m.M
	if zT < 0 {
		c = cq
		goto b
	}
	zU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if zU == 0 {
		jq = 16875229
		goto O
	}
	kV = 0
	fu = m.G0
	kW = *(*int32)(unsafe.Add(a, _consts[1]))
	kX = *(*int32)(unsafe.Add(a, uint32(kW+788)))
	if uint32(kX) <= uint32(fu) {
		fv = kV
		goto bE
	}
	if uint32(fu) < uint32(kX+-16384) {
		fv = kV
		goto bE
	}
	zV = Fn3723(m, kW, 16931965)
	a = m.M
	fv = base.B2i32(zV != 0)
bE:
	m.G0 = fu
	if fv != 0 {
		goto a
	}
	zW = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zX = Fn3583(m, l0, zW, b+280)
	a = m.M
	if zX != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cs == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	kY = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kY {
		goto ad
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kZ
	if kZ != 0 {
		goto ad
	}
	Fn2144(m, cs)
	a = m.M
ad:
	zY = *(*int32)(unsafe.Add(a, uint32(l0+908)))
	zZ = Fn2158(m, l1, zY, b+300)
	a = m.M
	if zZ < 0 {
		c = cq
		goto b
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if z0 == 0 {
		jq = 16875146
		goto O
	}
	k0 = 0
	fw = m.G0
	k1 = *(*int32)(unsafe.Add(a, _consts[1]))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1+788)))
	if uint32(k2) <= uint32(fw) {
		fx = k0
		goto bF
	}
	if uint32(fw) < uint32(k2+-16384) {
		fx = k0
		goto bF
	}
	z1 = Fn3723(m, k1, 16931965)
	a = m.M
	fx = base.B2i32(z1 != 0)
bF:
	m.G0 = fw
	if fx != 0 {
		goto a
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	z3 = Fn3546(m, l0, z2, b+276, l3)
	a = m.M
	if z3 != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ct == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	k3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k3 {
		goto ae
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = k4
	if k4 != 0 {
		goto ae
	}
	Fn2144(m, ct)
	a = m.M
ae:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	z6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if k5 != 0 {
		goto eb
	}
	z7 = 0
	z8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, z8, 16875078)
	a = m.M
	aP = z7
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	if aP != 0 {
		c = 0
		goto b
	}
	goto a
eb:
	if k6 == 0 {
		z9 = 0
		Aa = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Aa, 16875113)
		a = m.M
		aP = z9
		goto n
	}
	if k7 == 0 {
		Ab = 0
		Ac = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Ac, 16875042)
		a = m.M
		aP = Ab
		goto n
	}
	i = Fn4698(m, l3, 36)
	a = m.M
	if i == 0 {
		aP = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	*(*int32)(unsafe.Add(a, uint32(i+32))) = z6
	*(*int32)(unsafe.Add(a, uint32(i+28))) = z5
	*(*int32)(unsafe.Add(a, uint32(i+24))) = z4
	*(*int32)(unsafe.Add(a, uint32(i+20))) = d
	*(*int32)(unsafe.Add(a, uint32(i+12))) = k7
	*(*int32)(unsafe.Add(a, uint32(i+8))) = k6
	*(*int32)(unsafe.Add(a, uint32(i+4))) = k5
	aP = i
	goto n
d9:
	AD = *(*int32)(unsafe.Add(a, uint32(l0+284)))
	AE = *(*int32)(unsafe.Add(a, _consts[1]))
	lq = Fn586(m, AE, l1, AD)
	a = m.M
	switch lq + 1 {
	case 0:
		c = lq
		goto b
	case 1:
		goto ec
	default:
	}
	fD = -1
	AF = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	AG = Fn2158(m, l1, AF, b+300)
	a = m.M
	if AG < 0 {
		c = fD
		goto b
	}
	AH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if AH != 0 {
		goto ed
	}
	xJ = 16962961
	goto bm
ea:
	k9 = 0
	fz = m.G0
	la = *(*int32)(unsafe.Add(a, _consts[1]))
	lb = *(*int32)(unsafe.Add(a, uint32(la+788)))
	if uint32(lb) <= uint32(fz) {
		fA = k9
		goto bG
	}
	if uint32(fz) < uint32(lb+-16384) {
		fA = k9
		goto bG
	}
	Ai = Fn3723(m, la, 16931932)
	a = m.M
	fA = base.B2i32(Ai != 0)
bG:
	m.G0 = fz
	if fA != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	cu = b + 284
	Aj = m.G0
	cv = Aj - 16
	m.G0 = cv
	Ak = *(*int32)(unsafe.Add(a, uint32(l0+252)))
	lc = Fn585(m, bR, Ak)
	a = m.M
	switch lc + 1 {
	case 0:
		u = lc
		goto c
	case 1:
		goto ee
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = 1
	u = 0
c:
	m.G0 = cv + 16
	if u != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cw == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lg {
		goto af
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lh
	if lh != 0 {
		goto af
	}
	Fn2144(m, cw)
	a = m.M
af:
	Aq = *(*int32)(unsafe.Add(a, uint32(l0+864)))
	Ar = Fn2158(m, l1, Aq, b+300)
	a = m.M
	if Ar < 0 {
		c = fy
		goto b
	}
	As = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if As != 0 {
		goto ef
	}
	xK = 16874996
	goto bl
ee:
	Al = *(*int32)(unsafe.Add(a, uint32(l0+416)))
	ld = Fn585(m, bR, Al)
	a = m.M
	switch ld + 1 {
	case 0:
		u = ld
		goto c
	case 1:
		goto eg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = 2
	u = 0
	goto c
eg:
	Am = *(*int32)(unsafe.Add(a, uint32(l0+532)))
	le = Fn585(m, bR, Am)
	a = m.M
	switch le + 1 {
	case 0:
		u = le
		goto c
	case 1:
		goto eh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = 3
	u = 0
	goto c
eh:
	An = *(*int32)(unsafe.Add(a, uint32(l0+540)))
	lf = Fn585(m, bR, An)
	a = m.M
	switch lf + 1 {
	case 0:
		u = lf
		goto c
	case 1:
		goto ei
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = 4
	u = 0
	goto c
ei:
	*(*int32)(unsafe.Add(a, uint32(cv))) = bR
	Ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Ap = Fn4103(m, Ao, 16980578, cv)
	a = m.M
	u = -1
	goto c
ef:
	li = 0
	fB = m.G0
	lj = *(*int32)(unsafe.Add(a, _consts[1]))
	lk = *(*int32)(unsafe.Add(a, uint32(lj+788)))
	if uint32(lk) <= uint32(fB) {
		fC = li
		goto bH
	}
	if uint32(fB) < uint32(lk+-16384) {
		fC = li
		goto bH
	}
	At = Fn3723(m, lj, 16931932)
	a = m.M
	fC = base.B2i32(At != 0)
bH:
	m.G0 = fB
	if fC != 0 {
		goto a
	}
	Au = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Av = Fn3546(m, l0, Au, b+280, l3)
	a = m.M
	if Av != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cx == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ll = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ll {
		goto ag
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lm
	if lm != 0 {
		goto ag
	}
	Fn2144(m, cx)
	a = m.M
ag:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Aw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ln != 0 {
		goto ej
	}
	Az = 0
	AA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, AA, 16874880)
	a = m.M
	bS = Az
ah:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bS
	if bS != 0 {
		c = 0
		goto b
	}
	goto a
ej:
	if lo == 0 {
		AB = 0
		AC = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, AC, 16874915)
		a = m.M
		bS = AB
		goto ah
	}
	v = Fn4698(m, l3, 36)
	a = m.M
	if v == 0 {
		bS = 0
		goto ah
	}
	lp = 4
	*(*int32)(unsafe.Add(a, uint32(v))) = lp
	*(*int32)(unsafe.Add(a, uint32(v+32))) = Ay
	*(*int32)(unsafe.Add(a, uint32(v+28))) = Ax
	*(*int32)(unsafe.Add(a, uint32(v+24))) = Aw
	*(*int32)(unsafe.Add(a, uint32(v+20))) = d
	*(*int32)(unsafe.Add(a, uint32(v+8))) = lo
	*(*int32)(unsafe.Add(a, uint32(v+lp))) = ln
	bS = v
	goto ah
ec:
	AY = *(*int32)(unsafe.Add(a, uint32(l0+216)))
	AZ = *(*int32)(unsafe.Add(a, _consts[1]))
	lD = Fn586(m, AZ, l1, AY)
	a = m.M
	switch lD + 1 {
	case 0:
		c = lD
		goto b
	case 1:
		goto ek
	default:
	}
	cA = -1
	A0 = *(*int32)(unsafe.Add(a, uint32(l0+948)))
	A1 = Fn2158(m, l1, A0, b+300)
	a = m.M
	if A1 < 0 {
		c = cA
		goto b
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if A2 != 0 {
		goto el
	}
	jp = 16873405
	goto P
ed:
	lr = 0
	fE = m.G0
	ls = *(*int32)(unsafe.Add(a, _consts[1]))
	lt = *(*int32)(unsafe.Add(a, uint32(ls+788)))
	if uint32(lt) <= uint32(fE) {
		fF = lr
		goto bI
	}
	if uint32(fE) < uint32(lt+-16384) {
		fF = lr
		goto bI
	}
	AI = Fn3723(m, ls, 16933608)
	a = m.M
	fF = base.B2i32(AI != 0)
bI:
	m.G0 = fE
	if fF != 0 {
		goto a
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	AK = Fn3580(m, l0, AJ, b+284, l3)
	a = m.M
	if AK != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cy == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lu = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lu {
		goto ai
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lv
	if lv != 0 {
		goto ai
	}
	Fn2144(m, cy)
	a = m.M
ai:
	AL = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	AM = Fn2158(m, l1, AL, b+300)
	a = m.M
	if AM < 0 {
		c = fD
		goto b
	}
	AN = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if AN == 0 {
		xJ = 16962919
		goto bm
	}
	lw = 0
	fG = m.G0
	lx = *(*int32)(unsafe.Add(a, _consts[1]))
	ly = *(*int32)(unsafe.Add(a, uint32(lx+788)))
	if uint32(ly) <= uint32(fG) {
		fH = lw
		goto bJ
	}
	if uint32(fG) < uint32(ly+-16384) {
		fH = lw
		goto bJ
	}
	AO = Fn3723(m, lx, 16933608)
	a = m.M
	fH = base.B2i32(AO != 0)
bJ:
	m.G0 = fG
	if fH != 0 {
		goto a
	}
	AP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	AQ = Fn3546(m, l0, AP, b+280, l3)
	a = m.M
	if AQ != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cz == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lz = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lz {
		goto aj
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lA
	if lA != 0 {
		goto aj
	}
	Fn2144(m, cz)
	a = m.M
aj:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+280))
	AR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	AS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	AT = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lB != 0 {
		goto em
	}
	AU = 0
	AV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, AV, 16962883)
	a = m.M
	bT = AU
ak:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bT
	if bT != 0 {
		c = 0
		goto b
	}
	goto a
em:
	if lC == 0 {
		AW = 0
		AX = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, AX, 16962847)
		a = m.M
		bT = AW
		goto ak
	}
	w = Fn4698(m, l3, 36)
	a = m.M
	if w == 0 {
		bT = 0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 5
	*(*int32)(unsafe.Add(a, uint32(w+32))) = AT
	*(*int32)(unsafe.Add(a, uint32(w+28))) = AS
	*(*int32)(unsafe.Add(a, uint32(w+24))) = AR
	*(*int32)(unsafe.Add(a, uint32(w+20))) = d
	*(*int32)(unsafe.Add(a, uint32(w+8))) = lC
	*(*int32)(unsafe.Add(a, uint32(w+4))) = lB
	bT = w
	goto ak
ek:
	Br = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	Bs = *(*int32)(unsafe.Add(a, _consts[1]))
	lW = Fn586(m, Bs, l1, Br)
	a = m.M
	switch lW + 1 {
	case 0:
		c = lW
		goto b
	case 1:
		goto en
	default:
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	Bu = Fn2158(m, l1, Bt, b+300)
	a = m.M
	if 0 <= Bu {
		goto eo
	}
	c = -1
	goto b
el:
	lE = 0
	fI = m.G0
	lF = *(*int32)(unsafe.Add(a, _consts[1]))
	lG = *(*int32)(unsafe.Add(a, uint32(lF+788)))
	if uint32(lG) <= uint32(fI) {
		fJ = lE
		goto bK
	}
	if uint32(fI) < uint32(lG+-16384) {
		fJ = lE
		goto bK
	}
	A3 = Fn3723(m, lF, 16931800)
	a = m.M
	fJ = base.B2i32(A3 != 0)
bK:
	m.G0 = fI
	if fJ != 0 {
		goto a
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	A5 = Fn3546(m, l0, A4, b+284, l3)
	a = m.M
	if A5 != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cB == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < lH {
		goto al
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = lI
	if lI != 0 {
		goto al
	}
	Fn2144(m, cB)
	a = m.M
al:
	A6 = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	A7 = Fn2158(m, l1, A6, b+300)
	a = m.M
	if A7 < 0 {
		c = cA
		goto b
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if A8 == 0 {
		jp = 16873364
		goto P
	}
	lJ = 0
	fK = m.G0
	lK = *(*int32)(unsafe.Add(a, _consts[1]))
	lL = *(*int32)(unsafe.Add(a, uint32(lK+788)))
	if uint32(lL) <= uint32(fK) {
		fL = lJ
		goto bL
	}
	if uint32(fK) < uint32(lL+-16384) {
		fL = lJ
		goto bL
	}
	A9 = Fn3723(m, lK, 16931800)
	a = m.M
	fL = base.B2i32(A9 != 0)
bL:
	m.G0 = fK
	if fL != 0 {
		goto a
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Bb = Fn3546(m, l0, Ba, b+280, l3)
	a = m.M
	if Bb != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cC == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lM = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lM {
		goto am
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = lN
	if lN != 0 {
		goto am
	}
	Fn2144(m, cC)
	a = m.M
am:
	Bc = *(*int32)(unsafe.Add(a, uint32(l0+880)))
	Bd = Fn2158(m, l1, Bc, b+300)
	a = m.M
	if Bd < 0 {
		c = cA
		goto b
	}
	Be = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Be == 0 {
		jp = 16873446
		goto P
	}
	lO = 0
	fM = m.G0
	lP = *(*int32)(unsafe.Add(a, _consts[1]))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP+788)))
	if uint32(lQ) <= uint32(fM) {
		fN = lO
		goto bM
	}
	if uint32(fM) < uint32(lQ+-16384) {
		fN = lO
		goto bM
	}
	Bf = Fn3723(m, lP, 16931800)
	a = m.M
	fN = base.B2i32(Bf != 0)
bM:
	m.G0 = fM
	if fN != 0 {
		goto a
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Bh = Fn3546(m, l0, Bg, b+276, l3)
	a = m.M
	if Bh != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cD == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lR {
		goto an
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lS
	if lS != 0 {
		goto an
	}
	Fn2144(m, cD)
	a = m.M
an:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lT != 0 {
		goto ep
	}
	Bl = 0
	Bm = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Bm, 16873292)
	a = m.M
	aQ = Bl
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aQ
	if aQ != 0 {
		c = 0
		goto b
	}
	goto a
ep:
	if lU == 0 {
		Bn = 0
		Bo = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Bo, 16873257)
		a = m.M
		aQ = Bn
		goto o
	}
	if lV == 0 {
		Bp = 0
		Bq = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Bq, 16873327)
		a = m.M
		aQ = Bp
		goto o
	}
	j = Fn4698(m, l3, 36)
	a = m.M
	if j == 0 {
		aQ = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 6
	*(*int32)(unsafe.Add(a, uint32(j+32))) = Bk
	*(*int32)(unsafe.Add(a, uint32(j+28))) = Bj
	*(*int32)(unsafe.Add(a, uint32(j+24))) = Bi
	*(*int32)(unsafe.Add(a, uint32(j+20))) = d
	*(*int32)(unsafe.Add(a, uint32(j+12))) = lV
	*(*int32)(unsafe.Add(a, uint32(j+8))) = lU
	*(*int32)(unsafe.Add(a, uint32(j+4))) = lT
	aQ = j
	goto o
en:
	Ca = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Cb = *(*int32)(unsafe.Add(a, _consts[1]))
	m0 = Fn586(m, Cb, l1, Ca)
	a = m.M
	switch m0 + 1 {
	case 0:
		c = m0
		goto b
	case 1:
		goto eq
	default:
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(l0+704)))
	Cd = Fn2158(m, l1, Cc, b+300)
	a = m.M
	if 0 <= Cd {
		goto er
	}
	c = -1
	goto b
eo:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if lX != 0 {
		fP = lX
		goto bN
	}
	lY = 0
	lZ = 0
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[6])))
	if cF == lZ {
		goto es
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[6]))) = Bv
	Bw = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[7]))) = Bw + -1
	Fn2197(m, cF)
	a = m.M
	W = cF
et:
	*(*int32)(unsafe.Add(a, uint32(W+12))) = 0
	l5 = *(*int32)(unsafe.Add(a, _consts[5]))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5+3836)))
	l7 = l6 + 4
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	fO = W + -8
	*(*int32)(unsafe.Add(a, uint32(l8))) = fO
	l9 = W + -4
	Bx = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = l8 | Bx&3
	*(*int32)(unsafe.Add(a, uint32(W+16))) = lY
	*(*int32)(unsafe.Add(a, uint32(W+8))) = lY
	ma = l5 + 3824
	By = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = By + 1
	*(*int32)(unsafe.Add(a, uint32(fO))) = l6
	*(*int32)(unsafe.Add(a, uint32(l7))) = fO
	cG = W
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cG
	if cG != 0 {
		fP = cG
		goto bN
	}
	c = -1
	goto b
bN:
	mb = *(*int32)(unsafe.Add(a, uint32(fP+4)))
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(mb+87))))
	if Bz&2 != 0 {
		goto ev
	}
	BA = *(*int32)(unsafe.Add(a, _consts[0]))
	mc = *(*int32)(unsafe.Add(a, uint32(mb+12)))
	md = Fn12692(m, mc, 46)
	a = m.M
	if md != 0 {
		goto ew
	}
	me = mc
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = me
	BB = Fn4103(m, BA, 16852214, b+32)
	a = m.M
	goto a
ey:
	cG = lZ
	goto eu
es:
	l4 = Fn4220(m, 20187664)
	a = m.M
	if l4 == 0 {
		goto ey
	}
	W = l4
	goto et
ev:
	X = *(*int32)(unsafe.Add(a, uint32(fP+8)))
	if uint32(X) < 1073741825 {
		goto ez
	}
	BC = Fn4137(m)
	a = m.M
	aS = 0
ao:
	if aS == 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if X < 1 {
		goto eA
	}
	mf = fS
	cH = 0
	mg = X
eB:
	BF = *(*int32)(unsafe.Add(a, uint32(mf+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(BF+cH)))
	mh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mh {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = mh + 1
eC:
	mi = 0
	fT = m.G0
	mj = *(*int32)(unsafe.Add(a, _consts[1]))
	mk = *(*int32)(unsafe.Add(a, uint32(mj+788)))
	if uint32(mk) <= uint32(fT) {
		fU = mi
		goto bO
	}
	if uint32(fT) < uint32(mk+-16384) {
		fU = mi
		goto bO
	}
	BG = Fn3723(m, mj, 16931120)
	a = m.M
	fU = base.B2i32(BG != 0)
bO:
	m.G0 = fT
	if fU != 0 {
		goto a
	}
	BH = Fn3546(m, l0, aT, b+284, l3)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ml {
		goto bP
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mm
	if mm != 0 {
		goto bP
	}
	Fn2144(m, aT)
	a = m.M
bP:
	if BH != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	BI = *(*int32)(unsafe.Add(a, uint32(fV+8)))
	if X == BI {
		goto eD
	}
	BJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, BJ, 16882611)
	a = m.M
	goto a
ew:
	me = md + 1
	goto ex
ez:
	if X != 0 {
		goto eE
	}
	fQ = 0
eF:
	if !(uint32(fQ) < 4294967284) {
		BD = Fn4137(m)
		a = m.M
		aS = 0
		goto ao
	}
	fR = fQ + 12
	aR = Fn4698(m, l3, fR)
	a = m.M
	if aR != 0 {
		goto eG
	}
	BE = Fn4137(m)
	a = m.M
	aS = 0
	goto ao
eE:
	fQ = X<<2 + -4
	goto eF
eG:
	if fR == 0 {
		goto eH
	}
	base.MemoryFill(m, aR, int32(0), fR)
eH:
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = aR + 8
	*(*int32)(unsafe.Add(a, uint32(aR))) = X
	aS = aR
	goto ao
p:
	BL = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	BM = Fn2158(m, l1, BL, b+300)
	a = m.M
	if 0 <= BM {
		goto eI
	}
	c = -1
	goto b
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	mo = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mo {
		goto p
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mp
	if mp != 0 {
		goto p
	}
	Fn2144(m, cI)
	a = m.M
	goto p
eA:
	if fS == 0 {
		goto p
	}
	cI = fS
	goto bQ
eD:
	BK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(aS+8+cH))) = BK
	mn = mg + -1
	if mn != 0 {
		mf = fV
		cH = cH + 4
		mg = mn
		goto eB
	}
	cI = fV
	goto bQ
eI:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if mq != 0 {
		fX = mq
		goto eJ
	}
	mr = 0
	ms = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[5]))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[6])))
	if cK == ms {
		goto eK
	}
	BN = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[6]))) = BN
	BO = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[7]))) = BO + -1
	Fn2197(m, cK)
	a = m.M
	Y = cK
eL:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = 0
	mu = *(*int32)(unsafe.Add(a, _consts[5]))
	mv = *(*int32)(unsafe.Add(a, uint32(mu+3836)))
	mw = mv + 4
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	fW = Y + -8
	*(*int32)(unsafe.Add(a, uint32(mx))) = fW
	my = Y + -4
	BP = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mx | BP&3
	*(*int32)(unsafe.Add(a, uint32(Y+16))) = mr
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = mr
	mz = mu + 3824
	BQ = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = BQ + 1
	*(*int32)(unsafe.Add(a, uint32(fW))) = mv
	*(*int32)(unsafe.Add(a, uint32(mw))) = fW
	cL = Y
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cL
	if cL == 0 {
		c = -1
		goto b
	}
	fX = cL
eJ:
	mA = *(*int32)(unsafe.Add(a, uint32(fX+4)))
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(mA+87))))
	if BR&2 != 0 {
		goto eN
	}
	BS = *(*int32)(unsafe.Add(a, _consts[0]))
	mB = *(*int32)(unsafe.Add(a, uint32(mA+12)))
	mC = Fn12692(m, mB, 46)
	a = m.M
	if mC != 0 {
		goto eO
	}
	mD = mB
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mD
	BT = Fn4103(m, BS, 16853973, b+48)
	a = m.M
	goto a
eQ:
	cL = ms
	goto eM
eK:
	mt = Fn4220(m, 20187664)
	a = m.M
	if mt == 0 {
		goto eQ
	}
	Y = mt
	goto eL
eN:
	Z = *(*int32)(unsafe.Add(a, uint32(fX+8)))
	if uint32(Z) < 1073741825 {
		goto eR
	}
	BU = Fn4137(m)
	a = m.M
	aV = 0
ap:
	if aV == 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Z < 1 {
		goto eS
	}
	mE = f0
	cM = 0
	mF = Z
eT:
	BX = *(*int32)(unsafe.Add(a, uint32(mE+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(BX+cM)))
	mG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mG {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = mG + 1
eU:
	mH = 0
	f1 = m.G0
	mI = *(*int32)(unsafe.Add(a, _consts[1]))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI+788)))
	if uint32(mJ) <= uint32(f1) {
		f2 = mH
		goto bR
	}
	if uint32(f1) < uint32(mJ+-16384) {
		f2 = mH
		goto bR
	}
	BY = Fn3723(m, mI, 16931120)
	a = m.M
	f2 = base.B2i32(BY != 0)
bR:
	m.G0 = f1
	if f2 != 0 {
		goto a
	}
	BZ = Fn3546(m, l0, aW, b+284, l3)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mK {
		goto bS
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = mL
	if mL != 0 {
		goto bS
	}
	Fn2144(m, aW)
	a = m.M
bS:
	if BZ != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	B0 = *(*int32)(unsafe.Add(a, uint32(f3+8)))
	if Z == B0 {
		goto eV
	}
	B1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, B1, 16884402)
	a = m.M
	goto a
eO:
	mD = mC + 1
	goto eP
eR:
	if Z != 0 {
		goto eW
	}
	fY = 0
eX:
	if !(uint32(fY) < 4294967284) {
		BV = Fn4137(m)
		a = m.M
		aV = 0
		goto ap
	}
	fZ = fY + 12
	aU = Fn4698(m, l3, fZ)
	a = m.M
	if aU != 0 {
		goto eY
	}
	BW = Fn4137(m)
	a = m.M
	aV = 0
	goto ap
eW:
	fY = Z<<2 + -4
	goto eX
eY:
	if fZ == 0 {
		goto eZ
	}
	base.MemoryFill(m, aU, int32(0), fZ)
eZ:
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = aU + 8
	*(*int32)(unsafe.Add(a, uint32(aU))) = Z
	aV = aU
	goto ap
q:
	B3 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	B4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	mP = 4
	bU = *(*int32)(unsafe.Add(a, uint32(l3+mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(bU+mP)))
	mR = 40
	mS = mQ + mR
	B6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if uint32(B6) < uint32(mS) {
		goto e0
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	mU = bU
	mV = mQ
	mW = mS
	mX = B7
e1:
	*(*int32)(unsafe.Add(a, uint32(mU+4))) = mW
	mY = mX + mV
	if mY != 0 {
		goto e2
	}
e3:
	B8 = Fn4137(m)
	a = m.M
	k = B8
e4:
	if k == 0 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(k+4))) = aS
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	*(*int32)(unsafe.Add(a, uint32(k+32))) = B3
	*(*int32)(unsafe.Add(a, uint32(k+28))) = B4
	*(*int32)(unsafe.Add(a, uint32(k+24))) = B5
	*(*int32)(unsafe.Add(a, uint32(k+20))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	c = 0
	goto b
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	mN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mN {
		goto q
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mO
	if mO != 0 {
		goto q
	}
	Fn2144(m, cN)
	a = m.M
	goto q
eS:
	if f0 == 0 {
		goto q
	}
	cN = f0
	goto bT
eV:
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(aV+8+cM))) = B2
	mM = mF + -1
	if mM != 0 {
		mE = f3
		cM = cM + 4
		mF = mM
		goto eT
	}
	cN = f3
	goto bT
e5:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
e2:
	B9 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	mZ = *(*int32)(unsafe.Add(a, uint32(B9+8)))
	if mZ == 0 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = mZ
e6:
	k = mY
	goto e4
e0:
	x = Fn2362(m, 8208)
	a = m.M
	if x == 0 {
		goto e3
	}
	mT = 8
	*(*int32)(unsafe.Add(a, uint32(x+mT))) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = 8192
	f4 = x + 16
	*(*int32)(unsafe.Add(a, uint32(x+12))) = f4
	*(*int32)(unsafe.Add(a, uint32(bU+mT))) = x
	f5 = (x+23)&-8 - f4
	*(*int32)(unsafe.Add(a, uint32(x+4))) = f5
	mU = x
	mV = f5
	mW = f5 + mR
	mX = f4
	goto e1
eq:
	CB = *(*int32)(unsafe.Add(a, uint32(l0+288)))
	CC = *(*int32)(unsafe.Add(a, _consts[1]))
	nB = Fn586(m, CC, l1, CB)
	a = m.M
	switch nB + 1 {
	case 0:
		c = nB
		goto b
	case 1:
		goto e7
	default:
	}
	cT = -1
	CD = *(*int32)(unsafe.Add(a, uint32(l0+700)))
	CE = Fn2158(m, l1, CD, b+300)
	a = m.M
	if CE < 0 {
		c = cT
		goto b
	}
	CF = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if CF != 0 {
		goto e8
	}
	CG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, CG, 16874195)
	a = m.M
	c = cT
	goto b
er:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if m1 != 0 {
		f7 = m1
		goto e9
	}
	m2 = 0
	m3 = 0
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[6])))
	if cP == m3 {
		goto fa
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[6]))) = Ce
	Cf = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[7]))) = Cf + -1
	Fn2197(m, cP)
	a = m.M
	aa = cP
fb:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = 0
	m5 = *(*int32)(unsafe.Add(a, _consts[5]))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5+3836)))
	m7 = m6 + 4
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	f6 = aa + -8
	*(*int32)(unsafe.Add(a, uint32(m8))) = f6
	m9 = aa + -4
	Cg = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = m8 | Cg&3
	*(*int32)(unsafe.Add(a, uint32(aa+16))) = m2
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = m2
	na = m5 + 3824
	Ch = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(na))) = Ch + 1
	*(*int32)(unsafe.Add(a, uint32(f6))) = m6
	*(*int32)(unsafe.Add(a, uint32(m7))) = f6
	cQ = aa
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cQ
	if cQ == 0 {
		c = -1
		goto b
	}
	f7 = cQ
e9:
	nb = *(*int32)(unsafe.Add(a, uint32(f7+4)))
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(nb+87))))
	if Ci&2 != 0 {
		goto fd
	}
	Cj = *(*int32)(unsafe.Add(a, _consts[0]))
	nc = *(*int32)(unsafe.Add(a, uint32(nb+12)))
	nd = Fn12692(m, nc, 46)
	a = m.M
	if nd != 0 {
		goto fe
	}
	ne = nc
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ne
	Ck = Fn4103(m, Cj, 16852478, b+64)
	a = m.M
	goto a
fg:
	cQ = m3
	goto fc
fa:
	m4 = Fn4220(m, 20187664)
	a = m.M
	if m4 == 0 {
		goto fg
	}
	aa = m4
	goto fb
fd:
	ab = *(*int32)(unsafe.Add(a, uint32(f7+8)))
	if uint32(ab) < 1073741825 {
		goto fh
	}
	Cl = Fn4137(m)
	a = m.M
	aY = 0
aq:
	if aY == 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ab < 1 {
		goto fi
	}
	nf = ga
	cR = 0
	ng = ab
fj:
	Co = *(*int32)(unsafe.Add(a, uint32(nf+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Co+cR)))
	nh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nh {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nh + 1
fk:
	ni = 0
	gb = m.G0
	nj = *(*int32)(unsafe.Add(a, _consts[1]))
	nk = *(*int32)(unsafe.Add(a, uint32(nj+788)))
	if uint32(nk) <= uint32(gb) {
		gc = ni
		goto bU
	}
	if uint32(gb) < uint32(nk+-16384) {
		gc = ni
		goto bU
	}
	Cp = Fn3723(m, nj, 16931091)
	a = m.M
	gc = base.B2i32(Cp != 0)
bU:
	m.G0 = gb
	if gc != 0 {
		goto a
	}
	Cq = Fn3546(m, l0, aZ, b+284, l3)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nl {
		goto bV
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nm
	if nm != 0 {
		goto bV
	}
	Fn2144(m, aZ)
	a = m.M
bV:
	if Cq != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Cr = *(*int32)(unsafe.Add(a, uint32(gd+8)))
	if ab == Cr {
		goto fl
	}
	Cs = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Cs, 16882880)
	a = m.M
	goto a
fe:
	ne = nd + 1
	goto ff
fh:
	if ab != 0 {
		goto fm
	}
	f8 = 0
fn:
	if !(uint32(f8) < 4294967284) {
		Cm = Fn4137(m)
		a = m.M
		aY = 0
		goto aq
	}
	f9 = f8 + 12
	aX = Fn4698(m, l3, f9)
	a = m.M
	if aX != 0 {
		goto fo
	}
	Cn = Fn4137(m)
	a = m.M
	aY = 0
	goto aq
fm:
	f8 = ab<<2 + -4
	goto fn
fo:
	if f9 == 0 {
		goto fp
	}
	base.MemoryFill(m, aX, int32(0), f9)
fp:
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = aX + 8
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab
	aY = aX
	goto aq
r:
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	nq = 4
	bV = *(*int32)(unsafe.Add(a, uint32(l3+nq)))
	nr = *(*int32)(unsafe.Add(a, uint32(bV+nq)))
	ns = 40
	nt = nr + ns
	Cx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uint32(Cx) < uint32(nt) {
		goto fq
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	nv = bV
	nw = nr
	nx = nt
	ny = Cy
fr:
	*(*int32)(unsafe.Add(a, uint32(nv+4))) = nx
	nz = ny + nw
	if nz != 0 {
		goto fs
	}
ft:
	Cz = Fn4137(m)
	a = m.M
	z = Cz
fu:
	if z == 0 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = aY
	*(*int32)(unsafe.Add(a, uint32(z))) = 8
	*(*int32)(unsafe.Add(a, uint32(z+32))) = Cu
	*(*int32)(unsafe.Add(a, uint32(z+28))) = Cv
	*(*int32)(unsafe.Add(a, uint32(z+24))) = Cw
	*(*int32)(unsafe.Add(a, uint32(z+20))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	c = 0
	goto b
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	no = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < no {
		goto r
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = np
	if np != 0 {
		goto r
	}
	Fn2144(m, cS)
	a = m.M
	goto r
fi:
	if ga == 0 {
		goto r
	}
	cS = ga
	goto bW
fl:
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(aY+8+cR))) = Ct
	nn = ng + -1
	if nn != 0 {
		nf = gd
		cR = cR + 4
		ng = nn
		goto fj
	}
	cS = gd
	goto bW
fv:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
fs:
	CA = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	nA = *(*int32)(unsafe.Add(a, uint32(CA+8)))
	if nA == 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = nA
fw:
	z = nz
	goto fu
fq:
	y = Fn2362(m, 8208)
	a = m.M
	if y == 0 {
		goto ft
	}
	nu = 8
	*(*int32)(unsafe.Add(a, uint32(y+nu))) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = 8192
	ge = y + 16
	*(*int32)(unsafe.Add(a, uint32(y+12))) = ge
	*(*int32)(unsafe.Add(a, uint32(bV+nu))) = y
	gf = (y+23)&-8 - ge
	*(*int32)(unsafe.Add(a, uint32(y+4))) = gf
	nv = y
	nw = gf
	nx = gf + ns
	ny = ge
	goto fr
e7:
	C7 = *(*int32)(unsafe.Add(a, uint32(l0+460)))
	C8 = *(*int32)(unsafe.Add(a, _consts[1]))
	n7 = Fn586(m, C8, l1, C7)
	a = m.M
	switch n7 + 1 {
	case 0:
		c = n7
		goto b
	case 1:
		goto fx
	default:
	}
	c1 = -1
	C9 = *(*int32)(unsafe.Add(a, uint32(l0+700)))
	Da = Fn2158(m, l1, C9, b+300)
	a = m.M
	if Da < 0 {
		c = c1
		goto b
	}
	Db = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Db != 0 {
		goto fy
	}
	Dc = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Dc, 16874274)
	a = m.M
	c = c1
	goto b
e8:
	nC = 0
	gg = m.G0
	nD = *(*int32)(unsafe.Add(a, _consts[1]))
	nE = *(*int32)(unsafe.Add(a, uint32(nD+788)))
	if uint32(nE) <= uint32(gg) {
		gh = nC
		goto bX
	}
	if uint32(gg) < uint32(nE+-16384) {
		gh = nC
		goto bX
	}
	CH = Fn3723(m, nD, 16931831)
	a = m.M
	gh = base.B2i32(CH != 0)
bX:
	m.G0 = gg
	if gh != 0 {
		goto a
	}
	CI = *(*int32)(unsafe.Add(a, uint32(b)+300))
	CJ = Fn3546(m, l0, CI, b+284, l3)
	a = m.M
	if CJ != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cU == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	nF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < nF {
		goto ar
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = nG
	if nG != 0 {
		goto ar
	}
	Fn2144(m, cU)
	a = m.M
ar:
	CK = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	CL = Fn2158(m, l1, CK, b+300)
	a = m.M
	if CL < 0 {
		c = cT
		goto b
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if nH != 0 {
		gj = nH
		goto fz
	}
	nI = 0
	nJ = 0
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[6])))
	if cW == nJ {
		goto fA
	}
	CM = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[6]))) = CM
	CN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[7]))) = CN + -1
	Fn2197(m, cW)
	a = m.M
	ac = cW
fB:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = 0
	nL = *(*int32)(unsafe.Add(a, _consts[5]))
	nM = *(*int32)(unsafe.Add(a, uint32(nL+3836)))
	nN = nM + 4
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	gi = ac + -8
	*(*int32)(unsafe.Add(a, uint32(nO))) = gi
	nP = ac + -4
	CO = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nO | CO&3
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = nI
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = nI
	nQ = nL + 3824
	CP = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = CP + 1
	*(*int32)(unsafe.Add(a, uint32(gi))) = nM
	*(*int32)(unsafe.Add(a, uint32(nN))) = gi
	cX = ac
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cX
	if cX == 0 {
		c = cT
		goto b
	}
	gj = cX
fz:
	nR = *(*int32)(unsafe.Add(a, uint32(gj+4)))
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(nR+87))))
	if CQ&2 != 0 {
		goto fD
	}
	CR = *(*int32)(unsafe.Add(a, _consts[0]))
	nS = *(*int32)(unsafe.Add(a, uint32(nR+12)))
	nT = Fn12692(m, nS, 46)
	a = m.M
	if nT != 0 {
		goto fE
	}
	nU = nS
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nU
	CS = Fn4103(m, CR, 16852795, b+80)
	a = m.M
	goto a
fG:
	cX = nJ
	goto fC
fA:
	nK = Fn4220(m, 20187664)
	a = m.M
	if nK == 0 {
		goto fG
	}
	ac = nK
	goto fB
fD:
	ad = *(*int32)(unsafe.Add(a, uint32(gj+8)))
	if uint32(ad) < 1073741825 {
		goto fH
	}
	CT = Fn4137(m)
	a = m.M
	a1 = 0
as:
	if a1 == 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ad < 1 {
		goto fI
	}
	nV = gm
	cY = 0
	nW = ad
fJ:
	CW = *(*int32)(unsafe.Add(a, uint32(nV+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(CW+cY)))
	nX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nX {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = nX + 1
fK:
	nY = 0
	gn = m.G0
	nZ = *(*int32)(unsafe.Add(a, _consts[1]))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ+788)))
	if uint32(n0) <= uint32(gn) {
		gp = nY
		goto bY
	}
	if uint32(gn) < uint32(n0+-16384) {
		gp = nY
		goto bY
	}
	CX = Fn3723(m, nZ, 16931831)
	a = m.M
	gp = base.B2i32(CX != 0)
bY:
	m.G0 = gn
	if gp != 0 {
		goto a
	}
	CY = Fn3590(m, l0, a2, b+280, l3)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < n1 {
		goto bZ
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = n2
	if n2 != 0 {
		goto bZ
	}
	Fn2144(m, a2)
	a = m.M
bZ:
	if CY != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	CZ = *(*int32)(unsafe.Add(a, uint32(gq+8)))
	if ad == CZ {
		goto fL
	}
	C0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, C0, 16883203)
	a = m.M
	goto a
fE:
	nU = nT + 1
	goto fF
fH:
	if ad != 0 {
		goto fM
	}
	gk = 0
fN:
	if !(uint32(gk) < 4294967284) {
		CU = Fn4137(m)
		a = m.M
		a1 = 0
		goto as
	}
	gl = gk + 12
	a0 = Fn4698(m, l3, gl)
	a = m.M
	if a0 != 0 {
		goto fO
	}
	CV = Fn4137(m)
	a = m.M
	a1 = 0
	goto as
fM:
	gk = ad<<2 + -4
	goto fN
fO:
	if gl == 0 {
		goto fP
	}
	base.MemoryFill(m, a0, int32(0), gl)
fP:
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = a0 + 8
	*(*int32)(unsafe.Add(a, uint32(a0))) = ad
	a1 = a0
	goto as
s:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	C2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	C3 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	C4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if n6 != 0 {
		goto fQ
	}
	C5 = 0
	C6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, C6, 16874158)
	a = m.M
	c0 = C5
b0:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c0
	if c0 != 0 {
		c = 0
		goto b
	}
	goto a
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < n4 {
		goto s
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = n5
	if n5 != 0 {
		goto s
	}
	Fn2144(m, cZ)
	a = m.M
	goto s
fI:
	if gm == 0 {
		goto s
	}
	cZ = gm
	goto b1
fL:
	C1 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(a1+8+cY))) = C1
	n3 = nW + -1
	if n3 != 0 {
		nV = gq
		cY = cY + 4
		nW = n3
		goto fJ
	}
	cZ = gq
	goto b1
fQ:
	A = Fn4698(m, l3, 36)
	a = m.M
	if A == 0 {
		c0 = 0
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 9
	*(*int32)(unsafe.Add(a, uint32(A+32))) = C4
	*(*int32)(unsafe.Add(a, uint32(A+28))) = C3
	*(*int32)(unsafe.Add(a, uint32(A+24))) = C2
	*(*int32)(unsafe.Add(a, uint32(A+20))) = d
	*(*int32)(unsafe.Add(a, uint32(A+8))) = a1
	*(*int32)(unsafe.Add(a, uint32(A+4))) = n6
	c0 = A
	goto b0
fx:
	DD = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	DE = *(*int32)(unsafe.Add(a, _consts[1]))
	oD = Fn586(m, DE, l1, DD)
	a = m.M
	switch oD + 1 {
	case 0:
		c = oD
		goto b
	case 1:
		goto fR
	default:
	}
	bW = -1
	DF = *(*int32)(unsafe.Add(a, uint32(l0+780)))
	DG = Fn2158(m, l1, DF, b+300)
	a = m.M
	if DG < 0 {
		c = bW
		goto b
	}
	DH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if DH != 0 {
		goto fS
	}
	DI = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, DI, 16874353)
	a = m.M
	c = bW
	goto b
fy:
	n8 = 0
	gr = m.G0
	n9 = *(*int32)(unsafe.Add(a, _consts[1]))
	oa = *(*int32)(unsafe.Add(a, uint32(n9+788)))
	if uint32(oa) <= uint32(gr) {
		gs = n8
		goto b2
	}
	if uint32(gr) < uint32(oa+-16384) {
		gs = n8
		goto b2
	}
	Dd = Fn3723(m, n9, 16931865)
	a = m.M
	gs = base.B2i32(Dd != 0)
b2:
	m.G0 = gr
	if gs != 0 {
		goto a
	}
	De = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Df = Fn3546(m, l0, De, b+284, l3)
	a = m.M
	if Df != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c2 == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ob = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ob {
		goto at
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = oc
	if oc != 0 {
		goto at
	}
	Fn2144(m, c2)
	a = m.M
at:
	Dg = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	Dh = Fn2158(m, l1, Dg, b+300)
	a = m.M
	if Dh < 0 {
		c = c1
		goto b
	}
	od = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if od != 0 {
		gu = od
		goto fT
	}
	oe = 0
	of = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[5]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[6])))
	if c4 == of {
		goto fU
	}
	Di = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[6]))) = Di
	Dj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[7]))) = Dj + -1
	Fn2197(m, c4)
	a = m.M
	ae = c4
fV:
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = 0
	oh = *(*int32)(unsafe.Add(a, _consts[5]))
	oi = *(*int32)(unsafe.Add(a, uint32(oh+3836)))
	oj = oi + 4
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	gt = ae + -8
	*(*int32)(unsafe.Add(a, uint32(ok))) = gt
	ol = ae + -4
	Dk = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = ok | Dk&3
	*(*int32)(unsafe.Add(a, uint32(ae+16))) = oe
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = oe
	om = oh + 3824
	Dl = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(om))) = Dl + 1
	*(*int32)(unsafe.Add(a, uint32(gt))) = oi
	*(*int32)(unsafe.Add(a, uint32(oj))) = gt
	c5 = ae
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c5
	if c5 == 0 {
		c = c1
		goto b
	}
	gu = c5
fT:
	on = *(*int32)(unsafe.Add(a, uint32(gu+4)))
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(on+87))))
	if Dm&2 != 0 {
		goto fX
	}
	Dn = *(*int32)(unsafe.Add(a, _consts[0]))
	oo = *(*int32)(unsafe.Add(a, uint32(on+12)))
	op = Fn12692(m, oo, 46)
	a = m.M
	if op != 0 {
		goto fY
	}
	oq = oo
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oq
	Do = Fn4103(m, Dn, 16852852, b+96)
	a = m.M
	goto a
f0:
	c5 = of
	goto fW
fU:
	og = Fn4220(m, 20187664)
	a = m.M
	if og == 0 {
		goto f0
	}
	ae = og
	goto fV
fX:
	af = *(*int32)(unsafe.Add(a, uint32(gu+8)))
	if uint32(af) < 1073741825 {
		goto f1
	}
	Dp = Fn4137(m)
	a = m.M
	a4 = 0
au:
	if a4 == 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if af < 1 {
		goto f2
	}
	or = gx
	c6 = 0
	os = af
f3:
	Ds = *(*int32)(unsafe.Add(a, uint32(or+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Ds+c6)))
	ot = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ot {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ot + 1
f4:
	ou = 0
	gy = m.G0
	ov = *(*int32)(unsafe.Add(a, _consts[1]))
	ow = *(*int32)(unsafe.Add(a, uint32(ov+788)))
	if uint32(ow) <= uint32(gy) {
		gz = ou
		goto b3
	}
	if uint32(gy) < uint32(ow+-16384) {
		gz = ou
		goto b3
	}
	Dt = Fn3723(m, ov, 16931865)
	a = m.M
	gz = base.B2i32(Dt != 0)
b3:
	m.G0 = gy
	if gz != 0 {
		goto a
	}
	Du = Fn3590(m, l0, a5, b+280, l3)
	a = m.M
	ox = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ox {
		goto b4
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = oy
	if oy != 0 {
		goto b4
	}
	Fn2144(m, a5)
	a = m.M
b4:
	if Du != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Dv = *(*int32)(unsafe.Add(a, uint32(gA+8)))
	if af == Dv {
		goto f5
	}
	Dw = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Dw, 16883261)
	a = m.M
	goto a
fY:
	oq = op + 1
	goto fZ
f1:
	if af != 0 {
		goto f6
	}
	gv = 0
f7:
	if !(uint32(gv) < 4294967284) {
		Dq = Fn4137(m)
		a = m.M
		a4 = 0
		goto au
	}
	gw = gv + 12
	a3 = Fn4698(m, l3, gw)
	a = m.M
	if a3 != 0 {
		goto f8
	}
	Dr = Fn4137(m)
	a = m.M
	a4 = 0
	goto au
f6:
	gv = af<<2 + -4
	goto f7
f8:
	if gw == 0 {
		goto f9
	}
	base.MemoryFill(m, a3, int32(0), gw)
f9:
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = a3 + 8
	*(*int32)(unsafe.Add(a, uint32(a3))) = af
	a4 = a3
	goto au
t:
	oC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Dz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	DA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if oC != 0 {
		goto ga
	}
	DB = 0
	DC = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, DC, 16874238)
	a = m.M
	c8 = DB
b5:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c8
	if c8 != 0 {
		c = 0
		goto b
	}
	goto a
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oA {
		goto t
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = oB
	if oB != 0 {
		goto t
	}
	Fn2144(m, c7)
	a = m.M
	goto t
f2:
	if gx == 0 {
		goto t
	}
	c7 = gx
	goto b6
f5:
	Dx = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(a4+8+c6))) = Dx
	oz = os + -1
	if oz != 0 {
		or = gA
		c6 = c6 + 4
		os = oz
		goto f3
	}
	c7 = gA
	goto b6
ga:
	B = Fn4698(m, l3, 36)
	a = m.M
	if B == 0 {
		c8 = 0
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 10
	*(*int32)(unsafe.Add(a, uint32(B+32))) = DA
	*(*int32)(unsafe.Add(a, uint32(B+28))) = Dz
	*(*int32)(unsafe.Add(a, uint32(B+24))) = Dy
	*(*int32)(unsafe.Add(a, uint32(B+20))) = d
	*(*int32)(unsafe.Add(a, uint32(B+8))) = a4
	*(*int32)(unsafe.Add(a, uint32(B+4))) = oC
	c8 = B
	goto b5
fR:
	Ef = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	Eg = *(*int32)(unsafe.Add(a, _consts[1]))
	pg = Fn586(m, Eg, l1, Ef)
	a = m.M
	switch pg + 1 {
	case 0:
		c = pg
		goto b
	case 1:
		goto gb
	default:
	}
	dh = -1
	Eh = *(*int32)(unsafe.Add(a, uint32(l0+700)))
	Ei = Fn2158(m, l1, Eh, b+300)
	a = m.M
	if Ei < 0 {
		c = dh
		goto b
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Ej != 0 {
		goto gc
	}
	Ek = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Ek, 16873210)
	a = m.M
	c = dh
	goto b
fS:
	oE = 0
	gB = m.G0
	oF = *(*int32)(unsafe.Add(a, _consts[1]))
	oG = *(*int32)(unsafe.Add(a, uint32(oF+788)))
	if uint32(oG) <= uint32(gB) {
		gC = oE
		goto b7
	}
	if uint32(gB) < uint32(oG+-16384) {
		gC = oE
		goto b7
	}
	DJ = Fn3723(m, oF, 16931898)
	a = m.M
	gC = base.B2i32(DJ != 0)
b7:
	m.G0 = gB
	if gC != 0 {
		goto a
	}
	DK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	DL = Fn3546(m, l0, DK, b+284, l3)
	a = m.M
	if DL != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c9 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	oH = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oH {
		goto av
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = oI
	if oI != 0 {
		goto av
	}
	Fn2144(m, c9)
	a = m.M
av:
	DM = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	DN = Fn2158(m, l1, DM, b+300)
	a = m.M
	if DN < 0 {
		c = bW
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if a6 == 0 {
		goto gd
	}
	if a6 != 20198636 {
		goto ge
	}
gd:
	if a6 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oJ {
		goto aw
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oK
	if oK != 0 {
		goto aw
	}
	Fn2144(m, a6)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
u:
	DR = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	DS = Fn2158(m, l1, DR, b+300)
	a = m.M
	if DS < 0 {
		c = bW
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if oQ != 0 {
		gG = oQ
		goto gf
	}
	oR = 0
	oS = 0
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[6])))
	if dc == oS {
		goto gg
	}
	DT = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[6]))) = DT
	DU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[7]))) = DU + -1
	Fn2197(m, dc)
	a = m.M
	ag = dc
gh:
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = 0
	oU = *(*int32)(unsafe.Add(a, _consts[5]))
	oV = *(*int32)(unsafe.Add(a, uint32(oU+3836)))
	oW = oV + 4
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	gF = ag + -8
	*(*int32)(unsafe.Add(a, uint32(oX))) = gF
	oY = ag + -4
	DV = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = oX | DV&3
	*(*int32)(unsafe.Add(a, uint32(ag+16))) = oR
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = oR
	oZ = oU + 3824
	DW = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = DW + 1
	*(*int32)(unsafe.Add(a, uint32(gF))) = oV
	*(*int32)(unsafe.Add(a, uint32(oW))) = gF
	dd = ag
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dd
	if dd == 0 {
		c = bW
		goto b
	}
	gG = dd
gf:
	o0 = *(*int32)(unsafe.Add(a, uint32(gG+4)))
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(o0+87))))
	if DX&2 != 0 {
		goto gj
	}
	DY = *(*int32)(unsafe.Add(a, _consts[0]))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0+12)))
	o2 = Fn12692(m, o1, 46)
	a = m.M
	if o2 != 0 {
		goto gk
	}
	o3 = o1
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o3
	DZ = Fn4103(m, DY, 16852908, b+112)
	a = m.M
	goto a
ge:
	oL = 0
	gD = m.G0
	oM = *(*int32)(unsafe.Add(a, _consts[1]))
	oN = *(*int32)(unsafe.Add(a, uint32(oM+788)))
	if uint32(oN) <= uint32(gD) {
		gE = oL
		goto b8
	}
	if uint32(gD) < uint32(oN+-16384) {
		gE = oL
		goto b8
	}
	DO = Fn3723(m, oM, 16931898)
	a = m.M
	gE = base.B2i32(DO != 0)
b8:
	m.G0 = gD
	if gE != 0 {
		goto a
	}
	DP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	DQ = Fn3546(m, l0, DP, b+280, l3)
	a = m.M
	if DQ != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if da == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	oO = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < oO {
		goto u
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = oP
	if oP != 0 {
		goto u
	}
	Fn2144(m, da)
	a = m.M
	goto u
gm:
	dd = oS
	goto gi
gg:
	oT = Fn4220(m, 20187664)
	a = m.M
	if oT == 0 {
		goto gm
	}
	ag = oT
	goto gh
gj:
	ah = *(*int32)(unsafe.Add(a, uint32(gG+8)))
	if uint32(ah) < 1073741825 {
		goto gn
	}
	D0 = Fn4137(m)
	a = m.M
	a8 = 0
ax:
	if a8 == 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ah < 1 {
		goto gp
	}
	o4 = gJ
	de = 0
	o5 = ah
gq:
	D3 = *(*int32)(unsafe.Add(a, uint32(o4+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(D3+de)))
	o6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < o6 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = o6 + 1
gr:
	o7 = 0
	gK = m.G0
	o8 = *(*int32)(unsafe.Add(a, _consts[1]))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8+788)))
	if uint32(o9) <= uint32(gK) {
		gL = o7
		goto b9
	}
	if uint32(gK) < uint32(o9+-16384) {
		gL = o7
		goto b9
	}
	D4 = Fn3723(m, o8, 16931898)
	a = m.M
	gL = base.B2i32(D4 != 0)
b9:
	m.G0 = gK
	if gL != 0 {
		goto a
	}
	D5 = Fn3590(m, l0, a9, b+276, l3)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pa {
		goto ca
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pb
	if pb != 0 {
		goto ca
	}
	Fn2144(m, a9)
	a = m.M
ca:
	if D5 != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+300))
	D6 = *(*int32)(unsafe.Add(a, uint32(gM+8)))
	if ah == D6 {
		goto gs
	}
	D7 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D7, 16883318)
	a = m.M
	goto a
gk:
	o3 = o2 + 1
	goto gl
gn:
	if ah != 0 {
		goto gt
	}
	gH = 0
gu:
	if !(uint32(gH) < 4294967284) {
		D1 = Fn4137(m)
		a = m.M
		a8 = 0
		goto ax
	}
	gI = gH + 12
	a7 = Fn4698(m, l3, gI)
	a = m.M
	if a7 != 0 {
		goto gv
	}
	D2 = Fn4137(m)
	a = m.M
	a8 = 0
	goto ax
gt:
	gH = ah<<2 + -4
	goto gu
gv:
	if gI == 0 {
		goto gw
	}
	base.MemoryFill(m, a7, int32(0), gI)
gw:
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = a7 + 8
	*(*int32)(unsafe.Add(a, uint32(a7))) = ah
	a8 = a7
	goto ax
v:
	pf = *(*int32)(unsafe.Add(a, uint32(b)+284))
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Eb = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if pf != 0 {
		goto gx
	}
	Ed = 0
	Ee = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Ee, 16874316)
	a = m.M
	dg = Ed
cb:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dg
	if dg != 0 {
		c = 0
		goto b
	}
	goto a
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	pd = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < pd {
		goto v
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = pe
	if pe != 0 {
		goto v
	}
	Fn2144(m, df)
	a = m.M
	goto v
gp:
	if gJ == 0 {
		goto v
	}
	df = gJ
	goto cc
gs:
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(a8+8+de))) = D8
	pc = o5 + -1
	if pc != 0 {
		o4 = gM
		de = de + 4
		o5 = pc
		goto gq
	}
	df = gM
	goto cc
gx:
	l = Fn4698(m, l3, 36)
	a = m.M
	if l == 0 {
		dg = 0
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 11
	*(*int32)(unsafe.Add(a, uint32(l+32))) = Ec
	*(*int32)(unsafe.Add(a, uint32(l+28))) = Eb
	*(*int32)(unsafe.Add(a, uint32(l+24))) = Ea
	*(*int32)(unsafe.Add(a, uint32(l+20))) = d
	*(*int32)(unsafe.Add(a, uint32(l+12))) = a8
	*(*int32)(unsafe.Add(a, uint32(l+8))) = D9
	*(*int32)(unsafe.Add(a, uint32(l+4))) = pf
	dg = l
	goto cb
gb:
	EL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	EM = *(*int32)(unsafe.Add(a, _consts[1]))
	pM = Fn586(m, EM, l1, EL)
	a = m.M
	switch pM + 1 {
	case 0:
		c = pM
		goto b
	case 1:
		goto gy
	default:
	}
	pN = -1
	EN = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	EO = Fn2158(m, l1, EN, b+300)
	a = m.M
	if EO < 0 {
		c = pN
		goto b
	}
	EP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if EP != 0 {
		goto gz
	}
	EQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, EQ, 16796402)
	a = m.M
	c = pN
	goto b
gc:
	ph = 0
	gN = m.G0
	pi = *(*int32)(unsafe.Add(a, _consts[1]))
	pj = *(*int32)(unsafe.Add(a, uint32(pi+788)))
	if uint32(pj) <= uint32(gN) {
		gO = ph
		goto cd
	}
	if uint32(gN) < uint32(pj+-16384) {
		gO = ph
		goto cd
	}
	El = Fn3723(m, pi, 16931762)
	a = m.M
	gO = base.B2i32(El != 0)
cd:
	m.G0 = gN
	if gO != 0 {
		goto a
	}
	Em = *(*int32)(unsafe.Add(a, uint32(b)+300))
	En = Fn3546(m, l0, Em, b+284, l3)
	a = m.M
	if En != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if di == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	pk = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < pk {
		goto ay
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = pl
	if pl != 0 {
		goto ay
	}
	Fn2144(m, di)
	a = m.M
ay:
	Eo = *(*int32)(unsafe.Add(a, uint32(l0+744)))
	Ep = Fn2158(m, l1, Eo, b+300)
	a = m.M
	if Ep < 0 {
		c = dh
		goto b
	}
	pm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if pm != 0 {
		gQ = pm
		goto gA
	}
	pn = 0
	po = 0
	dj = *(*int32)(unsafe.Add(a, _consts[5]))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[6])))
	if dk == po {
		goto gB
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[6]))) = Eq
	Er = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[7]))) = Er + -1
	Fn2197(m, dk)
	a = m.M
	ai = dk
gC:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = 0
	pq = *(*int32)(unsafe.Add(a, _consts[5]))
	pr = *(*int32)(unsafe.Add(a, uint32(pq+3836)))
	ps = pr + 4
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	gP = ai + -8
	*(*int32)(unsafe.Add(a, uint32(pt))) = gP
	pu = ai + -4
	Es = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pt | Es&3
	*(*int32)(unsafe.Add(a, uint32(ai+16))) = pn
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = pn
	pv = pq + 3824
	Et = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = Et + 1
	*(*int32)(unsafe.Add(a, uint32(gP))) = pr
	*(*int32)(unsafe.Add(a, uint32(ps))) = gP
	dl = ai
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dl
	if dl == 0 {
		c = dh
		goto b
	}
	gQ = dl
gA:
	pw = *(*int32)(unsafe.Add(a, uint32(gQ+4)))
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(pw+87))))
	if Eu&2 != 0 {
		goto gE
	}
	Ev = *(*int32)(unsafe.Add(a, _consts[0]))
	px = *(*int32)(unsafe.Add(a, uint32(pw+12)))
	py = Fn12692(m, px, 46)
	a = m.M
	if py != 0 {
		goto gF
	}
	pz = px
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pz
	Ew = Fn4103(m, Ev, 16852734, b+128)
	a = m.M
	goto a
gH:
	dl = po
	goto gD
gB:
	pp = Fn4220(m, 20187664)
	a = m.M
	if pp == 0 {
		goto gH
	}
	ai = pp
	goto gC
gE:
	aj = *(*int32)(unsafe.Add(a, uint32(gQ+8)))
	if uint32(aj) < 1073741825 {
		goto gI
	}
	Ex = Fn4137(m)
	a = m.M
	bb = 0
az:
	if bb == 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if aj < 1 {
		goto gJ
	}
	pA = gT
	dm = 0
	pB = aj
gK:
	EA = *(*int32)(unsafe.Add(a, uint32(pA+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(EA+dm)))
	pC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pC {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = pC + 1
gL:
	pD = 0
	gU = m.G0
	pE = *(*int32)(unsafe.Add(a, _consts[1]))
	pF = *(*int32)(unsafe.Add(a, uint32(pE+788)))
	if uint32(pF) <= uint32(gU) {
		gV = pD
		goto ce
	}
	if uint32(gU) < uint32(pF+-16384) {
		gV = pD
		goto ce
	}
	EB = Fn3723(m, pE, 16931762)
	a = m.M
	gV = base.B2i32(EB != 0)
ce:
	m.G0 = gU
	if gV != 0 {
		goto a
	}
	EC = Fn3590(m, l0, bc, b+280, l3)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pG {
		goto cf
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pH
	if pH != 0 {
		goto cf
	}
	Fn2144(m, bc)
	a = m.M
cf:
	if EC != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ED = *(*int32)(unsafe.Add(a, uint32(gW+8)))
	if aj == ED {
		goto gM
	}
	EE = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, EE, 16883141)
	a = m.M
	goto a
gF:
	pz = py + 1
	goto gG
gI:
	if aj != 0 {
		goto gN
	}
	gR = 0
gO:
	if !(uint32(gR) < 4294967284) {
		Ey = Fn4137(m)
		a = m.M
		bb = 0
		goto az
	}
	gS = gR + 12
	ba = Fn4698(m, l3, gS)
	a = m.M
	if ba != 0 {
		goto gP
	}
	Ez = Fn4137(m)
	a = m.M
	bb = 0
	goto az
gN:
	gR = aj<<2 + -4
	goto gO
gP:
	if gS == 0 {
		goto gQ
	}
	base.MemoryFill(m, ba, int32(0), gS)
gQ:
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = ba + 8
	*(*int32)(unsafe.Add(a, uint32(ba))) = aj
	bb = ba
	goto az
w:
	pL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	EG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	EH = *(*int32)(unsafe.Add(a, uint32(b)+292))
	EI = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if pL != 0 {
		goto gR
	}
	EJ = 0
	EK = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, EK, 16873169)
	a = m.M
	do = EJ
cg:
	*(*int32)(unsafe.Add(a, uint32(l2))) = do
	if do != 0 {
		c = 0
		goto b
	}
	goto a
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	pJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < pJ {
		goto w
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = pK
	if pK != 0 {
		goto w
	}
	Fn2144(m, dn)
	a = m.M
	goto w
gJ:
	if gT == 0 {
		goto w
	}
	dn = gT
	goto ch
gM:
	EF = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(bb+8+dm))) = EF
	pI = pB + -1
	if pI != 0 {
		pA = gW
		dm = dm + 4
		pB = pI
		goto gK
	}
	dn = gW
	goto ch
gR:
	C = Fn4698(m, l3, 36)
	a = m.M
	if C == 0 {
		do = 0
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 12
	*(*int32)(unsafe.Add(a, uint32(C+32))) = EI
	*(*int32)(unsafe.Add(a, uint32(C+28))) = EH
	*(*int32)(unsafe.Add(a, uint32(C+24))) = EG
	*(*int32)(unsafe.Add(a, uint32(C+20))) = d
	*(*int32)(unsafe.Add(a, uint32(C+8))) = bb
	*(*int32)(unsafe.Add(a, uint32(C+4))) = pL
	do = C
	goto cg
gy:
	EZ = *(*int32)(unsafe.Add(a, uint32(l0+560)))
	E0 = *(*int32)(unsafe.Add(a, _consts[1]))
	pU = Fn586(m, E0, l1, EZ)
	a = m.M
	switch pU + 1 {
	case 0:
		c = pU
		goto b
	case 1:
		goto gS
	default:
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	E2 = Fn2158(m, l1, E1, b+300)
	a = m.M
	if 0 <= E2 {
		goto gT
	}
	c = -1
	goto b
gz:
	pO = 0
	gX = m.G0
	pP = *(*int32)(unsafe.Add(a, _consts[1]))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP+788)))
	if uint32(pQ) <= uint32(gX) {
		gY = pO
		goto ci
	}
	if uint32(gX) < uint32(pQ+-16384) {
		gY = pO
		goto ci
	}
	ER = Fn3723(m, pP, 16931060)
	a = m.M
	gY = base.B2i32(ER != 0)
ci:
	m.G0 = gX
	if gY != 0 {
		goto a
	}
	ES = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ET = Fn3546(m, l0, ES, b+284, l3)
	a = m.M
	if ET != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dp == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	pR = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < pR {
		goto aA
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = pS
	if pS != 0 {
		goto aA
	}
	Fn2144(m, dp)
	a = m.M
aA:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	EU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	EV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	EW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if pT != 0 {
		goto gU
	}
	EX = 0
	EY = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, EY, 16796366)
	a = m.M
	dq = EX
cj:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dq
	if dq != 0 {
		c = 0
		goto b
	}
	goto a
gU:
	Q = Fn4698(m, l3, 36)
	a = m.M
	if Q == 0 {
		dq = 0
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 13
	*(*int32)(unsafe.Add(a, uint32(Q+32))) = EW
	*(*int32)(unsafe.Add(a, uint32(Q+28))) = EV
	*(*int32)(unsafe.Add(a, uint32(Q+24))) = EU
	*(*int32)(unsafe.Add(a, uint32(Q+20))) = d
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = pT
	dq = Q
	goto cj
gS:
	Fe = *(*int32)(unsafe.Add(a, uint32(l0+556)))
	Ff = *(*int32)(unsafe.Add(a, _consts[1]))
	qd = Fn586(m, Ff, l1, Fe)
	a = m.M
	switch qd + 1 {
	case 0:
		c = qd
		goto b
	case 1:
		goto gV
	default:
	}
	qe = -1
	Fg = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	Fh = Fn2158(m, l1, Fg, b+300)
	a = m.M
	if Fh < 0 {
		c = qe
		goto b
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Fi != 0 {
		goto gW
	}
	Fj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Fj, 16891418)
	a = m.M
	c = qe
	goto b
gT:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bd == 0 {
		goto gX
	}
	if bd != 20198636 {
		goto gY
	}
gX:
	if bd == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	pV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pV {
		goto aB
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pW
	if pW != 0 {
		goto aB
	}
	Fn2144(m, bd)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
x:
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	p2 = 4
	bX = *(*int32)(unsafe.Add(a, uint32(l3+p2)))
	p3 = *(*int32)(unsafe.Add(a, uint32(bX+p2)))
	p4 = 40
	p5 = p3 + p4
	Fa = *(*int32)(unsafe.Add(a, uint32(bX)))
	if uint32(Fa) < uint32(p5) {
		goto gZ
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	p7 = bX
	p8 = p3
	p9 = p5
	qa = Fb
g0:
	*(*int32)(unsafe.Add(a, uint32(p7+4))) = p9
	qb = qa + p8
	if qb != 0 {
		goto g1
	}
g2:
	Fc = Fn4137(m)
	a = m.M
	E = Fc
g3:
	if E == 0 {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = E9
	*(*int32)(unsafe.Add(a, uint32(E))) = 14
	*(*int32)(unsafe.Add(a, uint32(E+32))) = E6
	*(*int32)(unsafe.Add(a, uint32(E+28))) = E7
	*(*int32)(unsafe.Add(a, uint32(E+24))) = E8
	*(*int32)(unsafe.Add(a, uint32(E+20))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	c = 0
	goto b
gY:
	pX = 0
	gZ = m.G0
	pY = *(*int32)(unsafe.Add(a, _consts[1]))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY+788)))
	if uint32(pZ) <= uint32(gZ) {
		g0 = pX
		goto ck
	}
	if uint32(gZ) < uint32(pZ+-16384) {
		g0 = pX
		goto ck
	}
	E3 = Fn3723(m, pY, 16933509)
	a = m.M
	g0 = base.B2i32(E3 != 0)
ck:
	m.G0 = gZ
	if g0 != 0 {
		goto a
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	E5 = Fn3546(m, l0, E4, b+284, l3)
	a = m.M
	if E5 != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dr == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < p0 {
		goto x
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = p1
	if p1 != 0 {
		goto x
	}
	Fn2144(m, dr)
	a = m.M
	goto x
g4:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
g1:
	Fd = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	qc = *(*int32)(unsafe.Add(a, uint32(Fd+8)))
	if qc == 0 {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = qc
g5:
	E = qb
	goto g3
gZ:
	D = Fn2362(m, 8208)
	a = m.M
	if D == 0 {
		goto g2
	}
	p6 = 8
	*(*int32)(unsafe.Add(a, uint32(D+p6))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = 8192
	g1 = D + 16
	*(*int32)(unsafe.Add(a, uint32(D+12))) = g1
	*(*int32)(unsafe.Add(a, uint32(bX+p6))) = D
	g2 = (D+23)&-8 - g1
	*(*int32)(unsafe.Add(a, uint32(D+4))) = g2
	p7 = D
	p8 = g2
	p9 = g2 + p4
	qa = g1
	goto g0
gV:
	Fs = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	Ft = *(*int32)(unsafe.Add(a, _consts[1]))
	ql = Fn586(m, Ft, l1, Fs)
	a = m.M
	switch ql + 1 {
	case 0:
		c = ql
		goto b
	case 1:
		goto g6
	default:
	}
	be = -1
	Fu = *(*int32)(unsafe.Add(a, uint32(l0+820)))
	Fv = Fn2158(m, l1, Fu, b+300)
	a = m.M
	if Fv < 0 {
		c = be
		goto b
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Fw != 0 {
		goto g7
	}
	Fx = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Fx, 16916698)
	a = m.M
	c = be
	goto b
gW:
	qf = 0
	g3 = m.G0
	qg = *(*int32)(unsafe.Add(a, _consts[1]))
	qh = *(*int32)(unsafe.Add(a, uint32(qg+788)))
	if uint32(qh) <= uint32(g3) {
		g4 = qf
		goto cl
	}
	if uint32(g3) < uint32(qh+-16384) {
		g4 = qf
		goto cl
	}
	Fk = Fn3723(m, qg, 16932385)
	a = m.M
	g4 = base.B2i32(Fk != 0)
cl:
	m.G0 = g3
	if g4 != 0 {
		goto a
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fm = Fn3546(m, l0, Fl, b+284, l3)
	a = m.M
	if Fm != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ds == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	qi = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qi {
		goto aC
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = qj
	if qj != 0 {
		goto aC
	}
	Fn2144(m, ds)
	a = m.M
aC:
	qk = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fp = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if qk != 0 {
		goto g8
	}
	Fq = 0
	Fr = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Fr, 16891378)
	a = m.M
	dt = Fq
cm:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dt
	if dt != 0 {
		c = 0
		goto b
	}
	goto a
g8:
	R = Fn4698(m, l3, 36)
	a = m.M
	if R == 0 {
		dt = 0
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 15
	*(*int32)(unsafe.Add(a, uint32(R+32))) = Fp
	*(*int32)(unsafe.Add(a, uint32(R+28))) = Fo
	*(*int32)(unsafe.Add(a, uint32(R+24))) = Fn
	*(*int32)(unsafe.Add(a, uint32(R+20))) = d
	*(*int32)(unsafe.Add(a, uint32(R+4))) = qk
	dt = R
	goto cm
g6:
	Gg = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	Gh = *(*int32)(unsafe.Add(a, _consts[1]))
	rg = Fn586(m, Gh, l1, Gg)
	a = m.M
	switch rg + 1 {
	case 0:
		c = rg
		goto b
	case 1:
		goto g9
	default:
	}
	bl = -1
	Gi = *(*int32)(unsafe.Add(a, uint32(l0+740)))
	Gj = Fn2158(m, l1, Gi, b+300)
	a = m.M
	if Gj < 0 {
		c = bl
		goto b
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Gk != 0 {
		goto ha
	}
	Gl = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Gl, 16893374)
	a = m.M
	c = bl
	goto b
g7:
	qm = 0
	g5 = m.G0
	qn = *(*int32)(unsafe.Add(a, _consts[1]))
	qo = *(*int32)(unsafe.Add(a, uint32(qn+788)))
	if uint32(qo) <= uint32(g5) {
		g6 = qm
		goto cn
	}
	if uint32(g5) < uint32(qo+-16384) {
		g6 = qm
		goto cn
	}
	Fy = Fn3723(m, qn, 16933173)
	a = m.M
	g6 = base.B2i32(Fy != 0)
cn:
	m.G0 = g5
	if g6 != 0 {
		goto a
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(b)+300))
	FA = Fn3546(m, l0, Fz, b+284, l3)
	a = m.M
	if FA != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if du == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < qp {
		goto aD
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = qq
	if qq != 0 {
		goto aD
	}
	Fn2144(m, du)
	a = m.M
aD:
	FB = *(*int32)(unsafe.Add(a, uint32(l0+872)))
	FC = Fn2158(m, l1, FB, b+300)
	a = m.M
	if FC < 0 {
		c = be
		goto b
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if qr != 0 {
		g8 = qr
		goto hb
	}
	qs = 0
	qt = 0
	dv = *(*int32)(unsafe.Add(a, _consts[5]))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[6])))
	if dw == qt {
		goto hc
	}
	FD = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[6]))) = FD
	FE = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[7]))) = FE + -1
	Fn2197(m, dw)
	a = m.M
	ak = dw
hd:
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = 0
	qv = *(*int32)(unsafe.Add(a, _consts[5]))
	qw = *(*int32)(unsafe.Add(a, uint32(qv+3836)))
	qx = qw + 4
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	g7 = ak + -8
	*(*int32)(unsafe.Add(a, uint32(qy))) = g7
	qz = ak + -4
	FF = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qy | FF&3
	*(*int32)(unsafe.Add(a, uint32(ak+16))) = qs
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = qs
	qA = qv + 3824
	FG = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = FG + 1
	*(*int32)(unsafe.Add(a, uint32(g7))) = qw
	*(*int32)(unsafe.Add(a, uint32(qx))) = g7
	dx = ak
he:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dx
	if dx == 0 {
		c = be
		goto b
	}
	g8 = dx
hb:
	qB = *(*int32)(unsafe.Add(a, uint32(g8+4)))
	FH = int32(*(*uint8)(unsafe.Add(a, uint32(qB+87))))
	if FH&2 != 0 {
		goto hf
	}
	FI = *(*int32)(unsafe.Add(a, _consts[0]))
	qC = *(*int32)(unsafe.Add(a, uint32(qB+12)))
	qD = Fn12692(m, qC, 46)
	a = m.M
	if qD != 0 {
		goto hg
	}
	qE = qC
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = qE
	FJ = Fn4103(m, FI, 16853126, b+144)
	a = m.M
	goto a
hi:
	dx = qt
	goto he
hc:
	qu = Fn4220(m, 20187664)
	a = m.M
	if qu == 0 {
		goto hi
	}
	ak = qu
	goto hd
hf:
	al = *(*int32)(unsafe.Add(a, uint32(g8+8)))
	if uint32(al) < 1073741825 {
		goto hj
	}
	FK = Fn4137(m)
	a = m.M
	bg = 0
aE:
	if bg == 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if al < 1 {
		goto hk
	}
	qF = hb
	dy = 0
	qG = al
hl:
	FN = *(*int32)(unsafe.Add(a, uint32(qF+12)))
	bh = *(*int32)(unsafe.Add(a, uint32(FN+dy)))
	qH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qH {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = qH + 1
hm:
	qI = 0
	hc = m.G0
	qJ = *(*int32)(unsafe.Add(a, _consts[1]))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ+788)))
	if uint32(qK) <= uint32(hc) {
		hd = qI
		goto co
	}
	if uint32(hc) < uint32(qK+-16384) {
		hd = qI
		goto co
	}
	FO = Fn3723(m, qJ, 16933173)
	a = m.M
	hd = base.B2i32(FO != 0)
co:
	m.G0 = hc
	if hd != 0 {
		goto a
	}
	FP = Fn3591(m, l0, bh, b+280)
	a = m.M
	qL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qL {
		goto cp
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qM
	if qM != 0 {
		goto cp
	}
	Fn2144(m, bh)
	a = m.M
cp:
	if FP != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+300))
	FQ = *(*int32)(unsafe.Add(a, uint32(he+8)))
	if al == FQ {
		goto hn
	}
	FR = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, FR, 16883540)
	a = m.M
	goto a
hg:
	qE = qD + 1
	goto hh
hj:
	if al != 0 {
		goto ho
	}
	g9 = 0
hp:
	if !(uint32(g9) < 4294967284) {
		FL = Fn4137(m)
		a = m.M
		bg = 0
		goto aE
	}
	ha = g9 + 12
	bf = Fn4698(m, l3, ha)
	a = m.M
	if bf != 0 {
		goto hq
	}
	FM = Fn4137(m)
	a = m.M
	bg = 0
	goto aE
ho:
	g9 = al<<2 + -4
	goto hp
hq:
	if ha == 0 {
		goto hr
	}
	base.MemoryFill(m, bf, int32(0), ha)
hr:
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = bf + 8
	*(*int32)(unsafe.Add(a, uint32(bf))) = al
	bg = bf
	goto aE
y:
	FT = *(*int32)(unsafe.Add(a, uint32(l0+668)))
	FU = Fn2158(m, l1, FT, b+300)
	a = m.M
	if FU < 0 {
		c = be
		goto b
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if qQ != 0 {
		hg = qQ
		goto hs
	}
	qR = 0
	qS = 0
	dA = *(*int32)(unsafe.Add(a, _consts[5]))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[6])))
	if dB == qS {
		goto ht
	}
	FV = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[6]))) = FV
	FW = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[7]))) = FW + -1
	Fn2197(m, dB)
	a = m.M
	am = dB
hu:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = 0
	qU = *(*int32)(unsafe.Add(a, _consts[5]))
	qV = *(*int32)(unsafe.Add(a, uint32(qU+3836)))
	qW = qV + 4
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	hf = am + -8
	*(*int32)(unsafe.Add(a, uint32(qX))) = hf
	qY = am + -4
	FX = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = qX | FX&3
	*(*int32)(unsafe.Add(a, uint32(am+16))) = qR
	*(*int32)(unsafe.Add(a, uint32(am+8))) = qR
	qZ = qU + 3824
	FY = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = FY + 1
	*(*int32)(unsafe.Add(a, uint32(hf))) = qV
	*(*int32)(unsafe.Add(a, uint32(qW))) = hf
	dC = am
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dC
	if dC == 0 {
		c = be
		goto b
	}
	hg = dC
hs:
	q0 = *(*int32)(unsafe.Add(a, uint32(hg+4)))
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(q0+87))))
	if FZ&2 != 0 {
		goto hw
	}
	F0 = *(*int32)(unsafe.Add(a, _consts[0]))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0+12)))
	q2 = Fn12692(m, q1, 46)
	a = m.M
	if q2 != 0 {
		goto hx
	}
	q3 = q1
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q3
	F1 = Fn4103(m, F0, 16852965, b+160)
	a = m.M
	goto a
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	qO = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qO {
		goto y
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = qP
	if qP != 0 {
		goto y
	}
	Fn2144(m, dz)
	a = m.M
	goto y
hk:
	if hb == 0 {
		goto y
	}
	dz = hb
	goto cq
hn:
	FS = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(bg+8+dy))) = FS
	qN = qG + -1
	if qN != 0 {
		qF = he
		dy = dy + 4
		qG = qN
		goto hl
	}
	dz = he
	goto cq
hz:
	dC = qS
	goto hv
ht:
	qT = Fn4220(m, 20187664)
	a = m.M
	if qT == 0 {
		goto hz
	}
	am = qT
	goto hu
hw:
	an = *(*int32)(unsafe.Add(a, uint32(hg+8)))
	if uint32(an) < 1073741825 {
		goto hA
	}
	F2 = Fn4137(m)
	a = m.M
	bj = 0
aF:
	if bj == 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if an < 1 {
		goto hB
	}
	q4 = hj
	dD = 0
	q5 = an
hC:
	F5 = *(*int32)(unsafe.Add(a, uint32(q4+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(F5+dD)))
	q6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < q6 {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = q6 + 1
hD:
	q7 = 0
	hk = m.G0
	q8 = *(*int32)(unsafe.Add(a, _consts[1]))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8+788)))
	if uint32(q9) <= uint32(hk) {
		hl = q7
		goto cr
	}
	if uint32(hk) < uint32(q9+-16384) {
		hl = q7
		goto cr
	}
	F6 = Fn3723(m, q8, 16933173)
	a = m.M
	hl = base.B2i32(F6 != 0)
cr:
	m.G0 = hk
	if hl != 0 {
		goto a
	}
	F7 = Fn3546(m, l0, bk, b+280, l3)
	a = m.M
	ra = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ra {
		goto cs
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = rb
	if rb != 0 {
		goto cs
	}
	Fn2144(m, bk)
	a = m.M
cs:
	if F7 != 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	F8 = *(*int32)(unsafe.Add(a, uint32(hm+8)))
	if an == F8 {
		goto hE
	}
	F9 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, F9, 16883376)
	a = m.M
	goto a
hx:
	q3 = q2 + 1
	goto hy
hA:
	if an != 0 {
		goto hF
	}
	hh = 0
hG:
	if !(uint32(hh) < 4294967284) {
		F3 = Fn4137(m)
		a = m.M
		bj = 0
		goto aF
	}
	hi = hh + 12
	bi = Fn4698(m, l3, hi)
	a = m.M
	if bi != 0 {
		goto hH
	}
	F4 = Fn4137(m)
	a = m.M
	bj = 0
	goto aF
hF:
	hh = an<<2 + -4
	goto hG
hH:
	if hi == 0 {
		goto hI
	}
	base.MemoryFill(m, bi, int32(0), hi)
hI:
	*(*int32)(unsafe.Add(a, uint32(bi+4))) = bi + 8
	*(*int32)(unsafe.Add(a, uint32(bi))) = an
	bj = bi
	goto aF
z:
	rf = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Gc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if rf != 0 {
		goto hJ
	}
	Ge = 0
	Gf = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Gf, 16916661)
	a = m.M
	dF = Ge
ct:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dF
	if dF != 0 {
		c = 0
		goto b
	}
	goto a
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	rd = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < rd {
		goto z
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = re
	if re != 0 {
		goto z
	}
	Fn2144(m, dE)
	a = m.M
	goto z
hB:
	if hj == 0 {
		goto z
	}
	dE = hj
	goto cu
hE:
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(bj+8+dD))) = Ga
	rc = q5 + -1
	if rc != 0 {
		q4 = hm
		dD = dD + 4
		q5 = rc
		goto hC
	}
	dE = hm
	goto cu
hJ:
	n = Fn4698(m, l3, 36)
	a = m.M
	if n == 0 {
		dF = 0
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 16
	*(*int32)(unsafe.Add(a, uint32(n+32))) = Gd
	*(*int32)(unsafe.Add(a, uint32(n+28))) = Gc
	*(*int32)(unsafe.Add(a, uint32(n+24))) = Gb
	*(*int32)(unsafe.Add(a, uint32(n+20))) = d
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bj
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(n+4))) = rf
	dF = n
	goto ct
g9:
	G5 = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	G6 = *(*int32)(unsafe.Add(a, _consts[1]))
	sb = Fn586(m, G6, l1, G5)
	a = m.M
	switch sb + 1 {
	case 0:
		c = sb
		goto b
	case 1:
		goto hK
	default:
	}
	dS = -1
	G7 = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	G8 = Fn2158(m, l1, G7, b+300)
	a = m.M
	if G8 < 0 {
		c = dS
		goto b
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if G9 != 0 {
		goto hL
	}
	xI = 16912411
	goto bn
ha:
	rh = 0
	hn = m.G0
	ri = *(*int32)(unsafe.Add(a, _consts[1]))
	rj = *(*int32)(unsafe.Add(a, uint32(ri+788)))
	if uint32(rj) <= uint32(hn) {
		ho = rh
		goto cv
	}
	if uint32(hn) < uint32(rj+-16384) {
		ho = rh
		goto cv
	}
	Gm = Fn3723(m, ri, 16932490)
	a = m.M
	ho = base.B2i32(Gm != 0)
cv:
	m.G0 = hn
	if ho != 0 {
		goto a
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Go = Fn3546(m, l0, Gn, b+284, l3)
	a = m.M
	if Go != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dG == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	rk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < rk {
		goto aG
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = rl
	if rl != 0 {
		goto aG
	}
	Fn2144(m, dG)
	a = m.M
aG:
	Gp = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	Gq = Fn2158(m, l1, Gp, b+300)
	a = m.M
	if Gq < 0 {
		c = bl
		goto b
	}
	rm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if rm != 0 {
		hq = rm
		goto hM
	}
	rn = 0
	ro = 0
	dH = *(*int32)(unsafe.Add(a, _consts[5]))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[6])))
	if dI == ro {
		goto hN
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[6]))) = Gr
	Gs = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[7]))) = Gs + -1
	Fn2197(m, dI)
	a = m.M
	ao = dI
hO:
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = 0
	rq = *(*int32)(unsafe.Add(a, _consts[5]))
	rr = *(*int32)(unsafe.Add(a, uint32(rq+3836)))
	rs = rr + 4
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	hp = ao + -8
	*(*int32)(unsafe.Add(a, uint32(rt))) = hp
	ru = ao + -4
	Gt = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rt | Gt&3
	*(*int32)(unsafe.Add(a, uint32(ao+16))) = rn
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = rn
	rv = rq + 3824
	Gu = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = Gu + 1
	*(*int32)(unsafe.Add(a, uint32(hp))) = rr
	*(*int32)(unsafe.Add(a, uint32(rs))) = hp
	dJ = ao
hP:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dJ
	if dJ == 0 {
		c = bl
		goto b
	}
	hq = dJ
hM:
	rw = *(*int32)(unsafe.Add(a, uint32(hq+4)))
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(rw+87))))
	if Gv&2 != 0 {
		goto hQ
	}
	Gw = *(*int32)(unsafe.Add(a, _consts[0]))
	rx = *(*int32)(unsafe.Add(a, uint32(rw+12)))
	ry = Fn12692(m, rx, 46)
	a = m.M
	if ry != 0 {
		goto hR
	}
	rz = rx
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = rz
	Gx = Fn4103(m, Gw, 16853871, b+176)
	a = m.M
	goto a
hT:
	dJ = ro
	goto hP
hN:
	rp = Fn4220(m, 20187664)
	a = m.M
	if rp == 0 {
		goto hT
	}
	ao = rp
	goto hO
hQ:
	ap = *(*int32)(unsafe.Add(a, uint32(hq+8)))
	if uint32(ap) < 1073741825 {
		goto hU
	}
	Gy = Fn4137(m)
	a = m.M
	bn = 0
aH:
	if bn == 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ap < 1 {
		goto hV
	}
	rA = ht
	dK = 0
	rB = ap
hW:
	GB = *(*int32)(unsafe.Add(a, uint32(rA+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(GB+dK)))
	rC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < rC {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = rC + 1
hX:
	rD = 0
	hu = m.G0
	rE = *(*int32)(unsafe.Add(a, _consts[1]))
	rF = *(*int32)(unsafe.Add(a, uint32(rE+788)))
	if uint32(rF) <= uint32(hu) {
		hv = rD
		goto cw
	}
	if uint32(hu) < uint32(rF+-16384) {
		hv = rD
		goto cw
	}
	GC = Fn3723(m, rE, 16932490)
	a = m.M
	hv = base.B2i32(GC != 0)
cw:
	m.G0 = hu
	if hv != 0 {
		goto a
	}
	GD = Fn3546(m, l0, bo, b+280, l3)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < rG {
		goto cx
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = rH
	if rH != 0 {
		goto cx
	}
	Fn2144(m, bo)
	a = m.M
cx:
	if GD != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+300))
	GE = *(*int32)(unsafe.Add(a, uint32(hw+8)))
	if ap == GE {
		goto hY
	}
	GF = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, GF, 16884298)
	a = m.M
	goto a
hR:
	rz = ry + 1
	goto hS
hU:
	if ap != 0 {
		goto hZ
	}
	hr = 0
h0:
	if !(uint32(hr) < 4294967284) {
		Gz = Fn4137(m)
		a = m.M
		bn = 0
		goto aH
	}
	hs = hr + 12
	bm = Fn4698(m, l3, hs)
	a = m.M
	if bm != 0 {
		goto h1
	}
	GA = Fn4137(m)
	a = m.M
	bn = 0
	goto aH
hZ:
	hr = ap<<2 + -4
	goto h0
h1:
	if hs == 0 {
		goto h2
	}
	base.MemoryFill(m, bm, int32(0), hs)
h2:
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = bm + 8
	*(*int32)(unsafe.Add(a, uint32(bm))) = ap
	bn = bm
	goto aH
A:
	GH = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	GI = Fn2158(m, l1, GH, b+300)
	a = m.M
	if GI < 0 {
		c = bl
		goto b
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if rL != 0 {
		hy = rL
		goto h3
	}
	rM = 0
	rN = 0
	dM = *(*int32)(unsafe.Add(a, _consts[5]))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[6])))
	if dN == rN {
		goto h4
	}
	GJ = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[6]))) = GJ
	GK = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[7]))) = GK + -1
	Fn2197(m, dN)
	a = m.M
	aq = dN
h5:
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = 0
	rP = *(*int32)(unsafe.Add(a, _consts[5]))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP+3836)))
	rR = rQ + 4
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	hx = aq + -8
	*(*int32)(unsafe.Add(a, uint32(rS))) = hx
	rT = aq + -4
	GL = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rS | GL&3
	*(*int32)(unsafe.Add(a, uint32(aq+16))) = rM
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = rM
	rU = rP + 3824
	GM = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = GM + 1
	*(*int32)(unsafe.Add(a, uint32(hx))) = rQ
	*(*int32)(unsafe.Add(a, uint32(rR))) = hx
	dO = aq
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dO
	if dO == 0 {
		c = bl
		goto b
	}
	hy = dO
h3:
	rV = *(*int32)(unsafe.Add(a, uint32(hy+4)))
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(rV+87))))
	if GN&2 != 0 {
		goto h7
	}
	GO = *(*int32)(unsafe.Add(a, _consts[0]))
	rW = *(*int32)(unsafe.Add(a, uint32(rV+12)))
	rX = Fn12692(m, rW, 46)
	a = m.M
	if rX != 0 {
		goto h8
	}
	rY = rW
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rY
	GP = Fn4103(m, GO, 16854606, b+192)
	a = m.M
	goto a
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < rJ {
		goto A
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = rK
	if rK != 0 {
		goto A
	}
	Fn2144(m, dL)
	a = m.M
	goto A
hV:
	if ht == 0 {
		goto A
	}
	dL = ht
	goto cy
hY:
	GG = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(bn+8+dK))) = GG
	rI = rB + -1
	if rI != 0 {
		rA = hw
		dK = dK + 4
		rB = rI
		goto hW
	}
	dL = hw
	goto cy
ia:
	dO = rN
	goto h6
h4:
	rO = Fn4220(m, 20187664)
	a = m.M
	if rO == 0 {
		goto ia
	}
	aq = rO
	goto h5
h7:
	ar = *(*int32)(unsafe.Add(a, uint32(hy+8)))
	if uint32(ar) < 1073741825 {
		goto ib
	}
	GQ = Fn4137(m)
	a = m.M
	bq = 0
aI:
	if bq == 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ar < 1 {
		goto ic
	}
	rZ = hB
	dP = 0
	r0 = ar
id:
	GT = *(*int32)(unsafe.Add(a, uint32(rZ+12)))
	br = *(*int32)(unsafe.Add(a, uint32(GT+dP)))
	r1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < r1 {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = r1 + 1
ie:
	r2 = 0
	hC = m.G0
	r3 = *(*int32)(unsafe.Add(a, _consts[1]))
	r4 = *(*int32)(unsafe.Add(a, uint32(r3+788)))
	if uint32(r4) <= uint32(hC) {
		hD = r2
		goto cz
	}
	if uint32(hC) < uint32(r4+-16384) {
		hD = r2
		goto cz
	}
	GU = Fn3723(m, r3, 16932490)
	a = m.M
	hD = base.B2i32(GU != 0)
cz:
	m.G0 = hC
	if hD != 0 {
		goto a
	}
	GV = Fn3582(m, l0, br, b+280, l3)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < r5 {
		goto cA
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = r6
	if r6 != 0 {
		goto cA
	}
	Fn2144(m, br)
	a = m.M
cA:
	if GV != 0 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	GW = *(*int32)(unsafe.Add(a, uint32(hE+8)))
	if ar == GW {
		goto ig
	}
	GX = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, GX, 16885047)
	a = m.M
	goto a
h8:
	rY = rX + 1
	goto h9
ib:
	if ar != 0 {
		goto ih
	}
	hz = 0
ii:
	if !(uint32(hz) < 4294967284) {
		GR = Fn4137(m)
		a = m.M
		bq = 0
		goto aI
	}
	hA = hz + 12
	bp = Fn4698(m, l3, hA)
	a = m.M
	if bp != 0 {
		goto ij
	}
	GS = Fn4137(m)
	a = m.M
	bq = 0
	goto aI
ih:
	hz = ar<<2 + -4
	goto ii
ij:
	if hA == 0 {
		goto ik
	}
	base.MemoryFill(m, bp, int32(0), hA)
ik:
	*(*int32)(unsafe.Add(a, uint32(bp+4))) = bp + 8
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar
	bq = bp
	goto aI
B:
	sa = *(*int32)(unsafe.Add(a, uint32(b)+284))
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	G1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	G2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if sa != 0 {
		goto il
	}
	G3 = 0
	G4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, G4, 16893340)
	a = m.M
	dR = G3
cB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dR
	if dR != 0 {
		c = 0
		goto b
	}
	goto a
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	r8 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < r8 {
		goto B
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = r9
	if r9 != 0 {
		goto B
	}
	Fn2144(m, dQ)
	a = m.M
	goto B
ic:
	if hB == 0 {
		goto B
	}
	dQ = hB
	goto cC
ig:
	GY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(bq+8+dP))) = GY
	r7 = r0 + -1
	if r7 != 0 {
		rZ = hE
		dP = dP + 4
		r0 = r7
		goto id
	}
	dQ = hE
	goto cC
il:
	o = Fn4698(m, l3, 36)
	a = m.M
	if o == 0 {
		dR = 0
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 17
	*(*int32)(unsafe.Add(a, uint32(o+32))) = G2
	*(*int32)(unsafe.Add(a, uint32(o+28))) = G1
	*(*int32)(unsafe.Add(a, uint32(o+24))) = GZ
	*(*int32)(unsafe.Add(a, uint32(o+20))) = d
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bq
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(o+4))) = sa
	dR = o
	goto cB
hK:
	Hz = *(*int32)(unsafe.Add(a, uint32(l0+244)))
	HA = *(*int32)(unsafe.Add(a, _consts[1]))
	sw = Fn586(m, HA, l1, Hz)
	a = m.M
	switch sw + 1 {
	case 0:
		c = sw
		goto b
	case 1:
		goto im
	default:
	}
	bY = -1
	HB = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	HC = Fn2158(m, l1, HB, b+300)
	a = m.M
	if HC < 0 {
		c = bY
		goto b
	}
	HD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if HD != 0 {
		goto in
	}
	jo = 16886249
	goto Q
hL:
	sc = 0
	hF = m.G0
	sd = *(*int32)(unsafe.Add(a, _consts[1]))
	se = *(*int32)(unsafe.Add(a, uint32(sd+788)))
	if uint32(se) <= uint32(hF) {
		hG = sc
		goto cD
	}
	if uint32(hF) < uint32(se+-16384) {
		hG = sc
		goto cD
	}
	Ha = Fn3723(m, sd, 16932963)
	a = m.M
	hG = base.B2i32(Ha != 0)
cD:
	m.G0 = hF
	if hG != 0 {
		goto a
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Hc = Fn3546(m, l0, Hb, b+284, l3)
	a = m.M
	if Hc != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dT == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	sf = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < sf {
		goto aJ
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = sg
	if sg != 0 {
		goto aJ
	}
	Fn2144(m, dT)
	a = m.M
aJ:
	Hd = *(*int32)(unsafe.Add(a, uint32(l0+680)))
	He = Fn2158(m, l1, Hd, b+300)
	a = m.M
	if He < 0 {
		c = dS
		goto b
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Hf == 0 {
		xI = 16912355
		goto bn
	}
	sh = 0
	hH = m.G0
	si = *(*int32)(unsafe.Add(a, _consts[1]))
	sj = *(*int32)(unsafe.Add(a, uint32(si+788)))
	if uint32(sj) <= uint32(hH) {
		hI = sh
		goto cE
	}
	if uint32(hH) < uint32(sj+-16384) {
		hI = sh
		goto cE
	}
	Hg = Fn3723(m, si, 16932963)
	a = m.M
	hI = base.B2i32(Hg != 0)
cE:
	m.G0 = hH
	if hI != 0 {
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Hh = m.G0
	dU = Hh - 16
	m.G0 = dU
	Hi = *(*int32)(unsafe.Add(a, uint32(hJ+4)))
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(Hi+87))))
	if Hj&1 != 0 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hJ
	Hk = *(*int32)(unsafe.Add(a, _consts[3]))
	Hl = Fn4103(m, Hk, 16983642, dU)
	a = m.M
	hK = -1
cF:
	m.G0 = dU + 16
	if hK != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dV == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	sm = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < sm {
		goto aK
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = sn
	if sn != 0 {
		goto aK
	}
	Fn2144(m, dV)
	a = m.M
aK:
	Hn = *(*int32)(unsafe.Add(a, uint32(l0+736)))
	Ho = Fn2158(m, l1, Hn, b+300)
	a = m.M
	if Ho < 0 {
		c = dS
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bs == 0 {
		goto ip
	}
	if bs != 20198636 {
		goto iq
	}
ip:
	if bs == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	so = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < so {
		goto aL
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = sp
	if sp != 0 {
		goto aL
	}
	Fn2144(m, bs)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
C:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Hs = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Hv = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Hw = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if sv != 0 {
		goto ir
	}
	Hx = 0
	Hy = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Hy, 16912310)
	a = m.M
	dX = Hx
cG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dX
	if dX != 0 {
		c = 0
		goto b
	}
	goto a
io:
	sk = -1
	sl = Fn1655(m, hJ)
	a = m.M
	if sl != sk {
		goto is
	}
	Hm = Fn4117(m)
	a = m.M
	if Hm != 0 {
		hK = sk
		goto cF
	}
is:
	*(*int32)(unsafe.Add(a, uint32(b+280))) = sl
	hK = 0
	goto cF
iq:
	sq = 0
	hL = m.G0
	sr = *(*int32)(unsafe.Add(a, _consts[1]))
	ss = *(*int32)(unsafe.Add(a, uint32(sr+788)))
	if uint32(ss) <= uint32(hL) {
		hM = sq
		goto cH
	}
	if uint32(hL) < uint32(ss+-16384) {
		hM = sq
		goto cH
	}
	Hp = Fn3723(m, sr, 16932963)
	a = m.M
	hM = base.B2i32(Hp != 0)
cH:
	m.G0 = hL
	if hM != 0 {
		goto a
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Hr = Fn3546(m, l0, Hq, b+276, l3)
	a = m.M
	if Hr != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dW == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	st = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < st {
		goto C
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = su
	if su != 0 {
		goto C
	}
	Fn2144(m, dW)
	a = m.M
	goto C
ir:
	p = Fn4698(m, l3, 36)
	a = m.M
	if p == 0 {
		dX = 0
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 18
	*(*int32)(unsafe.Add(a, uint32(p+32))) = Hw
	*(*int32)(unsafe.Add(a, uint32(p+28))) = Hv
	*(*int32)(unsafe.Add(a, uint32(p+24))) = Hu
	*(*int32)(unsafe.Add(a, uint32(p+20))) = d
	*(*int32)(unsafe.Add(a, uint32(p+12))) = Ht
	*(*int32)(unsafe.Add(a, uint32(p+8))) = Hs
	*(*int32)(unsafe.Add(a, uint32(p+4))) = sv
	dX = p
	goto cG
im:
	Ia = *(*int32)(unsafe.Add(a, uint32(l0+272)))
	Ib = *(*int32)(unsafe.Add(a, _consts[1]))
	s1 = Fn586(m, Ib, l1, Ia)
	a = m.M
	switch s1 + 1 {
	case 0:
		c = s1
		goto b
	case 1:
		goto it
	default:
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	Id = Fn2158(m, l1, Ic, b+300)
	a = m.M
	if 0 <= Id {
		goto iu
	}
	c = -1
	goto b
in:
	sx = 0
	hN = m.G0
	sy = *(*int32)(unsafe.Add(a, _consts[1]))
	sz = *(*int32)(unsafe.Add(a, uint32(sy+788)))
	if uint32(sz) <= uint32(hN) {
		hO = sx
		goto cI
	}
	if uint32(hN) < uint32(sz+-16384) {
		hO = sx
		goto cI
	}
	HE = Fn3723(m, sy, 16932133)
	a = m.M
	hO = base.B2i32(HE != 0)
cI:
	m.G0 = hN
	if hO != 0 {
		goto a
	}
	HF = *(*int32)(unsafe.Add(a, uint32(b)+300))
	HG = Fn3546(m, l0, HF, b+284, l3)
	a = m.M
	if HG != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dY == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	sA = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < sA {
		goto aM
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = sB
	if sB != 0 {
		goto aM
	}
	Fn2144(m, dY)
	a = m.M
aM:
	HH = *(*int32)(unsafe.Add(a, uint32(l0+928)))
	HI = Fn2158(m, l1, HH, b+300)
	a = m.M
	if HI < 0 {
		c = bY
		goto b
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if HJ == 0 {
		jo = 16886146
		goto Q
	}
	sC = 0
	hP = m.G0
	sD = *(*int32)(unsafe.Add(a, _consts[1]))
	sE = *(*int32)(unsafe.Add(a, uint32(sD+788)))
	if uint32(sE) <= uint32(hP) {
		hQ = sC
		goto cJ
	}
	if uint32(hP) < uint32(sE+-16384) {
		hQ = sC
		goto cJ
	}
	HK = Fn3723(m, sD, 16932133)
	a = m.M
	hQ = base.B2i32(HK != 0)
cJ:
	m.G0 = hP
	if hQ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+300))
	HL = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	sF = Fn1567(m, HL, S)
	a = m.M
	if sF < 0 {
		goto aN
	}
	sG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < sG {
		goto aN
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = sH
	if sH != 0 {
		goto aN
	}
	Fn2144(m, S)
	a = m.M
aN:
	if sF < 0 {
		goto a
	}
	sI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < sI {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = sI + 1
iv:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dZ == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	sJ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < sJ {
		goto aO
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = sK
	if sK != 0 {
		goto aO
	}
	Fn2144(m, dZ)
	a = m.M
aO:
	HM = *(*int32)(unsafe.Add(a, uint32(l0+680)))
	HN = Fn2158(m, l1, HM, b+300)
	a = m.M
	if HN < 0 {
		c = bY
		goto b
	}
	HO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if HO == 0 {
		jo = 16886194
		goto Q
	}
	sL = 0
	hR = m.G0
	sM = *(*int32)(unsafe.Add(a, _consts[1]))
	sN = *(*int32)(unsafe.Add(a, uint32(sM+788)))
	if uint32(sN) <= uint32(hR) {
		hS = sL
		goto cK
	}
	if uint32(hR) < uint32(sN+-16384) {
		hS = sL
		goto cK
	}
	HP = Fn3723(m, sM, 16932133)
	a = m.M
	hS = base.B2i32(HP != 0)
cK:
	m.G0 = hR
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	HQ = m.G0
	d0 = HQ - 16
	m.G0 = d0
	HR = *(*int32)(unsafe.Add(a, uint32(hT+4)))
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(HR+87))))
	if HS&1 != 0 {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = hT
	HT = *(*int32)(unsafe.Add(a, _consts[3]))
	HU = Fn4103(m, HT, 16983642, d0)
	a = m.M
	hU = -1
cL:
	m.G0 = d0 + 16
	if hU != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if d1 == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	sQ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < sQ {
		goto aP
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = sR
	if sR != 0 {
		goto aP
	}
	Fn2144(m, d1)
	a = m.M
aP:
	HW = *(*int32)(unsafe.Add(a, uint32(l0+736)))
	HX = Fn2158(m, l1, HW, b+300)
	a = m.M
	if HX < 0 {
		c = bY
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bt == 0 {
		goto ix
	}
	if bt != 20198636 {
		goto iy
	}
ix:
	if bt == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	sS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < sS {
		goto aQ
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = sT
	if sT != 0 {
		goto aQ
	}
	Fn2144(m, bt)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
D:
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if sZ != 0 {
		goto iz
	}
	H6 = 0
	H7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, H7, 16886102)
	a = m.M
	bZ = H6
aR:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ
	s0 = 0
	if bZ == s0 {
		goto a
	}
	c = s0
	goto b
iw:
	sO = -1
	sP = Fn1655(m, hT)
	a = m.M
	if sP != sO {
		goto iA
	}
	HV = Fn4117(m)
	a = m.M
	if HV != 0 {
		hU = sO
		goto cL
	}
iA:
	*(*int32)(unsafe.Add(a, uint32(b+280))) = sP
	hU = 0
	goto cL
iy:
	sU = 0
	hV = m.G0
	sV = *(*int32)(unsafe.Add(a, _consts[1]))
	sW = *(*int32)(unsafe.Add(a, uint32(sV+788)))
	if uint32(sW) <= uint32(hV) {
		hW = sU
		goto cM
	}
	if uint32(hV) < uint32(sW+-16384) {
		hW = sU
		goto cM
	}
	HY = Fn3723(m, sV, 16932133)
	a = m.M
	hW = base.B2i32(HY != 0)
cM:
	m.G0 = hV
	if hW != 0 {
		goto a
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	H0 = Fn3546(m, l0, HZ, b+276, l3)
	a = m.M
	if H0 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if d2 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	sX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < sX {
		goto D
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = sY
	if sY != 0 {
		goto D
	}
	Fn2144(m, d2)
	a = m.M
	goto D
iz:
	if S == 0 {
		H8 = 0
		H9 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, H9, 16886060)
		a = m.M
		bZ = H8
		goto aR
	}
	g = Fn4698(m, l3, 36)
	a = m.M
	if g == 0 {
		bZ = 0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 19
	*(*int32)(unsafe.Add(a, uint32(g+32))) = H5
	*(*int32)(unsafe.Add(a, uint32(g+28))) = H4
	*(*int32)(unsafe.Add(a, uint32(g+24))) = H3
	*(*int32)(unsafe.Add(a, uint32(g+20))) = d
	*(*int32)(unsafe.Add(a, uint32(g+16))) = H2
	*(*int32)(unsafe.Add(a, uint32(g+12))) = H1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = S
	*(*int32)(unsafe.Add(a, uint32(g+4))) = sZ
	bZ = g
	goto aR
it:
	IB = *(*int32)(unsafe.Add(a, uint32(l0+496)))
	IC = *(*int32)(unsafe.Add(a, _consts[1]))
	tD = Fn586(m, IC, l1, IB)
	a = m.M
	switch tD + 1 {
	case 0:
		c = tD
		goto b
	case 1:
		goto iB
	default:
	}
	ID = *(*int32)(unsafe.Add(a, uint32(l0+988)))
	IE = Fn2158(m, l1, ID, b+300)
	a = m.M
	if 0 <= IE {
		goto iC
	}
	c = -1
	goto b
iu:
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if s2 != 0 {
		hY = s2
		goto iD
	}
	s3 = 0
	s4 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[5]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[6])))
	if d4 == s4 {
		goto iE
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[6]))) = Ie
	If = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[7]))) = If + -1
	Fn2197(m, d4)
	a = m.M
	as = d4
iF:
	*(*int32)(unsafe.Add(a, uint32(as+12))) = 0
	s6 = *(*int32)(unsafe.Add(a, _consts[5]))
	s7 = *(*int32)(unsafe.Add(a, uint32(s6+3836)))
	s8 = s7 + 4
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	hX = as + -8
	*(*int32)(unsafe.Add(a, uint32(s9))) = hX
	ta = as + -4
	Ig = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = s9 | Ig&3
	*(*int32)(unsafe.Add(a, uint32(as+16))) = s3
	*(*int32)(unsafe.Add(a, uint32(as+8))) = s3
	tb = s6 + 3824
	Ih = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = Ih + 1
	*(*int32)(unsafe.Add(a, uint32(hX))) = s7
	*(*int32)(unsafe.Add(a, uint32(s8))) = hX
	d5 = as
iG:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d5
	if d5 == 0 {
		c = -1
		goto b
	}
	hY = d5
iD:
	tc = *(*int32)(unsafe.Add(a, uint32(hY+4)))
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(tc+87))))
	if Ii&2 != 0 {
		goto iH
	}
	Ij = *(*int32)(unsafe.Add(a, _consts[0]))
	td = *(*int32)(unsafe.Add(a, uint32(tc+12)))
	te = Fn12692(m, td, 46)
	a = m.M
	if te != 0 {
		goto iI
	}
	tf = td
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = tf
	Ik = Fn4103(m, Ij, 16854078, b+208)
	a = m.M
	goto a
iK:
	d5 = s4
	goto iG
iE:
	s5 = Fn4220(m, 20187664)
	a = m.M
	if s5 == 0 {
		goto iK
	}
	as = s5
	goto iF
iH:
	at = *(*int32)(unsafe.Add(a, uint32(hY+8)))
	if uint32(at) < 1073741825 {
		goto iL
	}
	Il = Fn4137(m)
	a = m.M
	bv = 0
aS:
	if bv == 0 {
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if at < 1 {
		goto iM
	}
	tg = h1
	d6 = 0
	th = at
iN:
	Io = *(*int32)(unsafe.Add(a, uint32(tg+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(Io+d6)))
	ti = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ti {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ti + 1
iO:
	tj = 0
	h2 = m.G0
	tk = *(*int32)(unsafe.Add(a, _consts[1]))
	tl = *(*int32)(unsafe.Add(a, uint32(tk+788)))
	if uint32(tl) <= uint32(h2) {
		h3 = tj
		goto cN
	}
	if uint32(h2) < uint32(tl+-16384) {
		h3 = tj
		goto cN
	}
	Ip = Fn3723(m, tk, 16931357)
	a = m.M
	h3 = base.B2i32(Ip != 0)
cN:
	m.G0 = h2
	if h3 != 0 {
		goto a
	}
	Iq = Fn3546(m, l0, bw, b+284, l3)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < tm {
		goto cO
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = tn
	if tn != 0 {
		goto cO
	}
	Fn2144(m, bw)
	a = m.M
cO:
	if Iq != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Ir = *(*int32)(unsafe.Add(a, uint32(h4+8)))
	if at == Ir {
		goto iP
	}
	Is = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Is, 16884509)
	a = m.M
	goto a
iI:
	tf = te + 1
	goto iJ
iL:
	if at != 0 {
		goto iQ
	}
	hZ = 0
iR:
	if !(uint32(hZ) < 4294967284) {
		Im = Fn4137(m)
		a = m.M
		bv = 0
		goto aS
	}
	h0 = hZ + 12
	bu = Fn4698(m, l3, h0)
	a = m.M
	if bu != 0 {
		goto iS
	}
	In = Fn4137(m)
	a = m.M
	bv = 0
	goto aS
iQ:
	hZ = at<<2 + -4
	goto iR
iS:
	if h0 == 0 {
		goto iT
	}
	base.MemoryFill(m, bu, int32(0), h0)
iT:
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = bu + 8
	*(*int32)(unsafe.Add(a, uint32(bu))) = at
	bv = bu
	goto aS
E:
	Iu = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	tr = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(l3+tr)))
	ts = *(*int32)(unsafe.Add(a, uint32(b0+tr)))
	tt = 40
	tu = ts + tt
	Ix = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(Ix) < uint32(tu) {
		goto iU
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	tw = b0
	tx = ts
	ty = tu
	tz = Iy
iV:
	*(*int32)(unsafe.Add(a, uint32(tw+4))) = ty
	tA = tz + tx
	if tA != 0 {
		goto iW
	}
iX:
	Iz = Fn4137(m)
	a = m.M
	G = Iz
iY:
	if G == 0 {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = bv
	tC = 20
	*(*int32)(unsafe.Add(a, uint32(G))) = tC
	*(*int32)(unsafe.Add(a, uint32(G+32))) = Iu
	*(*int32)(unsafe.Add(a, uint32(G+28))) = Iv
	*(*int32)(unsafe.Add(a, uint32(G+24))) = Iw
	*(*int32)(unsafe.Add(a, uint32(G+tC))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	c = 0
	goto b
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	tp = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < tp {
		goto E
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = tq
	if tq != 0 {
		goto E
	}
	Fn2144(m, d7)
	a = m.M
	goto E
iM:
	if h1 == 0 {
		goto E
	}
	d7 = h1
	goto cP
iP:
	It = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(bv+8+d6))) = It
	to = th + -1
	if to != 0 {
		tg = h4
		d6 = d6 + 4
		th = to
		goto iN
	}
	d7 = h4
	goto cP
iZ:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
iW:
	IA = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	tB = *(*int32)(unsafe.Add(a, uint32(IA+8)))
	if tB == 0 {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = tB
i0:
	G = tA
	goto iY
iU:
	F = Fn2362(m, 8208)
	a = m.M
	if F == 0 {
		goto iX
	}
	tv = 8
	*(*int32)(unsafe.Add(a, uint32(F+tv))) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = 8192
	h5 = F + 16
	*(*int32)(unsafe.Add(a, uint32(F+12))) = h5
	*(*int32)(unsafe.Add(a, uint32(b0+tv))) = F
	h6 = (F+23)&-8 - h5
	*(*int32)(unsafe.Add(a, uint32(F+4))) = h6
	tw = F
	tx = h6
	ty = h6 + tt
	tz = h5
	goto iV
iB:
	I2 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	I3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ue = Fn586(m, I3, l1, I2)
	a = m.M
	switch ue + 1 {
	case 0:
		c = ue
		goto b
	case 1:
		goto i1
	default:
	}
	ii = -1
	I4 = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	I5 = Fn2158(m, l1, I4, b+300)
	a = m.M
	if I5 < 0 {
		c = ii
		goto b
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if I6 != 0 {
		goto i2
	}
	I7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, I7, 16794734)
	a = m.M
	c = ii
	goto b
iC:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if tE != 0 {
		h8 = tE
		goto i3
	}
	tF = 0
	tG = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[5]))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[6])))
	if d9 == tG {
		goto i4
	}
	IF = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[6]))) = IF
	IG = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[7]))) = IG + -1
	Fn2197(m, d9)
	a = m.M
	au = d9
i5:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = 0
	tI = *(*int32)(unsafe.Add(a, _consts[5]))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI+3836)))
	tK = tJ + 4
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	h7 = au + -8
	*(*int32)(unsafe.Add(a, uint32(tL))) = h7
	tM = au + -4
	IH = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tL | IH&3
	*(*int32)(unsafe.Add(a, uint32(au+16))) = tF
	*(*int32)(unsafe.Add(a, uint32(au+8))) = tF
	tN = tI + 3824
	II = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = II + 1
	*(*int32)(unsafe.Add(a, uint32(h7))) = tJ
	*(*int32)(unsafe.Add(a, uint32(tK))) = h7
	ea = au
i6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ea
	if ea == 0 {
		c = -1
		goto b
	}
	h8 = ea
i3:
	tO = *(*int32)(unsafe.Add(a, uint32(h8+4)))
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(tO+87))))
	if IJ&2 != 0 {
		goto i7
	}
	IK = *(*int32)(unsafe.Add(a, _consts[0]))
	tP = *(*int32)(unsafe.Add(a, uint32(tO+12)))
	tQ = Fn12692(m, tP, 46)
	a = m.M
	if tQ != 0 {
		goto i8
	}
	tR = tP
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = tR
	IL = Fn4103(m, IK, 16854022, b+224)
	a = m.M
	goto a
ja:
	ea = tG
	goto i6
i4:
	tH = Fn4220(m, 20187664)
	a = m.M
	if tH == 0 {
		goto ja
	}
	au = tH
	goto i5
i7:
	av = *(*int32)(unsafe.Add(a, uint32(h8+8)))
	if uint32(av) < 1073741825 {
		goto jb
	}
	IM = Fn4137(m)
	a = m.M
	by = 0
aT:
	if by == 0 {
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if av < 1 {
		goto jc
	}
	tS = ib
	eb = 0
	tT = av
jd:
	IP = *(*int32)(unsafe.Add(a, uint32(tS+12)))
	bz = *(*int32)(unsafe.Add(a, uint32(IP+eb)))
	tU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < tU {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = tU + 1
je:
	tV = 0
	ic = m.G0
	tW = *(*int32)(unsafe.Add(a, _consts[1]))
	tX = *(*int32)(unsafe.Add(a, uint32(tW+788)))
	if uint32(tX) <= uint32(ic) {
		id = tV
		goto cQ
	}
	if uint32(ic) < uint32(tX+-16384) {
		id = tV
		goto cQ
	}
	IQ = Fn3723(m, tW, 16931320)
	a = m.M
	id = base.B2i32(IQ != 0)
cQ:
	m.G0 = ic
	if id != 0 {
		goto a
	}
	IR = Fn3546(m, l0, bz, b+284, l3)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < tY {
		goto cR
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = tZ
	if tZ != 0 {
		goto cR
	}
	Fn2144(m, bz)
	a = m.M
cR:
	if IR != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+300))
	IS = *(*int32)(unsafe.Add(a, uint32(ie+8)))
	if av == IS {
		goto jf
	}
	IT = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, IT, 16884452)
	a = m.M
	goto a
i8:
	tR = tQ + 1
	goto i9
jb:
	if av != 0 {
		goto jg
	}
	h9 = 0
jh:
	if !(uint32(h9) < 4294967284) {
		IN = Fn4137(m)
		a = m.M
		by = 0
		goto aT
	}
	ia = h9 + 12
	bx = Fn4698(m, l3, ia)
	a = m.M
	if bx != 0 {
		goto ji
	}
	IO = Fn4137(m)
	a = m.M
	by = 0
	goto aT
jg:
	h9 = av<<2 + -4
	goto jh
ji:
	if ia == 0 {
		goto jj
	}
	base.MemoryFill(m, bx, int32(0), ia)
jj:
	*(*int32)(unsafe.Add(a, uint32(bx+4))) = bx + 8
	*(*int32)(unsafe.Add(a, uint32(bx))) = av
	by = bx
	goto aT
F:
	IV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	IW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	IX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	t3 = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(l3+t3)))
	t4 = *(*int32)(unsafe.Add(a, uint32(b1+t3)))
	t5 = 40
	t6 = t4 + t5
	IY = *(*int32)(unsafe.Add(a, uint32(b1)))
	if uint32(IY) < uint32(t6) {
		goto jk
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	t8 = b1
	t9 = t4
	ua = t6
	ub = IZ
jl:
	*(*int32)(unsafe.Add(a, uint32(t8+4))) = ua
	uc = ub + t9
	if uc != 0 {
		goto jm
	}
jn:
	I0 = Fn4137(m)
	a = m.M
	I = I0
jo:
	if I == 0 {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = by
	*(*int32)(unsafe.Add(a, uint32(I))) = 21
	*(*int32)(unsafe.Add(a, uint32(I+32))) = IV
	*(*int32)(unsafe.Add(a, uint32(I+28))) = IW
	*(*int32)(unsafe.Add(a, uint32(I+24))) = IX
	*(*int32)(unsafe.Add(a, uint32(I+20))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	c = 0
	goto b
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	t1 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < t1 {
		goto F
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = t2
	if t2 != 0 {
		goto F
	}
	Fn2144(m, ec)
	a = m.M
	goto F
jc:
	if ib == 0 {
		goto F
	}
	ec = ib
	goto cS
jf:
	IU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(by+8+eb))) = IU
	t0 = tT + -1
	if t0 != 0 {
		tS = ie
		eb = eb + 4
		tT = t0
		goto jd
	}
	ec = ie
	goto cS
jp:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
jm:
	I1 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	ud = *(*int32)(unsafe.Add(a, uint32(I1+8)))
	if ud == 0 {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = ud
jq:
	I = uc
	goto jo
jk:
	H = Fn2362(m, 8208)
	a = m.M
	if H == 0 {
		goto jn
	}
	t7 = 8
	*(*int32)(unsafe.Add(a, uint32(H+t7))) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = 8192
	ig = H + 16
	*(*int32)(unsafe.Add(a, uint32(H+12))) = ig
	*(*int32)(unsafe.Add(a, uint32(b1+t7))) = H
	ih = (H+23)&-8 - ig
	*(*int32)(unsafe.Add(a, uint32(H+4))) = ih
	t8 = H
	t9 = ih
	ua = ih + t5
	ub = ig
	goto jl
i1:
	Jl = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	Jm = *(*int32)(unsafe.Add(a, _consts[1]))
	uz = Fn586(m, Jm, l1, Jl)
	a = m.M
	switch uz + 1 {
	case 0:
		c = uz
		goto b
	case 1:
		goto jr
	default:
	}
	eh = -1
	Jn = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	Jo = Fn2158(m, l1, Jn, b+300)
	a = m.M
	if Jo < 0 {
		c = eh
		goto b
	}
	Jp = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Jp != 0 {
		goto js
	}
	jn = 16913529
	goto R
i2:
	uf = 0
	ij = m.G0
	ug = *(*int32)(unsafe.Add(a, _consts[1]))
	uh = *(*int32)(unsafe.Add(a, uint32(ug+788)))
	if uint32(uh) <= uint32(ij) {
		ik = uf
		goto cT
	}
	if uint32(ij) < uint32(uh+-16384) {
		ik = uf
		goto cT
	}
	I8 = Fn3723(m, ug, 16930996)
	a = m.M
	ik = base.B2i32(I8 != 0)
cT:
	m.G0 = ij
	if ik != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+300))
	I9 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ui = Fn1567(m, I9, T)
	a = m.M
	if ui < 0 {
		goto aU
	}
	uj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < uj {
		goto aU
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = uk
	if uk != 0 {
		goto aU
	}
	Fn2144(m, T)
	a = m.M
aU:
	if ui < 0 {
		goto a
	}
	ul = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ul {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ul + 1
jt:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ed == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	um = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < um {
		goto aV
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = un
	if un != 0 {
		goto aV
	}
	Fn2144(m, ed)
	a = m.M
aV:
	Ja = *(*int32)(unsafe.Add(a, uint32(l0+796)))
	Jb = Fn2158(m, l1, Ja, b+300)
	a = m.M
	if Jb < 0 {
		c = ii
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bA == 0 {
		goto ju
	}
	if bA != 20198636 {
		goto jv
	}
ju:
	if bA == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	uo = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < uo {
		goto aW
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = up
	if up != 0 {
		goto aW
	}
	Fn2144(m, bA)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
G:
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Jg = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Jh = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if T != 0 {
		goto jw
	}
	Jj = 0
	Jk = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Jk, 16794695)
	a = m.M
	eg = Jj
cU:
	*(*int32)(unsafe.Add(a, uint32(l2))) = eg
	uy = 0
	if eg == uy {
		goto a
	}
	c = uy
	goto b
jv:
	uq = 0
	il = m.G0
	ur = *(*int32)(unsafe.Add(a, _consts[1]))
	us = *(*int32)(unsafe.Add(a, uint32(ur+788)))
	if uint32(us) <= uint32(il) {
		im = uq
		goto cV
	}
	if uint32(il) < uint32(us+-16384) {
		im = uq
		goto cV
	}
	Jc = Fn3723(m, ur, 16930996)
	a = m.M
	im = base.B2i32(Jc != 0)
cV:
	m.G0 = il
	if im != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	in = b + 284
	ut = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	if ut == 20225472 {
		goto cW
	}
	if ut == 20154224 {
		goto cW
	}
	Jd = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Jd, 16859693)
	a = m.M
	ee = -1
aX:
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ef == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	uw = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < uw {
		goto G
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = ux
	if ux != 0 {
		goto G
	}
	Fn2144(m, ef)
	a = m.M
	goto G
cW:
	if bB == 20198636 {
		uu = 0
		*(*int32)(unsafe.Add(a, uint32(in))) = uu
		ee = uu
		goto aX
	}
	Je = Fn4699(m, l3, bB)
	a = m.M
	if !(0 <= Je) {
		*(*int32)(unsafe.Add(a, uint32(in))) = 0
		ee = -1
		goto aX
	}
	uv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < uv {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = uv + 1
jx:
	*(*int32)(unsafe.Add(a, uint32(in))) = bB
	ee = 0
	goto aX
jw:
	J = Fn4698(m, l3, 36)
	a = m.M
	if J == 0 {
		eg = 0
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 22
	*(*int32)(unsafe.Add(a, uint32(J+32))) = Ji
	*(*int32)(unsafe.Add(a, uint32(J+28))) = Jh
	*(*int32)(unsafe.Add(a, uint32(J+24))) = Jg
	*(*int32)(unsafe.Add(a, uint32(J+20))) = d
	*(*int32)(unsafe.Add(a, uint32(J+8))) = Jf
	*(*int32)(unsafe.Add(a, uint32(J+4))) = T
	eg = J
	goto cU
jr:
	JU = *(*int32)(unsafe.Add(a, uint32(l0+492)))
	JV = *(*int32)(unsafe.Add(a, _consts[1]))
	uY = Fn586(m, JV, l1, JU)
	a = m.M
	switch uY + 1 {
	case 0:
		c = uY
		goto b
	case 1:
		goto jy
	default:
	}
	eo = -1
	JW = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	JX = Fn2158(m, l1, JW, b+300)
	a = m.M
	if JX < 0 {
		c = eo
		goto b
	}
	JY = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if JY != 0 {
		goto jz
	}
	jm = 16790117
	goto S
js:
	uA = 0
	io = m.G0
	uB = *(*int32)(unsafe.Add(a, _consts[1]))
	uC = *(*int32)(unsafe.Add(a, uint32(uB+788)))
	if uint32(uC) <= uint32(io) {
		ip = uA
		goto cX
	}
	if uint32(io) < uint32(uC+-16384) {
		ip = uA
		goto cX
	}
	Jq = Fn3723(m, uB, 16933003)
	a = m.M
	ip = base.B2i32(Jq != 0)
cX:
	m.G0 = io
	if ip != 0 {
		goto a
	}
	Jr = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Js = Fn3546(m, l0, Jr, b+284, l3)
	a = m.M
	if Js != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ei == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	uD = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < uD {
		goto aY
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = uE
	if uE != 0 {
		goto aY
	}
	Fn2144(m, ei)
	a = m.M
aY:
	Jt = *(*int32)(unsafe.Add(a, uint32(l0+628)))
	Ju = Fn2158(m, l1, Jt, b+300)
	a = m.M
	if Ju < 0 {
		c = eh
		goto b
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Jv == 0 {
		jn = 16913484
		goto R
	}
	uF = 0
	iq = m.G0
	uG = *(*int32)(unsafe.Add(a, _consts[1]))
	uH = *(*int32)(unsafe.Add(a, uint32(uG+788)))
	if uint32(uH) <= uint32(iq) {
		ir = uF
		goto cY
	}
	if uint32(iq) < uint32(uH+-16384) {
		ir = uF
		goto cY
	}
	Jw = Fn3723(m, uG, 16933003)
	a = m.M
	ir = base.B2i32(Jw != 0)
cY:
	m.G0 = iq
	if ir != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+300))
	is = b + 280
	Jx = base.B2i32(aw == 20198636)
	if aw == 20198636 {
		goto cZ
	}
	Jy = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if Jy == 20225472 {
		goto cZ
	}
	Jz = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Jz, 16859658)
	a = m.M
	ej = -1
aZ:
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ek == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	uK = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < uK {
		goto a0
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = uL
	if uL != 0 {
		goto a0
	}
	Fn2144(m, ek)
	a = m.M
a0:
	JB = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	JC = Fn2158(m, l1, JB, b+300)
	a = m.M
	if JC < 0 {
		c = eh
		goto b
	}
	JD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if JD != 0 {
		goto jA
	}
	jn = 16913440
	goto R
cZ:
	if Jx != 0 {
		uI = 0
		*(*int32)(unsafe.Add(a, uint32(is))) = uI
		ej = uI
		goto aZ
	}
	JA = Fn4699(m, l3, aw)
	a = m.M
	if !(0 <= JA) {
		*(*int32)(unsafe.Add(a, uint32(is))) = 0
		ej = -1
		goto aZ
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < uJ {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = uJ + 1
jB:
	*(*int32)(unsafe.Add(a, uint32(is))) = aw
	ej = 0
	goto aZ
jA:
	uM = 0
	it = m.G0
	uN = *(*int32)(unsafe.Add(a, _consts[1]))
	uO = *(*int32)(unsafe.Add(a, uint32(uN+788)))
	if uint32(uO) <= uint32(it) {
		iu = uM
		goto c0
	}
	if uint32(it) < uint32(uO+-16384) {
		iu = uM
		goto c0
	}
	JE = Fn3723(m, uN, 16933003)
	a = m.M
	iu = base.B2i32(JE != 0)
c0:
	m.G0 = it
	if iu != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+300))
	iv = b + 276
	JF = m.G0
	em = JF - 16
	m.G0 = em
	JG = *(*int32)(unsafe.Add(a, uint32(l0+300)))
	uP = Fn585(m, el, JG)
	a = m.M
	switch uP + 1 {
	case 0:
		ax = uP
		goto d
	case 1:
		goto jC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = 1
	ax = 0
d:
	m.G0 = em + 16
	if ax != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if en == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	uS = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < uS {
		goto a1
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = uT
	if uT != 0 {
		goto a1
	}
	Fn2144(m, en)
	a = m.M
a1:
	uU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	uV = *(*int32)(unsafe.Add(a, uint32(b)+280))
	uW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	JL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	JM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	JN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if uU != 0 {
		goto jD
	}
	JO = 0
	JP = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, JP, 16913400)
	a = m.M
	bC = JO
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bC
	uX = 0
	if bC == uX {
		goto a
	}
	c = uX
	goto b
jC:
	JH = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	uQ = Fn585(m, el, JH)
	a = m.M
	switch uQ + 1 {
	case 0:
		ax = uQ
		goto d
	case 1:
		goto jE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = 2
	ax = 0
	goto d
jE:
	JI = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	uR = Fn585(m, el, JI)
	a = m.M
	switch uR + 1 {
	case 0:
		ax = uR
		goto d
	case 1:
		goto jF
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = 3
	ax = 0
	goto d
jF:
	*(*int32)(unsafe.Add(a, uint32(em))) = el
	JJ = *(*int32)(unsafe.Add(a, _consts[0]))
	JK = Fn4103(m, JJ, 16980362, em)
	a = m.M
	ax = -1
	goto d
jD:
	if uV == 0 {
		JQ = 0
		JR = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, JR, 16913361)
		a = m.M
		bC = JQ
		goto H
	}
	if uW == 0 {
		JS = 0
		JT = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, JT, 16913323)
		a = m.M
		bC = JS
		goto H
	}
	q = Fn4698(m, l3, 36)
	a = m.M
	if q == 0 {
		bC = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 23
	*(*int32)(unsafe.Add(a, uint32(q+32))) = JN
	*(*int32)(unsafe.Add(a, uint32(q+28))) = JM
	*(*int32)(unsafe.Add(a, uint32(q+24))) = JL
	*(*int32)(unsafe.Add(a, uint32(q+20))) = d
	*(*int32)(unsafe.Add(a, uint32(q+12))) = uW
	*(*int32)(unsafe.Add(a, uint32(q+8))) = uV
	*(*int32)(unsafe.Add(a, uint32(q+4))) = uU
	bC = q
	goto H
jy:
	Kr = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	Ks = *(*int32)(unsafe.Add(a, _consts[1]))
	vm = Fn586(m, Ks, l1, Kr)
	a = m.M
	switch vm + 1 {
	case 0:
		c = vm
		goto b
	case 1:
		goto jG
	default:
	}
	iD = -1
	Kt = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	Ku = Fn2158(m, l1, Kt, b+300)
	a = m.M
	if Ku < 0 {
		c = iD
		goto b
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Kv != 0 {
		goto jH
	}
	xH = 16951088
	goto bo
jz:
	uZ = 0
	iw = m.G0
	u0 = *(*int32)(unsafe.Add(a, _consts[1]))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0+788)))
	if uint32(u1) <= uint32(iw) {
		ix = uZ
		goto c1
	}
	if uint32(iw) < uint32(u1+-16384) {
		ix = uZ
		goto c1
	}
	JZ = Fn3723(m, u0, 16930961)
	a = m.M
	ix = base.B2i32(JZ != 0)
c1:
	m.G0 = iw
	if ix != 0 {
		goto a
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	J1 = Fn3546(m, l0, J0, b+284, l3)
	a = m.M
	if J1 != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ep == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	u2 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < u2 {
		goto a2
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = u3
	if u3 != 0 {
		goto a2
	}
	Fn2144(m, ep)
	a = m.M
a2:
	J2 = *(*int32)(unsafe.Add(a, uint32(l0+916)))
	J3 = Fn2158(m, l1, J2, b+300)
	a = m.M
	if J3 < 0 {
		c = eo
		goto b
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if J4 == 0 {
		jm = 16790163
		goto S
	}
	u4 = 0
	iy = m.G0
	u5 = *(*int32)(unsafe.Add(a, _consts[1]))
	u6 = *(*int32)(unsafe.Add(a, uint32(u5+788)))
	if uint32(u6) <= uint32(iy) {
		iz = u4
		goto c2
	}
	if uint32(iy) < uint32(u6+-16384) {
		iz = u4
		goto c2
	}
	J5 = Fn3723(m, u5, 16930961)
	a = m.M
	iz = base.B2i32(J5 != 0)
c2:
	m.G0 = iy
	if iz != 0 {
		goto a
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	J7 = Fn3546(m, l0, J6, b+280, l3)
	a = m.M
	if J7 != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eq == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	u7 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < u7 {
		goto a3
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = u8
	if u8 != 0 {
		goto a3
	}
	Fn2144(m, eq)
	a = m.M
a3:
	J8 = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	J9 = Fn2158(m, l1, J8, b+300)
	a = m.M
	if J9 < 0 {
		c = eo
		goto b
	}
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Ka == 0 {
		jm = 16790073
		goto S
	}
	u9 = 0
	iA = m.G0
	va = *(*int32)(unsafe.Add(a, _consts[1]))
	vb = *(*int32)(unsafe.Add(a, uint32(va+788)))
	if uint32(vb) <= uint32(iA) {
		iB = u9
		goto c3
	}
	if uint32(iA) < uint32(vb+-16384) {
		iB = u9
		goto c3
	}
	Kb = Fn3723(m, va, 16930961)
	a = m.M
	iB = base.B2i32(Kb != 0)
c3:
	m.G0 = iA
	if iB != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+300))
	iC = b + 276
	Kc = m.G0
	es = Kc - 16
	m.G0 = es
	Kd = *(*int32)(unsafe.Add(a, uint32(l0+300)))
	vc = Fn585(m, er, Kd)
	a = m.M
	switch vc + 1 {
	case 0:
		ay = vc
		goto e
	case 1:
		goto jI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = 1
	ay = 0
e:
	m.G0 = es + 16
	if ay != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if et == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	vf = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < vf {
		goto a4
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = vg
	if vg != 0 {
		goto a4
	}
	Fn2144(m, et)
	a = m.M
a4:
	vh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	vi = *(*int32)(unsafe.Add(a, uint32(b)+280))
	vj = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Ki = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Kj = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Kk = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if vh != 0 {
		goto jJ
	}
	Kl = 0
	Km = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Km, 16789993)
	a = m.M
	bD = Kl
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bD
	vl = 0
	if bD == vl {
		goto a
	}
	c = vl
	goto b
jI:
	Ke = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	vd = Fn585(m, er, Ke)
	a = m.M
	switch vd + 1 {
	case 0:
		ay = vd
		goto e
	case 1:
		goto jK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = 2
	ay = 0
	goto e
jK:
	Kf = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	ve = Fn585(m, er, Kf)
	a = m.M
	switch ve + 1 {
	case 0:
		ay = ve
		goto e
	case 1:
		goto jL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = 3
	ay = 0
	goto e
jL:
	*(*int32)(unsafe.Add(a, uint32(es))) = er
	Kg = *(*int32)(unsafe.Add(a, _consts[0]))
	Kh = Fn4103(m, Kg, 16980362, es)
	a = m.M
	ay = -1
	goto e
jJ:
	if vi == 0 {
		Kn = 0
		Ko = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Ko, 16790033)
		a = m.M
		bD = Kn
		goto I
	}
	if vj == 0 {
		Kp = 0
		Kq = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Kq, 16789955)
		a = m.M
		bD = Kp
		goto I
	}
	r = Fn4698(m, l3, 36)
	a = m.M
	if r == 0 {
		bD = 0
		goto I
	}
	vk = 24
	*(*int32)(unsafe.Add(a, uint32(r))) = vk
	*(*int32)(unsafe.Add(a, uint32(r+32))) = Kk
	*(*int32)(unsafe.Add(a, uint32(r+28))) = Kj
	*(*int32)(unsafe.Add(a, uint32(r+vk))) = Ki
	*(*int32)(unsafe.Add(a, uint32(r+20))) = d
	*(*int32)(unsafe.Add(a, uint32(r+12))) = vj
	*(*int32)(unsafe.Add(a, uint32(r+8))) = vi
	*(*int32)(unsafe.Add(a, uint32(r+4))) = vh
	bD = r
	goto I
jG:
	KQ = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	KR = *(*int32)(unsafe.Add(a, _consts[1]))
	vD = Fn586(m, KR, l1, KQ)
	a = m.M
	switch vD + 1 {
	case 0:
		c = vD
		goto b
	case 1:
		goto jM
	default:
	}
	iJ = -1
	KS = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	KT = Fn2158(m, l1, KS, b+300)
	a = m.M
	if KT < 0 {
		c = iJ
		goto b
	}
	KU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if KU != 0 {
		goto jN
	}
	xG = 16922652
	goto bp
jH:
	vn = 0
	iE = m.G0
	vo = *(*int32)(unsafe.Add(a, _consts[1]))
	vp = *(*int32)(unsafe.Add(a, uint32(vo+788)))
	if uint32(vp) <= uint32(iE) {
		iF = vn
		goto c4
	}
	if uint32(iE) < uint32(vp+-16384) {
		iF = vn
		goto c4
	}
	Kw = Fn3723(m, vo, 16933540)
	a = m.M
	iF = base.B2i32(Kw != 0)
c4:
	m.G0 = iE
	if iF != 0 {
		goto a
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Ky = Fn3546(m, l0, Kx, b+284, l3)
	a = m.M
	if Ky != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eu == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	vq = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < vq {
		goto a5
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = vr
	if vr != 0 {
		goto a5
	}
	Fn2144(m, eu)
	a = m.M
a5:
	Kz = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	KA = Fn2158(m, l1, Kz, b+300)
	a = m.M
	if KA < 0 {
		c = iD
		goto b
	}
	KB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if KB == 0 {
		xH = 16951046
		goto bo
	}
	vs = 0
	iG = m.G0
	vt = *(*int32)(unsafe.Add(a, _consts[1]))
	vu = *(*int32)(unsafe.Add(a, uint32(vt+788)))
	if uint32(vu) <= uint32(iG) {
		iH = vs
		goto c5
	}
	if uint32(iG) < uint32(vu+-16384) {
		iH = vs
		goto c5
	}
	KC = Fn3723(m, vt, 16933540)
	a = m.M
	iH = base.B2i32(KC != 0)
c5:
	m.G0 = iG
	if iH != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+300))
	iI = b + 280
	KD = m.G0
	ew = KD - 16
	m.G0 = ew
	KE = *(*int32)(unsafe.Add(a, uint32(l0+300)))
	vv = Fn585(m, ev, KE)
	a = m.M
	switch vv + 1 {
	case 0:
		az = vv
		goto f
	case 1:
		goto jO
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = 1
	az = 0
f:
	m.G0 = ew + 16
	if az != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ex == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	vy = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < vy {
		goto a6
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = vz
	if vz != 0 {
		goto a6
	}
	Fn2144(m, ex)
	a = m.M
a6:
	vA = *(*int32)(unsafe.Add(a, uint32(b)+284))
	vB = *(*int32)(unsafe.Add(a, uint32(b)+280))
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	KK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	KL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if vA != 0 {
		goto jP
	}
	KM = 0
	KN = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, KN, 16951008)
	a = m.M
	b2 = KM
a7:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b2
	vC = 0
	if b2 == vC {
		goto a
	}
	c = vC
	goto b
jO:
	KF = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	vw = Fn585(m, ev, KF)
	a = m.M
	switch vw + 1 {
	case 0:
		az = vw
		goto f
	case 1:
		goto jQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = 2
	az = 0
	goto f
jQ:
	KG = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	vx = Fn585(m, ev, KG)
	a = m.M
	switch vx + 1 {
	case 0:
		az = vx
		goto f
	case 1:
		goto jR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iI))) = 3
	az = 0
	goto f
jR:
	*(*int32)(unsafe.Add(a, uint32(ew))) = ev
	KH = *(*int32)(unsafe.Add(a, _consts[0]))
	KI = Fn4103(m, KH, 16980362, ew)
	a = m.M
	az = -1
	goto f
jP:
	if vB == 0 {
		KO = 0
		KP = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, KP, 16950972)
		a = m.M
		b2 = KO
		goto a7
	}
	K = Fn4698(m, l3, 36)
	a = m.M
	if K == 0 {
		b2 = 0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 25
	*(*int32)(unsafe.Add(a, uint32(K+32))) = KL
	*(*int32)(unsafe.Add(a, uint32(K+28))) = KK
	*(*int32)(unsafe.Add(a, uint32(K+24))) = KJ
	*(*int32)(unsafe.Add(a, uint32(K+20))) = d
	*(*int32)(unsafe.Add(a, uint32(K+8))) = vB
	*(*int32)(unsafe.Add(a, uint32(K+4))) = vA
	b2 = K
	goto a7
jM:
	Lh = *(*int32)(unsafe.Add(a, uint32(l0+292)))
	Li = *(*int32)(unsafe.Add(a, _consts[1]))
	vW = Fn586(m, Li, l1, Lh)
	a = m.M
	switch vW + 1 {
	case 0:
		c = vW
		goto b
	case 1:
		goto jS
	default:
	}
	eD = -1
	Lj = *(*int32)(unsafe.Add(a, uint32(l0+704)))
	Lk = Fn2158(m, l1, Lj, b+300)
	a = m.M
	if Lk < 0 {
		c = eD
		goto b
	}
	vX = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if vX != 0 {
		iR = vX
		goto jT
	}
	vY = 0
	vZ = 0
	eE = *(*int32)(unsafe.Add(a, _consts[5]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[6])))
	if eF == vZ {
		goto jU
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[6]))) = Ll
	Lm = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[7]))) = Lm + -1
	Fn2197(m, eF)
	a = m.M
	aC = eF
jV:
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = 0
	v1 = *(*int32)(unsafe.Add(a, _consts[5]))
	v2 = *(*int32)(unsafe.Add(a, uint32(v1+3836)))
	v3 = v2 + 4
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	iQ = aC + -8
	*(*int32)(unsafe.Add(a, uint32(v4))) = iQ
	v5 = aC + -4
	Ln = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v4 | Ln&3
	*(*int32)(unsafe.Add(a, uint32(aC+16))) = vY
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = vY
	v6 = v1 + 3824
	Lo = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = Lo + 1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = v2
	*(*int32)(unsafe.Add(a, uint32(v3))) = iQ
	eG = aC
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eG
	if eG == 0 {
		c = eD
		goto b
	}
	iR = eG
jT:
	v7 = *(*int32)(unsafe.Add(a, uint32(iR+4)))
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(v7+87))))
	if Lp&2 != 0 {
		goto jX
	}
	Lq = *(*int32)(unsafe.Add(a, _consts[0]))
	v8 = *(*int32)(unsafe.Add(a, uint32(v7+12)))
	v9 = Fn12692(m, v8, 46)
	a = m.M
	if v9 != 0 {
		goto jY
	}
	wa = v8
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = wa
	Lr = Fn4103(m, Lq, 16852431, b+240)
	a = m.M
	goto a
jN:
	vE = 0
	iK = m.G0
	vF = *(*int32)(unsafe.Add(a, _consts[1]))
	vG = *(*int32)(unsafe.Add(a, uint32(vF+788)))
	if uint32(vG) <= uint32(iK) {
		iL = vE
		goto c6
	}
	if uint32(iK) < uint32(vG+-16384) {
		iL = vE
		goto c6
	}
	KV = Fn3723(m, vF, 16933244)
	a = m.M
	iL = base.B2i32(KV != 0)
c6:
	m.G0 = iK
	if iL != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	iM = b + 284
	KW = base.B2i32(aA == 20198636)
	if aA == 20198636 {
		goto c7
	}
	KX = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if KX == 20225472 {
		goto c7
	}
	KY = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, KY, 16859658)
	a = m.M
	ey = -1
a8:
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ez == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	vJ = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < vJ {
		goto a9
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = vK
	if vK != 0 {
		goto a9
	}
	Fn2144(m, ez)
	a = m.M
a9:
	K0 = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	K1 = Fn2158(m, l1, K0, b+300)
	a = m.M
	if K1 < 0 {
		c = iJ
		goto b
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if K2 != 0 {
		goto j0
	}
	xG = 16922613
	goto bp
c7:
	if KW != 0 {
		vH = 0
		*(*int32)(unsafe.Add(a, uint32(iM))) = vH
		ey = vH
		goto a8
	}
	KZ = Fn4699(m, l3, aA)
	a = m.M
	if !(0 <= KZ) {
		*(*int32)(unsafe.Add(a, uint32(iM))) = 0
		ey = -1
		goto a8
	}
	vI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < vI {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = vI + 1
j1:
	*(*int32)(unsafe.Add(a, uint32(iM))) = aA
	ey = 0
	goto a8
j0:
	vL = 0
	iN = m.G0
	vM = *(*int32)(unsafe.Add(a, _consts[1]))
	vN = *(*int32)(unsafe.Add(a, uint32(vM+788)))
	if uint32(vN) <= uint32(iN) {
		iO = vL
		goto c8
	}
	if uint32(iN) < uint32(vN+-16384) {
		iO = vL
		goto c8
	}
	K3 = Fn3723(m, vM, 16933244)
	a = m.M
	iO = base.B2i32(K3 != 0)
c8:
	m.G0 = iN
	if iO != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	iP = b + 280
	K4 = m.G0
	eB = K4 - 16
	m.G0 = eB
	K5 = *(*int32)(unsafe.Add(a, uint32(l0+300)))
	vO = Fn585(m, eA, K5)
	a = m.M
	switch vO + 1 {
	case 0:
		aB = vO
		goto g
	case 1:
		goto j2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = 1
	aB = 0
g:
	m.G0 = eB + 16
	if aB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eC == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	vR = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < vR {
		goto ba
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = vS
	if vS != 0 {
		goto ba
	}
	Fn2144(m, eC)
	a = m.M
ba:
	vT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	vU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	La = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Lc = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if vT != 0 {
		goto j3
	}
	Ld = 0
	Le = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Le, 16922581)
	a = m.M
	b3 = Ld
bb:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b3
	vV = 0
	if b3 == vV {
		goto a
	}
	c = vV
	goto b
j2:
	K6 = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	vP = Fn585(m, eA, K6)
	a = m.M
	switch vP + 1 {
	case 0:
		aB = vP
		goto g
	case 1:
		goto j4
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = 2
	aB = 0
	goto g
j4:
	K7 = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	vQ = Fn585(m, eA, K7)
	a = m.M
	switch vQ + 1 {
	case 0:
		aB = vQ
		goto g
	case 1:
		goto j5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = 3
	aB = 0
	goto g
j5:
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA
	K8 = *(*int32)(unsafe.Add(a, _consts[0]))
	K9 = Fn4103(m, K8, 16980362, eB)
	a = m.M
	aB = -1
	goto g
j3:
	if vU == 0 {
		Lf = 0
		Lg = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, Lg, 16922548)
		a = m.M
		b3 = Lf
		goto bb
	}
	L = Fn4698(m, l3, 36)
	a = m.M
	if L == 0 {
		b3 = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 26
	*(*int32)(unsafe.Add(a, uint32(L+32))) = Lc
	*(*int32)(unsafe.Add(a, uint32(L+28))) = Lb
	*(*int32)(unsafe.Add(a, uint32(L+24))) = La
	*(*int32)(unsafe.Add(a, uint32(L+20))) = d
	*(*int32)(unsafe.Add(a, uint32(L+8))) = vU
	*(*int32)(unsafe.Add(a, uint32(L+4))) = vT
	b3 = L
	goto bb
jS:
	LR = *(*int32)(unsafe.Add(a, uint32(l0+508)))
	LS = *(*int32)(unsafe.Add(a, _consts[1]))
	ww = Fn586(m, LS, l1, LR)
	a = m.M
	switch ww + 1 {
	case 0:
		c = ww
		goto b
	case 1:
		goto j6
	default:
	}
	eN = -1
	LT = *(*int32)(unsafe.Add(a, uint32(l0+704)))
	LU = Fn2158(m, l1, LT, b+300)
	a = m.M
	if LU < 0 {
		c = eN
		goto b
	}
	wx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if wx != 0 {
		i2 = wx
		goto j7
	}
	wy = 0
	wz = 0
	eO = *(*int32)(unsafe.Add(a, _consts[5]))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[6])))
	if eP == wz {
		goto j8
	}
	LV = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[6]))) = LV
	LW = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[7]))) = LW + -1
	Fn2197(m, eP)
	a = m.M
	aF = eP
j9:
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = 0
	wB = *(*int32)(unsafe.Add(a, _consts[5]))
	wC = *(*int32)(unsafe.Add(a, uint32(wB+3836)))
	wD = wC + 4
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	i1 = aF + -8
	*(*int32)(unsafe.Add(a, uint32(wE))) = i1
	wF = aF + -4
	LX = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wE | LX&3
	*(*int32)(unsafe.Add(a, uint32(aF+16))) = wy
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = wy
	wG = wB + 3824
	LY = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = LY + 1
	*(*int32)(unsafe.Add(a, uint32(i1))) = wC
	*(*int32)(unsafe.Add(a, uint32(wD))) = i1
	eQ = aF
ka:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eQ
	if eQ == 0 {
		c = eN
		goto b
	}
	i2 = eQ
j7:
	wH = *(*int32)(unsafe.Add(a, uint32(i2+4)))
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(wH+87))))
	if LZ&2 != 0 {
		goto kb
	}
	L0 = *(*int32)(unsafe.Add(a, _consts[0]))
	wI = *(*int32)(unsafe.Add(a, uint32(wH+12)))
	wJ = Fn12692(m, wI, 46)
	a = m.M
	if wJ != 0 {
		goto kc
	}
	wK = wI
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = wK
	L3 = Fn4103(m, L0, 16852524, b+256)
	a = m.M
	goto a
ke:
	eG = vZ
	goto jW
jU:
	v0 = Fn4220(m, 20187664)
	a = m.M
	if v0 == 0 {
		goto ke
	}
	aC = v0
	goto jV
jX:
	aD = *(*int32)(unsafe.Add(a, uint32(iR+8)))
	if uint32(aD) < 1073741825 {
		goto kf
	}
	Ls = Fn4137(m)
	a = m.M
	bF = 0
bc:
	if bF == 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if aD < 1 {
		goto kg
	}
	wb = iU
	eH = 0
	wc = aD
kh:
	Lv = *(*int32)(unsafe.Add(a, uint32(wb+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(Lv+eH)))
	wd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wd {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = wd + 1
ki:
	we = 0
	iV = m.G0
	wf = *(*int32)(unsafe.Add(a, _consts[1]))
	wg = *(*int32)(unsafe.Add(a, uint32(wf+788)))
	if uint32(wg) <= uint32(iV) {
		iW = we
		goto c9
	}
	if uint32(iV) < uint32(wg+-16384) {
		iW = we
		goto c9
	}
	Lw = Fn3723(m, wf, 16930867)
	a = m.M
	iW = base.B2i32(Lw != 0)
c9:
	m.G0 = iV
	if iW != 0 {
		goto a
	}
	Lx = Fn3546(m, l0, bG, b+280, l3)
	a = m.M
	wh = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wh {
		goto da
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = wi
	if wi != 0 {
		goto da
	}
	Fn2144(m, bG)
	a = m.M
da:
	if Lx != 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Ly = *(*int32)(unsafe.Add(a, uint32(iX+8)))
	if aD == Ly {
		goto kj
	}
	Lz = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Lz, 16882832)
	a = m.M
	goto a
jY:
	wa = v9 + 1
	goto jZ
kf:
	if aD != 0 {
		goto kk
	}
	iS = 0
kl:
	if !(uint32(iS) < 4294967284) {
		Lt = Fn4137(m)
		a = m.M
		bF = 0
		goto bc
	}
	iT = iS + 12
	bE = Fn4698(m, l3, iT)
	a = m.M
	if bE != 0 {
		goto km
	}
	Lu = Fn4137(m)
	a = m.M
	bF = 0
	goto bc
kk:
	iS = aD<<2 + -4
	goto kl
km:
	if iT == 0 {
		goto kn
	}
	base.MemoryFill(m, bE, int32(0), iT)
kn:
	*(*int32)(unsafe.Add(a, uint32(bE+4))) = bE + 8
	*(*int32)(unsafe.Add(a, uint32(bE))) = aD
	bF = bE
	goto bc
J:
	LB = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	LC = Fn2158(m, l1, LB, b+300)
	a = m.M
	if LC < 0 {
		c = eD
		goto b
	}
	LD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if LD != 0 {
		goto ko
	}
	LE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, LE, 16788630)
	a = m.M
	c = eD
	goto b
db:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	wk = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < wk {
		goto J
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = wl
	if wl != 0 {
		goto J
	}
	Fn2144(m, eI)
	a = m.M
	goto J
kg:
	if iU == 0 {
		goto J
	}
	eI = iU
	goto db
kj:
	LA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(bF+8+eH))) = LA
	wj = wc + -1
	if wj != 0 {
		wb = iX
		eH = eH + 4
		wc = wj
		goto kh
	}
	eI = iX
	goto db
ko:
	wm = 0
	iY = m.G0
	wn = *(*int32)(unsafe.Add(a, _consts[1]))
	wo = *(*int32)(unsafe.Add(a, uint32(wn+788)))
	if uint32(wo) <= uint32(iY) {
		iZ = wm
		goto dc
	}
	if uint32(iY) < uint32(wo+-16384) {
		iZ = wm
		goto dc
	}
	LF = Fn3723(m, wn, 16930867)
	a = m.M
	iZ = base.B2i32(LF != 0)
dc:
	m.G0 = iY
	if iZ != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i0 = b + 284
	LG = m.G0
	eK = LG - 16
	m.G0 = eK
	LH = *(*int32)(unsafe.Add(a, uint32(l0+300)))
	wp = Fn585(m, eJ, LH)
	a = m.M
	switch wp + 1 {
	case 0:
		aE = wp
		goto h
	case 1:
		goto kp
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = 1
	aE = 0
h:
	m.G0 = eK + 16
	if aE != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eL == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ws = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ws {
		goto bd
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = wt
	if wt != 0 {
		goto bd
	}
	Fn2144(m, eL)
	a = m.M
bd:
	wu = *(*int32)(unsafe.Add(a, uint32(b)+284))
	LM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	LN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	LO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if wu != 0 {
		goto kq
	}
	LP = 0
	LQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, LQ, 16788597)
	a = m.M
	eM = LP
dd:
	*(*int32)(unsafe.Add(a, uint32(l2))) = eM
	wv = 0
	if eM == wv {
		goto a
	}
	c = wv
	goto b
kp:
	LI = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	wq = Fn585(m, eJ, LI)
	a = m.M
	switch wq + 1 {
	case 0:
		aE = wq
		goto h
	case 1:
		goto kr
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = 2
	aE = 0
	goto h
kr:
	LJ = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	wr = Fn585(m, eJ, LJ)
	a = m.M
	switch wr + 1 {
	case 0:
		aE = wr
		goto h
	case 1:
		goto ks
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = 3
	aE = 0
	goto h
ks:
	*(*int32)(unsafe.Add(a, uint32(eK))) = eJ
	LK = *(*int32)(unsafe.Add(a, _consts[0]))
	LL = Fn4103(m, LK, 16980362, eK)
	a = m.M
	aE = -1
	goto h
kq:
	N = Fn4698(m, l3, 36)
	a = m.M
	if N == 0 {
		eM = 0
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 27
	*(*int32)(unsafe.Add(a, uint32(N+32))) = LO
	*(*int32)(unsafe.Add(a, uint32(N+28))) = LN
	*(*int32)(unsafe.Add(a, uint32(N+24))) = LM
	*(*int32)(unsafe.Add(a, uint32(N+20))) = d
	*(*int32)(unsafe.Add(a, uint32(N+8))) = wu
	*(*int32)(unsafe.Add(a, uint32(N+4))) = bF
	eM = N
	goto dd
j6:
	Mv = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	Mw = *(*int32)(unsafe.Add(a, _consts[1]))
	w7 = Fn586(m, Mw, l1, Mv)
	a = m.M
	switch w7 + 1 {
	case 0:
		c = w7
		goto b
	case 1:
		goto kt
	default:
	}
	jc = -1
	Mx = *(*int32)(unsafe.Add(a, uint32(l0+832)))
	My = Fn2158(m, l1, Mx, b+300)
	a = m.M
	if My < 0 {
		c = jc
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bK == 0 {
		goto ku
	}
	if bK != 20198636 {
		goto kv
	}
ku:
	if bK == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	w8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < w8 {
		goto be
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = w9
	if w9 != 0 {
		goto be
	}
	Fn2144(m, bK)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
K:
	MC = *(*int32)(unsafe.Add(a, uint32(l0+980)))
	MD = Fn2158(m, l1, MC, b+300)
	a = m.M
	if MD < 0 {
		c = jc
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bL == 0 {
		goto kw
	}
	if bL != 20198636 {
		goto kx
	}
kw:
	if bL == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	xf = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < xf {
		goto bf
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = xg
	if xg != 0 {
		goto bf
	}
	Fn2144(m, bL)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
L:
	MH = *(*int32)(unsafe.Add(a, uint32(l0+920)))
	MI = Fn2158(m, l1, MH, b+300)
	a = m.M
	if MI < 0 {
		c = jc
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bM == 0 {
		goto ky
	}
	if bM != 20198636 {
		goto kz
	}
ky:
	if bM == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	xm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < xm {
		goto bg
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = xn
	if xn != 0 {
		goto bg
	}
	Fn2144(m, bM)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
M:
	MM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	MN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	MO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	MP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	MQ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	MR = *(*int32)(unsafe.Add(a, uint32(b)+284))
	xt = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(l3+xt)))
	xu = *(*int32)(unsafe.Add(a, uint32(b4+xt)))
	xv = 40
	xw = xu + xv
	MS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uint32(MS) < uint32(xw) {
		goto kA
	}
	MT = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	xy = b4
	xz = xu
	xA = xw
	xB = MT
kB:
	*(*int32)(unsafe.Add(a, uint32(xy+4))) = xA
	xC = xB + xz
	if xC != 0 {
		goto kC
	}
kD:
	MU = Fn4137(m)
	a = m.M
	h = MU
kE:
	if h == 0 {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(h+12))) = MP
	*(*int32)(unsafe.Add(a, uint32(h+8))) = MQ
	*(*int32)(unsafe.Add(a, uint32(h+4))) = MR
	*(*int32)(unsafe.Add(a, uint32(h))) = 29
	*(*int32)(unsafe.Add(a, uint32(h+32))) = MM
	*(*int32)(unsafe.Add(a, uint32(h+28))) = MN
	*(*int32)(unsafe.Add(a, uint32(h+24))) = MO
	*(*int32)(unsafe.Add(a, uint32(h+20))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	c = 0
	goto b
kG:
	eQ = wz
	goto ka
j8:
	wA = Fn4220(m, 20187664)
	a = m.M
	if wA == 0 {
		goto kG
	}
	aF = wA
	goto j9
kb:
	aG = *(*int32)(unsafe.Add(a, uint32(i2+8)))
	if uint32(aG) < 1073741825 {
		goto kH
	}
	L4 = Fn4137(m)
	a = m.M
	bI = 0
bh:
	if bI == 0 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if aG < 1 {
		goto kI
	}
	eR = 0
	wL = i5
	wM = aG
kJ:
	L7 = *(*int32)(unsafe.Add(a, uint32(wL+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(L7+eR)))
	wN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < wN {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = wN + 1
kK:
	wO = 0
	i6 = m.G0
	wP = *(*int32)(unsafe.Add(a, _consts[1]))
	wQ = *(*int32)(unsafe.Add(a, uint32(wP+788)))
	if uint32(wQ) <= uint32(i6) {
		i7 = wO
		goto de
	}
	if uint32(i6) < uint32(wQ+-16384) {
		i7 = wO
		goto de
	}
	Ma = Fn3723(m, wP, 16933344)
	a = m.M
	i7 = base.B2i32(Ma != 0)
de:
	m.G0 = i6
	if i7 != 0 {
		goto a
	}
	Mb = Fn3546(m, l0, bJ, b+280, l3)
	a = m.M
	wR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < wR {
		goto df
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = wS
	if wS != 0 {
		goto df
	}
	Fn2144(m, bJ)
	a = m.M
df:
	if Mb != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Mc = *(*int32)(unsafe.Add(a, uint32(i8+8)))
	if aG == Mc {
		goto kL
	}
	Md = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Md, 16882927)
	a = m.M
	goto a
kc:
	wK = wJ + 1
	goto kd
kH:
	if aG != 0 {
		goto kM
	}
	i3 = 0
kN:
	if !(uint32(i3) < 4294967284) {
		L5 = Fn4137(m)
		a = m.M
		bI = 0
		goto bh
	}
	i4 = i3 + 12
	bH = Fn4698(m, l3, i4)
	a = m.M
	if bH != 0 {
		goto kO
	}
	L6 = Fn4137(m)
	a = m.M
	bI = 0
	goto bh
kM:
	i3 = aG<<2 + -4
	goto kN
kO:
	if i4 == 0 {
		goto kP
	}
	base.MemoryFill(m, bH, int32(0), i4)
kP:
	*(*int32)(unsafe.Add(a, uint32(bH+4))) = bH + 8
	*(*int32)(unsafe.Add(a, uint32(bH))) = aG
	bI = bH
	goto bh
N:
	Mf = *(*int32)(unsafe.Add(a, uint32(l0+684)))
	Mg = Fn2158(m, l1, Mf, b+300)
	a = m.M
	if Mg < 0 {
		c = eN
		goto b
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if Mh != 0 {
		goto kQ
	}
	Mi = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Mi, 16925224)
	a = m.M
	c = eN
	goto b
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	wU = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < wU {
		goto N
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = wV
	if wV != 0 {
		goto N
	}
	Fn2144(m, eS)
	a = m.M
	goto N
kI:
	if i5 == 0 {
		goto N
	}
	eS = i5
	goto dg
kL:
	Me = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(bI+8+eR))) = Me
	wT = wM + -1
	if wT != 0 {
		eR = eR + 4
		wL = i8
		wM = wT
		goto kJ
	}
	eS = i8
	goto dg
kQ:
	wW = 0
	i9 = m.G0
	wX = *(*int32)(unsafe.Add(a, _consts[1]))
	wY = *(*int32)(unsafe.Add(a, uint32(wX+788)))
	if uint32(wY) <= uint32(i9) {
		ja = wW
		goto dh
	}
	if uint32(i9) < uint32(wY+-16384) {
		ja = wW
		goto dh
	}
	Mj = Fn3723(m, wX, 16933344)
	a = m.M
	ja = base.B2i32(Mj != 0)
dh:
	m.G0 = i9
	if ja != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	jb = b + 284
	Mk = m.G0
	eU = Mk - 16
	m.G0 = eU
	Ml = *(*int32)(unsafe.Add(a, uint32(l0+300)))
	wZ = Fn585(m, eT, Ml)
	a = m.M
	switch wZ + 1 {
	case 0:
		aH = wZ
		goto i
	case 1:
		goto kR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = 1
	aH = 0
i:
	m.G0 = eU + 16
	if aH != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eV == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	w2 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < w2 {
		goto bi
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = w3
	if w3 != 0 {
		goto bi
	}
	Fn2144(m, eV)
	a = m.M
bi:
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Mq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Mr = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if w4 != 0 {
		goto kS
	}
	Mt = 0
	Mu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Mu, 16925190)
	a = m.M
	eW = Mt
di:
	*(*int32)(unsafe.Add(a, uint32(l2))) = eW
	w6 = 0
	if eW == w6 {
		goto a
	}
	c = w6
	goto b
kR:
	Mm = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	w0 = Fn585(m, eT, Mm)
	a = m.M
	switch w0 + 1 {
	case 0:
		aH = w0
		goto i
	case 1:
		goto kT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = 2
	aH = 0
	goto i
kT:
	Mn = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	w1 = Fn585(m, eT, Mn)
	a = m.M
	switch w1 + 1 {
	case 0:
		aH = w1
		goto i
	case 1:
		goto kU
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = 3
	aH = 0
	goto i
kU:
	*(*int32)(unsafe.Add(a, uint32(eU))) = eT
	Mo = *(*int32)(unsafe.Add(a, _consts[0]))
	Mp = Fn4103(m, Mo, 16980362, eU)
	a = m.M
	aH = -1
	goto i
kS:
	O = Fn4698(m, l3, 36)
	a = m.M
	if O == 0 {
		eW = 0
		goto di
	}
	w5 = 28
	*(*int32)(unsafe.Add(a, uint32(O))) = w5
	*(*int32)(unsafe.Add(a, uint32(O+32))) = Ms
	*(*int32)(unsafe.Add(a, uint32(O+w5))) = Mr
	*(*int32)(unsafe.Add(a, uint32(O+24))) = Mq
	*(*int32)(unsafe.Add(a, uint32(O+20))) = d
	*(*int32)(unsafe.Add(a, uint32(O+8))) = w4
	*(*int32)(unsafe.Add(a, uint32(O+4))) = bI
	eW = O
	goto di
kt:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	MW = *(*int32)(unsafe.Add(a, _consts[0]))
	MX = Fn4103(m, MW, 16980448, b+272)
	a = m.M
	goto a
kv:
	xa = 0
	jd = m.G0
	xb = *(*int32)(unsafe.Add(a, _consts[1]))
	xc = *(*int32)(unsafe.Add(a, uint32(xb+788)))
	if uint32(xc) <= uint32(jd) {
		je = xa
		goto dj
	}
	if uint32(jd) < uint32(xc+-16384) {
		je = xa
		goto dj
	}
	Mz = Fn3723(m, xb, 16933445)
	a = m.M
	je = base.B2i32(Mz != 0)
dj:
	m.G0 = jd
	if je != 0 {
		goto a
	}
	MA = *(*int32)(unsafe.Add(a, uint32(b)+300))
	MB = Fn3546(m, l0, MA, b+284, l3)
	a = m.M
	if MB != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eX == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	xd = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < xd {
		goto K
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = xe
	if xe != 0 {
		goto K
	}
	Fn2144(m, eX)
	a = m.M
	goto K
kx:
	xh = 0
	jf = m.G0
	xi = *(*int32)(unsafe.Add(a, _consts[1]))
	xj = *(*int32)(unsafe.Add(a, uint32(xi+788)))
	if uint32(xj) <= uint32(jf) {
		jg = xh
		goto dk
	}
	if uint32(jf) < uint32(xj+-16384) {
		jg = xh
		goto dk
	}
	ME = Fn3723(m, xi, 16933445)
	a = m.M
	jg = base.B2i32(ME != 0)
dk:
	m.G0 = jf
	if jg != 0 {
		goto a
	}
	MF = *(*int32)(unsafe.Add(a, uint32(b)+300))
	MG = Fn3546(m, l0, MF, b+280, l3)
	a = m.M
	if MG != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eY == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	xk = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < xk {
		goto L
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = xl
	if xl != 0 {
		goto L
	}
	Fn2144(m, eY)
	a = m.M
	goto L
kz:
	xo = 0
	jh = m.G0
	xp = *(*int32)(unsafe.Add(a, _consts[1]))
	xq = *(*int32)(unsafe.Add(a, uint32(xp+788)))
	if uint32(xq) <= uint32(jh) {
		ji = xo
		goto dl
	}
	if uint32(jh) < uint32(xq+-16384) {
		ji = xo
		goto dl
	}
	MJ = Fn3723(m, xp, 16933445)
	a = m.M
	ji = base.B2i32(MJ != 0)
dl:
	m.G0 = jh
	if ji != 0 {
		goto a
	}
	MK = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ML = Fn3546(m, l0, MK, b+276, l3)
	a = m.M
	if ML != 0 {
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if eZ == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	xr = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < xr {
		goto M
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = xs
	if xs != 0 {
		goto M
	}
	Fn2144(m, eZ)
	a = m.M
	goto M
kF:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
kC:
	MV = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	xD = *(*int32)(unsafe.Add(a, uint32(MV+8)))
	if xD == 0 {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = xD
kV:
	h = xC
	goto kE
kA:
	P = Fn2362(m, 8208)
	a = m.M
	if P == 0 {
		goto kD
	}
	xx = 8
	*(*int32)(unsafe.Add(a, uint32(P+xx))) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = 8192
	jj = P + 16
	*(*int32)(unsafe.Add(a, uint32(P+12))) = jj
	*(*int32)(unsafe.Add(a, uint32(b4+xx))) = P
	jk = (P+23)&-8 - jj
	*(*int32)(unsafe.Add(a, uint32(P+4))) = jk
	xy = P
	xz = jk
	xA = jk + xv
	xB = jj
	goto kB
dq:
	xE = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < xE {
		c = -1
		goto b
	}
	jl = -1
	xF = xE + jl
	*(*int32)(unsafe.Add(a, uint32(e0))) = xF
	if xF != 0 {
		c = jl
		goto b
	}
	Fn2144(m, e0)
	a = m.M
	c = jl
	goto b
}
func Fn3580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, ej, b, d, ek, el, bj, bk, bl, S, T, em, en, bm, l, bn int32
	var bo, bp, bq, az, br, eo, bs, ep, U, aA, bt, eq, er, bu, bv, bw int32
	var es, n, et, eu, V, ev, ew, bx, by, P, bz, bA, aB, bB, ex, ey int32
	var bC, aC, i, bD, aD, aE, bE, bF, bG, bH, bI, ez, eA, bJ, o, eB int32
	var eC, bK, aF, bL, W, bM, eD, y, bN, z, bO, bP, eE, e, eF, X int32
	var eG, eH, eI, eJ, eK, bQ, eL, bR, eM, eN, bS, eO, eP, bT, bU, aG int32
	var eQ, eR, eS, bV, Y, bW, bX, eT, eU, bY, bZ, b0, Z, aa, eV, eW int32
	var b1, p, b2, b3, b4, b5, aH, b6, eX, b7, eY, ab, aI, b8, eZ, e0 int32
	var b9, ca, cb, e1, q, e2, e3, ac, e4, e5, cc, cd, Q, ce, cf, aJ int32
	var cg, e6, e7, ch, aK, j, ci, aL, aM, cj, ck, cl, cm, cn, e8, e9 int32
	var co, r, fa, fb, cp, aN, cq, ad, cr, fc, A, cs, B, ct, cu, fd int32
	var f, fe, ae, ff, fg, fh, fi, fj, cv, fk, cw, fl, fm, cx, fn, fo int32
	var cy, cz, aO, fp, fq, fr, cA, af, cB, cC, fs, ft, C, cD, cE, cF int32
	var aP, cG, cH, fu, aQ, fv, fw, ag, cI, cJ, fx, fy, cK, cL, cM, ah int32
	var ai, fz, fA, cN, s, cO, cP, cQ, cR, aR, cS, fB, cT, fC, aj, aS int32
	var cU, fD, fE, cV, cW, cX, fF, t, fG, aT, fH, aU, D, fI, E, aV int32
	var cY, ak, cZ, fJ, F, c0, G, c1, c2, fK, g, fL, al, fM, fN, fO int32
	var fP, fQ, c3, fR, c4, fS, fT, c5, fU, fV, c6, c7, aW, fW, fX, fY int32
	var c8, am, c9, da, fZ, f0, db, dc, dd, an, ao, f1, f2, de, u, df int32
	var dg, dh, di, aX, dj, f3, dk, f4, ap, aY, dl, f5, f6, dm, dn, do int32
	var f7, v, f8, aZ, f9, a0, H, ga, I, a1, dp, aq, dq, gb, J, dr int32
	var ds, a2, dt, du, gc, a3, gd, dv, dw, a4, ge, gf, gg, dx, ar, dy int32
	var dz, gh, gi, K, dA, dB, dC, a5, dD, dE, gj, a6, gk, gl, as, dF int32
	var dG, gm, gn, dH, dI, dJ, at, au, gp, gq, dK, w, dL, dM, dN, dO int32
	var a7, dP, gr, dQ, gs, av, a8, dR, gt, gu, dS, dT, dU, gv, x, gw int32
	var a9, gx, ba, L, gy, N, bb, dV, aw, dW, gz, O, dX, dY, bc, dZ int32
	var d0, gA, bd, gB, d1, d2, be, gC, gD, gE, d3, ax, d4, d5, gF, gG int32
	var d6, R, d7, d8, d9, gH, gI, k, ea, bf, bg, eb, ec, ed, ee, ef int32
	var gJ, gK, eg, h, ay, eh, bh, ei, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = es, eu, ew, eC, eK, eO, e1, e3, e5, fb, fj, fn, fF, fG, fH, fI
	_, _, _, _, _, _, _, _, _, _ = fQ, fU, f7, f8, f9, ga, gv, gw, gx, gy
	bi = 0
	ej = m.G0
	b = ej - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	d = -1
	ek = *(*int32)(unsafe.Add(a, uint32(l0+896)))
	el = Fn2158(m, l1, ek, b+92)
	a = m.M
	if el < bi {
		c = d
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bj != 0 {
		aA = bj
		goto F
	}
	bk = 0
	bl = 0
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	if T == bl {
		goto G
	}
	em = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))) = em
	en = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7]))) = en + -1
	Fn2197(m, T)
	a = m.M
	l = T
H:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+3836)))
	bp = bo + 4
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	az = l + -8
	*(*int32)(unsafe.Add(a, uint32(bq))) = az
	br = l + -4
	eo = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bq | eo&3
	*(*int32)(unsafe.Add(a, uint32(l+16))) = bk
	*(*int32)(unsafe.Add(a, uint32(l+8))) = bk
	bs = bn + 3824
	ep = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ep + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = bo
	*(*int32)(unsafe.Add(a, uint32(bp))) = az
	U = l
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U == 0 {
		c = d
		goto b
	}
	aA = U
F:
	bt = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bt+87))))
	if eq&2 != 0 {
		goto J
	}
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	bv = Fn12692(m, bu, 46)
	a = m.M
	if bv != 0 {
		goto K
	}
	bw = bu
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	es = Fn4103(m, er, 16853760, b)
	a = m.M
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		c = d
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eh {
		c = d
		goto b
	}
	bh = -1
	ei = eh + bh
	*(*int32)(unsafe.Add(a, uint32(ay))) = ei
	if ei != 0 {
		c = bh
		goto b
	}
	Fn2144(m, ay)
	a = m.M
	c = bh
b:
	m.G0 = b + 96
	return c
M:
	U = bl
	goto I
G:
	bm = Fn4220(m, 20187664)
	a = m.M
	if bm == 0 {
		goto M
	}
	l = bm
	goto H
N:
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*int32)(unsafe.Add(a, uint32(h+24))) = N
	*(*int32)(unsafe.Add(a, uint32(h+20))) = gF
	*(*int32)(unsafe.Add(a, uint32(h+16))) = I
	*(*int32)(unsafe.Add(a, uint32(h+12))) = E
	*(*int32)(unsafe.Add(a, uint32(h+8))) = gG
	*(*int32)(unsafe.Add(a, uint32(h+4))) = r
	c = 0
	goto b
J:
	n = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	if uint32(n) < 1073741825 {
		goto O
	}
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	eu = Fn1132(m, et)
	a = m.M
	goto a
K:
	bw = bv + 1
	goto L
O:
	if n != 0 {
		goto P
	}
	V = 0
Q:
	if !(uint32(V) < 4294967284) {
		ev = *(*int32)(unsafe.Add(a, _consts[1]))
		ew = Fn1132(m, ev)
		a = m.M
		goto a
	}
	bx = V + 12
	by = 4
	P = *(*int32)(unsafe.Add(a, uint32(l3+by)))
	bz = *(*int32)(unsafe.Add(a, uint32(P+by)))
	bA = V + 19
	aB = bA & -8
	bB = bz + aB
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(ex) < uint32(bB) {
		goto R
	}
	ey = *(*int32)(unsafe.Add(a, uint32(P+12)))
	bE = P
	bF = bz
	bG = bB
	bH = ey
S:
	*(*int32)(unsafe.Add(a, uint32(bE+4))) = bG
	bI = bH + bF
	if bI != 0 {
		goto T
	}
U:
	ez = Fn4137(m)
	a = m.M
	o = ez
V:
	if o != 0 {
		goto W
	}
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	eC = Fn1132(m, eB)
	a = m.M
	goto a
P:
	V = n<<2 + -4
	goto Q
W:
	if bx == 0 {
		goto X
	}
	base.MemoryFill(m, o, int32(0), bx)
X:
	bK = o + 8
	*(*int32)(unsafe.Add(a, uint32(o+4))) = bK
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto Y
	}
	bL = aF
	W = 0
	bM = n
Z:
	eD = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	y = *(*int32)(unsafe.Add(a, uint32(eD+W)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bN + 1
aa:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = *(*int32)(unsafe.Add(a, uint32(z+788)))
	if uint32(bO) <= uint32(b) {
		goto o
	}
	if uint32(b) < uint32(bO+-16384) {
		goto o
	}
	bP = 16931150
	eE = m.G0
	e = eE - 112
	m.G0 = e
	eF = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if uint32(e) < uint32(eF) {
		goto ab
	}
	X = z + 44
	eG = *(*int32)(unsafe.Add(a, uint32(X)))
	if eG != 0 {
		bR = 0
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	eH = *(*int32)(unsafe.Add(a, uint32(z+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bP
	eI = base.I32_div_s(eH-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eI
	eJ = *(*int32)(unsafe.Add(a, _consts[2]))
	eK = Fn4108(m, z, eJ, 16857192, e+16)
	a = m.M
	bQ = -1
	eL = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = eL + bQ
	bR = bQ
ac:
	m.G0 = e + 112
	if bR != 0 {
		goto a
	}
o:
	eP = Fn3593(m, l0, y, b+88, l3)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto p
	}
	Fn2144(m, y)
	a = m.M
p:
	if eP != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eQ = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if n == eQ {
		goto ad
	}
	eR = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, eR, 16884185)
	a = m.M
	goto a
T:
	eA = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(eA+8)))
	if bJ == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = bJ
ae:
	o = bI
	goto V
R:
	bC = 8192
	if uint32(bA) < uint32(bC) {
		goto af
	}
	aC = aB
ag:
	i = Fn2362(m, aC+16)
	a = m.M
	if i == 0 {
		goto U
	}
	bD = 8
	*(*int32)(unsafe.Add(a, uint32(i+bD))) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	aD = i + 16
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aD
	*(*int32)(unsafe.Add(a, uint32(P+bD))) = i
	aE = (i+23)&-8 - aD
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aE
	bE = i
	bF = aE
	bG = aE + aB
	bH = aD
	goto S
af:
	aC = bC
	goto ag
c:
	eT = *(*int32)(unsafe.Add(a, uint32(l0+608)))
	eU = Fn2158(m, l1, eT, b+92)
	a = m.M
	if eU < 0 {
		c = d
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bY != 0 {
		aI = bY
		goto ah
	}
	bZ = 0
	b0 = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if aa == b0 {
		goto ai
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6]))) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7]))) = eW + -1
	Fn2197(m, aa)
	a = m.M
	p = aa
aj:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+3836)))
	b4 = b3 + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aH = p + -8
	*(*int32)(unsafe.Add(a, uint32(b5))) = aH
	b6 = p + -4
	eX = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 | eX&3
	*(*int32)(unsafe.Add(a, uint32(p+16))) = bZ
	*(*int32)(unsafe.Add(a, uint32(p+8))) = bZ
	b7 = b2 + 3824
	eY = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = eY + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = b3
	*(*int32)(unsafe.Add(a, uint32(b4))) = aH
	ab = p
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	if ab == 0 {
		c = d
		goto b
	}
	aI = ab
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b8+87))))
	if eZ&2 != 0 {
		goto al
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	ca = Fn12692(m, b9, 46)
	a = m.M
	if ca != 0 {
		goto am
	}
	cb = b9
an:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb
	e1 = Fn4103(m, e0, 16853819, b+16)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX
	if bX != 0 {
		goto c
	}
	Fn2144(m, Y)
	a = m.M
	goto c
Y:
	if aF == 0 {
		goto c
	}
	Y = aF
	goto q
ab:
	eM = *(*int32)(unsafe.Add(a, uint32(z+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bP
	eN = base.I32_div_s(eM-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	bS = e + 32
	eO = Fn12657(m, bS, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bK+W))) = eS
	bV = bM + -1
	if bV != 0 {
		bL = aG
		W = W + 4
		bM = bV
		goto Z
	}
	Y = aG
	goto q
ao:
	ab = b0
	goto ak
ai:
	b1 = Fn4220(m, 20187664)
	a = m.M
	if b1 == 0 {
		goto ao
	}
	p = b1
	goto aj
al:
	q = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if uint32(q) < 1073741825 {
		goto ap
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[1]))
	e3 = Fn1132(m, e2)
	a = m.M
	goto a
am:
	cb = ca + 1
	goto an
ap:
	if q != 0 {
		goto aq
	}
	ac = 0
ar:
	if !(uint32(ac) < 4294967284) {
		e4 = *(*int32)(unsafe.Add(a, _consts[1]))
		e5 = Fn1132(m, e4)
		a = m.M
		goto a
	}
	cc = ac + 12
	cd = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l3+cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(Q+cd)))
	cf = ac + 19
	aJ = cf & -8
	cg = ce + aJ
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(e6) < uint32(cg) {
		goto as
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	cj = Q
	ck = ce
	cl = cg
	cm = e7
at:
	*(*int32)(unsafe.Add(a, uint32(cj+4))) = cl
	cn = cm + ck
	if cn != 0 {
		goto au
	}
av:
	e8 = Fn4137(m)
	a = m.M
	r = e8
aw:
	if r != 0 {
		goto ax
	}
	fa = *(*int32)(unsafe.Add(a, _consts[1]))
	fb = Fn1132(m, fa)
	a = m.M
	goto a
aq:
	ac = q<<2 + -4
	goto ar
ax:
	if cc == 0 {
		goto ay
	}
	base.MemoryFill(m, r, int32(0), cc)
ay:
	cp = r + 8
	*(*int32)(unsafe.Add(a, uint32(r+4))) = cp
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == 0 {
		goto az
	}
	cq = aN
	ad = 0
	cr = q
aA:
	fc = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	A = *(*int32)(unsafe.Add(a, uint32(fc+ad)))
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cs + 1
aB:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*int32)(unsafe.Add(a, uint32(B+788)))
	if uint32(ct) <= uint32(b) {
		goto r
	}
	if uint32(b) < uint32(ct+-16384) {
		goto r
	}
	cu = 16931150
	fd = m.G0
	f = fd - 112
	m.G0 = f
	fe = *(*int32)(unsafe.Add(a, uint32(B+792)))
	if uint32(f) < uint32(fe) {
		goto aC
	}
	ae = B + 44
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ff != 0 {
		cw = 0
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	fg = *(*int32)(unsafe.Add(a, uint32(B+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cu
	fh = base.I32_div_s(fg-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fh
	fi = *(*int32)(unsafe.Add(a, _consts[2]))
	fj = Fn4108(m, B, fi, 16857192, f+16)
	a = m.M
	cv = -1
	fk = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = fk + cv
	cw = cv
aD:
	m.G0 = f + 112
	if cw != 0 {
		goto a
	}
r:
	fo = Fn3593(m, l0, A, b+88, l3)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto s
	}
	Fn2144(m, A)
	a = m.M
s:
	if fo != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fp = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if q == fp {
		goto aE
	}
	fq = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, fq, 16884245)
	a = m.M
	goto a
au:
	e9 = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	co = *(*int32)(unsafe.Add(a, uint32(e9+8)))
	if co == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = co
aF:
	r = cn
	goto aw
as:
	ch = 8192
	if uint32(cf) < uint32(ch) {
		goto aG
	}
	aK = aJ
aH:
	j = Fn2362(m, aK+16)
	a = m.M
	if j == 0 {
		goto av
	}
	ci = 8
	*(*int32)(unsafe.Add(a, uint32(j+ci))) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	aL = j + 16
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aL
	*(*int32)(unsafe.Add(a, uint32(Q+ci))) = j
	aM = (j+23)&-8 - aL
	*(*int32)(unsafe.Add(a, uint32(j+4))) = aM
	cj = j
	ck = aM
	cl = aM + aJ
	cm = aL
	goto at
aG:
	aK = ch
	goto aH
d:
	fs = *(*int32)(unsafe.Add(a, uint32(l0+992)))
	ft = Fn2158(m, l1, fs, b+92)
	a = m.M
	if ft < 0 {
		c = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if C == 0 {
		goto aI
	}
	if C != 20198636 {
		goto aJ
	}
aI:
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto j
	}
	Fn2144(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
e:
	fx = *(*int32)(unsafe.Add(a, uint32(l0+816)))
	fy = Fn2158(m, l1, fx, b+92)
	a = m.M
	if fy < 0 {
		c = d
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cK != 0 {
		aS = cK
		goto aK
	}
	cL = 0
	cM = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	if ai == cM {
		goto aL
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6]))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7]))) = fA + -1
	Fn2197(m, ai)
	a = m.M
	s = ai
aM:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+3836)))
	cQ = cP + 4
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aR = s + -8
	*(*int32)(unsafe.Add(a, uint32(cR))) = aR
	cS = s + -4
	fB = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR | fB&3
	*(*int32)(unsafe.Add(a, uint32(s+16))) = cL
	*(*int32)(unsafe.Add(a, uint32(s+8))) = cL
	cT = cO + 3824
	fC = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = fC + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cP
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aR
	aj = s
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	if aj == 0 {
		c = d
		goto b
	}
	aS = aj
aK:
	cU = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cU+87))))
	if fD&2 != 0 {
		goto aO
	}
	fE = *(*int32)(unsafe.Add(a, _consts[0]))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	cW = Fn12692(m, cV, 46)
	a = m.M
	if cW != 0 {
		goto aP
	}
	cX = cV
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cX
	fF = Fn4103(m, fE, 16853702, b+32)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		goto d
	}
	Fn2144(m, af)
	a = m.M
	goto d
az:
	if aN == 0 {
		goto d
	}
	af = aN
	goto t
aC:
	fl = *(*int32)(unsafe.Add(a, uint32(B+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cu
	fm = base.I32_div_s(fl-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	cx = f + 32
	fn = Fn12657(m, cx, 80, 16857148, f)
	a = m.M
	Fn4734(m, 16893317, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(cp+ad))) = fr
	cA = cr + -1
	if cA != 0 {
		cq = aO
		ad = ad + 4
		cr = cA
		goto aA
	}
	af = aO
	goto t
aJ:
	cF = 0
	aP = m.G0
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+788)))
	if uint32(cH) <= uint32(aP) {
		aQ = cF
		goto u
	}
	if uint32(aP) < uint32(cH+-16384) {
		aQ = cF
		goto u
	}
	fu = Fn3723(m, cG, 16931150)
	a = m.M
	aQ = base.B2i32(fu != 0)
u:
	m.G0 = aP
	if aQ != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fw = Fn3593(m, l0, fv, b+88, l3)
	a = m.M
	if fw != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto e
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto e
	}
	Fn2144(m, ag)
	a = m.M
	goto e
aR:
	aj = cM
	goto aN
aL:
	cN = Fn4220(m, 20187664)
	a = m.M
	if cN == 0 {
		goto aR
	}
	s = cN
	goto aM
aO:
	t = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if uint32(t) < 1073741825 {
		goto aS
	}
	fG = Fn4137(m)
	a = m.M
	E = 0
k:
	if E == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t < 1 {
		goto aT
	}
	cY = aV
	ak = 0
	cZ = t
aU:
	fJ = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	F = *(*int32)(unsafe.Add(a, uint32(fJ+ak)))
	c0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c0 + 1
aV:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = *(*int32)(unsafe.Add(a, uint32(G+788)))
	if uint32(c1) <= uint32(b) {
		goto v
	}
	if uint32(b) < uint32(c1+-16384) {
		goto v
	}
	c2 = 16931150
	fK = m.G0
	g = fK - 112
	m.G0 = g
	fL = *(*int32)(unsafe.Add(a, uint32(G+792)))
	if uint32(g) < uint32(fL) {
		goto aW
	}
	al = G + 44
	fM = *(*int32)(unsafe.Add(a, uint32(al)))
	if fM != 0 {
		c4 = 0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	fN = *(*int32)(unsafe.Add(a, uint32(G+784)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c2
	fO = base.I32_div_s(fN-g, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fO
	fP = *(*int32)(unsafe.Add(a, _consts[2]))
	fQ = Fn4108(m, G, fP, 16857192, g+16)
	a = m.M
	c3 = -1
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fR + c3
	c4 = c3
aX:
	m.G0 = g + 112
	if c4 != 0 {
		goto a
	}
v:
	fV = Fn3593(m, l0, F, b+84, l3)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c6 {
		goto w
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c7
	if c7 != 0 {
		goto w
	}
	Fn2144(m, F)
	a = m.M
w:
	if fV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fW = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if t == fW {
		goto aY
	}
	fX = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, fX, 16884126)
	a = m.M
	goto a
aP:
	cX = cW + 1
	goto aQ
aS:
	if t != 0 {
		goto aZ
	}
	aT = 0
a0:
	if !(uint32(aT) < 4294967284) {
		fH = Fn4137(m)
		a = m.M
		E = 0
		goto k
	}
	aU = aT + 12
	D = Fn4698(m, l3, aU)
	a = m.M
	if D != 0 {
		goto a1
	}
	fI = Fn4137(m)
	a = m.M
	E = 0
	goto k
aZ:
	aT = t<<2 + -4
	goto a0
a1:
	if aU == 0 {
		goto a2
	}
	base.MemoryFill(m, D, int32(0), aU)
a2:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = D + 8
	*(*int32)(unsafe.Add(a, uint32(D))) = t
	E = D
	goto k
f:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+800)))
	f0 = Fn2158(m, l1, fZ, b+92)
	a = m.M
	if f0 < 0 {
		c = d
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if db != 0 {
		aY = db
		goto a3
	}
	dc = 0
	dd = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	if ao == dd {
		goto a4
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6]))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7]))) = f2 + -1
	Fn2197(m, ao)
	a = m.M
	u = ao
a5:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = 0
	df = *(*int32)(unsafe.Add(a, _consts[5]))
	dg = *(*int32)(unsafe.Add(a, uint32(df+3836)))
	dh = dg + 4
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aX = u + -8
	*(*int32)(unsafe.Add(a, uint32(di))) = aX
	dj = u + -4
	f3 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = di | f3&3
	*(*int32)(unsafe.Add(a, uint32(u+16))) = dc
	*(*int32)(unsafe.Add(a, uint32(u+8))) = dc
	dk = df + 3824
	f4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dg
	*(*int32)(unsafe.Add(a, uint32(dh))) = aX
	ap = u
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	if ap == 0 {
		c = d
		goto b
	}
	aY = ap
a3:
	dl = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(dl+87))))
	if f5&2 != 0 {
		goto a7
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+12)))
	dn = Fn12692(m, dm, 46)
	a = m.M
	if dn != 0 {
		goto a8
	}
	do = dm
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do
	f7 = Fn4103(m, f6, 16852316, b+48)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c9 {
		goto f
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = da
	if da != 0 {
		goto f
	}
	Fn2144(m, am)
	a = m.M
	goto f
aT:
	if aV == 0 {
		goto f
	}
	am = aV
	goto x
aW:
	fS = *(*int32)(unsafe.Add(a, uint32(G+784)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c2
	fT = base.I32_div_s(fS-g, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	c5 = g + 32
	fU = Fn12657(m, c5, 80, 16857148, g)
	a = m.M
	Fn4734(m, 16893317, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(E+8+ak))) = fY
	c8 = cZ + -1
	if c8 != 0 {
		cY = aW
		ak = ak + 4
		cZ = c8
		goto aU
	}
	am = aW
	goto x
ba:
	ap = dd
	goto a6
a4:
	de = Fn4220(m, 20187664)
	a = m.M
	if de == 0 {
		goto ba
	}
	u = de
	goto a5
a7:
	v = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if uint32(v) < 1073741825 {
		goto bb
	}
	f8 = Fn4137(m)
	a = m.M
	I = 0
l:
	if I == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v < 1 {
		goto bc
	}
	dp = a1
	aq = 0
	dq = v
bd:
	gb = *(*int32)(unsafe.Add(a, uint32(dp+12)))
	J = *(*int32)(unsafe.Add(a, uint32(gb+aq)))
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dr {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dr + 1
be:
	ds = 0
	a2 = m.G0
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	du = *(*int32)(unsafe.Add(a, uint32(dt+788)))
	if uint32(du) <= uint32(a2) {
		a3 = ds
		goto y
	}
	if uint32(a2) < uint32(du+-16384) {
		a3 = ds
		goto y
	}
	gc = Fn3723(m, dt, 16931150)
	a = m.M
	a3 = base.B2i32(gc != 0)
y:
	m.G0 = a2
	if a3 != 0 {
		goto a
	}
	gd = Fn3546(m, l0, J, b+84, l3)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto z
	}
	Fn2144(m, J)
	a = m.M
z:
	if gd != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ge = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	if v == ge {
		goto bf
	}
	gf = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, gf, 16882715)
	a = m.M
	goto a
a8:
	do = dn + 1
	goto a9
bb:
	if v != 0 {
		goto bg
	}
	aZ = 0
bh:
	if !(uint32(aZ) < 4294967284) {
		f9 = Fn4137(m)
		a = m.M
		I = 0
		goto l
	}
	a0 = aZ + 12
	H = Fn4698(m, l3, a0)
	a = m.M
	if H != 0 {
		goto bi
	}
	ga = Fn4137(m)
	a = m.M
	I = 0
	goto l
bg:
	aZ = v<<2 + -4
	goto bh
bi:
	if a0 == 0 {
		goto bj
	}
	base.MemoryFill(m, H, int32(0), a0)
bj:
	*(*int32)(unsafe.Add(a, uint32(H+4))) = H + 8
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	I = H
	goto l
g:
	gh = *(*int32)(unsafe.Add(a, uint32(l0+804)))
	gi = Fn2158(m, l1, gh, b+92)
	a = m.M
	if gi < 0 {
		c = d
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto bk
	}
	if K != 20198636 {
		goto bl
	}
bk:
	if K == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dB
	if dB != 0 {
		goto m
	}
	Fn2144(m, K)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
h:
	gm = *(*int32)(unsafe.Add(a, uint32(l0+696)))
	gn = Fn2158(m, l1, gm, b+92)
	a = m.M
	if gn < 0 {
		c = d
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dH != 0 {
		a8 = dH
		goto bm
	}
	dI = 0
	dJ = 0
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	if au == dJ {
		goto bn
	}
	gp = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6]))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7]))) = gq + -1
	Fn2197(m, au)
	a = m.M
	w = au
bo:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = 0
	dL = *(*int32)(unsafe.Add(a, _consts[5]))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+3836)))
	dN = dM + 4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	a7 = w + -8
	*(*int32)(unsafe.Add(a, uint32(dO))) = a7
	dP = w + -4
	gr = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dO | gr&3
	*(*int32)(unsafe.Add(a, uint32(w+16))) = dI
	*(*int32)(unsafe.Add(a, uint32(w+8))) = dI
	dQ = dL + 3824
	gs = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gs + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dM
	*(*int32)(unsafe.Add(a, uint32(dN))) = a7
	av = w
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	if av == 0 {
		c = d
		goto b
	}
	a8 = av
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dR+87))))
	if gt&2 != 0 {
		goto bq
	}
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+12)))
	dT = Fn12692(m, dS, 46)
	a = m.M
	if dT != 0 {
		goto br
	}
	dU = dS
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dU
	gv = Fn4103(m, gu, 16852375, b+64)
	a = m.M
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dz
	if dz != 0 {
		goto g
	}
	Fn2144(m, ar)
	a = m.M
	goto g
bc:
	if a1 == 0 {
		goto g
	}
	ar = a1
	goto A
bf:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(I+8+aq))) = gg
	dx = dq + -1
	if dx != 0 {
		dp = a4
		aq = aq + 4
		dq = dx
		goto bd
	}
	ar = a4
	goto A
bl:
	dC = 0
	a5 = m.G0
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+788)))
	if uint32(dE) <= uint32(a5) {
		a6 = dC
		goto B
	}
	if uint32(a5) < uint32(dE+-16384) {
		a6 = dC
		goto B
	}
	gj = Fn3723(m, dD, 16931150)
	a = m.M
	a6 = base.B2i32(gj != 0)
B:
	m.G0 = a5
	if a6 != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gl = Fn3593(m, l0, gk, b+84, l3)
	a = m.M
	if gl != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dF {
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dG
	if dG != 0 {
		goto h
	}
	Fn2144(m, as)
	a = m.M
	goto h
bt:
	av = dJ
	goto bp
bn:
	dK = Fn4220(m, 20187664)
	a = m.M
	if dK == 0 {
		goto bt
	}
	w = dK
	goto bo
bq:
	x = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	if uint32(x) < 1073741825 {
		goto bu
	}
	gw = Fn4137(m)
	a = m.M
	N = 0
n:
	if N == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x < 1 {
		goto bv
	}
	dV = bb
	aw = 0
	dW = x
bw:
	gz = *(*int32)(unsafe.Add(a, uint32(dV+12)))
	O = *(*int32)(unsafe.Add(a, uint32(gz+aw)))
	dX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dX {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dX + 1
bx:
	dY = 0
	bc = m.G0
	dZ = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+788)))
	if uint32(d0) <= uint32(bc) {
		bd = dY
		goto C
	}
	if uint32(bc) < uint32(d0+-16384) {
		bd = dY
		goto C
	}
	gA = Fn3723(m, dZ, 16931150)
	a = m.M
	bd = base.B2i32(gA != 0)
C:
	m.G0 = bc
	if bd != 0 {
		goto a
	}
	gB = Fn3546(m, l0, O, b+80, l3)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		goto D
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d2
	if d2 != 0 {
		goto D
	}
	Fn2144(m, O)
	a = m.M
D:
	if gB != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gC = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if x == gC {
		goto by
	}
	gD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, gD, 16882775)
	a = m.M
	goto a
br:
	dU = dT + 1
	goto bs
bu:
	if x != 0 {
		goto bz
	}
	a9 = 0
bA:
	if !(uint32(a9) < 4294967284) {
		gx = Fn4137(m)
		a = m.M
		N = 0
		goto n
	}
	ba = a9 + 12
	L = Fn4698(m, l3, ba)
	a = m.M
	if L != 0 {
		goto bB
	}
	gy = Fn4137(m)
	a = m.M
	N = 0
	goto n
bz:
	a9 = x<<2 + -4
	goto bA
bB:
	if ba == 0 {
		goto bC
	}
	base.MemoryFill(m, L, int32(0), ba)
bC:
	*(*int32)(unsafe.Add(a, uint32(L+4))) = L + 8
	*(*int32)(unsafe.Add(a, uint32(L))) = x
	N = L
	goto n
i:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d6 = 4
	R = *(*int32)(unsafe.Add(a, uint32(l3+d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(R+d6)))
	d8 = 32
	d9 = d7 + d8
	gH = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(gH) < uint32(d9) {
		goto bD
	}
	gI = *(*int32)(unsafe.Add(a, uint32(R+12)))
	eb = R
	ec = d7
	ed = d9
	ee = gI
bE:
	*(*int32)(unsafe.Add(a, uint32(eb+4))) = ed
	ef = ee + ec
	if ef != 0 {
		goto bF
	}
bG:
	gJ = Fn4137(m)
	a = m.M
	h = gJ
bH:
	if h != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d4 {
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d5
	if d5 != 0 {
		goto i
	}
	Fn2144(m, ax)
	a = m.M
	goto i
bv:
	if bb == 0 {
		goto i
	}
	ax = bb
	goto E
by:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(N+8+aw))) = gE
	d3 = dW + -1
	if d3 != 0 {
		dV = be
		aw = aw + 4
		dW = d3
		goto bw
	}
	ax = be
	goto E
bF:
	gK = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	eg = *(*int32)(unsafe.Add(a, uint32(gK+8)))
	if eg == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = eg
bI:
	h = ef
	goto bH
bD:
	k = Fn2362(m, 8208)
	a = m.M
	if k == 0 {
		goto bG
	}
	ea = 8
	*(*int32)(unsafe.Add(a, uint32(k+ea))) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 8192
	bf = k + 16
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bf
	*(*int32)(unsafe.Add(a, uint32(R+ea))) = k
	bg = (k+23)&-8 - bf
	*(*int32)(unsafe.Add(a, uint32(k+4))) = bg
	eb = k
	ec = bg
	ed = bg + d8
	ee = bf
	goto bE
}
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, ba, b, bb, bc, h, H, ac, ad, I, k, ae, af, bd, d, be int32
	var s, bf, bg, bh, bi, bj, ag, bk, ah, bl, bm, ai, bn, bo, e, bp int32
	var bq, br, bs, aj, ak, al, am, q, t, an, ao, ap, aq, j, bt, bu int32
	var J, bv, l, ar, as, bw, f, bx, u, by, bz, bA, bB, bC, at, bD int32
	var au, bE, bF, av, bG, bH, K, bI, v, aw, ax, bJ, bK, L, bL, n int32
	var ay, az, bM, g, bN, w, bO, bP, bQ, bR, bS, aA, bT, aB, bU, bV int32
	var aC, bW, bX, r, bY, x, bZ, b0, b1, b2, aD, aE, b3, N, y, aF int32
	var aG, b4, b5, b6, b7, aH, O, aI, aJ, b8, P, Q, aK, b9, z, ca int32
	var cb, cc, cd, aL, aM, ce, R, A, aN, aO, cf, cg, o, aP, aQ, ch int32
	var aR, S, aS, aT, ci, T, U, cj, B, ck, cl, cm, cn, aU, aV, co int32
	var V, C, aW, aX, cp, cq, p, aY, aZ, cr, a0, W, a1, a2, cs, X int32
	var Y, ct, D, cu, cv, cw, cx, a3, a4, cy, Z, E, a5, a6, a7, cz int32
	var cA, cB, cC, cD, cE, i, F, G, a8, aa, a9, c int32
	_, _, _, _, _, _, _, _, _, _ = bj, bn, bC, bG, bS, bW, b2, cd, cn, cx
	ab = 0
	ba = m.G0
	b = ba - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	bb = *(*int32)(unsafe.Add(a, uint32(l0+600)))
	bc = Fn2158(m, l1, bb, b+28)
	a = m.M
	if ab <= bc {
		goto y
	}
	c = -1
b:
	m.G0 = b + 32
	return c
y:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto z
	}
	if h != 20198636 {
		goto A
	}
z:
	H = 0
	if h == H {
		j = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = H
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	I = 0
	if ad == I {
		ap = h
		aq = I
		goto l
	}
	j = I
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	bu = Fn2158(m, l1, bt, b+28)
	a = m.M
	if 0 <= bu {
		goto B
	}
	c = -1
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G != 0 {
		goto C
	}
	c = -1
	goto b
l:
	Fn2144(m, ap)
	a = m.M
	j = aq
	goto c
A:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(k+788)))
	if uint32(ae) <= uint32(b) {
		e = h
		goto m
	}
	if uint32(b) < uint32(ae+-16384) {
		e = h
		goto m
	}
	af = 16933476
	bd = m.G0
	d = bd - 112
	m.G0 = d
	be = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if uint32(d) < uint32(be) {
		goto D
	}
	s = k + 44
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if bf != 0 {
		ah = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	bg = *(*int32)(unsafe.Add(a, uint32(k+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	bh = base.I32_div_s(bg-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = Fn4108(m, k, bi, 16857192, d+16)
	a = m.M
	ag = -1
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bk + ag
	ah = ag
E:
	m.G0 = d + 112
	if ah != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = bo
m:
	bp = base.B2i32(e == 20198636)
	if e == 20198636 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bq == 20225472 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, br, 16859658)
	a = m.M
	goto a
D:
	bl = *(*int32)(unsafe.Add(a, uint32(k+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	bm = base.I32_div_s(bl-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	ai = d + 32
	bn = Fn12657(m, ai, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if bp == 0 {
		goto F
	}
	q = 0
G:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		j = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		j = q
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		j = q
		goto c
	}
	ap = t
	aq = q
	goto l
F:
	bs = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aj = Fn1567(m, bs, e)
	a = m.M
	if aj < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	if aj < 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
H:
	q = e
	goto G
B:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J == 0 {
		bv = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bv, 16943013)
		a = m.M
		c = -1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(l+788)))
	if uint32(ar) <= uint32(b) {
		K = J
		goto o
	}
	if uint32(b) < uint32(ar+-16384) {
		K = J
		goto o
	}
	as = 16933476
	bw = m.G0
	f = bw - 112
	m.G0 = f
	bx = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if uint32(f) < uint32(bx) {
		goto I
	}
	u = l + 44
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if by != 0 {
		au = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	bz = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = as
	bA = base.I32_div_s(bz-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bA
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	bC = Fn4108(m, l, bB, 16857192, f+16)
	a = m.M
	at = -1
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bD + at
	au = at
J:
	m.G0 = f + 112
	if au != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = bH
o:
	bI = Fn3546(m, l0, K, b+24, l3)
	a = m.M
	if bI != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto g
	}
	Fn2144(m, v)
	a = m.M
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	bK = Fn2158(m, l1, bJ, b+28)
	a = m.M
	if 0 <= bK {
		goto K
	}
	c = -1
	goto b
I:
	bE = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	bF = base.I32_div_s(bE-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	av = f + 32
	bG = Fn12657(m, av, 80, 16857148, f)
	a = m.M
	Fn4734(m, 16893317, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L == 0 {
		bL = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bL, 16942968)
		a = m.M
		c = -1
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, uint32(n+788)))
	if uint32(ay) <= uint32(b) {
		r = L
		goto p
	}
	if uint32(b) < uint32(ay+-16384) {
		r = L
		goto p
	}
	az = 16933476
	bM = m.G0
	g = bM - 112
	m.G0 = g
	bN = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if uint32(g) < uint32(bN) {
		goto L
	}
	w = n + 44
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if bO != 0 {
		aB = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	bP = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = az
	bQ = base.I32_div_s(bP-g, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bQ
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	bS = Fn4108(m, n, bR, 16857192, g+16)
	a = m.M
	aA = -1
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bT + aA
	aB = aA
M:
	m.G0 = g + 112
	if aB != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = bX
p:
	bY = m.G0
	x = bY - 16
	m.G0 = x
	bZ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&1 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	b2 = Fn4103(m, b1, 16983642, x)
	a = m.M
	N = -1
q:
	m.G0 = x + 16
	if N != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto h
	}
	Fn2144(m, y)
	a = m.M
h:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	b5 = Fn2158(m, l1, b4, b+28)
	a = m.M
	if 0 <= b5 {
		goto O
	}
	c = -1
	goto b
L:
	bU = *(*int32)(unsafe.Add(a, uint32(n+784)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	bV = base.I32_div_s(bU-g, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	aC = g + 32
	bW = Fn12657(m, aC, 80, 16857148, g)
	a = m.M
	Fn4734(m, 16893317, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aD = -1
	aE = Fn1655(m, r)
	a = m.M
	if aE != aD {
		goto P
	}
	b3 = Fn4117(m)
	a = m.M
	if b3 != 0 {
		N = aD
		goto q
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aE
	N = 0
	goto q
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b6 == 0 {
		b7 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, b7, 16942919)
		a = m.M
		c = -1
		goto b
	}
	aH = 0
	O = m.G0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+788)))
	if uint32(aJ) <= uint32(O) {
		P = aH
		goto r
	}
	if uint32(O) < uint32(aJ+-16384) {
		P = aH
		goto r
	}
	b8 = Fn3723(m, aI, 16933476)
	a = m.M
	P = base.B2i32(b8 != 0)
r:
	m.G0 = O
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = 16
	b9 = m.G0
	z = b9 - aK
	m.G0 = z
	ca = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+87))))
	if cb&1 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	cc = *(*int32)(unsafe.Add(a, _consts[3]))
	cd = Fn4103(m, cc, 16983642, z)
	a = m.M
	R = -1
s:
	m.G0 = z + 16
	if R != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if A == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto i
	}
	Fn2144(m, A)
	a = m.M
i:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	cg = Fn2158(m, l1, cf, b+28)
	a = m.M
	if 0 <= cg {
		goto R
	}
	c = -1
	goto b
Q:
	aL = -1
	aM = Fn1655(m, Q)
	a = m.M
	if aM != aL {
		goto S
	}
	ce = Fn4117(m)
	a = m.M
	if ce != 0 {
		R = aL
		goto s
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+aK))) = aM
	R = 0
	goto s
R:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto T
	}
	if o != 20198636 {
		goto U
	}
T:
	if o == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, o)
	a = m.M
j:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ch
d:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	cq = Fn2158(m, l1, cp, b+28)
	a = m.M
	if 0 <= cq {
		goto V
	}
	c = -1
	goto b
U:
	aR = 0
	S = m.G0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+788)))
	if uint32(aT) <= uint32(S) {
		T = aR
		goto t
	}
	if uint32(S) < uint32(aT+-16384) {
		T = aR
		goto t
	}
	ci = Fn3723(m, aS, 16933476)
	a = m.M
	T = base.B2i32(ci != 0)
t:
	m.G0 = S
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cj = m.G0
	B = cj - 16
	m.G0 = B
	ck = *(*int32)(unsafe.Add(a, uint32(U+4)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck+87))))
	if cl&1 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	cm = *(*int32)(unsafe.Add(a, _consts[3]))
	cn = Fn4103(m, cm, 16983642, B)
	a = m.M
	V = -1
u:
	m.G0 = B + 16
	if V != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto d
	}
	Fn2144(m, C)
	a = m.M
	goto d
W:
	aU = -1
	aV = Fn1655(m, U)
	a = m.M
	if aV != aU {
		goto X
	}
	co = Fn4117(m)
	a = m.M
	if co != 0 {
		V = aU
		goto u
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aV
	V = 0
	goto u
V:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto Y
	}
	if p != 20198636 {
		goto Z
	}
Y:
	if p == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto k
	}
	Fn2144(m, p)
	a = m.M
k:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a7 != 0 {
		goto aa
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, cE, 16942881)
	a = m.M
	F = cD
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	if F != 0 {
		c = 0
		goto b
	}
	goto a
Z:
	a0 = 0
	W = m.G0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+788)))
	if uint32(a2) <= uint32(W) {
		X = a0
		goto w
	}
	if uint32(W) < uint32(a2+-16384) {
		X = a0
		goto w
	}
	cs = Fn3723(m, a1, 16933476)
	a = m.M
	X = base.B2i32(cs != 0)
w:
	m.G0 = W
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ct = m.G0
	D = ct - 16
	m.G0 = D
	cu = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if cv&1 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	cx = Fn4103(m, cw, 16983642, D)
	a = m.M
	Z = -1
x:
	m.G0 = D + 16
	if Z != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto e
	}
	Fn2144(m, E)
	a = m.M
	goto e
ab:
	a3 = -1
	a4 = Fn1655(m, Y)
	a = m.M
	if a4 != a3 {
		goto ac
	}
	cy = Fn4117(m)
	a = m.M
	if cy != 0 {
		Z = a3
		goto x
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = a4
	Z = 0
	goto x
aa:
	i = Fn4698(m, l3, 24)
	a = m.M
	if i == 0 {
		F = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i+20))) = cC
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cB
	*(*int32)(unsafe.Add(a, uint32(i+12))) = cA
	*(*int32)(unsafe.Add(a, uint32(i+8))) = cz
	*(*int32)(unsafe.Add(a, uint32(i+4))) = a7
	F = i
	goto v
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		c = -1
		goto b
	}
	aa = -1
	a9 = a8 + aa
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		c = aa
		goto b
	}
	Fn2144(m, G)
	a = m.M
	c = aa
	goto b
}
func Fn3590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, aW, b, aX, aY, E, aZ, i, V, W, a0, d, a1, r, a2, a3 int32
	var a4, a5, a6, X, a7, Y, a8, a9, Z, ba, bb, F, bc, s, aa, ab int32
	var bd, be, G, bf, j, ac, ad, bg, e, bh, t, bi, bj, bk, bl, bm int32
	var ae, bn, af, bo, bp, ag, bq, br, H, bs, u, ah, ai, bt, bu, aj int32
	var ak, al, v, w, bv, bw, am, g, an, ao, ap, aq, I, ar, bx, as int32
	var by, x, J, at, bz, bA, au, av, aw, bB, h, bC, K, bD, L, k int32
	var bE, l, N, ax, y, ay, bF, n, az, o, aA, aB, bG, f, bH, z int32
	var bI, bJ, bK, bL, bM, aC, bN, aD, bO, bP, aE, bQ, bR, aF, aG, O int32
	var bS, bT, bU, aH, A, aI, aJ, bV, bW, bX, bY, aK, P, aL, aM, bZ int32
	var Q, R, aN, b0, B, b1, b2, b3, b4, aO, aP, b5, S, C, aQ, aR int32
	var aS, aT, b6, b7, b8, b9, ca, p, q, D, aU, T, aV, c int32
	_, _, _, _, _, _, _, _, _, _, _ = a6, ba, bm, bq, bB, bC, bD, bE, bM, bQ, b4
	U = 0
	aW = m.G0
	b = aW - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	aX = *(*int32)(unsafe.Add(a, uint32(l0+940)))
	aY = Fn2158(m, l1, aX, b+28)
	a = m.M
	if U <= aY {
		goto q
	}
	c = -1
a:
	m.G0 = b + 32
	return c
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E == 0 {
		aZ = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, aZ, 16887844)
		a = m.M
		c = -1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(V) <= uint32(b) {
		F = E
		goto i
	}
	if uint32(b) < uint32(V+-16384) {
		F = E
		goto i
	}
	W = 16932208
	a0 = m.G0
	d = a0 - 112
	m.G0 = d
	a1 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(d) < uint32(a1) {
		goto r
	}
	r = i + 44
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a2 != 0 {
		Y = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	a4 = base.I32_div_s(a3-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = Fn4108(m, i, a5, 16857192, d+16)
	a = m.M
	X = -1
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a7 + X
	Y = X
s:
	m.G0 = d + 112
	if Y != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = bb
i:
	bc = Fn3546(m, l0, F, b+24, l3)
	a = m.M
	if bc != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
d:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+776)))
	be = Fn2158(m, l1, bd, b+28)
	a = m.M
	if 0 <= be {
		goto t
	}
	c = -1
	goto a
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D != 0 {
		goto u
	}
	c = -1
	goto a
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	a9 = base.I32_div_s(a8-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	Z = d + 32
	ba = Fn12657(m, Z, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		bf = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bf, 16887895)
		a = m.M
		c = -1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(j+788)))
	if uint32(ac) <= uint32(b) {
		H = G
		goto j
	}
	if uint32(b) < uint32(ac+-16384) {
		H = G
		goto j
	}
	ad = 16932208
	bg = m.G0
	e = bg - 112
	m.G0 = e
	bh = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if uint32(e) < uint32(bh) {
		goto v
	}
	t = j + 44
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if bi != 0 {
		af = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	bj = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	bk = base.I32_div_s(bj-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = Fn4108(m, j, bl, 16857192, e+16)
	a = m.M
	ae = -1
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bn + ae
	af = ae
w:
	m.G0 = e + 112
	if af != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = br
j:
	bs = Fn3546(m, l0, H, b+20, l3)
	a = m.M
	if bs != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
e:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	bu = Fn2158(m, l1, bt, b+28)
	a = m.M
	if 0 <= bu {
		goto x
	}
	c = -1
	goto a
v:
	bo = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	bp = base.I32_div_s(bo-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	ag = e + 32
	bq = Fn12657(m, ag, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aj != 0 {
		J = aj
		goto k
	}
	ak = 0
	al = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	if w == al {
		goto y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6]))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7]))) = bw + -1
	Fn2197(m, w)
	a = m.M
	g = w
z:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	I = g + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = I
	ar = g + -4
	bx = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bx&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ak
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ak
	as = an + 3824
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = I
	x = g
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if x != 0 {
		J = x
		goto k
	}
	c = -1
	goto a
k:
	at = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if bz&2 != 0 {
		goto B
	}
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(at+12)))
	av = Fn12692(m, au, 46)
	a = m.M
	if av != 0 {
		goto C
	}
	aw = au
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	bB = Fn4103(m, bA, 16853918, b)
	a = m.M
	goto b
E:
	x = al
	goto A
y:
	am = Fn4220(m, 20187664)
	a = m.M
	if am == 0 {
		goto E
	}
	g = am
	goto z
B:
	h = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if uint32(h) < 1073741825 {
		goto F
	}
	bC = Fn4137(m)
	a = m.M
	l = 0
f:
	if l == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h < 1 {
		goto G
	}
	ax = N
	y = 0
	ay = h
H:
	bF = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	n = *(*int32)(unsafe.Add(a, uint32(bF+y)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
I:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(o+788)))
	if uint32(aA) <= uint32(b) {
		goto l
	}
	if uint32(b) < uint32(aA+-16384) {
		goto l
	}
	aB = 16932208
	bG = m.G0
	f = bG - 112
	m.G0 = f
	bH = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if uint32(f) < uint32(bH) {
		goto J
	}
	z = o + 44
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if bI != 0 {
		aD = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aB
	bK = base.I32_div_s(bJ-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bK
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	bM = Fn4108(m, o, bL, 16857192, f+16)
	a = m.M
	aC = -1
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + aC
	aD = aC
K:
	m.G0 = f + 112
	if aD != 0 {
		goto b
	}
l:
	bR = Fn3546(m, l0, n, b+16, l3)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto m
	}
	Fn2144(m, n)
	a = m.M
m:
	if bR != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if h == bS {
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, bT, 16884346)
	a = m.M
	goto b
C:
	aw = av + 1
	goto D
F:
	if h != 0 {
		goto M
	}
	K = 0
N:
	if !(uint32(K) < 4294967284) {
		bD = Fn4137(m)
		a = m.M
		l = 0
		goto f
	}
	L = K + 12
	k = Fn4698(m, l3, L)
	a = m.M
	if k != 0 {
		goto O
	}
	bE = Fn4137(m)
	a = m.M
	l = 0
	goto f
M:
	K = h<<2 + -4
	goto N
O:
	if L == 0 {
		goto P
	}
	base.MemoryFill(m, k, int32(0), L)
P:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = k + 8
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	l = k
	goto f
c:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+764)))
	bW = Fn2158(m, l1, bV, b+28)
	a = m.M
	if 0 <= bW {
		goto Q
	}
	c = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto c
	}
	Fn2144(m, A)
	a = m.M
	goto c
G:
	if N == 0 {
		goto c
	}
	A = N
	goto n
J:
	bO = *(*int32)(unsafe.Add(a, uint32(o+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	bP = base.I32_div_s(bO-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	aE = f + 32
	bQ = Fn12657(m, aE, 80, 16857148, f)
	a = m.M
	Fn4734(m, 16893317, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l+8+y))) = bU
	aH = ay + -1
	if aH != 0 {
		ax = O
		y = y + 4
		ay = aH
		goto H
	}
	A = O
	goto n
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bX == 0 {
		bY = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bY, 16887944)
		a = m.M
		c = -1
		goto a
	}
	aK = 0
	P = m.G0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+788)))
	if uint32(aM) <= uint32(P) {
		Q = aK
		goto o
	}
	if uint32(P) < uint32(aM+-16384) {
		Q = aK
		goto o
	}
	bZ = Fn3723(m, aL, 16932208)
	a = m.M
	Q = base.B2i32(bZ != 0)
o:
	m.G0 = P
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = 16
	b0 = m.G0
	B = b0 - aN
	m.G0 = B
	b1 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&1 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	b4 = Fn4103(m, b3, 16983642, B)
	a = m.M
	S = -1
p:
	m.G0 = B + 16
	if S != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto g
	}
	Fn2144(m, C)
	a = m.M
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aS != 0 {
		goto S
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, b8, 16887756)
	a = m.M
	q = b7
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	if q != 0 {
		c = 0
		goto a
	}
	goto b
R:
	aO = -1
	aP = Fn1655(m, R)
	a = m.M
	if aP != aO {
		goto T
	}
	b5 = Fn4117(m)
	a = m.M
	if b5 != 0 {
		S = aO
		goto p
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+aN))) = aP
	S = 0
	goto p
S:
	if aT == 0 {
		b9 = 0
		ca = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ca, 16887801)
		a = m.M
		q = b9
		goto h
	}
	p = Fn4698(m, l3, 16)
	a = m.M
	if p == 0 {
		q = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b6
	*(*int32)(unsafe.Add(a, uint32(p+8))) = l
	*(*int32)(unsafe.Add(a, uint32(p+4))) = aT
	q = p
	goto h
u:
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		c = -1
		goto a
	}
	T = -1
	aV = aU + T
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		c = T
		goto a
	}
	Fn2144(m, D)
	a = m.M
	c = T
	goto a
}
func Fn3593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bi, b, bj, bk, G, bl, i, ae, af, bm, e, bn, p, bo, bp int32
	var bq, br, bs, ag, bt, ah, bu, bv, ai, bw, bx, d, by, bz, bA, bB int32
	var aj, ak, al, am, q, r, an, ao, bC, bD, h, ap, aq, j, ar, as int32
	var bE, f, bF, s, bG, bH, bI, bJ, bK, at, bL, au, bM, bN, av, bO int32
	var bP, H, bQ, t, aw, ax, bR, bS, k, ay, az, aA, I, aB, aC, bT int32
	var J, l, K, aD, bU, aE, bV, aF, u, v, aG, aH, bW, bX, bY, bZ int32
	var aI, L, aJ, aK, b0, N, O, aL, b1, w, b2, b3, b4, b5, aM, aN int32
	var b6, P, x, aO, aP, b7, b8, b9, ca, aQ, Q, aR, aS, cb, R, S int32
	var cc, y, cd, ce, cf, cg, aT, aU, ch, T, z, aV, aW, ci, cj, n int32
	var aX, aY, ck, aZ, U, a0, a1, cl, V, W, cm, A, cn, co, cp, cq int32
	var a2, a3, cr, X, B, a4, a5, cs, ct, o, a6, a7, cu, a8, Y, a9 int32
	var ba, cv, Z, aa, bb, cw, C, cx, cy, cz, cA, bc, bd, cB, ab, D int32
	var be, bf, cC, cD, cE, cF, cG, cH, cI, cJ, g, E, F, bg, ac, bh int32
	var c int32
	_, _, _, _, _, _, _, _ = bs, bw, bK, bO, b5, cg, cq, cA
	ad = 0
	bi = m.G0
	b = bi - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	bj = *(*int32)(unsafe.Add(a, uint32(l0+600)))
	bk = Fn2158(m, l1, bj, b+28)
	a = m.M
	if ad <= bk {
		goto E
	}
	c = -1
b:
	m.G0 = b + 32
	return c
E:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bl, 16900103)
		a = m.M
		c = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(ae) <= uint32(b) {
		d = G
		goto p
	}
	if uint32(b) < uint32(ae+-16384) {
		d = G
		goto p
	}
	af = 16932682
	bm = m.G0
	e = bm - 112
	m.G0 = e
	bn = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(e) < uint32(bn) {
		goto F
	}
	p = i + 44
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if bo != 0 {
		ah = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	bp = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
	bq = base.I32_div_s(bp-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bq
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = Fn4108(m, i, br, 16857192, e+16)
	a = m.M
	ag = -1
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bt + ag
	ah = ag
G:
	m.G0 = e + 112
	if ah != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = bx
p:
	by = base.B2i32(d == 20198636)
	if d == 20198636 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bz == 20225472 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bA, 16859658)
	a = m.M
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F != 0 {
		goto H
	}
	c = -1
	goto b
F:
	bu = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	bv = base.I32_div_s(bu-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	ai = e + 32
	bw = Fn12657(m, ai, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if by == 0 {
		goto I
	}
	q = 0
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+596)))
	bD = Fn2158(m, l1, bC, b+28)
	a = m.M
	if 0 <= bD {
		goto J
	}
	c = -1
	goto b
I:
	bB = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aj = Fn1567(m, bB, d)
	a = m.M
	if aj < 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	if aj < 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		q = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
	q = d
	goto r
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h == 0 {
		goto K
	}
	if h != 20198636 {
		goto L
	}
K:
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
c:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+956)))
	bS = Fn2158(m, l1, bR, b+28)
	a = m.M
	if 0 <= bS {
		goto M
	}
	c = -1
	goto b
L:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(j+788)))
	if uint32(ar) <= uint32(b) {
		H = h
		goto s
	}
	if uint32(b) < uint32(ar+-16384) {
		H = h
		goto s
	}
	as = 16932682
	bE = m.G0
	f = bE - 112
	m.G0 = f
	bF = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if uint32(f) < uint32(bF) {
		goto N
	}
	s = j + 44
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if bG != 0 {
		au = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	bH = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = as
	bI = base.I32_div_s(bH-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	bK = Fn4108(m, j, bJ, 16857192, f+16)
	a = m.M
	at = -1
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bL + at
	au = at
O:
	m.G0 = f + 112
	if au != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = bP
s:
	bQ = Fn3546(m, l0, H, b+24, l3)
	a = m.M
	if bQ != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
	goto c
N:
	bM = *(*int32)(unsafe.Add(a, uint32(j+784)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = as
	bN = base.I32_div_s(bM-f, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	av = f + 32
	bO = Fn12657(m, av, 80, 16857148, f)
	a = m.M
	Fn4734(m, 16893317, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 0 {
		goto P
	}
	if k != 20198636 {
		goto Q
	}
P:
	if k == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
d:
	bW = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	bX = Fn2158(m, l1, bW, b+28)
	a = m.M
	if 0 <= bX {
		goto R
	}
	c = -1
	goto b
Q:
	aA = 0
	I = m.G0
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+788)))
	if uint32(aC) <= uint32(I) {
		J = aA
		goto t
	}
	if uint32(I) < uint32(aC+-16384) {
		J = aA
		goto t
	}
	bT = Fn3723(m, aB, 16932682)
	a = m.M
	J = base.B2i32(bT != 0)
t:
	m.G0 = I
	if J != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = b + 20
	aD = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aD == 20225472 {
		goto u
	}
	if aD == 20154224 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bU, 16859693)
	a = m.M
	u = -1
k:
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto d
	}
	Fn2144(m, v)
	a = m.M
	goto d
u:
	if l == 20198636 {
		aE = 0
		*(*int32)(unsafe.Add(a, uint32(K))) = aE
		u = aE
		goto k
	}
	bV = Fn4699(m, l3, l)
	a = m.M
	if !(0 <= bV) {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		u = -1
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
S:
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	u = 0
	goto k
R:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bY == 0 {
		bZ = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, bZ, 16900062)
		a = m.M
		c = -1
		goto b
	}
	aI = 0
	L = m.G0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+788)))
	if uint32(aK) <= uint32(L) {
		N = aI
		goto v
	}
	if uint32(L) < uint32(aK+-16384) {
		N = aI
		goto v
	}
	b0 = Fn3723(m, aJ, 16932682)
	a = m.M
	N = base.B2i32(b0 != 0)
v:
	m.G0 = L
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aL = 16
	b1 = m.G0
	w = b1 - aL
	m.G0 = w
	b2 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+87))))
	if b3&1 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	b5 = Fn4103(m, b4, 16983642, w)
	a = m.M
	P = -1
w:
	m.G0 = w + 16
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto l
	}
	Fn2144(m, x)
	a = m.M
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	b8 = Fn2158(m, l1, b7, b+28)
	a = m.M
	if 0 <= b8 {
		goto U
	}
	c = -1
	goto b
T:
	aM = -1
	aN = Fn1655(m, O)
	a = m.M
	if aN != aM {
		goto V
	}
	b6 = Fn4117(m)
	a = m.M
	if b6 != 0 {
		P = aM
		goto w
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+aL))) = aN
	P = 0
	goto w
U:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b9 == 0 {
		ca = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, ca, 16900017)
		a = m.M
		c = -1
		goto b
	}
	aQ = 0
	Q = m.G0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+788)))
	if uint32(aS) <= uint32(Q) {
		R = aQ
		goto x
	}
	if uint32(Q) < uint32(aS+-16384) {
		R = aQ
		goto x
	}
	cb = Fn3723(m, aR, 16932682)
	a = m.M
	R = base.B2i32(cb != 0)
x:
	m.G0 = Q
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cc = m.G0
	y = cc - 16
	m.G0 = y
	cd = *(*int32)(unsafe.Add(a, uint32(S+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+87))))
	if ce&1 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	cf = *(*int32)(unsafe.Add(a, _consts[3]))
	cg = Fn4103(m, cf, 16983642, y)
	a = m.M
	T = -1
y:
	m.G0 = y + 16
	if T != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto m
	}
	Fn2144(m, z)
	a = m.M
m:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	cj = Fn2158(m, l1, ci, b+28)
	a = m.M
	if 0 <= cj {
		goto X
	}
	c = -1
	goto b
W:
	aT = -1
	aU = Fn1655(m, S)
	a = m.M
	if aU != aT {
		goto Y
	}
	ch = Fn4117(m)
	a = m.M
	if ch != 0 {
		T = aT
		goto y
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aU
	T = 0
	goto y
X:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 0 {
		goto Z
	}
	if n != 20198636 {
		goto aa
	}
Z:
	if n == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto n
	}
	Fn2144(m, n)
	a = m.M
n:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
e:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	ct = Fn2158(m, l1, cs, b+28)
	a = m.M
	if 0 <= ct {
		goto ab
	}
	c = -1
	goto b
aa:
	aZ = 0
	U = m.G0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+788)))
	if uint32(a1) <= uint32(U) {
		V = aZ
		goto z
	}
	if uint32(U) < uint32(a1+-16384) {
		V = aZ
		goto z
	}
	cl = Fn3723(m, a0, 16932682)
	a = m.M
	V = base.B2i32(cl != 0)
z:
	m.G0 = U
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = m.G0
	A = cm - 16
	m.G0 = A
	cn = *(*int32)(unsafe.Add(a, uint32(W+4)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+87))))
	if co&1 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	cq = Fn4103(m, cp, 16983642, A)
	a = m.M
	X = -1
A:
	m.G0 = A + 16
	if X != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
	goto e
ac:
	a2 = -1
	a3 = Fn1655(m, W)
	a = m.M
	if a3 != a2 {
		goto ad
	}
	cr = Fn4117(m)
	a = m.M
	if cr != 0 {
		X = a2
		goto A
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = a3
	X = 0
	goto A
ab:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto ae
	}
	if o != 20198636 {
		goto af
	}
ae:
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto o
	}
	Fn2144(m, o)
	a = m.M
o:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
f:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 0 {
		goto ag
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, cJ, 16899985)
	a = m.M
	E = cI
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	if E != 0 {
		c = 0
		goto b
	}
	goto a
af:
	a8 = 0
	Y = m.G0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+788)))
	if uint32(ba) <= uint32(Y) {
		Z = a8
		goto C
	}
	if uint32(Y) < uint32(ba+-16384) {
		Z = a8
		goto C
	}
	cv = Fn3723(m, a9, 16932682)
	a = m.M
	Z = base.B2i32(cv != 0)
C:
	m.G0 = Y
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = 4
	cw = m.G0
	C = cw - 16
	m.G0 = C
	cx = *(*int32)(unsafe.Add(a, uint32(aa+bb)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+87))))
	if cy&1 != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	cz = *(*int32)(unsafe.Add(a, _consts[3]))
	cA = Fn4103(m, cz, 16983642, C)
	a = m.M
	ab = -1
D:
	m.G0 = C + 16
	if ab != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto f
	}
	Fn2144(m, D)
	a = m.M
	goto f
ah:
	bc = -1
	bd = Fn1655(m, aa)
	a = m.M
	if bd != bc {
		goto ai
	}
	cB = Fn4117(m)
	a = m.M
	if cB != 0 {
		ab = bc
		goto D
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+bb))) = bd
	ab = 0
	goto D
ag:
	g = Fn4698(m, l3, 28)
	a = m.M
	if g == 0 {
		E = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g+24))) = cH
	*(*int32)(unsafe.Add(a, uint32(g+20))) = cG
	*(*int32)(unsafe.Add(a, uint32(g+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(g+12))) = cE
	*(*int32)(unsafe.Add(a, uint32(g+8))) = cD
	*(*int32)(unsafe.Add(a, uint32(g+4))) = cC
	E = g
	goto B
H:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		c = -1
		goto b
	}
	ac = -1
	bh = bg + ac
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		c = ac
		goto b
	}
	Fn2144(m, F)
	a = m.M
	c = ac
	goto b
}
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, ak, b, i, j, al, am, u, e, v, w, x, y, z, q, A int32
	var an, B, ao, h, ap, aq, ar, as, k, at, au, av, C, aw, D, ax int32
	var r, ay, az, c, E, d, F, aA, s, G, H, aB, aC, I, aD, J int32
	var aE, K, l, n, L, N, O, P, Q, R, S, T, t, U, V, W int32
	var X, o, p, Y, Z, aa, ab, ac, ad, ae, af, aF, ag, aG, aH, f int32
	var aI, aJ, g, aK int32
	var ah, ai, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	_ = au
	aj = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if j == aj {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = am + -1
	Fn2197(m, j)
	a = m.M
	e = j
o:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	q = e + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	A = e + -4
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | an&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = v
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = v
	B = w + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	h = e
p:
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if ap == 3 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	switch aq {
	default:
	case 2:
		goto r
	case 3:
		goto f
	}
	ar = 0
	as = 2
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(as)
	k = Fn12722(m, 112)
	a = m.M
	if k == ar {
		goto s
	}
	at = 32
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	au = 0
	av = 3
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(av)
	*(*int32)(unsafe.Add(a, _consts[12])) = k
f:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	C = base.I32_wrap_i64(ai)
	aw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if base.I32_wrap_i64(ah) != aw {
		goto g
	}
	D = C
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ax == -1 {
		goto u
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	ay = Fn1785(m, D, b+8|4, b+76, b+32, r)
	a = m.M
	if ay == 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
w:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	Fn8830(m, b+32, b+28, l2)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aA != 1 {
		goto y
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
b:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto j
	}
	Fn2144(m, t)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	m.G0 = b + 80
	return
u:
	aJ = m.G0
	g = aJ - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19590479
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	u = Fn4220(m, 20190240)
	a = m.M
	if u != 0 {
		e = u
		goto o
	}
	Fn1777(m, 20193444)
	a = m.M
	h = 0
	goto p
r:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = m.G0
	f = aH - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19590536
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto g
a:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aF == aG {
		D = ag
		goto t
	}
	goto z
A:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = I
	p = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = J
	if p == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	if o == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
y:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aB != 1 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = aD
	J = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = aC
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	K = aE + 8
	Fn8832(m, b+32, b+4, b+28, K, b+76, K, l2)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if aP != 1 {
		goto A
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = J
	n = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = I
	if l == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	if n == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto m
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if H != 0 {
		goto m
	}
	Fn2144(m, s)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto c
}
func Fn10318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aO, KU, c, KV, b5, KW, KX, sc, eL, KY, KZ, sd, lP, hF, lQ, lR int32
	var se, sf, sg, lS, sh, K0, si, lT, lU, K1, K2, sj, eM, K3, K4, sk int32
	var hG, gg, aP, sl, sm, K5, lV, sn, K6, z, hH, so, K7, w, by, gh int32
	var K8, lW, hI, sp, sq, sr, ss, hJ, hK, K9, La, st, b6, su, sv, sw int32
	var sx, sy, lX, sz, Lb, sA, Lc, df, Ld, sB, lY, Le, sC, lZ, sD, hL int32
	var l4, sE, l5, sF, sG, sH, dg, sI, Lf, Lg, hM, Lh, Li, sJ, sK, sL int32
	var Lj, sM, sN, sO, hN, Lk, sP, hO, Ll, eN, sQ, Lm, l6, Ln, Lo, sR int32
	var Lp, dh, Lq, Lr, sS, eO, Ls, gi, Lt, Lu, sT, sU, sV, eP, sW, hP int32
	var sX, di, Lv, Lw, Lx, l7, sY, sZ, s0, s1, s2, s3, s4, s5, hQ, hR int32
	var Ly, Lz, s6, b7, s7, s8, s9, ta, tb, l8, tc, LA, td, LB, E, LC int32
	var b8, te, LD, l9, LE, LF, tf, LG, dj, LH, LI, tg, eQ, LJ, gj, LK int32
	var LL, th, ti, tj, eR, tk, hS, tl, dk, LM, LN, LO, ma, tm, tn, to int32
	var tp, LP, tq, mb, LQ, tr, mc, ts, hT, md, tt, me, tu, LR, mf, tv int32
	var tw, tx, dl, ty, LS, LT, hU, LU, LV, tz, tA, tB, LW, tC, tD, tE int32
	var gk, tF, LX, hV, gl, tG, tH, tI, tJ, J, eS, hW, tK, gm, dm, dn int32
	var do, gn, y, hX, mg, eT, LY, hY, LZ, mh, tL, tM, tN, tO, L0, tP int32
	var tQ, tR, mi, mj, mk, ml, mm, dp, mn, mo, a6, tS, mp, Ma, dq, mq int32
	var Mb, Mc, Md, tT, tU, eU, Me, tV, tW, Mf, tX, Mg, tY, tZ, Mh, t0 int32
	var t1, t2, Mi, gp, t3, t4, t5, hZ, h0, b9, Mj, Mk, t6, Ml, mr, h1 int32
	var Mm, Mn, Mo, Mp, eV, h2, t7, h3, t8, t9, Mq, Mr, h4, dr, ms, eW int32
	var h5, h6, mt, Ms, Mt, gq, Mu, h7, ua, Mv, ub, uc, ds, h8, Mw, mu int32
	var h9, Mx, My, Mz, MA, eX, ia, ud, MB, MC, MD, av, dt, ca, ue, uf int32
	var ug, ME, MF, MG, mv, uh, ui, ib, du, dv, dw, dx, uj, uk, mw, mx int32
	var my, ul, eY, cb, ic, eZ, e0, dy, MH, aQ, e1, um, un, mz, MI, uo int32
	var e2, MJ, MK, ML, id, up, uq, ie, MM, MN, mA, e3, mB, ur, us, ut int32
	var uu, mC, MO, uv, uw, ux, ig, uy, uz, MP, MQ, gr, dz, gs, gt, S int32
	var MR, MS, MT, MU, MV, MW, MX, MY, MZ, dA, uA, uB, gu, e4, M0, e5 int32
	var uC, M1, ih, M2, M3, M4, ii, uD, uE, uF, uG, M5, M6, mD, M7, ij int32
	var M8, dB, mE, uH, M9, uI, mF, uJ, Na, Nb, Nc, Nd, Ne, gv, e6, ik int32
	var Nf, e7, uK, Ng, il, Nh, Ni, Nj, im, uL, uM, uN, uO, Nk, Nl, uP int32
	var gw, Nm, in, io, Nn, dC, mG, uQ, mH, uR, No, uS, mI, mJ, Np, Nq int32
	var Nr, Ns, Nt, Nu, Nv, uT, mK, uU, mL, mM, uV, uW, uX, ip, uY, uZ int32
	var Nw, Nx, u0, u1, u2, u3, u4, Ny, Nz, mN, u5, NA, NB, u6, e8, NC int32
	var mO, ND, iq, NE, dD, mP, u7, NF, u8, mQ, NG, NH, NI, NJ, NK, aR int32
	var u9, va, vb, NL, mR, NM, ir, NN, dE, mS, vc, NO, vd, mT, ve, NP int32
	var NQ, NR, NS, NT, NU, vf, gx, NV, is, it, NW, dF, mU, vg, mV, vh int32
	var NX, vi, mW, mX, NY, NZ, N0, N1, N2, N3, N4, vj, mY, vk, mZ, m0 int32
	var vl, vm, vn, m1, N5, dG, m2, vo, N6, vp, m3, N7, N8, N9, Oa, Ob int32
	var vq, iu, vr, iv, vs, vt, vu, vv, vw, vx, Oc, vy, iw, m4, Od, ix int32
	var Oe, dH, m5, vz, Of, vA, m6, Og, Oh, Oi, Oj, Ok, aS, vB, Ol, Om int32
	var vC, On, Oo, vD, vE, vF, vG, m7, Op, iy, Oq, dI, m8, vH, Or, vI int32
	var m9, Os, Ot, Ou, Ov, Ow, a7, Ox, Oy, e9, Oz, fa, OA, OB, vJ, vK int32
	var OC, dJ, iz, na, vL, vM, nb, nc, vN, iA, a8, OD, iB, OE, iC, OF int32
	var dK, nd, vO, OG, vP, ne, OH, OI, OJ, OK, vQ, vR, aT, vS, iD, nf int32
	var ng, nh, vT, ni, vU, iE, OL, OM, iF, ON, dL, nj, vV, OO, vW, nk int32
	var OP, OQ, OR, OS, OT, nl, aU, vX, nm, vY, OU, iG, vZ, nn, gy, gz int32
	var v0, v1, v2, no, np, OV, OW, nq, OX, OY, nr, OZ, iH, O0, dM, ns int32
	var v3, O1, v4, nt, v5, O2, O3, O4, O5, O6, O7, v6, gA, O8, iI, iJ int32
	var O9, dN, nu, v7, nv, v8, Pa, v9, nw, nx, Pb, Pc, Pd, Pe, Pf, Pg int32
	var Ph, ny, wa, wb, wc, nz, nA, wd, we, nB, Pi, dO, nC, wf, Pj, wg int32
	var nD, Pk, Pl, Pm, Pn, Po, wh, iK, wi, iL, wj, wk, wl, wm, ak, a9 int32
	var ba, bb, nE, wn, Pp, nF, wo, wp, wq, dP, wr, Pq, Pr, iM, Ps, Pt int32
	var ws, wt, wu, Pu, wv, ww, Pv, iN, iO, Pw, Px, wx, cc, wy, wz, wA int32
	var wB, wC, nG, wD, Py, wE, Pz, aw, iP, PA, wF, PB, wG, fb, wH, wI int32
	var wJ, PC, PD, cd, PE, nH, PF, PG, x, wK, F, wL, wM, PH, nI, wN int32
	var wO, fc, C, al, PI, wP, wQ, wR, PJ, wS, wT, PK, nJ, iQ, wU, PL int32
	var PM, wV, bc, PN, gB, wW, wX, wY, iR, PO, wZ, w0, nK, PP, iS, PQ int32
	var dQ, nL, w1, PR, w2, nM, PS, PT, PU, PV, PW, w3, w4, w5, w6, PX int32
	var w7, w8, PY, w9, PZ, xa, P0, xb, P1, xc, P2, xd, P3, xe, P4, xf int32
	var P5, xg, nN, bd, P6, xh, dR, xi, gC, P7, fd, P8, iT, P9, Qa, Qb int32
	var iU, xj, xk, xl, xm, Qc, iV, gD, nO, Qd, fe, Qe, xn, xo, xp, Qf int32
	var nP, gE, Qg, ff, Qh, iW, Qi, Qj, Qk, iX, xq, xr, xs, xt, Ql, xu int32
	var iY, Qm, xv, xw, iZ, xx, nQ, Qn, dS, xy, xz, Qo, Qp, i0, Qq, Qr int32
	var xA, xB, xC, Qs, Qt, am, xD, xE, Qu, xF, ce, Qv, dT, xG, xH, xI int32
	var nR, Qw, xJ, i1, nS, Qx, i2, Qy, dU, nT, xK, Qz, xL, nU, QA, QB int32
	var QC, QD, nV, QE, xM, xN, xO, QF, gF, xP, xQ, xR, i3, QG, xS, xT int32
	var an, xU, xV, QH, xW, cf, QI, dV, xX, xY, xZ, nW, QJ, x0, i4, QK int32
	var nX, QL, i5, QM, dW, nY, x1, QN, x2, nZ, QO, QP, QQ, QR, n0, QS int32
	var x3, n1, i6, x4, n2, QT, dX, x5, x6, QU, QV, i7, QW, QX, x7, x8 int32
	var x9, QY, QZ, ya, yb, yc, yd, ye, yf, yg, yh, n3, yi, yj, yk, i8 int32
	var yl, n4, Q0, dY, ym, yn, Q1, Q2, i9, Q3, Q4, yo, yp, yq, Q5, Q6 int32
	var yr, ys, yt, yu, yv, yw, Q7, yx, Q8, Q9, cg, Ra, e, ad, ae, T int32
	var af, ja, n5, Rb, Rc, Rd, jb, Re, Rf, yy, Rg, be, gG, Rh, fg, Ri int32
	var jc, Rj, Rk, Rl, jd, Rm, Rn, je, Ro, yz, yA, Rp, jf, Rq, yB, yC int32
	var Rr, n6, Rs, yD, fh, jg, yE, n7, n8, n9, Rt, jh, Ru, ji, Rv, oa int32
	var Rw, Rx, Ry, Rz, yF, yG, ob, yH, RA, yI, yJ, yK, yL, yM, oc, jj int32
	var RB, RC, yN, yO, yP, RD, yQ, od, yR, RE, bf, RF, oe, gH, of, yS int32
	var og, oh, jk, oi, RG, yT, oj, ok, yU, RH, yV, yW, RI, RJ, yX, yY int32
	var RK, ol, yZ, om, y0, y1, y2, dZ, y3, RL, RM, jl, RN, RO, y4, y5 int32
	var y6, RP, y7, y8, y9, RQ, jm, RR, RS, za, zb, RT, on, zc, oo, zd int32
	var ze, zf, d0, zg, RU, RV, jn, RW, RX, zh, zi, zj, RY, RZ, zk, zl int32
	var R0, op, zm, oq, zn, zo, zp, d1, zq, R1, R2, jo, R3, R4, zr, zs int32
	var zt, R5, zu, zv, zw, zx, bg, d2, d3, d4, d5, zy, zz, or, zA, R6 int32
	var os, zB, zC, zD, d6, zE, R7, R8, jp, R9, Sa, zF, zG, zH, Sb, zI int32
	var zJ, ot, ou, ov, ow, aV, ch, ci, zK, zL, zM, ox, jq, Sc, Sd, zN int32
	var zO, zP, Se, bz, bA, bB, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ int32
	var oy, Sf, f, fi, ag, b, v, P, Q, z0, fj, ax, oz, Sg, Sh, K int32
	var cj, ck, ao, jr, ay, Si, Sj, bh, Sk, z1, oA, gI, G, Sl, oB, bi int32
	var Sm, js, jt, Sn, z2, z3, z4, So, z5, gJ, z6, z7, Sp, Sq, oC, z8 int32
	var z9, Sr, Ss, Aa, St, Su, cl, oD, Sv, d7, ju, oE, Sw, R, Sx, Sy int32
	var Ab, Sz, bC, Ac, Ad, SA, SB, Ae, oF, SC, SD, SE, SF, d8, SG, SH int32
	var aW, fk, Af, Ag, oG, SI, Ah, fl, SJ, SK, SL, jv, Ai, Aj, jw, SM int32
	var SN, oH, fm, oI, Ak, Al, Am, An, oJ, SO, SP, jx, SQ, SR, SS, ST int32
	var SU, SV, oK, oL, oM, SW, SX, SY, jy, jz, SZ, S0, Ao, cm, Ap, Aq int32
	var Ar, As, At, oN, Au, S1, Av, S2, bD, S3, S4, S5, S6, d9, Aw, Ax int32
	var gK, fn, S7, fo, Ay, S8, jA, S9, Ta, Tb, jB, Az, AA, AB, AC, Tc int32
	var AD, Td, oO, Te, jC, Tf, ea, oP, AE, Tg, AF, oQ, AG, Th, Ti, Tj int32
	var Tk, Tl, bE, Tm, Tn, AH, To, bj, oR, Tp, Tq, Tr, Ts, oS, bk, Tt int32
	var Tu, AI, jD, Tv, Tw, Tx, Ty, fp, AJ, AK, Tz, TA, TB, TC, jE, AL int32
	var TD, AM, ah, TE, jF, AN, TF, TG, jG, TH, AO, AP, TI, TJ, AQ, AR int32
	var TK, AS, gL, TL, jH, jI, TM, eb, oT, AT, oU, AU, TN, AV, oV, oW int32
	var TO, TP, TQ, TR, TS, TT, TU, AW, oX, AX, oY, oZ, AY, AZ, TV, TW int32
	var jJ, A0, o0, o1, A1, o2, TX, ec, o3, A2, TY, A3, o4, TZ, T1, T2 int32
	var T3, T4, jK, A4, fq, A5, A6, jL, A7, A8, A9, Ba, o5, Bb, ed, ee int32
	var ef, Bc, Bd, Be, Bf, T5, T6, T7, Bg, T8, T9, Bh, Bi, jM, Bj, o6 int32
	var Ua, jN, Ub, eg, o7, Bk, Uc, Bl, o8, Ud, Ue, Uf, Ug, Uh, bl, Ui int32
	var Bm, Uj, Uk, o9, D, ab, Ul, Um, Un, Uo, Up, Uq, Ur, Us, Ut, Uu int32
	var Uv, gM, gN, Uw, Bn, Bo, pa, Ux, Uy, Uz, UA, pb, UB, jO, UC, eh int32
	var pc, Bp, UD, Bq, pd, Br, UE, UF, UG, UH, UI, Bs, Bt, gO, UJ, jP int32
	var jQ, UK, ei, pe, Bu, pf, Bv, UL, Bw, pg, ph, UM, UN, UO, UP, UQ int32
	var UR, US, Bx, pi, By, pj, pk, Bz, BA, BB, jR, BC, BD, UT, UU, BE int32
	var pl, BF, BG, bF, pm, UV, az, jS, UW, UX, gP, UY, UZ, U0, aX, BH int32
	var BI, U1, U2, BJ, U3, BK, U4, U5, pn, U6, BL, aY, U7, U8, BM, po int32
	var BN, U9, pp, Va, fr, jT, Vb, aA, pq, jU, pr, BO, BP, BQ, ps, Vc int32
	var pt, BR, pu, BS, Vd, BT, BU, BV, pv, BW, BX, pw, BY, Ve, px, Vf int32
	var fs, jV, Vg, aB, py, BZ, Vh, B0, pz, pA, B1, pB, B2, Vi, B3, pC int32
	var B4, B5, ft, B6, Vj, aZ, B7, jW, Vk, Vl, Vm, jX, B8, B9, fu, Vn int32
	var H, Vo, Vp, Vq, Ca, Vr, Cb, pD, Cc, Cd, fv, Vs, a0, Ce, Cf, jY int32
	var Vt, Vu, Vv, jZ, Cg, Ch, fw, Vw, I, Vx, Vy, Vz, Ci, VA, Cj, pE int32
	var Ck, Cl, fx, VB, aC, VC, VD, Cm, VE, Cn, Co, Cp, fy, VF, VG, fz int32
	var Cq, j0, VH, VI, VJ, j1, Cr, VK, j2, fA, VL, aD, VM, VN, Cs, VO int32
	var Ct, Cu, Cv, VP, VQ, j3, VR, ej, pF, Cw, VS, Cx, pG, VT, VU, VV int32
	var VW, gQ, fB, j4, VX, fC, Cy, VY, j5, VZ, V0, V1, j6, Cz, CA, CB int32
	var CC, V2, CD, CE, gR, V3, j7, j8, V4, ek, pH, CF, pI, CG, V5, CH int32
	var pJ, pK, V6, V7, V8, V9, Wa, Wb, Wc, CI, pL, CJ, pM, pN, CK, CL int32
	var CM, j9, CN, CO, Wd, We, CP, pO, CQ, CR, Wf, CS, Wg, Wh, pP, Wi int32
	var ka, Wj, el, pQ, CT, Wk, CU, pR, Wl, Wm, Wn, Wo, Wp, CV, CW, cn int32
	var em, co, Wq, pS, Wr, Ws, A, CX, ac, CY, CZ, Wt, pT, C0, C1, kb int32
	var C2, C3, C4, Wu, Wv, gS, kc, Ww, fD, Wx, kd, Wy, Wz, WA, ke, C5 int32
	var C6, C7, C8, WB, C9, Da, WC, Db, gT, WD, kf, kg, WE, en, pU, Dc int32
	var pV, Dd, WF, De, pW, pX, WG, WH, WI, WJ, WK, WL, WM, Df, pY, Dg int32
	var pZ, p0, Dh, Di, Dj, Dk, Dl, p1, p2, WN, eo, p3, Dm, WO, Dn, p4 int32
	var WP, WQ, WR, WS, WT, p5, kh, p6, Do, ki, Dp, p7, Dq, WU, WV, Dr int32
	var Ds, Dt, p8, Du, Dv, gU, gV, gW, Dw, Dx, Dy, Dz, WW, cp, WX, DA int32
	var kj, WY, DB, DC, ap, DD, DE, DF, DG, DH, WZ, DI, cq, W0, ep, DJ int32
	var DK, DL, p9, W1, DM, kk, W2, W3, kl, DN, km, kn, DO, qa, W4, eq int32
	var qb, DP, W5, DQ, qc, W6, W7, W8, W9, Xa, ko, DR, fE, DS, kp, DT int32
	var DU, DV, Xb, qd, Xc, kq, Xd, er, qe, DW, Xe, DX, qf, Xf, Xg, Xh int32
	var Xi, qg, Xj, DY, qh, gX, gY, gZ, kr, DZ, qi, Xk, es, D0, D1, Xl int32
	var Xm, ks, Xn, Xo, D2, D3, D4, Xp, Xq, D5, D6, D7, D8, D9, Ea, Eb int32
	var fF, fG, fH, Xr, Ec, Xs, Ed, Ee, g0, Xt, kt, ku, Xu, et, qj, Ef int32
	var qk, Eg, Xv, Eh, ql, qm, Xw, Xx, Xy, Xz, XA, XB, XC, Ei, qn, Ej int32
	var qo, qp, Ek, El, Em, kv, En, Eo, XD, XE, Ep, qq, Eq, Er, bG, XF int32
	var XG, Es, XH, bm, qr, XI, XJ, XK, XL, qs, bn, XM, XN, Et, kw, XO int32
	var XP, XQ, XR, fI, Eu, Ev, XS, XT, XU, XV, kx, Ew, XW, Ex, ai, XX int32
	var ky, Ey, XY, XZ, kz, X0, Ez, EA, X1, X2, EB, EC, ED, EE, EF, EG int32
	var qt, EH, EI, X3, EJ, X4, EK, EL, EM, EN, EO, EP, Y, Z, aa, EQ int32
	var ER, aE, aF, aG, ES, B, d, qu, cr, g1, qv, kA, ET, X5, EU, qw int32
	var EV, X6, g2, qx, X7, qy, g3, fJ, EW, EX, eu, kB, cs, X8, qz, X9 int32
	var Ya, L, EY, aj, EZ, U, aH, fK, qA, Yb, ct, cu, kC, Yc, qB, qC int32
	var E0, E1, qD, qE, kD, g4, qF, E2, E3, Yd, Ye, E4, E5, Yf, Yg, Yh int32
	var E6, qG, aq, E7, E8, kE, Yi, E9, qH, kF, qI, kG, kH, Yj, ev, qJ int32
	var Fa, Yk, Fb, qK, Yl, Ym, Yn, Yo, Yp, Fc, kI, Fd, qL, Fe, Ff, Fg int32
	var Yq, qM, Yr, kJ, Ys, ew, qN, Fh, Yt, Fi, qO, Yu, Yv, Yw, Yx, qP int32
	var Yy, Fj, qQ, qR, kK, Fk, qS, Yz, ex, Fl, Fm, YA, YB, kL, YC, YD int32
	var Fn, Fo, Fp, YE, YF, YG, cv, YH, cw, cx, cy, Fq, Fr, Fs, Ft, Fu int32
	var kM, Fv, Fw, Fx, Fy, g5, YI, kN, YJ, kO, YK, ey, qT, Fz, YL, FA int32
	var qU, YM, YN, YO, YP, YQ, a1, FB, kP, kQ, FC, FD, FE, FF, FG, FH int32
	var FI, FJ, FK, g6, g7, g8, YR, FL, YS, YT, cz, YU, fL, YV, YW, fM int32
	var FM, kR, YX, YY, YZ, kS, FN, Y0, FO, Y1, qV, g9, fN, FP, aI, cA int32
	var aJ, qW, ar, N, Y2, Y3, Y4, qX, qY, kT, ha, qZ, FQ, FR, V, aK int32
	var fO, q0, Y5, FS, FT, as, FU, FV, kU, Y6, FW, q1, kV, q2, kW, kX int32
	var Y7, ez, q3, FX, Y8, FY, q4, Y9, Za, Zb, Zc, Zd, FZ, kY, F0, q5 int32
	var F1, F2, F3, Ze, q6, Zf, kZ, Zg, eA, q7, F4, Zh, F5, q8, Zi, Zj int32
	var Zk, Zl, q9, Zm, F6, ra, rb, k0, F7, rc, Zn, eB, F8, F9, Zo, Zp int32
	var k1, Zq, Zr, Ga, Gb, Gc, Zs, Zt, Zu, Zv, cB, cC, k2, Zw, rd, re int32
	var Gd, Ge, fP, fQ, fR, fS, fT, Gf, Gg, Gh, Gi, Zx, Zy, Gj, Gk, cD int32
	var cE, cF, Gl, Gm, Gn, Go, k3, k4, Gp, Gq, Gr, Gs, hb, Zz, rf, ZA int32
	var k5, ZB, eC, rg, Gt, ZC, Gu, rh, ZD, ZE, ZF, ZG, ZH, a2, Gv, k6 int32
	var Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, fU, fV, fW, fX, fY, ri, GF int32
	var GG, rj, GH, GI, GJ, GK, GL, GM, GN, ZI, hc, hd, he, hf, hg, ZJ int32
	var ZK, ZL, ZM, ZN, rk, GO, ZO, cG, GP, ZP, a3, k7, cH, k8, ZQ, ZR int32
	var ZS, bH, GQ, GR, ZT, hh, ZU, rl, k9, la, hi, hj, hk, lb, ZV, rm int32
	var GS, ZW, rn, hl, fZ, GT, aL, cI, aM, ro, at, O, ZX, ZY, ZZ, rp int32
	var rq, lc, hm, rr, GU, GV, W, aN, f0, rs, Z0, GW, GX, au, GY, GZ int32
	var ld, Z1, G1, rt, le, ru, lf, lg, Z2, eD, rv, G2, Z3, G3, rw, Z4 int32
	var Z5, Z6, Z7, Z8, G4, lh, G5, rx, G6, G7, G8, Z9, ry, aaa, li, aab int32
	var eE, rz, G9, aac, Ha, rA, aad, aae, aaf, aag, rB, aah, Hb, rC, rD, lj int32
	var Hc, rE, aai, eF, Hd, He, aaj, aak, lk, aal, aam, Hf, Hg, Hh, aan, aao int32
	var aap, aaq, cJ, cK, ll, aar, rF, rG, Hi, Hj, f1, f2, f3, f4, f5, Hk int32
	var Hl, Hm, Hn, aas, aat, Ho, Hp, cL, cM, cN, Hq, Hr, Hs, Ht, lm, ln int32
	var Hu, Hv, Hw, Hx, hn, aau, rH, aav, lo, aaw, eG, rI, Hy, aax, Hz, rJ int32
	var aay, aaz, aaA, aaB, aaC, a4, HA, lp, HB, HC, HD, HE, HF, HG, HH, HI int32
	var HJ, lq, lr, ls, lt, lu, aaD, f6, f7, f8, f9, ga, rK, HK, HL, rL int32
	var HM, HN, HO, HP, HQ, HR, HS, aaE, ho, hp, hq, hr, hs, aaF, gb, gc int32
	var gd, ge, gf, HT, HU, HV, HW, rM, HX, HY, rN, HZ, H0, H1, H2, H3 int32
	var H4, H5, aaG, ht, hu, hv, hw, hx, aaH, rO, lv, rP, rQ, rR, aaI, aaJ int32
	var aaK, H6, H7, H8, H9, Ia, rS, lw, aaL, aaM, Ib, Ic, Id, aaN, Ie, If int32
	var aaO, Ig, rT, Ih, aaP, bo, aaQ, rU, hy, rV, Ii, rW, rX, lx, rY, aaR int32
	var Ij, rZ, r0, Ik, aaS, Il, Im, In, aaT, aaU, Io, aaV, ly, aaW, aaX, Ip int32
	var aaY, r1, Iq, Ir, Is, eH, It, aaZ, aa0, lz, aa1, aa2, Iu, Iv, Iw, aa3 int32
	var aa4, r2, Ix, Iy, lA, Iz, IA, IB, IC, ID, IE, IF, aa5, r3, IG, IH int32
	var II, eI, IJ, aa6, aa7, lB, aa8, aa9, IK, IL, IM, aba, r4, bp, hz, lC int32
	var lD, IN, r5, IO, IP, IQ, eJ, IR, abb, abc, lE, abd, abe, IS, IT, IU int32
	var abf, r6, IV, r7, IW, IX, IY, eK, IZ, abg, abh, lF, abi, abj, I0, I1 int32
	var I2, abk, lG, r8, hA, I3, I4, abl, cO, abm, bI, I5, I6, I7, r9, lH int32
	var abn, abo, I8, I9, Ja, abp, a5, abq, sa, Jb, Jc, lI, Jd, Je, Jf, Jg int32
	var X, abr, sb, Jh int32
	var abs, Ji, Jj, Jk, Jl, Jm, abt, hB, hC, g, h, i, j, k, l, n int64
	var bJ, cP, bK, lJ, Jn, bL, cQ, Jo, bM, cR, bq, bN, lK, cS, lL, Jp int64
	var bO, cT, Jq, bP, cU, br, cV, bQ, cW, bR, cX, bs, cY, bS, cZ, bT int64
	var c0, bt, c1, abu, abv, Jr, abw, abx, aby, abz, abA, abB, hD, hE, o, p int64
	var q, r, s, t, u, bU, c2, bV, lM, Js, bW, c3, Jt, bX, c4, bu int64
	var bY, lN, c5, lO, Ju, bZ, c6, Jv, b0, c7, bv, c8, b1, c9, b2, da int64
	var bw, db, b3, dc, b4, dd, bx, de, abC, abD, Jw, abE, abF, abG, abH, abI int64
	var abJ, Jx, abK, abL, abM, abN, abO, Jy, abP, abQ, abR, abS, abT, abU, abV, abW int64
	var abX, abY, abZ, ab0, ab1, ab2, ab3, ab4, ab5, ab6, ab7, Jz, JA, JB, JC, JD int64
	var ab8, ab9, aca, acb, acc, acd, ace, acf, JE, acg, JF, JG, JH, JI, ach, aci int64
	var acj, ack, acl, acm, acn, aco, acp, acq, acr, acs, act, acu, acv, JJ, acw, acx int64
	var acy, acz, acA, acB, acC, acD, acE, acF, JK, JL, JM, JN, JO, acG, acH, acI int64
	var acJ, acK, acL, acM, acN, acO, acP, acQ, acR, acS, acT, acU, acV, acW, acX, acY int64
	var acZ, ac0, ac1, ac2, ac3, ac4, ac5, ac6, ac7, ac8, ac9, ada, adb, adc, add, ade int64
	var adf, adg, adh, adi, adj, adk, adl, adm, adn, ado, adp, adq, adr, ads, adt, adu int64
	var adv, adw, adx, ady, adz, JP, adA, adB, adC, adD, adE, adF, adG, adH, adI, adJ int64
	var adK, adL, adM, adN, adO, adP, adQ, adR, adS, JQ, adT, adU, adV, adW, JR, adX int64
	var JS, JT, JU, JV, adY, adZ, ad0, ad1, ad2, ad3, ad4, ad5, ad6, ad7, ad8, ad9 int64
	var aea, aeb, aec, aed, aee, aef, aeg, aeh, aei, JW, JX, JY, JZ, aej, aek, ael int64
	var aem, aen, aeo, aep, aeq, aer, aes, aet, aeu, aev, aew, aex, aey, aez, aeA, aeB int64
	var aeC, aeD, aeE, aeF, aeG, aeH, aeI, J0, aeJ, aeK, aeL, aeM, J1, aeN, J2, J3 int64
	var J4, J5, aeO, aeP, aeQ, aeR, aeS, J6, J7, J8, J9, aeT, aeU, aeV, aeW, Ka int64
	var Kb, Kc, Kd, aeX, aeY, aeZ, ae0, ae1, ae2, ae3, ae4, ae5, ae6, ae7, ae8, ae9 int64
	var afa, afb, afc, afd, afe, aff, afg, afh, afi, afj, afk, afl, afm, afn, afo, afp int64
	var afq, afr, afs, aft, afu, afv, afw, afx, afy, afz, afA, afB, afC, afD, afE, afF int64
	var afG, afH, afI, afJ, afK, afL, afM, afN, afO, afP, afQ, afR, Ke, Kf, Kg, Kh int64
	var Ki, afS, afT, afU, afV, Kj, afW, afX, afY, afZ, Kk, Kl, Km, Kn, af0, af1 int64
	var af2, af3, af4, af5, af6, af7, af8, af9, aga, agb, agc, agd, age, agf, agg, agh int64
	var agi, agj, agk, agl, agm, agn, ago, agp, agq, agr, ags, agt, agu, agv, agw, agx int64
	var agy, agz, agA, agB, agC, agD, agE, agF, agG, agH, agI, agJ, agK, agL, agM, agN int64
	var agO, Ko, Kp, Kq, Kr, Ks, agP, agQ, agR, agS, agT, agU, agV, agW, agX, agY int64
	var agZ, ag0, ag1, ag2, ag3, ag4, ag5, ag6, ag7, ag8, ag9, aha, ahb, ahc, ahd, ahe int64
	var ahf, ahg, ahh, ahi, ahj, ahk, ahl, ahm, ahn, aho, ahp, ahq, ahr, ahs, aht, ahu int64
	var ahv, ahw, ahx, ahy, ahz, ahA, ahB, Kt, Ku, Kv, Kw, ahC, ahD, ahE, ahF, ahG int64
	var ahH, ahI, ahJ, ahK, ahL, ahM, ahN, ahO, Kx, ahP, Ky, Kz, KA, KB, ahQ, ahR int64
	var ahS, ahT, ahU, ahV, ahW, ahX, ahY, ahZ, ah0, ah1, ah2, ah3, ah4, ah5, ah6, ah7 int64
	var KC, ah8, KD, KE, KF, KG, ah9, aia, aib, aic, aid, aie, aif, aig, aih, aii int64
	var aij, aik, ail, aim, ain, aio, aip, aiq, air, ais, ait, aiu, aiv, aiw, aix, aiy int64
	var aiz, aiA, aiB, aiC, aiD, aiE, aiF, aiG, aiH, aiI, aiJ, aiK, aiL, aiM, KH, aiN int64
	var aiO, aiP, aiQ, KI, KJ, KK, KL, aiR, aiS, aiT, aiU, aiV, aiW, aiX, aiY, aiZ int64
	var ai0, ai1, ai2, ai3, ai4, ai5, ai6, ai7, ai8, ai9, aja, ajb, ajc, ajd, aje, ajf int64
	var ajg, ajh, aji, ajj, ajk, ajl, ajm, ajn, ajo, ajp, ajq, ajr, ajs, ajt, aju, ajv int64
	var ajw, ajx, ajy, ajz, ajA, ajB, ajC, ajD, ajE, ajF, ajG, ajH, ajI, ajJ, ajK, ajL int64
	var ajM, ajN, ajO, ajP, ajQ, ajR, ajS, ajT, ajU, ajV, ajW, ajX, ajY, ajZ, aj0, aj1 int64
	var aj2, aj3, aj4, aj5, aj6, aj7, aj8, aj9, aka, akb, akc, akd, ake, akf, akg, akh int64
	var aki, akj, akk, akl, akm, akn, ako, akp, akq, akr, aks, akt, aku, akv, akw, akx int64
	var aky, akz, akA, akB, akC, akD, akE, akF, akG, akH, akI, akJ, akK, akL, akM, akN int64
	var akO, akP, akQ, akR, akS, akT, akU, akV, akW, akX, akY, akZ, ak0, ak1, ak2, ak3 int64
	var ak4, ak5, ak6, ak7, ak8, ak9, KM, KN, KO, KP, ala, alb, alc, ald, KQ, KR int64
	var KS, KT, ale, alf, alg, alh, ali, alj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K5, Lt, LK, Mh, Mj, NC, Oc, Ol, Om, OD, OL, PI, PO, QK, So, T5
	_, _, _, _, _, _, _, _, _, _, _, _, _ = T6, T7, Uw, U1, U3, Wf, Xb, Yq, YI, Ze, Zz, Z9, aau
	aO = 0
	KU = m.G0
	c = KU - 768
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(aO)
	Fn10331(m, c, l2)
	a = m.M
	KV = *(*int32)(unsafe.Add(a, uint32(c)))
	if KV == -1 {
		goto eg
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	KW = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if KW == 3 {
		sd = 20512664
		goto eh
	}
	KX = m.G0
	sc = 16
	eL = KX - sc
	m.G0 = eL
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(eL)+12)) = 0
	Fn8573(m, c+688, 20512624, 4599, 19579800, 10, eL+4)
	a = m.M
	m.G0 = eL + sc
	KY = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if KY != 0 {
		goto ei
	}
	KZ = *(*int32)(unsafe.Add(a, uint32(c)+692))
	sd = KZ
eh:
	lP = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(sd)))
	if lP == hF {
		goto a0
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(lP+172)))
	if lQ != 0 {
		goto ej
	}
	lR = lP
ek:
	if lR != hF {
		goto el
	}
	lU = 1
a1:
	if lU != 0 {
		goto a0
	}
	K1 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if K1 == 3 {
		sk = 20512664
		goto em
	}
	K2 = m.G0
	sj = 16
	eM = K2 - sj
	m.G0 = eM
	*(*int32)(unsafe.Add(a, uint32(eM)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = 0
	Fn8573(m, c+688, 20512624, 4599, 19579800, 10, eM+4)
	a = m.M
	m.G0 = eM + sj
	K3 = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if K3 != 0 {
		goto en
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(c)+692))
	sk = K4
em:
	hG = *(*int32)(unsafe.Add(a, uint32(sk)))
	gg = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < gg {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = gg + 1
	if gg == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = gg
	if gg != 0 {
		goto aj
	}
	Fn2144(m, hG)
	a = m.M
aj:
	aP = Fn12723(m, 72)
	a = m.M
	if aP == 0 {
		goto eo
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sl {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = sl + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = b5
	sm = -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sm
	abs = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = abs
	K5 = 0
	Ji = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = Ji
	Jj = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = Jj
	Jk = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(aP)+32)) = Jk
	Jl = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(aP)+40)) = Jl
	Jm = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(aP)+48)) = Jm
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = Jm
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = Jl
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = Jk
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = Jj
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = Ji
	*(*int32)(unsafe.Add(a, uint32(aP)+56)) = sm
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	sb = c
eq:
	Fn9637(m, sb)
	a = m.M
	Jh = sb
er:
	m.G0 = Jh + 768
	return
b:
	abr = *(*int32)(unsafe.Add(a, uint32(X)))
	if abr == -1 {
		Jh = X
		goto er
	}
	sb = X
	goto eq
a2:
	Fn2144(m, Jg)
	a = m.M
	X = Jf
	goto b
D:
	abq = *(*int32)(unsafe.Add(a, uint32(a5)+40))
	if uint32(abq) < 2 {
		X = a5
		goto b
	}
	sa = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	Jb = *(*int32)(unsafe.Add(a, uint32(sa)))
	if 1073741823 < Jb {
		goto a3
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(sa))) = Jc
	if Jc != 0 {
		goto a3
	}
	Fn2144(m, sa)
	a = m.M
a3:
	lI = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	if lI == 0 {
		X = a5
		goto b
	}
	Jd = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < Jd {
		X = a5
		goto b
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = Je
	if Je != 0 {
		X = a5
		goto b
	}
	Jf = a5
	Jg = lI
	goto a2
t:
	I5 = *(*int32)(unsafe.Add(a, uint32(bI)+60))
	I6 = *(*int32)(unsafe.Add(a, uint32(bI)+64))
	if I6 == 0 {
		goto es
	}
	I7 = I6
	r9 = I5
et:
	lH = *(*int32)(unsafe.Add(a, uint32(r9)))
	abn = 0
	abo = *(*int32)(unsafe.Add(a, _consts[19]))
	if abn < abo {
		goto eu
	}
	Fn8601(m, lH)
	a = m.M
ak:
	Ja = I7 + -1
	if Ja != 0 {
		I7 = Ja
		r9 = r9 + 4
		goto et
	}
es:
	abp = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	if abp == 0 {
		a5 = bI
		goto D
	}
	Fn12726(m, I5)
	a = m.M
	a5 = bI
	goto D
a4:
	zW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if zW == 0 {
		B = l0
		d = c
		qu = aO
		cr = df
		g1 = hO
		qv = aO
		kA = aO
		goto a5
	}
	zX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	zY = 1
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	oy = 4
	Sf = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = l0
	fi = l1
	ag = l3
	b = c
	v = zX
	P = c + 632
	Q = aO
	z0 = c + 324
	fj = zZ
	ax = df
	oz = hN
	Sg = hO
	Sh = zX + zW*76
	K = aO
	cj = c + 700
	ck = c + 276
	ao = c + 696
	jr = c + 624
	ay = c + 744
	Si = c + 512
	Sj = c + 504
	bh = c + 264 | oy
	Sk = c + 40 | oy
	z1 = c + 420
	oA = Sf
	gI = c + 616 | oy
	G = aO
	Sl = c + 492
	oB = base.B2i32(uint32(zY) < uint32(hN)) & zZ
	bi = c + 412
	Sm = hN & zY
	js = c + 692
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b + 40
	jt = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(jt) < 2 {
		z2 = jt
		goto ew
	}
	Sn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	z2 = Sn
ew:
	z3 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = z3
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = z3
	z4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = z4
	So = base.B2i32(uint32(oz) < 2)
	if uint32(oz) < 2 {
		goto ex
	}
	z5 = v
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = z5
	gJ = v + 32
	if z2 != 0 {
		goto ez
	}
	z6 = gJ
eA:
	if Sm != 0 {
		goto eB
	}
	z7 = z6
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = z7
	if uint32(oz) < 2 {
		goto al
	}
	if 1 < uint32(jt) {
		goto eD
	}
	oC = v + 4
	z8 = jt
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = oC
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = oC + z8*24
	Fn10450(m, b+688, b+472, Sj)
	a = m.M
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if z9 == -2 {
		goto eF
	}
	ae6 = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae6
	ae7 = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae7
	ae8 = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae8
	Sr = *(*int32)(unsafe.Add(a, uint32(cj)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = Sr
	Bm = z9
eG:
	Uj = *(*int32)(unsafe.Add(a, uint32(b)+696))
	Uk = *(*int32)(unsafe.Add(a, uint32(b)+692))
	o9 = Bm
	D = Uj
	ab = Uk
eH:
	if o9 == -1 {
		goto eI
	}
	Ul = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Ul
	agA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = agA
	agB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = agB
	agC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = agC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(f))) = o9
k:
	EM = b
	EN = 1
	EO = ax
eJ:
	EP = 1
	r4 = EP
	bp = EM
	hz = EN
	lC = EP
	lD = EO
a6:
	if r4 == 0 {
		goto eK
	}
	IN = *(*int32)(unsafe.Add(a, uint32(bp)+200))
	if IN != 0 {
		goto eL
	}
eK:
	r5 = bp + 68
	IO = *(*int32)(unsafe.Add(a, uint32(r5)+4))
	IP = *(*int32)(unsafe.Add(a, uint32(r5)+8))
	if IP == 0 {
		goto eM
	}
	IQ = IP
	eJ = IO
eN:
	Fn9357(m, eJ+16)
	a = m.M
	IR = eJ + 56
	abb = *(*int32)(unsafe.Add(a, uint32(IR)))
	if abb == -1 {
		goto eO
	}
	Fn9358(m, IR)
	a = m.M
eO:
	abc = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if abc != -1 {
		goto eP
	}
	lE = *(*int32)(unsafe.Add(a, uint32(eJ+4)))
	abd = 0
	abe = *(*int32)(unsafe.Add(a, _consts[19]))
	if abd < abe {
		goto eQ
	}
	Fn8601(m, lE)
	a = m.M
E:
	IU = IQ + -1
	if IU != 0 {
		IQ = IU
		eJ = eJ + 72
		goto eN
	}
eM:
	abf = *(*int32)(unsafe.Add(a, uint32(r5)))
	if abf == 0 {
		goto eR
	}
	Fn12725(m, IO)
	a = m.M
eR:
	if lC != 0 {
		lG = bp
		r8 = hz
		hA = lD
		goto am
	}
eS:
	if hz != 0 {
		bI = bp
		goto t
	}
	a5 = bp
	goto D
a7:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn2144(m, zV)
	a = m.M
	X = zU
	goto b
n:
	if bA == 0 {
		goto an
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < zQ {
		goto an
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = zR
	if zR != 0 {
		goto an
	}
	Fn2144(m, bA)
	a = m.M
an:
	if bB == 0 {
		X = bz
		goto b
	}
	zS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < zS {
		X = bz
		goto b
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = zT
	if zT != 0 {
		X = bz
		goto b
	}
	zU = bz
	zV = bB
	goto a8
l:
	zK = *(*int32)(unsafe.Add(a, uint32(aV)+344))
	zL = *(*int32)(unsafe.Add(a, uint32(aV)+348))
	if zL == 0 {
		goto eT
	}
	zM = zL
	ox = zK
eU:
	jq = *(*int32)(unsafe.Add(a, uint32(ox)))
	Sc = 0
	Sd = *(*int32)(unsafe.Add(a, _consts[19]))
	if Sc < Sd {
		goto eV
	}
	Fn8601(m, jq)
	a = m.M
ao:
	zP = zM + -1
	if zP != 0 {
		zM = zP
		ox = ox + 4
		goto eU
	}
eT:
	Se = *(*int32)(unsafe.Add(a, uint32(aV)+340))
	if Se == 0 {
		bz = aV
		bA = ch
		bB = ci
		goto n
	}
	Fn12726(m, zK)
	a = m.M
	bz = aV
	bA = ch
	bB = ci
	goto n
ap:
	Fn2144(m, ow)
	a = m.M
	aV = ot
	ch = ou
	ci = ov
	goto l
m:
	Pv = 0
	iN = *(*int32)(unsafe.Add(a, _consts[5]))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[9])))
	if iO == Pv {
		goto eW
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[9]))) = Pw
	Px = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[10]))) = Px + -1
	Fn2197(m, iO)
	a = m.M
	cc = iO
eX:
	wy = 0
	wz = *(*int32)(unsafe.Add(a, _consts[5]))
	wA = *(*int32)(unsafe.Add(a, uint32(wz+3836)))
	wB = wA + 4
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	nG = cc + -8
	*(*int32)(unsafe.Add(a, uint32(wC))) = nG
	wD = cc + -4
	Py = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wC | Py&3
	*(*int32)(unsafe.Add(a, uint32(cc+28))) = wy
	*(*int32)(unsafe.Add(a, uint32(cc+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(cc+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(cc+8))) = wy
	wE = wz + 3824
	Pz = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wE))) = Pz + 1
	*(*int32)(unsafe.Add(a, uint32(nG))) = wA
	*(*int32)(unsafe.Add(a, uint32(wB))) = nG
	aw = cc
eY:
	if aw == 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = aw
	if w == 0 {
		e = c
		ad = z
		ae = w
		T = aw
		af = E
		goto u
	}
	iP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	PA = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(iP) <= uint32(PA) {
		e = c
		ad = z
		ae = w
		T = aw
		af = E
		goto u
	}
	wF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < wF {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = wF + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = iP
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = iP
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = w
	PB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if iP != PB {
		goto a9
	}
	wG = c + 676
	fb = c + 704
	wH = c + 324
	if tF == 255 {
		goto e1
	}
	wI = tF
e2:
	wJ = w
e3:
	PC = *(*int32)(unsafe.Add(a, uint32(c)+500))
	if PC != -1 {
		goto e4
	}
	PD = m.G0
	cd = PD - 32
	m.G0 = cd
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = 19590479
	PE = 1
	*(*uint16)(unsafe.Add(a, uint32(cd)+28)) = uint16(PE)
	*(*int32)(unsafe.Add(a, uint32(cd)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(cd)+20)) = cd + 12
	Fn11145(m, cd+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	nE = *(*int32)(unsafe.Add(a, uint32(ak)+204))
	if nE == 0 {
		goto e5
	}
	wn = nE << 3
	if wn+nE != -17 {
		Pp = *(*int32)(unsafe.Add(a, uint32(ak)+200))
		Fn12726(m, Pp-wn+-8)
		a = m.M
	}
e5:
	nF = ak + 520
	wo = *(*int32)(unsafe.Add(a, uint32(nF)+4))
	wp = *(*int32)(unsafe.Add(a, uint32(nF)+8))
	if wp == 0 {
		goto e6
	}
	wq = wp
	dP = wo
e7:
	Fn9357(m, dP+16)
	a = m.M
	wr = dP + 56
	Pq = *(*int32)(unsafe.Add(a, uint32(wr)))
	if Pq == -1 {
		goto e8
	}
	Fn9358(m, wr)
	a = m.M
e8:
	Pr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if Pr != -1 {
		goto e9
	}
	iM = *(*int32)(unsafe.Add(a, uint32(dP+4)))
	Ps = 0
	Pt = *(*int32)(unsafe.Add(a, _consts[19]))
	if Ps < Pt {
		goto fa
	}
	Fn8601(m, iM)
	a = m.M
F:
	wu = wq + -1
	if wu != 0 {
		wq = wu
		dP = dP + 72
		goto e7
	}
e6:
	Pu = *(*int32)(unsafe.Add(a, uint32(nF)))
	if Pu == 0 {
		goto fb
	}
	Fn12725(m, wo)
	a = m.M
fb:
	wv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < wv {
		aV = ak
		ch = a9
		ci = ba
		goto l
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ww
	if ww == 0 {
		ot = ak
		ou = a9
		ov = ba
		ow = bb
		goto ap
	}
	aV = ak
	ch = a9
	ci = ba
	goto l
aq:
	if z == 0 {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(dJ) <= uint32(by) {
		goto m
	}
	iz = gl + 72
	na = hV
fc:
	if na != 0 {
		goto fd
	}
	vL = z + 16
	if by == 0 {
		vM = vL
		nb = 1
		goto fe
	}
	vM = vL + by<<2
	nb = by + 1
fe:
	nc = *(*int32)(unsafe.Add(a, uint32(vM)))
	vN = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < vN {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(nc))) = vN + 1
ff:
	iA = Fn12723(m, 48)
	a = m.M
	if iA == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = 2
	*(*int64)(unsafe.Add(a, uint32(iA)+8)) = base.I64_extend_i32_u(by)
	a8 = c + 696
	OD = 0
	ade = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(a8))) = ade
	adf = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = adf
	adg = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = adg
	adh = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = adh
	adi = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(a8)+32)) = adi
	iB = *(*int32)(unsafe.Add(a, uint32(c)+528))
	OE = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if iB != OE {
		goto ba
	}
	iC = c + 520
	OF = m.G0
	dK = OF - 16
	m.G0 = dK
	nd = 4
	vO = *(*int32)(unsafe.Add(a, uint32(iC)))
	OG = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	vP = vO << 1
	if uint32(nd) < uint32(vP) {
		goto fg
	}
	ne = nd
fh:
	Fn8635(m, dK+nd, vO, OG, ne, 8, 72)
	a = m.M
	OH = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if OH != 1 {
		goto fi
	}
	OI = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	OJ = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	Fn8633(m, OI, OJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = vK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	adb = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = adb
	adc = *(*int64)(unsafe.Add(a, uint32(c)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = adc
	add = *(*int64)(unsafe.Add(a, uint32(c)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = add
	OC = *(*int32)(unsafe.Add(a, uint32(c)+608))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = OC
	ak = c
	a9 = z
	ba = w
	bb = E
	goto g
fj:
	ac8 = *(*int64)(unsafe.Add(a, uint32(c)+268))
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = ac8
	ac9 = *(*int64)(unsafe.Add(a, uint32(c)+276))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = ac9
	ada = *(*int64)(unsafe.Add(a, uint32(c)+284))
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = ada
	OA = *(*int32)(unsafe.Add(a, uint32(c)+292))
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = OA
	OB = *(*int32)(unsafe.Add(a, uint32(c)+264))
	vJ = OB
	vK = dp
	goto bb
fk:
	Fn8594(m, 19779544, 81, 19576904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	Oz = m.G0
	fa = Oz - 16
	m.G0 = fa
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(fa))) = 19579800
	Fn11408(m, c+696)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(fa)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(fa)
	Fn8594(m, 16963262, fa+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	Oy = m.G0
	e9 = Oy - 16
	m.G0 = e9
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(e9))) = 19579800
	Fn11408(m, c+696)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e9)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e9)
	Fn8594(m, 16963262, e9+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	Fn8571(m, 4, hI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	goto a4
fo:
	Fn8571(m, 4, gh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	s5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = s5
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = s3
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = s4
	hQ = *(*int32)(unsafe.Add(a, _consts[5]))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[9])))
	if hR == s5 {
		goto fp
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[9]))) = Ly
	Lz = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[10]))) = Lz + -1
	Fn2197(m, hR)
	a = m.M
	b7 = hR
fq:
	s7 = 0
	s8 = *(*int32)(unsafe.Add(a, _consts[5]))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8+3836)))
	ta = s9 + 4
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	l8 = b7 + -8
	*(*int32)(unsafe.Add(a, uint32(tb))) = l8
	tc = b7 + -4
	LA = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = tb | LA&3
	*(*int32)(unsafe.Add(a, uint32(b7+28))) = s7
	*(*int32)(unsafe.Add(a, uint32(b7+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(b7+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b7+8))) = s7
	td = s8 + 3824
	LB = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(td))) = LB + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = s9
	*(*int32)(unsafe.Add(a, uint32(ta))) = l8
	E = b7
fr:
	if E == 0 {
		goto fs
	}
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = 34359738368
	LC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = LC
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	te = *(*int32)(unsafe.Add(a, _consts[25]))
	if te != 0 {
		l9 = te
		goto ft
	}
	LD = Fn8643(m)
	a = m.M
	l9 = LD
ft:
	LE = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	LF = *(*int32)(unsafe.Add(a, uint32(l9)))
	tf = *(*int32)(unsafe.Add(a, _consts[26]))
	if tf != 0 {
		dj = tf
		goto fu
	}
	LG = Fn8644(m)
	a = m.M
	dj = LG
fu:
	LH = *(*int32)(unsafe.Add(a, uint32(LE)+12))
	LI = m.T0[LH].(func(*base.Module, int32) int32)(m, LF)
	a = m.M
	tg = 8
	hD = *(*int64)(unsafe.Add(a, uint32(dj+tg)))
	hE = hD ^ base.I64_extend_i32_u(LI)
	o = 56
	p = 65280
	q = 40
	r = 16711680
	s = 24
	t = 4278190080
	u = 8
	bU = -6364136223846793006
	c2 = (hE<<(uint(o)%64) | hE&p<<(uint(q)%64) | (hE&r<<(uint(s)%64) | hE&t<<(uint(u)%64)) | (int64(uint64(hD)>>(uint(u)%64))&t | int64(uint64(hD)>>(uint(s)%64))&r | (int64(uint64(hD)>>(uint(q)%64))&p | int64(uint64(hD)>>(uint(o)%64))))) * bU
	bV = 3278503208170049880
	lM = c2<<(uint(o)%64) | c2&p<<(uint(q)%64) | (c2&r<<(uint(s)%64) | c2&t<<(uint(u)%64)) | (int64(uint64(c2)>>(uint(u)%64))&t | int64(uint64(c2)>>(uint(s)%64))&r | (int64(uint64(c2)>>(uint(q)%64))&p | int64(uint64(c2)>>(uint(o)%64)))) ^ hE*bV
	Js = *(*int64)(unsafe.Add(a, uint32(dj)+56))
	bW = lM ^ Js
	c3 = (bW<<(uint(o)%64) | bW&p<<(uint(q)%64) | (bW&r<<(uint(s)%64) | bW&t<<(uint(u)%64)) | (int64(uint64(bW)>>(uint(u)%64))&t | int64(uint64(bW)>>(uint(s)%64))&r | (int64(uint64(bW)>>(uint(q)%64))&p | int64(uint64(bW)>>(uint(o)%64))))) * bU
	Jt = *(*int64)(unsafe.Add(a, uint32(dj)+32))
	bX = bW*bV ^ (c3<<(uint(o)%64) | c3&p<<(uint(q)%64) | (c3&r<<(uint(s)%64) | c3&t<<(uint(u)%64)) | (int64(uint64(c3)>>(uint(u)%64))&t | int64(uint64(c3)>>(uint(s)%64))&r | (int64(uint64(c3)>>(uint(q)%64))&p | int64(uint64(c3)>>(uint(o)%64))))) ^ Jt
	c4 = (bX<<(uint(o)%64) | bX&p<<(uint(q)%64) | (bX&r<<(uint(s)%64) | bX&t<<(uint(u)%64)) | (int64(uint64(bX)>>(uint(u)%64))&t | int64(uint64(bX)>>(uint(s)%64))&r | (int64(uint64(bX)>>(uint(q)%64))&p | int64(uint64(bX)>>(uint(o)%64))))) * bU
	bu = c4<<(uint(o)%64) | c4&p<<(uint(q)%64) | (c4&r<<(uint(s)%64) | c4&t<<(uint(u)%64)) | (int64(uint64(c4)>>(uint(u)%64))&t | int64(uint64(c4)>>(uint(s)%64))&r | (int64(uint64(c4)>>(uint(q)%64))&p | int64(uint64(c4)>>(uint(o)%64)))) ^ bX*bV
	bY = *(*int64)(unsafe.Add(a, uint32(dj)))
	lN = bY ^ -1
	c5 = (bu<<(uint(o)%64) | bu&p<<(uint(q)%64) | (bu&r<<(uint(s)%64) | bu&t<<(uint(u)%64)) | (int64(uint64(bu)>>(uint(u)%64))&t | int64(uint64(bu)>>(uint(s)%64))&r | (int64(uint64(bu)>>(uint(q)%64))&p | int64(uint64(bu)>>(uint(o)%64))))) * lN
	lO = bY<<(uint(o)%64) | bY&p<<(uint(q)%64) | (bY&r<<(uint(s)%64) | bY&t<<(uint(u)%64)) | (int64(uint64(bY)>>(uint(u)%64))&t | int64(uint64(bY)>>(uint(s)%64))&r | (int64(uint64(bY)>>(uint(q)%64))&p | int64(uint64(bY)>>(uint(o)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = base.I64_rotl(c5<<(uint(o)%64)|c5&p<<(uint(q)%64)|(c5&r<<(uint(s)%64)|c5&t<<(uint(u)%64))|(int64(uint64(c5)>>(uint(u)%64))&t|int64(uint64(c5)>>(uint(s)%64))&r|(int64(uint64(c5)>>(uint(q)%64))&p|int64(uint64(c5)>>(uint(o)%64))))^bu*lO, bu)
	Ju = *(*int64)(unsafe.Add(a, uint32(dj)+48))
	bZ = lM ^ Ju
	c6 = (bZ<<(uint(o)%64) | bZ&p<<(uint(q)%64) | (bZ&r<<(uint(s)%64) | bZ&t<<(uint(u)%64)) | (int64(uint64(bZ)>>(uint(u)%64))&t | int64(uint64(bZ)>>(uint(s)%64))&r | (int64(uint64(bZ)>>(uint(q)%64))&p | int64(uint64(bZ)>>(uint(o)%64))))) * bU
	Jv = *(*int64)(unsafe.Add(a, uint32(dj)+40))
	b0 = bZ*bV ^ (c6<<(uint(o)%64) | c6&p<<(uint(q)%64) | (c6&r<<(uint(s)%64) | c6&t<<(uint(u)%64)) | (int64(uint64(c6)>>(uint(u)%64))&t | int64(uint64(c6)>>(uint(s)%64))&r | (int64(uint64(c6)>>(uint(q)%64))&p | int64(uint64(c6)>>(uint(o)%64))))) ^ Jv
	c7 = (b0<<(uint(o)%64) | b0&p<<(uint(q)%64) | (b0&r<<(uint(s)%64) | b0&t<<(uint(u)%64)) | (int64(uint64(b0)>>(uint(u)%64))&t | int64(uint64(b0)>>(uint(s)%64))&r | (int64(uint64(b0)>>(uint(q)%64))&p | int64(uint64(b0)>>(uint(o)%64))))) * bU
	bv = c7<<(uint(o)%64) | c7&p<<(uint(q)%64) | (c7&r<<(uint(s)%64) | c7&t<<(uint(u)%64)) | (int64(uint64(c7)>>(uint(u)%64))&t | int64(uint64(c7)>>(uint(s)%64))&r | (int64(uint64(c7)>>(uint(q)%64))&p | int64(uint64(c7)>>(uint(o)%64)))) ^ b0*bV
	c8 = (bv<<(uint(o)%64) | bv&p<<(uint(q)%64) | (bv&r<<(uint(s)%64) | bv&t<<(uint(u)%64)) | (int64(uint64(bv)>>(uint(u)%64))&t | int64(uint64(bv)>>(uint(s)%64))&r | (int64(uint64(bv)>>(uint(q)%64))&p | int64(uint64(bv)>>(uint(o)%64))))) * lN
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = base.I64_rotl(c8<<(uint(o)%64)|c8&p<<(uint(q)%64)|(c8&r<<(uint(s)%64)|c8&t<<(uint(u)%64))|(int64(uint64(c8)>>(uint(u)%64))&t|int64(uint64(c8)>>(uint(s)%64))&r|(int64(uint64(c8)>>(uint(q)%64))&p|int64(uint64(c8)>>(uint(o)%64))))^bv*lO, bv)
	b1 = lM ^ Jv
	c9 = (b1<<(uint(o)%64) | b1&p<<(uint(q)%64) | (b1&r<<(uint(s)%64) | b1&t<<(uint(u)%64)) | (int64(uint64(b1)>>(uint(u)%64))&t | int64(uint64(b1)>>(uint(s)%64))&r | (int64(uint64(b1)>>(uint(q)%64))&p | int64(uint64(b1)>>(uint(o)%64))))) * bU
	b2 = Js ^ (b1*bV ^ (c9<<(uint(o)%64) | c9&p<<(uint(q)%64) | (c9&r<<(uint(s)%64) | c9&t<<(uint(u)%64)) | (int64(uint64(c9)>>(uint(u)%64))&t | int64(uint64(c9)>>(uint(s)%64))&r | (int64(uint64(c9)>>(uint(q)%64))&p | int64(uint64(c9)>>(uint(o)%64))))))
	da = (b2<<(uint(o)%64) | b2&p<<(uint(q)%64) | (b2&r<<(uint(s)%64) | b2&t<<(uint(u)%64)) | (int64(uint64(b2)>>(uint(u)%64))&t | int64(uint64(b2)>>(uint(s)%64))&r | (int64(uint64(b2)>>(uint(q)%64))&p | int64(uint64(b2)>>(uint(o)%64))))) * bU
	bw = da<<(uint(o)%64) | da&p<<(uint(q)%64) | (da&r<<(uint(s)%64) | da&t<<(uint(u)%64)) | (int64(uint64(da)>>(uint(u)%64))&t | int64(uint64(da)>>(uint(s)%64))&r | (int64(uint64(da)>>(uint(q)%64))&p | int64(uint64(da)>>(uint(o)%64)))) ^ b2*bV
	db = (bw<<(uint(o)%64) | bw&p<<(uint(q)%64) | (bw&r<<(uint(s)%64) | bw&t<<(uint(u)%64)) | (int64(uint64(bw)>>(uint(u)%64))&t | int64(uint64(bw)>>(uint(s)%64))&r | (int64(uint64(bw)>>(uint(q)%64))&p | int64(uint64(bw)>>(uint(o)%64))))) * lN
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = base.I64_rotl(db<<(uint(o)%64)|db&p<<(uint(q)%64)|(db&r<<(uint(s)%64)|db&t<<(uint(u)%64))|(int64(uint64(db)>>(uint(u)%64))&t|int64(uint64(db)>>(uint(s)%64))&r|(int64(uint64(db)>>(uint(q)%64))&p|int64(uint64(db)>>(uint(o)%64))))^bw*lO, bw)
	b3 = lM ^ Jt
	dc = (b3<<(uint(o)%64) | b3&p<<(uint(q)%64) | (b3&r<<(uint(s)%64) | b3&t<<(uint(u)%64)) | (int64(uint64(b3)>>(uint(u)%64))&t | int64(uint64(b3)>>(uint(s)%64))&r | (int64(uint64(b3)>>(uint(q)%64))&p | int64(uint64(b3)>>(uint(o)%64))))) * bU
	b4 = Ju ^ (b3*bV ^ (dc<<(uint(o)%64) | dc&p<<(uint(q)%64) | (dc&r<<(uint(s)%64) | dc&t<<(uint(u)%64)) | (int64(uint64(dc)>>(uint(u)%64))&t | int64(uint64(dc)>>(uint(s)%64))&r | (int64(uint64(dc)>>(uint(q)%64))&p | int64(uint64(dc)>>(uint(o)%64))))))
	dd = (b4<<(uint(o)%64) | b4&p<<(uint(q)%64) | (b4&r<<(uint(s)%64) | b4&t<<(uint(u)%64)) | (int64(uint64(b4)>>(uint(u)%64))&t | int64(uint64(b4)>>(uint(s)%64))&r | (int64(uint64(b4)>>(uint(q)%64))&p | int64(uint64(b4)>>(uint(o)%64))))) * bU
	bx = dd<<(uint(o)%64) | dd&p<<(uint(q)%64) | (dd&r<<(uint(s)%64) | dd&t<<(uint(u)%64)) | (int64(uint64(dd)>>(uint(u)%64))&t | int64(uint64(dd)>>(uint(s)%64))&r | (int64(uint64(dd)>>(uint(q)%64))&p | int64(uint64(dd)>>(uint(o)%64)))) ^ b4*bV
	de = (bx<<(uint(o)%64) | bx&p<<(uint(q)%64) | (bx&r<<(uint(s)%64) | bx&t<<(uint(u)%64)) | (int64(uint64(bx)>>(uint(u)%64))&t | int64(uint64(bx)>>(uint(s)%64))&r | (int64(uint64(bx)>>(uint(q)%64))&p | int64(uint64(bx)>>(uint(o)%64))))) * lN
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = base.I64_rotl(de<<(uint(o)%64)|de&p<<(uint(q)%64)|(de&r<<(uint(s)%64)|de&t<<(uint(u)%64))|(int64(uint64(de)>>(uint(u)%64))&t|int64(uint64(de)>>(uint(s)%64))&r|(int64(uint64(de)>>(uint(q)%64))&p|int64(uint64(de)>>(uint(o)%64))))^bx*lO, bx)
	eQ = c + 688
	LJ = m.G0
	gj = LJ - 16
	m.G0 = gj
	if b8 != 0 {
		goto fv
	}
	LK = 0
	abC = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(eQ)+8)) = abC
	abD = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(eQ))) = abD
fw:
	m.G0 = gj + 16
	abE = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = abE
	abF = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = abF
	abG = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = abG
	abH = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = abH
	abI = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = abI
	abJ = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = abJ
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if tq == 2 {
		goto fx
	}
	mb = tq
fy:
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if tr == 2 {
		goto fz
	}
	mc = tr
fA:
	if mc&3 == 2 {
		goto be
	}
	ts = 1
	if mc&ts != 0 {
		goto be
	}
	if mb&1 != 0 {
		gk = ts
		goto bf
	}
	hT = Fn12723(m, 8)
	a = m.M
	if hT == 0 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(hT))) = 19593827
	md = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(md)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = hT
	tt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = tt
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(md)
	*(*int32)(unsafe.Add(a, uint32(l0))) = tt
	me = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if me == md {
		goto fC
	}
	tu = me << 3
	if tu+me != -17 {
		LR = *(*int32)(unsafe.Add(a, uint32(c)+200))
		Fn12726(m, LR-tu+-8)
		a = m.M
	}
fC:
	mf = c + 520
	tv = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(mf)+8))
	if tw == 0 {
		goto fD
	}
	tx = tw
	dl = tv
fE:
	Fn9357(m, dl+16)
	a = m.M
	ty = dl + 56
	LS = *(*int32)(unsafe.Add(a, uint32(ty)))
	if LS == -1 {
		goto fF
	}
	Fn9358(m, ty)
	a = m.M
fF:
	LT = *(*int32)(unsafe.Add(a, uint32(dl)))
	if LT != -1 {
		goto fG
	}
	hU = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	LU = 0
	LV = *(*int32)(unsafe.Add(a, _consts[19]))
	if LU < LV {
		goto fH
	}
	Fn8601(m, hU)
	a = m.M
H:
	tB = tx + -1
	if tB != 0 {
		tx = tB
		dl = dl + 72
		goto fE
	}
fD:
	LW = *(*int32)(unsafe.Add(a, uint32(mf)))
	if LW == 0 {
		goto fI
	}
	Fn12725(m, tv)
	a = m.M
fI:
	tC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < tC {
		aV = c
		ch = z
		ci = w
		goto l
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = tD
	if tD == 0 {
		ot = c
		ou = z
		ov = w
		ow = E
		goto ap
	}
	aV = c
	ch = z
	ci = w
	goto l
fJ:
	s2 = Fn12723(m, gh)
	a = m.M
	if s2 == 0 {
		goto fo
	}
	s3 = s2
	s4 = by
	goto bd
eg:
	K8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K8
	abt = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = abt
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(lW) {
		goto G
	}
	hI = lW << 2
	if 2147483645 <= uint32(hI) {
		goto G
	}
	if hI != 0 {
		goto fK
	}
	sq = 0
	sr = 4
fL:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ss
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = sr
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = sq
	hJ = *(*int32)(unsafe.Add(a, _consts[5]))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[9])))
	if hK == ss {
		goto fM
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[9]))) = K9
	La = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[10]))) = La + -1
	Fn2197(m, hK)
	a = m.M
	b6 = hK
fN:
	su = 0
	sv = *(*int32)(unsafe.Add(a, _consts[5]))
	sw = *(*int32)(unsafe.Add(a, uint32(sv+3836)))
	sx = sw + 4
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	lX = b6 + -8
	*(*int32)(unsafe.Add(a, uint32(sy))) = lX
	sz = b6 + -4
	Lb = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sz))) = sy | Lb&3
	*(*int32)(unsafe.Add(a, uint32(b6+28))) = su
	*(*int32)(unsafe.Add(a, uint32(b6+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(b6+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = su
	sA = sv + 3824
	Lc = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = Lc + 1
	*(*int32)(unsafe.Add(a, uint32(lX))) = sw
	*(*int32)(unsafe.Add(a, uint32(sx))) = lX
	df = b6
fO:
	if df == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 34359738368
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if sB == 2 {
		goto fP
	}
	lY = sB
fQ:
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if sC == 2 {
		goto fR
	}
	lZ = sC
fS:
	if lZ&3 == 2 {
		goto bg
	}
	sD = 1
	if lZ&sD != 0 {
		goto bg
	}
	if lY&1 != 0 {
		hN = sD
		goto bh
	}
	hL = Fn12723(m, 8)
	a = m.M
	if hL == 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(hL))) = 19593827
	l4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l4)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = hL
	sE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = sE
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l4)
	*(*int32)(unsafe.Add(a, uint32(l0))) = sE
	l5 = c + 68
	sF = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if sG == l4 {
		goto fT
	}
	sH = sG
	dg = sF
fU:
	Fn9357(m, dg+16)
	a = m.M
	sI = dg + 56
	Lf = *(*int32)(unsafe.Add(a, uint32(sI)))
	if Lf == -1 {
		goto fV
	}
	Fn9358(m, sI)
	a = m.M
fV:
	Lg = *(*int32)(unsafe.Add(a, uint32(dg)))
	if Lg != -1 {
		goto fW
	}
	hM = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	Lh = 0
	Li = *(*int32)(unsafe.Add(a, _consts[19]))
	if Lh < Li {
		goto fX
	}
	Fn8601(m, hM)
	a = m.M
I:
	sL = sH + -1
	if sL != 0 {
		sH = sL
		dg = dg + 72
		goto fU
	}
fT:
	Lj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Lj == 0 {
		goto fY
	}
	Fn12725(m, sF)
	a = m.M
fY:
	sM = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < sM {
		bI = c
		goto t
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = sN
	if sN != 0 {
		bI = c
		goto t
	}
	Fn2144(m, df)
	a = m.M
	bI = c
	goto t
a0:
	lV = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	sn = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < sn {
		z = lV
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(lV))) = sn + 1
	K6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	z = K6
fZ:
	hH = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if hH != 0 {
		goto f0
	}
	w = 0
bi:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(by) {
		goto G
	}
	gh = by << 2
	if 2147483645 <= uint32(gh) {
		goto G
	}
	if gh != 0 {
		goto fJ
	}
	s3 = 4
	s4 = 0
	goto bd
ar:
	lU = lT
	goto a1
ej:
	sf = 0
	sg = *(*int32)(unsafe.Add(a, uint32(lQ+8)))
	if sg < 1 {
		lT = sf
		goto ar
	}
	lS = lQ + 16
	sh = sg
f1:
	K0 = *(*int32)(unsafe.Add(a, uint32(lS)))
	if K0 == hF {
		goto f2
	}
	si = sh + -1
	if si == 0 {
		lT = sf
		goto ar
	}
	lS = lS + 4
	sh = si
	goto f1
f3:
	lT = base.B2i32(hF == 20217688)
	goto ar
el:
	se = *(*int32)(unsafe.Add(a, uint32(lR+128)))
	if se != 0 {
		lR = se
		goto ek
	}
	goto f3
f2:
	lU = 1
	goto a1
f0:
	so = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < so {
		w = hH
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = so + 1
	K7 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	w = K7
	goto bi
fK:
	sp = Fn12723(m, hI)
	a = m.M
	if sp == 0 {
		goto fl
	}
	sq = lW
	sr = sp
	goto fL
fM:
	st = Fn4220(m, 20190240)
	a = m.M
	if st != 0 {
		b6 = st
		goto fN
	}
	Fn1777(m, 20193444)
	a = m.M
	df = 0
	goto fO
fP:
	lY = Ld
	goto fQ
bh:
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if sP == 255 {
		goto f4
	}
	hO = sP
f5:
	if hO&255 == 2 {
		goto bc
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Ll == 2 {
		goto bc
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	sQ = *(*int32)(unsafe.Add(a, _consts[25]))
	if sQ != 0 {
		l6 = sQ
		goto f6
	}
	Lm = Fn8643(m)
	a = m.M
	l6 = Lm
f6:
	Ln = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	Lo = *(*int32)(unsafe.Add(a, uint32(l6)))
	sR = *(*int32)(unsafe.Add(a, _consts[26]))
	if sR != 0 {
		dh = sR
		goto f7
	}
	Lp = Fn8644(m)
	a = m.M
	dh = Lp
f7:
	Lq = *(*int32)(unsafe.Add(a, uint32(Ln)+12))
	Lr = m.T0[Lq].(func(*base.Module, int32) int32)(m, Lo)
	a = m.M
	sS = 8
	hB = *(*int64)(unsafe.Add(a, uint32(dh+sS)))
	hC = hB ^ base.I64_extend_i32_u(Lr)
	g = 56
	h = 65280
	i = 40
	j = 16711680
	k = 24
	l = 4278190080
	n = 8
	bJ = -6364136223846793006
	cP = (hC<<(uint(g)%64) | hC&h<<(uint(i)%64) | (hC&j<<(uint(k)%64) | hC&l<<(uint(n)%64)) | (int64(uint64(hB)>>(uint(n)%64))&l | int64(uint64(hB)>>(uint(k)%64))&j | (int64(uint64(hB)>>(uint(i)%64))&h | int64(uint64(hB)>>(uint(g)%64))))) * bJ
	bK = 3278503208170049880
	lJ = cP<<(uint(g)%64) | cP&h<<(uint(i)%64) | (cP&j<<(uint(k)%64) | cP&l<<(uint(n)%64)) | (int64(uint64(cP)>>(uint(n)%64))&l | int64(uint64(cP)>>(uint(k)%64))&j | (int64(uint64(cP)>>(uint(i)%64))&h | int64(uint64(cP)>>(uint(g)%64)))) ^ hC*bK
	Jn = *(*int64)(unsafe.Add(a, uint32(dh)+56))
	bL = lJ ^ Jn
	cQ = (bL<<(uint(g)%64) | bL&h<<(uint(i)%64) | (bL&j<<(uint(k)%64) | bL&l<<(uint(n)%64)) | (int64(uint64(bL)>>(uint(n)%64))&l | int64(uint64(bL)>>(uint(k)%64))&j | (int64(uint64(bL)>>(uint(i)%64))&h | int64(uint64(bL)>>(uint(g)%64))))) * bJ
	Jo = *(*int64)(unsafe.Add(a, uint32(dh)+32))
	bM = bL*bK ^ (cQ<<(uint(g)%64) | cQ&h<<(uint(i)%64) | (cQ&j<<(uint(k)%64) | cQ&l<<(uint(n)%64)) | (int64(uint64(cQ)>>(uint(n)%64))&l | int64(uint64(cQ)>>(uint(k)%64))&j | (int64(uint64(cQ)>>(uint(i)%64))&h | int64(uint64(cQ)>>(uint(g)%64))))) ^ Jo
	cR = (bM<<(uint(g)%64) | bM&h<<(uint(i)%64) | (bM&j<<(uint(k)%64) | bM&l<<(uint(n)%64)) | (int64(uint64(bM)>>(uint(n)%64))&l | int64(uint64(bM)>>(uint(k)%64))&j | (int64(uint64(bM)>>(uint(i)%64))&h | int64(uint64(bM)>>(uint(g)%64))))) * bJ
	bq = cR<<(uint(g)%64) | cR&h<<(uint(i)%64) | (cR&j<<(uint(k)%64) | cR&l<<(uint(n)%64)) | (int64(uint64(cR)>>(uint(n)%64))&l | int64(uint64(cR)>>(uint(k)%64))&j | (int64(uint64(cR)>>(uint(i)%64))&h | int64(uint64(cR)>>(uint(g)%64)))) ^ bM*bK
	bN = *(*int64)(unsafe.Add(a, uint32(dh)))
	lK = bN ^ -1
	cS = (bq<<(uint(g)%64) | bq&h<<(uint(i)%64) | (bq&j<<(uint(k)%64) | bq&l<<(uint(n)%64)) | (int64(uint64(bq)>>(uint(n)%64))&l | int64(uint64(bq)>>(uint(k)%64))&j | (int64(uint64(bq)>>(uint(i)%64))&h | int64(uint64(bq)>>(uint(g)%64))))) * lK
	lL = bN<<(uint(g)%64) | bN&h<<(uint(i)%64) | (bN&j<<(uint(k)%64) | bN&l<<(uint(n)%64)) | (int64(uint64(bN)>>(uint(n)%64))&l | int64(uint64(bN)>>(uint(k)%64))&j | (int64(uint64(bN)>>(uint(i)%64))&h | int64(uint64(bN)>>(uint(g)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = base.I64_rotl(cS<<(uint(g)%64)|cS&h<<(uint(i)%64)|(cS&j<<(uint(k)%64)|cS&l<<(uint(n)%64))|(int64(uint64(cS)>>(uint(n)%64))&l|int64(uint64(cS)>>(uint(k)%64))&j|(int64(uint64(cS)>>(uint(i)%64))&h|int64(uint64(cS)>>(uint(g)%64))))^bq*lL, bq)
	Jp = *(*int64)(unsafe.Add(a, uint32(dh)+48))
	bO = lJ ^ Jp
	cT = (bO<<(uint(g)%64) | bO&h<<(uint(i)%64) | (bO&j<<(uint(k)%64) | bO&l<<(uint(n)%64)) | (int64(uint64(bO)>>(uint(n)%64))&l | int64(uint64(bO)>>(uint(k)%64))&j | (int64(uint64(bO)>>(uint(i)%64))&h | int64(uint64(bO)>>(uint(g)%64))))) * bJ
	Jq = *(*int64)(unsafe.Add(a, uint32(dh)+40))
	bP = bO*bK ^ (cT<<(uint(g)%64) | cT&h<<(uint(i)%64) | (cT&j<<(uint(k)%64) | cT&l<<(uint(n)%64)) | (int64(uint64(cT)>>(uint(n)%64))&l | int64(uint64(cT)>>(uint(k)%64))&j | (int64(uint64(cT)>>(uint(i)%64))&h | int64(uint64(cT)>>(uint(g)%64))))) ^ Jq
	cU = (bP<<(uint(g)%64) | bP&h<<(uint(i)%64) | (bP&j<<(uint(k)%64) | bP&l<<(uint(n)%64)) | (int64(uint64(bP)>>(uint(n)%64))&l | int64(uint64(bP)>>(uint(k)%64))&j | (int64(uint64(bP)>>(uint(i)%64))&h | int64(uint64(bP)>>(uint(g)%64))))) * bJ
	br = cU<<(uint(g)%64) | cU&h<<(uint(i)%64) | (cU&j<<(uint(k)%64) | cU&l<<(uint(n)%64)) | (int64(uint64(cU)>>(uint(n)%64))&l | int64(uint64(cU)>>(uint(k)%64))&j | (int64(uint64(cU)>>(uint(i)%64))&h | int64(uint64(cU)>>(uint(g)%64)))) ^ bP*bK
	cV = (br<<(uint(g)%64) | br&h<<(uint(i)%64) | (br&j<<(uint(k)%64) | br&l<<(uint(n)%64)) | (int64(uint64(br)>>(uint(n)%64))&l | int64(uint64(br)>>(uint(k)%64))&j | (int64(uint64(br)>>(uint(i)%64))&h | int64(uint64(br)>>(uint(g)%64))))) * lK
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = base.I64_rotl(cV<<(uint(g)%64)|cV&h<<(uint(i)%64)|(cV&j<<(uint(k)%64)|cV&l<<(uint(n)%64))|(int64(uint64(cV)>>(uint(n)%64))&l|int64(uint64(cV)>>(uint(k)%64))&j|(int64(uint64(cV)>>(uint(i)%64))&h|int64(uint64(cV)>>(uint(g)%64))))^br*lL, br)
	bQ = lJ ^ Jq
	cW = (bQ<<(uint(g)%64) | bQ&h<<(uint(i)%64) | (bQ&j<<(uint(k)%64) | bQ&l<<(uint(n)%64)) | (int64(uint64(bQ)>>(uint(n)%64))&l | int64(uint64(bQ)>>(uint(k)%64))&j | (int64(uint64(bQ)>>(uint(i)%64))&h | int64(uint64(bQ)>>(uint(g)%64))))) * bJ
	bR = Jn ^ (bQ*bK ^ (cW<<(uint(g)%64) | cW&h<<(uint(i)%64) | (cW&j<<(uint(k)%64) | cW&l<<(uint(n)%64)) | (int64(uint64(cW)>>(uint(n)%64))&l | int64(uint64(cW)>>(uint(k)%64))&j | (int64(uint64(cW)>>(uint(i)%64))&h | int64(uint64(cW)>>(uint(g)%64))))))
	cX = (bR<<(uint(g)%64) | bR&h<<(uint(i)%64) | (bR&j<<(uint(k)%64) | bR&l<<(uint(n)%64)) | (int64(uint64(bR)>>(uint(n)%64))&l | int64(uint64(bR)>>(uint(k)%64))&j | (int64(uint64(bR)>>(uint(i)%64))&h | int64(uint64(bR)>>(uint(g)%64))))) * bJ
	bs = cX<<(uint(g)%64) | cX&h<<(uint(i)%64) | (cX&j<<(uint(k)%64) | cX&l<<(uint(n)%64)) | (int64(uint64(cX)>>(uint(n)%64))&l | int64(uint64(cX)>>(uint(k)%64))&j | (int64(uint64(cX)>>(uint(i)%64))&h | int64(uint64(cX)>>(uint(g)%64)))) ^ bR*bK
	cY = (bs<<(uint(g)%64) | bs&h<<(uint(i)%64) | (bs&j<<(uint(k)%64) | bs&l<<(uint(n)%64)) | (int64(uint64(bs)>>(uint(n)%64))&l | int64(uint64(bs)>>(uint(k)%64))&j | (int64(uint64(bs)>>(uint(i)%64))&h | int64(uint64(bs)>>(uint(g)%64))))) * lK
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = base.I64_rotl(cY<<(uint(g)%64)|cY&h<<(uint(i)%64)|(cY&j<<(uint(k)%64)|cY&l<<(uint(n)%64))|(int64(uint64(cY)>>(uint(n)%64))&l|int64(uint64(cY)>>(uint(k)%64))&j|(int64(uint64(cY)>>(uint(i)%64))&h|int64(uint64(cY)>>(uint(g)%64))))^bs*lL, bs)
	bS = lJ ^ Jo
	cZ = (bS<<(uint(g)%64) | bS&h<<(uint(i)%64) | (bS&j<<(uint(k)%64) | bS&l<<(uint(n)%64)) | (int64(uint64(bS)>>(uint(n)%64))&l | int64(uint64(bS)>>(uint(k)%64))&j | (int64(uint64(bS)>>(uint(i)%64))&h | int64(uint64(bS)>>(uint(g)%64))))) * bJ
	bT = Jp ^ (bS*bK ^ (cZ<<(uint(g)%64) | cZ&h<<(uint(i)%64) | (cZ&j<<(uint(k)%64) | cZ&l<<(uint(n)%64)) | (int64(uint64(cZ)>>(uint(n)%64))&l | int64(uint64(cZ)>>(uint(k)%64))&j | (int64(uint64(cZ)>>(uint(i)%64))&h | int64(uint64(cZ)>>(uint(g)%64))))))
	c0 = (bT<<(uint(g)%64) | bT&h<<(uint(i)%64) | (bT&j<<(uint(k)%64) | bT&l<<(uint(n)%64)) | (int64(uint64(bT)>>(uint(n)%64))&l | int64(uint64(bT)>>(uint(k)%64))&j | (int64(uint64(bT)>>(uint(i)%64))&h | int64(uint64(bT)>>(uint(g)%64))))) * bJ
	bt = c0<<(uint(g)%64) | c0&h<<(uint(i)%64) | (c0&j<<(uint(k)%64) | c0&l<<(uint(n)%64)) | (int64(uint64(c0)>>(uint(n)%64))&l | int64(uint64(c0)>>(uint(k)%64))&j | (int64(uint64(c0)>>(uint(i)%64))&h | int64(uint64(c0)>>(uint(g)%64)))) ^ bT*bK
	c1 = (bt<<(uint(g)%64) | bt&h<<(uint(i)%64) | (bt&j<<(uint(k)%64) | bt&l<<(uint(n)%64)) | (int64(uint64(bt)>>(uint(n)%64))&l | int64(uint64(bt)>>(uint(k)%64))&j | (int64(uint64(bt)>>(uint(i)%64))&h | int64(uint64(bt)>>(uint(g)%64))))) * lK
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = base.I64_rotl(c1<<(uint(g)%64)|c1&h<<(uint(i)%64)|(c1&j<<(uint(k)%64)|c1&l<<(uint(n)%64))|(int64(uint64(c1)>>(uint(n)%64))&l|int64(uint64(c1)>>(uint(k)%64))&j|(int64(uint64(c1)>>(uint(i)%64))&h|int64(uint64(c1)>>(uint(g)%64))))^bt*lL, bt)
	eO = c + 688
	Ls = m.G0
	gi = Ls - 16
	m.G0 = gi
	if eN != 0 {
		goto f8
	}
	Lt = 0
	abu = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(eO)+8)) = abu
	abv = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(eO))) = abv
f9:
	m.G0 = gi + 16
	abw = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = abw
	abx = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = abx
	aby = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = abz
	abA = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = abA
	abB = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = abB
	goto a4
bg:
	if lY&1 != 0 {
		goto ga
	}
	sO = 2
gb:
	hN = sO
	goto bh
fR:
	lZ = Le
	goto fS
fW:
	Fn9645(m, dg)
	a = m.M
	goto I
fX:
	sJ = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < sJ {
		goto I
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = sK
	if sK != 0 {
		goto I
	}
	Fn2144(m, hM)
	a = m.M
	goto I
ga:
	sO = 3
	goto gb
f4:
	hO = Lk
	goto f5
f8:
	if uint32(eN) < 15 {
		goto gc
	}
	if 536870911 < uint32(eN) {
		goto gd
	}
	Lu = base.I32_div_u_s(eN<<3, int32(7))
	eP = int32(1) << (uint(32-base.I32_clz(Lu+-1)) % 32)
ge:
	Jr = base.I64_extend_i32_u(sS) * base.I64_extend_i32_u(eP)
	if base.I32_wrap_i64(int64(uint64(Jr)>>32)) != 0 {
		goto J
	}
	sW = base.I32_wrap_i64(Jr)
	if 4294967288 < uint32(sW) {
		goto J
	}
	hP = eP + 8
	sX = (sW + 7) & -8
	di = hP + sX
	if uint32(di) < uint32(hP) {
		goto J
	}
	if 2147483640 < uint32(di) {
		goto J
	}
	if di != 0 {
		goto gf
	}
	sY = 8
gg:
	sZ = sY + sX
	if hP == 0 {
		goto gh
	}
	base.MemoryFill(m, sZ, int32(255), hP)
gh:
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = 0
	s0 = eP + -1
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = s0
	*(*int32)(unsafe.Add(a, uint32(eO))) = sZ
	if uint32(eP) < 9 {
		goto gi
	}
	s1 = int32(uint32(eP)>>3) * 7
gj:
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = s1
	goto f9
J:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	sT = 4
	sU = 8
	if uint32(eN) < uint32(sT) {
		goto gk
	}
	sV = eN&sU + sU
gl:
	eP = sV
	goto ge
gk:
	sV = sT
	goto gl
gf:
	if 7 < uint32(di) {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(gi)+12)) = 0
	Lv = Fn12730(m, gi+12, 8, di)
	a = m.M
	if Lv != 0 {
		goto gn
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	l7 = Lw
gp:
	if l7 != 0 {
		sY = l7
		goto gg
	}
gn:
	Fn8571(m, 8, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	Lx = Fn12722(m, di)
	a = m.M
	l7 = Lx
	goto gp
gi:
	s1 = s0
	goto gj
fs:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	s6 = Fn4220(m, 20190240)
	a = m.M
	if s6 != 0 {
		b7 = s6
		goto fq
	}
	Fn1777(m, 20193444)
	a = m.M
	E = 0
	goto fr
fv:
	if uint32(b8) < 15 {
		goto gq
	}
	if 536870911 < uint32(b8) {
		goto gr
	}
	LL = base.I32_div_u_s(b8<<3, int32(7))
	eR = int32(1) << (uint(32-base.I32_clz(LL+-1)) % 32)
gs:
	Jw = base.I64_extend_i32_u(tg) * base.I64_extend_i32_u(eR)
	if base.I32_wrap_i64(int64(uint64(Jw)>>32)) != 0 {
		goto K
	}
	tk = base.I32_wrap_i64(Jw)
	if 4294967288 < uint32(tk) {
		goto K
	}
	hS = eR + 8
	tl = (tk + 7) & -8
	dk = hS + tl
	if uint32(dk) < uint32(hS) {
		goto K
	}
	if 2147483640 < uint32(dk) {
		goto K
	}
	if dk != 0 {
		goto gt
	}
	tm = 8
gu:
	tn = tm + tl
	if hS == 0 {
		goto gv
	}
	base.MemoryFill(m, tn, int32(255), hS)
gv:
	*(*int32)(unsafe.Add(a, uint32(eQ)+12)) = 0
	to = eR + -1
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = to
	*(*int32)(unsafe.Add(a, uint32(eQ))) = tn
	if uint32(eR) < 9 {
		goto gw
	}
	tp = int32(uint32(eR)>>3) * 7
gx:
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = tp
	goto fw
K:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	th = 4
	ti = 8
	if uint32(b8) < uint32(th) {
		goto gy
	}
	tj = b8&ti + ti
gz:
	eR = tj
	goto gs
gy:
	tj = th
	goto gz
gt:
	if 7 < uint32(dk) {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = 0
	LM = Fn12730(m, gj+12, 8, dk)
	a = m.M
	if LM != 0 {
		goto gB
	}
	LN = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	ma = LN
gC:
	if ma != 0 {
		tm = ma
		goto gu
	}
gB:
	Fn8571(m, 8, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gA:
	LO = Fn12722(m, dk)
	a = m.M
	ma = LO
	goto gC
gw:
	tp = to
	goto gx
fx:
	mb = LP
	goto fy
fB:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	hV = b8 * 76
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b8 == 0 {
		goto aq
	}
	tG = gl + hV
	tH = 1
	tI = gk & tH
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	J = c + 696
	eS = *(*int32)(unsafe.Add(a, uint32(l2)))
	hW = c + 744
	tK = gl
	gm = 0
	dm = aO
	dn = aO
	do = aO
	gn = aO
gD:
	y = tK
gE:
	hX = y + 76
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if 5 < uint32(mg) {
		goto bj
	}
	if int32(1)<<(uint(mg)%32)&52 == 0 {
		goto bj
	}
	if hX != tG {
		y = hX
		goto gE
	}
	goto aq
be:
	if mb&1 != 0 {
		goto gF
	}
	tE = 2
gG:
	gk = tE
	goto bf
fz:
	mc = LQ
	goto fA
fG:
	Fn9645(m, dl)
	a = m.M
	goto H
fH:
	tz = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < tz {
		goto H
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = tA
	if tA != 0 {
		goto H
	}
	Fn2144(m, hU)
	a = m.M
	goto H
gF:
	tE = 3
	goto gG
bj:
	eT = 0
	if z == eT {
		hY = eT
		goto bk
	}
	if 2 <= uint32(mg) {
		hY = 0
		goto bk
	}
	LY = Fn10364(m, z, gm)
	a = m.M
	hY = LY
bk:
	if w == 0 {
		gr = dm
		dz = eT
		gs = dn
		gt = do
		S = gn
		goto L
	}
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+72)))
	switch LZ + -1 {
	case 0, 2:
		goto gH
	default:
		gr = dm
		dz = eT
		gs = dn
		gt = do
		S = gn
	}
L:
	if hY == 0 {
		goto gI
	}
	if dz != 0 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hY
	MR = *(*int32)(unsafe.Add(a, uint32(y)+68))
	Fn10267(m, c+264, MR+8, c+80, l3)
	a = m.M
	MS = *(*int32)(unsafe.Add(a, uint32(c)+264))
	switch MS + 1 {
	case 0:
		goto gK
	case 1:
		goto gL
	default:
	}
	acB = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = acB
	acC = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = acC
	acD = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = acD
	acE = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acE
	acF = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acF
	ak = c
	a9 = z
	ba = w
	bb = E
	goto g
d:
	if hX != tG {
		tK = hX
		gm = gm + 1
		dm = gr
		dn = gs
		do = gt
		gn = S
		goto gD
	}
	goto aq
bl:
	if base.B2i32(uint32(tH) < uint32(gk))&tJ == 0 {
		goto gM
	}
	vC = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if uint32(vC) < 2 {
		goto gN
	}
	On = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Oo = *(*int32)(unsafe.Add(a, uint32(y)+8))
	vD = Oo
	vE = On
gO:
	if vE != 0 {
		vF = vD
		goto gP
	}
gM:
	vF = y + 32
gP:
	Fn10342(m, c+248, vF)
	a = m.M
	vG = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < vG {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = vG + 1
gQ:
	acW = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = acW
	acX = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = acX
	acY = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = acY
	acZ = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = acZ
	ac0 = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(J))) = ac0
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Op = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if m7 != Op {
		goto bm
	}
	iy = c + 520
	Oq = m.G0
	dI = Oq - 16
	m.G0 = dI
	m8 = 4
	vH = *(*int32)(unsafe.Add(a, uint32(iy)))
	Or = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	vI = vH << 1
	if uint32(m8) < uint32(vI) {
		goto gR
	}
	m9 = m8
gS:
	Fn8635(m, dI+m8, vH, Or, m9, 8, 72)
	a = m.M
	Os = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if Os != 1 {
		goto gT
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	Ou = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	Fn8633(m, Ot, Ou)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	Om = 0
	acR = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = acR
	acS = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = acS
	acT = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = acT
	acU = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = acU
	acV = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = acV
	goto bl
gV:
	Ol = 0
	acM = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = acM
	acN = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = acN
	acO = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = acO
	acP = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = acP
	acQ = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = acQ
	goto bl
gW:
	Oc = 0
	JK = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = JK
	JL = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = JL
	JM = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = JM
	JN = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = JN
	JO = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = JO
	vy = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < vy {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = vy + 1
gX:
	iw = Fn12723(m, 48)
	a = m.M
	if iw == 0 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = 2
	*(*int64)(unsafe.Add(a, uint32(iw)+8)) = base.I64_extend_i32_u(gm)
	*(*int64)(unsafe.Add(a, uint32(J))) = JO
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = JN
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = JM
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = JL
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = JK
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Od = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if m4 != Od {
		goto bn
	}
	ix = c + 520
	Oe = m.G0
	dH = Oe - 16
	m.G0 = dH
	m5 = 4
	vz = *(*int32)(unsafe.Add(a, uint32(ix)))
	Of = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	vA = vz << 1
	if uint32(m5) < uint32(vA) {
		goto gZ
	}
	m6 = m5
g0:
	Fn8635(m, dH+m5, vz, Of, m6, 8, 72)
	a = m.M
	Og = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if Og != 1 {
		goto g1
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	Oi = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	Fn8633(m, Oh, Oi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	vw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < vw {
		ak = c
		a9 = z
		ba = w
		bb = E
		goto g
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vx
	if vx != 0 {
		ak = c
		a9 = z
		ba = w
		bb = E
		goto g
	}
	Fn2144(m, S)
	a = m.M
	ak = c
	a9 = z
	ba = w
	bb = E
	goto g
g2:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	acw = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = acw
	acx = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = acx
	acy = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = acy
	acz = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acz
	acA = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acA
	goto bo
g6:
	switch uB {
	case 0:
		goto gW
	case 1:
		goto gU
	default:
		goto fk
	case 3:
		goto gV
	}
gL:
	NU = *(*int32)(unsafe.Add(a, uint32(c)+268))
	vf = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gx = *(*int32)(unsafe.Add(a, uint32(c)+276))
	NV = *(*int32)(unsafe.Add(a, uint32(c)+520))
	is = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if uint32(gx) <= uint32(NV-is) {
		goto g7
	}
	it = c + 520
	NW = m.G0
	dF = NW - 16
	m.G0 = dF
	mU = gx + is
	if uint32(gx) <= uint32(mU) {
		goto g8
	}
	vg = 0
	Fn8633(m, vg, vg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	NL = *(*int32)(unsafe.Add(a, uint32(c)+268))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+348))
	NM = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if mR != NM {
		goto bp
	}
	ir = c + 340
	NN = m.G0
	dE = NN - 16
	m.G0 = dE
	mS = 4
	vc = *(*int32)(unsafe.Add(a, uint32(ir)))
	NO = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	vd = vc << 1
	if uint32(mS) < uint32(vd) {
		goto g9
	}
	mT = mS
ha:
	ve = 4
	Fn11412(m, dE+mS, vc, NO, mT, ve, ve)
	a = m.M
	NP = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if NP != 1 {
		goto hb
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	NR = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	Fn8633(m, NQ, NR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	Ny = 0
	Nz = *(*int32)(unsafe.Add(a, _consts[19]))
	if Nz <= Ny {
		goto g4
	}
	mN = *(*int32)(unsafe.Add(a, uint32(y)+56))
	u5 = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < u5 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(mN))) = u5 + 1
hc:
	NA = *(*int32)(unsafe.Add(a, uint32(y)+64))
	NB = *(*int32)(unsafe.Add(a, uint32(y)+60))
	u6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < u6 {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = u6 + 1
hd:
	e8 = Fn12723(m, 48)
	a = m.M
	if e8 == 0 {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(e8)+12)) = NA
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = NB
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = mN
	*(*int32)(unsafe.Add(a, uint32(e8))) = 1
	NC = 0
	acl = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(J))) = acl
	acm = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = acm
	acn = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = acn
	aco = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = aco
	acp = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = acp
	mO = *(*int32)(unsafe.Add(a, uint32(c)+528))
	ND = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if mO != ND {
		goto bq
	}
	iq = c + 520
	NE = m.G0
	dD = NE - 16
	m.G0 = dD
	mP = 4
	u7 = *(*int32)(unsafe.Add(a, uint32(iq)))
	NF = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	u8 = u7 << 1
	if uint32(mP) < uint32(u8) {
		goto he
	}
	mQ = mP
hf:
	Fn8635(m, dD+mP, u7, NF, mQ, 8, 72)
	a = m.M
	NG = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if NG != 1 {
		goto hg
	}
	NH = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	NI = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	Fn8633(m, NH, NI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	if dz == 0 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = S
	MV = *(*int32)(unsafe.Add(a, uint32(y)+68))
	Fn10267(m, c+264, MV+8, c+80, l3)
	a = m.M
	MW = *(*int32)(unsafe.Add(a, uint32(c)+264))
	switch MW + 1 {
	case 0:
		goto hi
	case 1:
		goto hj
	default:
		goto g5
	}
hk:
	abX = *(*int64)(unsafe.Add(a, uint32(c)+700))
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = abX
	abY = *(*int64)(unsafe.Add(a, uint32(c)+708))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = abY
	abZ = *(*int64)(unsafe.Add(a, uint32(c)+716))
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = abZ
	MT = *(*int32)(unsafe.Add(a, uint32(c)+724))
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = MT
	MU = *(*int32)(unsafe.Add(a, uint32(c)+696))
	vJ = MU
	vK = cb
	goto bb
gH:
	mh = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if uint32(mh) < 2 {
		goto hl
	}
	tL = y + 32
	tM = 0
	tN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	tO = base.B2i32(tI == tM) & base.B2i32(tN != tM)
	if uint32(gk) < 2 {
		eY = dm
		cb = tL
		ic = tO
		eZ = dn
		e0 = do
		goto as
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	mi = tN
	mj = tL
	mk = tO
	ml = L0
hm:
	if mi == 0 {
		eY = dm
		cb = mj
		ic = mk
		eZ = dn
		e0 = do
		goto as
	}
	mm = dm
	dp = ml
	mn = dn
	mo = do
hn:
	a6 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	tS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < tS {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = tS + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = 0
	mp = c + 616
	Ma = m.G0
	dq = Ma - 16
	m.G0 = dq
	mq = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if mq == 20193232 {
		goto at
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(mq+84)))
	if Mb&536870912 != 0 {
		goto at
	}
	Mc = Fn2627(m, mq, 20193232)
	a = m.M
	if Mc != 0 {
		goto at
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mp))) = 0
	b9 = -1
br:
	m.G0 = dq + 16
	Mj = base.B2i32(b9 < 0)
	if b9 < 0 {
		goto hp
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(c)+616))
	if b9 != 0 {
		goto hq
	}
	t6 = 0
hr:
	h3 = t6
bs:
	t8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < t8 {
		goto bt
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = t9
	if t9 != 0 {
		goto bt
	}
	Fn2144(m, a6)
	a = m.M
bt:
	if b9 < 0 {
		goto fj
	}
	if h3 == 0 {
		mw = mm
		mx = mn
		my = mo
		goto hs
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	Mr = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	h4 = mm
	dr = h3
	ms = Mq << 4
	eW = Mr
	h5 = mn
	h6 = mo
ht:
	if ms == 0 {
		uw = dr
		ux = h4
		ig = dp
		uy = h5
		uz = h6
		goto hu
	}
	mt = 0
	Ms = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	Mt = int32(*(*uint8)(unsafe.Add(a, uint32(Ms)+87)))
	if Mt&16 != 0 {
		du = h4
		dv = mt
		dw = h5
		dx = h6
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < gq {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = gq + 1
	if gq == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = gq
	if gq != 0 {
		goto au
	}
	Fn2144(m, 20225472)
	a = m.M
au:
	Mu = *(*int32)(unsafe.Add(a, uint32(eW)))
	switch Mu {
	default:
	case 1:
		goto hv
	case 2:
		goto hw
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(eW+4)))
	ua = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < ua {
		ds = h7
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = ua + 1
	ds = h7
av:
	h8 = Fn504(m, dr, ds)
	a = m.M
	if h8 != 0 {
		av = h4
		dt = h5
		ca = h6
		goto hx
	}
	Mw = m.G0
	mu = Mw - 16
	m.G0 = mu
	h9 = Fn4125(m)
	a = m.M
	if h9 == 0 {
		Jy = 0
		goto hy
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	My = *(*int32)(unsafe.Add(a, _consts[50]))
	if My == 2 {
		goto hz
	}
	Fn8564(m, mu+15)
	a = m.M
hz:
	Mz = *(*int32)(unsafe.Add(a, _consts[51]))
	if Mx == Mz {
		goto hA
	}
	Fn8565(m, c+696, h9)
	a = m.M
	Jy = 1
hy:
	*(*int64)(unsafe.Add(a, uint32(c+688))) = Jy
	m.G0 = mu + 16
	MA = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if MA == 0 {
		goto hB
	}
	abP = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = abP
	abQ = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = abQ
	abR = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = abR
	abS = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = abS
hC:
	MB = *(*int32)(unsafe.Add(a, uint32(c)+632))
	MC = *(*int32)(unsafe.Add(a, uint32(c)+636))
	MD = *(*int32)(unsafe.Add(a, uint32(c)+640))
	av = MD
	dt = MB
	ca = MC
hx:
	ue = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ue {
		goto bu
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = uf
	if uf != 0 {
		goto bu
	}
	Fn2144(m, ds)
	a = m.M
bu:
	if h8 == 0 {
		goto hD
	}
	du = av
	dv = h8
	dw = dt
	dx = ca
v:
	uj = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < uj {
		goto bv
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = uk
	if uk != 0 {
		goto bv
	}
	Fn2144(m, dr)
	a = m.M
bv:
	if dv != 0 {
		h4 = du
		dr = dv
		ms = ms + -16
		eW = eW + 16
		h5 = dw
		h6 = dx
		goto ht
	}
	mw = du
	mx = dw
	my = dx
hs:
	ul = dp + 24
	if ul != ml+mi*24 {
		mm = mw
		dp = ul
		mn = mx
		mo = my
		goto hn
	}
	eY = mw
	cb = mj
	ic = mk
	eZ = mx
	e0 = my
as:
	if ic != 0 {
		gr = eY
		dz = eT
		gs = eZ
		gt = e0
		S = gn
		goto L
	}
	dy = c + 688
	MH = m.G0
	aQ = MH - 64
	m.G0 = aQ
	e1 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	um = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < um {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = um + 1
hE:
	un = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = un
	mz = Fn1799(m, w, e1, aQ+12)
	a = m.M
	if mz < un {
		goto hF
	}
	MI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if mz != 0 {
		goto hG
	}
	uo = 0
hH:
	id = uo
bw:
	up = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < up {
		goto bx
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = uq
	if uq != 0 {
		goto bx
	}
	Fn2144(m, e1)
	a = m.M
bx:
	if -1 < mz {
		goto hI
	}
	ie = aQ + 24
	abT = *(*int64)(unsafe.Add(a, uint32(ie)+24))
	*(*int64)(unsafe.Add(a, uint32(dy)+32)) = abT
	abU = *(*int64)(unsafe.Add(a, uint32(ie)+16))
	*(*int64)(unsafe.Add(a, uint32(dy)+24)) = abU
	abV = *(*int64)(unsafe.Add(a, uint32(ie)+8))
	*(*int64)(unsafe.Add(a, uint32(dy)+16)) = abV
	abW = *(*int64)(unsafe.Add(a, uint32(ie)))
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = abW
	mC = 1
by:
	*(*int32)(unsafe.Add(a, uint32(dy))) = mC
	m.G0 = aQ + 64
	MO = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if MO != 0 {
		goto hk
	}
	uv = *(*int32)(unsafe.Add(a, uint32(c)+692))
	if uv == 0 {
		gr = eY
		dz = eT
		gs = eZ
		gt = e0
		S = gn
		goto L
	}
	uw = uv
	ux = eY
	ig = cb
	uy = eZ
	uz = e0
hu:
	MP = *(*int32)(unsafe.Add(a, uint32(ig+16)))
	MQ = *(*int32)(unsafe.Add(a, uint32(ig+20)))
	Fn10336(m, c+200, MP, MQ)
	a = m.M
	gr = ux
	dz = ig
	gs = uy
	gt = uz
	S = uw
	goto L
hl:
	tP = y + 32
	tQ = 0
	tR = base.B2i32(tI == tQ) & base.B2i32(mh != tQ)
	if uint32(gk) < 2 {
		eY = dm
		cb = tP
		ic = tR
		eZ = dn
		e0 = do
		goto as
	}
	mi = mh
	mj = tP
	mk = tR
	ml = y + 4
	goto hm
hp:
	Ml = m.G0
	mr = Ml - 16
	m.G0 = mr
	h1 = Fn4125(m)
	a = m.M
	if h1 == 0 {
		Jx = 0
		goto hJ
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	Mn = *(*int32)(unsafe.Add(a, _consts[50]))
	if Mn == 2 {
		goto hK
	}
	Fn8564(m, mr+15)
	a = m.M
hK:
	Mo = *(*int32)(unsafe.Add(a, _consts[51]))
	if Mm == Mo {
		goto hL
	}
	Fn8565(m, c+696, h1)
	a = m.M
	Jx = 1
hJ:
	*(*int64)(unsafe.Add(a, uint32(c+688))) = Jx
	m.G0 = mr + 16
	Mp = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if Mp != 0 {
		goto hM
	}
	eV = c + 264
	h2 = Fn12722(m, 8)
	a = m.M
	if h2 != 0 {
		goto hN
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Md = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if Md != 20225472 {
		goto hO
	}
	tT = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	if tT != -1 {
		t2 = tT
		goto bz
	}
hO:
	tU = Fn2165(m, a6)
	a = m.M
	if tU != -1 {
		t2 = tU
		goto bz
	}
	eU = Fn4125(m)
	a = m.M
	Me = *(*int32)(unsafe.Add(a, uint32(eU+4)))
	tV = *(*int32)(unsafe.Add(a, _consts[0]))
	if Me == tV {
		goto hP
	}
	Fn4105(m, eU)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(mp))) = 0
	b9 = -1
	goto br
bz:
	Mi = Fn1781(m, w, a6, t2, dq+12)
	a = m.M
	if Mi != -3 {
		goto hQ
	}
	hZ = 0
	h0 = -1
ax:
	*(*int32)(unsafe.Add(a, uint32(mp))) = hZ
	b9 = h0
	goto br
hP:
	tW = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if tW != 20193232 {
		goto hR
	}
	tY = 17036955
	tZ = tV
hS:
	*(*int32)(unsafe.Add(a, uint32(dq))) = a6
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = eU
	Mh = Fn4103(m, tZ, tY, dq)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < t0 {
		goto aw
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = t1
	if t1 != 0 {
		goto aw
	}
	Fn2144(m, eU)
	a = m.M
	goto aw
hR:
	Mf = Fn2627(m, tW, 20193232)
	a = m.M
	if Mf != 0 {
		goto hT
	}
	tX = 17036996
hU:
	Mg = *(*int32)(unsafe.Add(a, _consts[0]))
	tY = tX
	tZ = Mg
	goto hS
hT:
	tX = 17036955
	goto hU
hQ:
	gp = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	if gp == 0 {
		t3 = 0
		hZ = t3
		h0 = t3
		goto ax
	}
	t4 = 1
	t5 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < t5 {
		hZ = gp
		h0 = t4
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = t5 + 1
	hZ = gp
	h0 = t4
	goto ax
hq:
	t6 = Mk
	goto hr
hL:
	Fn8570(m, h1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hM:
	abK = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = abK
	abL = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = abL
	abM = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = abM
	abN = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = abN
	h3 = b9
	goto bs
hV:
	h3 = b9
	goto bs
hN:
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h2))) = 19765396
	t7 = 0
	*(*uint8)(unsafe.Add(a, uint32(eV)+28)) = uint8(t7)
	*(*int32)(unsafe.Add(a, uint32(eV)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(eV)+20)) = h2
	*(*int32)(unsafe.Add(a, uint32(eV)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(eV)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(t7)
	goto hV
hw:
	abO = int64(*(*uint32)(unsafe.Add(a, uint32(eW+4))))
	uc = Fn1669(m, 0-abO)
	a = m.M
	if uc == 0 {
		goto hW
	}
	ds = uc
	goto av
hv:
	Mv = *(*int32)(unsafe.Add(a, uint32(eW+4)))
	ub = Fn1650(m, base.I64_extend_i32_u(Mv))
	a = m.M
	if ub != 0 {
		goto hX
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hX:
	ds = ub
	goto av
hW:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hA:
	Fn8570(m, h9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	eX = c + 616
	ia = Fn12722(m, 8)
	a = m.M
	if ia != 0 {
		goto hY
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hZ:
	goto hC
hY:
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ia))) = 19765396
	ud = 0
	*(*uint8)(unsafe.Add(a, uint32(eX)+28)) = uint8(ud)
	*(*int32)(unsafe.Add(a, uint32(eX)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(eX)+20)) = ia
	*(*int32)(unsafe.Add(a, uint32(eX)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(eX)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(ud)
	goto hZ
hD:
	if dt == 0 {
		du = av
		dv = h8
		dw = dt
		dx = ca
		goto v
	}
	if ca == 0 {
		goto h0
	}
	ug = *(*int32)(unsafe.Add(a, uint32(av)))
	if ug == 0 {
		goto h1
	}
	m.T0[ug].(func(*base.Module, int32))(m, ca)
	a = m.M
h1:
	ME = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if ME == 0 {
		du = av
		dv = mt
		dw = dt
		dx = ca
		goto v
	}
	Fn12726(m, ca)
	a = m.M
	du = av
	dv = mt
	dw = dt
	dx = ca
	goto v
h0:
	MF = 0
	MG = *(*int32)(unsafe.Add(a, _consts[19]))
	if MF < MG {
		goto h2
	}
	Fn8601(m, av)
	a = m.M
	ib = 0
ay:
	du = av
	dv = 0
	dw = dt
	dx = ib
	goto v
h2:
	mv = 0
	uh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < uh {
		ib = mv
		goto ay
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ui
	if ui != 0 {
		ib = mv
		goto ay
	}
	Fn2144(m, av)
	a = m.M
	ib = mv
	goto ay
hF:
	e2 = Fn4125(m)
	a = m.M
	if e2 == 0 {
		goto h3
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	MK = *(*int32)(unsafe.Add(a, _consts[50]))
	if MK == 2 {
		goto h4
	}
	Fn8564(m, aQ+63)
	a = m.M
h4:
	ML = *(*int32)(unsafe.Add(a, _consts[51]))
	if MJ == ML {
		goto h5
	}
	Fn8565(m, aQ+24, e2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = 1
	id = e2
	goto bw
hG:
	uo = MI
	goto hH
h5:
	Fn8570(m, e2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h3:
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = 0
	Fn8566(m, aQ+24)
	a = m.M
	id = e2
	goto bw
hI:
	if id == 0 {
		goto h6
	}
	MM = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	MN = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	mA = MN
	e3 = id
	mB = MM << 4
h7:
	if mB == 0 {
		goto h8
	}
	ur = Fn8993(m, mA, e3)
	a = m.M
	us = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < us {
		goto bA
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ut
	if ut != 0 {
		goto bA
	}
	Fn2144(m, e3)
	a = m.M
bA:
	if ur != 0 {
		mA = mA + 16
		e3 = ur
		mB = mB + -16
		goto h7
	}
h6:
	uu = 0
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = uu
	mC = uu
	goto by
h8:
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = e3
	mC = 0
	goto by
bB:
	u3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < u3 {
		goto d
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = u4
	if u4 != 0 {
		goto d
	}
	Fn2144(m, S)
	a = m.M
	goto d
hj:
	Nl = *(*int32)(unsafe.Add(a, uint32(c)+268))
	uP = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+276))
	Nm = *(*int32)(unsafe.Add(a, uint32(c)+520))
	in = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if uint32(gw) <= uint32(Nm-in) {
		goto h9
	}
	io = c + 520
	Nn = m.G0
	dC = Nn - 16
	m.G0 = dC
	mG = gw + in
	if uint32(gw) <= uint32(mG) {
		goto ia
	}
	uQ = 0
	Fn8633(m, uQ, uQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	gv = c + 688
	e6 = *(*int32)(unsafe.Add(a, uint32(y)+56))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+268))
	Nf = m.G0
	e7 = Nf - 48
	m.G0 = e7
	uK = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < uK {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = uK + 1
ib:
	Ng = Fn1807(m, E, e6, ik)
	a = m.M
	if -1 < Ng {
		JE = 0
		goto ic
	}
	il = Fn4125(m)
	a = m.M
	if il == 0 {
		goto id
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(il)+4))
	Ni = *(*int32)(unsafe.Add(a, _consts[50]))
	if Ni == 2 {
		goto ie
	}
	Fn8564(m, e7+47)
	a = m.M
ie:
	Nj = *(*int32)(unsafe.Add(a, _consts[51]))
	if Nh == Nj {
		goto ig
	}
	Fn8565(m, e7+8, il)
	a = m.M
ih:
	im = e7 + 8
	acc = *(*int64)(unsafe.Add(a, uint32(im)+24))
	*(*int64)(unsafe.Add(a, uint32(gv)+32)) = acc
	acd = *(*int64)(unsafe.Add(a, uint32(im)+16))
	*(*int64)(unsafe.Add(a, uint32(gv)+24)) = acd
	ace = *(*int64)(unsafe.Add(a, uint32(im)+8))
	*(*int64)(unsafe.Add(a, uint32(gv)+16)) = ace
	acf = *(*int64)(unsafe.Add(a, uint32(im)))
	*(*int64)(unsafe.Add(a, uint32(gv)+8)) = acf
	JE = 1
ic:
	*(*int64)(unsafe.Add(a, uint32(gv))) = JE
	uL = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < uL {
		goto bC
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = uM
	if uM != 0 {
		goto bC
	}
	Fn2144(m, ik)
	a = m.M
bC:
	uN = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < uN {
		goto bD
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = uO
	if uO != 0 {
		goto bD
	}
	Fn2144(m, e6)
	a = m.M
bD:
	m.G0 = e7 + 48
	acg = *(*int64)(unsafe.Add(a, uint32(c)+688))
	if acg != 1 {
		goto bB
	}
	JF = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = JF
	JG = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = JG
	JH = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = JI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = JI
	ach = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ach
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = JH
	aci = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aci
	*(*int64)(unsafe.Add(a, uint32(c)+708)) = JG
	acj = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = acj
	*(*int64)(unsafe.Add(a, uint32(c)+716)) = JF
	ack = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ack
	Nk = *(*int32)(unsafe.Add(a, uint32(c)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Nk
	goto bo
hh:
	MX = *(*int32)(unsafe.Add(a, uint32(y)+68))
	MY = *(*int32)(unsafe.Add(a, uint32(y)+60))
	MZ = *(*int32)(unsafe.Add(a, uint32(y)+64))
	Fn10341(m, c+688, MX+8, MY, MZ, l3)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(c)+692))
	uA = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if uA != -1 {
		ab0 = *(*int64)(unsafe.Add(a, uint32(c)+720))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab0
		ab1 = *(*int64)(unsafe.Add(a, uint32(c)+712))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab1
		ab2 = *(*int64)(unsafe.Add(a, uint32(c)+704))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab2
		ab3 = *(*int64)(unsafe.Add(a, uint32(c)+696))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab3
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dA
		*(*int32)(unsafe.Add(a, uint32(l0))) = uA
		ak = c
		a9 = z
		ba = w
		bb = E
		goto g
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+72)))
	if dA == 0 {
		goto g6
	}
	if uB == 0 {
		goto ii
	}
	gu = c + 688
	e4 = *(*int32)(unsafe.Add(a, uint32(y)+56))
	M0 = m.G0
	e5 = M0 - 48
	m.G0 = e5
	uC = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < uC {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = uC + 1
ij:
	M1 = Fn1807(m, E, e4, dA)
	a = m.M
	if -1 < M1 {
		Jz = 0
		goto ik
	}
	ih = Fn4125(m)
	a = m.M
	if ih == 0 {
		goto il
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	M3 = *(*int32)(unsafe.Add(a, _consts[50]))
	if M3 == 2 {
		goto im
	}
	Fn8564(m, e5+47)
	a = m.M
im:
	M4 = *(*int32)(unsafe.Add(a, _consts[51]))
	if M2 == M4 {
		goto in
	}
	Fn8565(m, e5+8, ih)
	a = m.M
io:
	ii = e5 + 8
	ab4 = *(*int64)(unsafe.Add(a, uint32(ii)+24))
	*(*int64)(unsafe.Add(a, uint32(gu)+32)) = ab4
	ab5 = *(*int64)(unsafe.Add(a, uint32(ii)+16))
	*(*int64)(unsafe.Add(a, uint32(gu)+24)) = ab5
	ab6 = *(*int64)(unsafe.Add(a, uint32(ii)+8))
	*(*int64)(unsafe.Add(a, uint32(gu)+16)) = ab6
	ab7 = *(*int64)(unsafe.Add(a, uint32(ii)))
	*(*int64)(unsafe.Add(a, uint32(gu)+8)) = ab7
	Jz = 1
ik:
	*(*int64)(unsafe.Add(a, uint32(gu))) = Jz
	uD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < uD {
		goto bE
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = uE
	if uE != 0 {
		goto bE
	}
	Fn2144(m, dA)
	a = m.M
bE:
	uF = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < uF {
		goto bF
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = uG
	if uG != 0 {
		goto bF
	}
	Fn2144(m, e4)
	a = m.M
bF:
	m.G0 = e5 + 48
	M5 = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if M5 == 0 {
		goto d
	}
	JA = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = JA
	JB = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = JB
	JC = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = JD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = JD
	ab8 = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ab8
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = JC
	ab9 = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ab9
	*(*int64)(unsafe.Add(a, uint32(c)+708)) = JB
	aca = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aca
	*(*int64)(unsafe.Add(a, uint32(c)+716)) = JA
	acb = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = acb
	M6 = *(*int32)(unsafe.Add(a, uint32(c)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = M6
	ak = c
	a9 = z
	ba = w
	bb = E
	goto g
ii:
	mD = *(*int32)(unsafe.Add(a, uint32(c)+348))
	M7 = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if mD != M7 {
		goto bG
	}
	ij = c + 340
	M8 = m.G0
	dB = M8 - 16
	m.G0 = dB
	mE = 4
	uH = *(*int32)(unsafe.Add(a, uint32(ij)))
	M9 = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	uI = uH << 1
	if uint32(mE) < uint32(uI) {
		goto ip
	}
	mF = mE
iq:
	uJ = 4
	Fn11412(m, dB+mE, uH, M9, mF, uJ, uJ)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if Na != 1 {
		goto ir
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	Nc = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	Fn8633(m, Nb, Nc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
in:
	Fn8570(m, ih)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
il:
	Fn8566(m, e5+8)
	a = m.M
	goto io
bG:
	Ne = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(Ne+mD<<2))) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = mD + 1
	goto d
ip:
	mF = uI
	goto iq
ir:
	Nd = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	*(*int32)(unsafe.Add(a, uint32(ij))) = mF
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = Nd
	m.G0 = dB + 16
	goto bG
ig:
	Fn8570(m, il)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
id:
	Fn8566(m, e7+8)
	a = m.M
	goto ih
bH:
	if Nl != 0 {
		Fn12726(m, uP)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = u2
	goto bB
bI:
	uU = 72
	mL = uT + mK*uU
	mM = uP
	uV = mK
	uW = gw * uU
is:
	uX = c + 688
	ip = 72
	base.MemoryCopy(m, uX, mM, ip)
	uY = c + 616
	uZ = 1
	Nw = *(*int32)(unsafe.Add(a, uint32(y)+60))
	Nx = *(*int32)(unsafe.Add(a, uint32(y)+64))
	Fn10339(m, uY, dz, uX, tJ&uZ, Nw, Nx)
	a = m.M
	base.MemoryCopy(m, mL, uY, ip)
	u0 = uV + uZ
	u1 = uW + -72
	if u1 != 0 {
		mL = mL + ip
		mM = mM + ip
		uV = u0
		uW = u1
		goto is
	}
	u2 = u0
	goto bH
h9:
	if gw == 0 {
		u2 = in
		goto bH
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(c)+524))
	uT = Nv
	mK = in
	goto bI
it:
	Nt = *(*int32)(unsafe.Add(a, uint32(c)+524))
	Nu = *(*int32)(unsafe.Add(a, uint32(c)+528))
	uT = Nt
	mK = Nu
	goto bI
ia:
	mH = 4
	uR = *(*int32)(unsafe.Add(a, uint32(io)))
	No = *(*int32)(unsafe.Add(a, uint32(io)+4))
	uS = uR << 1
	if uint32(mG) < uint32(uS) {
		goto iu
	}
	mI = mG
iv:
	if uint32(mI) < uint32(mH) {
		goto iw
	}
	mJ = mI
ix:
	Fn8635(m, dC+mH, uR, No, mJ, 8, 72)
	a = m.M
	Np = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if Np != 1 {
		goto iy
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	Nr = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	Fn8633(m, Nq, Nr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iu:
	mI = uS
	goto iv
iw:
	mJ = mH
	goto ix
iy:
	Ns = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	*(*int32)(unsafe.Add(a, uint32(io))) = mJ
	*(*int32)(unsafe.Add(a, uint32(io)+4)) = Ns
	m.G0 = dC + 16
	goto it
bq:
	NK = *(*int32)(unsafe.Add(a, uint32(c)+524))
	aR = NK + mO*72
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aR))) = -1
	acq = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = acq
	u9 = 1
	*(*int32)(unsafe.Add(a, uint32(aR)+64)) = u9
	*(*int32)(unsafe.Add(a, uint32(aR)+60)) = e8
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = 3
	acr = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = acr
	acs = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = acs
	act = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(aR)+32)) = act
	acu = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(aR)+40)) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(aR)+48)) = acv
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = mO + u9
	va = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < va {
		goto d
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = vb
	if vb != 0 {
		goto d
	}
	Fn2144(m, S)
	a = m.M
	goto d
he:
	mQ = u8
	goto hf
hg:
	NJ = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	*(*int32)(unsafe.Add(a, uint32(iq))) = mQ
	*(*int32)(unsafe.Add(a, uint32(iq)+4)) = NJ
	m.G0 = dD + 16
	goto bq
bp:
	NT = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(NT+mR<<2))) = NL
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = mR + 1
	goto d
g9:
	mT = vd
	goto ha
hb:
	NS = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	*(*int32)(unsafe.Add(a, uint32(ir))) = mT
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = NS
	m.G0 = dE + 16
	goto bp
bJ:
	if NU != 0 {
		Fn12726(m, vf)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = vv
	goto d
bK:
	vk = 72
	JJ = base.I64_extend_i32_u(gm)
	mZ = vf
	m0 = vj + mY*vk
	vl = mY
	vm = gx * vk
iz:
	base.MemoryCopy(m, c+688, mZ, int32(72))
	vn = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if vn == -1 {
		goto iA
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+752))
	if m1 != vn {
		goto bL
	}
	N5 = m.G0
	dG = N5 - 16
	m.G0 = dG
	m2 = 4
	vo = *(*int32)(unsafe.Add(a, uint32(hW)))
	N6 = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	vp = vo << 1
	if uint32(m2) < uint32(vp) {
		goto iB
	}
	m3 = m2
iC:
	Fn8635(m, dG+m2, vo, N6, m3, 8, 16)
	a = m.M
	N7 = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if N7 != 1 {
		goto iD
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	N9 = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	Fn8633(m, N8, N9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	if gx == 0 {
		vv = is
		goto bJ
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(c)+524))
	vj = N4
	mY = is
	goto bK
iE:
	N2 = *(*int32)(unsafe.Add(a, uint32(c)+524))
	N3 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	vj = N2
	mY = N3
	goto bK
g8:
	mV = 4
	vh = *(*int32)(unsafe.Add(a, uint32(it)))
	NX = *(*int32)(unsafe.Add(a, uint32(it)+4))
	vi = vh << 1
	if uint32(mU) < uint32(vi) {
		goto iF
	}
	mW = mU
iG:
	if uint32(mW) < uint32(mV) {
		goto iH
	}
	mX = mW
iI:
	Fn8635(m, dF+mV, vh, NX, mX, 8, 72)
	a = m.M
	NY = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if NY != 1 {
		goto iJ
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	N0 = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	Fn8633(m, NZ, N0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iF:
	mW = vi
	goto iG
iH:
	mX = mV
	goto iI
iJ:
	N1 = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*int32)(unsafe.Add(a, uint32(it))) = mX
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = N1
	m.G0 = dF + 16
	goto iE
iK:
	vv = vt
	goto bJ
bM:
	iv = 72
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = vr
	vs = c + 616
	base.MemoryCopy(m, vs, c+688, iv)
	base.MemoryCopy(m, m0, vs, iv)
	vt = vl + 1
	vu = vm + -72
	if vu != 0 {
		mZ = mZ + iv
		m0 = m0 + iv
		vl = vt
		vm = vu
		goto iz
	}
	goto iK
iA:
	iu = Fn12723(m, 48)
	a = m.M
	if iu == 0 {
		goto g2
	}
	*(*int64)(unsafe.Add(a, uint32(iu)+8)) = JJ
	*(*int32)(unsafe.Add(a, uint32(iu))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+748)) = iu
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = 3
	vr = 1
	goto bM
bL:
	Ob = *(*int32)(unsafe.Add(a, uint32(c)+748))
	vq = Ob + m1<<4
	*(*int64)(unsafe.Add(a, uint32(vq)+8)) = JJ
	*(*int32)(unsafe.Add(a, uint32(vq))) = 2
	vr = m1 + 1
	goto bM
iB:
	m3 = vp
	goto iC
iD:
	Oa = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	*(*int32)(unsafe.Add(a, uint32(hW))) = m3
	*(*int32)(unsafe.Add(a, uint32(hW)+4)) = Oa
	m.G0 = dG + 16
	goto bL
gY:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Ok = *(*int32)(unsafe.Add(a, uint32(c)+524))
	aS = Ok + m4*72
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(aS))) = -1
	acG = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = acG
	vB = 1
	*(*int32)(unsafe.Add(a, uint32(aS)+64)) = vB
	*(*int32)(unsafe.Add(a, uint32(aS)+60)) = iw
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = 3
	acH = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = acH
	acI = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = acI
	acJ = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(aS)+32)) = acJ
	acK = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(aS)+40)) = acK
	acL = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(aS)+48)) = acL
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = m4 + vB
	goto d
gZ:
	m6 = vA
	goto g0
g1:
	Oj = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	*(*int32)(unsafe.Add(a, uint32(ix))) = m6
	*(*int32)(unsafe.Add(a, uint32(ix)+4)) = Oj
	m.G0 = dH + 16
	goto bn
gN:
	vD = y + 4
	vE = vC
	goto gO
bm:
	Ow = *(*int32)(unsafe.Add(a, uint32(c)+524))
	a7 = Ow + m7*72
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
	ac1 = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = ac1
	ac2 = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(a7)+56)) = ac2
	Ox = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(a7)+64)) = Ox
	ac3 = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = ac3
	ac4 = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(a7)+24)) = ac4
	ac5 = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(a7)+32)) = ac5
	ac6 = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(a7)+40)) = ac6
	ac7 = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(a7)+48)) = ac7
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = m7 + 1
	goto d
gR:
	m9 = vI
	goto gS
gT:
	Ov = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	*(*int32)(unsafe.Add(a, uint32(iy))) = m9
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = Ov
	m.G0 = dI + 16
	goto bm
iL:
	iG = c + 744
	vZ = 0
	nn = vZ
	gy = by
	gz = vZ
iM:
	if gy != 0 {
		goto iN
	}
	if uint32(gz) < uint32(dJ) {
		no = nn
		np = gz
		goto bN
	}
	goto m
fd:
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if OU != 2 {
		iz = iz + 76
		na = na + -76
		goto fc
	}
	goto iL
ba:
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+524))
	vR = iB * 72
	aT = vQ + vR
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = nc
	*(*int32)(unsafe.Add(a, uint32(aT))) = -1
	adj = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = adj
	vS = 1
	*(*int32)(unsafe.Add(a, uint32(aT)+64)) = vS
	*(*int32)(unsafe.Add(a, uint32(aT)+60)) = iA
	*(*int32)(unsafe.Add(a, uint32(aT)+56)) = 3
	adk = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = adk
	adl = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = adl
	adm = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(aT)+32)) = adm
	adn = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(aT)+40)) = adn
	ado = *(*int64)(unsafe.Add(a, uint32(c)+728))
	*(*int64)(unsafe.Add(a, uint32(aT)+48)) = ado
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = iB + vS
	if uint32(dJ) <= uint32(nb) {
		goto m
	}
	iD = iB + 2
	nf = vR
	ng = gh + z + 20
	nh = nb
	vT = vQ
iO:
	ni = *(*int32)(unsafe.Add(a, uint32(ng)))
	vU = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < vU {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(ni))) = vU + 1
iP:
	iE = Fn12723(m, 48)
	a = m.M
	if iE == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(iE))) = 2
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = base.I64_extend_i32_u(nh)
	OL = 0
	adp = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(a8))) = adp
	adq = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = adq
	adr = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = adr
	ads = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = ads
	adt = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(a8)+32)) = adt
	OM = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if iD+-1 != OM {
		nl = vT
		goto bO
	}
	iF = c + 520
	ON = m.G0
	dL = ON - 16
	m.G0 = dL
	nj = 4
	vV = *(*int32)(unsafe.Add(a, uint32(iF)))
	OO = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	vW = vV << 1
	if uint32(nj) < uint32(vW) {
		goto iQ
	}
	nk = nj
iR:
	Fn8635(m, dL+nj, vV, OO, nk, 8, 72)
	a = m.M
	OP = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if OP != 1 {
		goto iS
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	OR = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	Fn8633(m, OQ, OR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iT:
	goto ba
fg:
	ne = vP
	goto fh
fi:
	OK = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	*(*int32)(unsafe.Add(a, uint32(iC))) = ne
	*(*int32)(unsafe.Add(a, uint32(iC)+4)) = OK
	m.G0 = dK + 16
	goto iT
bO:
	aU = nl + nf
	*(*int32)(unsafe.Add(a, uint32(aU+76))) = ni
	vX = 72
	*(*int32)(unsafe.Add(a, uint32(aU+vX))) = -1
	adu = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(aU+80))) = adu
	adv = *(*int64)(unsafe.Add(a, uint32(c)+728))
	adw = *(*int64)(unsafe.Add(a, uint32(c)+720))
	adx = *(*int64)(unsafe.Add(a, uint32(c)+712))
	ady = *(*int64)(unsafe.Add(a, uint32(c)+704))
	adz = *(*int64)(unsafe.Add(a, uint32(c)+696))
	nm = 1
	*(*int32)(unsafe.Add(a, uint32(aU+136))) = nm
	*(*int32)(unsafe.Add(a, uint32(aU+132))) = iE
	*(*int32)(unsafe.Add(a, uint32(aU+128))) = 3
	*(*int64)(unsafe.Add(a, uint32(aU+88))) = adz
	*(*int64)(unsafe.Add(a, uint32(aU+96))) = ady
	*(*int64)(unsafe.Add(a, uint32(aU+104))) = adx
	*(*int64)(unsafe.Add(a, uint32(aU+112))) = adw
	*(*int64)(unsafe.Add(a, uint32(aU+120))) = adv
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = iD
	vY = nh + nm
	if dJ != vY {
		iD = iD + nm
		nf = nf + vX
		ng = ng + 4
		nh = vY
		vT = nl
		goto iO
	}
	goto m
iU:
	OT = *(*int32)(unsafe.Add(a, uint32(c)+524))
	nl = OT
	goto bO
iQ:
	nk = vW
	goto iR
iS:
	OS = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	*(*int32)(unsafe.Add(a, uint32(iF))) = nk
	*(*int32)(unsafe.Add(a, uint32(iF)+4)) = OS
	m.G0 = dL + 16
	goto iU
bN:
	OV = *(*int32)(unsafe.Add(a, uint32(z+16+np<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = OV
	OW = *(*int32)(unsafe.Add(a, uint32(iz+-72)+68))
	Fn10267(m, c+264, OW+8, c+80, l3)
	a = m.M
	nq = 1
	OX = *(*int32)(unsafe.Add(a, uint32(c)+264))
	switch OX + nq {
	case 0:
		goto iV
	case 1:
		goto iW
	default:
	}
	adA = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adA
	adB = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adB
	adC = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adC
	adD = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adD
	adE = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = adE
	ak = c
	a9 = z
	ba = w
	bb = E
	goto g
iN:
	v0 = dJ - gz
	if uint32(dJ) < uint32(v0) {
		goto iX
	}
	v1 = v0
iY:
	if uint32(v1) <= uint32(gy+-1) {
		goto m
	}
	v2 = gy + gz
	if uint32(dJ) <= uint32(v2) {
		goto m
	}
	no = gy + nn
	np = v2
	goto bN
iX:
	v1 = 0
	goto iY
bP:
	nn = no + nq
	gy = 0
	gz = np + nq
	goto iM
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = wm
	goto bP
iZ:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iW:
	O7 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	v6 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+276))
	O8 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if uint32(gA) <= uint32(O8-iI) {
		goto i0
	}
	iJ = c + 520
	O9 = m.G0
	dN = O9 - 16
	m.G0 = dN
	nu = gA + iI
	if uint32(gA) <= uint32(nu) {
		goto i1
	}
	v7 = 0
	Fn8633(m, v7, v7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iV:
	OY = *(*int32)(unsafe.Add(a, uint32(c)+268))
	nr = *(*int32)(unsafe.Add(a, uint32(c)+348))
	OZ = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if nr != OZ {
		goto bR
	}
	iH = c + 340
	O0 = m.G0
	dM = O0 - 16
	m.G0 = dM
	ns = 4
	v3 = *(*int32)(unsafe.Add(a, uint32(iH)))
	O1 = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	v4 = v3 << 1
	if uint32(ns) < uint32(v4) {
		goto i2
	}
	nt = ns
i3:
	v5 = 4
	Fn11412(m, dM+ns, v3, O1, nt, v5, v5)
	a = m.M
	O2 = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if O2 != 1 {
		goto i4
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	O4 = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	Fn8633(m, O3, O4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	O6 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(O6+nr<<2))) = OY
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = nr + 1
	goto bP
i2:
	nt = v4
	goto i3
i4:
	O5 = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	*(*int32)(unsafe.Add(a, uint32(iH))) = nt
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = O5
	m.G0 = dM + 16
	goto bR
bS:
	if O7 == 0 {
		goto bQ
	}
	Fn12726(m, v6)
	a = m.M
	goto bQ
bT:
	wb = 72
	JP = base.I64_extend_i32_u(no)
	wc = ny
	nz = wa + ny*wb
	nA = v6
	wd = gA * wb
i5:
	base.MemoryCopy(m, c+688, nA, int32(72))
	we = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if we == -1 {
		goto i6
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c)+752))
	if nB != we {
		goto bU
	}
	Pi = m.G0
	dO = Pi - 16
	m.G0 = dO
	nC = 4
	wf = *(*int32)(unsafe.Add(a, uint32(iG)))
	Pj = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	wg = wf << 1
	if uint32(nC) < uint32(wg) {
		goto i7
	}
	nD = nC
i8:
	Fn8635(m, dO+nC, wf, Pj, nD, 8, 16)
	a = m.M
	Pk = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	if Pk != 1 {
		goto i9
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	Pm = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	Fn8633(m, Pl, Pm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i0:
	if gA == 0 {
		wm = iI
		goto bS
	}
	Ph = *(*int32)(unsafe.Add(a, uint32(c)+524))
	ny = iI
	wa = Ph
	goto bT
ja:
	Pf = *(*int32)(unsafe.Add(a, uint32(c)+524))
	Pg = *(*int32)(unsafe.Add(a, uint32(c)+528))
	ny = Pg
	wa = Pf
	goto bT
i1:
	nv = 4
	v8 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	Pa = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	v9 = v8 << 1
	if uint32(nu) < uint32(v9) {
		goto jb
	}
	nw = nu
jc:
	if uint32(nw) < uint32(nv) {
		goto jd
	}
	nx = nw
je:
	Fn8635(m, dN+nv, v8, Pa, nx, 8, 72)
	a = m.M
	Pb = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if Pb != 1 {
		goto jf
	}
	Pc = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	Pd = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	Fn8633(m, Pc, Pd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jb:
	nw = v9
	goto jc
jd:
	nx = nv
	goto je
jf:
	Pe = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = nx
	*(*int32)(unsafe.Add(a, uint32(iJ)+4)) = Pe
	m.G0 = dN + 16
	goto ja
jg:
	wm = wk
	goto bS
bV:
	iL = 72
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = wi
	wj = c + 616
	base.MemoryCopy(m, wj, c+688, iL)
	base.MemoryCopy(m, nz, wj, iL)
	wk = wc + 1
	wl = wd + -72
	if wl != 0 {
		wc = wk
		nz = nz + iL
		nA = nA + iL
		wd = wl
		goto i5
	}
	goto jg
i6:
	iK = Fn12723(m, 48)
	a = m.M
	if iK == 0 {
		goto iZ
	}
	*(*int64)(unsafe.Add(a, uint32(iK)+8)) = JP
	*(*int32)(unsafe.Add(a, uint32(iK))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+748)) = iK
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = 3
	wi = 1
	goto bV
bU:
	Po = *(*int32)(unsafe.Add(a, uint32(c)+748))
	wh = Po + nB<<4
	*(*int64)(unsafe.Add(a, uint32(wh)+8)) = JP
	*(*int32)(unsafe.Add(a, uint32(wh))) = 2
	wi = nB + 1
	goto bV
i7:
	nD = wg
	goto i8
i9:
	Pn = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	*(*int32)(unsafe.Add(a, uint32(iG))) = nD
	*(*int32)(unsafe.Add(a, uint32(iG)+4)) = Pn
	m.G0 = dO + 16
	goto bU
e9:
	Fn9645(m, dP)
	a = m.M
	goto F
fa:
	ws = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < ws {
		goto F
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = wt
	if wt != 0 {
		goto F
	}
	Fn2144(m, iM)
	a = m.M
	goto F
w:
	zy = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < zy {
		goto bW
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = zz
	if zz != 0 {
		goto bW
	}
	Fn2144(m, d4)
	a = m.M
bW:
	or = *(*int32)(unsafe.Add(a, uint32(bg)+204))
	if or == 0 {
		goto jh
	}
	zA = or << 3
	if zA+or != -17 {
		R6 = *(*int32)(unsafe.Add(a, uint32(bg)+200))
		Fn12726(m, R6-zA+-8)
		a = m.M
	}
jh:
	os = bg + 520
	zB = *(*int32)(unsafe.Add(a, uint32(os)+4))
	zC = *(*int32)(unsafe.Add(a, uint32(os)+8))
	if zC == 0 {
		goto ji
	}
	zD = zC
	d6 = zB
jj:
	Fn9357(m, d6+16)
	a = m.M
	zE = d6 + 56
	R7 = *(*int32)(unsafe.Add(a, uint32(zE)))
	if R7 == -1 {
		goto jk
	}
	Fn9358(m, zE)
	a = m.M
jk:
	R8 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if R8 != -1 {
		goto jl
	}
	jp = *(*int32)(unsafe.Add(a, uint32(d6+4)))
	R9 = 0
	Sa = *(*int32)(unsafe.Add(a, _consts[19]))
	if R9 < Sa {
		goto jm
	}
	Fn8601(m, jp)
	a = m.M
M:
	zH = zD + -1
	if zH != 0 {
		zD = zH
		d6 = d6 + 72
		goto jj
	}
ji:
	Sb = *(*int32)(unsafe.Add(a, uint32(os)))
	if Sb == 0 {
		goto jn
	}
	Fn12725(m, zB)
	a = m.M
jn:
	zI = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < zI {
		aV = bg
		ch = d2
		ci = d3
		goto l
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = zJ
	if zJ != 0 {
		aV = bg
		ch = d2
		ci = d3
		goto l
	}
	ot = bg
	ou = d2
	ov = d3
	ow = d5
	goto ap
u:
	ja = gl + 72
	n5 = hV
jo:
	if n5 == 0 {
		goto az
	}
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	if Rb != 5 {
		ja = ja + 76
		n5 = n5 + -76
		goto jo
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(ja+-72)+68))
	Fn10267(m, e+616, Rc+8, e+392, l3)
	a = m.M
	Rd = *(*int32)(unsafe.Add(a, uint32(e)+616))
	switch Rd + 1 {
	case 0:
		goto jp
	case 1:
		goto jq
	default:
	}
	ae1 = *(*int64)(unsafe.Add(a, uint32(e)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae1
	ae2 = *(*int64)(unsafe.Add(a, uint32(e)+640))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae2
	ae3 = *(*int64)(unsafe.Add(a, uint32(e)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae3
	ae4 = *(*int64)(unsafe.Add(a, uint32(e)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae4
	ae5 = *(*int64)(unsafe.Add(a, uint32(e)+616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae5
	bg = e
	d2 = ad
	d3 = ae
	d4 = T
	d5 = af
	goto w
eZ:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	wx = Fn4220(m, 20190240)
	a = m.M
	if wx != 0 {
		cc = wx
		goto eX
	}
	Fn1777(m, 20193444)
	a = m.M
	aw = 0
	goto eY
a9:
	Q9 = m.G0
	cg = Q9 - 32
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = 19590536
	Ra = 1
	*(*uint16)(unsafe.Add(a, uint32(cg)+28)) = uint16(Ra)
	*(*int32)(unsafe.Add(a, uint32(cg)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(cg)+20)) = cg + 12
	Fn11145(m, cg+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	wI = LX
	goto e2
e4:
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = nH
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = nH
	PF = Fn1785(m, wJ, c+492, c+616, c+688, nH)
	a = m.M
	if PF == 0 {
		goto jr
	}
	PG = *(*int32)(unsafe.Add(a, uint32(c)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = PG + -1
	x = *(*int32)(unsafe.Add(a, uint32(c)+616))
	wK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < wK {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = wK + 1
js:
	F = *(*int32)(unsafe.Add(a, uint32(c)+688))
	wL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < wL {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = wL + 1
jt:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = F
	wM = 1
	Fn10343(m, c+352, c+456, wM, 0)
	a = m.M
	PH = *(*int32)(unsafe.Add(a, uint32(c)+352))
	switch PH + wM {
	case 0:
		goto ju
	case 1:
		goto jv
	default:
	}
	aen = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aeo
	aep = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aep
	aeq = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aeq
	aer = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aer
jw:
	ye = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ye {
		goto bX
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = yf
	if yf != 0 {
		goto bX
	}
	Fn2144(m, F)
	a = m.M
bX:
	yg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < yg {
		goto bY
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = yh
	if yh != 0 {
		goto bY
	}
	Fn2144(m, x)
	a = m.M
bY:
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+488))
	yi = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < yi {
		bg = c
		d2 = z
		d3 = w
		d4 = aw
		d5 = E
		goto w
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = yj
	if yj != 0 {
		bg = c
		d2 = z
		d3 = w
		d4 = aw
		d5 = E
		goto w
	}
	Fn2144(m, n3)
	a = m.M
	bg = c
	d2 = z
	d3 = w
	d4 = aw
	d5 = E
	goto w
x:
	Q7 = *(*int32)(unsafe.Add(a, uint32(c)+496))
	yx = *(*int32)(unsafe.Add(a, uint32(c)+488))
	Q8 = *(*int32)(unsafe.Add(a, uint32(yx)+8))
	if Q7 == Q8 {
		wJ = yx
		goto e3
	}
	goto a9
bZ:
	Fn2144(m, x)
	a = m.M
	goto x
h:
	yv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < yv {
		goto x
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = yw
	if yw != 0 {
		goto x
	}
	goto bZ
f:
	yt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < yt {
		goto h
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = yu
	if yu != 0 {
		goto h
	}
	Fn2144(m, F)
	a = m.M
	goto h
b0:
	Fn2144(m, C)
	a = m.M
	goto f
aA:
	if al == -2 {
		goto jx
	}
	if 4294967293 < uint32(al+-1) {
		goto f
	}
	Fn12726(m, C)
	a = m.M
	goto f
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = yk
	i8 = c + 80
	yl = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	n4 = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	Q0 = base.I32_div_u_s(yl-n4, int32(72))
	if yl == n4 {
		goto jy
	}
	dY = n4
	ym = Q0
jz:
	Fn9357(m, dY+16)
	a = m.M
	yn = dY + 56
	Q1 = *(*int32)(unsafe.Add(a, uint32(yn)))
	if Q1 == -1 {
		goto jA
	}
	Fn9358(m, yn)
	a = m.M
jA:
	Q2 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if Q2 != -1 {
		goto jB
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(dY+4)))
	Q3 = 0
	Q4 = *(*int32)(unsafe.Add(a, _consts[19]))
	if Q3 < Q4 {
		goto jC
	}
	Fn8601(m, i9)
	a = m.M
N:
	yq = ym + -1
	if yq != 0 {
		dY = dY + 72
		ym = yq
		goto jz
	}
jy:
	Q5 = *(*int32)(unsafe.Add(a, uint32(i8)+8))
	if Q5 == 0 {
		goto jD
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(i8)))
	Fn12725(m, Q6)
	a = m.M
jD:
	goto aA
jE:
	yk = am + 72
	goto b1
jv:
	xR = *(*int32)(unsafe.Add(a, uint32(c)+364))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	QG = *(*int32)(unsafe.Add(a, uint32(c)+356))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = QG
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i3
	xS = xR * 72
	xT = i3 + xS
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = xT
	if xR == 0 {
		n1 = i3
		goto aB
	}
	an = i3
	xU = xS
jF:
	xV = *(*int32)(unsafe.Add(a, uint32(an+56)))
	if xV == -2 {
		goto jG
	}
	aes = *(*int64)(unsafe.Add(a, uint32(an+60)))
	*(*int64)(unsafe.Add(a, uint32(wH))) = aes
	QH = *(*int32)(unsafe.Add(a, uint32(an+68)))
	*(*int32)(unsafe.Add(a, uint32(wH)+8)) = QH
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = xV
	aet = *(*int64)(unsafe.Add(a, uint32(an)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = aet
	aeu = *(*int64)(unsafe.Add(a, uint32(an)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(an)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = aev
	aew = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = aew
	aex = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = aex
	aey = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = aey
	aez = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = aez
	xW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < xW {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = xW + 1
jH:
	cf = c + 264
	QI = m.G0
	dV = QI - 16
	m.G0 = dV
	Fn9690(m, dV, x)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < xX {
		goto b2
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = xY
	if xY != 0 {
		goto b2
	}
	Fn2144(m, x)
	a = m.M
b2:
	xZ = *(*int32)(unsafe.Add(a, uint32(cf)+56))
	if xZ == -1 {
		goto jI
	}
	nW = *(*int32)(unsafe.Add(a, uint32(cf)+64))
	if nW != xZ {
		goto jJ
	}
	Fn10260(m, c+320)
	a = m.M
jJ:
	*(*int32)(unsafe.Add(a, uint32(cf)+64)) = nW + 1
	QJ = *(*int32)(unsafe.Add(a, uint32(cf)+60))
	x0 = QJ + nW<<4
	aeA = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(x0))) = aeA
	aeB = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	*(*int64)(unsafe.Add(a, uint32(x0)+8)) = aeB
jK:
	base.MemoryCopy(m, c+688, cf, int32(72))
	m.G0 = dV + 16
	Fn9357(m, fb)
	a = m.M
	QK = 0
	aeE = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(fb)+32)) = aeE
	aeF = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(fb)+24)) = aeF
	aeG = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(fb)+16)) = aeG
	aeH = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(fb)+8)) = aeH
	aeI = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(fb))) = aeI
	base.MemoryCopy(m, c+616, c+688, int32(72))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+528))
	QL = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if nX != QL {
		goto b3
	}
	i5 = c + 520
	QM = m.G0
	dW = QM - 16
	m.G0 = dW
	nY = 4
	x1 = *(*int32)(unsafe.Add(a, uint32(i5)))
	QN = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	x2 = x1 << 1
	if uint32(nY) < uint32(x2) {
		goto jL
	}
	nZ = nY
jM:
	Fn8635(m, dW+nY, x1, QN, nZ, 8, 72)
	a = m.M
	QO = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if QO != 1 {
		goto jN
	}
	QP = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	QQ = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	Fn8633(m, QP, QQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ju:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = fc
	C = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = C
	al = *(*int32)(unsafe.Add(a, uint32(c)+356))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = al
	PI = base.B2i32(al != -2)
	if al != -2 {
		wS = C
		wT = fc
		goto b4
	}
	Fn9641(m, c+688, C)
	a = m.M
	wP = *(*int32)(unsafe.Add(a, uint32(c)+696))
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+692))
	wR = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if wR == -1 {
		wS = wQ
		wT = wP
		goto b4
	}
	adF = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adF
	adG = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adG
	adH = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adH
	PJ = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = PJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = wQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = wR
	gF = -2
aC:
	if gF == -2 {
		goto jO
	}
	if 4294967293 < uint32(gF+-1) {
		goto O
	}
	Fn12725(m, C)
	a = m.M
jP:
	goto jw
jr:
	nI = *(*int32)(unsafe.Add(a, uint32(c)+488))
	wN = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < wN {
		e = c
		ad = z
		ae = w
		T = aw
		af = E
		goto u
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(nI))) = wO
	if wO != 0 {
		e = c
		ad = z
		ae = w
		T = aw
		af = E
		goto u
	}
	Fn2144(m, nI)
	a = m.M
	e = c
	ad = z
	ae = w
	T = aw
	af = E
	goto u
b4:
	PK = Fn10344(m, c+200, wS, wT)
	a = m.M
	if PK != 0 {
		goto aD
	}
	nJ = hV
	iQ = gl + 72
jQ:
	if nJ == 0 {
		goto jR
	}
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	if wU&6 != 4 {
		nJ = nJ + -76
		iQ = iQ + 76
		goto jQ
	}
	if wU != 4 {
		goto jS
	}
	PL = *(*int32)(unsafe.Add(a, uint32(iQ+-72)+68))
	Fn10267(m, c+264, PL+8, c+472, l3)
	a = m.M
	PM = *(*int32)(unsafe.Add(a, uint32(c)+264))
	switch PM + 1 {
	case 0:
		goto jT
	case 1:
		goto jU
	default:
	}
	ad2 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad2
	ad3 = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad3
	ad4 = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad4
	ad5 = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad5
	ad6 = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad6
	gF = al
	goto aC
jV:
	JW = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = JW
	JX = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = JX
	JY = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = JY
	JZ = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = JZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = JZ
	aej = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aej
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = JY
	aek = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aek
	*(*int64)(unsafe.Add(a, uint32(c)+708)) = JX
	ael = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ael
	*(*int64)(unsafe.Add(a, uint32(c)+716)) = JW
	aem = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aem
	QF = *(*int32)(unsafe.Add(a, uint32(c)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = QF
	gF = al
	goto aC
jW:
	xN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < xN {
		goto f
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = xO
	if xO == 0 {
		goto b0
	}
	goto f
jX:
	am = iY
	xD = xv
jY:
	xE = *(*int32)(unsafe.Add(a, uint32(am+56)))
	if xE == -2 {
		goto jE
	}
	ad7 = *(*int64)(unsafe.Add(a, uint32(am+60)))
	*(*int64)(unsafe.Add(a, uint32(wG))) = ad7
	Qu = *(*int32)(unsafe.Add(a, uint32(am+68)))
	*(*int32)(unsafe.Add(a, uint32(wG)+8)) = Qu
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = xE
	ad8 = *(*int64)(unsafe.Add(a, uint32(am)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = ad8
	ad9 = *(*int64)(unsafe.Add(a, uint32(am)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+656)) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(am)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = aea
	aeb = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = aeb
	aec = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = aec
	aed = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = aed
	aee = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = aee
	xF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < xF {
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = xF + 1
jZ:
	ce = c + 616
	Qv = m.G0
	dT = Qv - 16
	m.G0 = dT
	Fn9690(m, dT, x)
	a = m.M
	xG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < xG {
		goto b5
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = xH
	if xH != 0 {
		goto b5
	}
	Fn2144(m, x)
	a = m.M
b5:
	xI = *(*int32)(unsafe.Add(a, uint32(ce)+56))
	if xI == -1 {
		goto j0
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if nR != xI {
		goto j1
	}
	Fn10260(m, c+672)
	a = m.M
j1:
	*(*int32)(unsafe.Add(a, uint32(ce)+64)) = nR + 1
	Qw = *(*int32)(unsafe.Add(a, uint32(ce)+60))
	xJ = Qw + nR<<4
	aef = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(xJ))) = aef
	aeg = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	*(*int64)(unsafe.Add(a, uint32(xJ)+8)) = aeg
j2:
	base.MemoryCopy(m, c+688, ce, int32(72))
	m.G0 = dT + 16
	nS = *(*int32)(unsafe.Add(a, uint32(c)+528))
	Qx = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if nS != Qx {
		goto b6
	}
	i2 = c + 520
	Qy = m.G0
	dU = Qy - 16
	m.G0 = dU
	nT = 4
	xK = *(*int32)(unsafe.Add(a, uint32(i2)))
	Qz = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	xL = xK << 1
	if uint32(nT) < uint32(xL) {
		goto j3
	}
	nU = nT
j4:
	Fn8635(m, dU+nT, xK, Qz, nU, 8, 72)
	a = m.M
	QA = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if QA != 1 {
		goto j5
	}
	QB = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	QC = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	Fn8633(m, QB, QC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jU:
	xu = *(*int32)(unsafe.Add(a, uint32(c)+276))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+272))
	Qm = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Qm
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iY
	xv = xu * 72
	xw = iY + xv
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = xw
	if xu != 0 {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = iY
	iZ = c + 80
	xx = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	nQ = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	Qn = base.I32_div_u_s(xx-nQ, int32(72))
	if xx == nQ {
		goto j6
	}
	dS = nQ
	xy = Qn
j7:
	Fn9357(m, dS+16)
	a = m.M
	xz = dS + 56
	Qo = *(*int32)(unsafe.Add(a, uint32(xz)))
	if Qo == -1 {
		goto j8
	}
	Fn9358(m, xz)
	a = m.M
j8:
	Qp = *(*int32)(unsafe.Add(a, uint32(dS)))
	if Qp != -1 {
		goto j9
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(dS+4)))
	Qq = 0
	Qr = *(*int32)(unsafe.Add(a, _consts[19]))
	if Qq < Qr {
		goto ka
	}
	Fn8601(m, i0)
	a = m.M
P:
	xC = xy + -1
	if xC != 0 {
		dS = dS + 72
		xy = xC
		goto j7
	}
j6:
	Qs = *(*int32)(unsafe.Add(a, uint32(iZ)+8))
	if Qs == 0 {
		goto kb
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(iZ)))
	Fn12725(m, Qt)
	a = m.M
kb:
	goto aA
jT:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+268))
	gD = c + 688
	nO = c + 552
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	fe = *(*int32)(unsafe.Add(a, uint32(nO)+4))
	Qe = *(*int32)(unsafe.Add(a, uint32(nO)))
	if Qe != -2 {
		goto kc
	}
	xn = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741824 <= xn {
		nP = fe
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = xn + 1
	gE = fe
kd:
	Qg = m.G0
	ff = Qg - 48
	m.G0 = ff
	Qh = Fn1807(m, E, gE, iV)
	a = m.M
	if -1 < Qh {
		JR = 0
		goto ke
	}
	iW = Fn4125(m)
	a = m.M
	if iW == 0 {
		goto kf
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	Qj = *(*int32)(unsafe.Add(a, _consts[50]))
	if Qj == 2 {
		goto kg
	}
	Fn8564(m, ff+47)
	a = m.M
kg:
	Qk = *(*int32)(unsafe.Add(a, _consts[51]))
	if Qi == Qk {
		goto kh
	}
	Fn8565(m, ff+8, iW)
	a = m.M
ki:
	iX = ff + 8
	adT = *(*int64)(unsafe.Add(a, uint32(iX)+24))
	*(*int64)(unsafe.Add(a, uint32(gD)+32)) = adT
	adU = *(*int64)(unsafe.Add(a, uint32(iX)+16))
	*(*int64)(unsafe.Add(a, uint32(gD)+24)) = adU
	adV = *(*int64)(unsafe.Add(a, uint32(iX)+8))
	*(*int64)(unsafe.Add(a, uint32(gD)+16)) = adV
	adW = *(*int64)(unsafe.Add(a, uint32(iX)))
	*(*int64)(unsafe.Add(a, uint32(gD)+8)) = adW
	JR = 1
ke:
	*(*int64)(unsafe.Add(a, uint32(gD))) = JR
	xq = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < xq {
		goto b7
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = xr
	if xr != 0 {
		goto b7
	}
	Fn2144(m, iV)
	a = m.M
b7:
	xs = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < xs {
		goto b8
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = xt
	if xt != 0 {
		goto b8
	}
	Fn2144(m, gE)
	a = m.M
b8:
	m.G0 = ff + 48
	adX = *(*int64)(unsafe.Add(a, uint32(c)+688))
	if adX != 1 {
		goto aA
	}
	JS = *(*int64)(unsafe.Add(a, uint32(c)+720))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = JS
	JT = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = JT
	JU = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = JU
	JV = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = JV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+692)) = JV
	adY = *(*int64)(unsafe.Add(a, uint32(c)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = adY
	*(*int64)(unsafe.Add(a, uint32(c)+700)) = JU
	adZ = *(*int64)(unsafe.Add(a, uint32(c)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = adZ
	*(*int64)(unsafe.Add(a, uint32(c)+708)) = JT
	ad0 = *(*int64)(unsafe.Add(a, uint32(c)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ad0
	*(*int64)(unsafe.Add(a, uint32(c)+716)) = JS
	ad1 = *(*int64)(unsafe.Add(a, uint32(c)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ad1
	Ql = *(*int32)(unsafe.Add(a, uint32(c)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Ql
	gF = al
	goto aC
aD:
	if al == -2 {
		goto jW
	}
	if al < 1 {
		goto f
	}
	Fn12726(m, C)
	a = m.M
	goto f
jS:
	if al != -2 {
		goto kj
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= w6 {
		dR = C
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = w6 + 1
	dR = C
aF:
	xi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < xi {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = xi + 1
kk:
	gC = c + 688
	P7 = m.G0
	fd = P7 - 48
	m.G0 = fd
	P8 = Fn1807(m, aw, dR, F)
	a = m.M
	if -1 < P8 {
		JQ = 0
		goto kl
	}
	iT = Fn4125(m)
	a = m.M
	if iT == 0 {
		goto km
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	Qa = *(*int32)(unsafe.Add(a, _consts[50]))
	if Qa == 2 {
		goto kn
	}
	Fn8564(m, fd+47)
	a = m.M
kn:
	Qb = *(*int32)(unsafe.Add(a, _consts[51]))
	if P9 == Qb {
		goto ko
	}
	Fn8565(m, fd+8, iT)
	a = m.M
kp:
	iU = fd + 8
	adP = *(*int64)(unsafe.Add(a, uint32(iU)+24))
	*(*int64)(unsafe.Add(a, uint32(gC)+32)) = adP
	adQ = *(*int64)(unsafe.Add(a, uint32(iU)+16))
	*(*int64)(unsafe.Add(a, uint32(gC)+24)) = adQ
	adR = *(*int64)(unsafe.Add(a, uint32(iU)+8))
	*(*int64)(unsafe.Add(a, uint32(gC)+16)) = adR
	adS = *(*int64)(unsafe.Add(a, uint32(iU)))
	*(*int64)(unsafe.Add(a, uint32(gC)+8)) = adS
	JQ = 1
kl:
	*(*int64)(unsafe.Add(a, uint32(gC))) = JQ
	xj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < xj {
		goto b9
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = xk
	if xk != 0 {
		goto b9
	}
	Fn2144(m, F)
	a = m.M
b9:
	xl = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < xl {
		goto ca
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = xm
	if xm != 0 {
		goto ca
	}
	Fn2144(m, dR)
	a = m.M
ca:
	m.G0 = fd + 48
	Qc = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if Qc != 0 {
		goto jV
	}
	goto aD
jR:
	if wI&255 != 1 {
		goto aD
	}
	wV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < wV {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = wV + 1
kq:
	bc = c + 688
	PN = m.G0
	gB = PN - 16
	m.G0 = gB
	wW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < wW {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = wW + 1
kr:
	Fn9690(m, gB, x)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < wX {
		goto cb
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = wY
	if wY != 0 {
		goto cb
	}
	Fn2144(m, x)
	a = m.M
cb:
	iR = Fn12722(m, 48)
	a = m.M
	if iR == 0 {
		goto ks
	}
	adI = *(*int64)(unsafe.Add(a, uint32(gB)+8))
	*(*int64)(unsafe.Add(a, uint32(iR)+8)) = adI
	adJ = *(*int64)(unsafe.Add(a, uint32(gB)))
	*(*int64)(unsafe.Add(a, uint32(iR))) = adJ
	PO = 0
	adK = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(bc)+48)) = adK
	adL = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(bc)+40)) = adL
	adM = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(bc)+32)) = adM
	adN = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = adN
	adO = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = adO
	*(*int32)(unsafe.Add(a, uint32(bc)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(bc)+60)) = iR
	*(*int32)(unsafe.Add(a, uint32(bc)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(bc))) = -1
	wZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < wZ {
		goto cc
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = w0
	if w0 != 0 {
		goto cc
	}
	Fn2144(m, F)
	a = m.M
cc:
	m.G0 = gB + 16
	nK = *(*int32)(unsafe.Add(a, uint32(c)+528))
	PP = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if nK != PP {
		goto cd
	}
	iS = c + 520
	PQ = m.G0
	dQ = PQ - 16
	m.G0 = dQ
	nL = 4
	w1 = *(*int32)(unsafe.Add(a, uint32(iS)))
	PR = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	w2 = w1 << 1
	if uint32(nL) < uint32(w2) {
		goto kt
	}
	nM = nL
ku:
	Fn8635(m, dQ+nL, w1, PR, nM, 8, 72)
	a = m.M
	PS = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if PS != 1 {
		goto kv
	}
	PT = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	PU = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	Fn8633(m, PT, PU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ks:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	PW = *(*int32)(unsafe.Add(a, uint32(c)+524))
	w3 = 72
	base.MemoryCopy(m, PW+nK*w3, c+688, w3)
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = nK + 1
	if al == -2 {
		goto kw
	}
	if 4294967293 < uint32(al+-1) {
		goto h
	}
	Fn12726(m, C)
	a = m.M
	goto h
kt:
	nM = w2
	goto ku
kv:
	PV = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	*(*int32)(unsafe.Add(a, uint32(iS))) = nM
	*(*int32)(unsafe.Add(a, uint32(iS)+4)) = PV
	m.G0 = dQ + 16
	goto cd
kw:
	w4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < w4 {
		goto h
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = w5
	if w5 != 0 {
		goto h
	}
	Fn2144(m, C)
	a = m.M
	goto h
kj:
	PX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if PX == 0 {
		goto kx
	}
	w7 = Fn3049(m, C, fc)
	a = m.M
	if w7 == 0 {
		goto ky
	}
	dR = w7
	goto aF
kx:
	if uint32(fc+-2) < 62 {
		goto kz
	}
	w8 = Fn3049(m, C, fc)
	a = m.M
	if w8 != 0 {
		xh = w8
		goto ce
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ky:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kA:
	dR = xh
	goto aF
kB:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	goto kA
kz:
	PY = 0
	w9 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = PY
	if w9 != 0 {
		bd = w9
		goto i
	}
	PZ = 0
	xa = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = PZ
	if xa != 0 {
		bd = xa
		goto i
	}
	P0 = 0
	xb = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = P0
	if xb != 0 {
		bd = xb
		goto i
	}
	P1 = 0
	xc = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = P1
	if xc != 0 {
		bd = xc
		goto i
	}
	P2 = 0
	xd = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = P2
	if xd != 0 {
		bd = xd
		goto i
	}
	P3 = 0
	xe = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = P3
	if xe != 0 {
		bd = xe
		goto i
	}
	P4 = 0
	xf = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = P4
	if xf != 0 {
		bd = xf
		goto i
	}
	P5 = 0
	xg = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = P5
	if xg != 0 {
		bd = xg
		goto i
	}
	nN = Fn12722(m, 40)
	a = m.M
	if nN == 0 {
		goto kB
	}
	Fn11346(m, nN)
	a = m.M
	bd = nN
i:
	P6 = Fn11347(m, bd, C, fc, 0)
	a = m.M
	Fn11297(m, bd)
	a = m.M
	xh = P6
	goto ce
ko:
	Fn8570(m, iT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
km:
	Fn8566(m, fd+8)
	a = m.M
	goto kp
aE:
	gE = nP
	goto kd
kc:
	xo = *(*int32)(unsafe.Add(a, uint32(nO)+8))
	if Qd&255 == 0 {
		goto kC
	}
	xp = Fn3049(m, fe, xo)
	a = m.M
	if xp != 0 {
		nP = xp
		goto aE
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kC:
	Qf = Fn10346(m, fe, xo)
	a = m.M
	nP = Qf
	goto aE
kh:
	Fn8570(m, iW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kf:
	Fn8566(m, ff+8)
	a = m.M
	goto ki
j9:
	Fn9645(m, dS)
	a = m.M
	goto P
ka:
	xA = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < xA {
		goto P
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = xB
	if xB != 0 {
		goto P
	}
	Fn2144(m, i0)
	a = m.M
	goto P
kD:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j0:
	i1 = Fn12722(m, 48)
	a = m.M
	if i1 == 0 {
		goto kD
	}
	aeh = *(*int64)(unsafe.Add(a, uint32(dT)+8))
	*(*int64)(unsafe.Add(a, uint32(i1)+8)) = aeh
	aei = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(i1))) = aei
	*(*int32)(unsafe.Add(a, uint32(ce)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(ce)+60)) = i1
	*(*int32)(unsafe.Add(a, uint32(ce)+56)) = 3
	goto j2
b6:
	nV = 72
	QE = *(*int32)(unsafe.Add(a, uint32(c)+524))
	base.MemoryCopy(m, QE+nS*nV, c+688, nV)
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = nS + 1
	xM = xD + -72
	if xM == 0 {
		yk = xw
		goto b1
	}
	am = am + nV
	xD = xM
	goto jY
j3:
	nU = xL
	goto j4
j5:
	QD = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	*(*int32)(unsafe.Add(a, uint32(i2))) = nU
	*(*int32)(unsafe.Add(a, uint32(i2)+4)) = QD
	m.G0 = dU + 16
	goto b6
O:
	goto jP
jO:
	xP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < xP {
		goto O
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = xQ
	if xQ != 0 {
		goto O
	}
	Fn2144(m, C)
	a = m.M
	goto O
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n1
	i6 = c + 80
	x4 = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	QT = base.I32_div_u_s(x4-n2, int32(72))
	if x4 == n2 {
		goto kE
	}
	dX = n2
	x5 = QT
kF:
	Fn9357(m, dX+16)
	a = m.M
	x6 = dX + 56
	QU = *(*int32)(unsafe.Add(a, uint32(x6)))
	if QU == -1 {
		goto kG
	}
	Fn9358(m, x6)
	a = m.M
kG:
	QV = *(*int32)(unsafe.Add(a, uint32(dX)))
	if QV != -1 {
		goto kH
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	QW = 0
	QX = *(*int32)(unsafe.Add(a, _consts[19]))
	if QW < QX {
		goto kI
	}
	Fn8601(m, i7)
	a = m.M
Q:
	x9 = x5 + -1
	if x9 != 0 {
		dX = dX + 72
		x5 = x9
		goto kF
	}
kE:
	QY = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	if QY == 0 {
		goto kJ
	}
	QZ = *(*int32)(unsafe.Add(a, uint32(i6)))
	Fn12725(m, QZ)
	a = m.M
kJ:
	ya = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ya {
		goto cf
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = yb
	if yb != 0 {
		goto cf
	}
	Fn2144(m, F)
	a = m.M
cf:
	yc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < yc {
		goto x
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = yd
	if yd == 0 {
		goto bZ
	}
	goto x
jG:
	n1 = an + 72
	goto aB
kK:
	n1 = xT
	goto aB
kL:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jI:
	i4 = Fn12722(m, 48)
	a = m.M
	if i4 == 0 {
		goto kL
	}
	aeC = *(*int64)(unsafe.Add(a, uint32(dV)+8))
	*(*int64)(unsafe.Add(a, uint32(i4)+8)) = aeC
	aeD = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(i4))) = aeD
	*(*int32)(unsafe.Add(a, uint32(cf)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(cf)+60)) = i4
	*(*int32)(unsafe.Add(a, uint32(cf)+56)) = 3
	goto jK
b3:
	n0 = 72
	QS = *(*int32)(unsafe.Add(a, uint32(c)+524))
	base.MemoryCopy(m, QS+nX*n0, c+616, n0)
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = nX + 1
	x3 = xU + -72
	if x3 != 0 {
		an = an + n0
		xU = x3
		goto jF
	}
	goto kK
jL:
	nZ = x2
	goto jM
jN:
	QR = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	*(*int32)(unsafe.Add(a, uint32(i5))) = nZ
	*(*int32)(unsafe.Add(a, uint32(i5)+4)) = QR
	m.G0 = dW + 16
	goto b3
kH:
	Fn9645(m, dX)
	a = m.M
	goto Q
kI:
	x7 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < x7 {
		goto Q
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = x8
	if x8 != 0 {
		goto Q
	}
	Fn2144(m, i7)
	a = m.M
	goto Q
jB:
	Fn9645(m, dY)
	a = m.M
	goto N
jC:
	yo = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < yo {
		goto N
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = yp
	if yp != 0 {
		goto N
	}
	Fn2144(m, i9)
	a = m.M
	goto N
jx:
	yr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < yr {
		goto f
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ys
	if ys != 0 {
		goto f
	}
	goto b0
az:
	Ry = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if Ry == 0 {
		goto kM
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(e)+528))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Rz
	aeS = *(*int64)(unsafe.Add(a, uint32(e)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aeS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	yF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < yF {
		goto cg
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = yG
	if yG != 0 {
		goto cg
	}
	Fn2144(m, T)
	a = m.M
cg:
	ob = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if ob == 0 {
		goto kN
	}
	yH = ob << 3
	if yH+ob != -17 {
		RA = *(*int32)(unsafe.Add(a, uint32(e)+200))
		Fn12726(m, RA-yH+-8)
		a = m.M
	}
kN:
	yI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < yI {
		goto ch
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = yJ
	if yJ != 0 {
		goto ch
	}
	Fn2144(m, af)
	a = m.M
ch:
	yK = *(*int32)(unsafe.Add(a, uint32(e)+344))
	yL = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if yL == 0 {
		goto kO
	}
	yM = yL
	oc = yK
kP:
	jj = *(*int32)(unsafe.Add(a, uint32(oc)))
	RB = 0
	RC = *(*int32)(unsafe.Add(a, _consts[19]))
	if RB < RC {
		goto kQ
	}
	Fn8601(m, jj)
	a = m.M
aG:
	yP = yM + -1
	if yP != 0 {
		yM = yP
		oc = oc + 4
		goto kP
	}
kO:
	RD = *(*int32)(unsafe.Add(a, uint32(e)+340))
	if RD != 0 {
		Fn12726(m, yK)
		a = m.M
	}
kR:
	if ad == 0 {
		goto aH
	}
	zu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zu {
		goto aH
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zv
	if zv != 0 {
		goto aH
	}
	Fn2144(m, ad)
	a = m.M
aH:
	if ae == 0 {
		X = e
		goto b
	}
	zw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < zw {
		X = e
		goto b
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = zx
	if zx != 0 {
		X = e
		goto b
	}
	zU = e
	zV = ae
	goto a8
jq:
	Rr = *(*int32)(unsafe.Add(a, uint32(e)+628))
	n6 = *(*int32)(unsafe.Add(a, uint32(e)+624))
	Rs = *(*int32)(unsafe.Add(a, uint32(e)+620))
	*(*int32)(unsafe.Add(a, uint32(e)+696)) = Rs
	*(*int32)(unsafe.Add(a, uint32(e)+688)) = n6
	*(*int32)(unsafe.Add(a, uint32(e)+692)) = n6
	yD = 72
	*(*int32)(unsafe.Add(a, uint32(e)+700)) = n6 + Rr*yD
	fh = e + 520
	jg = e + 688
	yE = *(*int32)(unsafe.Add(a, uint32(jg)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	n8 = yE - n7
	n9 = base.I32_div_u_s(n8, yD)
	Rt = *(*int32)(unsafe.Add(a, uint32(fh)))
	jh = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	if uint32(n9) <= uint32(Rt-jh) {
		goto kS
	}
	Fn8631(m, fh, jh, n9, 8, 72)
	a = m.M
	Ru = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	ji = Ru
kT:
	if n8 == 0 {
		oa = ji
		goto ci
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	base.MemoryCopy(m, Rv+ji*72, n7, n8)
	oa = ji
ci:
	*(*int32)(unsafe.Add(a, uint32(fh)+8)) = oa + n9
	Rw = *(*int32)(unsafe.Add(a, uint32(jg)+8))
	if Rw == 0 {
		goto kU
	}
	Rx = *(*int32)(unsafe.Add(a, uint32(jg)))
	Fn12725(m, Rx)
	a = m.M
kU:
	goto az
jp:
	jb = *(*int32)(unsafe.Add(a, uint32(e)+620))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = jb
	Re = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(Re)+87)))
	if Rf&32 != 0 {
		goto kV
	}
	yy = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < yy {
		goto kW
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = yy + 1
kW:
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = jb
	Rg = m.G0
	be = Rg - 32
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(be))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 19576592
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = e + 264
	J0 = 32
	*(*int64)(unsafe.Add(a, uint32(be)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(J0)%64) | base.I64_extend_i32_u(be+8)
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(J0)%64) | base.I64_extend_i32_u(be)
	Fn8594(m, 16780435, be+16, 19576872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kV:
	gG = e + 688
	Rh = m.G0
	fg = Rh - 48
	m.G0 = fg
	Ri = Fn1840(m, af, jb)
	a = m.M
	if -1 < Ri {
		J1 = 0
		goto kX
	}
	jc = Fn4125(m)
	a = m.M
	if jc == 0 {
		goto kY
	}
	Rj = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	Rk = *(*int32)(unsafe.Add(a, _consts[50]))
	if Rk == 2 {
		goto kZ
	}
	Fn8564(m, fg+47)
	a = m.M
kZ:
	Rl = *(*int32)(unsafe.Add(a, _consts[51]))
	if Rj == Rl {
		goto k0
	}
	Fn8565(m, fg+8, jc)
	a = m.M
k1:
	jd = fg + 8
	aeJ = *(*int64)(unsafe.Add(a, uint32(jd)+24))
	*(*int64)(unsafe.Add(a, uint32(gG)+32)) = aeJ
	aeK = *(*int64)(unsafe.Add(a, uint32(jd)+16))
	*(*int64)(unsafe.Add(a, uint32(gG)+24)) = aeK
	aeL = *(*int64)(unsafe.Add(a, uint32(jd)+8))
	*(*int64)(unsafe.Add(a, uint32(gG)+16)) = aeL
	aeM = *(*int64)(unsafe.Add(a, uint32(jd)))
	*(*int64)(unsafe.Add(a, uint32(gG)+8)) = aeM
	J1 = 1
kX:
	*(*int64)(unsafe.Add(a, uint32(gG))) = J1
	m.G0 = fg + 48
	aeN = *(*int64)(unsafe.Add(a, uint32(e)+688))
	if aeN != 1 {
		goto k2
	}
	J2 = *(*int64)(unsafe.Add(a, uint32(e)+720))
	*(*int64)(unsafe.Add(a, uint32(e)+288)) = J2
	J3 = *(*int64)(unsafe.Add(a, uint32(e)+712))
	*(*int64)(unsafe.Add(a, uint32(e)+280)) = J3
	J4 = *(*int64)(unsafe.Add(a, uint32(e)+704))
	*(*int64)(unsafe.Add(a, uint32(e)+272)) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(e)+696))
	*(*int64)(unsafe.Add(a, uint32(e)+264)) = J5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+692)) = J5
	aeO = *(*int64)(unsafe.Add(a, uint32(e)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aeO
	*(*int64)(unsafe.Add(a, uint32(e)+700)) = J4
	aeP = *(*int64)(unsafe.Add(a, uint32(e)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aeP
	*(*int64)(unsafe.Add(a, uint32(e)+708)) = J3
	aeQ = *(*int64)(unsafe.Add(a, uint32(e)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aeQ
	*(*int64)(unsafe.Add(a, uint32(e)+716)) = J2
	aeR = *(*int64)(unsafe.Add(a, uint32(e)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aeR
	Rm = *(*int32)(unsafe.Add(a, uint32(e)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Rm
	Rn = 0
	je = *(*int32)(unsafe.Add(a, uint32(e+80)))
	Ro = *(*int32)(unsafe.Add(a, _consts[19]))
	if Rn < Ro {
		goto k3
	}
	Fn8601(m, je)
	a = m.M
k4:
	bg = e
	d2 = ad
	d3 = ae
	d4 = T
	d5 = af
	goto w
k0:
	Fn8570(m, jc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kY:
	Fn8566(m, fg+8)
	a = m.M
	goto k1
k2:
	Rp = 0
	jf = *(*int32)(unsafe.Add(a, uint32(e+80)))
	Rq = *(*int32)(unsafe.Add(a, _consts[19]))
	if Rp < Rq {
		goto k5
	}
	Fn8601(m, jf)
	a = m.M
k6:
	goto az
k3:
	yz = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < yz {
		goto cj
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = yA
	if yA != 0 {
		goto cj
	}
	Fn2144(m, je)
	a = m.M
cj:
	goto k4
k5:
	yB = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < yB {
		goto ck
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = yC
	if yC != 0 {
		goto ck
	}
	Fn2144(m, jf)
	a = m.M
ck:
	goto k6
kS:
	if yE == n7 {
		oa = jh
		goto ci
	}
	ji = jh
	goto kT
kM:
	yQ = e + 688
	od = e + 340
	yR = 19576888
	RE = m.G0
	bf = RE - 48
	m.G0 = bf
	RF = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(od)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = gH
	of = Fn2567(m, gH)
	a = m.M
	if of == 0 {
		goto k7
	}
	if gH == 0 {
		goto k8
	}
	yS = gH << 2
	og = yS
	oh = of + 16
	jk = 0
	oi = oe
k9:
	if og != 0 {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = jk
	yV = jk
lb:
	if gH != yV {
		goto lc
	}
k8:
	yW = 0
	*(*int32)(unsafe.Add(a, uint32(yQ))) = yW
	*(*int32)(unsafe.Add(a, uint32(yQ)+4)) = of
	if RF == yW {
		goto ld
	}
	Fn12725(m, oe)
	a = m.M
ld:
	m.G0 = bf + 48
	RI = *(*int32)(unsafe.Add(a, uint32(e)+688))
	if RI != 1 {
		goto le
	}
	J6 = *(*int64)(unsafe.Add(a, uint32(e)+720))
	*(*int64)(unsafe.Add(a, uint32(e)+288)) = J6
	J7 = *(*int64)(unsafe.Add(a, uint32(e)+712))
	*(*int64)(unsafe.Add(a, uint32(e)+280)) = J7
	J8 = *(*int64)(unsafe.Add(a, uint32(e)+704))
	*(*int64)(unsafe.Add(a, uint32(e)+272)) = J8
	J9 = *(*int64)(unsafe.Add(a, uint32(e)+696))
	*(*int64)(unsafe.Add(a, uint32(e)+264)) = J9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+692)) = J9
	aeT = *(*int64)(unsafe.Add(a, uint32(e)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aeT
	*(*int64)(unsafe.Add(a, uint32(e)+700)) = J8
	aeU = *(*int64)(unsafe.Add(a, uint32(e)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aeU
	*(*int64)(unsafe.Add(a, uint32(e)+708)) = J7
	aeV = *(*int64)(unsafe.Add(a, uint32(e)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aeV
	*(*int64)(unsafe.Add(a, uint32(e)+716)) = J6
	aeW = *(*int64)(unsafe.Add(a, uint32(e)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aeW
	RJ = *(*int32)(unsafe.Add(a, uint32(e)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = RJ
	yX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < yX {
		goto cl
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = yY
	if yY != 0 {
		goto cl
	}
	Fn2144(m, T)
	a = m.M
cl:
	RK = *(*int32)(unsafe.Add(a, uint32(e)+200))
	ol = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if ol == 0 {
		goto cm
	}
	yZ = ol << 3
	if yZ+ol == -17 {
		goto cm
	}
	Fn12725(m, RK-yZ+-8)
	a = m.M
cm:
	om = e + 520
	y0 = *(*int32)(unsafe.Add(a, uint32(om)+4))
	y1 = *(*int32)(unsafe.Add(a, uint32(om)+8))
	if y1 == 0 {
		goto lf
	}
	y2 = y1
	dZ = y0
lg:
	Fn9357(m, dZ+16)
	a = m.M
	y3 = dZ + 56
	RL = *(*int32)(unsafe.Add(a, uint32(y3)))
	if RL == -1 {
		goto lh
	}
	Fn9358(m, y3)
	a = m.M
lh:
	RM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if RM != -1 {
		goto li
	}
	jl = *(*int32)(unsafe.Add(a, uint32(dZ+4)))
	RN = 0
	RO = *(*int32)(unsafe.Add(a, _consts[19]))
	if RN < RO {
		goto lj
	}
	Fn8601(m, jl)
	a = m.M
R:
	y6 = y2 + -1
	if y6 != 0 {
		y2 = y6
		dZ = dZ + 72
		goto lg
	}
lf:
	RP = *(*int32)(unsafe.Add(a, uint32(om)))
	if RP == 0 {
		goto lk
	}
	Fn12725(m, y0)
	a = m.M
lk:
	y7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < y7 {
		bz = e
		bA = ad
		bB = ae
		goto n
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = y8
	if y8 != 0 {
		bz = e
		bA = ad
		bB = ae
		goto n
	}
	Fn2144(m, af)
	a = m.M
	bz = e
	bA = ad
	bB = ae
	goto n
kQ:
	yN = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < yN {
		goto aG
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = yO
	if yO != 0 {
		goto aG
	}
	Fn2144(m, jj)
	a = m.M
	goto aG
lc:
	Fn8840(m, bf, bf+4, 19579554, 223, yR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k7:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ll:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = oj
	if ok == oe+yS {
		yV = oj
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	RH = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = RH
	Fn8859(m, bf+8)
	a = m.M
	Fn8594(m, 19579444, 221, yR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
la:
	RG = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = RG
	yT = 4
	oj = jk + 1
	ok = oi + yT
	yU = og + -4
	if yU != 0 {
		og = yU
		oh = oh + yT
		jk = oj
		oi = ok
		goto k9
	}
	goto ll
le:
	y9 = e + 616
	RQ = *(*int32)(unsafe.Add(a, uint32(e)+692))
	jm = Fn2567(m, 2)
	a = m.M
	if jm != 0 {
		goto lm
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
li:
	Fn9645(m, dZ)
	a = m.M
	goto R
lj:
	y4 = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < y4 {
		goto R
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = y5
	if y5 != 0 {
		goto R
	}
	Fn2144(m, jl)
	a = m.M
	goto R
ln:
	RR = *(*int32)(unsafe.Add(a, uint32(e)+616))
	if RR != 1 {
		goto lo
	}
	Ka = *(*int64)(unsafe.Add(a, uint32(e)+648))
	*(*int64)(unsafe.Add(a, uint32(e)+288)) = Ka
	Kb = *(*int64)(unsafe.Add(a, uint32(e)+640))
	*(*int64)(unsafe.Add(a, uint32(e)+280)) = Kb
	Kc = *(*int64)(unsafe.Add(a, uint32(e)+632))
	*(*int64)(unsafe.Add(a, uint32(e)+272)) = Kc
	Kd = *(*int64)(unsafe.Add(a, uint32(e)+624))
	*(*int64)(unsafe.Add(a, uint32(e)+264)) = Kd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+692)) = Kd
	aeX = *(*int64)(unsafe.Add(a, uint32(e)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aeX
	*(*int64)(unsafe.Add(a, uint32(e)+700)) = Kc
	aeY = *(*int64)(unsafe.Add(a, uint32(e)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aeY
	*(*int64)(unsafe.Add(a, uint32(e)+708)) = Kb
	aeZ = *(*int64)(unsafe.Add(a, uint32(e)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aeZ
	*(*int64)(unsafe.Add(a, uint32(e)+716)) = Ka
	ae0 = *(*int64)(unsafe.Add(a, uint32(e)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ae0
	RS = *(*int32)(unsafe.Add(a, uint32(e)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = RS
	za = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < za {
		goto cn
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = zb
	if zb != 0 {
		goto cn
	}
	Fn2144(m, T)
	a = m.M
cn:
	RT = *(*int32)(unsafe.Add(a, uint32(e)+200))
	on = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if on == 0 {
		goto co
	}
	zc = on << 3
	if zc+on == -17 {
		goto co
	}
	Fn12725(m, RT-zc+-8)
	a = m.M
co:
	oo = e + 520
	zd = *(*int32)(unsafe.Add(a, uint32(oo)+4))
	ze = *(*int32)(unsafe.Add(a, uint32(oo)+8))
	if ze == 0 {
		goto lp
	}
	zf = ze
	d0 = zd
lq:
	Fn9357(m, d0+16)
	a = m.M
	zg = d0 + 56
	RU = *(*int32)(unsafe.Add(a, uint32(zg)))
	if RU == -1 {
		goto lr
	}
	Fn9358(m, zg)
	a = m.M
lr:
	RV = *(*int32)(unsafe.Add(a, uint32(d0)))
	if RV != -1 {
		goto ls
	}
	jn = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	RW = 0
	RX = *(*int32)(unsafe.Add(a, _consts[19]))
	if RW < RX {
		goto lt
	}
	Fn8601(m, jn)
	a = m.M
S:
	zj = zf + -1
	if zj != 0 {
		zf = zj
		d0 = d0 + 72
		goto lq
	}
lp:
	RY = *(*int32)(unsafe.Add(a, uint32(oo)))
	if RY == 0 {
		goto lu
	}
	Fn12725(m, zd)
	a = m.M
lu:
	bz = e
	bA = ad
	bB = ae
	goto n
lm:
	*(*int32)(unsafe.Add(a, uint32(jm)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(jm)+16)) = RQ
	*(*int32)(unsafe.Add(a, uint32(y9)+4)) = jm
	*(*int32)(unsafe.Add(a, uint32(y9))) = 0
	goto ln
lo:
	RZ = *(*int32)(unsafe.Add(a, uint32(e)+620))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = RZ
	zk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < zk {
		goto cp
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = zl
	if zl != 0 {
		goto cp
	}
	Fn2144(m, T)
	a = m.M
cp:
	R0 = *(*int32)(unsafe.Add(a, uint32(e)+200))
	op = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if op == 0 {
		goto cq
	}
	zm = op << 3
	if zm+op == -17 {
		goto cq
	}
	Fn12725(m, R0-zm+-8)
	a = m.M
cq:
	oq = e + 520
	zn = *(*int32)(unsafe.Add(a, uint32(oq)+4))
	zo = *(*int32)(unsafe.Add(a, uint32(oq)+8))
	if zo == 0 {
		goto lv
	}
	zp = zo
	d1 = zn
lw:
	Fn9357(m, d1+16)
	a = m.M
	zq = d1 + 56
	R1 = *(*int32)(unsafe.Add(a, uint32(zq)))
	if R1 == -1 {
		goto lx
	}
	Fn9358(m, zq)
	a = m.M
lx:
	R2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if R2 != -1 {
		goto ly
	}
	jo = *(*int32)(unsafe.Add(a, uint32(d1+4)))
	R3 = 0
	R4 = *(*int32)(unsafe.Add(a, _consts[19]))
	if R3 < R4 {
		goto lz
	}
	Fn8601(m, jo)
	a = m.M
T:
	zt = zp + -1
	if zt != 0 {
		zp = zt
		d1 = d1 + 72
		goto lw
	}
lv:
	R5 = *(*int32)(unsafe.Add(a, uint32(oq)))
	if R5 == 0 {
		goto lA
	}
	Fn12725(m, zn)
	a = m.M
lA:
	goto kR
ls:
	Fn9645(m, d0)
	a = m.M
	goto S
lt:
	zh = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < zh {
		goto S
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = zi
	if zi != 0 {
		goto S
	}
	Fn2144(m, jn)
	a = m.M
	goto S
ly:
	Fn9645(m, d1)
	a = m.M
	goto T
lz:
	zr = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < zr {
		goto T
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = zs
	if zs != 0 {
		goto T
	}
	Fn2144(m, jo)
	a = m.M
	goto T
jl:
	Fn9645(m, d6)
	a = m.M
	goto M
jm:
	zF = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < zF {
		goto M
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = zG
	if zG != 0 {
		goto M
	}
	Fn2144(m, jp)
	a = m.M
	goto M
eV:
	zN = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < zN {
		goto ao
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = zO
	if zO != 0 {
		goto ao
	}
	Fn2144(m, jq)
	a = m.M
	goto ao
cr:
	abl = m.G0
	cO = abl - 32
	m.G0 = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = 19590536
	abm = 1
	*(*uint16)(unsafe.Add(a, uint32(cO)+28)) = uint16(abm)
	*(*int32)(unsafe.Add(a, uint32(cO)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(cO)+20)) = cO + 12
	Fn11145(m, cO+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	I3 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < I3 {
		goto cs
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = I4
	if I4 != 0 {
		goto cs
	}
	Fn2144(m, hA)
	a = m.M
cs:
	if r8 != 0 {
		bI = lG
		goto t
	}
	a5 = lG
	goto D
a5:
	ET = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if ET == 0 {
		goto lB
	}
	aiV = *(*int64)(unsafe.Add(a, uint32(d)+240))
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = aiV
	aiW = *(*int64)(unsafe.Add(a, uint32(d)+232))
	*(*int64)(unsafe.Add(a, uint32(d)+296)) = aiW
	aiX = *(*int64)(unsafe.Add(a, uint32(d)+224))
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = aiX
	aiY = *(*int64)(unsafe.Add(a, uint32(d)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = aiY
	aiZ = *(*int64)(unsafe.Add(a, uint32(d)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = aiZ
	ai0 = *(*int64)(unsafe.Add(a, uint32(d)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = ai0
	*(*uint8)(unsafe.Add(a, uint32(d)+316)) = uint8(g1)
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = d + 68
	X5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	switch X5 {
	default:
	case 1:
		goto lC
	case 2:
		goto lD
	}
	EU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	qw = *(*int32)(unsafe.Add(a, uint32(EU)))
	EV = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741824 <= EV {
		g2 = qw
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(qw))) = EV + 1
	X6 = *(*int32)(unsafe.Add(a, uint32(EU)))
	g2 = X6
lE:
	qx = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = qx
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = qx
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = g2
	X7 = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	if qx != X7 {
		goto ct
	}
	qy = d + 708
	g3 = d + 696
	fJ = d + 632
	EW = d + 748
	EX = g2
	eu = qu
	kB = qv
	cs = kA
lF:
	X8 = *(*int32)(unsafe.Add(a, uint32(d)+484))
	if X8 == -1 {
		goto lG
	}
	qz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+616)) = qz
	*(*int32)(unsafe.Add(a, uint32(d)+688)) = qz
	X9 = Fn1785(m, EX, d+476, d+616, d+688, qz)
	a = m.M
	if X9 == 0 {
		goto lH
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(d)+484))
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = Ya + -1
	L = *(*int32)(unsafe.Add(a, uint32(d)+616))
	EY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < EY {
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = EY + 1
lI:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+688))
	EZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < EZ {
		goto lJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = EZ + 1
lJ:
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = L
	Fn10343(m, d+688, d+456, 1, 0)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+700))
	fK = *(*int32)(unsafe.Add(a, uint32(d)+692))
	qA = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if qA != -1 {
		goto lK
	}
	Yb = base.B2i32(fK == -2)
	if Yb == 0 {
		goto lL
	}
	Fn9641(m, d+688, U)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(d)+696))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+692))
	kC = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if kC == -1 {
		goto lM
	}
	ai1 = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = ai1
	ai2 = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+624)) = ai2
	Yc = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+632)) = Yc
	qB = *(*int32)(unsafe.Add(a, uint32(d)+704))
	qC = *(*int32)(unsafe.Add(a, uint32(d)+700))
	E0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < E0 {
		gb = qB
		gc = kC
		gd = ct
		ge = qC
		gf = cu
		goto aI
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = E1
	if E1 != 0 {
		gb = qB
		gc = kC
		gd = ct
		ge = qC
		gf = cu
		goto aI
	}
	Fn2144(m, U)
	a = m.M
	gb = qB
	gc = kC
	gd = ct
	ge = qC
	gf = cu
aI:
	HT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < HT {
		goto cu
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = HU
	if HU != 0 {
		goto cu
	}
	Fn2144(m, aj)
	a = m.M
cu:
	HV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < HV {
		goto cv
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = HW
	if HW != 0 {
		goto cv
	}
	Fn2144(m, L)
	a = m.M
cv:
	rM = *(*int32)(unsafe.Add(a, uint32(d)+472))
	HX = *(*int32)(unsafe.Add(a, uint32(rM)))
	if 1073741823 < HX {
		goto cw
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(rM))) = HY
	if HY != 0 {
		goto cw
	}
	Fn2144(m, rM)
	a = m.M
cw:
	rN = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if rN == 0 {
		ht = gb
		hu = gc
		hv = gd
		hw = ge
		hx = gf
		goto U
	}
	HZ = rN << 3
	if HZ+rN == -17 {
		ht = gb
		hu = gc
		hv = gd
		hw = ge
		hx = gf
		goto U
	}
	H0 = HZ
	H1 = gb
	H2 = gc
	H3 = gd
	H4 = ge
	H5 = gf
lN:
	aaG = *(*int32)(unsafe.Add(a, uint32(d)+264))
	Fn12726(m, aaG-H0+-8)
	a = m.M
	ht = H1
	hu = H2
	hv = H3
	hw = H4
	hx = H5
U:
	aaH = *(*int32)(unsafe.Add(a, uint32(d)+632))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = aaH
	ak4 = *(*int64)(unsafe.Add(a, uint32(d)+624))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = ak4
	ak5 = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = ak5
	rO = ht
	lv = hu
	rP = hv
	rQ = hw
	rR = hx
cx:
	ak6 = *(*int64)(unsafe.Add(a, uint32(d)+520))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = ak6
	ak7 = *(*int64)(unsafe.Add(a, uint32(d)+528))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = ak7
	aaI = *(*int32)(unsafe.Add(a, uint32(d)+536))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aaI
	if lv != -1 {
		IB = rO
		IC = lv
		ID = rP
		IE = rQ
		IF = rR
		goto cy
	}
lB:
	aaJ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aaJ == 0 {
		goto lO
	}
	aaK = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aaK
	ak8 = *(*int64)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = ak8
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	H6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < H6 {
		goto cz
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = H7
	if H7 != 0 {
		goto cz
	}
	Fn2144(m, cr)
	a = m.M
cz:
	H8 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	H9 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if H9 == 0 {
		goto lP
	}
	Ia = H9
	rS = H8
lQ:
	lw = *(*int32)(unsafe.Add(a, uint32(rS)))
	aaL = 0
	aaM = *(*int32)(unsafe.Add(a, _consts[19]))
	if aaL < aaM {
		goto lR
	}
	Fn8601(m, lw)
	a = m.M
aJ:
	Id = Ia + -1
	if Id != 0 {
		Ia = Id
		rS = rS + 4
		goto lQ
	}
lP:
	aaN = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aaN != 0 {
		Fn12726(m, H8)
		a = m.M
	}
lS:
	aa4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(aa4) < 2 {
		X = d
		goto b
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Ix = *(*int32)(unsafe.Add(a, uint32(r2)))
	if 1073741823 < Ix {
		goto cA
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(r2))) = Iy
	if Iy != 0 {
		goto cA
	}
	Fn2144(m, r2)
	a = m.M
cA:
	lA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if lA == 0 {
		X = d
		goto b
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < Iz {
		X = d
		goto b
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = IA
	if IA != 0 {
		X = d
		goto b
	}
	Jf = d
	Jg = lA
	goto a2
lT:
	B = f
	d = b
	qu = aE
	cr = ax
	g1 = Sg
	qv = aF
	kA = aG
	goto a5
ex:
	z5 = z4
	goto ey
ez:
	z6 = 0
	goto eA
eB:
	z7 = gJ
	goto eC
e:
	ES = v + 76
	if ES != Sh {
		v = ES
		Q = aE
		K = aF
		G = aG
		goto ev
	}
	goto lT
c:
	EQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < EQ {
		aE = Y
		aF = Z
		aG = aa
		goto e
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ER
	if ER != 0 {
		aE = Y
		aF = Z
		aG = aa
		goto e
	}
	Fn2144(m, D)
	a = m.M
	aE = Y
	aF = Z
	aG = aa
	goto e
al:
	Su = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if Su != 1 {
		goto aK
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if cl == 0 {
		goto aK
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Sv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch Sv {
	default:
	case 1:
		goto lU
	case 2:
		goto lV
	}
	d8 = b + 616
	SG = *(*int32)(unsafe.Add(a, uint32(oD)))
	SH = m.G0
	aW = SH - 64
	m.G0 = aW
	fk = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	Af = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Af {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = Af + 1
lW:
	Ag = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = Ag
	oG = Fn1799(m, SG, fk, aW+12)
	a = m.M
	if oG < Ag {
		goto lX
	}
	SI = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if oG != 0 {
		goto lY
	}
	Ah = 0
lZ:
	jv = Ah
cB:
	Ai = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Ai {
		goto cC
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = Aj
	if Aj != 0 {
		goto cC
	}
	Fn2144(m, fk)
	a = m.M
cC:
	if -1 < oG {
		goto l0
	}
	jw = aW + 24
	afk = *(*int64)(unsafe.Add(a, uint32(jw)+24))
	*(*int64)(unsafe.Add(a, uint32(d8)+32)) = afk
	afl = *(*int64)(unsafe.Add(a, uint32(jw)+16))
	*(*int64)(unsafe.Add(a, uint32(d8)+24)) = afl
	afm = *(*int64)(unsafe.Add(a, uint32(jw)+8))
	*(*int64)(unsafe.Add(a, uint32(d8)+16)) = afm
	afn = *(*int64)(unsafe.Add(a, uint32(jw)))
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = afn
	oJ = 1
cD:
	*(*int32)(unsafe.Add(a, uint32(d8))) = oJ
	m.G0 = aW + 64
	SO = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if SO != 0 {
		goto l1
	}
	SP = *(*int32)(unsafe.Add(a, uint32(b)+620))
	jx = SP
cE:
	if jx != 0 {
		oK = -1
		oL = jx
		oM = cl
		goto aL
	}
aK:
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+72)))
	switch SQ {
	case 0, 1, 3:
		goto l2
	default:
		aE = Q
		aF = K
		aG = G
		goto e
	case 5:
		goto l3
	}
eD:
	Sp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Sq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	oC = Sq
	z8 = Sp
	goto eE
eF:
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = 0
	Ss = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if Ss == 0 {
		goto al
	}
	Fn10450(m, b+688, b+472, Si)
	a = m.M
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if Aa == -2 {
		goto al
	}
	ae9 = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae9
	afa = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = afa
	afb = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = afb
	St = *(*int32)(unsafe.Add(a, uint32(cj)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = St
	Bm = Aa
	goto eG
l4:
	Fn8594(m, 19779544, 81, 19576744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10342(m, b+120, jM)
	a = m.M
	Bj = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < Bj {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(oA))) = Bj + 1
l5:
	ago = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(ao)+32)) = ago
	agp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = agp
	agq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = agq
	agr = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = agr
	ags = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(ao))) = ags
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Ua = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o6 != Ua {
		goto cF
	}
	jN = b + 68
	Ub = m.G0
	eg = Ub - 16
	m.G0 = eg
	o7 = 4
	Bk = *(*int32)(unsafe.Add(a, uint32(jN)))
	Uc = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	Bl = Bk << 1
	if uint32(o7) < uint32(Bl) {
		goto l6
	}
	o8 = o7
l7:
	Fn8635(m, eg+o7, Bk, Uc, o8, 8, 72)
	a = m.M
	Ud = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if Ud != 1 {
		goto l8
	}
	Ue = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	Uf = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	Fn8633(m, Ue, Uf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	jM = gJ
	goto V
aM:
	Bg = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(Bg) < 2 {
		goto l9
	}
	T8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	T9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Bh = T8
	Bi = T9
ma:
	if Bh != 0 {
		jM = Bi
		goto V
	}
	goto cG
mb:
	T7 = 0
	agj = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = agj
	agk = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = agk
	agl = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = agl
	agm = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = agm
	agn = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = agn
	if oB != 0 {
		goto aM
	}
	jM = gJ
	goto V
mc:
	T6 = 0
	age = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = age
	agf = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = agf
	agg = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = agg
	agh = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = agh
	agi = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = agi
	if oB != 0 {
		goto aM
	}
	jM = gJ
	goto V
md:
	T5 = 0
	af9 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af9
	aga = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aga
	agb = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = agb
	agc = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = agc
	agd = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = agd
	if oB != 0 {
		goto aM
	}
	goto cG
cH:
	Be = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Be {
		goto k
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Bf
	if Bf != 0 {
		goto k
	}
	Fn2144(m, bD)
	a = m.M
	goto k
me:
	af4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = af4
	af5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af5
	af6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = af6
	af7 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = af7
	af8 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = af8
	goto cH
mf:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mg:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mh:
	Fn8570(m, jD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mi:
	switch Ax {
	case 0:
		goto mb
	case 1:
		goto mc
	default:
		goto l4
	case 3:
		goto md
	}
mj:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Bc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Bc {
		aE = ed
		aF = ee
		aG = ef
		goto e
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Bd
	if Bd != 0 {
		aE = ed
		aF = ee
		aG = ef
		goto e
	}
	Fn2144(m, bD)
	a = m.M
	aE = ed
	aF = ee
	aG = ef
	goto e
mk:
	TK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	AS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+276))
	TL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(gL) <= uint32(TL-jH) {
		goto ml
	}
	jI = b + 68
	TM = m.G0
	eb = TM - 16
	m.G0 = eb
	oT = gL + jH
	if uint32(gL) <= uint32(oT) {
		goto mm
	}
	AT = 0
	Fn8633(m, AT, AT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mn:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bE
	Tm = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(Tm)+87)))
	if Tn&32 != 0 {
		goto mo
	}
	AH = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < AH {
		goto mp
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = AH + 1
mp:
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bE
	To = m.G0
	bj = To - 32
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(bj))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = 19576592
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = b + 688
	Kj = 32
	*(*int64)(unsafe.Add(a, uint32(bj)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Kj)%64) | base.I64_extend_i32_u(bj+8)
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Kj)%64) | base.I64_extend_i32_u(bj)
	Fn8594(m, 16780435, bj+16, 19576760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l2:
	S4 = *(*int32)(unsafe.Add(a, uint32(v)+68))
	S5 = *(*int32)(unsafe.Add(a, uint32(v)+60))
	S6 = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn10341(m, b+688, S4+8, S5, S6, ag)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Aw = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if Aw == -1 {
		goto mq
	}
	afK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = afK
	afL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = afL
	afM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = afM
	afN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = afN
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(f))) = Aw
	goto k
l3:
	SX = *(*int32)(unsafe.Add(a, uint32(v)+68))
	SY = 0
	jy = *(*int32)(unsafe.Add(a, _consts[5]))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[9])))
	if jz == SY {
		goto mr
	}
	SZ = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[9]))) = SZ
	S0 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[10]))) = S0 + -1
	Fn2197(m, jz)
	a = m.M
	cm = jz
ms:
	Ap = 0
	Aq = *(*int32)(unsafe.Add(a, _consts[5]))
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq+3836)))
	As = Ar + 4
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	oN = cm + -8
	*(*int32)(unsafe.Add(a, uint32(At))) = oN
	Au = cm + -4
	S1 = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = At | S1&3
	*(*int32)(unsafe.Add(a, uint32(cm+28))) = Ap
	*(*int32)(unsafe.Add(a, uint32(cm+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(cm+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(cm+8))) = Ap
	Av = Aq + 3824
	S2 = *(*int32)(unsafe.Add(a, uint32(Av)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = S2 + 1
	*(*int32)(unsafe.Add(a, uint32(oN))) = Ar
	*(*int32)(unsafe.Add(a, uint32(As))) = oN
	bD = cm
mt:
	if bD == 0 {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bD
	Fn10267(m, b+264, SX+8, b+488, ag)
	a = m.M
	S3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch S3 + 1 {
	case 0:
		goto mn
	case 1:
		goto mk
	default:
		goto me
	}
aL:
	SW = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = SW
	afH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = afH
	afI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = afI
	afJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = afJ
	o9 = oK
	D = oL
	ab = oM
	goto eH
cI:
	afE = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = afE
	afF = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = afF
	afG = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = afG
	ST = *(*int32)(unsafe.Add(a, uint32(ck)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ST
	SU = *(*int32)(unsafe.Add(a, uint32(b)+268))
	SV = *(*int32)(unsafe.Add(a, uint32(b)+272))
	oK = 1
	oL = SV
	oM = SU
	goto aL
mu:
	afw = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(bi)+24)) = afw
	afx = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = afx
	afy = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = afy
	afz = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = afz
	afA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(bh))) = afA
	afB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = afB
	afC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = afC
	afD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = afD
	SS = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = SS
	goto cI
l1:
	afo = *(*int64)(unsafe.Add(a, uint32(jr)+24))
	*(*int64)(unsafe.Add(a, uint32(bi)+24)) = afo
	afp = *(*int64)(unsafe.Add(a, uint32(jr)+16))
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = afp
	afq = *(*int64)(unsafe.Add(a, uint32(jr)+8))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = afq
	afr = *(*int64)(unsafe.Add(a, uint32(jr)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = afr
	afs = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(bh))) = afs
	aft = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = aft
	afu = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = afu
	afv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = afv
	SR = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = SR
	goto cI
lU:
	Fn10334(m, b+688, cl, oD)
	a = m.M
	SE = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if SE != 0 {
		goto mu
	}
	SF = *(*int32)(unsafe.Add(a, uint32(b)+692))
	jx = SF
	goto cE
lV:
	d7 = b + 264
	ju = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if oD != 0 {
		goto mv
	}
	oE = 0
mw:
	Sw = m.G0
	R = Sw - 96
	m.G0 = R
	if oE == 0 {
		goto aN
	}
	Sx = *(*int32)(unsafe.Add(a, uint32(oE)))
	Fn8989(m, R+8, cl, Sx)
	a = m.M
	Sy = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if Sy != 0 {
		goto mx
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if Ab == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = -1
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = Ab
cJ:
	m.G0 = R + 96
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+268))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if oF != -1 {
		goto my
	}
	jx = Ae
	goto cE
mv:
	oE = Sk
	goto mw
aN:
	Fn8987(m, R+8, cl, ju)
	a = m.M
	Sz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if Sz == 0 {
		goto mz
	}
	afc = *(*int64)(unsafe.Add(a, uint32(R)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+72)) = afc
	afd = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+64)) = afd
	afe = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+56)) = afe
	aff = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+48)) = aff
	Fn10400(m, R+84, R+48)
	a = m.M
	bC = Fn12722(m, 72)
	a = m.M
	if bC == 0 {
		goto mA
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Ac {
		goto mB
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = Ac + 1
mB:
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = -2147483637
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ju
	Ad = -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Ad
	afg = *(*int64)(unsafe.Add(a, uint32(R)+84))
	*(*int64)(unsafe.Add(a, uint32(bC)+20)) = afg
	SA = *(*int32)(unsafe.Add(a, uint32(R)+92))
	*(*int32)(unsafe.Add(a, uint32(bC)+28)) = SA
	*(*int32)(unsafe.Add(a, uint32(bC)+56)) = Ad
	*(*int32)(unsafe.Add(a, uint32(bC)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(d7))) = 4294967296
	goto cJ
mx:
	Fn8988(m, R+8)
	a = m.M
	goto aN
mA:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mz:
	SB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = SB
	*(*int32)(unsafe.Add(a, uint32(d7))) = -1
	goto cJ
my:
	afh = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = afh
	afi = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = afi
	afj = *(*int64)(unsafe.Add(a, uint32(ck)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = afj
	SC = *(*int32)(unsafe.Add(a, uint32(ck)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = SC
	if oF == -2 {
		goto aK
	}
	SD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	oK = oF
	oL = SD
	oM = Ae
	goto aL
lX:
	fl = Fn4125(m)
	a = m.M
	if fl == 0 {
		goto mC
	}
	SJ = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	SK = *(*int32)(unsafe.Add(a, _consts[50]))
	if SK == 2 {
		goto mD
	}
	Fn8564(m, aW+63)
	a = m.M
mD:
	SL = *(*int32)(unsafe.Add(a, _consts[51]))
	if SJ == SL {
		goto mE
	}
	Fn8565(m, aW+24, fl)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = 1
	jv = fl
	goto cB
lY:
	Ah = SI
	goto lZ
mE:
	Fn8570(m, fl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mC:
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = 0
	Fn8566(m, aW+24)
	a = m.M
	jv = fl
	goto cB
l0:
	if jv == 0 {
		goto mF
	}
	SM = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	SN = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	oH = SN
	fm = jv
	oI = SM << 4
mG:
	if oI == 0 {
		goto mH
	}
	Ak = Fn8993(m, oH, fm)
	a = m.M
	Al = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Al {
		goto cK
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = Am
	if Am != 0 {
		goto cK
	}
	Fn2144(m, fm)
	a = m.M
cK:
	if Ak != 0 {
		oH = oH + 16
		fm = Ak
		oI = oI + -16
		goto mG
	}
mF:
	An = 0
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = An
	oJ = An
	goto cD
mH:
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = fm
	oJ = 0
	goto cD
mr:
	Ao = Fn4220(m, 20190240)
	a = m.M
	if Ao != 0 {
		cm = Ao
		goto ms
	}
	Fn1777(m, 20193444)
	a = m.M
	bD = 0
	goto mt
mq:
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(v)+72)))
	if d9 == 0 {
		goto mi
	}
	if uint32(Ax) < 2 {
		goto mI
	}
	gK = b + 688
	fn = *(*int32)(unsafe.Add(a, uint32(v)+56))
	S7 = m.G0
	fo = S7 - 48
	m.G0 = fo
	Ay = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Ay {
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = Ay + 1
mJ:
	S8 = Fn1807(m, ax, fn, d9)
	a = m.M
	if -1 < S8 {
		Ke = 0
		goto mK
	}
	jA = Fn4125(m)
	a = m.M
	if jA == 0 {
		goto mL
	}
	S9 = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	Ta = *(*int32)(unsafe.Add(a, _consts[50]))
	if Ta == 2 {
		goto mM
	}
	Fn8564(m, fo+47)
	a = m.M
mM:
	Tb = *(*int32)(unsafe.Add(a, _consts[51]))
	if S9 == Tb {
		goto mN
	}
	Fn8565(m, fo+8, jA)
	a = m.M
mO:
	jB = fo + 8
	afO = *(*int64)(unsafe.Add(a, uint32(jB)+24))
	*(*int64)(unsafe.Add(a, uint32(gK)+32)) = afO
	afP = *(*int64)(unsafe.Add(a, uint32(jB)+16))
	*(*int64)(unsafe.Add(a, uint32(gK)+24)) = afP
	afQ = *(*int64)(unsafe.Add(a, uint32(jB)+8))
	*(*int64)(unsafe.Add(a, uint32(gK)+16)) = afQ
	afR = *(*int64)(unsafe.Add(a, uint32(jB)))
	*(*int64)(unsafe.Add(a, uint32(gK)+8)) = afR
	Ke = 1
mK:
	*(*int64)(unsafe.Add(a, uint32(gK))) = Ke
	Az = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < Az {
		goto cL
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = AA
	if AA != 0 {
		goto cL
	}
	Fn2144(m, d9)
	a = m.M
cL:
	AB = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < AB {
		goto cM
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = AC
	if AC != 0 {
		goto cM
	}
	Fn2144(m, fn)
	a = m.M
cM:
	m.G0 = fo + 48
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if Tc == 0 {
		aE = Q
		aF = K
		aG = G
		goto e
	}
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Kf
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Kg
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Kh
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Ki
	AD = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = AD
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = Ki
	afS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = afS
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = Kh
	afT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = afT
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = Kg
	afU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = afU
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = Kf
	afV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = afV
	Td = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Td
	EM = b
	EN = AD
	EO = ax
	goto eJ
mI:
	oO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Te = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if oO != Te {
		goto cN
	}
	jC = b + 56
	Tf = m.G0
	ea = Tf - 16
	m.G0 = ea
	oP = 4
	AE = *(*int32)(unsafe.Add(a, uint32(jC)))
	Tg = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	AF = AE << 1
	if uint32(oP) < uint32(AF) {
		goto mP
	}
	oQ = oP
mQ:
	AG = 4
	Fn11412(m, ea+oP, AE, Tg, oQ, AG, AG)
	a = m.M
	Th = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	if Th != 1 {
		goto mR
	}
	Ti = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	Tj = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	Fn8633(m, Ti, Tj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mN:
	Fn8570(m, jA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mL:
	Fn8566(m, fo+8)
	a = m.M
	goto mO
cN:
	Tl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(Tl+oO<<2))) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oO + 1
	aE = Q
	aF = K
	aG = G
	goto e
mP:
	oQ = AF
	goto mQ
mR:
	Tk = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	*(*int32)(unsafe.Add(a, uint32(jC))) = oQ
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = Tk
	m.G0 = ea + 16
	goto cN
mo:
	if ax == 0 {
		goto cO
	}
	oR = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if bE == 0 {
		goto mS
	}
	Tp = *(*int32)(unsafe.Add(a, uint32(oR+84)))
	if Tp&536870912 != 0 {
		goto mT
	}
mS:
	if oR == 20193232 {
		goto mU
	}
	Tq = Fn2627(m, oR, 20193232)
	a = m.M
	if Tq == 0 {
		goto cO
	}
mU:
	Tr = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Tr, 16792923)
	a = m.M
	oS = -1
cP:
	if -1 < oS {
		goto mV
	}
	bk = b + 696
	Tt = 0
	Tu = *(*int32)(unsafe.Add(a, _consts[1]))
	AI = Tu + 88
	jD = *(*int32)(unsafe.Add(a, uint32(AI)))
	*(*int32)(unsafe.Add(a, uint32(AI))) = Tt
	if jD == 0 {
		goto mW
	}
	Tv = *(*int32)(unsafe.Add(a, uint32(jD)+4))
	Tw = *(*int32)(unsafe.Add(a, _consts[50]))
	if Tw == 2 {
		goto mX
	}
	Tx = 0
	Ty = m.G0
	fp = Ty - 16
	m.G0 = fp
	AJ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = Tx
	AK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = AK
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = AJ
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = b + 767
	Tz = *(*int32)(unsafe.Add(a, _consts[50]))
	if Tz != 2 {
		goto mY
	}
	Fn4273(m, AK)
	a = m.M
	TA = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = AJ
	TB = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if TB == TA {
		goto cQ
	}
	Fn8563(m)
	a = m.M
cQ:
	m.G0 = fp + 16
mX:
	TC = *(*int32)(unsafe.Add(a, _consts[51]))
	if Tv == TC {
		goto mh
	}
	jE = b + 696
	AL = 0
	TD = m.G0
	AM = 48
	ah = TD - AM
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = jD
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ah)+8)) = uint8(AL)
	*(*uint8)(unsafe.Add(a, uint32(ah)+36)) = uint8(AL)
	TE = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+47)) = uint8(TE)
	Fn11411(m, ah+36, ah+47)
	a = m.M
	afW = *(*int64)(unsafe.Add(a, uint32(ah)+32))
	*(*int64)(unsafe.Add(a, uint32(jE)+24)) = afW
	afX = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(jE)+16)) = afX
	afY = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(jE)+8)) = afY
	afZ = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(jE))) = afZ
	m.G0 = ah + AM
mZ:
	Kk = *(*int64)(unsafe.Add(a, uint32(bk)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Kk
	Kl = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Kl
	Km = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Km
	Kn = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Kn
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = Kn
	af0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = af0
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = Km
	af1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = af1
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = Kl
	af2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = af2
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = Kk
	af3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = af3
	TF = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = TF
	TG = 0
	jG = *(*int32)(unsafe.Add(a, uint32(b+408)))
	TH = *(*int32)(unsafe.Add(a, _consts[19]))
	if TG < TH {
		goto m0
	}
	Fn8601(m, jG)
	a = m.M
m1:
	goto cH
mV:
	TI = 0
	TJ = *(*int32)(unsafe.Add(a, _consts[19]))
	if TI < TJ {
		goto m2
	}
	Fn8601(m, bE)
	a = m.M
	ed = Q
	ee = K
	ef = G
	goto y
mT:
	Ts = Fn1825(m, ax, bE, 1, 0)
	a = m.M
	oS = Ts
	goto cP
cO:
	Fn4147(m, 16960634, 4369)
	a = m.M
	oS = -1
	goto cP
mW:
	jF = Fn12722(m, 8)
	a = m.M
	if jF != 0 {
		goto m3
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mY:
	Fn11406(m, fp+4)
	a = m.M
	goto cQ
m3:
	*(*int32)(unsafe.Add(a, uint32(jF)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(jF))) = 19765396
	AN = 0
	*(*uint8)(unsafe.Add(a, uint32(bk)+28)) = uint8(AN)
	*(*int32)(unsafe.Add(a, uint32(bk)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = jF
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(AN)
	goto mZ
m0:
	AO = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < AO {
		goto cR
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = AP
	if AP != 0 {
		goto cR
	}
	Fn2144(m, jG)
	a = m.M
cR:
	goto m1
m2:
	AQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < AQ {
		ed = Q
		ee = K
		ef = G
		goto y
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = AR
	if AR != 0 {
		ed = Q
		ee = K
		ef = G
		goto y
	}
	Fn2144(m, bE)
	a = m.M
	ed = Q
	ee = K
	ef = G
	goto y
cS:
	if TK != 0 {
		Fn12726(m, AS)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o5
	ed = Ba
	ee = o5
	ef = Bb
	goto y
cT:
	AX = 72
	oY = AW + oX*AX
	oZ = AS
	AY = gL * AX
	AZ = oX
m4:
	base.MemoryCopy(m, b+688, oZ, int32(72))
	TV = 0
	TW = *(*int32)(unsafe.Add(a, _consts[19]))
	if TW <= TV {
		goto mg
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(v)+56))
	A0 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < A0 {
		goto m5
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = A0 + 1
m5:
	o0 = *(*int32)(unsafe.Add(a, uint32(v)+64))
	o1 = *(*int32)(unsafe.Add(a, uint32(v)+60))
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if A1 == -1 {
		goto m6
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if o2 != A1 {
		goto cU
	}
	TX = m.G0
	ec = TX - 16
	m.G0 = ec
	o3 = 4
	A2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	TY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	A3 = A2 << 1
	if uint32(o3) < uint32(A3) {
		goto m7
	}
	o4 = o3
m8:
	Fn8635(m, ec+o3, A2, TY, o4, 8, 16)
	a = m.M
	TZ = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if TZ != 1 {
		goto m9
	}
	T1 = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	T2 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	Fn8633(m, T1, T2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ml:
	if gL == 0 {
		Ba = Q
		o5 = jH
		Bb = G
		goto cS
	}
	TU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AW = TU
	oX = jH
	goto cT
na:
	TS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	TT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	AW = TS
	oX = TT
	goto cT
mm:
	oU = 4
	AU = *(*int32)(unsafe.Add(a, uint32(jI)))
	TN = *(*int32)(unsafe.Add(a, uint32(jI)+4))
	AV = AU << 1
	if uint32(oT) < uint32(AV) {
		goto nb
	}
	oV = oT
nc:
	if uint32(oV) < uint32(oU) {
		goto nd
	}
	oW = oV
ne:
	Fn8635(m, eb+oU, AU, TN, oW, 8, 72)
	a = m.M
	TO = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if TO != 1 {
		goto nf
	}
	TP = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	TQ = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	Fn8633(m, TP, TQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nb:
	oV = AV
	goto nc
nd:
	oW = oU
	goto ne
nf:
	TR = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	*(*int32)(unsafe.Add(a, uint32(jI))) = oW
	*(*int32)(unsafe.Add(a, uint32(jI)+4)) = TR
	m.G0 = eb + 16
	goto na
ng:
	Ba = o0
	o5 = A8
	Bb = o1
	goto cS
cV:
	jL = 72
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = A6
	A7 = b + 616
	base.MemoryCopy(m, A7, b+688, jL)
	base.MemoryCopy(m, oY, A7, jL)
	A8 = AZ + 1
	A9 = AY + -72
	if A9 != 0 {
		oY = oY + jL
		oZ = oZ + jL
		AY = A9
		AZ = A8
		goto m4
	}
	goto ng
m6:
	fq = Fn12723(m, 48)
	a = m.M
	if fq == 0 {
		goto mf
	}
	*(*int32)(unsafe.Add(a, uint32(fq)+12)) = o0
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = o1
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = jJ
	A5 = 1
	*(*int32)(unsafe.Add(a, uint32(fq))) = A5
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 3
	A6 = A5
	goto cV
cU:
	T4 = *(*int32)(unsafe.Add(a, uint32(b)+748))
	jK = T4 + o2<<4
	*(*int32)(unsafe.Add(a, uint32(jK)+12)) = o0
	*(*int32)(unsafe.Add(a, uint32(jK)+8)) = o1
	*(*int32)(unsafe.Add(a, uint32(jK)+4)) = jJ
	A4 = 1
	*(*int32)(unsafe.Add(a, uint32(jK))) = A4
	A6 = o2 + A4
	goto cV
m7:
	o4 = A3
	goto m8
m9:
	T3 = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = o4
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = T3
	m.G0 = ec + 16
	goto cU
l9:
	Bh = Bg
	Bi = v + 4
	goto ma
cF:
	Uh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bl = Uh + o6*72
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = oA
	*(*int32)(unsafe.Add(a, uint32(bl))) = -1
	agt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = agt
	agu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(bl)+56)) = agu
	Ui = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(bl)+64)) = Ui
	agv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = agv
	agw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(bl)+24)) = agw
	agx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(bl)+32)) = agx
	agy = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(bl)+40)) = agy
	agz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(bl)+48)) = agz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o6 + 1
	aE = Q
	aF = K
	aG = G
	goto e
l6:
	o8 = Bl
	goto l7
l8:
	Ug = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	*(*int32)(unsafe.Add(a, uint32(jN))) = o8
	*(*int32)(unsafe.Add(a, uint32(jN)+4)) = Ug
	m.G0 = eg + 16
	goto cF
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = D
	Um = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Um == 0 {
		goto nh
	}
	Un = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	Uo = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	Fn10336(m, b+200, Un, Uo)
	a = m.M
nh:
	Up = int32(*(*uint8)(unsafe.Add(a, uint32(v)+72)))
	switch Up {
	default:
	case 2:
		goto ni
	case 3:
		goto nj
	case 4:
		goto nk
	case 5:
		goto nl
	}
	Uq = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Fn10267(m, b+264, Uq+8, b+472, ag)
	a = m.M
	Ur = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch Ur + 1 {
	case 0:
		goto nm
	case 1:
		goto nn
	default:
	}
	agI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = agI
	agJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = agJ
	agK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = agK
	agL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = agL
	agM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = agM
j:
	EK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < EK {
		goto k
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = EL
	if EL != 0 {
		goto k
	}
	Fn2144(m, D)
	a = m.M
	goto k
cW:
	X3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	EJ = 72
	base.MemoryCopy(m, X3+pn*EJ, b+688, EJ)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pn + 1
	X4 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if X4 == -1 {
		Y = Q
		Z = K
		aa = G
		goto c
	}
	Fn9637(m, b+264)
	a = m.M
	Y = Q
	Z = K
	aa = G
	goto c
o:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+488))
	EH = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < EH {
		goto j
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = EI
	if EI != 0 {
		goto j
	}
	Fn2144(m, qt)
	a = m.M
	goto j
cX:
	ED = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ED {
		goto cY
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = EE
	if EE != 0 {
		goto cY
	}
	Fn2144(m, ac)
	a = m.M
cY:
	EF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < EF {
		goto o
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = EG
	if EG != 0 {
		goto o
	}
	Fn2144(m, A)
	a = m.M
	goto o
no:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bG
	XF = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	XG = int32(*(*uint8)(unsafe.Add(a, uint32(XF)+87)))
	if XG&32 != 0 {
		goto np
	}
	Es = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < Es {
		goto nq
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = Es + 1
nq:
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bG
	XH = m.G0
	bm = XH - 32
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(bm))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = 19576592
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = b + 688
	KH = 32
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(KH)%64) | base.I64_extend_i32_u(bm+8)
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(KH)%64) | base.I64_extend_i32_u(bm)
	Fn8594(m, 16780435, bm+16, 19576608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nr:
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Ee = *(*int32)(unsafe.Add(a, uint32(b)+272))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Xt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(g0) <= uint32(Xt-kt) {
		goto ns
	}
	ku = b + 68
	Xu = m.G0
	et = Xu - 16
	m.G0 = et
	qj = g0 + kt
	if uint32(g0) <= uint32(qj) {
		goto nt
	}
	Ef = 0
	Fn8633(m, Ef, Ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nu:
	aiI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aiI
	aiJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aiJ
	aiK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aiK
	aiL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aiL
	aiM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = aiM
	goto j
nv:
	CW = D
	cn = Q
	em = K
	co = G
nw:
	Wq = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if Wq == -1 {
		goto nx
	}
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = pS
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = pS
	Wr = Fn1785(m, CW, Sl, b+616, b+688, pS)
	a = m.M
	if Wr == 0 {
		goto ny
	}
	Ws = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = Ws + -1
	A = *(*int32)(unsafe.Add(a, uint32(b)+616))
	CX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < CX {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = CX + 1
nz:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+688))
	CY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < CY {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = CY + 1
nA:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ac
	CZ = 1
	Fn10343(m, b+160, b+520, CZ, 0)
	a = m.M
	Wt = *(*int32)(unsafe.Add(a, uint32(b)+160))
	switch Wt + CZ {
	case 0:
		goto nB
	case 1:
		goto nC
	default:
	}
	aiD = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aiD
	aiE = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aiE
	aiF = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aiF
	aiG = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aiG
	aiH = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(f))) = aiH
	goto cX
W:
	Wg = *(*int32)(unsafe.Add(a, uint32(v)+60))
	Wh = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn10339(m, b+688, ab, b+616, fj&1, Wg, Wh)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Wi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if pP != Wi {
		goto cZ
	}
	ka = b + 68
	Wj = m.G0
	el = Wj - 16
	m.G0 = el
	pQ = 4
	CT = *(*int32)(unsafe.Add(a, uint32(ka)))
	Wk = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	CU = CT << 1
	if uint32(pQ) < uint32(CU) {
		goto nD
	}
	pR = pQ
nE:
	Fn8635(m, el+pQ, CT, Wk, pR, 8, 72)
	a = m.M
	Wl = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if Wl != 1 {
		goto nF
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(el)+8))
	Wn = *(*int32)(unsafe.Add(a, uint32(el)+12))
	Fn8633(m, Wm, Wn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nG:
	*(*int32)(unsafe.Add(a, uint32(D))) = gN + 1
	Wf = 0
	ahZ = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(P))) = ahZ
	ah0 = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = ah0
	ah1 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = ah1
	ah2 = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = ah2
	ah3 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = ah3
	CS = -1
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = CS
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = CS
	if gN == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gN
	if gN != 0 {
		goto W
	}
	Fn2144(m, D)
	a = m.M
	goto W
nH:
	ahU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ahU
	ahV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ahV
	ahW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ahW
	ahX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ahX
	ahY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = ahY
	goto j
nI:
	CD = *(*int32)(unsafe.Add(a, uint32(b)+268))
	CE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+276))
	V3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(gR) <= uint32(V3-j7) {
		goto nJ
	}
	j8 = b + 68
	V4 = m.G0
	ek = V4 - 16
	m.G0 = ek
	pH = gR + j7
	if uint32(gR) <= uint32(pH) {
		goto nK
	}
	CF = 0
	Fn8633(m, CF, CF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nL:
	gQ = b + 688
	fB = *(*int32)(unsafe.Add(a, uint32(v)+56))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	VX = m.G0
	fC = VX - 48
	m.G0 = fC
	Cy = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < Cy {
		goto nM
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = Cy + 1
nM:
	VY = Fn1807(m, ax, fB, j4)
	a = m.M
	if -1 < VY {
		Kx = 0
		goto nN
	}
	j5 = Fn4125(m)
	a = m.M
	if j5 == 0 {
		goto nO
	}
	VZ = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	V0 = *(*int32)(unsafe.Add(a, _consts[50]))
	if V0 == 2 {
		goto nP
	}
	Fn8564(m, fC+47)
	a = m.M
nP:
	V1 = *(*int32)(unsafe.Add(a, _consts[51]))
	if VZ == V1 {
		goto nQ
	}
	Fn8565(m, fC+8, j5)
	a = m.M
nR:
	j6 = fC + 8
	ahL = *(*int64)(unsafe.Add(a, uint32(j6)+24))
	*(*int64)(unsafe.Add(a, uint32(gQ)+32)) = ahL
	ahM = *(*int64)(unsafe.Add(a, uint32(j6)+16))
	*(*int64)(unsafe.Add(a, uint32(gQ)+24)) = ahM
	ahN = *(*int64)(unsafe.Add(a, uint32(j6)+8))
	*(*int64)(unsafe.Add(a, uint32(gQ)+16)) = ahN
	ahO = *(*int64)(unsafe.Add(a, uint32(j6)))
	*(*int64)(unsafe.Add(a, uint32(gQ)+8)) = ahO
	Kx = 1
nN:
	*(*int64)(unsafe.Add(a, uint32(gQ))) = Kx
	Cz = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < Cz {
		goto c0
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = CA
	if CA != 0 {
		goto c0
	}
	Fn2144(m, j4)
	a = m.M
c0:
	CB = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < CB {
		goto c1
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = CC
	if CC != 0 {
		goto c1
	}
	Fn2144(m, fB)
	a = m.M
c1:
	m.G0 = fC + 48
	ahP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	if ahP != 1 {
		Y = Q
		Z = K
		aa = G
		goto c
	}
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Ky
	Kz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = KB
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = KB
	ahQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ahQ
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = KA
	ahR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = ahR
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = Kz
	ahS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = ahS
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = Ky
	ahT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = ahT
	V2 = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = V2
	goto j
ni:
	bF = b + 264
	pm = b + 472
	UV = m.G0
	az = UV - 48
	m.G0 = az
	jS = *(*int32)(unsafe.Add(a, uint32(pm)))
	UW = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	UX = int32(*(*uint8)(unsafe.Add(a, uint32(UW)+87)))
	if UX&4 != 0 {
		goto nS
	}
	gP = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < gP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = gP + 1
	if gP == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = gP
	if gP != 0 {
		goto aO
	}
	Fn2144(m, 20216096)
	a = m.M
aO:
	Fn10396(m, az, pm)
	a = m.M
	UY = *(*int32)(unsafe.Add(a, uint32(az)))
	if UY != -1 {
		goto nT
	}
	UZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bF)+12)) = uint8(UZ)
	agN = *(*int64)(unsafe.Add(a, uint32(az)+4))
	*(*int64)(unsafe.Add(a, uint32(bF)+4)) = agN
	*(*int32)(unsafe.Add(a, uint32(bF))) = -1
c2:
	m.G0 = az + 48
	U2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if U2 == -1 {
		goto nU
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < BJ {
		goto nV
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = BJ + 1
nV:
	U3 = 0
	agP = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = agP
	agQ = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = agQ
	agR = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = agR
	agS = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = agS
	agT = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(P))) = agT
	BK = -1
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = BK
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = BK
	U4 = *(*int32)(unsafe.Add(a, uint32(v)+60))
	U5 = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn10339(m, b+688, ab, b+616, fj&1, U4, U5)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if pn == U6 {
		goto nW
	}
	goto cW
nn:
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+272))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	UJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(gO) <= uint32(UJ-jP) {
		goto nX
	}
	jQ = b + 68
	UK = m.G0
	ei = UK - 16
	m.G0 = ei
	pe = gO + jP
	if uint32(gO) <= uint32(pe) {
		goto nY
	}
	Bu = 0
	Fn8633(m, Bu, Bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nm:
	UA = *(*int32)(unsafe.Add(a, uint32(b)+268))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	UB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if pb != UB {
		goto c3
	}
	jO = b + 56
	UC = m.G0
	eh = UC - 16
	m.G0 = eh
	pc = 4
	Bp = *(*int32)(unsafe.Add(a, uint32(jO)))
	UD = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	Bq = Bp << 1
	if uint32(pc) < uint32(Bq) {
		goto nZ
	}
	pd = pc
n0:
	Br = 4
	Fn11412(m, eh+pc, Bp, UD, pd, Br, Br)
	a = m.M
	UE = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if UE != 1 {
		goto n1
	}
	UF = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	UG = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	Fn8633(m, UF, UG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nl:
	Uy = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Fn10267(m, b+264, Uy+8, b+472, ag)
	a = m.M
	Uz = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch Uz + 1 {
	case 0:
		goto no
	case 1:
		goto nr
	default:
		goto nu
	}
nk:
	Uu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Uv = int32(*(*uint8)(unsafe.Add(a, uint32(Uu)+87)))
	if Uv&32 != 0 {
		goto n2
	}
	gM = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741824 <= gM {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = gM + 1
	if gM == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = gM
	if gM != 0 {
		goto aP
	}
	Fn2144(m, 20190240)
	a = m.M
aP:
	gN = *(*int32)(unsafe.Add(a, uint32(D)))
	if gN < 1073741824 {
		goto nG
	}
	Uw = 0
	agD = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = agD
	agE = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = agE
	agF = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = agF
	agG = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = agG
	agH = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(P))) = agH
	Bn = -1
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = Bn
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = Bn
	goto W
nj:
	Us = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Fn10267(m, b+264, Us+8, b+472, ag)
	a = m.M
	Ut = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch Ut + 1 {
	case 0:
		goto nL
	case 1:
		goto nI
	default:
		goto nH
	}
n2:
	Bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Bo {
		goto n3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Bo + 1
n3:
	pa = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = pa
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = pa
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = D
	Ux = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if pa == Ux {
		goto nv
	}
	goto cr
c3:
	UI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(UI+pb<<2))) = UA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pb + 1
	Y = Q
	Z = K
	aa = G
	goto c
nZ:
	pd = Bq
	goto n0
n1:
	UH = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	*(*int32)(unsafe.Add(a, uint32(jO))) = pd
	*(*int32)(unsafe.Add(a, uint32(jO)+4)) = UH
	m.G0 = eh + 16
	goto c3
c4:
	if Bs != 0 {
		Fn12726(m, Bt)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = BF
	Y = Bs
	Z = BG
	aa = G
	goto c
c5:
	By = 72
	pj = Bt
	pk = Bx + pi*By
	Bz = pi
	BA = gO * By
n4:
	BB = b + 688
	jR = 72
	base.MemoryCopy(m, BB, pj, jR)
	BC = b + 616
	BD = 1
	UT = *(*int32)(unsafe.Add(a, uint32(v)+60))
	UU = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn10339(m, BC, ab, BB, fj&BD, UT, UU)
	a = m.M
	base.MemoryCopy(m, pk, BC, jR)
	BE = Bz + BD
	pl = BA + -72
	if pl != 0 {
		pj = pj + jR
		pk = pk + jR
		Bz = BE
		BA = pl
		goto n4
	}
	BF = BE
	BG = pl
	goto c4
nX:
	if gO == 0 {
		BF = jP
		BG = K
		goto c4
	}
	US = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Bx = US
	pi = jP
	goto c5
n5:
	UQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	UR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Bx = UQ
	pi = UR
	goto c5
nY:
	pf = 4
	Bv = *(*int32)(unsafe.Add(a, uint32(jQ)))
	UL = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	Bw = Bv << 1
	if uint32(pe) < uint32(Bw) {
		goto n6
	}
	pg = pe
n7:
	if uint32(pg) < uint32(pf) {
		goto n8
	}
	ph = pg
n9:
	Fn8635(m, ei+pf, Bv, UL, ph, 8, 72)
	a = m.M
	UM = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if UM != 1 {
		goto oa
	}
	UN = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	UO = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	Fn8633(m, UN, UO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n6:
	pg = Bw
	goto n7
n8:
	ph = pf
	goto n9
oa:
	UP = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = ph
	*(*int32)(unsafe.Add(a, uint32(jQ)+4)) = UP
	m.G0 = ei + 16
	goto n5
ob:
	aX = Fn12722(m, 72)
	a = m.M
	if aX == 0 {
		goto oc
	}
	BH = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < BH {
		goto od
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = BH + 1
od:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = jS
	BI = -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = BI
	agO = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = agO
	U1 = 0
	Ko = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = Ko
	Kp = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = Kp
	Kq = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(aX)+32)) = Kq
	Kr = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(aX)+40)) = Kr
	Ks = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(aX)+48)) = Ks
	*(*int64)(unsafe.Add(a, uint32(az)+40)) = Ks
	*(*int64)(unsafe.Add(a, uint32(az)+32)) = Kr
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = Kq
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = Kp
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = Ko
	*(*int32)(unsafe.Add(a, uint32(aX)+56)) = BI
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(bF))) = 4294967296
	goto c2
nT:
	Fn9637(m, az)
	a = m.M
	goto ob
nS:
	U0 = 2
	*(*uint8)(unsafe.Add(a, uint32(bF)+12)) = uint8(U0)
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = pm
	*(*int64)(unsafe.Add(a, uint32(bF))) = 8589934591
	goto c2
oc:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nW:
	j3 = b + 68
	VR = m.G0
	ej = VR - 16
	m.G0 = ej
	pF = 4
	Cw = *(*int32)(unsafe.Add(a, uint32(j3)))
	VS = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	Cx = Cw << 1
	if uint32(pF) < uint32(Cx) {
		goto oe
	}
	pG = pF
of:
	Fn8635(m, ej+pF, Cw, VS, pG, 8, 72)
	a = m.M
	VT = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if VT != 1 {
		goto og
	}
	VU = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	VV = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	Fn8633(m, VU, VV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nU:
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+276)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+272))
	U7 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 0
	U8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+38)))
	switch U8 {
	default:
	case 1:
		goto oh
	case 2:
		BM = BL
		goto c6
	}
c7:
	switch U7 {
	default:
	case 1:
		goto oi
	case 2:
		goto oj
	case 3:
		goto ok
	case 4:
		goto ol
	case 5:
		goto om
	}
	po = *(*int32)(unsafe.Add(a, uint32(aY)))
	BN = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741824 <= BN {
		pp = po
		goto on
	}
	*(*int32)(unsafe.Add(a, uint32(po))) = BN + 1
	U9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	pp = U9
on:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = pp
	Va = *(*int32)(unsafe.Add(a, uint32(pp)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = Va
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = z1
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	fr = b + 616
	jT = b + 408
	Vb = m.G0
	aA = Vb - 80
	m.G0 = aA
	pq = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(jT)))
	BO = *(*int32)(unsafe.Add(a, uint32(pr)+8))
	if uint32(jU) < uint32(BO) {
		goto oo
	}
	BP = BO
op:
	if uint32(BP) <= uint32(pq) {
		goto c8
	}
	BQ = pq
	ps = pq << 2
oq:
	Vc = *(*int32)(unsafe.Add(a, uint32(pr)+12))
	pt = *(*int32)(unsafe.Add(a, uint32(Vc+ps)))
	BR = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < BR {
		goto or
	}
	*(*int32)(unsafe.Add(a, uint32(pt))) = BR + 1
or:
	pu = BQ + 1
	*(*int32)(unsafe.Add(a, uint32(jT)+4)) = pu
	*(*int32)(unsafe.Add(a, uint32(aA)+44)) = pt
	*(*int32)(unsafe.Add(a, uint32(aA)+40)) = 0
	Fn10764(m, aA, b+688, aA+40)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if BS == -1 {
		goto os
	}
	Vd = *(*int32)(unsafe.Add(a, uint32(aA)+36))
	*(*int32)(unsafe.Add(a, uint32(fr)+36)) = Vd
	agU = *(*int64)(unsafe.Add(a, uint32(aA)+28))
	*(*int64)(unsafe.Add(a, uint32(fr)+28)) = agU
	agV = *(*int64)(unsafe.Add(a, uint32(aA)+20))
	*(*int64)(unsafe.Add(a, uint32(fr)+20)) = agV
	agW = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	*(*int64)(unsafe.Add(a, uint32(fr)+12)) = agW
	agX = *(*int64)(unsafe.Add(a, uint32(aA)+4))
	*(*int64)(unsafe.Add(a, uint32(fr)+4)) = agX
	BV = BS
ot:
	*(*int32)(unsafe.Add(a, uint32(fr))) = BV
	m.G0 = aA + 80
	pv = *(*int32)(unsafe.Add(a, uint32(b)+408))
	BW = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < BW {
		goto a
	}
	BX = BW + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = BX
	if BX != 0 {
		goto a
	}
	Fn2144(m, pv)
	a = m.M
a:
	VP = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if VP == -1 {
		Y = Q
		Z = K
		aa = G
		goto c
	}
ou:
	ahG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ahG
	ahH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ahH
	ahI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ahI
	ahJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ahJ
	ahK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(f))) = ahK
	goto j
c6:
	*(*uint8)(unsafe.Add(a, uint32(ag)+38)) = uint8(BM)
	goto c7
oh:
	if BL&255 != 0 {
		goto c7
	}
	BM = 0
	goto c6
ov:
	Kt = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Kt
	Ku = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Ku
	Kv = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Kv
	Kw = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Kw
	*(*int64)(unsafe.Add(a, uint32(js)+24)) = Kt
	*(*int64)(unsafe.Add(a, uint32(js)+16)) = Ku
	*(*int64)(unsafe.Add(a, uint32(js)+8)) = Kv
	*(*int64)(unsafe.Add(a, uint32(js))) = Kw
	ahC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(gI))) = ahC
	ahD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(gI)+8)) = ahD
	ahE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(gI)+16)) = ahE
	ahF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(gI)+24)) = ahF
	VQ = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(gI)+32)) = VQ
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 1
	goto ou
ol:
	fy = b + 688
	VF = *(*int32)(unsafe.Add(a, uint32(aY)))
	VG = m.G0
	fz = VG - 48
	m.G0 = fz
	Cq = Fn571(m, VF)
	a = m.M
	if Cq == 0 {
		goto ow
	}
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = Cq
	Cr = 0
ox:
	*(*int32)(unsafe.Add(a, uint32(fy))) = Cr
	m.G0 = fz + 48
	VK = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if VK != 0 {
		goto ov
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = j2
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	fA = b + 616
	VL = m.G0
	aD = VL - 80
	m.G0 = aD
	VM = *(*int32)(unsafe.Add(a, uint32(b+552)))
oy:
	Fn8673(m, aD+40, VM)
	a = m.M
	VN = *(*int32)(unsafe.Add(a, uint32(aD)+40))
	if VN != 2 {
		goto oz
	}
	Ct = -1
oA:
	*(*int32)(unsafe.Add(a, uint32(fA))) = Ct
	m.G0 = aD + 80
	Cu = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < Cu {
		goto a
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = Cv
	if Cv != 0 {
		goto a
	}
	Fn2144(m, j2)
	a = m.M
	goto a
om:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	fx = b + 616
	VB = m.G0
	aC = VB - 80
	m.G0 = aC
	VC = *(*int32)(unsafe.Add(a, uint32(b+408)))
oB:
	Fn8673(m, aC+40, VC)
	a = m.M
	VD = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	if VD != 2 {
		goto oC
	}
	Cn = -1
oD:
	*(*int32)(unsafe.Add(a, uint32(fx))) = Cn
	m.G0 = aC + 80
	Co = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Co {
		goto a
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Cp
	if Cp != 0 {
		goto a
	}
	Fn2144(m, aY)
	a = m.M
	goto a
ok:
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	Vs = m.G0
	a0 = Vs - 80
	m.G0 = a0
	Ce = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Ce {
		goto oE
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = Ce + 1
oE:
	Cf = Fn571(m, fv)
	a = m.M
	if Cf != 0 {
		goto oF
	}
	jY = Fn4125(m)
	a = m.M
	if jY == 0 {
		goto oG
	}
	Vt = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	Vu = *(*int32)(unsafe.Add(a, _consts[50]))
	if Vu == 2 {
		goto oH
	}
	Fn8564(m, a0+79)
	a = m.M
oH:
	Vv = *(*int32)(unsafe.Add(a, _consts[51]))
	if Vt == Vv {
		goto oI
	}
	Fn8565(m, a0+40, jY)
	a = m.M
oJ:
	jZ = a0 + 40
	ahe = *(*int64)(unsafe.Add(a, uint32(jZ)+24))
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = ahe
	ahf = *(*int64)(unsafe.Add(a, uint32(jZ)+16))
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = ahf
	ahg = *(*int64)(unsafe.Add(a, uint32(jZ)+8))
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = ahg
	ahh = *(*int64)(unsafe.Add(a, uint32(jZ)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = ahh
	Fn8600(m, 19764736, 35, a0, 19763416, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oj:
	ft = *(*int32)(unsafe.Add(a, uint32(aY)))
	B6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < B6 {
		goto oK
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = B6 + 1
oK:
	Vj = m.G0
	aZ = Vj - 80
	m.G0 = aZ
	B7 = Fn571(m, ft)
	a = m.M
	if B7 != 0 {
		goto oL
	}
	jW = Fn4125(m)
	a = m.M
	if jW == 0 {
		goto oM
	}
	Vk = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	Vl = *(*int32)(unsafe.Add(a, _consts[50]))
	if Vl == 2 {
		goto oN
	}
	Fn8564(m, aZ+79)
	a = m.M
oN:
	Vm = *(*int32)(unsafe.Add(a, _consts[51]))
	if Vk == Vm {
		goto oO
	}
	Fn8565(m, aZ+40, jW)
	a = m.M
oP:
	jX = aZ + 40
	ag2 = *(*int64)(unsafe.Add(a, uint32(jX)+24))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = ag2
	ag3 = *(*int64)(unsafe.Add(a, uint32(jX)+16))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = ag3
	ag4 = *(*int64)(unsafe.Add(a, uint32(jX)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = ag4
	ag5 = *(*int64)(unsafe.Add(a, uint32(jX)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ag5
	Fn8600(m, 19764688, 29, aZ, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oi:
	pw = *(*int32)(unsafe.Add(a, uint32(aY)))
	BY = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741824 <= BY {
		px = pw
		goto oQ
	}
	*(*int32)(unsafe.Add(a, uint32(pw))) = BY + 1
	Ve = *(*int32)(unsafe.Add(a, uint32(aY)))
	px = Ve
oQ:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = px
	Vf = *(*int32)(unsafe.Add(a, uint32(px)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = Vf
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = z1
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	fs = b + 616
	jV = b + 408
	Vg = m.G0
	aB = Vg - 80
	m.G0 = aB
	py = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	if uint32(BZ) <= uint32(py) {
		goto c9
	}
	Vh = *(*int32)(unsafe.Add(a, uint32(jV)))
	B0 = py
	pz = py<<2 + Vh + 16
oR:
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	B1 = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < B1 {
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(pA))) = B1 + 1
oS:
	pB = B0 + 1
	*(*int32)(unsafe.Add(a, uint32(jV)+4)) = pB
	*(*int32)(unsafe.Add(a, uint32(aB)+44)) = pA
	*(*int32)(unsafe.Add(a, uint32(aB)+40)) = 0
	Fn10764(m, aB, b+688, aB+40)
	a = m.M
	B2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if B2 == -1 {
		goto oT
	}
	Vi = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	*(*int32)(unsafe.Add(a, uint32(fs)+36)) = Vi
	agY = *(*int64)(unsafe.Add(a, uint32(aB)+28))
	*(*int64)(unsafe.Add(a, uint32(fs)+28)) = agY
	agZ = *(*int64)(unsafe.Add(a, uint32(aB)+20))
	*(*int64)(unsafe.Add(a, uint32(fs)+20)) = agZ
	ag0 = *(*int64)(unsafe.Add(a, uint32(aB)+12))
	*(*int64)(unsafe.Add(a, uint32(fs)+12)) = ag0
	ag1 = *(*int64)(unsafe.Add(a, uint32(aB)+4))
	*(*int64)(unsafe.Add(a, uint32(fs)+4)) = ag1
	B3 = B2
oU:
	*(*int32)(unsafe.Add(a, uint32(fs))) = B3
	m.G0 = aB + 80
	pC = *(*int32)(unsafe.Add(a, uint32(b)+408))
	B4 = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < B4 {
		goto a
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = B5
	if B5 != 0 {
		goto a
	}
	Fn2144(m, pC)
	a = m.M
	goto a
c8:
	BV = -1
	goto ot
oo:
	BP = jU
	goto op
os:
	BT = *(*int32)(unsafe.Add(a, uint32(pr)+8))
	if uint32(jU) < uint32(BT) {
		goto oV
	}
	BU = BT
oW:
	if uint32(pu) < uint32(BU) {
		BQ = pu
		ps = ps + 4
		goto oq
	}
	goto c8
oV:
	BU = jU
	goto oW
c9:
	B3 = -1
	goto oU
oT:
	if BZ != pB {
		B0 = pB
		pz = pz + 4
		goto oR
	}
	goto c9
oX:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = B7
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	fu = b + 616
	Vn = m.G0
	H = Vn - 80
	m.G0 = H
	Vo = *(*int32)(unsafe.Add(a, uint32(b+408)))
oY:
	Fn8673(m, H+40, Vo)
	a = m.M
	Vp = *(*int32)(unsafe.Add(a, uint32(H)+40))
	switch Vp {
	case 0:
		goto oZ
	default:
	case 2:
		goto o0
	}
	ag6 = *(*int64)(unsafe.Add(a, uint32(H)+72))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ag6
	ag7 = *(*int64)(unsafe.Add(a, uint32(H)+64))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = ag7
	ag8 = *(*int64)(unsafe.Add(a, uint32(H)+56))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ag8
	ag9 = *(*int64)(unsafe.Add(a, uint32(H)+48))
	*(*int64)(unsafe.Add(a, uint32(H))) = ag9
	Fn8600(m, 19765996, 34, H, 19763416, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oO:
	Fn8570(m, jW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oL:
	B8 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < B8 {
		goto da
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = B9
	if B9 != 0 {
		goto da
	}
	Fn2144(m, ft)
	a = m.M
da:
	m.G0 = aZ + 80
	goto oX
oM:
	Fn8566(m, aZ+40)
	a = m.M
	goto oP
o1:
	pD = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Cc = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < Cc {
		goto a
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(pD))) = Cd
	if Cd != 0 {
		goto a
	}
	Fn2144(m, pD)
	a = m.M
	goto a
db:
	*(*int32)(unsafe.Add(a, uint32(fu))) = Cb
	m.G0 = H + 80
	goto o1
o0:
	Cb = -1
	goto db
o2:
	Vr = *(*int32)(unsafe.Add(a, uint32(H)+36))
	*(*int32)(unsafe.Add(a, uint32(fu)+36)) = Vr
	aha = *(*int64)(unsafe.Add(a, uint32(H)+28))
	*(*int64)(unsafe.Add(a, uint32(fu)+28)) = aha
	ahb = *(*int64)(unsafe.Add(a, uint32(H)+20))
	*(*int64)(unsafe.Add(a, uint32(fu)+20)) = ahb
	ahc = *(*int64)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, uint32(fu)+12)) = ahc
	ahd = *(*int64)(unsafe.Add(a, uint32(H)+4))
	*(*int64)(unsafe.Add(a, uint32(fu)+4)) = ahd
	Cb = Ca
	goto db
oZ:
	Vq = *(*int32)(unsafe.Add(a, uint32(H)+44))
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = Vq
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = 0
	Fn10764(m, H, b+688, H+40)
	a = m.M
	Ca = *(*int32)(unsafe.Add(a, uint32(H)))
	if Ca == -1 {
		goto oY
	}
	goto o2
o3:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = Cf
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = b + 488
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b + 767
	fw = b + 616
	Vw = m.G0
	I = Vw - 80
	m.G0 = I
	Vx = *(*int32)(unsafe.Add(a, uint32(b+408)))
o4:
	Fn8673(m, I+40, Vx)
	a = m.M
	Vy = *(*int32)(unsafe.Add(a, uint32(I)+40))
	switch Vy {
	case 0:
		goto o5
	default:
	case 2:
		goto o6
	}
	ahi = *(*int64)(unsafe.Add(a, uint32(I)+72))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = ahi
	ahj = *(*int64)(unsafe.Add(a, uint32(I)+64))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = ahj
	ahk = *(*int64)(unsafe.Add(a, uint32(I)+56))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = ahk
	ahl = *(*int64)(unsafe.Add(a, uint32(I)+48))
	*(*int64)(unsafe.Add(a, uint32(I))) = ahl
	Fn8600(m, 19766048, 40, I, 19763416, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oI:
	Fn8570(m, jY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oF:
	Cg = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Cg {
		goto dc
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = Ch
	if Ch != 0 {
		goto dc
	}
	Fn2144(m, fv)
	a = m.M
dc:
	m.G0 = a0 + 80
	goto o3
oG:
	Fn8566(m, a0+40)
	a = m.M
	goto oJ
o7:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+408))
	Ck = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < Ck {
		goto a
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = Cl
	if Cl != 0 {
		goto a
	}
	Fn2144(m, pE)
	a = m.M
	goto a
dd:
	*(*int32)(unsafe.Add(a, uint32(fw))) = Cj
	m.G0 = I + 80
	goto o7
o6:
	Cj = -1
	goto dd
o8:
	VA = *(*int32)(unsafe.Add(a, uint32(I)+36))
	*(*int32)(unsafe.Add(a, uint32(fw)+36)) = VA
	ahm = *(*int64)(unsafe.Add(a, uint32(I)+28))
	*(*int64)(unsafe.Add(a, uint32(fw)+28)) = ahm
	ahn = *(*int64)(unsafe.Add(a, uint32(I)+20))
	*(*int64)(unsafe.Add(a, uint32(fw)+20)) = ahn
	aho = *(*int64)(unsafe.Add(a, uint32(I)+12))
	*(*int64)(unsafe.Add(a, uint32(fw)+12)) = aho
	ahp = *(*int64)(unsafe.Add(a, uint32(I)+4))
	*(*int64)(unsafe.Add(a, uint32(fw)+4)) = ahp
	Cj = Ci
	goto dd
o5:
	Vz = *(*int32)(unsafe.Add(a, uint32(I)+44))
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = Vz
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = 0
	Fn10764(m, I, b+688, I+40)
	a = m.M
	Ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if Ci == -1 {
		goto o4
	}
	goto o8
o9:
	VE = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	*(*int32)(unsafe.Add(a, uint32(fx)+36)) = VE
	ahq = *(*int64)(unsafe.Add(a, uint32(aC)+28))
	*(*int64)(unsafe.Add(a, uint32(fx)+28)) = ahq
	ahr = *(*int64)(unsafe.Add(a, uint32(aC)+20))
	*(*int64)(unsafe.Add(a, uint32(fx)+20)) = ahr
	ahs = *(*int64)(unsafe.Add(a, uint32(aC)+12))
	*(*int64)(unsafe.Add(a, uint32(fx)+12)) = ahs
	aht = *(*int64)(unsafe.Add(a, uint32(aC)+4))
	*(*int64)(unsafe.Add(a, uint32(fx)+4)) = aht
	Cn = Cm
	goto oD
oC:
	Fn10764(m, aC, b+688, aC+40)
	a = m.M
	Cm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if Cm == -1 {
		goto oB
	}
	goto o9
pa:
	Fn8570(m, j0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ow:
	j0 = Fn4125(m)
	a = m.M
	if j0 == 0 {
		goto pb
	}
	VH = *(*int32)(unsafe.Add(a, uint32(j0)+4))
	VI = *(*int32)(unsafe.Add(a, _consts[50]))
	if VI == 2 {
		goto pc
	}
	Fn8564(m, fz+47)
	a = m.M
pc:
	VJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if VH == VJ {
		goto pa
	}
	Fn8565(m, fz+8, j0)
	a = m.M
pd:
	j1 = fz + 8
	ahu = *(*int64)(unsafe.Add(a, uint32(j1)+24))
	*(*int64)(unsafe.Add(a, uint32(fy)+32)) = ahu
	ahv = *(*int64)(unsafe.Add(a, uint32(j1)+16))
	*(*int64)(unsafe.Add(a, uint32(fy)+24)) = ahv
	ahw = *(*int64)(unsafe.Add(a, uint32(j1)+8))
	*(*int64)(unsafe.Add(a, uint32(fy)+16)) = ahw
	ahx = *(*int64)(unsafe.Add(a, uint32(j1)))
	*(*int64)(unsafe.Add(a, uint32(fy)+8)) = ahx
	Cr = 1
	goto ox
pb:
	Fn8566(m, fz+8)
	a = m.M
	goto pd
pe:
	VO = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	*(*int32)(unsafe.Add(a, uint32(fA)+36)) = VO
	ahy = *(*int64)(unsafe.Add(a, uint32(aD)+28))
	*(*int64)(unsafe.Add(a, uint32(fA)+28)) = ahy
	ahz = *(*int64)(unsafe.Add(a, uint32(aD)+20))
	*(*int64)(unsafe.Add(a, uint32(fA)+20)) = ahz
	ahA = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	*(*int64)(unsafe.Add(a, uint32(fA)+12)) = ahA
	ahB = *(*int64)(unsafe.Add(a, uint32(aD)+4))
	*(*int64)(unsafe.Add(a, uint32(fA)+4)) = ahB
	Ct = Cs
	goto oA
oz:
	Fn10764(m, aD, b+688, aD+40)
	a = m.M
	Cs = *(*int32)(unsafe.Add(a, uint32(aD)))
	if Cs == -1 {
		goto oy
	}
	goto pe
oe:
	pG = Cx
	goto of
og:
	VW = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	*(*int32)(unsafe.Add(a, uint32(j3))) = pG
	*(*int32)(unsafe.Add(a, uint32(j3)+4)) = VW
	m.G0 = ej + 16
	goto cW
nQ:
	Fn8570(m, j5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nO:
	Fn8566(m, fC+8)
	a = m.M
	goto nR
de:
	if CD != 0 {
		Fn12726(m, CE)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = CQ
	Y = CD
	Z = CR
	aa = G
	goto c
df:
	CJ = 72
	pM = CE
	pN = CI + pL*CJ
	CK = pL
	CL = gR * CJ
pf:
	CM = b + 688
	j9 = 72
	base.MemoryCopy(m, CM, pM, j9)
	CN = b + 616
	CO = 1
	Wd = *(*int32)(unsafe.Add(a, uint32(v)+60))
	We = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn10339(m, CN, ab, CM, fj&CO, Wd, We)
	a = m.M
	base.MemoryCopy(m, pN, CN, j9)
	CP = CK + CO
	pO = CL + -72
	if pO != 0 {
		pM = pM + j9
		pN = pN + j9
		CK = CP
		CL = pO
		goto pf
	}
	CQ = CP
	CR = pO
	goto de
nJ:
	if gR == 0 {
		CQ = j7
		CR = K
		goto de
	}
	Wc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	CI = Wc
	pL = j7
	goto df
pg:
	Wa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Wb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	CI = Wa
	pL = Wb
	goto df
nK:
	pI = 4
	CG = *(*int32)(unsafe.Add(a, uint32(j8)))
	V5 = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	CH = CG << 1
	if uint32(pH) < uint32(CH) {
		goto ph
	}
	pJ = pH
pi:
	if uint32(pJ) < uint32(pI) {
		goto pj
	}
	pK = pJ
pk:
	Fn8635(m, ek+pI, CG, V5, pK, 8, 72)
	a = m.M
	V6 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if V6 != 1 {
		goto pl
	}
	V7 = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	V8 = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	Fn8633(m, V7, V8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ph:
	pJ = CH
	goto pi
pj:
	pK = pI
	goto pk
pl:
	V9 = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	*(*int32)(unsafe.Add(a, uint32(j8))) = pK
	*(*int32)(unsafe.Add(a, uint32(j8)+4)) = V9
	m.G0 = ek + 16
	goto pg
cZ:
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	CV = 72
	base.MemoryCopy(m, Wp+pP*CV, b+688, CV)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pP + 1
	aE = Q
	aF = K
	aG = G
	goto e
nD:
	pR = CU
	goto nE
nF:
	Wo = *(*int32)(unsafe.Add(a, uint32(el)+8))
	*(*int32)(unsafe.Add(a, uint32(ka))) = pR
	*(*int32)(unsafe.Add(a, uint32(ka)+4)) = Wo
	m.G0 = el + 16
	goto cZ
p:
	Xr = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+488))
	Xs = *(*int32)(unsafe.Add(a, uint32(Ec)+8))
	if Xr != Xs {
		goto cr
	}
	CW = Ec
	cn = fF
	em = fG
	co = fH
	goto nw
dg:
	Fn2144(m, A)
	a = m.M
	fF = D9
	fG = Ea
	fH = Eb
	goto p
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = qh
	kr = b + 408
	DZ = *(*int32)(unsafe.Add(a, uint32(kr)+12))
	qi = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	Xk = base.I32_div_u_s(DZ-qi, int32(72))
	if DZ == qi {
		goto pm
	}
	es = qi
	D0 = Xk
pn:
	Fn9357(m, es+16)
	a = m.M
	D1 = es + 56
	Xl = *(*int32)(unsafe.Add(a, uint32(D1)))
	if Xl == -1 {
		goto po
	}
	Fn9358(m, D1)
	a = m.M
po:
	Xm = *(*int32)(unsafe.Add(a, uint32(es)))
	if Xm != -1 {
		goto pp
	}
	ks = *(*int32)(unsafe.Add(a, uint32(es+4)))
	Xn = 0
	Xo = *(*int32)(unsafe.Add(a, _consts[19]))
	if Xn < Xo {
		goto pq
	}
	Fn8601(m, ks)
	a = m.M
X:
	D4 = D0 + -1
	if D4 != 0 {
		es = es + 72
		D0 = D4
		goto pn
	}
pm:
	Xp = *(*int32)(unsafe.Add(a, uint32(kr)+8))
	if Xp == 0 {
		goto pr
	}
	Xq = *(*int32)(unsafe.Add(a, uint32(kr)))
	Fn12725(m, Xq)
	a = m.M
pr:
	D5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < D5 {
		goto dh
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = D6
	if D6 != 0 {
		goto dh
	}
	Fn2144(m, ac)
	a = m.M
dh:
	D7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < D7 {
		fF = gX
		fG = gY
		fH = gZ
		goto p
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = D8
	if D8 != 0 {
		fF = gX
		fG = gY
		fH = gZ
		goto p
	}
	D9 = gX
	Ea = gY
	Eb = gZ
	goto dg
ps:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pt:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pu:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nC:
	DA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	WY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = WY
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = kj
	DB = DA * 72
	DC = kj + DB
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = DC
	if DA == 0 {
		qh = kj
		gX = cn
		gY = em
		gZ = co
		goto aQ
	}
	ap = kj
	DD = cn
	DE = DB
	DF = em
	DG = co
pv:
	DH = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	if DH == -2 {
		goto pw
	}
	aim = *(*int64)(unsafe.Add(a, uint32(ap+60)))
	*(*int64)(unsafe.Add(a, uint32(z0))) = aim
	WZ = *(*int32)(unsafe.Add(a, uint32(ap+68)))
	*(*int32)(unsafe.Add(a, uint32(z0)+8)) = WZ
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = DH
	ain = *(*int64)(unsafe.Add(a, uint32(ap)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ain
	aio = *(*int64)(unsafe.Add(a, uint32(ap)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aio
	aip = *(*int64)(unsafe.Add(a, uint32(ap)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aip
	aiq = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aiq
	air = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = air
	ais = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ais
	ait = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ait
	DI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= DI {
		goto px
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = DI + 1
px:
	cq = b + 264
	W0 = m.G0
	ep = W0 - 16
	m.G0 = ep
	Fn9690(m, ep, A)
	a = m.M
	DJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < DJ {
		goto di
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = DK
	if DK != 0 {
		goto di
	}
	Fn2144(m, A)
	a = m.M
di:
	DL = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	if DL == -1 {
		goto py
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(cq)+64))
	if p9 != DL {
		goto pz
	}
	Fn10260(m, b+320)
	a = m.M
pz:
	*(*int32)(unsafe.Add(a, uint32(cq)+64)) = p9 + 1
	W1 = *(*int32)(unsafe.Add(a, uint32(cq)+60))
	DM = W1 + p9<<4
	aiu = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(DM))) = aiu
	aiv = *(*int64)(unsafe.Add(a, uint32(ep)+8))
	*(*int64)(unsafe.Add(a, uint32(DM)+8)) = aiv
pA:
	base.MemoryCopy(m, b+688, cq, int32(72))
	m.G0 = ep + 16
	W2 = 0
	W3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if W3 <= W2 {
		goto pt
	}
	kl = *(*int32)(unsafe.Add(a, uint32(v)+56))
	DN = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < DN {
		goto pB
	}
	*(*int32)(unsafe.Add(a, uint32(kl))) = DN + 1
pB:
	km = *(*int32)(unsafe.Add(a, uint32(v)+64))
	kn = *(*int32)(unsafe.Add(a, uint32(v)+60))
	DO = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if DO == -1 {
		goto pC
	}
	qa = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if qa != DO {
		goto dj
	}
	W4 = m.G0
	eq = W4 - 16
	m.G0 = eq
	qb = 4
	DP = *(*int32)(unsafe.Add(a, uint32(ay)))
	W5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	DQ = DP << 1
	if uint32(qb) < uint32(DQ) {
		goto pD
	}
	qc = qb
pE:
	Fn8635(m, eq+qb, DP, W5, qc, 8, 16)
	a = m.M
	W6 = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if W6 != 1 {
		goto pF
	}
	W7 = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	W8 = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	Fn8633(m, W7, W8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pG:
	aih = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aih
	aii = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aii
	aij = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aij
	aik = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aik
	ail = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(f))) = ail
	goto cX
nx:
	WW = m.G0
	cp = WW - 32
	m.G0 = cp
	*(*int32)(unsafe.Add(a, uint32(cp)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = 19590479
	WX = 1
	*(*uint16)(unsafe.Add(a, uint32(cp)+28)) = uint16(WX)
	*(*int32)(unsafe.Add(a, uint32(cp)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(cp)+20)) = cp + 12
	Fn11145(m, cp+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nB:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	C2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if C2 == -2 {
		goto pH
	}
	if !(C2 < 1) {
		Fn12726(m, kb)
		a = m.M
	}
aR:
	Wu = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Fn10267(m, b+264, Wu+8, b+552, ag)
	a = m.M
	Wv = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch Wv + 1 {
	case 0:
		goto pI
	case 1:
		goto pJ
	default:
		goto pG
	}
ny:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+488))
	C0 = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < C0 {
		Y = cn
		Z = em
		aa = co
		goto c
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = C1
	if C1 != 0 {
		Y = cn
		Z = em
		aa = co
		goto c
	}
	Fn2144(m, pT)
	a = m.M
	Y = cn
	Z = em
	aa = co
	goto c
pH:
	C3 = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < C3 {
		goto aR
	}
	C4 = C3 + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = C4
	if C4 != 0 {
		goto aR
	}
	Fn2144(m, kb)
	a = m.M
	goto aR
dk:
	Dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < Dw {
		goto dl
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = Dx
	if Dx != 0 {
		goto dl
	}
	Fn2144(m, ac)
	a = m.M
dl:
	if Dv == 0 {
		fF = gU
		fG = gV
		fH = gW
		goto p
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Dy {
		fF = gU
		fG = gV
		fH = gW
		goto p
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Dz
	if Dz != 0 {
		fF = gU
		fG = gV
		fH = gW
		goto p
	}
	D9 = gU
	Ea = gV
	Eb = gW
	goto dg
pK:
	Dv = 0
	gU = cn
	gV = em
	gW = co
	goto dk
pJ:
	WC = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Db = *(*int32)(unsafe.Add(a, uint32(b)+272))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	WD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(gT) <= uint32(WD-kf) {
		goto pL
	}
	kg = b + 68
	WE = m.G0
	en = WE - 16
	m.G0 = en
	pU = gT + kf
	if uint32(gT) <= uint32(pU) {
		goto pM
	}
	Dc = 0
	Fn8633(m, Dc, Dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pI:
	gS = b + 688
	kc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Ww = m.G0
	fD = Ww - 48
	m.G0 = fD
	Wx = Fn1807(m, ax, A, kc)
	a = m.M
	if -1 < Wx {
		KC = 0
		goto pN
	}
	kd = Fn4125(m)
	a = m.M
	if kd == 0 {
		goto pO
	}
	Wy = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	Wz = *(*int32)(unsafe.Add(a, _consts[50]))
	if Wz == 2 {
		goto pP
	}
	Fn8564(m, fD+47)
	a = m.M
pP:
	WA = *(*int32)(unsafe.Add(a, _consts[51]))
	if Wy == WA {
		goto pQ
	}
	Fn8565(m, fD+8, kd)
	a = m.M
pR:
	ke = fD + 8
	ah4 = *(*int64)(unsafe.Add(a, uint32(ke)+24))
	*(*int64)(unsafe.Add(a, uint32(gS)+32)) = ah4
	ah5 = *(*int64)(unsafe.Add(a, uint32(ke)+16))
	*(*int64)(unsafe.Add(a, uint32(gS)+24)) = ah5
	ah6 = *(*int64)(unsafe.Add(a, uint32(ke)+8))
	*(*int64)(unsafe.Add(a, uint32(gS)+16)) = ah6
	ah7 = *(*int64)(unsafe.Add(a, uint32(ke)))
	*(*int64)(unsafe.Add(a, uint32(gS)+8)) = ah7
	KC = 1
pN:
	*(*int64)(unsafe.Add(a, uint32(gS))) = KC
	C5 = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < C5 {
		goto dm
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = C6
	if C6 != 0 {
		goto dm
	}
	Fn2144(m, kc)
	a = m.M
dm:
	C7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < C7 {
		goto dn
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = C8
	if C8 != 0 {
		goto dn
	}
	Fn2144(m, A)
	a = m.M
dn:
	m.G0 = fD + 48
	ah8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	if ah8 != 1 {
		goto pK
	}
	KD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = KD
	KE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = KE
	KF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = KF
	KG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = KG
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = KG
	ah9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ah9
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = KF
	aia = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = aia
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = KE
	aib = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = aib
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = KD
	aic = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = aic
	WB = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = WB
	C9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < C9 {
		goto o
	}
	Da = C9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = Da
	if Da != 0 {
		goto o
	}
	Fn2144(m, ac)
	a = m.M
	goto o
pQ:
	Fn8570(m, kd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pO:
	Fn8566(m, fD+8)
	a = m.M
	goto pR
do:
	if WC != 0 {
		Fn12726(m, Db)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p8
	Dv = 1
	gU = Dt
	gV = p8
	gW = Du
	goto dk
dp:
	Dg = 72
	pZ = Db
	p0 = Df + pY*Dg
	Dh = gT * Dg
	Di = pY
pS:
	base.MemoryCopy(m, b+688, pZ, int32(72))
	Dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Dj {
		goto pT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Dj + 1
pT:
	Fn9690(m, b+616, A)
	a = m.M
	Dk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Dk {
		goto dq
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Dl
	if Dl != 0 {
		goto dq
	}
	Fn2144(m, A)
	a = m.M
dq:
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if p1 == -1 {
		goto pU
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if p2 != p1 {
		goto dr
	}
	WN = m.G0
	eo = WN - 16
	m.G0 = eo
	p3 = 4
	Dm = *(*int32)(unsafe.Add(a, uint32(ay)))
	WO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Dn = Dm << 1
	if uint32(p3) < uint32(Dn) {
		goto pV
	}
	p4 = p3
pW:
	Fn8635(m, eo+p3, Dm, WO, p4, 8, 16)
	a = m.M
	WP = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if WP != 1 {
		goto pX
	}
	WQ = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	WR = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	Fn8633(m, WQ, WR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pL:
	if gT == 0 {
		Dt = cn
		p8 = kf
		Du = co
		goto do
	}
	WM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Df = WM
	pY = kf
	goto dp
pY:
	WK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	WL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Df = WK
	pY = WL
	goto dp
pM:
	pV = 4
	Dd = *(*int32)(unsafe.Add(a, uint32(kg)))
	WF = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	De = Dd << 1
	if uint32(pU) < uint32(De) {
		goto pZ
	}
	pW = pU
p0:
	if uint32(pW) < uint32(pV) {
		goto p1
	}
	pX = pW
p2:
	Fn8635(m, en+pV, Dd, WF, pX, 8, 72)
	a = m.M
	WG = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if WG != 1 {
		goto p3
	}
	WH = *(*int32)(unsafe.Add(a, uint32(en)+8))
	WI = *(*int32)(unsafe.Add(a, uint32(en)+12))
	Fn8633(m, WH, WI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pZ:
	pW = De
	goto p0
p1:
	pX = pV
	goto p2
p3:
	WJ = *(*int32)(unsafe.Add(a, uint32(en)+8))
	*(*int32)(unsafe.Add(a, uint32(kg))) = pX
	*(*int32)(unsafe.Add(a, uint32(kg)+4)) = WJ
	m.G0 = en + 16
	goto pY
p4:
	Dt = p6
	p8 = Dr
	Du = Do
	goto do
ds:
	ki = 72
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = p6
	Dp = b + 616
	p7 = b + 688
	base.MemoryCopy(m, Dp, p7, ki)
	Dq = 1
	WU = *(*int32)(unsafe.Add(a, uint32(v)+60))
	WV = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn10339(m, p7, ab, Dp, fj&Dq, WU, WV)
	a = m.M
	base.MemoryCopy(m, p0, p7, ki)
	Dr = Di + Dq
	Ds = Dh + -72
	if Ds != 0 {
		pZ = pZ + ki
		p0 = p0 + ki
		Dh = Ds
		Di = Dr
		goto pS
	}
	goto p4
pU:
	kh = Fn12723(m, 48)
	a = m.M
	if kh == 0 {
		goto pu
	}
	aif = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(kh)+8)) = aif
	aig = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(kh))) = aig
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = kh
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 3
	p6 = 1
	Do = p1
	goto ds
dr:
	WT = *(*int32)(unsafe.Add(a, uint32(b)+748))
	p5 = WT + p2<<4
	aid = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(p5))) = aid
	aie = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(p5)+8)) = aie
	p6 = p2 + 1
	Do = p5
	goto ds
pV:
	p4 = Dn
	goto pW
pX:
	WS = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = p4
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = WS
	m.G0 = eo + 16
	goto dr
p5:
	qh = DC
	gX = km
	gY = kp
	gZ = kn
	goto aQ
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = kp
	DT = b + 616
	DU = b + 688
	DV = 72
	base.MemoryCopy(m, DT, DU, DV)
	Fn9357(m, P)
	a = m.M
	Xb = 0
	aiy = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = aiy
	aiz = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = aiz
	aiA = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = aiA
	aiB = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aiB
	aiC = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(P))) = aiC
	base.MemoryCopy(m, DU, DT, DV)
	qd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Xc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if qd != Xc {
		goto du
	}
	kq = b + 68
	Xd = m.G0
	er = Xd - 16
	m.G0 = er
	qe = 4
	DW = *(*int32)(unsafe.Add(a, uint32(kq)))
	Xe = *(*int32)(unsafe.Add(a, uint32(kq)+4))
	DX = DW << 1
	if uint32(qe) < uint32(DX) {
		goto p6
	}
	qf = qe
p7:
	Fn8635(m, er+qe, DW, Xe, qf, 8, 72)
	a = m.M
	Xf = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if Xf != 1 {
		goto p8
	}
	Xg = *(*int32)(unsafe.Add(a, uint32(er)+8))
	Xh = *(*int32)(unsafe.Add(a, uint32(er)+12))
	Fn8633(m, Xg, Xh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pC:
	fE = Fn12723(m, 48)
	a = m.M
	if fE == 0 {
		goto ps
	}
	*(*int32)(unsafe.Add(a, uint32(fE)+12)) = km
	*(*int32)(unsafe.Add(a, uint32(fE)+8)) = kn
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = kl
	DS = 1
	*(*int32)(unsafe.Add(a, uint32(fE))) = DS
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 3
	kp = DS
	goto dt
pw:
	qh = ap + 72
	gX = DD
	gY = DF
	gZ = DG
	goto aQ
p9:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
py:
	kk = Fn12722(m, 48)
	a = m.M
	if kk == 0 {
		goto p9
	}
	aiw = *(*int64)(unsafe.Add(a, uint32(ep)+8))
	*(*int64)(unsafe.Add(a, uint32(kk)+8)) = aiw
	aix = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(kk))) = aix
	*(*int32)(unsafe.Add(a, uint32(cq)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(cq)+60)) = kk
	*(*int32)(unsafe.Add(a, uint32(cq)+56)) = 3
	goto pA
dj:
	Xa = *(*int32)(unsafe.Add(a, uint32(b)+748))
	ko = Xa + qa<<4
	*(*int32)(unsafe.Add(a, uint32(ko)+12)) = km
	*(*int32)(unsafe.Add(a, uint32(ko)+8)) = kn
	*(*int32)(unsafe.Add(a, uint32(ko)+4)) = kl
	DR = 1
	*(*int32)(unsafe.Add(a, uint32(ko))) = DR
	kp = qa + DR
	goto dt
pD:
	qc = DQ
	goto pE
pF:
	W9 = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = qc
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = W9
	m.G0 = eq + 16
	goto dj
du:
	qg = 72
	Xj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	base.MemoryCopy(m, Xj+qd*qg, b+688, qg)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qd + 1
	DY = DE + -72
	if DY != 0 {
		ap = ap + qg
		DD = km
		DE = DY
		DF = kp
		DG = kn
		goto pv
	}
	goto p5
p6:
	qf = DX
	goto p7
p8:
	Xi = *(*int32)(unsafe.Add(a, uint32(er)+8))
	*(*int32)(unsafe.Add(a, uint32(kq))) = qf
	*(*int32)(unsafe.Add(a, uint32(kq)+4)) = Xi
	m.G0 = er + 16
	goto du
pp:
	Fn9645(m, es)
	a = m.M
	goto X
pq:
	D2 = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < D2 {
		goto X
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = D3
	if D3 != 0 {
		goto X
	}
	Fn2144(m, ks)
	a = m.M
	goto X
dv:
	if Ed != 0 {
		Fn12726(m, Ee)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Eq
	Y = Ed
	Z = Er
	aa = G
	goto c
dw:
	Ej = 72
	qo = Ee
	qp = Ei + qn*Ej
	Ek = qn
	El = g0 * Ej
qa:
	Em = b + 688
	kv = 72
	base.MemoryCopy(m, Em, qo, kv)
	En = b + 616
	Eo = 1
	XD = *(*int32)(unsafe.Add(a, uint32(v)+60))
	XE = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn10339(m, En, ab, Em, fj&Eo, XD, XE)
	a = m.M
	base.MemoryCopy(m, qp, En, kv)
	Ep = Ek + Eo
	qq = El + -72
	if qq != 0 {
		qo = qo + kv
		qp = qp + kv
		Ek = Ep
		El = qq
		goto qa
	}
	Eq = Ep
	Er = qq
	goto dv
ns:
	if g0 == 0 {
		Eq = kt
		Er = K
		goto dv
	}
	XC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ei = XC
	qn = kt
	goto dw
qb:
	XA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	XB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Ei = XA
	qn = XB
	goto dw
nt:
	qk = 4
	Eg = *(*int32)(unsafe.Add(a, uint32(ku)))
	Xv = *(*int32)(unsafe.Add(a, uint32(ku)+4))
	Eh = Eg << 1
	if uint32(qj) < uint32(Eh) {
		goto qc
	}
	ql = qj
qd:
	if uint32(ql) < uint32(qk) {
		goto qe
	}
	qm = ql
qf:
	Fn8635(m, et+qk, Eg, Xv, qm, 8, 72)
	a = m.M
	Xw = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if Xw != 1 {
		goto qg
	}
	Xx = *(*int32)(unsafe.Add(a, uint32(et)+8))
	Xy = *(*int32)(unsafe.Add(a, uint32(et)+12))
	Fn8633(m, Xx, Xy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qc:
	ql = Eh
	goto qd
qe:
	qm = qk
	goto qf
qg:
	Xz = *(*int32)(unsafe.Add(a, uint32(et)+8))
	*(*int32)(unsafe.Add(a, uint32(ku))) = qm
	*(*int32)(unsafe.Add(a, uint32(ku)+4)) = Xz
	m.G0 = et + 16
	goto qb
np:
	if ax == 0 {
		goto dx
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if bG == 0 {
		goto qh
	}
	XI = *(*int32)(unsafe.Add(a, uint32(qr+84)))
	if XI&536870912 != 0 {
		goto qi
	}
qh:
	if qr == 20193232 {
		goto qj
	}
	XJ = Fn2627(m, qr, 20193232)
	a = m.M
	if XJ == 0 {
		goto dx
	}
qj:
	XK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, XK, 16792923)
	a = m.M
	qs = -1
dy:
	if -1 < qs {
		goto qk
	}
	bn = b + 696
	XM = 0
	XN = *(*int32)(unsafe.Add(a, _consts[1]))
	Et = XN + 88
	kw = *(*int32)(unsafe.Add(a, uint32(Et)))
	*(*int32)(unsafe.Add(a, uint32(Et))) = XM
	if kw == 0 {
		goto ql
	}
	XO = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	XP = *(*int32)(unsafe.Add(a, _consts[50]))
	if XP == 2 {
		goto qm
	}
	XQ = 0
	XR = m.G0
	fI = XR - 16
	m.G0 = fI
	Eu = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = XQ
	Ev = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+12)) = Ev
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = Eu
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = b + 767
	XS = *(*int32)(unsafe.Add(a, _consts[50]))
	if XS != 2 {
		goto qn
	}
	Fn4273(m, Ev)
	a = m.M
	XT = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = Eu
	XU = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if XU == XT {
		goto dz
	}
	Fn8563(m)
	a = m.M
dz:
	m.G0 = fI + 16
qm:
	XV = *(*int32)(unsafe.Add(a, _consts[51]))
	if XO == XV {
		goto qo
	}
	kx = b + 696
	Ew = 0
	XW = m.G0
	Ex = 48
	ai = XW - Ex
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = kw
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+8)) = uint8(Ew)
	*(*uint8)(unsafe.Add(a, uint32(ai)+36)) = uint8(Ew)
	XX = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+47)) = uint8(XX)
	Fn11411(m, ai+36, ai+47)
	a = m.M
	aiN = *(*int64)(unsafe.Add(a, uint32(ai)+32))
	*(*int64)(unsafe.Add(a, uint32(kx)+24)) = aiN
	aiO = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(kx)+16)) = aiO
	aiP = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(kx)+8)) = aiP
	aiQ = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(kx))) = aiQ
	m.G0 = ai + Ex
qp:
	KI = *(*int64)(unsafe.Add(a, uint32(bn)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = KJ
	KK = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = KK
	KL = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = KL
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = KL
	aiR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = aiR
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = KK
	aiS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = aiS
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = KJ
	aiT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = aiT
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = KI
	aiU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = aiU
	XY = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = XY
	XZ = 0
	kz = *(*int32)(unsafe.Add(a, uint32(b+408)))
	X0 = *(*int32)(unsafe.Add(a, _consts[19]))
	if XZ < X0 {
		goto qq
	}
	Fn8601(m, kz)
	a = m.M
qr:
	goto j
qo:
	Fn8570(m, kw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qk:
	X1 = 0
	X2 = *(*int32)(unsafe.Add(a, _consts[19]))
	if X1 < X2 {
		goto qs
	}
	Fn8601(m, bG)
	a = m.M
	Y = Q
	Z = K
	aa = G
	goto c
qi:
	XL = Fn1825(m, ax, bG, 1, 0)
	a = m.M
	qs = XL
	goto dy
dx:
	Fn4147(m, 16960634, 4369)
	a = m.M
	qs = -1
	goto dy
ql:
	ky = Fn12722(m, 8)
	a = m.M
	if ky != 0 {
		goto qt
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qn:
	Fn11406(m, fI+4)
	a = m.M
	goto dz
qt:
	*(*int32)(unsafe.Add(a, uint32(ky)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ky))) = 19765396
	Ey = 0
	*(*uint8)(unsafe.Add(a, uint32(bn)+28)) = uint8(Ey)
	*(*int32)(unsafe.Add(a, uint32(bn)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = ky
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(Ey)
	goto qp
qq:
	Ez = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < Ez {
		goto dA
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = EA
	if EA != 0 {
		goto dA
	}
	Fn2144(m, kz)
	a = m.M
dA:
	goto qr
qs:
	EB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < EB {
		Y = Q
		Z = K
		aa = G
		goto c
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = EC
	if EC != 0 {
		Y = Q
		Z = K
		aa = G
		goto c
	}
	Fn2144(m, bG)
	a = m.M
	Y = Q
	Z = K
	aa = G
	goto c
cy:
	aa5 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = aa5
	ali = *(*int64)(unsafe.Add(a, uint32(d)+144))
	*(*int64)(unsafe.Add(a, uint32(B)+28)) = ali
	alj = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = alj
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = IB
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = IE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ID
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = IF
	*(*int32)(unsafe.Add(a, uint32(B))) = IC
	r3 = d + 68
	IG = *(*int32)(unsafe.Add(a, uint32(r3)+4))
	IH = *(*int32)(unsafe.Add(a, uint32(r3)+8))
	if IH == 0 {
		goto qu
	}
	II = IH
	eI = IG
qv:
	Fn9357(m, eI+16)
	a = m.M
	IJ = eI + 56
	aa6 = *(*int32)(unsafe.Add(a, uint32(IJ)))
	if aa6 == -1 {
		goto qw
	}
	Fn9358(m, IJ)
	a = m.M
qw:
	aa7 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if aa7 != -1 {
		goto qx
	}
	lB = *(*int32)(unsafe.Add(a, uint32(eI+4)))
	aa8 = 0
	aa9 = *(*int32)(unsafe.Add(a, _consts[19]))
	if aa8 < aa9 {
		goto qy
	}
	Fn8601(m, lB)
	a = m.M
Y:
	IM = II + -1
	if IM != 0 {
		II = IM
		eI = eI + 72
		goto qv
	}
qu:
	aba = *(*int32)(unsafe.Add(a, uint32(r3)))
	if aba == 0 {
		goto qz
	}
	Fn12725(m, IG)
	a = m.M
qz:
	lG = d
	r8 = 1
	hA = cr
	goto am
z:
	ak2 = *(*int64)(unsafe.Add(a, uint32(d)+552))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = ak2
	ak3 = *(*int64)(unsafe.Add(a, uint32(d)+560))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = ak3
	aaF = *(*int32)(unsafe.Add(a, uint32(d)+568))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = aaF
	rO = ho
	lv = hp
	rP = hq
	rQ = hr
	rR = hs
	goto cx
dB:
	aaE = *(*int32)(unsafe.Add(a, uint32(d)+264))
	Fn12726(m, aaE-HN+-8)
	a = m.M
	ho = HO
	hp = HP
	hq = HQ
	hr = HR
	hs = HS
	goto z
Z:
	rK = *(*int32)(unsafe.Add(a, uint32(d)+392))
	HK = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < HK {
		goto dC
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(rK))) = HL
	if HL != 0 {
		goto dC
	}
	Fn2144(m, rK)
	a = m.M
dC:
	rL = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if rL == 0 {
		ho = f6
		hp = f7
		hq = f8
		hr = f9
		hs = ga
		goto z
	}
	HM = rL << 3
	if HM+rL == -17 {
		ho = f6
		hp = f7
		hq = f8
		hr = f9
		hs = ga
		goto z
	}
	HN = HM
	HO = f6
	HP = f7
	HQ = f8
	HR = f9
	HS = ga
	goto dB
aa:
	ak0 = *(*int64)(unsafe.Add(a, uint32(d)+520))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = ak0
	ak1 = *(*int64)(unsafe.Add(a, uint32(d)+528))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = ak1
	aaD = *(*int32)(unsafe.Add(a, uint32(d)+536))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aaD
	IB = lq
	IC = lr
	ID = ls
	IE = lt
	IF = lu
	goto cy
lC:
	cG = d + 688
	GP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ZP = m.G0
	a3 = ZP - 64
	m.G0 = a3
	k7 = *(*int32)(unsafe.Add(a, uint32(GP)))
	cH = Fn584(m, k7)
	a = m.M
	if cH != 0 {
		goto qA
	}
	k8 = Fn4125(m)
	a = m.M
	if k8 == 0 {
		goto qB
	}
	ZQ = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	ZR = *(*int32)(unsafe.Add(a, _consts[50]))
	if ZR == 2 {
		goto qC
	}
	Fn8564(m, a3+63)
	a = m.M
qC:
	ZS = *(*int32)(unsafe.Add(a, _consts[51]))
	if ZQ == ZS {
		goto qD
	}
	Fn8565(m, a3+16, k8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 1
qE:
	Fn10400(m, a3+48, a3+16)
	a = m.M
	bH = Fn12722(m, 72)
	a = m.M
	if bH == 0 {
		goto qF
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < GQ {
		goto qG
	}
	*(*int32)(unsafe.Add(a, uint32(k7))) = GQ + 1
qG:
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = -2147483608
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = k7
	GR = -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = GR
	akl = *(*int64)(unsafe.Add(a, uint32(a3)+48))
	*(*int64)(unsafe.Add(a, uint32(bH)+20)) = akl
	ZT = *(*int32)(unsafe.Add(a, uint32(a3)+56))
	*(*int32)(unsafe.Add(a, uint32(bH)+28)) = ZT
	*(*int32)(unsafe.Add(a, uint32(bH)+56)) = GR
	*(*int32)(unsafe.Add(a, uint32(bH)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(cG))) = 4294967296
qH:
	m.G0 = a3 + 64
	la = *(*int32)(unsafe.Add(a, uint32(d)+704))
	hi = *(*int32)(unsafe.Add(a, uint32(d)+700))
	hj = *(*int32)(unsafe.Add(a, uint32(d)+696))
	hk = *(*int32)(unsafe.Add(a, uint32(d)+692))
	lb = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if lb == -1 {
		goto qI
	}
	ZV = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = ZV
	akm = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = akm
	akn = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = akn
	rm = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if rm == 0 {
		lq = la
		lr = lb
		ls = hj
		lt = hi
		lu = hk
		goto aa
	}
	GS = rm << 3
	if GS+rm == -17 {
		lq = la
		lr = lb
		ls = hj
		lt = hi
		lu = hk
		goto aa
	}
	ZW = *(*int32)(unsafe.Add(a, uint32(d)+264))
	Fn12726(m, ZW-GS+-8)
	a = m.M
	lq = la
	lr = lb
	ls = hj
	lt = hi
	lu = hk
	goto aa
lD:
	fL = d + 688
	YV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	YW = m.G0
	fM = YW - 48
	m.G0 = fM
	FM = Fn2185(m, YV)
	a = m.M
	if FM == 0 {
		goto qJ
	}
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = FM
	FN = 0
qK:
	*(*int32)(unsafe.Add(a, uint32(fL))) = FN
	m.G0 = fM + 48
	Y0 = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if Y0 != 0 {
		goto qL
	}
	FO = *(*int32)(unsafe.Add(a, uint32(d)+692))
	Y1 = *(*int32)(unsafe.Add(a, uint32(FO)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = Y1
	*(*int32)(unsafe.Add(a, uint32(d)+396)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = FO
	qV = d + 708
	g9 = d + 696
	fN = d + 632
	FP = d + 748
	aI = qu
	cA = qv
	aJ = kA
A:
	Fn10351(m, d+408, d+392)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if qW == -2 {
		goto qM
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+416))
	N = *(*int32)(unsafe.Add(a, uint32(d)+412))
	if qW == -1 {
		goto qN
	}
	ajF = *(*int64)(unsafe.Add(a, uint32(d)+428))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = ajF
	ajG = *(*int64)(unsafe.Add(a, uint32(d)+436))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = ajG
	Y2 = *(*int32)(unsafe.Add(a, uint32(d)+444))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = Y2
	Y3 = *(*int32)(unsafe.Add(a, uint32(d)+424))
	Y4 = *(*int32)(unsafe.Add(a, uint32(d)+420))
	fU = Y3
	fV = qW
	fW = ar
	fX = Y4
	fY = N
aS:
	ri = *(*int32)(unsafe.Add(a, uint32(d)+392))
	GF = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < GF {
		goto dD
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(ri))) = GG
	if GG != 0 {
		goto dD
	}
	Fn2144(m, ri)
	a = m.M
dD:
	rj = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if rj == 0 {
		hc = fU
		hd = fV
		he = fW
		hf = fX
		hg = fY
		goto ab
	}
	GH = rj << 3
	if GH+rj == -17 {
		hc = fU
		hd = fV
		he = fW
		hf = fX
		hg = fY
		goto ab
	}
	GI = GH
	GJ = fU
	GK = fV
	GL = fW
	GM = fX
	GN = fY
qO:
	ZI = *(*int32)(unsafe.Add(a, uint32(d)+264))
	Fn12726(m, ZI-GI+-8)
	a = m.M
	hc = GJ
	hd = GK
	he = GL
	hf = GM
	hg = GN
ab:
	akh = *(*int64)(unsafe.Add(a, uint32(d)+552))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = akh
	aki = *(*int64)(unsafe.Add(a, uint32(d)+560))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = aki
	ZJ = *(*int32)(unsafe.Add(a, uint32(d)+568))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = ZJ
	rO = hc
	lv = hd
	rP = he
	rQ = hf
	rR = hg
	goto cx
qP:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	YT = m.G0
	cz = YT - 32
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = 19590536
	YU = 1
	*(*uint16)(unsafe.Add(a, uint32(cz)+28)) = uint16(YU)
	*(*int32)(unsafe.Add(a, uint32(cz)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(cz)+20)) = cz + 12
	Fn11145(m, cz+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qQ:
	goto ct
B:
	YR = *(*int32)(unsafe.Add(a, uint32(d)+480))
	FL = *(*int32)(unsafe.Add(a, uint32(d)+472))
	YS = *(*int32)(unsafe.Add(a, uint32(FL)+8))
	if YR == YS {
		EX = FL
		eu = g6
		kB = g7
		cs = g8
		goto lF
	}
	goto qQ
dE:
	Fn2144(m, L)
	a = m.M
	g6 = FI
	g7 = FJ
	g8 = FK
	goto B
dF:
	if base.B2i32(g1&255 == 1) == 0 {
		kP = Fu
		kQ = aH
		goto dG
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Fv {
		goto qR
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Fv + 1
qR:
	Fw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Fw {
		goto qS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = Fw + 1
qS:
	Fn9690(m, d+616, L)
	a = m.M
	Fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Fx {
		goto dH
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = Fy
	if Fy != 0 {
		goto dH
	}
	Fn2144(m, L)
	a = m.M
dH:
	g5 = Fn12723(m, 48)
	a = m.M
	if g5 == 0 {
		goto qP
	}
	ajo = *(*int64)(unsafe.Add(a, uint32(d)+624))
	*(*int64)(unsafe.Add(a, uint32(g5)+8)) = ajo
	ajp = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(g5))) = ajp
	YI = 0
	ajq = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(g3)+32)) = ajq
	ajr = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(g3)+24)) = ajr
	ajs = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(g3)+16)) = ajs
	ajt = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(g3)+8)) = ajt
	aju = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(g3))) = aju
	kN = *(*int32)(unsafe.Add(a, uint32(d)+76))
	YJ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if kN != YJ {
		goto dI
	}
	kO = d + 68
	YK = m.G0
	ey = YK - 16
	m.G0 = ey
	qT = 4
	Fz = *(*int32)(unsafe.Add(a, uint32(kO)))
	YL = *(*int32)(unsafe.Add(a, uint32(kO)+4))
	FA = Fz << 1
	if uint32(qT) < uint32(FA) {
		goto qT
	}
	qU = qT
qU:
	Fn8635(m, ey+qT, Fz, YL, qU, 8, 72)
	a = m.M
	YM = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if YM != 1 {
		goto qV
	}
	YN = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	YO = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	Fn8633(m, YN, YO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Fq {
		goto dJ
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Fr
	if Fr != 0 {
		goto dJ
	}
	Fn2144(m, aj)
	a = m.M
dJ:
	Fs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Fs {
		g6 = cw
		g7 = cx
		g8 = cy
		goto B
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = Ft
	if Ft == 0 {
		FI = cw
		FJ = cx
		FK = cy
		goto dE
	}
	g6 = cw
	g7 = cx
	g8 = cy
	goto B
qW:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lG:
	YG = m.G0
	cv = YG - 32
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = 19590479
	YH = 1
	*(*uint16)(unsafe.Add(a, uint32(cv)+28)) = uint16(YH)
	*(*int32)(unsafe.Add(a, uint32(cv)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(cv)+20)) = cv + 12
	Fn11145(m, cv+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	ai3 = *(*int64)(unsafe.Add(a, uint32(qy)))
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = ai3
	ai4 = *(*int64)(unsafe.Add(a, uint32(qy)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = ai4
	Yf = *(*int32)(unsafe.Add(a, uint32(qy)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = Yf
	if qA == 0 {
		goto qX
	}
	Yg = *(*int32)(unsafe.Add(a, uint32(d)+704))
	Yh = *(*int32)(unsafe.Add(a, uint32(d)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+632)) = Yh
	ai5 = *(*int64)(unsafe.Add(a, uint32(d)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+624)) = ai5
	ai6 = *(*int64)(unsafe.Add(a, uint32(d)+408))
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = ai6
	gb = Yg
	gc = qA
	gd = U
	ge = aH
	gf = fK
	goto aI
lM:
	Ye = Fn10344(m, d+264, cu, ct)
	a = m.M
	if Ye == 0 {
		Fu = ct
		kM = cu
		goto dF
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < E4 {
		cw = ct
		cx = aH
		cy = cu
		goto q
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = E5
	if E5 != 0 {
		cw = ct
		cx = aH
		cy = cu
		goto q
	}
	Fn2144(m, U)
	a = m.M
	cw = ct
	cx = aH
	cy = cu
	goto q
lL:
	Yd = Fn10344(m, d+264, U, aH)
	a = m.M
	if Yd == 0 {
		Fu = eu
		kM = cs
		goto dF
	}
	if fK < 1 {
		cw = eu
		cx = aH
		cy = cs
		goto q
	}
	Fn12726(m, U)
	a = m.M
	cw = eu
	cx = aH
	cy = cs
	goto q
lH:
	qD = *(*int32)(unsafe.Add(a, uint32(d)+472))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < qE {
		g4 = qE
		goto dK
	}
	kD = qE + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = kD
	if kD != 0 {
		g4 = kD
		goto dK
	}
	Fn2144(m, qD)
	a = m.M
	g4 = kD
dK:
	qF = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if qF == 0 {
		ht = g4
		hu = -1
		hv = eu
		hw = kB
		hx = cs
		goto U
	}
	E2 = -1
	E3 = qF << 3
	if E3+qF == -17 {
		ht = g4
		hu = E2
		hv = eu
		hw = kB
		hx = cs
		goto U
	}
	H0 = E3
	H1 = g4
	H2 = E2
	H3 = eu
	H4 = kB
	H5 = cs
	goto lN
qX:
	*(*int32)(unsafe.Add(a, uint32(d)+560)) = fK
	*(*int32)(unsafe.Add(a, uint32(d)+552)) = U
	E6 = aH * 72
	qG = U + E6
	*(*int32)(unsafe.Add(a, uint32(d)+564)) = qG
	if aH == 0 {
		qQ = U
		qR = aH
		goto aT
	}
	aq = U
	E7 = E6
	E8 = aH
qY:
	kE = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	if kE == -2 {
		goto qZ
	}
	ai7 = *(*int64)(unsafe.Add(a, uint32(aq+60)))
	*(*int64)(unsafe.Add(a, uint32(EW))) = ai7
	Yi = *(*int32)(unsafe.Add(a, uint32(aq+68)))
	*(*int32)(unsafe.Add(a, uint32(EW)+8)) = Yi
	ai8 = *(*int64)(unsafe.Add(a, uint32(aq)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+736)) = ai8
	ai9 = *(*int64)(unsafe.Add(a, uint32(aq)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = ai9
	aja = *(*int64)(unsafe.Add(a, uint32(aq)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+720)) = aja
	ajb = *(*int64)(unsafe.Add(a, uint32(aq)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+712)) = ajb
	ajc = *(*int64)(unsafe.Add(a, uint32(aq)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+704)) = ajc
	ajd = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+696)) = ajd
	aje = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(d)+688)) = aje
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = kE
	E9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < E9 {
		goto q0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = E9 + 1
q0:
	Fn9690(m, d+488, L)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qH {
		qI = qH
		goto dL
	}
	kF = qH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kF
	if kF != 0 {
		qI = kF
		goto dL
	}
	Fn2144(m, L)
	a = m.M
	qI = kF
dL:
	if kE == -1 {
		goto q1
	}
	kG = *(*int32)(unsafe.Add(a, uint32(d)+752))
	if kG != kE {
		goto dM
	}
	kH = d + 744
	Yj = m.G0
	ev = Yj - 16
	m.G0 = ev
	qJ = 4
	Fa = *(*int32)(unsafe.Add(a, uint32(kH)))
	Yk = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	Fb = Fa << 1
	if uint32(qJ) < uint32(Fb) {
		goto q2
	}
	qK = qJ
q3:
	Fn8635(m, ev+qJ, Fa, Yk, qK, 8, 16)
	a = m.M
	Yl = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if Yl != 1 {
		goto q4
	}
	Ym = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	Yn = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	Fn8633(m, Ym, Yn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+556)) = qQ
	kK = d + 552
	Fk = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	qS = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	Yz = base.I32_div_u_s(Fk-qS, int32(72))
	if Fk == qS {
		goto q5
	}
	ex = qS
	Fl = Yz
q6:
	Fn9357(m, ex+16)
	a = m.M
	Fm = ex + 56
	YA = *(*int32)(unsafe.Add(a, uint32(Fm)))
	if YA == -1 {
		goto q7
	}
	Fn9358(m, Fm)
	a = m.M
q7:
	YB = *(*int32)(unsafe.Add(a, uint32(ex)))
	if YB != -1 {
		goto q8
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ex+4)))
	YC = 0
	YD = *(*int32)(unsafe.Add(a, _consts[19]))
	if YC < YD {
		goto q9
	}
	Fn8601(m, kL)
	a = m.M
ac:
	Fp = Fl + -1
	if Fp != 0 {
		ex = ex + 72
		Fl = Fp
		goto q6
	}
q5:
	YE = *(*int32)(unsafe.Add(a, uint32(kK)+8))
	if YE == 0 {
		goto ra
	}
	YF = *(*int32)(unsafe.Add(a, uint32(kK)))
	Fn12725(m, YF)
	a = m.M
ra:
	cw = qG
	cx = qR
	cy = cs
	goto q
qZ:
	qQ = aq + 72
	qR = E8
	goto aT
rb:
	qQ = qG
	qR = qL
	goto aT
dN:
	*(*int32)(unsafe.Add(a, uint32(d)+752)) = Fd
	Fe = d + 616
	Ff = d + 688
	Fg = 72
	base.MemoryCopy(m, Fe, Ff, Fg)
	Fn9357(m, fJ)
	a = m.M
	Yq = 0
	ajj = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(fJ)+32)) = ajj
	ajk = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(fJ)+24)) = ajk
	ajl = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(fJ)+16)) = ajl
	ajm = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(fJ)+8)) = ajm
	ajn = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(fJ))) = ajn
	base.MemoryCopy(m, Ff, Fe, Fg)
	qM = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Yr = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if qM != Yr {
		goto dO
	}
	kJ = d + 68
	Ys = m.G0
	ew = Ys - 16
	m.G0 = ew
	qN = 4
	Fh = *(*int32)(unsafe.Add(a, uint32(kJ)))
	Yt = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	Fi = Fh << 1
	if uint32(qN) < uint32(Fi) {
		goto rc
	}
	qO = qN
rd:
	Fn8635(m, ew+qN, Fh, Yt, qO, 8, 72)
	a = m.M
	Yu = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if Yu != 1 {
		goto re
	}
	Yv = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	Yw = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	Fn8633(m, Yv, Yw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q1:
	kI = Fn12723(m, 48)
	a = m.M
	if kI == 0 {
		goto qW
	}
	ajh = *(*int64)(unsafe.Add(a, uint32(d)+496))
	*(*int64)(unsafe.Add(a, uint32(kI)+8)) = ajh
	aji = *(*int64)(unsafe.Add(a, uint32(d)+488))
	*(*int64)(unsafe.Add(a, uint32(kI))) = aji
	*(*int32)(unsafe.Add(a, uint32(d)+748)) = kI
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 3
	Fd = 1
	qL = qI
	goto dN
dM:
	Yp = *(*int32)(unsafe.Add(a, uint32(d)+748))
	Fc = Yp + kG<<4
	ajf = *(*int64)(unsafe.Add(a, uint32(d)+488))
	*(*int64)(unsafe.Add(a, uint32(Fc))) = ajf
	ajg = *(*int64)(unsafe.Add(a, uint32(d)+496))
	*(*int64)(unsafe.Add(a, uint32(Fc)+8)) = ajg
	Fd = kG + 1
	qL = kG
	goto dN
q2:
	qK = Fb
	goto q3
q4:
	Yo = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	*(*int32)(unsafe.Add(a, uint32(kH))) = qK
	*(*int32)(unsafe.Add(a, uint32(kH)+4)) = Yo
	m.G0 = ev + 16
	goto dM
dO:
	qP = 72
	Yy = *(*int32)(unsafe.Add(a, uint32(d)+72))
	base.MemoryCopy(m, Yy+qM*qP, d+688, qP)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = qM + 1
	Fj = E7 + -72
	if Fj != 0 {
		aq = aq + qP
		E7 = Fj
		E8 = qL
		goto qY
	}
	goto rb
rc:
	qO = Fi
	goto rd
re:
	Yx = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = qO
	*(*int32)(unsafe.Add(a, uint32(kJ)+4)) = Yx
	m.G0 = ew + 16
	goto dO
q8:
	Fn9645(m, ex)
	a = m.M
	goto ac
q9:
	Fn = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < Fn {
		goto ac
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = Fo
	if Fo != 0 {
		goto ac
	}
	Fn2144(m, kL)
	a = m.M
	goto ac
dG:
	if fK == -2 {
		goto rf
	}
	if !(fK < 1) {
		Fn12726(m, U)
		a = m.M
	}
aU:
	FE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < FE {
		goto dP
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = FF
	if FF != 0 {
		goto dP
	}
	Fn2144(m, aj)
	a = m.M
dP:
	FG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < FG {
		g6 = kP
		g7 = kQ
		g8 = kM
		goto B
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = FH
	if FH != 0 {
		g6 = kP
		g7 = kQ
		g8 = kM
		goto B
	}
	FI = kP
	FJ = kQ
	FK = kM
	goto dE
dI:
	YQ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	a1 = YQ + kN*72
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(a1))) = -1
	ajv = *(*int64)(unsafe.Add(a, uint32(d)+688))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = ajv
	FB = 1
	*(*int32)(unsafe.Add(a, uint32(a1)+64)) = FB
	*(*int32)(unsafe.Add(a, uint32(a1)+60)) = g5
	*(*int32)(unsafe.Add(a, uint32(a1)+56)) = 3
	ajw = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = ajw
	ajx = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = ajx
	ajy = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(a1)+32)) = ajy
	ajz = *(*int64)(unsafe.Add(a, uint32(d)+720))
	*(*int64)(unsafe.Add(a, uint32(a1)+40)) = ajz
	ajA = *(*int64)(unsafe.Add(a, uint32(d)+728))
	*(*int64)(unsafe.Add(a, uint32(a1)+48)) = ajA
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = kN + FB
	kP = kN
	kQ = g5
	goto dG
qT:
	qU = FA
	goto qU
qV:
	YP = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(kO))) = qU
	*(*int32)(unsafe.Add(a, uint32(kO)+4)) = YP
	m.G0 = ey + 16
	goto dI
rf:
	FC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < FC {
		goto aU
	}
	FD = FC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = FD
	if FD != 0 {
		goto aU
	}
	Fn2144(m, U)
	a = m.M
	goto aU
qJ:
	kR = Fn4125(m)
	a = m.M
	if kR == 0 {
		goto rg
	}
	YX = *(*int32)(unsafe.Add(a, uint32(kR)+4))
	YY = *(*int32)(unsafe.Add(a, _consts[50]))
	if YY == 2 {
		goto rh
	}
	Fn8564(m, fM+47)
	a = m.M
rh:
	YZ = *(*int32)(unsafe.Add(a, _consts[51]))
	if YX == YZ {
		goto ri
	}
	Fn8565(m, fM+8, kR)
	a = m.M
rj:
	kS = fM + 8
	ajB = *(*int64)(unsafe.Add(a, uint32(kS)+24))
	*(*int64)(unsafe.Add(a, uint32(fL)+32)) = ajB
	ajC = *(*int64)(unsafe.Add(a, uint32(kS)+16))
	*(*int64)(unsafe.Add(a, uint32(fL)+24)) = ajC
	ajD = *(*int64)(unsafe.Add(a, uint32(kS)+8))
	*(*int64)(unsafe.Add(a, uint32(fL)+16)) = ajD
	ajE = *(*int64)(unsafe.Add(a, uint32(kS)))
	*(*int64)(unsafe.Add(a, uint32(fL)+8)) = ajE
	FN = 1
	goto qK
ri:
	Fn8570(m, kR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rg:
	Fn8566(m, fM+8)
	a = m.M
	goto rj
qL:
	akj = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+520)) = akj
	akk = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+528)) = akk
	ZK = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = ZK
	ZL = *(*int32)(unsafe.Add(a, uint32(d)+704))
	ZM = *(*int32)(unsafe.Add(a, uint32(d)+700))
	ZN = *(*int32)(unsafe.Add(a, uint32(d)+696))
	rk = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if rk == 0 {
		goto rk
	}
	GO = rk << 3
	if GO+rk != -17 {
		ZO = *(*int32)(unsafe.Add(a, uint32(d)+264))
		Fn12726(m, ZO-GO+-8)
		a = m.M
	}
rk:
	lq = ZL
	lr = 1
	ls = ZN
	lt = ZM
	lu = kA
	goto aa
rl:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qN:
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = N
	Fn10343(m, d+688, d+452, 1, 0)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+700))
	fO = *(*int32)(unsafe.Add(a, uint32(d)+692))
	q0 = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if q0 == -1 {
		goto rm
	}
	ajH = *(*int64)(unsafe.Add(a, uint32(qV)))
	*(*int64)(unsafe.Add(a, uint32(d)+488)) = ajH
	ajI = *(*int64)(unsafe.Add(a, uint32(qV)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = ajI
	Y5 = *(*int32)(unsafe.Add(a, uint32(qV)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = Y5
	if q0 != 0 {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = fO
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = V
	FS = aK * 72
	FT = V + FS
	*(*int32)(unsafe.Add(a, uint32(d)+468)) = FT
	if aK == 0 {
		ra = V
		rb = aK
		goto aV
	}
	as = V
	FU = FS
	FV = aK
ro:
	kU = *(*int32)(unsafe.Add(a, uint32(as+56)))
	if kU == -2 {
		goto rp
	}
	ajJ = *(*int64)(unsafe.Add(a, uint32(as+60)))
	*(*int64)(unsafe.Add(a, uint32(FP))) = ajJ
	Y6 = *(*int32)(unsafe.Add(a, uint32(as+68)))
	*(*int32)(unsafe.Add(a, uint32(FP)+8)) = Y6
	ajK = *(*int64)(unsafe.Add(a, uint32(as)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+736)) = ajK
	ajL = *(*int64)(unsafe.Add(a, uint32(as)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = ajL
	ajM = *(*int64)(unsafe.Add(a, uint32(as)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+720)) = ajM
	ajN = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+712)) = ajN
	ajO = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+704)) = ajO
	ajP = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+696)) = ajP
	ajQ = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(d)+688)) = ajQ
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = kU
	FW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < FW {
		goto rq
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = FW + 1
rq:
	Fn9690(m, d+472, N)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < q1 {
		q2 = q1
		goto dQ
	}
	kV = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kV
	if kV != 0 {
		q2 = kV
		goto dQ
	}
	Fn2144(m, N)
	a = m.M
	q2 = kV
dQ:
	if kU == -1 {
		goto rr
	}
	kW = *(*int32)(unsafe.Add(a, uint32(d)+752))
	if kW != kU {
		goto dR
	}
	kX = d + 744
	Y7 = m.G0
	ez = Y7 - 16
	m.G0 = ez
	q3 = 4
	FX = *(*int32)(unsafe.Add(a, uint32(kX)))
	Y8 = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	FY = FX << 1
	if uint32(q3) < uint32(FY) {
		goto rs
	}
	q4 = q3
rt:
	Fn8635(m, ez+q3, FX, Y8, q4, 8, 16)
	a = m.M
	Y9 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if Y9 != 1 {
		goto ru
	}
	Za = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	Zb = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	Fn8633(m, Za, Zb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qM:
	qX = *(*int32)(unsafe.Add(a, uint32(d)+392))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	if 1073741823 < qY {
		ha = qY
		goto dS
	}
	kT = qY + -1
	*(*int32)(unsafe.Add(a, uint32(qX))) = kT
	if kT != 0 {
		ha = kT
		goto dS
	}
	Fn2144(m, qX)
	a = m.M
	ha = kT
dS:
	qZ = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if qZ == 0 {
		hc = ha
		hd = -1
		he = aI
		hf = cA
		hg = aJ
		goto ab
	}
	FQ = -1
	FR = qZ << 3
	if FR+qZ == -17 {
		hc = ha
		hd = FQ
		he = aI
		hf = cA
		hg = aJ
		goto ab
	}
	GI = FR
	GJ = ha
	GK = FQ
	GL = aI
	GM = cA
	GN = aJ
	goto qO
dT:
	Fn2144(m, N)
	a = m.M
	aI = GC
	cA = GD
	aJ = GE
	goto A
dU:
	if base.B2i32(g1&255 == 1) == 0 {
		k6 = aK
		goto dV
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Gp {
		goto rv
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Gp + 1
rv:
	Gq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Gq {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = Gq + 1
rw:
	Fn9690(m, d+616, N)
	a = m.M
	Gr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Gr {
		goto dW
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Gs
	if Gs != 0 {
		goto dW
	}
	Fn2144(m, N)
	a = m.M
dW:
	hb = Fn12723(m, 48)
	a = m.M
	if hb == 0 {
		goto rl
	}
	aj4 = *(*int64)(unsafe.Add(a, uint32(d)+624))
	*(*int64)(unsafe.Add(a, uint32(hb)+8)) = aj4
	aj5 = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(hb))) = aj5
	Zz = 0
	aj6 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(g9)+32)) = aj6
	aj7 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(g9)+24)) = aj7
	aj8 = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(g9)+16)) = aj8
	aj9 = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(g9)+8)) = aj9
	aka = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(g9))) = aka
	rf = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ZA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if rf != ZA {
		goto dX
	}
	k5 = d + 68
	ZB = m.G0
	eC = ZB - 16
	m.G0 = eC
	rg = 4
	Gt = *(*int32)(unsafe.Add(a, uint32(k5)))
	ZC = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	Gu = Gt << 1
	if uint32(rg) < uint32(Gu) {
		goto rx
	}
	rh = rg
ry:
	Fn8635(m, eC+rg, Gt, ZC, rh, 8, 72)
	a = m.M
	ZD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if ZD != 1 {
		goto rz
	}
	ZE = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	ZF = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	Fn8633(m, ZE, ZF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Gl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Gl {
		goto dY
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Gm
	if Gm != 0 {
		goto dY
	}
	Fn2144(m, ar)
	a = m.M
dY:
	Gn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Gn {
		aI = cD
		cA = cE
		aJ = cF
		goto A
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Go
	if Go != 0 {
		aI = cD
		cA = cE
		aJ = cF
		goto A
	}
	GC = cD
	GD = cE
	GE = cF
	goto dT
rA:
	Zy = Fn10344(m, d+264, cC, cB)
	a = m.M
	if Zy == 0 {
		k3 = cB
		k4 = cC
		goto dU
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Gj {
		cD = cB
		cE = aK
		cF = cC
		goto r
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Gk
	if Gk != 0 {
		cD = cB
		cE = aK
		cF = cC
		goto r
	}
	Fn2144(m, V)
	a = m.M
	cD = cB
	cE = aK
	cF = cC
	goto r
rB:
	Zx = Fn10344(m, d+264, V, aK)
	a = m.M
	if Zx == 0 {
		k3 = aI
		k4 = aJ
		goto dU
	}
	if 4294967293 < uint32(fO+-1) {
		cD = aI
		cE = aK
		cF = aJ
		goto r
	}
	Fn12726(m, V)
	a = m.M
	cD = aI
	cE = aK
	cF = aJ
	goto r
ad:
	Gf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Gf {
		goto dZ
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Gg
	if Gg != 0 {
		goto dZ
	}
	Fn2144(m, ar)
	a = m.M
dZ:
	Gh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Gh {
		fU = fP
		fV = fQ
		fW = fR
		fX = fS
		fY = fT
		goto aS
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Gi
	if Gi != 0 {
		fU = fP
		fV = fQ
		fW = fR
		fX = fS
		fY = fT
		goto aS
	}
	Fn2144(m, N)
	a = m.M
	fU = fP
	fV = fQ
	fW = fR
	fX = fS
	fY = fT
	goto aS
rm:
	if fO != -2 {
		goto rB
	}
	Fn9641(m, d+688, V)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(d)+696))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+692))
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if k2 == -1 {
		goto rA
	}
	aj2 = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = aj2
	aj3 = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = aj3
	Zw = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = Zw
	rd = *(*int32)(unsafe.Add(a, uint32(d)+704))
	re = *(*int32)(unsafe.Add(a, uint32(d)+700))
	Gd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Gd {
		fP = rd
		fQ = k2
		fR = cB
		fS = re
		fT = cC
		goto ad
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Ge
	if Ge != 0 {
		fP = rd
		fQ = k2
		fR = cB
		fS = re
		fT = cC
		goto ad
	}
	Fn2144(m, V)
	a = m.M
	fP = rd
	fQ = k2
	fR = cB
	fS = re
	fT = cC
	goto ad
rn:
	Zu = *(*int32)(unsafe.Add(a, uint32(d)+704))
	Zv = *(*int32)(unsafe.Add(a, uint32(d)+504))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = Zv
	aj0 = *(*int64)(unsafe.Add(a, uint32(d)+496))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = aj0
	aj1 = *(*int64)(unsafe.Add(a, uint32(d)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = aj1
	fP = Zu
	fQ = q0
	fR = V
	fS = aK
	fT = fO
	goto ad
rC:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = ra
	k0 = d + 456
	F7 = *(*int32)(unsafe.Add(a, uint32(k0)+12))
	rc = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	Zn = base.I32_div_u_s(F7-rc, int32(72))
	if F7 == rc {
		goto rD
	}
	eB = rc
	F8 = Zn
rE:
	Fn9357(m, eB+16)
	a = m.M
	F9 = eB + 56
	Zo = *(*int32)(unsafe.Add(a, uint32(F9)))
	if Zo == -1 {
		goto rF
	}
	Fn9358(m, F9)
	a = m.M
rF:
	Zp = *(*int32)(unsafe.Add(a, uint32(eB)))
	if Zp != -1 {
		goto rG
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(eB+4)))
	Zq = 0
	Zr = *(*int32)(unsafe.Add(a, _consts[19]))
	if Zq < Zr {
		goto rH
	}
	Fn8601(m, k1)
	a = m.M
ae:
	Gc = F8 + -1
	if Gc != 0 {
		eB = eB + 72
		F8 = Gc
		goto rE
	}
rD:
	Zs = *(*int32)(unsafe.Add(a, uint32(k0)+8))
	if Zs == 0 {
		goto rI
	}
	Zt = *(*int32)(unsafe.Add(a, uint32(k0)))
	Fn12725(m, Zt)
	a = m.M
rI:
	cD = aI
	cE = rb
	cF = aJ
	goto r
rp:
	ra = as + 72
	rb = FV
	goto aV
rJ:
	ra = FT
	rb = q5
	goto aV
d0:
	*(*int32)(unsafe.Add(a, uint32(d)+752)) = F0
	F1 = d + 616
	F2 = d + 688
	F3 = 72
	base.MemoryCopy(m, F1, F2, F3)
	Fn9357(m, fN)
	a = m.M
	Ze = 0
	ajV = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(fN)+32)) = ajV
	ajW = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(fN)+24)) = ajW
	ajX = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(fN)+16)) = ajX
	ajY = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = ajY
	ajZ = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(fN))) = ajZ
	base.MemoryCopy(m, F2, F1, F3)
	q6 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Zf = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if q6 != Zf {
		goto d1
	}
	kZ = d + 68
	Zg = m.G0
	eA = Zg - 16
	m.G0 = eA
	q7 = 4
	F4 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	Zh = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	F5 = F4 << 1
	if uint32(q7) < uint32(F5) {
		goto rK
	}
	q8 = q7
rL:
	Fn8635(m, eA+q7, F4, Zh, q8, 8, 72)
	a = m.M
	Zi = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if Zi != 1 {
		goto rM
	}
	Zj = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	Zk = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	Fn8633(m, Zj, Zk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rr:
	kY = Fn12723(m, 48)
	a = m.M
	if kY == 0 {
		goto rC
	}
	ajT = *(*int64)(unsafe.Add(a, uint32(d)+480))
	*(*int64)(unsafe.Add(a, uint32(kY)+8)) = ajT
	ajU = *(*int64)(unsafe.Add(a, uint32(d)+472))
	*(*int64)(unsafe.Add(a, uint32(kY))) = ajU
	*(*int32)(unsafe.Add(a, uint32(d)+748)) = kY
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 3
	F0 = 1
	q5 = q2
	goto d0
dR:
	Zd = *(*int32)(unsafe.Add(a, uint32(d)+748))
	FZ = Zd + kW<<4
	ajR = *(*int64)(unsafe.Add(a, uint32(d)+472))
	*(*int64)(unsafe.Add(a, uint32(FZ))) = ajR
	ajS = *(*int64)(unsafe.Add(a, uint32(d)+480))
	*(*int64)(unsafe.Add(a, uint32(FZ)+8)) = ajS
	F0 = kW + 1
	q5 = kW
	goto d0
rs:
	q4 = FY
	goto rt
ru:
	Zc = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	*(*int32)(unsafe.Add(a, uint32(kX))) = q4
	*(*int32)(unsafe.Add(a, uint32(kX)+4)) = Zc
	m.G0 = ez + 16
	goto dR
d1:
	q9 = 72
	Zm = *(*int32)(unsafe.Add(a, uint32(d)+72))
	base.MemoryCopy(m, Zm+q6*q9, d+688, q9)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = q6 + 1
	F6 = FU + -72
	if F6 != 0 {
		as = as + q9
		FU = F6
		FV = q5
		goto ro
	}
	goto rJ
rK:
	q8 = F5
	goto rL
rM:
	Zl = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = q8
	*(*int32)(unsafe.Add(a, uint32(kZ)+4)) = Zl
	m.G0 = eA + 16
	goto d1
rG:
	Fn9645(m, eB)
	a = m.M
	goto ae
rH:
	Ga = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < Ga {
		goto ae
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = Gb
	if Gb != 0 {
		goto ae
	}
	Fn2144(m, k1)
	a = m.M
	goto ae
dV:
	if fO == -2 {
		goto rN
	}
	if !(4294967293 < uint32(fO+-1)) {
		Fn12726(m, V)
		a = m.M
	}
aW:
	Gy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Gy {
		goto d2
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Gz
	if Gz != 0 {
		goto d2
	}
	Fn2144(m, ar)
	a = m.M
d2:
	GA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < GA {
		aI = k3
		cA = k6
		aJ = k4
		goto A
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = GB
	if GB != 0 {
		aI = k3
		cA = k6
		aJ = k4
		goto A
	}
	GC = k3
	GD = k6
	GE = k4
	goto dT
dX:
	ZH = *(*int32)(unsafe.Add(a, uint32(d)+72))
	a2 = ZH + rf*72
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(a2))) = -1
	akb = *(*int64)(unsafe.Add(a, uint32(d)+688))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = akb
	Gv = 1
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = Gv
	*(*int32)(unsafe.Add(a, uint32(a2)+60)) = hb
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = 3
	akc = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = akc
	akd = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = akd
	ake = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(a2)+32)) = ake
	akf = *(*int64)(unsafe.Add(a, uint32(d)+720))
	*(*int64)(unsafe.Add(a, uint32(a2)+40)) = akf
	akg = *(*int64)(unsafe.Add(a, uint32(d)+728))
	*(*int64)(unsafe.Add(a, uint32(a2)+48)) = akg
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = rf + Gv
	k6 = hb
	goto dV
rx:
	rh = Gu
	goto ry
rz:
	ZG = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	*(*int32)(unsafe.Add(a, uint32(k5))) = rh
	*(*int32)(unsafe.Add(a, uint32(k5)+4)) = ZG
	m.G0 = eC + 16
	goto dX
rN:
	Gw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Gw {
		goto aW
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Gx
	if Gx != 0 {
		goto aW
	}
	Fn2144(m, V)
	a = m.M
	goto aW
qF:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qD:
	Fn8570(m, k8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qA:
	hh = *(*int32)(unsafe.Add(a, uint32(cH)))
	if hh < 1073741824 {
		goto rO
	}
	ZU = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	k9 = ZU
aX:
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = GP
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = k9
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(cG))) = -1
	goto qH
qB:
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 0
	Fn8566(m, a3+16)
	a = m.M
	goto qE
rO:
	*(*int32)(unsafe.Add(a, uint32(cH))) = hh + 1
	rl = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if hh == 1073741823 {
		k9 = rl
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = hh
	if hh != 0 {
		k9 = rl
		goto aX
	}
	Fn2144(m, cH)
	a = m.M
	k9 = rl
	goto aX
qI:
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = la
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = hi
	*(*int32)(unsafe.Add(a, uint32(d)+396)) = hj
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = hk
	rn = d + 708
	hl = d + 696
	fZ = d + 632
	GT = d + 748
	aL = hj
	cI = hi
	aM = hk
C:
	Fn10376(m, d+408, d+392)
	a = m.M
	ro = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if ro == -2 {
		goto rP
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+416))
	O = *(*int32)(unsafe.Add(a, uint32(d)+412))
	if ro == -1 {
		goto rQ
	}
	ako = *(*int64)(unsafe.Add(a, uint32(d)+428))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = ako
	akp = *(*int64)(unsafe.Add(a, uint32(d)+436))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = akp
	ZX = *(*int32)(unsafe.Add(a, uint32(d)+444))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = ZX
	ZY = *(*int32)(unsafe.Add(a, uint32(d)+424))
	ZZ = *(*int32)(unsafe.Add(a, uint32(d)+420))
	f6 = ZY
	f7 = ro
	f8 = at
	f9 = ZZ
	ga = O
	goto Z
rR:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rQ:
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = O
	Fn10343(m, d+688, d+452, 1, 0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)+696))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+700))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+692))
	rs = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if rs == -1 {
		goto rS
	}
	akq = *(*int64)(unsafe.Add(a, uint32(rn)))
	*(*int64)(unsafe.Add(a, uint32(d)+488)) = akq
	akr = *(*int64)(unsafe.Add(a, uint32(rn)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = akr
	Z0 = *(*int32)(unsafe.Add(a, uint32(rn)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = Z0
	if rs != 0 {
		goto rT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = f0
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = W
	GW = aN * 72
	GX = W + GW
	*(*int32)(unsafe.Add(a, uint32(d)+468)) = GX
	if aN == 0 {
		rC = W
		rD = aN
		goto aY
	}
	au = W
	GY = GW
	GZ = aN
rU:
	ld = *(*int32)(unsafe.Add(a, uint32(au+56)))
	if ld == -2 {
		goto rV
	}
	aks = *(*int64)(unsafe.Add(a, uint32(au+60)))
	*(*int64)(unsafe.Add(a, uint32(GT))) = aks
	Z1 = *(*int32)(unsafe.Add(a, uint32(au+68)))
	*(*int32)(unsafe.Add(a, uint32(GT)+8)) = Z1
	akt = *(*int64)(unsafe.Add(a, uint32(au)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+736)) = akt
	aku = *(*int64)(unsafe.Add(a, uint32(au)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+728)) = aku
	akv = *(*int64)(unsafe.Add(a, uint32(au)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+720)) = akv
	akw = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+712)) = akw
	akx = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+704)) = akx
	aky = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+696)) = aky
	akz = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(d)+688)) = akz
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = ld
	G1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < G1 {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = G1 + 1
rW:
	Fn9690(m, d+472, O)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < rt {
		ru = rt
		goto d3
	}
	le = rt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = le
	if le != 0 {
		ru = le
		goto d3
	}
	Fn2144(m, O)
	a = m.M
	ru = le
d3:
	if ld == -1 {
		goto rX
	}
	lf = *(*int32)(unsafe.Add(a, uint32(d)+752))
	if lf != ld {
		goto d4
	}
	lg = d + 744
	Z2 = m.G0
	eD = Z2 - 16
	m.G0 = eD
	rv = 4
	G2 = *(*int32)(unsafe.Add(a, uint32(lg)))
	Z3 = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	G3 = G2 << 1
	if uint32(rv) < uint32(G3) {
		goto rY
	}
	rw = rv
rZ:
	Fn8635(m, eD+rv, G2, Z3, rw, 8, 16)
	a = m.M
	Z4 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if Z4 != 1 {
		goto r0
	}
	Z5 = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	Z6 = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	Fn8633(m, Z5, Z6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rP:
	rp = *(*int32)(unsafe.Add(a, uint32(d)+392))
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	if 1073741823 < rq {
		hm = rq
		goto d5
	}
	lc = rq + -1
	*(*int32)(unsafe.Add(a, uint32(rp))) = lc
	if lc != 0 {
		hm = lc
		goto d5
	}
	Fn2144(m, rp)
	a = m.M
	hm = lc
d5:
	rr = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if rr == 0 {
		ho = hm
		hp = -1
		hq = aL
		hr = cI
		hs = aM
		goto z
	}
	GU = -1
	GV = rr << 3
	if GV+rr == -17 {
		ho = hm
		hp = GU
		hq = aL
		hr = cI
		hs = aM
		goto z
	}
	HN = GV
	HO = hm
	HP = GU
	HQ = aL
	HR = cI
	HS = aM
	goto dB
d6:
	Fn2144(m, O)
	a = m.M
	aL = HH
	cI = HI
	aM = HJ
	goto C
d7:
	if base.B2i32(g1&255 == 1) == 0 {
		lp = aN
		goto d8
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Hu {
		goto r1
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Hu + 1
r1:
	Hv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < Hv {
		goto r2
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = Hv + 1
r2:
	Fn9690(m, d+616, O)
	a = m.M
	Hw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Hw {
		goto d9
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Hx
	if Hx != 0 {
		goto d9
	}
	Fn2144(m, O)
	a = m.M
d9:
	hn = Fn12723(m, 48)
	a = m.M
	if hn == 0 {
		goto rR
	}
	akN = *(*int64)(unsafe.Add(a, uint32(d)+624))
	*(*int64)(unsafe.Add(a, uint32(hn)+8)) = akN
	akO = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(hn))) = akO
	aau = 0
	akP = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(hl)+32)) = akP
	akQ = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(hl)+24)) = akQ
	akR = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(hl)+16)) = akR
	akS = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(hl)+8)) = akS
	akT = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(hl))) = akT
	rH = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aav = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if rH != aav {
		goto ea
	}
	lo = d + 68
	aaw = m.G0
	eG = aaw - 16
	m.G0 = eG
	rI = 4
	Hy = *(*int32)(unsafe.Add(a, uint32(lo)))
	aax = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	Hz = Hy << 1
	if uint32(rI) < uint32(Hz) {
		goto r3
	}
	rJ = rI
r4:
	Fn8635(m, eG+rI, Hy, aax, rJ, 8, 72)
	a = m.M
	aay = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if aay != 1 {
		goto r5
	}
	aaz = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	aaA = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	Fn8633(m, aaz, aaA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Hq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < Hq {
		goto eb
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Hr
	if Hr != 0 {
		goto eb
	}
	Fn2144(m, at)
	a = m.M
eb:
	Hs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Hs {
		aL = cL
		cI = cM
		aM = cN
		goto C
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Ht
	if Ht != 0 {
		aL = cL
		cI = cM
		aM = cN
		goto C
	}
	HH = cL
	HI = cM
	HJ = cN
	goto d6
r6:
	aat = Fn10344(m, d+264, cK, cJ)
	a = m.M
	if aat == 0 {
		lm = cJ
		ln = cK
		goto d7
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Ho {
		cL = cJ
		cM = aN
		cN = cK
		goto s
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Hp
	if Hp != 0 {
		cL = cJ
		cM = aN
		cN = cK
		goto s
	}
	Fn2144(m, W)
	a = m.M
	cL = cJ
	cM = aN
	cN = cK
	goto s
r7:
	aas = Fn10344(m, d+264, W, aN)
	a = m.M
	if aas == 0 {
		lm = aL
		ln = aM
		goto d7
	}
	if 4294967293 < uint32(f0+-1) {
		cL = aL
		cM = aN
		cN = aM
		goto s
	}
	Fn12726(m, W)
	a = m.M
	cL = aL
	cM = aN
	cN = aM
	goto s
af:
	Hk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < Hk {
		goto ec
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Hl
	if Hl != 0 {
		goto ec
	}
	Fn2144(m, at)
	a = m.M
ec:
	Hm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Hm {
		f6 = f1
		f7 = f2
		f8 = f3
		f9 = f4
		ga = f5
		goto Z
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Hn
	if Hn != 0 {
		f6 = f1
		f7 = f2
		f8 = f3
		f9 = f4
		ga = f5
		goto Z
	}
	Fn2144(m, O)
	a = m.M
	f6 = f1
	f7 = f2
	f8 = f3
	f9 = f4
	ga = f5
	goto Z
rS:
	if f0 != -2 {
		goto r7
	}
	Fn9641(m, d+688, W)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+696))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+692))
	ll = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if ll == -1 {
		goto r6
	}
	akL = *(*int64)(unsafe.Add(a, uint32(d)+708))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = akL
	akM = *(*int64)(unsafe.Add(a, uint32(d)+716))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = akM
	aar = *(*int32)(unsafe.Add(a, uint32(d)+724))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = aar
	rF = *(*int32)(unsafe.Add(a, uint32(d)+704))
	rG = *(*int32)(unsafe.Add(a, uint32(d)+700))
	Hi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Hi {
		f1 = rF
		f2 = ll
		f3 = cJ
		f4 = rG
		f5 = cK
		goto af
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Hj
	if Hj != 0 {
		f1 = rF
		f2 = ll
		f3 = cJ
		f4 = rG
		f5 = cK
		goto af
	}
	Fn2144(m, W)
	a = m.M
	f1 = rF
	f2 = ll
	f3 = cJ
	f4 = rG
	f5 = cK
	goto af
rT:
	aap = *(*int32)(unsafe.Add(a, uint32(d)+704))
	aaq = *(*int32)(unsafe.Add(a, uint32(d)+504))
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = aaq
	akJ = *(*int64)(unsafe.Add(a, uint32(d)+496))
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = akJ
	akK = *(*int64)(unsafe.Add(a, uint32(d)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = akK
	f1 = aap
	f2 = rs
	f3 = W
	f4 = aN
	f5 = f0
	goto af
r8:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = rC
	lj = d + 456
	Hc = *(*int32)(unsafe.Add(a, uint32(lj)+12))
	rE = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	aai = base.I32_div_u_s(Hc-rE, int32(72))
	if Hc == rE {
		goto r9
	}
	eF = rE
	Hd = aai
sa:
	Fn9357(m, eF+16)
	a = m.M
	He = eF + 56
	aaj = *(*int32)(unsafe.Add(a, uint32(He)))
	if aaj == -1 {
		goto sb
	}
	Fn9358(m, He)
	a = m.M
sb:
	aak = *(*int32)(unsafe.Add(a, uint32(eF)))
	if aak != -1 {
		goto sc
	}
	lk = *(*int32)(unsafe.Add(a, uint32(eF+4)))
	aal = 0
	aam = *(*int32)(unsafe.Add(a, _consts[19]))
	if aal < aam {
		goto sd
	}
	Fn8601(m, lk)
	a = m.M
ag:
	Hh = Hd + -1
	if Hh != 0 {
		eF = eF + 72
		Hd = Hh
		goto sa
	}
r9:
	aan = *(*int32)(unsafe.Add(a, uint32(lj)+8))
	if aan == 0 {
		goto se
	}
	aao = *(*int32)(unsafe.Add(a, uint32(lj)))
	Fn12725(m, aao)
	a = m.M
se:
	cL = aL
	cM = rD
	cN = aM
	goto s
rV:
	rC = au + 72
	rD = GZ
	goto aY
sf:
	rC = GX
	rD = rx
	goto aY
ed:
	*(*int32)(unsafe.Add(a, uint32(d)+752)) = G5
	G6 = d + 616
	G7 = d + 688
	G8 = 72
	base.MemoryCopy(m, G6, G7, G8)
	Fn9357(m, fZ)
	a = m.M
	Z9 = 0
	akE = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(fZ)+32)) = akE
	akF = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(fZ)+24)) = akF
	akG = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(fZ)+16)) = akG
	akH = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(fZ)+8)) = akH
	akI = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(fZ))) = akI
	base.MemoryCopy(m, G7, G6, G8)
	ry = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aaa = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ry != aaa {
		goto ee
	}
	li = d + 68
	aab = m.G0
	eE = aab - 16
	m.G0 = eE
	rz = 4
	G9 = *(*int32)(unsafe.Add(a, uint32(li)))
	aac = *(*int32)(unsafe.Add(a, uint32(li)+4))
	Ha = G9 << 1
	if uint32(rz) < uint32(Ha) {
		goto sg
	}
	rA = rz
sh:
	Fn8635(m, eE+rz, G9, aac, rA, 8, 72)
	a = m.M
	aad = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if aad != 1 {
		goto si
	}
	aae = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	aaf = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	Fn8633(m, aae, aaf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rX:
	lh = Fn12723(m, 48)
	a = m.M
	if lh == 0 {
		goto r8
	}
	akC = *(*int64)(unsafe.Add(a, uint32(d)+480))
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = akC
	akD = *(*int64)(unsafe.Add(a, uint32(d)+472))
	*(*int64)(unsafe.Add(a, uint32(lh))) = akD
	*(*int32)(unsafe.Add(a, uint32(d)+748)) = lh
	*(*int32)(unsafe.Add(a, uint32(d)+744)) = 3
	G5 = 1
	rx = ru
	goto ed
d4:
	Z8 = *(*int32)(unsafe.Add(a, uint32(d)+748))
	G4 = Z8 + lf<<4
	akA = *(*int64)(unsafe.Add(a, uint32(d)+472))
	*(*int64)(unsafe.Add(a, uint32(G4))) = akA
	akB = *(*int64)(unsafe.Add(a, uint32(d)+480))
	*(*int64)(unsafe.Add(a, uint32(G4)+8)) = akB
	G5 = lf + 1
	rx = lf
	goto ed
rY:
	rw = G3
	goto rZ
r0:
	Z7 = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	*(*int32)(unsafe.Add(a, uint32(lg))) = rw
	*(*int32)(unsafe.Add(a, uint32(lg)+4)) = Z7
	m.G0 = eD + 16
	goto d4
ee:
	rB = 72
	aah = *(*int32)(unsafe.Add(a, uint32(d)+72))
	base.MemoryCopy(m, aah+ry*rB, d+688, rB)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ry + 1
	Hb = GY + -72
	if Hb != 0 {
		au = au + rB
		GY = Hb
		GZ = rx
		goto rU
	}
	goto sf
sg:
	rA = Ha
	goto sh
si:
	aag = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	*(*int32)(unsafe.Add(a, uint32(li))) = rA
	*(*int32)(unsafe.Add(a, uint32(li)+4)) = aag
	m.G0 = eE + 16
	goto ee
sc:
	Fn9645(m, eF)
	a = m.M
	goto ag
sd:
	Hf = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < Hf {
		goto ag
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = Hg
	if Hg != 0 {
		goto ag
	}
	Fn2144(m, lk)
	a = m.M
	goto ag
d8:
	if f0 == -2 {
		goto sj
	}
	if !(4294967293 < uint32(f0+-1)) {
		Fn12726(m, W)
		a = m.M
	}
aZ:
	HD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < HD {
		goto ef
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = HE
	if HE != 0 {
		goto ef
	}
	Fn2144(m, at)
	a = m.M
ef:
	HF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < HF {
		aL = lm
		cI = lp
		aM = ln
		goto C
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = HG
	if HG != 0 {
		aL = lm
		cI = lp
		aM = ln
		goto C
	}
	HH = lm
	HI = lp
	HJ = ln
	goto d6
ea:
	aaC = *(*int32)(unsafe.Add(a, uint32(d)+72))
	a4 = aaC + rH*72
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(a4))) = -1
	akU = *(*int64)(unsafe.Add(a, uint32(d)+688))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = akU
	HA = 1
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = HA
	*(*int32)(unsafe.Add(a, uint32(a4)+60)) = hn
	*(*int32)(unsafe.Add(a, uint32(a4)+56)) = 3
	akV = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = akV
	akW = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(a4)+24)) = akW
	akX = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(a4)+32)) = akX
	akY = *(*int64)(unsafe.Add(a, uint32(d)+720))
	*(*int64)(unsafe.Add(a, uint32(a4)+40)) = akY
	akZ = *(*int64)(unsafe.Add(a, uint32(d)+728))
	*(*int64)(unsafe.Add(a, uint32(a4)+48)) = akZ
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = rH + HA
	lp = hn
	goto d8
r3:
	rJ = Hz
	goto r4
r5:
	aaB = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	*(*int32)(unsafe.Add(a, uint32(lo))) = rJ
	*(*int32)(unsafe.Add(a, uint32(lo)+4)) = aaB
	m.G0 = eG + 16
	goto ea
sj:
	HB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < HB {
		goto aZ
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = HC
	if HC != 0 {
		goto aZ
	}
	Fn2144(m, W)
	a = m.M
	goto aZ
lO:
	Ie = 0
	If = base.B2i32(ET == Ie)
	aaO = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = aaO
	ak9 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = ak9
	Ig = d + 688
	rT = d + 264
	Ih = 19576776
	aaP = m.G0
	bo = aaP - 48
	m.G0 = bo
	aaQ = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(rT)+8))
	*(*int32)(unsafe.Add(a, uint32(bo))) = hy
	rV = Fn2567(m, hy)
	a = m.M
	if rV == Ie {
		goto sk
	}
	if hy == 0 {
		goto sl
	}
	Ii = hy << 2
	rW = Ii
	rX = rV + 16
	lx = 0
	rY = rU
sm:
	if rW != 0 {
		goto sn
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = lx
	Il = lx
so:
	if hy != Il {
		goto sp
	}
sl:
	Im = 0
	*(*int32)(unsafe.Add(a, uint32(Ig))) = Im
	*(*int32)(unsafe.Add(a, uint32(Ig)+4)) = rV
	if aaQ == Im {
		goto sq
	}
	Fn12725(m, rU)
	a = m.M
sq:
	m.G0 = bo + 48
	In = 1
	aaT = *(*int32)(unsafe.Add(a, uint32(d)+688))
	if aaT != In {
		goto sr
	}
	KM = *(*int64)(unsafe.Add(a, uint32(d)+720))
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = KM
	KN = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = KN
	KO = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = KO
	KP = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = KP
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+692)) = KP
	ala = *(*int64)(unsafe.Add(a, uint32(d)+688))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = ala
	*(*int64)(unsafe.Add(a, uint32(d)+700)) = KO
	alb = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = alb
	*(*int64)(unsafe.Add(a, uint32(d)+708)) = KN
	alc = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = alc
	*(*int64)(unsafe.Add(a, uint32(d)+716)) = KM
	ald = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(B)+28)) = ald
	aaU = *(*int32)(unsafe.Add(a, uint32(d)+720))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = aaU
	r4 = If
	bp = d
	hz = 0
	lC = In
	lD = cr
	goto a6
lR:
	Ib = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < Ib {
		goto aJ
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = Ic
	if Ic != 0 {
		goto aJ
	}
	Fn2144(m, lw)
	a = m.M
	goto aJ
sp:
	Fn8840(m, bo, bo+4, 19579554, 223, Ih)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sk:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ss:
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = rZ
	if r0 == rU+Ii {
		Il = rZ
		goto so
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	aaS = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = aaS
	Fn8859(m, bo+8)
	a = m.M
	Fn8594(m, 19579444, 221, Ih)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
sn:
	aaR = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = aaR
	Ij = 4
	rZ = lx + 1
	r0 = rY + Ij
	Ik = rW + -4
	if Ik != 0 {
		rW = Ik
		rX = rX + Ij
		lx = rZ
		rY = r0
		goto sm
	}
	goto ss
sr:
	Io = d + 616
	aaV = *(*int32)(unsafe.Add(a, uint32(d)+692))
	ly = Fn2567(m, 2)
	a = m.M
	if ly != 0 {
		goto st
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
su:
	aaW = *(*int32)(unsafe.Add(a, uint32(d)+616))
	if aaW != 1 {
		goto sv
	}
	KQ = *(*int64)(unsafe.Add(a, uint32(d)+648))
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = KQ
	KR = *(*int64)(unsafe.Add(a, uint32(d)+640))
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = KR
	KS = *(*int64)(unsafe.Add(a, uint32(d)+632))
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = KS
	KT = *(*int64)(unsafe.Add(a, uint32(d)+624))
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = KT
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+692)) = KT
	ale = *(*int64)(unsafe.Add(a, uint32(d)+688))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = ale
	*(*int64)(unsafe.Add(a, uint32(d)+700)) = KS
	alf = *(*int64)(unsafe.Add(a, uint32(d)+696))
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = alf
	*(*int64)(unsafe.Add(a, uint32(d)+708)) = KR
	alg = *(*int64)(unsafe.Add(a, uint32(d)+704))
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = alg
	*(*int64)(unsafe.Add(a, uint32(d)+716)) = KQ
	alh = *(*int64)(unsafe.Add(a, uint32(d)+712))
	*(*int64)(unsafe.Add(a, uint32(B)+28)) = alh
	aaX = *(*int32)(unsafe.Add(a, uint32(d)+720))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = aaX
	Ip = 0
	r4 = If
	bp = d
	hz = Ip
	lC = Ip
	lD = cr
	goto a6
st:
	*(*int32)(unsafe.Add(a, uint32(ly)+20)) = cr
	*(*int32)(unsafe.Add(a, uint32(ly)+16)) = aaV
	*(*int32)(unsafe.Add(a, uint32(Io)+4)) = ly
	*(*int32)(unsafe.Add(a, uint32(Io))) = 0
	goto su
sv:
	aaY = *(*int32)(unsafe.Add(a, uint32(d)+620))
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aaY
	r1 = d + 68
	Iq = *(*int32)(unsafe.Add(a, uint32(r1)+4))
	Ir = *(*int32)(unsafe.Add(a, uint32(r1)+8))
	if Ir == 0 {
		goto sw
	}
	Is = Ir
	eH = Iq
sx:
	Fn9357(m, eH+16)
	a = m.M
	It = eH + 56
	aaZ = *(*int32)(unsafe.Add(a, uint32(It)))
	if aaZ == -1 {
		goto sy
	}
	Fn9358(m, It)
	a = m.M
sy:
	aa0 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if aa0 != -1 {
		goto sz
	}
	lz = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	aa1 = 0
	aa2 = *(*int32)(unsafe.Add(a, _consts[19]))
	if aa1 < aa2 {
		goto sA
	}
	Fn8601(m, lz)
	a = m.M
ah:
	Iw = Is + -1
	if Iw != 0 {
		Is = Iw
		eH = eH + 72
		goto sx
	}
sw:
	aa3 = *(*int32)(unsafe.Add(a, uint32(r1)))
	if aa3 == 0 {
		goto sB
	}
	Fn12725(m, Iq)
	a = m.M
sB:
	goto lS
sz:
	Fn9645(m, eH)
	a = m.M
	goto ah
sA:
	Iu = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Iu {
		goto ah
	}
	Iv = Iu + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = Iv
	if Iv != 0 {
		goto ah
	}
	Fn2144(m, lz)
	a = m.M
	goto ah
qx:
	Fn9645(m, eI)
	a = m.M
	goto Y
qy:
	IK = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < IK {
		goto Y
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = IL
	if IL != 0 {
		goto Y
	}
	Fn2144(m, lB)
	a = m.M
	goto Y
eL:
	r6 = *(*int32)(unsafe.Add(a, uint32(bp)+204))
	if r6 == 0 {
		goto sC
	}
	IV = r6 << 3
	if IV+r6 != -17 {
		Fn12726(m, IN-IV+-8)
		a = m.M
	}
sC:
	r7 = bp + 68
	IW = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	IX = *(*int32)(unsafe.Add(a, uint32(r7)+8))
	if IX == 0 {
		goto sD
	}
	IY = IX
	eK = IW
sE:
	Fn9357(m, eK+16)
	a = m.M
	IZ = eK + 56
	abg = *(*int32)(unsafe.Add(a, uint32(IZ)))
	if abg == -1 {
		goto sF
	}
	Fn9358(m, IZ)
	a = m.M
sF:
	abh = *(*int32)(unsafe.Add(a, uint32(eK)))
	if abh != -1 {
		goto sG
	}
	lF = *(*int32)(unsafe.Add(a, uint32(eK+4)))
	abi = 0
	abj = *(*int32)(unsafe.Add(a, _consts[19]))
	if abi < abj {
		goto sH
	}
	Fn8601(m, lF)
	a = m.M
ai:
	I2 = IY + -1
	if I2 != 0 {
		IY = I2
		eK = eK + 72
		goto sE
	}
sD:
	abk = *(*int32)(unsafe.Add(a, uint32(r7)))
	if abk == 0 {
		goto sI
	}
	Fn12725(m, IW)
	a = m.M
sI:
	if lC != 0 {
		lG = bp
		r8 = hz
		hA = lD
		goto am
	}
	goto eS
eP:
	Fn9645(m, eJ)
	a = m.M
	goto E
eQ:
	IS = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < IS {
		goto E
	}
	IT = IS + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = IT
	if IT != 0 {
		goto E
	}
	Fn2144(m, lE)
	a = m.M
	goto E
sG:
	Fn9645(m, eK)
	a = m.M
	goto ai
sH:
	I0 = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < I0 {
		goto ai
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = I1
	if I1 != 0 {
		goto ai
	}
	Fn2144(m, lF)
	a = m.M
	goto ai
eu:
	I8 = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < I8 {
		goto ak
	}
	I9 = I8 + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = I9
	if I9 != 0 {
		goto ak
	}
	Fn2144(m, lH)
	a = m.M
	goto ak
}
