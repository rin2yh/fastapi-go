//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p12"
	"unsafe"
)

func Fn256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+70639)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn257(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10947)
	a = m.M
	return 0
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Pp, b, rT, Pq, l5, Pr, gN, rU, rV, Ps, Pt, Pu, rW, b9, Pv, Pw int32
	var l6, l7, rX, rY, rZ, r0, gO, dQ, r1, r2, h, r3, r4, r5, r6, r7 int32
	var Px, r8, Py, r9, Pz, PA, iR, PB, sa, PC, sb, PD, PE, l8, ab, bK int32
	var l9, c, g, PF, PG, PH, sc, ma, sd, se, sf, PI, PJ, PK, PL, PM int32
	var PN, sg, sh, si, sj, PO, gP, br, PP, sk, sl, PQ, PR, PS, sm, PT int32
	var sn, iS, so, sp, PU, PV, PW, sq, mb, sr, ss, st, su, PX, PY, PZ int32
	var P0, P1, P2, sv, P3, mc, P4, gQ, sw, sx, P5, P6, P7, sy, ca, P8 int32
	var P9, md, me, sz, sA, sB, sC, gR, dR, sD, sE, e, sF, sG, sH, sI int32
	var sJ, Qa, sK, Qb, sL, Qc, Qd, iT, Qe, sM, Qf, sN, Qg, Qh, mf, d int32
	var f, Qi, Qj, Qk, sO, mg, sP, sQ, sR, Ql, Qm, Qn, Qo, Qp, Qq, sS int32
	var sT, sU, sV, Qr, gS, bs, Qs, sW, sX, Qt, Qu, Qv, sY, Qw, sZ, bL int32
	var iU, s0, s1, Qx, Qy, Qz, s2, mh, s3, s4, s5, s6, QA, QB, QC, QD int32
	var QE, QF, QG, s7, s8, QH, QI, QJ, QK, s9, QL, ta, tb, mi, tc, td int32
	var QM, mj, te, tf, tg, QN, th, QO, ti, QP, QQ, aL, gT, QR, tj, tk int32
	var QS, QT, QU, tl, QV, tm, aB, QW, gU, tn, to, QX, QY, QZ, tp, mk int32
	var tq, tr, ts, tt, Q0, Q1, Q2, Q3, Q4, Q5, tu, Q6, Q7, tv, Q8, Q9 int32
	var Ra, dS, tw, ml, aC, tx, ty, tz, Rb, iV, tA, tB, tC, Rc, Rd, tD int32
	var tE, aD, gV, Re, Rf, Rg, tF, tG, Rh, Ri, mm, at, Rj, mn, iW, tH int32
	var aE, Rk, Rl, tI, tJ, tK, cP, Rm, iX, mo, tL, cq, tM, au, tN, tO int32
	var cQ, tP, dT, av, tQ, tR, aF, tS, tT, tU, tV, tW, tX, tY, tZ, Rn int32
	var Ro, cr, Rp, Rq, mp, mq, t0, t1, t2, t3, gW, mr, t4, t5, aw, t6 int32
	var t7, t8, t9, ua, Rr, Rs, Rt, ub, Ru, Rv, ms, uc, ud, ue, uf, Rw int32
	var ug, uh, mt, ui, uj, t, j, Rx, Ry, Rz, uk, mu, ul, um, un, RA int32
	var RB, RC, RD, RE, RF, uo, up, uq, ur, RG, gX, bt, RH, us, ut, RI int32
	var RJ, RK, uu, RL, uv, iY, uw, ux, RM, RN, RO, uy, mv, uz, uA, uB int32
	var uC, RP, RQ, RR, RS, RT, RU, mw, RV, RW, uD, uE, uF, uG, RX, RY int32
	var RZ, dU, uH, cs, uI, uJ, R0, uK, R1, uL, R2, R3, aM, R4, uM, uN int32
	var R5, R6, R7, uO, R8, uP, R9, gY, uQ, uR, iZ, uS, uT, ax, uU, gZ int32
	var Sa, Sb, bM, uV, uW, uX, Sc, Sd, Se, Sf, uY, uZ, ao, u0, mx, u1 int32
	var u2, Sg, u3, u4, u5, Sh, u6, Si, u7, Sj, Sk, bu, Sl, u8, u9, Sm int32
	var Sn, So, va, Sp, vb, i0, vc, vd, Sq, ve, Sr, vf, Ss, St, ct, Su int32
	var Sv, vg, vh, cR, cb, aj, vi, vj, vk, vl, vm, Sw, Sx, bN, vn, vo int32
	var bO, bv, vp, vq, bw, vr, Sy, vs, vt, my, i1, vu, bx, vv, vw, g0 int32
	var vx, vy, vz, vA, Sz, mz, vB, SA, SB, bP, cu, vC, SC, mA, SD, g1 int32
	var vD, vE, SE, SF, SG, vF, bQ, vG, SH, SI, dV, SJ, SK, dW, vH, vI int32
	var vJ, g2, SL, SM, mB, mC, vK, vL, vM, vN, g3, dX, vO, vP, SN, SO int32
	var vQ, vR, vS, vT, vU, vV, vW, vX, vY, mD, aN, mE, mF, aG, vZ, v0 int32
	var v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg int32
	var wh, mG, mH, wi, wj, ap, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt int32
	var wu, wv, ww, wx, wy, wz, wA, g4, SP, wB, mI, wC, g5, wD, SQ, SR int32
	var dY, mJ, wE, wF, wG, SS, ST, SU, SV, SW, SX, SY, SZ, wH, wI, S0 int32
	var dZ, g6, wJ, wK, cS, mK, by, wL, wM, S1, S2, wN, wO, wP, bR, S3 int32
	var mL, i2, wQ, cv, wR, wS, wT, cT, wU, d0, wV, wW, wX, wY, wZ, w0 int32
	var w1, w2, w3, w4, w5, d1, aq, S4, S5, S6, w6, w7, w8, w9, xa, mM int32
	var xb, xc, s, mN, p, S7, S8, S9, xd, xe, xf, xg, Ta, Tb, Tc, Td int32
	var Te, Tf, Tg, Th, g7, cw, Ti, Tj, Tk, xh, xi, xj, xk, Tl, Tm, Tn int32
	var To, Tp, Tq, Tr, Ts, g8, bz, aO, xl, xm, Tt, xn, xo, Tu, Tv, Tw int32
	var xp, Tx, xq, g9, xr, xs, xt, xu, Ty, Tz, TA, xv, mO, xw, xx, xy int32
	var xz, TB, TC, TD, TE, TF, TG, o, q, TH, TI, TJ, xA, mP, xB, xC int32
	var xD, TK, TL, TM, TN, TO, TP, xE, xF, xG, xH, TQ, ha, cx, TR, TS int32
	var TT, xI, mQ, xJ, xK, xL, TU, TV, TW, TX, TY, TZ, xM, xN, xO, xP int32
	var T1, hb, cy, aP, xQ, xR, T2, xS, xT, T3, T4, T5, xU, T6, xV, hc int32
	var xW, xX, xY, xZ, T7, T8, T9, x0, mR, x1, x2, x3, x4, Ua, Ub, Uc int32
	var Ud, Ue, Uf, x5, mS, x6, x7, Ug, hd, Uh, x8, mT, x9, he, Ui, Uj int32
	var Uk, ya, mU, yb, yc, yd, ye, Ul, Um, Un, Uo, Up, Uq, yf, mV, yg int32
	var yh, Ur, hf, Us, mW, mX, yi, yj, mY, yk, Ut, mZ, m0, yl, aQ, hg int32
	var Uu, ym, m1, yn, d2, Uv, Uw, Ux, yo, m2, yp, yq, yr, ys, Uy, Uz int32
	var UA, UB, UC, UD, yt, m3, yu, UE, hh, UF, i3, m4, yv, m5, m6, cz int32
	var yw, bA, yx, i4, yy, yz, cc, yA, i5, i6, i7, i8, i9, yB, yC, yD int32
	var yE, yF, yG, yH, yI, yJ, d3, yK, hi, yL, yM, yN, yO, yP, yQ, yR int32
	var yS, yT, ja, l, n, k, yU, UG, UH, yV, yW, jb, yX, UI, UJ, UK int32
	var cA, m7, yY, yZ, y0, y1, ak, y2, UL, UM, y3, y4, jc, y5, UN, y6 int32
	var m8, y7, y8, hj, UO, UP, UQ, UR, m9, y9, za, zb, US, UT, UU, jd int32
	var zc, na, zd, ze, zf, nb, hk, hl, zg, zh, aR, zi, zj, UV, nc, cU int32
	var hm, zk, UW, UX, hn, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv int32
	var zw, zx, je, zy, zz, zA, zB, zC, x, v, zD, zE, zF, UY, UZ, zG int32
	var zH, zI, zJ, zK, U0, U1, cB, zL, jf, U2, U3, nd, ne, zM, zN, zO int32
	var zP, ho, zQ, nf, zR, d4, zS, zT, hp, d5, bS, zU, zV, d6, zW, zX int32
	var d7, bT, zY, zZ, U4, U5, ng, z0, z1, z2, U6, U7, z3, cV, nh, d8 int32
	var y, cW, cX, U8, d9, ea, z4, z5, al, cd, z6, z7, z8, U9, Va, z9 int32
	var Aa, jg, Ab, Vb, Ac, ni, Ad, Ae, hq, Vc, Vd, Ve, Vf, nj, Af, Ag int32
	var Ah, Vg, Vh, Vi, jh, Ai, nk, Aj, Ak, Al, nl, hr, hs, Am, An, aS int32
	var Ao, Ap, Vj, nm, cY, ht, Aq, Vk, Vl, Ar, As, At, Au, Av, am, ay int32
	var Aw, Ax, Ay, Vm, Vn, eb, Az, ec, ed, AA, AB, AC, ee, AD, AE, nn int32
	var cZ, AF, AG, AH, AI, AJ, Vo, Vp, AK, cC, AL, AM, AN, no, Vq, Vr int32
	var AO, AP, AQ, AR, AS, AT, AU, AV, aH, aT, ae, af, ag, ah, AW, Vs int32
	var Vt, AX, Vu, Vv, c0, Vw, Vx, cD, Vy, Vz, np, nq, AY, AZ, A0, A1 int32
	var hu, nr, A2, A3, ef, A4, A5, eg, c1, A6, A7, A8, A9, Ba, Bb, ns int32
	var Bc, Bd, Be, Bf, Bg, Bh, VA, D, Bi, Bj, az, Bk, Bl, VB, VC, ji int32
	var hv, VD, VE, Bm, hw, jj, VF, VG, Bn, Bo, VH, VI, VJ, VK, eh, Bp int32
	var VL, VM, Bq, nt, Br, Bs, jk, hx, jl, VN, VO, Bt, Bu, VP, VQ, Bv int32
	var Bw, aA, Bx, ei, By, Bz, BA, BB, BC, BD, BE, BF, ej, VR, VS, bU int32
	var BG, VT, VU, VV, VW, BH, BI, hy, BJ, BK, BL, VX, BM, VY, BN, VZ int32
	var V0, c2, nu, V1, V2, BO, BP, BQ, V3, BR, V4, BS, V5, V6, cE, V7 int32
	var V8, BT, BU, c3, bV, ek, BV, BW, BX, BY, BZ, el, B0, bW, hz, B1 int32
	var B2, B3, B4, bX, jm, B5, B6, jn, nv, nw, nx, ny, nz, nA, nB, nC int32
	var nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, B7, B8, V9, B9, Ca int32
	var nO, jo, Cb, bB, Cc, Cd, hA, Ce, Wa, nP, Cf, Wb, Wc, ce, bC, Wd int32
	var We, bY, Wf, Wg, em, en, Cg, nQ, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co int32
	var Cp, Cq, Cr, Cs, hB, hC, Wh, Wi, nR, nS, Ct, Cu, Cv, Cw, nT, Cx int32
	var hD, Cy, Wj, Wk, Cz, CA, CB, CC, CD, CE, CF, nU, jp, CG, nV, nW int32
	var nX, CH, CI, CJ, CK, CL, CM, CN, eo, CO, CP, CQ, CR, CS, CT, CU int32
	var CV, nY, nZ, n0, CW, CX, CY, CZ, C0, C1, C2, c4, C3, C4, C5, C6 int32
	var C7, n1, C8, C9, Da, Db, Dc, Dd, De, Df, bZ, b0, n2, n3, n4, n5 int32
	var hE, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, Dg, Dh, Di, Dj, Dk int32
	var Dl, Dm, Dn, hF, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz int32
	var DA, n6, DB, DC, DD, DE, DF, DG, DH, DI, DJ, cF, DK, DL, DM, DN int32
	var DO, DP, DQ, DR, DS, DT, DU, DV, c5, DW, DX, DY, Wl, DZ, D0, Wm int32
	var Wn, Wo, c6, n7, n8, ep, D1, cG, D2, D3, D4, D5, D6, D7, n9, D8 int32
	var jA, D9, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh, c7, Ei, Ej, Ek, Wp, El int32
	var Em, Wq, Wr, Ws, bD, oa, ob, b1, En, jB, jC, jD, jE, jF, jG, c8 int32
	var Eo, Ep, Eq, Er, Es, Et, Eu, Ev, Ew, hG, Ex, Ey, eq, Wt, oc, jH int32
	var i, Wu, Ez, EA, Wv, Ww, Wx, Wy, EB, Wz, EC, od, WA, ED, EE, WB int32
	var WC, WD, WE, EF, WF, EG, oe, EH, EI, WG, WH, EJ, EK, WI, WJ, EL int32
	var EM, EN, of, WK, WL, EO, EP, WM, WN, cH, WO, WP, og, oh, EQ, ER int32
	var ES, ET, EU, hH, oi, EV, er, EW, EX, WQ, WR, es, EY, EZ, E0, WS int32
	var WT, b2, bE, E1, E2, WU, WV, WW, et, oj, an, aI, E3, E4, E5, WX int32
	var WY, E6, E7, jI, E8, WZ, E9, ok, Fa, Fb, hI, W0, W1, W2, W3, ol int32
	var Fc, Fd, Fe, W4, W5, W6, jJ, Ff, om, Fg, Fh, Fi, on, hJ, hK, Fj int32
	var Fk, aU, Fl, Fm, W7, oo, c9, hL, Fn, W8, W9, bF, Fo, Fp, Fq, Fr int32
	var Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, FG, FH int32
	var FI, FJ, FK, cI, u, FL, FM, Xa, Xb, Xc, Xd, FN, FO, FP, FQ, FR int32
	var FS, FT, Xe, Xf, FU, FV, FW, op, FX, FY, FZ, ac, eu, ar, oq, Xg int32
	var Xh, F0, F1, F2, or, Xi, Xj, hM, F3, F4, Xk, Xl, F5, os, F6, F7 int32
	var Xm, Xn, F8, ot, Xo, Xp, ev, F9, Xq, Xr, E, Ga, Gb, Xs, Xt, Gc int32
	var Gd, da, Ge, Gf, Gg, ew, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq int32
	var Gr, Xu, Xv, cf, Gs, hN, b3, Xw, Xx, ou, ov, Gt, Gu, Gv, Gw, hO int32
	var Gx, ow, Gy, aV, Gz, GA, GB, GC, GD, GE, GF, Xy, Xz, cg, GG, hP int32
	var ch, XA, XB, ox, oy, GH, GI, GJ, GK, hQ, GL, oz, GM, cJ, GN, GO int32
	var GP, GQ, GR, GS, XC, XD, GT, GU, GV, GW, oA, GX, GY, GZ, G2, G3 int32
	var XE, XF, jK, G4, G6, jL, jM, cK, G7, G8, G9, cL, Ha, Hb, Hc, Hd int32
	var He, Hf, Hg, Hh, Hi, oB, Hj, Hk, Hl, cM, Hm, aW, Hn, Ho, Hp, XG int32
	var Hq, Hr, XH, XI, XJ, bG, Hs, Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, HB int32
	var HC, HD, HE, HF, HG, HH, HI, HJ, HK, oC, oD, b4, HL, oE, oF, aX int32
	var HM, HN, ex, ey, aJ, HO, HP, HQ, HR, HS, HT, HU, HV, HW, HX, HY int32
	var XK, oG, XL, hR, HZ, H0, XM, XN, XO, H1, jN, jO, bH, ci, XP, XQ int32
	var oH, oI, H2, H3, H4, H5, H6, hS, ez, H7, eA, H8, H9, Ia, Ib, Ic int32
	var XR, XS, bI, Id, Ie, XT, XU, eB, oJ, If, XV, XW, ad, cj, Ig, Ih int32
	var XX, XY, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, Is, It, Iu, Iv int32
	var Iw, Ix, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, oK, db, Iy, Iz, IA, eC, IB, IC, ID, IE, bJ, IF, IG, IH int32
	var II, IJ, XZ, X0, ck, IK, hT, b5, X1, X2, oL, oM, IL, IM, IN, IO int32
	var hU, IP, oN, IQ, b6, IR, IS, IT, IU, IV, IW, IX, X3, X4, cl, IY int32
	var hV, oO, X5, X6, oP, oQ, IZ, I0, I1, I2, oR, I3, I4, hW, dc, I5 int32
	var I6, I7, I8, I9, Ja, X7, X8, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj int32
	var Jk, X9, Ya, Yb, j5, Jl, Jm, Jn, Jo, Jp, Jq, Jr, Js, Jt, r, A int32
	var B, z, w, Yc, Yd, j6, hX, Ye, Yf, Ju, hY, j7, Yg, Yh, Jv, Jw int32
	var Yi, Yj, Yk, Yl, eD, Jx, Ym, Yn, Jy, Jz, JA, JB, j8, hZ, j9, Yo int32
	var Yp, JC, JD, Yq, Yr, JE, JF, JG, b7, JH, eE, JI, JJ, JK, JL, JM int32
	var JN, JO, eF, JP, h0, JQ, JR, JS, JT, JU, Ys, Yt, cN, JV, JW, JX int32
	var JY, Yu, Yv, oS, oT, JZ, J0, J1, J2, h1, oU, J3, J4, Yw, Yx, J5 int32
	var J6, J7, C, J8, b8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj int32
	var Kk, Kl, Km, Kn, Ko, Kp, Kq, Kr, Ks, Kt, Ku, Kv, Kw, Kx, Ky, Kz int32
	var KA, KB, KC, KD, KE, KF, KG, KH, KI, oV, oW, oX, oY, oZ, o0, o1 int32
	var o2, o3, o4, o5, o6, o7, o8, o9, pa, KJ, KK, KL, KM, KN, KO, KP int32
	var KQ, KR, KS, KT, KU, KV, KW, KX, KY, ka, aY, aZ, a0, a1, a2, a3 int32
	var a4, KZ, K0, K1, K2, K3, K4, K5, K6, K7, kb, kc, cm, K8, K9, La int32
	var Lb, Lc, Ld, Le, Lf, Lg, Lh, Li, Lj, Lk, Ll, Lm, pb, Ln, Lo, Lp int32
	var Lq, Lr, Ls, Lt, cn, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE int32
	var LF, LG, LH, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po int32
	var pp, pq, pr, LI, LJ, LK, LL, kd, ke, LM, ps, pt, pu, aK, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var pv, LN, LO, pw, px, py, pz, pA, LP, LQ, LR, LS, ai, pB, pC, pD int32
	var pE, pF, il, Yy, LT, pG, LU, im, LV, Yz, YA, eG, pH, LW, LX, LY int32
	var YB, YC, YD, YE, YF, YG, YH, YI, LZ, L0, YJ, eH, in, Ma, Mb, Mc int32
	var pI, Md, Me, YK, kf, kg, kh, ki, kj, io, YL, Mf, pJ, Mg, ip, Mh int32
	var YM, YN, eI, pK, Mi, Mj, Mk, YO, YP, YQ, YR, YS, YT, YU, YV, Ml int32
	var Mm, YW, eJ, iq, Mn, Mo, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, pL, pM, pN, pO, pP int32
	var pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5 int32
	var p6, Mp, eK, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, Mq, Mr, p7, p8, p9, qa int32
	var qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq int32
	var qr, qs, qt, kH, eL, eM, cO, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, Ms int32
	var Mt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI int32
	var qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, Mu, Mv, Mw, Mx, qU int32
	var qV, qW, qX, qY, qZ, q0, q1, q2, as, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, My, Mz, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, MA, MB, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, q3, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, MC, MD, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0 int32
	var k1, k2, k3, k4, k5, k6, k7, ME, q4, q5, q6, MF, MG, MH, MI, MJ int32
	var MK, q7, q8, q9, ra, rb, rc, ML, rd, re, rf, rg, rh, ri, rj, rk int32
	var MM, MN, MO, MP, MQ, MR, MS, MT, MU, rl, rm, rn, ro, rp, rq, rr int32
	var rs, rt, ru, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, lD, lE, lF, lG, lH, lI, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, rv, rw, rx, ry, rz, rA, rB, rC, rD int32
	var rE, rF, rG, rH, rI, rJ, rK, MV, MW, MX, MY, MZ, M0, M1, M2, M3 int32
	var M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd, lJ, lK, lL, lM, lN, lO int32
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, Ne, Nf, Ng int32
	var Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu, Nv, Nw int32
	var Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG, NH, NI, NJ, NK, NL, NM int32
	var NN, NO, NP, NQ, NR, NS, rL, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, NT int32
	var a5, a6, co, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, cp, bq, NU, NV, NW, NX, NY, NZ, N0, N1 int32
	var N2, N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh int32
	var Oi, Oj, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox int32
	var Oy, Oz, OA, OB int32
	var YX, YY, OC, OD, OE, OF, YZ, Y0, OG, rM, OH, OI, Y1, Y2, OJ, OK int64
	var OL, OM, Y3, Y4, ON, rN, OO, OP, Y5, Y6, OQ, OR, OS, OT, Y7, Y8 int64
	var OU, OV, OW, OX, Y9, Za, OY, rO, OZ, O0, Zb, Zc, O1, O2, Zd, Ze int64
	var Zf, Zg, O3, rP, O4, Zh, Zi, O5, O6, O7, O8, Zj, Zk, O9, Pa, Pb int64
	var Pc, Zl, Zm, Pd, rQ, Pe, Pf, Zn, Zo, Pg, rR, Ph, Pi, Zp, Zq, Pj int64
	var rS, Pk, Zr, Zs, Pl, Pm, Zt, Zu, Pn, Po int64
	var Zv, Zw, Zx, Zy, Zz, ZA, ZB, ZC, ZD, ZE, ZF, ZG, ZH, ZI float64
	_, _, _, _, _, _, _, _, _, _ = UK, UR, UU, Vf, Vi, Wo, Ws, W3, W6, XJ
	Pp = m.G0
	b = Pp - 176
	m.G0 = b
	rT = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[0])))
	l5 = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[1])))
	Pr = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	gN = m.Env.X_PyDict_GetItem_KnownHash(m, Pq, l5, Pr)
	a = m.M
	if gN == 0 {
		goto fJ
	}
	rU = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < rU {
		b9 = gN
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = rU + 1
	b9 = gN
bn:
	Pv = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	Pw = m.G43
	if Pv == Pw {
		goto fK
	}
	gO = b9
	dQ = 0
	r1 = b + 164
	r2 = -2147483647
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dQ
	h = Fn399(m, gO, r1, r2)
	a = m.M
	if dQ == 0 {
		goto Z
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < r3 {
		goto Z
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = r4
	if r4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
Z:
	r5 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < r5 {
		goto bo
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = r6
	if r6 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bo:
	r7 = 0
	if h != 0 {
		goto fM
	}
	q4 = r7
	q5 = 0
	q6 = 2162
bp:
	MF = 0
	MG = q4
	MH = MF
	MI = q5
	MJ = q6
	MK = MF
fN:
	q7 = MG
	q8 = 0
	q9 = MH
	ra = MI
	rb = MJ
	rc = MK
bq:
	ML = 0
	rd = q7
	re = q8
	rf = ML
	rg = q9
	rh = ra
	ri = rb
	rj = rc
	rk = ML
br:
	MM = rd
	MN = re
	MO = rf
	MP = rg
	MQ = rh
	MR = ri
	MS = rj
	MT = 0
	MU = rk
fO:
	rl = MM
	rm = MN
	rn = MO
	ro = MP
	rp = MQ
	rq = MR
	rr = MS
	rs = 0
	rt = MT
	ru = MU
bs:
	k8 = rl
	k9 = rm
	la = rn
	lb = ro
	lc = rp
	ld = rq
	le = rr
	lf = 0
	lg = rs
	lh = rt
	li = ru
aa:
	lj = k8
	lk = k9
	ll = la
	lm = lb
	ln = lc
	lo = ld
	lp = le
	lq = lf
	lr = lg
	ls = 0
	lt = lh
	lu = li
ab:
	lv = b
	lw = lj
	lx = lk
	ly = ll
	lz = lm
	lA = ln
	lB = lo
	lC = lp
	lD = lq
	lE = 0
	lF = lr
	lG = ls
	lH = lt
	lI = lu
ac:
	dB = lv
	dC = lw
	dD = lx
	dE = ly
	dF = lz
	dG = lA
	dH = lB
	dI = lC
	dJ = lD
	dK = lE
	dL = 0
	dM = lF
	dN = lG
	dO = lH
	dP = lI
e:
	rv = 0
	rw = dB
	rx = dC
	ry = dD
	rz = dE
	rA = dF
	rB = dG
	rC = dH
	rD = dI
	rE = dJ
	rF = dK
	rG = dL
	rH = dM
	rI = dN
	rJ = dO
	rK = dP
bt:
	MV = 0
	MW = rv
	MX = rw
	MY = rx
	MZ = ry
	M0 = rz
	M1 = rA
	M2 = rB
	M3 = rC
	M4 = rD
	M5 = rE
	M6 = rF
	M7 = MV
	M8 = MV
	M9 = rG
	Na = rH
	Nb = rI
	Nc = rJ
	Nd = rK
fP:
	lJ = MW
	lK = MX
	lL = MY
	lM = MZ
	lN = M0
	lO = M1
	lP = M2
	lQ = M3
	lR = M4
	lS = M5
	lT = M6
	lU = M7
	lV = M8
	lW = 0
	lX = M9
	lY = Na
	lZ = Nb
	l3 = Nc
	l4 = Nd
ad:
	Ne = lJ
	Nf = lK
	Ng = lL
	Nh = lM
	Ni = lN
	Nj = lO
	Nk = lP
	Nl = lQ
	Nm = lR
	Nn = lS
	No = lT
	Np = lU
	Nq = lV
	Nr = lW
	Ns = 0
	Nt = lX
	Nu = lY
	Nv = lZ
	Nw = l3
	Nx = l4
fQ:
	Ny = Ne
	Nz = Nf
	NA = Ng
	NB = Nh
	NC = Ni
	ND = Nj
	NE = Nk
	NF = Nl
	NG = Nm
	NH = Nn
	NI = No
	NJ = 0
	NK = Np
	NL = Nq
	NM = Nr
	NN = Ns
	NO = Nt
	NP = Nu
	NQ = Nv
	NR = Nw
	NS = Nx
fR:
	rL = 0
	gp = rL
	gq = Ny
	gr = Nz
	gs = NA
	gt = NB
	gu = NC
	gv = ND
	gw = NE
	gx = NF
	gy = NG
	gz = NH
	gA = NI
	gB = NJ
	gC = NK
	gD = NL
	gE = NM
	gF = NN
	gG = NO
	gH = rL
	gI = NP
	gJ = NQ
	gK = rL
	gL = NR
	gM = NS
h:
	NT = m.G1
	Fn388(m, NT+19408, gx, NT+2351)
	a = m.M
	a5 = gp
	a6 = gq
	co = gr
	a7 = gs
	a8 = gt
	a9 = gu
	ba = gv
	bb = gw
	bc = gy
	bd = gz
	be = gA
	bf = gB
	bg = gC
	bh = gD
	bi = gE
	bj = gF
	bk = gG
	bl = gH
	bm = gI
	bn = gJ
	bo = gK
	bp = gL
	cp = 0
	bq = gM
d:
	if bb == 0 {
		goto ae
	}
	NU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < NU {
		goto ae
	}
	NV = NU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = NV
	if NV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ae:
	if a7 == 0 {
		goto af
	}
	NW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < NW {
		goto af
	}
	NX = NW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = NX
	if NX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
af:
	if ba == 0 {
		goto ag
	}
	NY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < NY {
		goto ag
	}
	NZ = NY + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = NZ
	if NZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ag:
	if bc == 0 {
		goto ah
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < N0 {
		goto ah
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = N1
	if N1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ah:
	if a8 == 0 {
		goto ai
	}
	N2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < N2 {
		goto ai
	}
	N3 = N2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = N3
	if N3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ai:
	if a9 == 0 {
		goto aj
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < N4 {
		goto aj
	}
	N5 = N4 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = N5
	if N5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aj:
	if bq == 0 {
		goto ak
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < N6 {
		goto ak
	}
	N7 = N6 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = N7
	if N7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ak:
	if bp == 0 {
		goto al
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < N8 {
		goto al
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = N9
	if N9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
al:
	if bm == 0 {
		goto am
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Oa {
		goto am
	}
	Ob = Oa + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Ob
	if Ob != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
am:
	if bd == 0 {
		goto an
	}
	Oc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Oc {
		goto an
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Od
	if Od != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
an:
	if bn == 0 {
		goto ao
	}
	Oe = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Oe {
		goto ao
	}
	Of = Oe + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Of
	if Of != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ao:
	if be == 0 {
		goto ap
	}
	Og = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Og {
		goto ap
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Oh
	if Oh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ap:
	if bk == 0 {
		goto aq
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Oi {
		goto aq
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Oj
	if Oj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aq:
	if a6 == 0 {
		goto ar
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Ok {
		goto ar
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Ol
	if Ol != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ar:
	if bg == 0 {
		goto as
	}
	Om = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Om {
		goto as
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = On
	if On != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
as:
	if bh == 0 {
		goto at
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Oo {
		goto at
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Op
	if Op != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
at:
	if bi == 0 {
		goto au
	}
	Oq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Oq {
		goto au
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Or
	if Or != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
au:
	if bj == 0 {
		goto av
	}
	Os = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Os {
		goto av
	}
	Ot = Os + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Ot
	if Ot != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
av:
	if bf == 0 {
		goto aw
	}
	Ou = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Ou {
		goto aw
	}
	Ov = Ou + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = Ov
	if Ov != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aw:
	if bl == 0 {
		goto ax
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Ow {
		goto ax
	}
	Ox = Ow + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Ox
	if Ox != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ax:
	if bo == 0 {
		goto ay
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < Oy {
		goto ay
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = Oz
	if Oz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ay:
	if a5 == 0 {
		goto az
	}
	OA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < OA {
		goto az
	}
	OB = OA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = OB
	if OB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
az:
	m.G0 = co + 176
	return cp
bu:
	ME = 0
	q4 = ME
	q5 = ME
	q6 = 2162
	goto bp
fJ:
	rV = m.Env.PyErr_Occurred(m)
	a = m.M
	if rV == 0 {
		goto fS
	}
	Ps = m.G11
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)))
	Pu = m.Env.PyErr_GivenExceptionMatches(m, rV, Pt)
	a = m.M
	if Pu == 0 {
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fS:
	rW = Fn410(m, l5)
	a = m.M
	if rW == 0 {
		goto bu
	}
	b9 = rW
	goto bn
fK:
	l6 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	rX = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < rX {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = rX + 1
fT:
	rY = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < rY {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = rY + 1
fU:
	rZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < rZ {
		goto bv
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = r0
	if r0 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bv:
	gO = l6
	dQ = l7
	r1 = b + 160
	r2 = 2
	goto fL
fM:
	Px = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[2])))
	Py = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(Py)+72))
	if r9 == 0 {
		goto fV
	}
	Pz = m.T0[r9].(func(*base.Module, int32, int32) int32)(m, h, r8)
	a = m.M
	iR = Pz
fW:
	if iR != 0 {
		goto fX
	}
	q4 = r7
	q5 = h
	q6 = 2163
	goto bp
fV:
	PA = m.Env.PyObject_GetAttr(m, h, r8)
	a = m.M
	iR = PA
	goto fW
fX:
	PB = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[3])))
	PC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(PC)+72))
	if sb == 0 {
		goto fY
	}
	PD = m.T0[sb].(func(*base.Module, int32, int32) int32)(m, h, sa)
	a = m.M
	l8 = PD
fZ:
	if l8 != 0 {
		goto f0
	}
	ab = 0
	F = iR
	G = ab
	H = ab
	I = ab
	J = 2163
	K = ab
	L = ab
	N = ab
	O = ab
	P = ab
	Q = ab
	R = ab
	S = ab
	T = ab
	U = ab
	V = ab
	W = ab
	X = ab
	Y = ab
	Z = ab
	aa = ab
a:
	pL = F
	pM = 0
	pN = G
	pO = H
	pP = I
	pQ = J
	pR = K
	pS = L
	pT = N
	pU = O
	pV = P
	pW = Q
	pX = R
	pY = S
	pZ = T
	p0 = U
	p1 = V
	p2 = W
	p3 = X
	p4 = Y
	p5 = Z
	p6 = aa
bw:
	Mp = 0
	eK = pL
	kk = pM
	kl = pN
	km = pO
	kn = pP
	ko = pQ
	kp = pR
	kq = pS
	kr = pT
	ks = pU
	kt = pV
	ku = pW
	kv = pX
	kw = pY
	kx = pZ
	ky = p0
	kz = p1
	kA = p2
	kB = p3
	kC = p4
	kD = p5
	kE = p6
	kF = Mp
	kG = Mp
aA:
	Mq = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < Mq {
		goto bx
	}
	Mr = Mq + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = Mr
	if Mr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bx:
	p7 = kp
	p8 = kk
	p9 = kl
	qa = km
	qb = kn
	qc = ko
	qd = kq
	qe = ks
	qf = kt
	qg = ku
	qh = kv
	qi = kw
	qj = kx
	qk = kG
	ql = kz
	qm = kA
	qn = kB
	qo = kC
	qp = kD
	qq = kE
	qr = kF
	qs = ky
	qt = kr
f1:
	kH = 0
	if p8 == kH {
		fb = b
		fc = p7
		fd = p9
		fe = qa
		ff = qb
		fg = h
		fh = qc
		fi = qd
		fj = qe
		fk = qf
		fl = qg
		fm = qh
		fn = qi
		fo = qj
		fp = qk
		fq = ql
		fr = qm
		fs = qn
		ft = qo
		fu = qp
		fv = qq
		fw = qr
		fx = kH
		fy = qs
		fz = qt
		goto s
	}
	eL = b
	eM = p7
	cO = p8
	eN = p9
	eO = qa
	eP = qb
	eQ = h
	eR = qc
	eS = qd
	eT = qe
	eU = qf
	eV = qg
	eW = qh
	eX = qi
	eY = qj
	eZ = qk
	e0 = ql
	e1 = qm
	e2 = qn
	e3 = qo
	e4 = qp
	e5 = qq
	e6 = kH
	e7 = qr
	e8 = kH
	e9 = qs
	fa = qt
i:
	Ms = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < Ms {
		goto by
	}
	Mt = Ms + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = Mt
	if Mt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
by:
	qu = eL
	qv = eM
	qw = e8
	qx = eN
	qy = eO
	qz = eP
	qA = eQ
	qB = eR
	qC = eS
	qD = eT
	qE = eU
	qF = eV
	qG = eW
	qH = eX
	qI = eY
	qJ = eZ
	qK = e0
	qL = e1
	qM = e2
	qN = e3
	qO = e4
	qP = e5
	qQ = e7
	qR = e6
	qS = e9
	qT = fa
f2:
	if qw == 0 {
		fb = qu
		fc = qv
		fd = qx
		fe = qy
		ff = qz
		fg = qA
		fh = qB
		fi = qC
		fj = qD
		fk = qE
		fl = qF
		fm = qG
		fn = qH
		fo = qI
		fp = qJ
		fq = qK
		fr = qL
		fs = qM
		ft = qN
		fu = qO
		fv = qP
		fw = qQ
		fx = qR
		fy = qS
		fz = qT
		goto s
	}
	ir = qu
	is = qv
	it = qw
	iu = qx
	iv = qy
	iw = qz
	ix = qA
	iy = qB
	iz = qC
	iA = qD
	iB = qE
	iC = qF
	iD = qG
	iE = qH
	iF = qI
	iG = qJ
	iH = qK
	iI = qL
	iJ = qM
	iK = qN
	iL = qO
	iM = qP
	iN = qQ
	iO = qR
	iP = qS
	iQ = qT
bz:
	My = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < My {
		fb = ir
		fc = is
		fd = iu
		fe = iv
		ff = iw
		fg = ix
		fh = iy
		fi = iz
		fj = iA
		fk = iB
		fl = iC
		fm = iD
		fn = iE
		fo = iF
		fp = iG
		fq = iH
		fr = iI
		fs = iJ
		ft = iK
		fu = iL
		fv = iM
		fw = iN
		fx = iO
		fy = iP
		fz = iQ
		goto s
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = Mz
	if Mz != 0 {
		fb = ir
		fc = is
		fd = iu
		fe = iv
		ff = iw
		fg = ix
		fh = iy
		fi = iz
		fj = iA
		fk = iB
		fl = iC
		fm = iD
		fn = iE
		fo = iF
		fp = iG
		fq = iH
		fr = iI
		fs = iJ
		ft = iK
		fu = iL
		fv = iM
		fw = iN
		fx = iO
		fy = iP
		fz = iQ
		goto s
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
	fb = ir
	fc = is
	fd = iu
	fe = iv
	ff = iw
	fg = ix
	fh = iy
	fi = iz
	fj = iA
	fk = iB
	fl = iC
	fm = iD
	fn = iE
	fo = iF
	fp = iG
	fq = iH
	fr = iI
	fs = iJ
	ft = iK
	fu = iL
	fv = iM
	fw = iN
	fx = iO
	fy = iP
	fz = iQ
s:
	if fp == 0 {
		dd = fb
		de = fc
		df = fd
		dg = fe
		dh = ff
		di = fg
		dj = fh
		dk = fi
		dl = fj
		dm = fk
		dn = fl
		do = fm
		dp = fn
		dq = fo
		dr = fq
		ds = fr
		dt = fs
		du = ft
		dv = fu
		dw = fv
		dx = fw
		dy = fx
		dz = fy
		dA = fz
		goto j
	}
	fA = fb
	fB = fc
	fC = fd
	fD = fe
	fE = ff
	fF = fg
	fG = fh
	fH = fi
	fI = fj
	fJ = fk
	fK = fl
	fL = fm
	fM = fn
	fN = fo
	fO = fp
	fP = fq
	fQ = fr
	fR = fs
	fS = ft
	fT = fu
	fU = fv
	fV = fw
	fW = fx
	fX = fy
	fY = fz
aB:
	MA = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < MA {
		dd = fA
		de = fB
		df = fC
		dg = fD
		dh = fE
		di = fF
		dj = fG
		dk = fH
		dl = fI
		dm = fJ
		dn = fK
		do = fL
		dp = fM
		dq = fN
		dr = fP
		ds = fQ
		dt = fR
		du = fS
		dv = fT
		dw = fU
		dx = fV
		dy = fW
		dz = fX
		dA = fY
		goto j
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = MB
	if MB != 0 {
		dd = fA
		de = fB
		df = fC
		dg = fD
		dh = fE
		di = fF
		dj = fG
		dk = fH
		dl = fI
		dm = fJ
		dn = fK
		do = fL
		dp = fM
		dq = fN
		dr = fP
		ds = fQ
		dt = fR
		du = fS
		dv = fT
		dw = fU
		dx = fV
		dy = fW
		dz = fX
		dA = fY
		goto j
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
	dd = fA
	de = fB
	df = fC
	dg = fD
	dh = fE
	di = fF
	dj = fG
	dk = fH
	dl = fI
	dm = fJ
	dn = fK
	do = fL
	dp = fM
	dq = fN
	dr = fP
	ds = fQ
	dt = fR
	du = fS
	dv = fT
	dw = fU
	dx = fV
	dy = fW
	dz = fX
	dA = fY
j:
	q3 = 0
	if dx == q3 {
		kI = q3
		kJ = dd
		kK = de
		kL = df
		kM = dg
		kN = dh
		kO = di
		kP = dj
		kQ = dk
		kR = dl
		kS = dm
		kT = dn
		kU = do
		kV = dp
		kW = dq
		kX = dr
		kY = ds
		kZ = dt
		k0 = du
		k1 = dv
		k2 = dw
		k3 = dy
		k4 = dz
		k5 = dA
		goto aC
	}
	fZ = q3
	f0 = dd
	f1 = de
	f2 = df
	f3 = dg
	f4 = dh
	f5 = di
	f6 = dj
	f7 = dk
	f8 = dl
	f9 = dm
	ga = dn
	gb = do
	gc = dp
	gd = dq
	ge = dr
	gf = ds
	gg = dt
	gh = du
	gi = dv
	gj = dw
	gk = dx
	gl = dy
	gm = dz
	gn = dA
aD:
	MC = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < MC {
		kI = fZ
		kJ = f0
		kK = f1
		kL = f2
		kM = f3
		kN = f4
		kO = f5
		kP = f6
		kQ = f7
		kR = f8
		kS = f9
		kT = ga
		kU = gb
		kV = gc
		kW = gd
		kX = ge
		kY = gf
		kZ = gg
		k0 = gh
		k1 = gi
		k2 = gj
		k3 = gl
		k4 = gm
		k5 = gn
		goto aC
	}
	MD = MC + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = MD
	if MD != 0 {
		kI = fZ
		kJ = f0
		kK = f1
		kL = f2
		kM = f3
		kN = f4
		kO = f5
		kP = f6
		kQ = f7
		kR = f8
		kS = f9
		kT = ga
		kU = gb
		kV = gc
		kW = gd
		kX = ge
		kY = gf
		kZ = gg
		k0 = gh
		k1 = gi
		k2 = gj
		k3 = gl
		k4 = gm
		k5 = gn
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	kI = fZ
	kJ = f0
	kK = f1
	kL = f2
	kM = f3
	kN = f4
	kO = f5
	kP = f6
	kQ = f7
	kR = f8
	kS = f9
	kT = ga
	kU = gb
	kV = gc
	kW = gd
	kX = ge
	kY = gf
	kZ = gg
	k0 = gh
	k1 = gi
	k2 = gj
	k3 = gl
	k4 = gm
	k5 = gn
aC:
	gp = k2
	gq = kI
	gr = kJ
	gs = kK
	gt = kL
	gu = kM
	gv = kN
	gw = kO
	gx = kP
	gy = kQ
	gz = kS
	gA = kU
	gB = kZ
	gC = kW
	gD = k4
	gE = kX
	gF = kY
	gG = kV
	gH = k0
	gI = k3
	gJ = kT
	gK = k1
	gL = kR
	gM = k5
	goto h
fY:
	PE = m.Env.PyObject_GetAttr(m, h, sa)
	a = m.M
	l8 = PE
	goto fZ
t:
	MG = k6
	MH = g
	MI = h
	MJ = k7
	MK = 0
	goto fN
aE:
	as = 0
	ir = b
	is = c
	it = qV
	iu = qW
	iv = qX
	iw = qY
	ix = h
	iy = qZ
	iz = q0
	iA = q1
	iB = as
	iC = as
	iD = as
	iE = as
	iF = as
	iG = as
	iH = as
	iI = as
	iJ = as
	iK = as
	iL = as
	iM = as
	iN = as
	iO = as
	iP = as
	iQ = q2
	goto bz
bA:
	qU = 0
	qV = Mu
	qW = Mv
	qX = qU
	qY = g
	qZ = Mw
	q0 = Mx
	q1 = qU
	q2 = qU
	goto aE
f0:
	bK = b + 164
	l9 = b + 160 | 4
	c = iR
	g = l8
aF:
	PF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PG = m.G36
	PH = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[4])))
	if PF != PG {
		goto f3
	}
	ma = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ma&1 == 0 {
		goto f4
	}
	sd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sd {
		br = c
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sd + 1
	br = c
bB:
	PP = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[5])))
	if br != sk {
		goto f5
	}
	iS = 1
aG:
	so = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < so {
		goto bC
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = sp
	if sp != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bC:
	if iS == 0 {
		goto f6
	}
	PU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PV = m.G36
	PW = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[4])))
	if PU != PV {
		goto f7
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mb&1 == 0 {
		goto f8
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sr {
		ip = c
		goto f9
	}
	ss = sr + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ss
	Mf = c
	pJ = ss
ga:
	if 1073741823 < pJ {
		goto bD
	}
	Mg = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Mg
	if Mg != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bD:
	ip = Mf
f9:
	Mh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	YM = m.G36
	YN = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(YN)+uint32(_consts[6])))
	if Mh != YM {
		goto gb
	}
	pK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if pK&1 == 0 {
		goto gc
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < Mi {
		iq = eI
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = Mi + 1
	iq = eI
bE:
	Mn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Mn {
		c = ip
		g = iq
		goto aF
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Mo
	if Mo != 0 {
		c = ip
		g = iq
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = ip
	g = iq
	goto aF
u:
	if gP != 0 {
		br = gP
		goto bB
	}
	k6 = c
	k7 = 2164
	goto t
gd:
	sg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if se != 0 {
		goto ge
	}
	sh = sg
gf:
	si = 10
	sj = base.I32_rem_s(sh, si)
	PO = m.Env.PyLong_FromLong(m, sj>>31&si+sj)
	a = m.M
	gP = PO
	goto u
f3:
	PN = m.Env.PyNumber_Remainder(m, c, sc)
	a = m.M
	gP = PN
	goto u
f4:
	se = ma & 2
	sf = int32(uint32(ma) >> 3)
	if sf == 1 {
		goto gd
	}
	if sf != 2 {
		goto gg
	}
	YX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	YY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	OC = YX<<30 | YY
	if se != 0 {
		goto gh
	}
	OD = OC
gi:
	OE = 10
	OF = base.I64_rem_s(OD, OE)
	PI = m.Env.PyLong_FromLongLong(m, OF>>63&OE+OF)
	a = m.M
	gP = PI
	goto u
gg:
	PJ = m.G36
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)+48))
	PL = *(*int32)(unsafe.Add(a, uint32(PK)+12))
	PM = m.T0[PL].(func(*base.Module, int32, int32) int32)(m, c, sc)
	a = m.M
	gP = PM
	goto u
gh:
	OD = 0 - OC
	goto gi
ge:
	sh = 0 - sg
	goto gf
f5:
	sl = *(*int32)(unsafe.Add(a, uint32(br)+4))
	PQ = m.G36
	if sl == PQ {
		PR = *(*int32)(unsafe.Add(a, uint32(br)+8))
		iS = PR & 1
		goto aG
	}
	PS = m.G35
	if sl == PS {
		Zv = *(*float64)(unsafe.Add(a, uint32(br)+8))
		iS = base.F64_eq(Zv, float64(0))
		goto aG
	}
	sm = 0
	PT = m.Env.PyObject_RichCompare(m, br, sk, int32(2))
	a = m.M
	sn = Fn423(m, PT)
	a = m.M
	if sm <= sn {
		iS = sn
		goto aG
	}
	Mu = br
	Mv = 0
	Mw = 2164
	Mx = sm
	goto bA
v:
	if io != 0 {
		goto gj
	}
	k6 = c
	k7 = 2165
	goto t
bF:
	k6 = c
	k7 = 2168
	goto t
w:
	rd = c
	re = kh
	rf = f
	rg = g
	rh = h
	ri = ki
	rj = e
	rk = kj
	goto br
x:
	kh = kf
	ki = kg
	kj = 0
	goto w
gk:
	Mc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if st != 0 {
		goto gl
	}
	pI = Mc
gm:
	Md = 10
	Me = base.I32_div_s(pI, Md)
	YK = m.Env.PyLong_FromLong(m, Me-base.B2i32(pI < Me*Md))
	a = m.M
	io = YK
	goto v
f6:
	sv = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[0])))
	mc = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[1])))
	P4 = *(*int32)(unsafe.Add(a, uint32(mc)+12))
	gQ = m.Env.X_PyDict_GetItem_KnownHash(m, P3, mc, P4)
	a = m.M
	if gQ == 0 {
		goto gn
	}
	sw = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < sw {
		ca = gQ
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = sw + 1
	ca = gQ
bG:
	P8 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	P9 = m.G43
	if P8 == P9 {
		goto gp
	}
	gR = ca
	dR = 0
	sD = -2147483647
	sE = bK
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	e = Fn399(m, gR, sE, sD)
	a = m.M
	if dR == 0 {
		goto aH
	}
	sF = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < sF {
		goto aH
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = sG
	if sG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aH:
	sH = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < sH {
		goto bH
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = sI
	if sI != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
bH:
	sJ = 0
	if e != 0 {
		goto gr
	}
	q7 = c
	q8 = sJ
	q9 = g
	ra = h
	rb = 2168
	rc = 0
	goto bq
f7:
	P2 = m.Env.PyNumber_InPlaceFloorDivide(m, c, sq)
	a = m.M
	io = P2
	goto v
f8:
	st = mb & 2
	su = int32(uint32(mb) >> 3)
	if su == 1 {
		goto gk
	}
	if su != 2 {
		goto gs
	}
	YZ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	Y0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	OG = YZ<<30 | Y0
	if st != 0 {
		goto gt
	}
	rM = OG
gu:
	OH = 10
	OI = base.I64_div_s(rM, OH)
	PX = m.Env.PyLong_FromLongLong(m, OI-base.I64_extend_i32_u(base.B2i32(rM < OI*OH)))
	a = m.M
	io = PX
	goto v
gs:
	PY = m.G36
	PZ = *(*int32)(unsafe.Add(a, uint32(PY)+48))
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)+116))
	P1 = m.T0[P0].(func(*base.Module, int32, int32) int32)(m, c, sq)
	a = m.M
	io = P1
	goto v
gt:
	rM = 0 - OG
	goto gu
gn:
	sx = m.Env.PyErr_Occurred(m)
	a = m.M
	if sx == 0 {
		goto gv
	}
	P5 = m.G11
	P6 = *(*int32)(unsafe.Add(a, uint32(P5)))
	P7 = m.Env.PyErr_GivenExceptionMatches(m, sx, P6)
	a = m.M
	if P7 == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gv:
	sy = Fn410(m, mc)
	a = m.M
	if sy == 0 {
		goto bF
	}
	ca = sy
	goto bG
gp:
	md = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	me = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	sz = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < sz {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(me))) = sz + 1
gw:
	sA = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < sA {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(md))) = sA + 1
gx:
	sB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < sB {
		goto bI
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = sC
	if sC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bI:
	gR = md
	dR = me
	sD = 2
	sE = b + 160
	goto gq
gr:
	Qa = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[2])))
	Qb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(Qb)+72))
	if sL == 0 {
		goto gy
	}
	Qc = m.T0[sL].(func(*base.Module, int32, int32) int32)(m, e, sK)
	a = m.M
	iT = Qc
gz:
	if iT != 0 {
		goto gA
	}
	q7 = c
	q8 = sJ
	q9 = g
	ra = h
	rb = 2169
	rc = e
	goto bq
gy:
	Qd = m.Env.PyObject_GetAttr(m, e, sK)
	a = m.M
	iT = Qd
	goto gz
gA:
	Qe = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[3])))
	Qf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(Qf)+72))
	if sN == 0 {
		goto gB
	}
	Qg = m.T0[sN].(func(*base.Module, int32, int32) int32)(m, e, sM)
	a = m.M
	mf = Qg
gC:
	if mf != 0 {
		goto gD
	}
	Mu = iT
	Mv = 0
	Mw = 2169
	Mx = e
	goto bA
gB:
	Qh = m.Env.PyObject_GetAttr(m, e, sM)
	a = m.M
	mf = Qh
	goto gC
gD:
	d = iT
	f = mf
aI:
	Qi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Qj = m.G36
	Qk = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[4])))
	if Qi != Qj {
		goto gE
	}
	mg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mg&1 == 0 {
		goto gF
	}
	sP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sP {
		bs = d
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = sP + 1
	bs = d
bJ:
	Qs = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[5])))
	if bs != sW {
		goto gG
	}
	iU = 1
aJ:
	s0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < s0 {
		goto bK
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = s1
	if s1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bK:
	if iU == 0 {
		goto gH
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Qy = m.G36
	Qz = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[4])))
	if Qx != Qy {
		goto gI
	}
	mh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mh&1 == 0 {
		goto gJ
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s3 {
		im = d
		goto gK
	}
	s4 = s3 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s4
	LT = d
	pG = s4
gL:
	if 1073741823 < pG {
		goto bL
	}
	LU = pG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = LU
	if LU != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bL:
	im = LT
gK:
	LV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Yz = m.G36
	YA = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[6])))
	if LV != Yz {
		goto gM
	}
	pH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if pH&1 == 0 {
		goto gN
	}
	LW = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < LW {
		in = eG
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = LW + 1
	in = eG
bM:
	Ma = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Ma {
		d = im
		f = in
		goto aI
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Mb
	if Mb != 0 {
		d = im
		f = in
		goto aI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = im
	f = in
	goto aI
y:
	if gS != 0 {
		bs = gS
		goto bJ
	}
	kf = d
	kg = 2170
	goto x
gO:
	sS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if sQ != 0 {
		goto gP
	}
	sT = sS
gQ:
	sU = 10
	sV = base.I32_rem_s(sT, sU)
	Qr = m.Env.PyLong_FromLong(m, sV>>31&sU+sV)
	a = m.M
	gS = Qr
	goto y
gE:
	Qq = m.Env.PyNumber_Remainder(m, d, sO)
	a = m.M
	gS = Qq
	goto y
gF:
	sQ = mg & 2
	sR = int32(uint32(mg) >> 3)
	if sR == 1 {
		goto gO
	}
	if sR != 2 {
		goto gR
	}
	Y1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	Y2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	OJ = Y1<<30 | Y2
	if sQ != 0 {
		goto gS
	}
	OK = OJ
gT:
	OL = 10
	OM = base.I64_rem_s(OK, OL)
	Ql = m.Env.PyLong_FromLongLong(m, OM>>63&OL+OM)
	a = m.M
	gS = Ql
	goto y
gR:
	Qm = m.G36
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm)+48))
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)+12))
	Qp = m.T0[Qo].(func(*base.Module, int32, int32) int32)(m, d, sO)
	a = m.M
	gS = Qp
	goto y
gS:
	OK = 0 - OJ
	goto gT
gP:
	sT = 0 - sS
	goto gQ
z:
	if il != 0 {
		goto gU
	}
	kf = d
	kg = 2171
	goto x
aK:
	rd = c
	re = d
	rf = t
	rg = pD
	rh = h
	ri = pE
	rj = e
	rk = pF
	goto br
aL:
	pD = pB
	pE = pC
	pF = 0
	goto aK
bN:
	ai = 0
	eL = b
	eM = c
	cO = LQ
	eN = d
	eO = t
	eP = j
	eQ = h
	eR = LR
	eS = e
	eT = ai
	eU = ai
	eV = ai
	eW = ai
	eX = ai
	eY = ai
	eZ = ai
	e0 = ai
	e1 = ai
	e2 = ai
	e3 = ai
	e4 = ai
	e5 = ai
	e6 = ai
	e7 = LS
	e8 = ai
	e9 = ai
	fa = ai
	goto i
aM:
	LP = 0
	k8 = c
	k9 = d
	la = pw
	lb = px
	lc = h
	ld = py
	le = e
	lf = pz
	lg = LP
	lh = LP
	li = pA
	goto aa
bO:
	pw = f
	px = g
	py = LN
	pz = i
	pA = LO
	goto aM
k:
	pv = 0
	eL = b
	eM = h2
	cO = h3
	eN = d
	eO = f
	eP = g
	eQ = h
	eR = h4
	eS = e
	eT = pv
	eU = h5
	eV = h6
	eW = h7
	eX = h8
	eY = h9
	eZ = ia
	e0 = ib
	e1 = ic
	e2 = id
	e3 = ie
	e4 = ig
	e5 = ih
	e6 = pv
	e7 = ii
	e8 = ij
	e9 = ik
	fa = pv
	goto i
aN:
	aK = 0
	h2 = c
	h3 = ps
	h4 = pt
	h5 = i
	h6 = aK
	h7 = aK
	h8 = aK
	h9 = aK
	ia = aK
	ib = aK
	ic = aK
	id = aK
	ie = aK
	ig = aK
	ih = aK
	ii = pu
	ij = aK
	ik = aK
	goto k
A:
	LM = 0
	k8 = c
	k9 = d
	la = f
	lb = g
	lc = h
	ld = kd
	le = e
	lf = i
	lg = LM
	lh = ke
	li = LM
	goto aa
bP:
	kd = 2204
	ke = 0
	goto A
bQ:
	LL = 0
	lv = b
	lw = c
	lx = d
	ly = f
	lz = g
	lA = h
	lB = LJ
	lC = e
	lD = i
	lE = ad
	lF = LL
	lG = bI
	lH = LK
	lI = LL
	goto ac
bR:
	LJ = LI
	LK = 0
	goto bQ
bS:
	LI = 2232
	goto bR
aO:
	pr = 0
	a5 = pc
	a6 = pd
	co = b
	a7 = pe
	a8 = d
	a9 = f
	ba = g
	bb = h
	bc = e
	bd = pf
	be = pg
	bf = ph
	bg = pi
	bh = pj
	bi = pk
	bj = pl
	bk = pm
	bl = pn
	bm = pr
	bn = po
	bo = pp
	bp = pr
	cp = pq
	bq = pr
	goto d
bT:
	pc = Lu
	pd = Lv
	pe = Lw
	pf = i
	pg = Ly
	ph = Lz
	pi = LA
	pj = LB
	pk = LC
	pl = LD
	pm = LE
	pn = LF
	po = Lx
	pp = LG
	pq = LH
	goto aO
bU:
	cn = 0
	Lu = 0
	Lv = cn
	Lw = c
	Lx = bI
	Ly = ad
	Lz = cn
	LA = cn
	LB = cn
	LC = cn
	LD = cn
	LE = cn
	LF = cn
	LG = cn
	LH = Lt
	goto bT
bV:
	Ls = 0
	lv = b
	lw = c
	lx = d
	ly = f
	lz = Lp
	lA = h
	lB = Lq
	lC = e
	lD = i
	lE = ad
	lF = Ls
	lG = b6
	lH = Lr
	lI = Ls
	goto ac
bW:
	Lp = g
	Lq = Ln
	Lr = Lo
	goto bV
bX:
	pb = 0
	a5 = K8
	a6 = K9
	co = b
	a7 = La
	a8 = d
	a9 = f
	ba = Lm
	bb = h
	bc = e
	bd = i
	be = Lb
	bf = Lc
	bg = Ld
	bh = Le
	bi = Lf
	bj = Lg
	bk = Lh
	bl = Li
	bm = pb
	bn = Lj
	bo = Lk
	bp = pb
	cp = Ll
	bq = pb
	goto d
B:
	cm = 0
	K8 = kb
	K9 = cm
	La = c
	Lb = ad
	Lc = cm
	Ld = cm
	Le = cm
	Lf = cm
	Lg = cm
	Lh = cm
	Li = cm
	Lj = b6
	Lk = cm
	Ll = kc
	Lm = dc
	goto bX
bY:
	Lp = dc
	Lq = K7
	Lr = Jf
	goto bV
bZ:
	K6 = 0
	dB = b
	dC = KZ
	dD = d
	dE = f
	dF = K0
	dG = h
	dH = K1
	dI = e
	dJ = i
	dK = K2
	dL = K3
	dM = K4
	dN = K5
	dO = K6
	dP = K6
	goto e
b:
	KZ = aY
	K0 = a4
	K1 = aZ
	K2 = a0
	K3 = a1
	K4 = a2
	K5 = a3
	goto bZ
b0:
	ka = 0
	fZ = KJ
	f0 = b
	f1 = KK
	f2 = d
	f3 = f
	f4 = KL
	f5 = h
	f6 = KM
	f7 = e
	f8 = KN
	f9 = KO
	ga = KP
	gb = KQ
	gc = KR
	gd = KS
	ge = KT
	gf = KU
	gg = ka
	gh = ka
	gi = ka
	gj = ka
	gk = KV
	gl = KW
	gm = KX
	gn = KY
	goto aD
aP:
	KJ = oW
	KK = oX
	KL = oY
	KM = oZ
	KN = o0
	KO = o1
	KP = o2
	KQ = o3
	KR = o4
	KS = o5
	KT = o6
	KU = 0
	KV = o7
	KW = o8
	KX = o9
	KY = pa
	goto b0
b1:
	oV = 0
	oW = Ky
	oX = Kz
	oY = KA
	oZ = KB
	o0 = KC
	o1 = i
	o2 = KD
	o3 = KE
	o4 = KF
	o5 = oV
	o6 = oV
	o7 = KG
	o8 = KH
	o9 = oV
	pa = KI
	goto aP
b2:
	Ky = 0
	Kz = Ko
	KA = Kp
	KB = Kq
	KC = Kr
	KD = Ks
	KE = Kt
	KF = Ku
	KG = Kv
	KH = Kw
	KI = Kx
	goto b1
b3:
	Ko = Ke
	Kp = Kf
	Kq = Kg
	Kr = Kh
	Ks = Ki
	Kt = Kj
	Ku = Kk
	Kv = Kl
	Kw = Km
	Kx = Kn
	goto b2
l:
	Yc = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[7])))
	if Yd == 0 {
		goto aQ
	}
	j6 = 0
	hX = 2277
	Ye = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[6])))
	Ju = Fn402(m, r, Yf)
	a = m.M
	if Ju < j6 {
		aY = r
		aZ = hX
		a0 = A
		a1 = B
		a2 = j6
		a3 = z
		a4 = w
		goto b
	}
	if Ju != 0 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0
	hY = m.Env.PyTuple_FromArray(m, b+160, int32(1))
	a = m.M
	if hY == 0 {
		aY = r
		aZ = hX
		a0 = A
		a1 = B
		a2 = j6
		a3 = z
		a4 = w
		goto b
	}
	j7 = 0
	Yg = m.G23
	Yh = *(*int32)(unsafe.Add(a, uint32(Yg)))
	Fn401(m, Yh, hY, j7)
	a = m.M
	Jv = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < Jv {
		aY = r
		aZ = hX
		a0 = A
		a1 = B
		a2 = j7
		a3 = z
		a4 = w
		goto b
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = Jw
	if Jw != 0 {
		aY = r
		aZ = hX
		a0 = A
		a1 = B
		a2 = j7
		a3 = z
		a4 = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
	aY = r
	aZ = hX
	a0 = A
	a1 = B
	a2 = j7
	a3 = z
	a4 = w
	goto b
b4:
	m.Env.X_Py_Dealloc(m, Jo)
	a = m.M
	r = Jp
	A = Jq
	B = Jr
	z = Js
	w = Jt
	goto l
aR:
	Iy = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if Iy != -1 {
		goto gW
	}
	ID = db
	IE = 0
gX:
	bJ = 0
	h2 = c
	h3 = ID
	h4 = 2232
	h5 = i
	h6 = bI
	h7 = ad
	h8 = bJ
	h9 = bJ
	ia = bJ
	ib = bJ
	ic = bJ
	id = bJ
	ie = bJ
	ig = bJ
	ih = bJ
	ii = IE
	ij = bJ
	ik = bJ
	goto k
C:
	oK = 0
	fA = b
	fB = jP
	fC = d
	fD = f
	fE = g
	fF = h
	fG = jQ
	fH = e
	fI = oK
	fJ = jR
	fK = jS
	fL = jT
	fM = jU
	fN = jV
	fO = jW
	fP = jX
	fQ = jY
	fR = jZ
	fS = j0
	fT = j1
	fU = j2
	fV = j3
	fW = oK
	fX = j4
	fY = oK
	goto aB
b5:
	jP = Ik
	jQ = Il
	jR = i
	jS = Im
	jT = 0
	jU = In
	jV = Io
	jW = Ip
	jX = Iq
	jY = Ir
	jZ = Is
	j0 = It
	j1 = Iu
	j2 = Iv
	j3 = Iw
	j4 = Ix
	goto C
aS:
	XP = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	XQ = m.G43
	if XP == XQ {
		goto gY
	}
	H6 = -2147483647
	hS = ci
	ez = 0
	H7 = bK
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ez
	eA = Fn399(m, hS, H7, H6)
	a = m.M
	if ez == 0 {
		goto aT
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < H8 {
		goto aT
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = H9
	if H9 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aT:
	Ia = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < Ia {
		goto b6
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = Ib
	if Ib != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
b6:
	if eA == 0 {
		goto bP
	}
	Ic = 0
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[6])))
	bI = Fn393(m, eA, XS, 1, Ic)
	a = m.M
	if bI != 0 {
		goto g0
	}
	ps = eA
	pt = 2204
	pu = Ic
	goto aN
D:
	bH = 0
	pc = jN
	pd = bH
	pe = c
	pf = i
	pg = bH
	ph = bH
	pi = bH
	pj = bH
	pk = bH
	pl = bH
	pm = bH
	pn = bH
	po = bH
	pp = bH
	pq = jO
	goto aO
E:
	ex = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if ex != 0 {
		goto g1
	}
	LN = 2201
	LO = gT
	goto bO
m:
	HM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < HM {
		goto E
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = HN
	if HN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto E
aU:
	aX = 0
	F = i
	G = d
	H = f
	I = g
	J = oE
	K = c
	L = e
	N = oF
	O = aX
	P = i
	Q = aX
	R = aX
	S = aX
	T = aX
	U = aX
	V = aX
	W = aX
	X = aX
	Y = aX
	Z = aX
	aa = aX
	goto a
b7:
	oE = 2199
	oF = HL
	goto aU
aV:
	b4 = 0
	jP = c
	jQ = oC
	jR = i
	jS = b2
	jT = b4
	jU = b4
	jV = b4
	jW = an
	jX = b4
	jY = b4
	jZ = b4
	j0 = b4
	j1 = b4
	j2 = b4
	j3 = oD
	j4 = b4
	goto C
b8:
	HK = 0
	p7 = Hs
	p8 = Ht
	p9 = d
	qa = f
	qb = Hu
	qc = Hv
	qd = e
	qe = Hw
	qf = Hx
	qg = Hy
	qh = Hz
	qi = HA
	qj = HB
	qk = HK
	ql = HC
	qm = HD
	qn = HE
	qo = HF
	qp = HG
	qq = HH
	qr = HK
	qs = HI
	qt = HJ
	goto f1
b9:
	Ho = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Ho {
		goto ca
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = Hp
	if Hp != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ca:
	XG = Fn553(m)
	a = m.M
	if XG != 0 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Hn
	Hq = m.G1
	if c9 != 0 {
		goto g3
	}
	Hr = 30144
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Hq + Hr
	XH = m.G25
	XI = *(*int32)(unsafe.Add(a, uint32(XH)))
	XJ = m.Env.PyErr_Format(m, XI, Hq+59132, b+144)
	a = m.M
g2:
	bG = 0
	Hs = c
	Ht = c9
	Hu = g
	Hv = 2249
	Hw = 0
	Hx = i
	Hy = b2
	Hz = bG
	HA = bG
	HB = bG
	HC = bG
	HD = bG
	HE = bG
	HF = bG
	HG = bG
	HH = bG
	HI = bG
	HJ = bG
	goto b8
cb:
	aW = 0
	a5 = 0
	a6 = aW
	co = b
	a7 = cI
	a8 = d
	a9 = f
	ba = g
	bb = h
	bc = e
	bd = i
	be = aW
	bf = aW
	bg = aW
	bh = aW
	bi = aW
	bj = aW
	bk = u
	bl = aW
	bm = aW
	bn = b2
	bo = aW
	bp = aW
	cp = Hm
	bq = aW
	goto d
g5:
	ac = cI
	eu = FU
	ar = b2
g6:
	oq = 0
	Xg = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[5])))
	F0 = Fn546(m, eu, Xh, oq)
	a = m.M
	if oq <= F0 {
		goto g7
	}
	Hj = 2252
	Hk = eu
	Hl = oq
g8:
	cM = 0
	Ik = ac
	Il = Hj
	Im = ar
	In = u
	Io = cM
	Ip = Hk
	Iq = cM
	Ir = cM
	Is = cM
	It = cM
	Iu = cM
	Iv = cM
	Iw = Hl
	Ix = cM
	goto b5
g9:
	FX = m.G5
	FY = *(*int32)(unsafe.Add(a, uint32(FX)))
	if 1073741823 < FY {
		Hm = FX
		goto cb
	}
	FZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(FZ))) = FY + 1
	Hm = FZ
	goto cb
cc:
	op = 0
	dB = b
	dC = cI
	dD = d
	dE = f
	dF = g
	dG = h
	dH = FV
	dI = e
	dJ = i
	dK = op
	dL = u
	dM = op
	dN = b2
	dO = FW
	dP = op
	goto e
cd:
	if FT != 0 {
		goto g9
	}
	Xe = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[8])))
	FU = Fn566(m, cI, Xf, 5)
	a = m.M
	if FU != 0 {
		goto g5
	}
	FV = 2252
	FW = 0
	goto cc
ha:
	FP = 0
	FQ = m.G5
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	if 1073741823 < FR {
		jN = FP
		jO = FQ
		goto D
	}
	FS = m.G5
	*(*int32)(unsafe.Add(a, uint32(FS))) = FR + 1
	jN = FP
	jO = FS
	goto D
n:
	FL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < FL {
		goto ce
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = FM
	if FM != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ce:
	Xa = m.G31
	if u == Xa {
		goto cf
	}
	Xb = m.G30
	if u == Xb {
		goto cf
	}
	Xc = m.G5
	if u != Xc {
		goto hb
	}
cf:
	Xd = m.G31
	FT = base.B2i32(u == Xd)
	goto cd
cg:
	m.Env.X_Py_Dealloc(m, FJ)
	a = m.M
	cI = FI
	u = FK
	goto n
hc:
	FG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < FG {
		cI = c9
		u = hL
		goto n
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = FH
	if FH != 0 {
		cI = c9
		u = hL
		goto n
	}
	FI = c9
	FJ = aU
	FK = hL
	goto cg
ch:
	eK = Fo
	kk = Fp
	kl = d
	km = f
	kn = g
	ko = Fq
	kp = c
	kq = e
	kr = Fr
	ks = Fs
	kt = Ft
	ku = Fu
	kv = Fv
	kw = Fw
	kx = Fx
	ky = Fy
	kz = Fz
	kA = FA
	kB = FB
	kC = FC
	kD = FD
	kE = FE
	kF = FF
	kG = 0
	goto aA
aW:
	Wu = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[9])))
	if i == Ez {
		goto m
	}
	EA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Wv = m.G36
	if EA != Wv {
		goto hd
	}
	Ww = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Ww&-6 != 8 {
		goto he
	}
	Wx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	od = base.B2i32(Wx == 2)
ci:
	if od != 0 {
		goto m
	}
he:
	WA = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[10])))
	if i == ED {
		goto m
	}
	EE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	WB = m.G36
	if EE != WB {
		goto hf
	}
	WC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if WC&-6 != 8 {
		goto hg
	}
	WD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	oe = base.B2i32(WD == 4)
cj:
	if oe != 0 {
		goto m
	}
hg:
	EH = 0
	EI = 2199
	WG = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[11])))
	EJ = Fn546(m, i, WH, 6)
	a = m.M
	if EJ < EH {
		oE = EI
		oF = EH
		goto aU
	}
	if EJ != 0 {
		goto m
	}
	EK = 0
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[12])))
	EL = Fn546(m, i, WJ, 8)
	a = m.M
	if EL < EK {
		oE = EI
		oF = EK
		goto aU
	}
	EM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < EM {
		goto ck
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = EN
	if EN != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ck:
	if EL != 0 {
		goto E
	}
	of = 0
	WK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[8])))
	EO = Fn546(m, i, WL, 5)
	a = m.M
	if of <= EO {
		goto hh
	}
	kd = 2245
	ke = of
	goto A
cl:
	if 1073741823 < oc {
		i = jH
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = oc + 1
	i = jH
	goto aW
F:
	if eq != 0 {
		goto hi
	}
	kh = d
	ki = 2198
	kj = gT
	goto w
cm:
	Ey = 0
	rl = c
	rm = d
	rn = f
	ro = g
	rp = h
	rq = Ex
	rr = e
	rs = tu
	rt = Ey
	ru = Ey
	goto bs
cn:
	hG = 0
	pc = Eo
	pd = hG
	pe = c
	pf = hG
	pg = hG
	ph = Ep
	pi = Eq
	pj = Er
	pk = Es
	pl = Et
	pm = hG
	pn = Eu
	po = hG
	pp = Ev
	pq = Ew
	goto aO
G:
	c8 = 0
	lJ = c8
	lK = b
	lL = c
	lM = d
	lN = f
	lO = g
	lP = h
	lQ = jC
	lR = e
	lS = jD
	lT = c8
	lU = jE
	lV = jG
	lW = jF
	lX = c8
	lY = c8
	lZ = c8
	l3 = c8
	l4 = c8
	goto ad
co:
	jB = 0
	Eo = 0
	Ep = jB
	Eq = l
	Er = k
	Es = n
	Et = jB
	Eu = jB
	Ev = jB
	Ew = En
	goto cn
aX:
	b1 = 0
	F = ak
	G = d
	H = f
	I = g
	J = oa
	K = c
	L = e
	N = ob
	O = b1
	P = b1
	Q = b1
	R = b1
	S = b1
	T = l
	U = k
	V = n
	W = b1
	X = b1
	Y = b1
	Z = b1
	aa = b1
	goto a
cp:
	Ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Ej {
		goto cq
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Ek
	if Ek != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cq:
	Wp = Fn553(m)
	a = m.M
	if Wp != 0 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ei
	El = m.G1
	if cU != 0 {
		goto hk
	}
	Em = 30144
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = El + Em
	Wq = m.G25
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)))
	Ws = m.Env.PyErr_Format(m, Wr, El+59132, b+96)
	a = m.M
hj:
	bD = 0
	dd = b
	de = c
	df = d
	dg = f
	dh = g
	di = h
	dj = 2308
	dk = e
	dl = bD
	dm = bD
	dn = bD
	do = bD
	dp = bD
	dq = l
	dr = n
	ds = bD
	dt = bD
	du = bD
	dv = bD
	dw = 0
	dx = cU
	dy = bD
	dz = k
	dA = bD
	goto j
cr:
	c7 = 0
	a5 = D9
	a6 = Ea
	co = b
	a7 = Eb
	a8 = d
	a9 = f
	ba = Ec
	bb = h
	bc = e
	bd = c7
	be = c7
	bf = Ed
	bg = l
	bh = k
	bi = n
	bj = Ee
	bk = c7
	bl = Ef
	bm = c7
	bn = c7
	bo = Eg
	bp = c7
	cp = Eh
	bq = c7
	goto d
cs:
	jA = 0
	D9 = 0
	Ea = jA
	Eb = c
	Ec = x
	Ed = jA
	Ee = v
	Ef = jA
	Eg = jA
	Eh = D8
	goto cr
ct:
	n9 = 0
	Ne = n9
	Nf = b
	Ng = c
	Nh = d
	Ni = f
	Nj = x
	Nk = h
	Nl = D2
	Nm = e
	Nn = D3
	No = n9
	Np = l
	Nq = k
	Nr = n
	Ns = v
	Nt = n9
	Nu = D4
	Nv = D5
	Nw = D6
	Nx = D7
	goto fQ
cu:
	cG = 0
	KJ = cG
	KK = c
	KL = x
	KM = 2313
	KN = cG
	KO = cG
	KP = cG
	KQ = cG
	KR = cG
	KS = l
	KT = n
	KU = v
	KV = D1
	KW = cG
	KX = k
	KY = cG
	goto b0
aY:
	ep = 0
	F = al
	G = d
	H = f
	I = x
	J = n7
	K = c
	L = e
	N = n8
	O = ep
	P = ep
	Q = ep
	R = ep
	S = ep
	T = l
	U = k
	V = n
	W = v
	X = y
	Y = cW
	Z = cX
	aa = ep
	goto a
cv:
	DX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < DX {
		goto cw
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = DY
	if DY != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cw:
	Wl = Fn553(m)
	a = m.M
	if Wl != 0 {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DW
	DZ = m.G1
	if cY != 0 {
		goto hn
	}
	D0 = 30144
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DZ + D0
	Wm = m.G25
	Wn = *(*int32)(unsafe.Add(a, uint32(Wm)))
	Wo = m.Env.PyErr_Format(m, Wn, DZ+59132, b+48)
	a = m.M
hm:
	c6 = 0
	dd = b
	de = c
	df = d
	dg = f
	dh = x
	di = h
	dj = 2315
	dk = e
	dl = c6
	dm = c6
	dn = c6
	do = c6
	dp = c6
	dq = l
	dr = n
	ds = v
	dt = y
	du = cW
	dv = cX
	dw = 0
	dx = cY
	dy = c6
	dz = k
	dA = c6
	goto j
cx:
	c5 = 0
	eL = b
	eM = DK
	cO = DL
	eN = d
	eO = f
	eP = DM
	eQ = h
	eR = DN
	eS = e
	eT = c5
	eU = c5
	eV = c5
	eW = c5
	eX = c5
	eY = l
	eZ = DO
	e0 = n
	e1 = DP
	e2 = DQ
	e3 = DR
	e4 = DS
	e5 = DT
	e6 = c5
	e7 = DU
	e8 = DV
	e9 = k
	fa = c5
	goto i
cy:
	cF = 0
	fA = b
	fB = DB
	fC = d
	fD = f
	fE = DC
	fF = h
	fG = DD
	fH = e
	fI = cF
	fJ = cF
	fK = cF
	fL = cF
	fM = cF
	fN = l
	fO = DE
	fP = n
	fQ = DF
	fR = DG
	fS = DH
	fT = DI
	fU = cF
	fV = DJ
	fW = cF
	fX = k
	fY = cF
	goto aB
cz:
	n6 = 0
	gp = n6
	gq = n6
	gr = b
	gs = Do
	gt = d
	gu = f
	gv = Dp
	gw = h
	gx = Dq
	gy = e
	gz = Dr
	gA = Ds
	gB = Du
	gC = l
	gD = k
	gE = n
	gF = Dt
	gG = n6
	gH = Dv
	gI = Dw
	gJ = Dx
	gK = Dy
	gL = Dz
	gM = DA
	goto h
cA:
	hF = 0
	Do = Dg
	Dp = Dh
	Dq = Di
	Dr = hF
	Ds = hF
	Dt = Dj
	Du = Dk
	Dv = Dl
	Dw = hF
	Dx = Dm
	Dy = Dn
	Dz = hF
	DA = hF
	goto cz
H:
	Dg = c
	Dh = x
	Di = jy
	Dj = v
	Dk = y
	Dl = am
	Dm = jz
	Dn = ay
	goto cA
I:
	D9 = 0
	Ea = jq
	Eb = jr
	Ec = js
	Ed = ju
	Ee = jt
	Ef = jv
	Eg = jw
	Eh = jx
	goto cr
aZ:
	hE = 0
	Do = n3
	Dp = n4
	Dq = n5
	Dr = hE
	Ds = yW
	Dt = ae
	Du = af
	Dv = ag
	Dw = hE
	Dx = hE
	Dy = ah
	Dz = hE
	DA = hE
	goto cz
a0:
	n3 = aH
	n4 = aT
	n5 = n2
	goto aZ
cB:
	DB = aH
	DC = aT
	DD = 2329
	DE = c0
	DF = ae
	DG = af
	DH = ag
	DI = ah
	DJ = 0
	goto cy
c:
	Dg = D
	Dh = az
	Di = bZ
	Dj = ae
	Dk = af
	Dl = ag
	Dm = b0
	Dn = ah
	goto cA
cC:
	Df = 0
	gp = aA
	gq = Df
	gr = b
	gs = D
	gt = d
	gu = f
	gv = az
	gw = h
	gx = C8
	gy = e
	gz = C9
	gA = Da
	gB = af
	gC = l
	gD = k
	gE = n
	gF = ae
	gG = Df
	gH = ag
	gI = Db
	gJ = Dc
	gK = ah
	gL = Dd
	gM = De
	goto h
cD:
	n1 = 0
	C8 = C4
	C9 = n1
	Da = C5
	Db = n1
	Dc = n1
	Dd = C6
	De = C7
	goto cC
cE:
	C3 = 0
	C4 = 2339
	C5 = yW
	C6 = C3
	C7 = C3
	goto cD
cF:
	c4 = 0
	eL = b
	eM = D
	cO = CX
	eN = d
	eO = f
	eP = az
	eQ = h
	eR = CY
	eS = e
	eT = c4
	eU = c4
	eV = c4
	eW = c4
	eX = c4
	eY = l
	eZ = CZ
	e0 = n
	e1 = ae
	e2 = af
	e3 = ag
	e4 = ah
	e5 = C0
	e6 = c4
	e7 = C1
	e8 = C2
	e9 = k
	fa = c4
	goto i
a1:
	CW = 0
	CX = nY
	CY = nZ
	CZ = CW
	C0 = aA
	C1 = n0
	C2 = CW
	goto cF
cG:
	a5 = aA
	a6 = CO
	co = b
	a7 = D
	a8 = d
	a9 = f
	ba = az
	bb = h
	bc = e
	bd = CP
	be = CQ
	bf = af
	bg = l
	bh = k
	bi = n
	bj = ae
	bk = CR
	bl = ag
	bm = CS
	bn = CT
	bo = ah
	bp = CU
	cp = CV
	bq = 0
	goto d
cH:
	eo = 0
	CO = 0
	CP = eo
	CQ = eo
	CR = eo
	CS = eo
	CT = eo
	CU = eo
	CV = CN
	goto cG
cI:
	CM = 0
	C8 = CH
	C9 = CM
	Da = CM
	Db = CI
	Dc = CJ
	Dd = CK
	De = CL
	goto cC
a2:
	nX = 0
	CH = nV
	CI = nX
	CJ = nW
	CK = nX
	CL = nX
	goto cI
cJ:
	CH = 2350
	CI = bC
	CJ = CG
	CK = ce
	CL = 0
	goto cI
hp:
	Cq = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < Cq {
		goto cK
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = Cr
	if Cr != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cK:
	Cs = 0
	hB = Fn394(m, az, bC, Cs)
	a = m.M
	if hB != 0 {
		goto hq
	}
	hC = 0
	ir = b
	is = D
	it = en
	iu = d
	iv = f
	iw = az
	ix = h
	iy = 2350
	iz = e
	iA = ce
	iB = hC
	iC = Cs
	iD = hC
	iE = hC
	iF = l
	iG = bY
	iH = n
	iI = ae
	iJ = af
	iK = ag
	iL = ah
	iM = aA
	iN = hC
	iO = bC
	iP = k
	iQ = hC
	goto bz
cL:
	fA = b
	fB = D
	fC = d
	fD = f
	fE = az
	fF = h
	fG = Ch
	fH = e
	fI = Ci
	fJ = Cj
	fK = Ck
	fL = Cl
	fM = Cm
	fN = l
	fO = Cn
	fP = n
	fQ = ae
	fR = af
	fS = ag
	fT = ah
	fU = aA
	fV = Co
	fW = Cp
	fX = k
	fY = 0
	goto aB
f:
	Wd = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[13])))
	bY = Fn382(m, We)
	a = m.M
	if bY == 0 {
		CG = ej
		goto cJ
	}
	Wf = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[14])))
	em = m.Env.PyNumber_Multiply(m, Wg, bC)
	a = m.M
	if em != 0 {
		goto hr
	}
	Cg = 0
hs:
	nQ = 0
	Ch = 2350
	Ci = ce
	Cj = nQ
	Ck = nQ
	Cl = nQ
	Cm = 0
	Cn = bY
	Co = Cg
	Cp = bC
	goto cL
cM:
	Ce = 0
	Wa = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[5])))
	Cf = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < Cf {
		ce = Ce
		bC = nP
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(nP))) = Cf + 1
	Wb = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[5])))
	ce = Ce
	bC = Wc
	goto f
cN:
	C4 = 2347
	C5 = 0
	C6 = bV
	C7 = 0
	goto cD
ht:
	if B6 == 0 {
		goto hu
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < B8 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = B8 + 1
hv:
	V9 = *(*int32)(unsafe.Add(a, uint32(bX)))
	nO = V9
	jo = bW
hw:
	if 1073741823 < nO {
		bB = jo
		goto a3
	}
	Cb = nO + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Cb
	if Cb != 0 {
		bB = jo
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	bB = jo
a3:
	Cc = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Cc {
		goto cO
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Cd
	if Cd != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cO:
	hA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hA {
		ce = bV
		bC = bB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hA + 1
	if hA == 1073741823 {
		ce = bV
		bC = bB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hA
	if hA != 0 {
		ce = bV
		bC = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	ce = bV
	bC = bB
	goto f
a4:
	B7 = 0
	eK = nv
	kk = B7
	kl = d
	km = f
	kn = nw
	ko = nx
	kp = ny
	kq = e
	kr = nz
	ks = nA
	kt = nB
	ku = nC
	kv = nD
	kw = nE
	kx = nF
	ky = nG
	kz = nH
	kA = nI
	kB = nJ
	kC = nK
	kD = nL
	kE = nM
	kF = B7
	kG = nN
	goto aA
cP:
	AW = 2329
	Vs = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[6])))
	AX = Fn402(m, aH, Vt)
	a = m.M
	if AX < 0 {
		n2 = AW
		goto a0
	}
	if AX == 0 {
		goto cQ
	}
	Vu = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[15])))
	c0 = Fn700(m, l2, Vv, 100)
	a = m.M
	if c0 == 0 {
		n2 = AW
		goto a0
	}
	Vw = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(Vw)+uint32(_consts[16])))
	cD = Fn382(m, Vx)
	a = m.M
	if cD == 0 {
		goto cB
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	Vz = m.G43
	if Vy == Vz {
		goto hx
	}
	hu = cD
	nr = 0
	A2 = -2147483647
	A3 = bK
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nr
	ef = Fn399(m, hu, A3, A2)
	a = m.M
	Fn368(m, nr)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < A4 {
		goto cR
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = A5
	if A5 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
cR:
	if ef == 0 {
		goto cB
	}
	eg = m.Env.PyNumber_FloorDivide(m, c0, ef)
	a = m.M
	if eg != 0 {
		goto hz
	}
	c1 = 0
	nv = ef
	nw = aT
	nx = 2329
	ny = aH
	nz = c1
	nA = c1
	nB = c1
	nC = c1
	nD = c1
	nE = c1
	nF = l
	nG = k
	nH = n
	nI = ae
	nJ = af
	nK = ag
	nL = ah
	nM = c1
	nN = c0
	goto a4
o:
	zD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < zD {
		goto cS
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = zE
	if zE != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cS:
	zF = 0
	UY = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[5])))
	zG = Fn599(m, v, UZ)
	a = m.M
	if zF <= zG {
		goto hA
	}
	zL = 2309
hB:
	jf = 0
	D2 = zL
	D3 = zF
	D4 = jf
	D5 = jf
	D6 = jf
	D7 = jf
	goto ct
cT:
	m.Env.X_Py_Dealloc(m, zC)
	a = m.M
	x = zA
	v = zB
	goto o
hC:
	zy = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < zy {
		x = cU
		v = hm
		goto o
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = zz
	if zz != 0 {
		x = cU
		v = hm
		goto o
	}
	zA = cU
	zB = hm
	zC = aR
	goto cT
cU:
	je = 0
	h2 = c
	h3 = zl
	h4 = zm
	h5 = je
	h6 = je
	h7 = je
	h8 = je
	h9 = zn
	ia = zo
	ib = zp
	ic = zq
	id = zr
	ie = zs
	ig = zt
	ih = zu
	ii = zv
	ij = zw
	ik = zx
	goto k
gG:
	sX = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	Qt = m.G36
	if sX == Qt {
		Qu = *(*int32)(unsafe.Add(a, uint32(bs)+8))
		iU = Qu & 1
		goto aJ
	}
	Qv = m.G35
	if sX == Qv {
		Zw = *(*float64)(unsafe.Add(a, uint32(bs)+8))
		iU = base.F64_eq(Zw, float64(0))
		goto aJ
	}
	sY = 0
	Qw = m.Env.PyObject_RichCompare(m, bs, sW, int32(2))
	a = m.M
	sZ = Fn423(m, Qw)
	a = m.M
	if sY <= sZ {
		iU = sZ
		goto aJ
	}
	bL = 0
	zl = bs
	zm = 2170
	zn = bL
	zo = bL
	zp = bL
	zq = bL
	zr = bL
	zs = bL
	zt = bL
	zu = bL
	zv = sY
	zw = bL
	zx = bL
	goto cU
a5:
	yU = 0
	UG = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[6])))
	yV = Fn402(m, k, UH)
	a = m.M
	if yU <= yV {
		goto hD
	}
	jC = 2303
	jD = yU
	jE = l
	jF = n
	jG = k
	goto G
cV:
	ja = 0
	lj = c
	lk = d
	ll = f
	lm = g
	ln = h
	lo = yT
	lp = e
	lq = ja
	lr = ja
	ls = tB
	lt = ja
	lu = ja
	goto ab
cW:
	yS = 0
	Eo = yL
	Ep = yM
	Eq = yS
	Er = yS
	Es = yN
	Et = yO
	Eu = yP
	Ev = yQ
	Ew = yR
	goto cn
cX:
	hi = 0
	yL = 0
	yM = hi
	yN = hi
	yO = hi
	yP = hi
	yQ = hi
	yR = yK
	goto cW
cY:
	d3 = 0
	jP = c
	jQ = yB
	jR = d3
	jS = d3
	jT = d3
	jU = d3
	jV = d3
	jW = yC
	jX = yD
	jY = yE
	jZ = yF
	j0 = yG
	j1 = yH
	j2 = yI
	j3 = yJ
	j4 = d3
	goto C
J:
	i9 = 0
	yB = i5
	yC = i6
	yD = aw
	yE = i9
	yF = i9
	yG = i9
	yH = i9
	yI = i7
	yJ = i8
	goto cY
cZ:
	i5 = 2292
	i6 = yA
	i7 = mK
	i8 = 0
	goto J
c0:
	cc = 0
	lJ = cc
	lK = b
	lL = c
	lM = d
	lN = f
	lO = g
	lP = h
	lQ = yy
	lR = e
	lS = yz
	lT = cc
	lU = cc
	lV = cc
	lW = aw
	lX = cc
	lY = cc
	lZ = cc
	l3 = cc
	l4 = cc
	goto ad
a6:
	mK = 0
	by = Fn572(m, cS, aw, mK)
	a = m.M
	if by == mK {
		yA = cS
		goto cZ
	}
	wL = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < wL {
		goto c1
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = wM
	if wM != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
c1:
	S1 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	S2 = m.G17
	if S1 != S2 {
		goto hE
	}
	wN = *(*int32)(unsafe.Add(a, uint32(by)))
	if wN <= 1073741823 {
		goto hF
	}
	cv = by
a7:
	wR = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if wR == -1 {
		yA = cv
		goto cZ
	}
	wS = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < wS {
		goto c2
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = wT
	if wT != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
c2:
	cT = m.Env.PyLong_FromSsize_t(m, wR)
	a = m.M
	if cT != 0 {
		goto hG
	}
	yy = 2292
	yz = 0
	goto c0
c3:
	uh = g
	mt = ug
	ui = f
	uj = te
c4:
	switch mt {
	case 0:
		goto hH
	default:
	}
	t = ui
	j = uj
c5:
	Rx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Ry = m.G36
	Rz = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[4])))
	if Rx != Ry {
		goto hI
	}
	mu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mu&1 == 0 {
		goto hJ
	}
	ul = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ul {
		bt = j
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ul + 1
	bt = j
c6:
	RH = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[5])))
	if bt != us {
		goto hK
	}
	iY = 1
a8:
	uw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < uw {
		goto c7
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ux
	if ux != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
c7:
	if iY == 0 {
		goto hL
	}
	RM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	RN = m.G36
	RO = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[4])))
	if RM != RN {
		goto hM
	}
	mv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mv&1 == 0 {
		goto hN
	}
	uz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < uz {
		g5 = j
		goto hO
	}
	uA = uz + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = uA
	wB = j
	mI = uA
hP:
	if 1073741823 < mI {
		goto c8
	}
	wC = mI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = wC
	if wC != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c8:
	g5 = wB
hO:
	wD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	SQ = m.G36
	SR = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[6])))
	if wD != SQ {
		goto hQ
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if mJ&1 == 0 {
		goto hR
	}
	wE = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < wE {
		g6 = dY
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = wE + 1
	g6 = dY
c9:
	wJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < wJ {
		t = g6
		j = g5
		goto c5
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = wK
	if wK != 0 {
		t = g6
		j = g5
		goto c5
	}
	uh = t
	mt = 0
	ui = g6
	uj = g5
	goto c4
da:
	ug = 1
	goto c3
db:
	QN = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[17])))
	QO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(QO)+72))
	if ti == 0 {
		goto hS
	}
	QP = m.T0[ti].(func(*base.Module, int32, int32) int32)(m, e, th)
	a = m.M
	aL = QP
hT:
	gT = 0
	if aL != 0 {
		goto hU
	}
	kh = d
	ki = 2197
	kj = gT
	goto w
dc:
	te = Fn572(m, g, d, 1)
	a = m.M
	if te != 0 {
		goto hV
	}
	kf = d
	kg = 2177
	goto x
a9:
	if mj == 0 {
		goto db
	}
	goto dc
hW:
	tb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s5 != 0 {
		goto hX
	}
	mi = tb
hY:
	tc = 10
	td = base.I32_div_s(mi, tc)
	QM = m.Env.PyLong_FromLong(m, td-base.B2i32(mi < td*tc))
	a = m.M
	il = QM
	goto z
gH:
	QG = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[6])))
	if c == s7 {
		goto dc
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QH = m.G36
	if s8 != QH {
		goto hZ
	}
	QI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if QI&-6 != 8 {
		goto db
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mj = base.B2i32(QJ == 1)
	goto a9
gI:
	QF = m.Env.PyNumber_InPlaceFloorDivide(m, d, s2)
	a = m.M
	il = QF
	goto z
gJ:
	s5 = mh & 2
	s6 = int32(uint32(mh) >> 3)
	if s6 == 1 {
		goto hW
	}
	if s6 != 2 {
		goto h0
	}
	Y3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	Y4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ON = Y3<<30 | Y4
	if s5 != 0 {
		goto h1
	}
	rN = ON
h2:
	OO = 10
	OP = base.I64_div_s(rN, OO)
	QA = m.Env.PyLong_FromLongLong(m, OP-base.I64_extend_i32_u(base.B2i32(rN < OP*OO)))
	a = m.M
	il = QA
	goto z
h0:
	QB = m.G36
	QC = *(*int32)(unsafe.Add(a, uint32(QB)+48))
	QD = *(*int32)(unsafe.Add(a, uint32(QC)+116))
	QE = m.T0[QD].(func(*base.Module, int32, int32) int32)(m, d, s2)
	a = m.M
	il = QE
	goto z
h1:
	rN = 0 - ON
	goto h2
hZ:
	QK = m.G35
	if s8 == QK {
		Zx = *(*float64)(unsafe.Add(a, uint32(c)+8))
		mj = base.F64_eq(Zx, float64(1))
		goto a9
	}
	s9 = 0
	QL = m.Env.PyObject_RichCompare(m, c, s7, int32(2))
	a = m.M
	ta = Fn423(m, QL)
	a = m.M
	if s9 <= ta {
		mj = ta
		goto a9
	}
	kh = d
	ki = 2176
	kj = s9
	goto w
hX:
	mi = 0 - tb
	goto hY
hV:
	tf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < tf {
		goto da
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = tg
	if tg != 0 {
		goto da
	}
	ug = 0
	goto c3
hS:
	QQ = m.Env.PyObject_GetAttr(m, e, th)
	a = m.M
	aL = QQ
	goto hT
hU:
	QR = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[6])))
	if aL != tj {
		goto h3
	}
	gU = 1
K:
	tn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < tn {
		goto dd
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = to
	if to != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
dd:
	if gU == 0 {
		goto h4
	}
	QX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QY = m.G36
	QZ = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[4])))
	if QX != QY {
		goto h5
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mk&1 == 0 {
		goto h6
	}
	tq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < tq {
		i = c
		goto aW
	}
	tr = tq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = tr
	oc = tr
	jH = c
	goto cl
h3:
	tk = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	QS = m.G36
	if tk != QS {
		goto h7
	}
	QT = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if QT&-6 != 8 {
		gU = 0
		goto K
	}
	QW = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	gU = base.B2i32(QW == 1)
	goto K
h7:
	QU = m.G35
	if tk == QU {
		Zy = *(*float64)(unsafe.Add(a, uint32(aL)+8))
		gU = base.F64_eq(Zy, float64(1))
		goto K
	}
	tl = 0
	QV = m.Env.PyObject_RichCompare(m, aL, tj, int32(2))
	a = m.M
	tm = Fn423(m, QV)
	a = m.M
	if tl <= tm {
		gU = tm
		goto K
	}
	aB = 0
	F = aL
	G = d
	H = f
	I = g
	J = 2197
	K = c
	L = e
	N = tl
	O = aB
	P = aB
	Q = aB
	R = aB
	S = aB
	T = aB
	U = aB
	V = aB
	W = aB
	X = aB
	Y = aB
	Z = aB
	aa = aB
	goto a
h8:
	uc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ts != 0 {
		goto h9
	}
	ud = uc
ia:
	ue = 10
	uf = base.I32_rem_s(ud, ue)
	Rw = m.Env.PyLong_FromLong(m, uf>>31&ue+uf)
	a = m.M
	eq = Rw
	goto F
h4:
	tu = 0
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[5])))
	tv = Fn595(m, f, Q7)
	a = m.M
	if tu <= tv {
		goto ib
	}
	Ex = 2286
	goto cm
h5:
	Q5 = m.Env.PyNumber_Remainder(m, c, tp)
	a = m.M
	eq = Q5
	goto F
h6:
	ts = mk & 2
	tt = int32(uint32(mk) >> 3)
	if tt == 1 {
		goto h8
	}
	if tt != 2 {
		goto ic
	}
	Y5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	Y6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	OQ = Y5<<30 | Y6
	if ts != 0 {
		goto id
	}
	OR = OQ
ie:
	OS = 10
	OT = base.I64_rem_s(OR, OS)
	Q0 = m.Env.PyLong_FromLongLong(m, OT>>63&OS+OT)
	a = m.M
	eq = Q0
	goto F
ic:
	Q1 = m.G36
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)+48))
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)+12))
	Q4 = m.T0[Q3].(func(*base.Module, int32, int32) int32)(m, c, tp)
	a = m.M
	eq = Q4
	goto F
id:
	OR = 0 - OQ
	goto ie
ib:
	if tv == 0 {
		goto ig
	}
	Q8 = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[4])))
	Ra = m.G5
	dS = m.Env.PyNumber_Power(m, Q9, f, Ra)
	a = m.M
	if dS != 0 {
		goto ih
	}
	Ex = 2287
	goto cm
ig:
	tB = 0
	tC = 2289
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[5])))
	tD = Fn599(m, g, Rd)
	a = m.M
	if tD < tB {
		yT = tC
		goto cV
	}
	if tD == 0 {
		goto de
	}
	tE = 0
	aD = Fn572(m, d, g, tE)
	a = m.M
	if aD != 0 {
		goto ii
	}
	gV = 0
	lv = b
	lw = c
	lx = d
	ly = f
	lz = g
	lA = h
	lB = tC
	lC = e
	lD = gV
	lE = tE
	lF = gV
	lG = gV
	lH = gV
	lI = gV
	goto ac
ih:
	tw = 0
	ml = Fn572(m, d, dS, tw)
	a = m.M
	if ml == 0 {
		aC = 0
		F = dS
		G = d
		H = f
		I = g
		J = 2287
		K = c
		L = e
		N = tw
		O = aC
		P = aC
		Q = aC
		R = aC
		S = aC
		T = aC
		U = aC
		V = aC
		W = aC
		X = aC
		Y = aC
		Z = aC
		aa = aC
		goto a
	}
	tx = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < tx {
		goto df
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ty
	if ty != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
df:
	tz = 0
	Rb = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[6])))
	tA = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < tA {
		l = ml
		n = tz
		k = iV
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(iV))) = tA + 1
	l = ml
	n = tz
	k = iV
	goto a5
ij:
	Rr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Rs = m.G36
	if Rr != Rs {
		goto ik
	}
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Rt&2 != 0 {
		goto il
	}
	ub = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ub {
		cS = d
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ub + 1
	cS = d
	goto a6
dg:
	pw = f
	px = g
	py = t9
	pz = ua
	pA = 0
	goto aM
de:
	tZ = 2291
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[18])))
	cr = Fn382(m, Ro)
	a = m.M
	if cr == 0 {
		yT = tZ
		goto cV
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	Rq = m.G43
	if Rp == Rq {
		goto im
	}
	gW = cr
	mr = 0
	t4 = bK
	t5 = -2147483647
in:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mr
	aw = Fn399(m, gW, t4, t5)
	a = m.M
	Fn368(m, mr)
	a = m.M
	t6 = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < t6 {
		goto dh
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = t7
	if t7 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
dh:
	t8 = 0
	if aw != 0 {
		goto ij
	}
	t9 = tZ
	ua = t8
	goto dg
ii:
	Re = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	Rf = m.G36
	if Re != Rf {
		goto io
	}
	Rg = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if Rg&2 != 0 {
		goto ip
	}
	tF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if tF <= 1073741823 {
		goto iq
	}
	aE = aD
ba:
	Rk = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	Rl = m.G17
	if Rk != Rl {
		goto ir
	}
	tI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if tI <= 1073741823 {
		goto is
	}
	cq = aE
bb:
	tM = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if tM != -1 {
		goto it
	}
	au = 0
	F = cq
	G = d
	H = f
	I = g
	J = 2289
	K = c
	L = e
	N = au
	O = au
	P = au
	Q = au
	R = au
	S = au
	T = au
	U = au
	V = au
	W = au
	X = au
	Y = au
	Z = au
	aa = au
	goto a
di:
	if 1073741823 < mn {
		aE = iW
		goto ba
	}
	tH = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = tH
	if tH != 0 {
		aE = iW
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aE = iW
	goto ba
dj:
	if mm != 0 {
		goto iu
	}
	at = 0
	F = aD
	G = d
	H = f
	I = g
	J = 2289
	K = c
	L = e
	N = at
	O = at
	P = at
	Q = at
	R = at
	S = at
	T = at
	U = at
	V = at
	W = at
	X = at
	Y = at
	Z = at
	aa = at
	goto a
io:
	Ri = m.Env.PyNumber_Absolute(m, aD)
	a = m.M
	mm = Ri
	goto dj
ip:
	Rh = Fn596(m, aD)
	a = m.M
	mm = Rh
	goto dj
iq:
	tG = tF + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = tG
	mn = tG
	iW = aD
	goto di
iu:
	Rj = *(*int32)(unsafe.Add(a, uint32(aD)))
	mn = Rj
	iW = mm
	goto di
dk:
	if 1073741823 < mo {
		cq = iX
		goto bb
	}
	tL = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = tL
	if tL != 0 {
		cq = iX
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	cq = iX
	goto bb
ir:
	tK = m.Env.PyObject_Str(m, aE)
	a = m.M
	if tK != 0 {
		goto iv
	}
	cP = 0
	yB = 2289
	yC = aE
	yD = cP
	yE = cP
	yF = cP
	yG = cP
	yH = cP
	yI = cP
	yJ = cP
	goto cY
is:
	tJ = tI + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = tJ
	iX = aE
	mo = tJ
	goto dk
iv:
	Rm = *(*int32)(unsafe.Add(a, uint32(aE)))
	iX = tK
	mo = Rm
	goto dk
it:
	tN = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tN {
		goto dl
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = tO
	if tO != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dl:
	cQ = m.Env.PyLong_FromSsize_t(m, tM)
	a = m.M
	if cQ == 0 {
		t9 = 2289
		ua = 0
		goto dg
	}
	tP = 2289
	dT = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if dT == 0 {
		av = 0
		F = cQ
		G = d
		H = f
		I = g
		J = tP
		K = c
		L = e
		N = av
		O = av
		P = av
		Q = av
		R = av
		S = av
		T = av
		U = av
		V = av
		W = av
		X = av
		Y = av
		Z = av
		aa = av
		goto a
	}
	tQ = 0
	tR = Fn598(m, cQ, dT)
	a = m.M
	if !(tQ <= tR) {
		aF = 0
		nv = cQ
		nw = g
		nx = tP
		ny = c
		nz = tQ
		nA = aF
		nB = aF
		nC = aF
		nD = aF
		nE = aF
		nF = aF
		nG = aF
		nH = aF
		nI = aF
		nJ = aF
		nK = aF
		nL = aF
		nM = aF
		nN = dT
		goto a4
	}
	tS = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < tS {
		goto dm
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = tT
	if tT != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dm:
	tU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < tU {
		goto dn
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = tV
	if tV != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
dn:
	if tR == 0 {
		goto de
	}
	tW = m.G5
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	if 1073741823 < tX {
		yK = tW
		goto cX
	}
	tY = m.G5
	*(*int32)(unsafe.Add(a, uint32(tY))) = tX + 1
	yK = tY
	goto cX
im:
	mp = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	t0 = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < t0 {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(mq))) = t0 + 1
iw:
	t1 = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < t1 {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(mp))) = t1 + 1
ix:
	t2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < t2 {
		goto do
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = t3
	if t3 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
do:
	gW = mp
	mr = mq
	t4 = b + 160
	t5 = 2
	goto in
dp:
	if ms != 0 {
		cS = ms
		goto a6
	}
	yy = 2292
	yz = t8
	goto c0
ik:
	Rv = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	ms = Rv
	goto dp
il:
	Ru = Fn596(m, d)
	a = m.M
	ms = Ru
	goto dp
h9:
	ud = 0 - uc
	goto ia
hH:
	m.Env.X_Py_Dealloc(m, uh)
	a = m.M
	mt = 1
	goto c4
L:
	if gX != 0 {
		bt = gX
		goto c6
	}
	pB = j
	pC = 2179
	goto aL
iy:
	uo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if um != 0 {
		goto iz
	}
	up = uo
iA:
	uq = 10
	ur = base.I32_rem_s(up, uq)
	RG = m.Env.PyLong_FromLong(m, ur>>31&uq+ur)
	a = m.M
	gX = RG
	goto L
hI:
	RF = m.Env.PyNumber_Remainder(m, j, uk)
	a = m.M
	gX = RF
	goto L
hJ:
	um = mu & 2
	un = int32(uint32(mu) >> 3)
	if un == 1 {
		goto iy
	}
	if un != 2 {
		goto iB
	}
	Y7 = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	Y8 = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	OU = Y7<<30 | Y8
	if um != 0 {
		goto iC
	}
	OV = OU
iD:
	OW = 10
	OX = base.I64_rem_s(OV, OW)
	RA = m.Env.PyLong_FromLongLong(m, OX>>63&OW+OX)
	a = m.M
	gX = RA
	goto L
iB:
	RB = m.G36
	RC = *(*int32)(unsafe.Add(a, uint32(RB)+48))
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+12))
	RE = m.T0[RD].(func(*base.Module, int32, int32) int32)(m, j, uk)
	a = m.M
	gX = RE
	goto L
iC:
	OV = 0 - OU
	goto iD
iz:
	up = 0 - uo
	goto iA
hK:
	ut = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	RI = m.G36
	if ut == RI {
		RJ = *(*int32)(unsafe.Add(a, uint32(bt)+8))
		iY = RJ & 1
		goto a8
	}
	RK = m.G35
	if ut == RK {
		Zz = *(*float64)(unsafe.Add(a, uint32(bt)+8))
		iY = base.F64_eq(Zz, float64(0))
		goto a8
	}
	uu = 0
	RL = m.Env.PyObject_RichCompare(m, bt, us, int32(2))
	a = m.M
	uv = Fn423(m, RL)
	a = m.M
	if uu <= uv {
		iY = uv
		goto a8
	}
	LQ = bt
	LR = 2179
	LS = uu
	goto bN
M:
	if g4 != 0 {
		goto iE
	}
	pB = j
	pC = 2180
	goto aL
dq:
	a5 = wk
	a6 = wl
	co = b
	a7 = c
	a8 = d
	a9 = t
	ba = j
	bb = h
	bc = e
	bd = wm
	be = wn
	bf = wo
	bg = wp
	bh = wq
	bi = wr
	bj = ws
	bk = wt
	bl = wu
	bm = wv
	bn = ww
	bo = wx
	bp = wy
	cp = wz
	bq = wA
	goto d
dr:
	ap = 0
	wk = 0
	wl = ap
	wm = ap
	wn = ap
	wo = ap
	wp = ap
	wq = ap
	wr = ap
	ws = ap
	wt = ap
	wu = ap
	wv = ap
	ww = ap
	wx = ap
	wy = ap
	wz = wj
	wA = ap
	goto dq
ds:
	MM = c
	MN = d
	MO = t
	MP = j
	MQ = h
	MR = wi
	MS = e
	MT = 0
	MU = cs
	goto fO
bc:
	pw = t
	px = j
	py = mH
	pz = gZ
	pA = ax
	goto aM
dt:
	u4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < u4 {
		goto du
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = u5
	if u5 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
du:
	if u3 == 0 {
		goto dv
	}
	Sh = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[19])))
	Si = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(Si)+72))
	if u7 == 0 {
		goto iF
	}
	Sj = m.T0[u7].(func(*base.Module, int32, int32) int32)(m, l1, u6)
	a = m.M
	bu = Sj
iG:
	if bu == 0 {
		mH = uX
		goto bc
	}
	Sl = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[5])))
	if bu != u8 {
		goto iH
	}
	i0 = 1
bd:
	vc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < vc {
		goto dw
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = vd
	if vd != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dw:
	if i0 == 0 {
		goto dv
	}
	Sq = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[20])))
	Sr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(Sr)+72))
	if vf == 0 {
		goto iI
	}
	Ss = m.T0[vf].(func(*base.Module, int32, int32) int32)(m, l0, ve)
	a = m.M
	ct = Ss
iJ:
	if ct != 0 {
		goto iK
	}
	mH = 2189
	goto bc
iL:
	u0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uB != 0 {
		goto iM
	}
	mx = u0
iN:
	u1 = 10
	u2 = base.I32_div_s(mx, u1)
	Sg = m.Env.PyLong_FromLong(m, u2-base.B2i32(mx < u2*u1))
	a = m.M
	g4 = Sg
	goto M
hL:
	mw = 0
	RV = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[5])))
	uD = Fn400(m, t, RW)
	a = m.M
	if mw <= uD {
		goto iO
	}
	pD = j
	pE = 2182
	pF = mw
	goto aK
hM:
	RU = m.Env.PyNumber_InPlaceFloorDivide(m, j, uy)
	a = m.M
	g4 = RU
	goto M
hN:
	uB = mv & 2
	uC = int32(uint32(mv) >> 3)
	if uC == 1 {
		goto iL
	}
	if uC != 2 {
		goto iP
	}
	Y9 = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	Za = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	OY = Y9<<30 | Za
	if uB != 0 {
		goto iQ
	}
	rO = OY
iR:
	OZ = 10
	O0 = base.I64_div_s(rO, OZ)
	RP = m.Env.PyLong_FromLongLong(m, O0-base.I64_extend_i32_u(base.B2i32(rO < O0*OZ)))
	a = m.M
	g4 = RP
	goto M
iP:
	RQ = m.G36
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+48))
	RS = *(*int32)(unsafe.Add(a, uint32(RR)+116))
	RT = m.T0[RS].(func(*base.Module, int32, int32) int32)(m, j, uy)
	a = m.M
	g4 = RT
	goto M
iQ:
	rO = 0 - OY
	goto iR
iO:
	if uD == 0 {
		goto iS
	}
	uE = m.G5
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	if 1073741823 < uF {
		wj = uE
		goto dr
	}
	uG = m.G5
	*(*int32)(unsafe.Add(a, uint32(uG))) = uF + 1
	wj = uG
	goto dr
iS:
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[4])))
	RZ = m.G5
	dU = m.Env.PyNumber_Power(m, RY, t, RZ)
	a = m.M
	if dU == 0 {
		pD = j
		pE = 2184
		pF = mw
		goto aK
	}
	uH = 0
	cs = Fn572(m, j, dU, uH)
	a = m.M
	if cs == 0 {
		LQ = dU
		LR = 2184
		LS = uH
		goto bN
	}
	uI = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < uI {
		goto dx
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = uJ
	if uJ != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
dx:
	R0 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[17])))
	R1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	uL = *(*int32)(unsafe.Add(a, uint32(R1)+72))
	if uL == 0 {
		goto iT
	}
	R2 = m.T0[uL].(func(*base.Module, int32, int32) int32)(m, e, uK)
	a = m.M
	aM = R2
iU:
	if aM != 0 {
		goto iV
	}
	wi = 2185
	goto ds
iT:
	R3 = m.Env.PyObject_GetAttr(m, e, uK)
	a = m.M
	aM = R3
	goto iU
iV:
	R4 = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[6])))
	if aM != uM {
		goto iW
	}
	gY = 1
N:
	uQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < uQ {
		goto dy
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = uR
	if uR != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
dy:
	if gY != 0 {
		goto iX
	}
	ax = cs
be:
	uU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < uU {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = uU + 1
iY:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gZ
	Sa = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1
	bM = m.Env.PyObject_VectorcallMethod(m, Sb, b+160, int32(-2147483647), gZ)
	a = m.M
	uV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < uV {
		goto dz
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = uW
	if uW != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
dz:
	uX = 2188
	if bM == 0 {
		mH = uX
		goto bc
	}
	Sc = m.G31
	if bM == Sc {
		goto dA
	}
	Sd = m.G30
	if bM == Sd {
		goto dA
	}
	Se = m.G5
	if bM != Se {
		goto iZ
	}
dA:
	Sf = m.G31
	u3 = base.B2i32(bM == Sf)
	goto dt
iW:
	uN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	R5 = m.G36
	if uN != R5 {
		goto i0
	}
	R6 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if R6&-6 != 8 {
		gY = 0
		goto N
	}
	R9 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gY = base.B2i32(R9 == 1)
	goto N
i0:
	R7 = m.G35
	if uN == R7 {
		ZA = *(*float64)(unsafe.Add(a, uint32(aM)+8))
		gY = base.F64_eq(ZA, float64(1))
		goto N
	}
	uO = 0
	R8 = m.Env.PyObject_RichCompare(m, aM, uM, int32(2))
	a = m.M
	uP = Fn423(m, R8)
	a = m.M
	if uO <= uP {
		gY = uP
		goto N
	}
	qV = aM
	qW = d
	qX = t
	qY = j
	qZ = 2185
	q0 = e
	q1 = uO
	q2 = cs
	goto aE
iX:
	iZ = m.Env.PyNumber_Negative(m, cs)
	a = m.M
	if iZ == 0 {
		wi = 2186
		goto ds
	}
	uS = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uS {
		ax = iZ
		goto be
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = uT
	if uT != 0 {
		ax = iZ
		goto be
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	ax = iZ
	goto be
iZ:
	uY = 0
	uZ = m.Env.PyObject_IsTrue(m, bM)
	a = m.M
	if uY <= uZ {
		u3 = uZ
		goto dt
	}
	ao = 0
	qu = b
	qv = c
	qw = bM
	qx = d
	qy = t
	qz = j
	qA = h
	qB = 2188
	qC = e
	qD = ao
	qE = ao
	qF = ao
	qG = ao
	qH = ao
	qI = ao
	qJ = ao
	qK = ao
	qL = ao
	qM = ao
	qN = ao
	qO = ao
	qP = ao
	qQ = uY
	qR = ao
	qS = ao
	qT = ax
	goto f2
iM:
	mx = 0 - u0
	goto iN
bf:
	k8 = c
	k9 = d
	la = t
	lb = j
	lc = h
	ld = 2193
	le = e
	lf = mG
	lg = bP
	lh = cu
	li = ax
	goto aa
dB:
	eL = b
	eM = c
	cO = vZ
	eN = d
	eO = t
	eP = j
	eQ = h
	eR = v0
	eS = e
	eT = v1
	eU = v2
	eV = v3
	eW = v4
	eX = v5
	eY = v6
	eZ = v7
	e0 = v8
	e1 = v9
	e2 = wa
	e3 = wb
	e4 = wc
	e5 = wd
	e6 = we
	e7 = wf
	e8 = wg
	e9 = wh
	fa = ax
	goto i
g:
	vC = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[0])))
	mA = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[13])))
	SD = *(*int32)(unsafe.Add(a, uint32(mA)+12))
	g1 = m.Env.X_PyDict_GetItem_KnownHash(m, SC, mA, SD)
	a = m.M
	if g1 == 0 {
		goto i1
	}
	vD = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < vD {
		bQ = g1
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = vD + 1
	bQ = g1
dC:
	vG = 0
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[14])))
	dV = m.Env.PyNumber_Multiply(m, SI, bP)
	a = m.M
	if dV != 0 {
		goto i2
	}
	mE = 0
	mF = vG
dD:
	aG = 0
	vZ = bQ
	v0 = 2193
	v1 = cu
	v2 = aG
	v3 = aG
	v4 = aG
	v5 = aG
	v6 = aG
	v7 = mE
	v8 = aG
	v9 = aG
	wa = aG
	wb = aG
	wc = aG
	wd = aG
	we = bP
	wf = mF
	wg = aG
	wh = aG
	goto dB
dv:
	vA = 0
	Sz = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[5])))
	vB = *(*int32)(unsafe.Add(a, uint32(mz)))
	if vB <= 1073741823 {
		goto i3
	}
	bP = mz
	cu = vA
	goto g
iF:
	Sk = m.Env.PyObject_GetAttr(m, l1, u6)
	a = m.M
	bu = Sk
	goto iG
dE:
	qV = vx
	qW = d
	qX = t
	qY = j
	qZ = vy
	q0 = e
	q1 = vz
	q2 = ax
	goto aE
iH:
	u9 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Sm = m.G36
	if u9 == Sm {
		Sn = *(*int32)(unsafe.Add(a, uint32(bu)+8))
		i0 = Sn & 1
		goto bd
	}
	So = m.G35
	if u9 == So {
		ZB = *(*float64)(unsafe.Add(a, uint32(bu)+8))
		i0 = base.F64_eq(ZB, float64(0))
		goto bd
	}
	va = 0
	Sp = m.Env.PyObject_RichCompare(m, bu, u8, int32(2))
	a = m.M
	vb = Fn423(m, Sp)
	a = m.M
	if va <= vb {
		i0 = vb
		goto bd
	}
	vx = bu
	vy = 2188
	vz = va
	goto dE
iI:
	St = m.Env.PyObject_GetAttr(m, l0, ve)
	a = m.M
	ct = St
	goto iJ
iK:
	Su = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Sv = m.G36
	if Su != Sv {
		goto i4
	}
	vg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < vg {
		cR = l1
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = vg + 1
	cR = l1
dF:
	cb = Fn667(m, ct, cR)
	a = m.M
	if cb != 0 {
		goto i5
	}
	aj = 0
	vZ = cR
	v0 = 2189
	v1 = aj
	v2 = aj
	v3 = aj
	v4 = aj
	v5 = aj
	v6 = aj
	v7 = aj
	v8 = aj
	v9 = aj
	wa = aj
	wb = aj
	wc = aj
	wd = aj
	we = aj
	wf = aj
	wg = ct
	wh = aj
	goto dB
i4:
	vh = m.Env.PyNumber_Long(m, l1)
	a = m.M
	if vh != 0 {
		cR = vh
		goto dF
	}
	vx = ct
	vy = 2189
	vz = 0
	goto dE
i5:
	vi = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < vi {
		goto dG
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = vj
	if vj != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
dG:
	vk = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < vk {
		goto dH
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = vl
	if vl != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dH:
	vm = 0
	Sw = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[6])))
	bN = Fn393(m, l2, Sx, 1, vm)
	a = m.M
	if bN == 0 {
		rl = c
		rm = d
		rn = t
		ro = j
		rp = h
		rq = 2190
		rr = e
		rs = vm
		rt = cb
		ru = ax
		goto bs
	}
	vn = 2190
	vo = 0
	bO = Fn394(m, ax, cb, vo)
	a = m.M
	if bO == 0 {
		bv = 0
		F = bN
		G = d
		H = t
		I = j
		J = vn
		K = c
		L = e
		N = ax
		O = cb
		P = bv
		Q = vo
		R = bv
		S = bv
		T = bv
		U = bv
		V = bv
		W = bv
		X = bv
		Y = bv
		Z = bv
		aa = bv
		goto a
	}
	vp = 0
	vq = Fn573(m, bN, bO)
	a = m.M
	if !(vp <= vq) {
		bw = 0
		pL = bN
		pM = bO
		pN = d
		pO = t
		pP = j
		pQ = vn
		pR = c
		pS = e
		pT = ax
		pU = cb
		pV = bw
		pW = vp
		pX = bw
		pY = bw
		pZ = bw
		p0 = bw
		p1 = bw
		p2 = bw
		p3 = bw
		p4 = bw
		p5 = bw
		p6 = bw
		goto bw
	}
	if vq == 0 {
		goto i6
	}
	vr = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < vr {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = vr + 1
i7:
	Sy = *(*int32)(unsafe.Add(a, uint32(bO)))
	my = Sy
	i1 = bN
i8:
	if 1073741823 < my {
		bx = i1
		goto bg
	}
	vu = my + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = vu
	if vu != 0 {
		bx = i1
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bx = i1
bg:
	vv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < vv {
		goto dI
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = vw
	if vw != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dI:
	g0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g0 {
		bP = bx
		cu = cb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = g0 + 1
	if g0 == 1073741823 {
		bP = bx
		cu = cb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = g0
	if g0 != 0 {
		bP = bx
		cu = cb
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	bP = bx
	cu = cb
	goto g
i6:
	vs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if !(vs <= 1073741823) {
		bx = bO
		goto bg
	}
	vt = vs + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = vt
	my = vt
	i1 = bO
	goto i8
i3:
	*(*int32)(unsafe.Add(a, uint32(mz))) = vB + 1
	SA = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[5])))
	bP = SB
	cu = vA
	goto g
i1:
	vE = m.Env.PyErr_Occurred(m)
	a = m.M
	if vE == 0 {
		goto i9
	}
	SE = m.G11
	SF = *(*int32)(unsafe.Add(a, uint32(SE)))
	SG = m.Env.PyErr_GivenExceptionMatches(m, vE, SF)
	a = m.M
	if SG == 0 {
		mG = gZ
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
i9:
	vF = Fn410(m, mA)
	a = m.M
	if vF == 0 {
		mG = gZ
		goto bf
	}
	bQ = vF
	goto dC
i2:
	SJ = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[22])))
	dW = m.Env.PyNumber_Add(m, SK, dV)
	a = m.M
	if dW == 0 {
		mE = dV
		mF = vG
		goto dD
	}
	vH = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < vH {
		goto dJ
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = vI
	if vI != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
dJ:
	vJ = 0
	g2 = Fn394(m, ax, bP, vJ)
	a = m.M
	if g2 == 0 {
		mE = vJ
		mF = dW
		goto dD
	}
	SL = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	SM = m.G43
	if SL == SM {
		goto ja
	}
	g3 = bQ
	dX = 0
	vO = l9
	vP = -2147483645
jb:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dW
	SN = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = SO
	vQ = Fn399(m, g3, vO, vP)
	a = m.M
	if dX == 0 {
		goto bh
	}
	vR = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < vR {
		goto bh
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = vS
	if vS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bh:
	vT = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < vT {
		goto dK
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = vU
	if vU != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
dK:
	vV = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < vV {
		goto dL
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = vW
	if vW != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
dL:
	vX = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < vX {
		goto dM
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = vY
	if vY != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
dM:
	mD = 0
	if vQ == mD {
		mG = mD
		goto bf
	}
	aN = 0
	wk = aN
	wl = aN
	wm = mD
	wn = aN
	wo = aN
	wp = aN
	wq = aN
	wr = aN
	ws = aN
	wt = aN
	wu = aN
	wv = bP
	ww = aN
	wx = aN
	wy = cu
	wz = vQ
	wA = ax
	goto dq
ja:
	mB = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	vK = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < vK {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(mC))) = vK + 1
jc:
	vL = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < vL {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(mB))) = vL + 1
jd:
	vM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < vM {
		goto dN
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = vN
	if vN != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dN:
	g3 = mB
	dX = mC
	vO = b + 160
	vP = 4
	goto jb
iE:
	SP = *(*int32)(unsafe.Add(a, uint32(j)))
	wB = g4
	mI = SP
	goto hP
p:
	if dZ != 0 {
		g6 = dZ
		goto c9
	}
	pB = g5
	pC = 2181
	goto aL
je:
	wH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if wF != 0 {
		goto jf
	}
	wI = wH
jg:
	S0 = m.Env.PyLong_FromLong(m, wI+1)
	a = m.M
	dZ = S0
	goto p
hQ:
	SX = m.G35
	if wD != SX {
		goto jh
	}
	ZC = *(*float64)(unsafe.Add(a, uint32(t)+8))
	SY = m.Env.PyFloat_FromDouble(m, base.F64_add(ZC, float64(1)))
	a = m.M
	dZ = SY
	goto p
hR:
	wF = mJ & 2
	wG = int32(uint32(mJ) >> 3)
	if wG == 1 {
		goto je
	}
	if wG != 2 {
		goto ji
	}
	Zb = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	Zc = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	O1 = Zb<<30 | Zc
	if wF != 0 {
		goto jj
	}
	O2 = O1
jk:
	SS = m.Env.PyLong_FromLongLong(m, O2+1)
	a = m.M
	dZ = SS
	goto p
ji:
	ST = m.G36
	SU = *(*int32)(unsafe.Add(a, uint32(ST)+48))
	SV = *(*int32)(unsafe.Add(a, uint32(SU)))
	SW = m.T0[SV].(func(*base.Module, int32, int32) int32)(m, t, dY)
	a = m.M
	dZ = SW
	goto p
jj:
	O2 = 0 - O1
	goto jk
jh:
	SZ = m.Env.PyNumber_InPlaceAdd(m, t, dY)
	a = m.M
	dZ = SZ
	goto p
jf:
	wI = 0 - wH
	goto jg
dO:
	if 1073741823 < mL {
		cv = i2
		goto a7
	}
	wQ = mL + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = wQ
	if wQ != 0 {
		cv = i2
		goto a7
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	cv = i2
	goto a7
hE:
	wP = m.Env.PyObject_Str(m, by)
	a = m.M
	if wP != 0 {
		goto jl
	}
	bR = 0
	oW = bR
	oX = c
	oY = g
	oZ = 2292
	o0 = bR
	o1 = bR
	o2 = bR
	o3 = bR
	o4 = bR
	o5 = bR
	o6 = aw
	o7 = by
	o8 = bR
	o9 = bR
	pa = bR
	goto aP
hF:
	wO = wN + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = wO
	mL = wO
	i2 = by
	goto dO
jl:
	S3 = *(*int32)(unsafe.Add(a, uint32(by)))
	mL = S3
	i2 = wP
	goto dO
hG:
	wU = 2292
	d0 = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if d0 == 0 {
		wV = 0
		i5 = wU
		i6 = cT
		i7 = wV
		i8 = wV
		goto J
	}
	wW = 0
	wX = Fn598(m, cT, d0)
	a = m.M
	if wX < wW {
		i5 = wU
		i6 = cT
		i7 = wW
		i8 = d0
		goto J
	}
	wY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < wY {
		goto dP
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = wZ
	if wZ != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dP:
	w0 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < w0 {
		goto dQ
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = w1
	if w1 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dQ:
	if wX == 0 {
		goto jm
	}
	w2 = m.G5
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	if 1073741823 < w3 {
		yx = w2
		goto jn
	}
	w4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(w4))) = w3 + 1
	yx = w4
jn:
	i4 = 0
	yL = 0
	yM = i4
	yN = aw
	yO = i4
	yP = i4
	yQ = i4
	yR = yx
	goto cW
jm:
	w5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w5 {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w5 + 1
jo:
	d1 = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if d1 == 0 {
		aq = 0
		fZ = aq
		f0 = b
		f1 = c
		f2 = d
		f3 = f
		f4 = g
		f5 = h
		f6 = 2294
		f7 = e
		f8 = aq
		f9 = aq
		ga = aq
		gb = aq
		gc = aq
		gd = aq
		ge = aw
		gf = aq
		gg = aq
		gh = aq
		gi = aq
		gj = aq
		gk = d
		gl = aq
		gm = aq
		gn = aq
		goto aD
	}
	S4 = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[4])))
	S6 = m.G5
	w6 = m.Env.PyNumber_Power(m, S5, d1, S6)
	a = m.M
	if w6 == 0 {
		i5 = 2294
		i6 = d1
		i7 = 0
		i8 = d
		goto J
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if w7 <= 1073741823 {
		goto jp
	}
jq:
	w9 = 1
jr:
	xa = w6
	mM = w9
	xb = d
	xc = d1
dR:
	switch mM {
	case 0:
		goto js
	default:
	}
	s = xa
	mN = xb
dS:
	p = mN
jt:
	S7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S8 = m.G36
	S9 = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[9])))
	if S7 != S8 {
		goto ju
	}
	xe = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if xe&1 == 0 {
		goto jv
	}
	xf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < xf {
		cw = p
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = xf + 1
	cw = p
dT:
	Ti = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Tj = m.G36
	Tk = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[9])))
	if Ti != Tj {
		goto jw
	}
	xi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if xi&1 == 0 {
		goto jx
	}
	xj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < xj {
		aO = s
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = xj + 1
	aO = s
dU:
	xl = 0
	xm = Fn392(m, cw, aO)
	a = m.M
	if xm < xl {
		yw = xl
		goto dV
	}
	if xm != 0 {
		goto jy
	}
	g9 = 0
O:
	xr = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < xr {
		goto dW
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = xs
	if xs != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
dW:
	xt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < xt {
		goto dX
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = xu
	if xu != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
dX:
	if g9 != 0 {
		goto jz
	}
	o = p
	q = s
bi:
	TH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	TI = m.G36
	TJ = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[8])))
	if TH != TI {
		goto jA
	}
	mP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if mP&1 == 0 {
		goto jB
	}
	xB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < xB {
		cx = o
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = xB + 1
	cx = o
dY:
	TR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	TS = m.G36
	TT = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[8])))
	if TR != TS {
		goto jC
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if mQ&1 == 0 {
		goto jD
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < xJ {
		aP = q
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = xJ + 1
	aP = q
dZ:
	xQ = 0
	xR = Fn392(m, cx, aP)
	a = m.M
	if xR < xQ {
		yl = xQ
		goto d0
	}
	if xR != 0 {
		goto jE
	}
	hc = 0
P:
	xW = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < xW {
		goto d1
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = xX
	if xX != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
d1:
	xY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < xY {
		goto d2
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = xZ
	if xZ != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
d2:
	if hc == 0 {
		l = o
		n = aw
		k = q
		goto a5
	}
	T7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T8 = m.G36
	T9 = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[8])))
	if T7 != T8 {
		goto jF
	}
	mR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if mR&1 == 0 {
		goto jG
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x1 {
		he = o
		goto jH
	}
	x2 = x1 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = x2
	x8 = o
	mT = x2
jI:
	if 1073741823 < mT {
		goto d3
	}
	x9 = mT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = x9
	if x9 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d3:
	he = x8
jH:
	Ui = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Uj = m.G36
	Uk = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[8])))
	if Ui != Uj {
		goto jJ
	}
	mU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if mU&1 == 0 {
		goto jK
	}
	yb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < yb {
		o = he
		goto bi
	}
	yc = yb + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = yc
	mW = q
	mX = yc
jL:
	if 1073741824 <= mX {
		goto d4
	}
	yi = mX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = yi
	if yi != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	o = he
	q = mW
	goto bi
jp:
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = w8
	if w8 != 0 {
		goto jq
	}
	w9 = 0
	goto jr
dV:
	bA = 0
	Fo = cw
	Fp = bA
	Fq = 2295
	Fr = yw
	Fs = bA
	Ft = bA
	Fu = bA
	Fv = bA
	Fw = bA
	Fx = p
	Fy = s
	Fz = aw
	FA = bA
	FB = bA
	FC = bA
	FD = bA
	FE = bA
	FF = aO
	goto ch
jM:
	cz = 0
	lJ = cz
	lK = b
	lL = c
	lM = d
	lN = f
	lO = g
	lP = h
	lQ = m5
	lR = e
	lS = cz
	lT = cz
	lU = m6
	lV = s
	lW = aw
	lX = cz
	lY = cz
	lZ = cz
	l3 = cz
	l4 = cz
	goto ad
js:
	m.Env.X_Py_Dealloc(m, xc)
	a = m.M
	mM = 1
	goto dR
bj:
	goto jM
jN:
	xa = i3
	mM = 0
	xb = d2
	xc = s
	goto dR
d5:
	if 1073741823 < m4 {
		s = i3
		mN = d2
		goto dS
	}
	yv = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = yv
	if yv != 0 {
		s = i3
		mN = d2
		goto dS
	}
	goto jN
Q:
	if hh != 0 {
		goto jO
	}
	m5 = 2297
	m6 = d2
	goto bj
jP:
	yt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if yr != 0 {
		goto jQ
	}
	m3 = yt
jR:
	yu = base.I32_div_s(m3, int32(2))
	UE = m.Env.PyLong_FromLong(m, yu-base.B2i32(m3 < yu<<1))
	a = m.M
	hh = UE
	goto Q
jS:
	UD = m.Env.PyNumber_InPlaceFloorDivide(m, s, yo)
	a = m.M
	hh = UD
	goto Q
jT:
	yr = m2 & 2
	ys = int32(uint32(m2) >> 3)
	if ys == 1 {
		goto jP
	}
	if ys != 2 {
		goto jU
	}
	Zp = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	Zq = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	Pj = Zp<<30 | Zq
	if yr != 0 {
		goto jV
	}
	rS = Pj
jW:
	Pk = base.I64_div_s(rS, int64(2))
	Uy = m.Env.PyLong_FromLongLong(m, Pk-base.I64_extend_i32_u(base.B2i32(rS < Pk<<1)))
	a = m.M
	hh = Uy
	goto Q
jX:
	yq = yp + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = yq
	i3 = s
	m4 = yq
	goto d5
R:
	if g7 != 0 {
		cw = g7
		goto dT
	}
	m5 = 2295
	m6 = p
	goto bj
jY:
	Tg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Th = m.Env.PyLong_FromLong(m, Tg&1)
	a = m.M
	g7 = Th
	goto R
ju:
	Tf = m.Env.PyNumber_Remainder(m, p, xd)
	a = m.M
	g7 = Tf
	goto R
jv:
	xg = int32(uint32(xe) >> 3)
	if xg == 1 {
		goto jY
	}
	if xg == 2 {
		Zd = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
		Ta = m.Env.PyLong_FromLongLong(m, Zd&1)
		a = m.M
		g7 = Ta
		goto R
	}
	Tb = m.G36
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+48))
	Td = *(*int32)(unsafe.Add(a, uint32(Tc)+12))
	Te = m.T0[Td].(func(*base.Module, int32, int32) int32)(m, p, xd)
	a = m.M
	g7 = Te
	goto R
S:
	if g8 != 0 {
		aO = g8
		goto dU
	}
	bz = 0
	F = cw
	G = d
	H = f
	I = g
	J = 2295
	K = c
	L = e
	N = bz
	O = bz
	P = bz
	Q = bz
	R = bz
	S = bz
	T = p
	U = s
	V = aw
	W = bz
	X = bz
	Y = bz
	Z = bz
	aa = bz
	goto a
jZ:
	Tr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Ts = m.Env.PyLong_FromLong(m, Tr&1)
	a = m.M
	g8 = Ts
	goto S
jw:
	Tq = m.Env.PyNumber_Remainder(m, s, xh)
	a = m.M
	g8 = Tq
	goto S
jx:
	xk = int32(uint32(xi) >> 3)
	if xk == 1 {
		goto jZ
	}
	if xk == 2 {
		Ze = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
		Tl = m.Env.PyLong_FromLongLong(m, Ze&1)
		a = m.M
		g8 = Tl
		goto S
	}
	Tm = m.G36
	Tn = *(*int32)(unsafe.Add(a, uint32(Tm)+48))
	To = *(*int32)(unsafe.Add(a, uint32(Tn)+12))
	Tp = m.T0[To].(func(*base.Module, int32, int32) int32)(m, s, xh)
	a = m.M
	g8 = Tp
	goto S
jy:
	Tt = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[5])))
	if aO == xn {
		g9 = 1
		goto O
	}
	xo = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Tu = m.G36
	if xo == Tu {
		Tv = *(*int32)(unsafe.Add(a, uint32(aO)+8))
		g9 = Tv & 1
		goto O
	}
	Tw = m.G35
	if xo == Tw {
		ZD = *(*float64)(unsafe.Add(a, uint32(aO)+8))
		g9 = base.F64_eq(ZD, float64(0))
		goto O
	}
	xp = 0
	Tx = m.Env.PyObject_RichCompare(m, aO, xn, int32(2))
	a = m.M
	xq = Fn423(m, Tx)
	a = m.M
	if xq < xp {
		yw = xp
		goto dV
	}
	g9 = xq
	goto O
d6:
	Uv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Uw = m.G36
	Ux = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[9])))
	if Uv != Uw {
		goto jS
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if m2&1 == 0 {
		goto jT
	}
	yp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < yp {
		p = d2
		goto jt
	}
	goto jX
d7:
	if 1073741823 < m1 {
		goto d8
	}
	yn = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = yn
	if yn != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d8:
	d2 = ym
	goto d6
T:
	if hg != 0 {
		goto j0
	}
	m5 = 2296
	m6 = p
	goto bj
d0:
	aQ = 0
	eK = aP
	kk = aQ
	kl = d
	km = f
	kn = g
	ko = 2298
	kp = c
	kq = e
	kr = yl
	ks = aQ
	kt = aQ
	ku = aQ
	kv = aQ
	kw = aQ
	kx = o
	ky = q
	kz = aw
	kA = aQ
	kB = aQ
	kC = aQ
	kD = aQ
	kE = aQ
	kF = cx
	kG = aQ
	goto aA
bk:
	jC = mZ
	jD = 0
	jE = m0
	jF = aw
	jG = q
	goto G
j1:
	yj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if xy != 0 {
		goto j2
	}
	mY = yj
j3:
	yk = base.I32_div_s(mY, int32(2))
	Ut = m.Env.PyLong_FromLong(m, yk-base.B2i32(mY < yk<<1))
	a = m.M
	hg = Ut
	goto T
jz:
	Ty = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Tz = m.G36
	TA = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[9])))
	if Ty != Tz {
		goto j4
	}
	mO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mO&1 == 0 {
		goto j5
	}
	xw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < xw {
		d2 = p
		goto d6
	}
	xx = xw + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = xx
	ym = p
	m1 = xx
	goto d7
j4:
	TG = m.Env.PyNumber_InPlaceFloorDivide(m, p, xv)
	a = m.M
	hg = TG
	goto T
j5:
	xy = mO & 2
	xz = int32(uint32(mO) >> 3)
	if xz == 1 {
		goto j1
	}
	if xz != 2 {
		goto j6
	}
	Zf = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	Zg = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	O3 = Zf<<30 | Zg
	if xy != 0 {
		goto j7
	}
	rP = O3
j8:
	O4 = base.I64_div_s(rP, int64(2))
	TB = m.Env.PyLong_FromLongLong(m, O4-base.I64_extend_i32_u(base.B2i32(rP < O4<<1)))
	a = m.M
	hg = TB
	goto T
j6:
	TC = m.G36
	TD = *(*int32)(unsafe.Add(a, uint32(TC)+48))
	TE = *(*int32)(unsafe.Add(a, uint32(TD)+116))
	TF = m.T0[TE].(func(*base.Module, int32, int32) int32)(m, p, xv)
	a = m.M
	hg = TF
	goto T
j7:
	rP = 0 - O3
	goto j8
U:
	if ha != 0 {
		cx = ha
		goto dY
	}
	mZ = 2298
	m0 = o
	goto bk
j9:
	xE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if xC != 0 {
		goto ka
	}
	xF = xE
kb:
	xG = 5
	xH = base.I32_rem_s(xF, xG)
	TQ = m.Env.PyLong_FromLong(m, xH>>31&xG+xH)
	a = m.M
	ha = TQ
	goto U
jA:
	TP = m.Env.PyNumber_Remainder(m, o, xA)
	a = m.M
	ha = TP
	goto U
jB:
	xC = mP & 2
	xD = int32(uint32(mP) >> 3)
	if xD == 1 {
		goto j9
	}
	if xD != 2 {
		goto kc
	}
	Zh = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	Zi = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	O5 = Zh<<30 | Zi
	if xC != 0 {
		goto kd
	}
	O6 = O5
ke:
	O7 = 5
	O8 = base.I64_rem_s(O6, O7)
	TK = m.Env.PyLong_FromLongLong(m, O8>>63&O7+O8)
	a = m.M
	ha = TK
	goto U
kc:
	TL = m.G36
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+48))
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+12))
	TO = m.T0[TN].(func(*base.Module, int32, int32) int32)(m, o, xA)
	a = m.M
	ha = TO
	goto U
kd:
	O6 = 0 - O5
	goto ke
ka:
	xF = 0 - xE
	goto kb
V:
	if hb != 0 {
		aP = hb
		goto dZ
	}
	cy = 0
	oW = cy
	oX = c
	oY = g
	oZ = 2298
	o0 = cy
	o1 = cy
	o2 = cy
	o3 = cy
	o4 = cy
	o5 = o
	o6 = aw
	o7 = cx
	o8 = cy
	o9 = q
	pa = cy
	goto aP
kf:
	xM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if xK != 0 {
		goto kg
	}
	xN = xM
kh:
	xO = 5
	xP = base.I32_rem_s(xN, xO)
	T1 = m.Env.PyLong_FromLong(m, xP>>31&xO+xP)
	a = m.M
	hb = T1
	goto V
jC:
	TZ = m.Env.PyNumber_Remainder(m, q, xI)
	a = m.M
	hb = TZ
	goto V
jD:
	xK = mQ & 2
	xL = int32(uint32(mQ) >> 3)
	if xL == 1 {
		goto kf
	}
	if xL != 2 {
		goto ki
	}
	Zj = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	Zk = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	O9 = Zj<<30 | Zk
	if xK != 0 {
		goto kj
	}
	Pa = O9
kk:
	Pb = 5
	Pc = base.I64_rem_s(Pa, Pb)
	TU = m.Env.PyLong_FromLongLong(m, Pc>>63&Pb+Pc)
	a = m.M
	hb = TU
	goto V
ki:
	TV = m.G36
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+48))
	TX = *(*int32)(unsafe.Add(a, uint32(TW)+12))
	TY = m.T0[TX].(func(*base.Module, int32, int32) int32)(m, q, xI)
	a = m.M
	hb = TY
	goto V
kj:
	Pa = 0 - O9
	goto kk
kg:
	xN = 0 - xM
	goto kh
jE:
	T2 = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[5])))
	if aP == xS {
		hc = 1
		goto P
	}
	xT = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	T3 = m.G36
	if xT == T3 {
		T4 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
		hc = T4 & 1
		goto P
	}
	T5 = m.G35
	if xT == T5 {
		ZE = *(*float64)(unsafe.Add(a, uint32(aP)+8))
		hc = base.F64_eq(ZE, float64(0))
		goto P
	}
	xU = 0
	T6 = m.Env.PyObject_RichCompare(m, aP, xS, int32(2))
	a = m.M
	xV = Fn423(m, T6)
	a = m.M
	if xV < xU {
		yl = xU
		goto d0
	}
	hc = xV
	goto P
W:
	if hd != 0 {
		goto kl
	}
	mZ = 2299
	m0 = o
	goto bk
km:
	x5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if x3 != 0 {
		goto kn
	}
	mS = x5
ko:
	x6 = 5
	x7 = base.I32_div_s(mS, x6)
	Ug = m.Env.PyLong_FromLong(m, x7-base.B2i32(mS < x7*x6))
	a = m.M
	hd = Ug
	goto W
jF:
	Uf = m.Env.PyNumber_InPlaceFloorDivide(m, o, x0)
	a = m.M
	hd = Uf
	goto W
jG:
	x3 = mR & 2
	x4 = int32(uint32(mR) >> 3)
	if x4 == 1 {
		goto km
	}
	if x4 != 2 {
		goto kp
	}
	Zl = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	Zm = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	Pd = Zl<<30 | Zm
	if x3 != 0 {
		goto kq
	}
	rQ = Pd
kr:
	Pe = 5
	Pf = base.I64_div_s(rQ, Pe)
	Ua = m.Env.PyLong_FromLongLong(m, Pf-base.I64_extend_i32_u(base.B2i32(rQ < Pf*Pe)))
	a = m.M
	hd = Ua
	goto W
kp:
	Ub = m.G36
	Uc = *(*int32)(unsafe.Add(a, uint32(Ub)+48))
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+116))
	Ue = m.T0[Ud].(func(*base.Module, int32, int32) int32)(m, o, x0)
	a = m.M
	hd = Ue
	goto W
kq:
	rQ = 0 - Pd
	goto kr
kn:
	mS = 0 - x5
	goto ko
kl:
	Uh = *(*int32)(unsafe.Add(a, uint32(o)))
	x8 = hd
	mT = Uh
	goto jI
X:
	if hf != 0 {
		goto ks
	}
	mZ = 2300
	m0 = he
	goto bk
kt:
	yf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if yd != 0 {
		goto ku
	}
	mV = yf
kv:
	yg = 5
	yh = base.I32_div_s(mV, yg)
	Ur = m.Env.PyLong_FromLong(m, yh-base.B2i32(mV < yh*yg))
	a = m.M
	hf = Ur
	goto X
jJ:
	Uq = m.Env.PyNumber_InPlaceFloorDivide(m, q, ya)
	a = m.M
	hf = Uq
	goto X
jK:
	yd = mU & 2
	ye = int32(uint32(mU) >> 3)
	if ye == 1 {
		goto kt
	}
	if ye != 2 {
		goto kw
	}
	Zn = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	Zo = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	Pg = Zn<<30 | Zo
	if yd != 0 {
		goto kx
	}
	rR = Pg
ky:
	Ph = 5
	Pi = base.I64_div_s(rR, Ph)
	Ul = m.Env.PyLong_FromLongLong(m, Pi-base.I64_extend_i32_u(base.B2i32(rR < Pi*Ph)))
	a = m.M
	hf = Ul
	goto X
kw:
	Um = m.G36
	Un = *(*int32)(unsafe.Add(a, uint32(Um)+48))
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)+116))
	Up = m.T0[Uo].(func(*base.Module, int32, int32) int32)(m, q, ya)
	a = m.M
	hf = Up
	goto X
kx:
	rR = 0 - Pg
	goto ky
ku:
	mV = 0 - yf
	goto kv
ks:
	Us = *(*int32)(unsafe.Add(a, uint32(q)))
	mW = hf
	mX = Us
	goto jL
d4:
	o = he
	q = mW
	goto bi
j2:
	mY = 0 - yj
	goto j3
j0:
	Uu = *(*int32)(unsafe.Add(a, uint32(p)))
	ym = hg
	m1 = Uu
	goto d7
jU:
	Uz = m.G36
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+48))
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+116))
	UC = m.T0[UB].(func(*base.Module, int32, int32) int32)(m, s, yo)
	a = m.M
	hh = UC
	goto Q
jV:
	rS = 0 - Pj
	goto jW
jQ:
	m3 = 0 - yt
	goto jR
jO:
	UF = *(*int32)(unsafe.Add(a, uint32(s)))
	i3 = hh
	m4 = UF
	goto d5
hD:
	yW = 0
	if yV == 0 {
		jb = 0
		aH = c
		aT = g
		ae = jb
		af = jb
		ag = jb
		ah = jb
		goto cP
	}
	if n == 0 {
		yX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = yX + 22629
		UI = m.G27
		UJ = *(*int32)(unsafe.Add(a, uint32(UI)))
		UK = m.Env.PyErr_Format(m, UJ, yX+10998, b)
		a = m.M
		cA = 0
		MW = cA
		MX = b
		MY = c
		MZ = d
		M0 = f
		M1 = g
		M2 = h
		M3 = 2305
		M4 = e
		M5 = cA
		M6 = cA
		M7 = l
		M8 = k
		M9 = cA
		Na = cA
		Nb = cA
		Nc = cA
		Nd = cA
		goto fP
	}
	m7 = 0
	yY = Fn646(m, n, k)
	a = m.M
	if !(m7 <= yY) {
		jC = 2305
		jD = m7
		jE = l
		jF = n
		jG = k
		goto G
	}
	if yY == 0 {
		goto kz
	}
	yZ = m.G5
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	if 1073741823 < y0 {
		En = yZ
		goto co
	}
	y1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(y1))) = y0 + 1
	En = y1
	goto co
kz:
	ak = m.Env.PyNumber_Divmod(m, g, k)
	a = m.M
	if ak == 0 {
		jC = 2308
		jD = m7
		jE = l
		jF = n
		jG = k
		goto G
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	UL = m.G21
	if y2 == UL {
		goto kA
	}
	UM = m.G20
	if y2 != UM {
		goto kB
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if y3 != 2 {
		hj = y3
		goto d9
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(y4)))
	y5 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < y5 {
		y6 = y4
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = y5 + 1
	UN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y6 = UN
kC:
	m8 = *(*int32)(unsafe.Add(a, uint32(y6)+4))
	y7 = *(*int32)(unsafe.Add(a, uint32(m8)))
	if y7 <= 1073741823 {
		ze = y7
		zf = jc
		nb = m8
		goto ea
	}
	hk = jc
	hl = m8
eb:
	zg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < zg {
		x = hk
		v = hl
		goto o
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = zh
	if zh == 0 {
		zA = hk
		zB = hl
		zC = ak
		goto cT
	}
	x = hk
	v = hl
	goto o
kD:
	zi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < zi {
		goto ec
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = zj
	if zj != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ec:
	UV = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(UV)+112))
	cU = m.T0[nc].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	if cU != 0 {
		goto kE
	}
	Ei = 0
	goto cp
ed:
	oa = 2308
	ob = 0
	goto aX
kB:
	aR = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	if aR != 0 {
		goto kD
	}
	goto ed
ea:
	*(*int32)(unsafe.Add(a, uint32(nb))) = ze + 1
	hk = zf
	hl = nb
	goto eb
kF:
	jd = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	zc = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < zc {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = zc + 1
kG:
	na = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	zd = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741824 <= zd {
		hk = jd
		hl = na
		goto eb
	}
	ze = zd
	zf = jd
	nb = na
	goto ea
d9:
	if hj < 3 {
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	UO = m.G1
	UP = m.G25
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)))
	UR = m.Env.PyErr_Format(m, UQ, UO+122481, b+64)
	a = m.M
	goto ed
kA:
	y8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if y8 == 2 {
		goto kF
	}
	hj = y8
	goto d9
kH:
	m9 = 0
	y9 = 2308
	if hj < m9 {
		oa = y9
		ob = m9
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hj
	za = m.G1
	if hj == 1 {
		goto kI
	}
	zb = 30144
kJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = za + zb
	US = m.G25
	UT = *(*int32)(unsafe.Add(a, uint32(US)))
	UU = m.Env.PyErr_Format(m, UT, za+59132, b+80)
	a = m.M
	oa = y9
	ob = m9
	goto aX
kI:
	zb = 122975
	goto kJ
kE:
	hm = m.T0[nc].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	if hm == 0 {
		Ei = 1
		goto cp
	}
	zk = 0
	UW = m.T0[nc].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	UX = Fn556(m, UW)
	a = m.M
	if zk <= UX {
		goto hC
	}
	hn = 0
	zl = aR
	zm = 2308
	zn = l
	zo = hm
	zp = n
	zq = hn
	zr = hn
	zs = hn
	zt = hn
	zu = hn
	zv = cU
	zw = zk
	zx = k
	goto cU
kK:
	U2 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	U3 = m.G43
	if U2 == U3 {
		goto kL
	}
	ho = cB
	zQ = -2147483647
	nf = 0
	zR = bK
kM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nf
	d4 = Fn399(m, ho, zR, zQ)
	a = m.M
	Fn368(m, nf)
	a = m.M
	zS = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < zS {
		goto ee
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = zT
	if zT != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
ee:
	if d4 != 0 {
		goto kN
	}
	hp = 0
	D2 = zK
	D3 = hp
	D4 = hp
	D5 = hp
	D6 = hp
	D7 = hp
	goto ct
hA:
	if zG == 0 {
		goto kO
	}
	zH = m.G5
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	if 1073741823 < zI {
		D8 = zH
		goto cs
	}
	zJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(zJ))) = zI + 1
	D8 = zJ
	goto cs
kO:
	zK = 2313
	U0 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[18])))
	cB = Fn382(m, U1)
	a = m.M
	if cB != 0 {
		goto kK
	}
	zL = zK
	goto hB
kL:
	nd = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	zM = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < zM {
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(ne))) = zM + 1
kP:
	zN = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < zN {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(nd))) = zN + 1
kQ:
	zO = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < zO {
		goto ef
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = zP
	if zP != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ef:
	ho = nd
	zQ = 2
	nf = ne
	zR = b + 160
	goto kM
kN:
	d5 = m.Env.PyNumber_Negative(m, d4)
	a = m.M
	if d5 == 0 {
		bS = 0
		F = d4
		G = d
		H = f
		I = x
		J = 2313
		K = c
		L = e
		N = bS
		O = bS
		P = bS
		Q = bS
		R = bS
		S = bS
		T = l
		U = k
		V = n
		W = v
		X = bS
		Y = bS
		Z = bS
		aa = bS
		goto a
	}
	zU = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < zU {
		goto eg
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = zV
	if zV != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
eg:
	d6 = m.Env.PyNumber_FloorDivide(m, d5, k)
	a = m.M
	if d6 == 0 {
		D1 = d5
		goto cu
	}
	zW = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < zW {
		goto eh
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = zX
	if zX != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
eh:
	d7 = m.Env.PyNumber_Negative(m, d6)
	a = m.M
	if d7 == 0 {
		bT = 0
		F = d6
		G = d
		H = f
		I = x
		J = 2313
		K = c
		L = e
		N = bT
		O = bT
		P = bT
		Q = bT
		R = bT
		S = bT
		T = l
		U = k
		V = n
		W = v
		X = bT
		Y = bT
		Z = bT
		aa = bT
		goto a
	}
	zY = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < zY {
		goto ei
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = zZ
	if zZ != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
ei:
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[6])))
	ng = m.Env.PyNumber_Lshift(m, U5, d7)
	a = m.M
	if ng == 0 {
		D1 = d7
		goto cu
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < z0 {
		goto ej
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = z1
	if z1 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
ej:
	z2 = 0
	U6 = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[6])))
	z3 = Fn393(m, k, U7, 1, z2)
	a = m.M
	if z3 == 0 {
		cV = 0
		Ny = cV
		Nz = b
		NA = c
		NB = d
		NC = f
		ND = x
		NE = h
		NF = 2315
		NG = e
		NH = cV
		NI = cV
		NJ = ng
		NK = l
		NL = k
		NM = n
		NN = v
		NO = cV
		NP = cV
		NQ = z2
		NR = cV
		NS = cV
		goto fR
	}
	nh = 0
	d8 = z3
	y = ng
	cW = nh
	cX = nh
kR:
	U8 = m.G5
	d9 = m.Env.PyNumber_Power(m, y, d8, U8)
	a = m.M
	if d9 != 0 {
		goto kS
	}
	ea = 0
	F = d8
	G = d
	H = f
	I = x
	J = 2315
	K = c
	L = e
	N = nh
	O = ea
	P = ea
	Q = ea
	R = ea
	S = ea
	T = l
	U = k
	V = n
	W = v
	X = y
	Y = cW
	Z = cX
	aa = ea
	goto a
kT:
	AL = 0
	AM = 2320
	AN = Fn392(m, y, am)
	a = m.M
	if AN < AL {
		jy = AM
		jz = AL
		goto H
	}
	if AN == 0 {
		goto kU
	}
	no = 0
	Vq = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[5])))
	AO = Fn546(m, ay, Vr, no)
	a = m.M
	if AO < no {
		jy = AM
		jz = no
		goto H
	}
	if AO != 0 {
		goto kV
	}
kU:
	AP = 0
	AQ = m.G5
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	if 1073741823 < AR {
		jq = AP
		jr = c
		js = x
		jt = v
		ju = y
		jv = am
		jw = ay
		jx = AQ
		goto I
	}
	AS = m.G5
	*(*int32)(unsafe.Add(a, uint32(AS))) = AR + 1
	jq = AP
	jr = c
	js = x
	jt = v
	ju = y
	jv = am
	jw = ay
	jx = AS
	goto I
kW:
	cC = 0
	gp = cC
	gq = cC
	gr = b
	gs = c
	gt = d
	gu = f
	gv = x
	gw = h
	gx = 2315
	gy = e
	gz = cC
	gA = cC
	gB = nn
	gC = l
	gD = k
	gE = n
	gF = v
	gG = cC
	gH = am
	gI = cC
	gJ = AJ
	gK = ay
	gL = cC
	gM = cC
	goto h
kS:
	z4 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < z4 {
		goto ek
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = z5
	if z5 != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ek:
	al = m.Env.PyNumber_Divmod(m, c, d9)
	a = m.M
	if al == 0 {
		cd = 0
		fZ = cd
		f0 = b
		f1 = c
		f2 = d
		f3 = f
		f4 = x
		f5 = h
		f6 = 2315
		f7 = e
		f8 = cd
		f9 = cd
		ga = cd
		gb = cd
		gc = cd
		gd = l
		ge = n
		gf = v
		gg = y
		gh = cW
		gi = cX
		gj = cd
		gk = d9
		gl = cd
		gm = k
		gn = cd
		goto aD
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < z6 {
		goto el
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = z7
	if z7 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
el:
	z8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	U9 = m.G21
	if z8 == U9 {
		goto kX
	}
	Va = m.G20
	if z8 != Va {
		goto kY
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if z9 != 2 {
		hq = z9
		goto em
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(al)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(Aa)))
	Ab = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < Ab {
		Ac = Aa
		goto kZ
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = Ab + 1
	Vb = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Ac = Vb
kZ:
	ni = *(*int32)(unsafe.Add(a, uint32(Ac)+4))
	Ad = *(*int32)(unsafe.Add(a, uint32(ni)))
	if Ad <= 1073741823 {
		Ak = Ad
		Al = jg
		nl = ni
		goto en
	}
	hr = jg
	hs = ni
eo:
	Am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Am {
		am = hr
		ay = hs
		goto Y
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = An
	if An == 0 {
		At = al
		Au = hr
		Av = hs
		goto ep
	}
	am = hr
	ay = hs
Y:
	Fn368(m, cW)
	a = m.M
	Fn368(m, cX)
	a = m.M
	Aw = 0
	Ax = Fn646(m, y, am)
	a = m.M
	if Aw <= Ax {
		goto k0
	}
	jy = 2316
	jz = Aw
	goto H
ep:
	m.Env.X_Py_Dealloc(m, At)
	a = m.M
	am = Au
	ay = Av
	goto Y
k1:
	Ao = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Ao {
		goto eq
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Ap
	if Ap != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
eq:
	Vj = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(Vj)+112))
	cY = m.T0[nm].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	if cY != 0 {
		goto k2
	}
	DW = 0
	goto cv
er:
	n7 = 2315
	n8 = 0
	goto aY
kY:
	aS = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if aS != 0 {
		goto k1
	}
	goto er
en:
	*(*int32)(unsafe.Add(a, uint32(nl))) = Ak + 1
	hr = Al
	hs = nl
	goto eo
k3:
	jh = *(*int32)(unsafe.Add(a, uint32(al)+16))
	Ai = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < Ai {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = Ai + 1
k4:
	nk = *(*int32)(unsafe.Add(a, uint32(al)+20))
	Aj = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741824 <= Aj {
		hr = jh
		hs = nk
		goto eo
	}
	Ak = Aj
	Al = jh
	nl = nk
	goto en
em:
	if hq < 3 {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	Vc = m.G1
	Vd = m.G25
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)))
	Vf = m.Env.PyErr_Format(m, Ve, Vc+122481, b+16)
	a = m.M
	goto er
kX:
	Ae = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if Ae == 2 {
		goto k3
	}
	hq = Ae
	goto em
k5:
	nj = 0
	Af = 2315
	if hq < nj {
		n7 = Af
		n8 = nj
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hq
	Ag = m.G1
	if hq == 1 {
		goto k6
	}
	Ah = 30144
k7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Ag + Ah
	Vg = m.G25
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)))
	Vi = m.Env.PyErr_Format(m, Vh, Ag+59132, b+32)
	a = m.M
	n7 = Af
	n8 = nj
	goto aY
k6:
	Ah = 122975
	goto k7
k2:
	ht = m.T0[nm].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	if ht == 0 {
		DW = 1
		goto cv
	}
	Aq = 0
	Vk = m.T0[nm].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	Vl = Fn556(m, Vk)
	a = m.M
	if !(Aq <= Vl) {
		DK = c
		DL = aS
		DM = x
		DN = 2315
		DO = ht
		DP = v
		DQ = y
		DR = cW
		DS = cX
		DT = 0
		DU = cY
		DV = Aq
		goto cx
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Ar {
		am = cY
		ay = ht
		goto Y
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = As
	if As != 0 {
		am = cY
		ay = ht
		goto Y
	}
	At = aS
	Au = cY
	Av = ht
	goto ep
k0:
	if Ax != 0 {
		goto kT
	}
	Ay = 0
	Vm = m.G1
	Vn = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[6])))
	eb = Fn393(m, k, Vn, 1, Ay)
	a = m.M
	if eb == 0 {
		jy = 2319
		jz = Ay
		goto H
	}
	Az = 0
	ec = Fn572(m, y, eb, Az)
	a = m.M
	if ec == 0 {
		ed = 0
		F = eb
		G = d
		H = f
		I = x
		J = 2319
		K = c
		L = e
		N = ed
		O = Az
		P = ed
		Q = ed
		R = ed
		S = ed
		T = l
		U = k
		V = n
		W = v
		X = y
		Y = am
		Z = ay
		aa = ed
		goto a
	}
	AA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < AA {
		goto es
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = AB
	if AB != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
es:
	AC = 0
	ee = Fn590(m, ec, am, AC)
	a = m.M
	if ee == 0 {
		DB = c
		DC = x
		DD = 2319
		DE = ec
		DF = v
		DG = y
		DH = am
		DI = ay
		DJ = AC
		goto cy
	}
	AD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < AD {
		goto et
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = AE
	if AE != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
et:
	nn = m.Env.PyNumber_FloorDivide(m, ee, k)
	a = m.M
	if nn == 0 {
		cZ = 0
		F = ee
		G = d
		H = f
		I = x
		J = 2319
		K = c
		L = e
		N = cZ
		O = cZ
		P = cZ
		Q = cZ
		R = cZ
		S = cZ
		T = l
		U = k
		V = n
		W = v
		X = y
		Y = am
		Z = ay
		aa = cZ
		goto a
	}
	AF = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < AF {
		goto eu
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = AG
	if AG != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
eu:
	AH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < AH {
		goto ev
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = AI
	if AI != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ev:
	AJ = 0
	Vo = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[6])))
	AK = Fn393(m, k, Vp, 1, AJ)
	a = m.M
	if AK != 0 {
		d8 = AK
		y = nn
		cW = am
		cX = ay
		goto kR
	}
	goto kW
kV:
	AT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < AT {
		goto k8
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = AT + 1
k8:
	AU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < AU {
		goto ew
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = AV
	if AV != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ew:
	aH = y
	aT = x
	ae = v
	af = y
	ag = am
	ah = ay
	goto cP
cQ:
	VA = m.G5
	D = m.Env.PyNumber_Power(m, aH, l, VA)
	a = m.M
	if D != 0 {
		goto k9
	}
	n2 = 2331
	goto a0
hx:
	np = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	AY = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < AY {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(nq))) = AY + 1
la:
	AZ = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < AZ {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(np))) = AZ + 1
lb:
	A0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < A0 {
		goto ex
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = A1
	if A1 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ex:
	hu = np
	nr = nq
	A2 = 2
	A3 = b + 160
	goto hy
hz:
	A6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < A6 {
		goto ey
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = A7
	if A7 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ey:
	A8 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < A8 {
		goto ez
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = A9
	if A9 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ez:
	Ba = 0
	Bb = Fn559(m, l, eg)
	a = m.M
	if !(Ba <= Bb) {
		ns = 0
		DK = aH
		DL = eg
		DM = aT
		DN = 2329
		DO = ns
		DP = ae
		DQ = af
		DR = ag
		DS = ah
		DT = ns
		DU = Ba
		DV = ns
		goto cx
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < Bc {
		goto eA
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = Bd
	if Bd != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
eA:
	if Bb == 0 {
		goto cQ
	}
	Be = 0
	Bf = m.G5
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	if 1073741823 < Bg {
		jq = Be
		jr = aH
		js = aT
		jt = ae
		ju = af
		jv = ag
		jw = ah
		jx = Bf
		goto I
	}
	Bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(Bh))) = Bg + 1
	jq = Be
	jr = aH
	js = aT
	jt = ae
	ju = af
	jv = ag
	jw = ah
	jx = Bh
	goto I
k9:
	Bi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Bi {
		goto eB
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Bj
	if Bj != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
eB:
	az = Fn572(m, aT, l, 1)
	a = m.M
	if az == 0 {
		n3 = D
		n4 = aT
		n5 = 2332
		goto aZ
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Bk {
		goto eC
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Bl
	if Bl != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
eC:
	VB = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[7])))
	if VC == 0 {
		goto bl
	}
	ji = 0
	hv = 2336
	VD = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(VD)+uint32(_consts[6])))
	Bm = Fn402(m, D, VE)
	a = m.M
	if Bm < ji {
		bZ = hv
		b0 = ji
		goto c
	}
	if Bm != 0 {
		goto lc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0
	hw = m.Env.PyTuple_FromArray(m, b+160, int32(1))
	a = m.M
	if hw == 0 {
		bZ = hv
		b0 = ji
		goto c
	}
	jj = 0
	VF = m.G23
	VG = *(*int32)(unsafe.Add(a, uint32(VF)))
	Fn401(m, VG, hw, jj)
	a = m.M
	Bn = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < Bn {
		bZ = hv
		b0 = jj
		goto c
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = Bo
	if Bo != 0 {
		bZ = hv
		b0 = jj
		goto c
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
	bZ = hv
	b0 = jj
	goto c
bl:
	VP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	VQ = m.G17
	if VP != VQ {
		goto ld
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Bv {
		aA = D
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Bv + 1
	aA = D
eD:
	Bx = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if Bx == -1 {
		goto cE
	}
	ei = m.Env.PyLong_FromSsize_t(m, Bx)
	a = m.M
	if ei == 0 {
		goto cE
	}
	By = 0
	Bz = Fn675(m, ei, l2)
	a = m.M
	if By <= Bz {
		goto le
	}
	nY = ei
	nZ = 2339
	n0 = By
	goto a1
lc:
	VH = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[7])))
	if VI == 0 {
		goto bl
	}
	VJ = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[4])))
	eh = Fn566(m, D, VK, 10)
	a = m.M
	if eh == 0 {
		bZ = 2337
		b0 = ji
		goto c
	}
	Bp = 0
	VL = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[5])))
	Bq = Fn599(m, eh, VM)
	a = m.M
	if !(Bp <= Bq) {
		nt = 0
		CX = eh
		CY = 2337
		CZ = nt
		C0 = nt
		C1 = Bp
		C2 = nt
		goto cF
	}
	Br = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < Br {
		goto eE
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = Bs
	if Bs != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
eE:
	if Bq != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0
	jk = 2337
	hx = m.Env.PyTuple_FromArray(m, b+160, int32(1))
	a = m.M
	if hx == 0 {
		bZ = jk
		b0 = 0
		goto c
	}
	jl = 0
	VN = m.G23
	VO = *(*int32)(unsafe.Add(a, uint32(VN)))
	Fn401(m, VO, hx, jl)
	a = m.M
	Bt = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < Bt {
		bZ = jk
		b0 = jl
		goto c
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = Bu
	if Bu != 0 {
		bZ = jk
		b0 = jl
		goto c
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	bZ = jk
	b0 = jl
	goto c
ld:
	Bw = m.Env.PyObject_Str(m, D)
	a = m.M
	if Bw != 0 {
		aA = Bw
		goto eD
	}
	n3 = D
	n4 = az
	n5 = 2338
	goto aZ
le:
	BA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < BA {
		goto eF
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = BB
	if BB != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
eF:
	if Bz == 0 {
		goto lf
	}
	BC = m.G5
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	if 1073741823 < BD {
		CN = BC
		goto cH
	}
	BE = m.G5
	*(*int32)(unsafe.Add(a, uint32(BE))) = BD + 1
	CN = BE
	goto cH
lf:
	BF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < BF {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = BF + 1
lg:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1
	VR = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(VR)+uint32(_consts[21])))
	bU = m.Env.PyObject_VectorcallMethod(m, VS, b+160, int32(-2147483647), ej)
	a = m.M
	Fn368(m, l1)
	a = m.M
	BG = 2345
	if bU == ej {
		nV = BG
		nW = ej
		goto a2
	}
	VT = m.G31
	if bU == VT {
		goto eG
	}
	VU = m.G30
	if bU == VU {
		goto eG
	}
	VV = m.G5
	if bU != VV {
		goto lh
	}
eG:
	VW = m.G31
	BJ = base.B2i32(bU == VW)
li:
	BK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < BK {
		goto eH
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = BL
	if BL != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
eH:
	if BJ == 0 {
		goto cM
	}
	VX = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[19])))
	VY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	BN = *(*int32)(unsafe.Add(a, uint32(VY)+72))
	if BN == 0 {
		goto lj
	}
	VZ = m.T0[BN].(func(*base.Module, int32, int32) int32)(m, l1, BM)
	a = m.M
	c2 = VZ
lk:
	if c2 == 0 {
		nV = BG
		nW = ej
		goto a2
	}
	nu = 0
	V1 = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[5])))
	BO = Fn546(m, c2, V2, nu)
	a = m.M
	if nu <= BO {
		goto ll
	}
	nY = c2
	nZ = 2345
	n0 = nu
	goto a1
lh:
	BH = 0
	BI = m.Env.PyObject_IsTrue(m, bU)
	a = m.M
	if BH <= BI {
		BJ = BI
		goto li
	}
	hy = 0
	Hs = D
	Ht = bU
	Hu = az
	Hv = 2345
	Hw = BH
	Hx = hy
	Hy = hy
	Hz = hy
	HA = hy
	HB = l
	HC = n
	HD = ae
	HE = af
	HF = ag
	HG = ah
	HH = aA
	HI = k
	HJ = hy
	goto b8
lj:
	V0 = m.Env.PyObject_GetAttr(m, l1, BM)
	a = m.M
	c2 = V0
	goto lk
ll:
	BP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < BP {
		goto eI
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = BQ
	if BQ != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
eI:
	if BO == 0 {
		goto cM
	}
	V3 = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[20])))
	V4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	BS = *(*int32)(unsafe.Add(a, uint32(V4)+72))
	if BS == 0 {
		goto lm
	}
	V5 = m.T0[BS].(func(*base.Module, int32, int32) int32)(m, l0, BR)
	a = m.M
	cE = V5
ln:
	if cE != 0 {
		goto lo
	}
	nV = 2346
	nW = 0
	goto a2
lm:
	V6 = m.Env.PyObject_GetAttr(m, l0, BR)
	a = m.M
	cE = V6
	goto ln
lo:
	V7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V8 = m.G36
	if V7 != V8 {
		goto lp
	}
	BT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < BT {
		c3 = l1
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = BT + 1
	c3 = l1
eJ:
	bV = Fn667(m, cE, c3)
	a = m.M
	if bV != 0 {
		goto lq
	}
	ek = 0
	pL = c3
	pM = cE
	pN = d
	pO = f
	pP = az
	pQ = 2346
	pR = D
	pS = e
	pT = ek
	pU = ek
	pV = ek
	pW = ek
	pX = ek
	pY = ek
	pZ = l
	p0 = k
	p1 = n
	p2 = ae
	p3 = af
	p4 = ag
	p5 = ah
	p6 = aA
	goto bw
lp:
	BU = m.Env.PyNumber_Long(m, l1)
	a = m.M
	if BU != 0 {
		c3 = BU
		goto eJ
	}
	nY = cE
	nZ = 2346
	n0 = 0
	goto a1
lq:
	BV = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < BV {
		goto eK
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = BW
	if BW != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
eK:
	BX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < BX {
		goto eL
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = BY
	if BY != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
eL:
	BZ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if BZ == -1 {
		goto cN
	}
	el = m.Env.PyLong_FromSsize_t(m, BZ)
	a = m.M
	if el == 0 {
		goto cN
	}
	B0 = 0
	bW = Fn626(m, l2, el, B0)
	a = m.M
	if bW == 0 {
		hz = 0
		Ch = 2347
		Ci = bV
		Cj = hz
		Ck = hz
		Cl = hz
		Cm = hz
		Cn = el
		Co = B0
		Cp = hz
		goto cL
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < B1 {
		goto eM
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = B2
	if B2 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
eM:
	B3 = 2347
	B4 = 0
	bX = Fn394(m, az, bV, B4)
	a = m.M
	if bX == 0 {
		jm = 0
		F = bW
		G = d
		H = f
		I = az
		J = B3
		K = D
		L = e
		N = B4
		O = bV
		P = jm
		Q = jm
		R = jm
		S = jm
		T = l
		U = k
		V = n
		W = ae
		X = af
		Y = ag
		Z = ah
		aa = aA
		goto a
	}
	B5 = 0
	B6 = Fn573(m, bW, bX)
	a = m.M
	if B5 <= B6 {
		goto ht
	}
	jn = 0
	nv = bW
	nw = az
	nx = B3
	ny = D
	nz = B5
	nA = bV
	nB = jn
	nC = jn
	nD = jn
	nE = jn
	nF = l
	nG = k
	nH = n
	nI = ae
	nJ = af
	nK = ag
	nL = ah
	nM = aA
	nN = bX
	goto a4
hu:
	B9 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if !(B9 <= 1073741823) {
		bB = bX
		goto a3
	}
	Ca = B9 + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Ca
	nO = Ca
	jo = bX
	goto hw
hr:
	en = m.Env.PyNumber_Add(m, aA, em)
	a = m.M
	if en != 0 {
		goto hp
	}
	Cg = em
	goto hs
hq:
	Wh = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	Wi = m.G43
	if Wh == Wi {
		goto lr
	}
	nT = 0
	Cx = -2147483645
	hD = bY
	Cy = l9
ls:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hB
	Wj = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Wk
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	Cz = Fn399(m, hD, Cy, Cx)
	a = m.M
	Fn368(m, nT)
	a = m.M
	CA = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < CA {
		goto eN
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = CB
	if CB != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
eN:
	CC = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < CC {
		goto eO
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = CD
	if CD != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
eO:
	CE = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < CE {
		goto eP
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = CF
	if CF != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
eP:
	nU = 0
	if Cz == nU {
		CG = nU
		goto cJ
	}
	jp = 0
	CO = jp
	CP = jp
	CQ = jp
	CR = jp
	CS = bC
	CT = nU
	CU = ce
	CV = Cz
	goto cG
lr:
	nR = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	Ct = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < Ct {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(nS))) = Ct + 1
lt:
	Cu = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < Cu {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(nR))) = Cu + 1
lu:
	Cv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Cv {
		goto eQ
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Cw
	if Cw != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
eQ:
	nT = nS
	Cx = 4
	hD = nR
	Cy = b + 160
	goto ls
hn:
	D0 = 122975
	goto ho
hk:
	Em = 122975
	goto hl
hi:
	Wt = *(*int32)(unsafe.Add(a, uint32(eq)))
	oc = Wt
	jH = eq
	goto cl
hd:
	Wy = m.G35
	if EA == Wy {
		ZF = *(*float64)(unsafe.Add(a, uint32(i)+8))
		od = base.F64_eq(ZF, float64(2))
		goto ci
	}
	EB = 0
	Wz = m.Env.PyObject_RichCompare(m, i, Ez, int32(2))
	a = m.M
	EC = Fn423(m, Wz)
	a = m.M
	if EC < EB {
		HL = EB
		goto b7
	}
	od = EC
	goto ci
hf:
	WE = m.G35
	if EE == WE {
		ZG = *(*float64)(unsafe.Add(a, uint32(i)+8))
		oe = base.F64_eq(ZG, float64(4))
		goto cj
	}
	EF = 0
	WF = m.Env.PyObject_RichCompare(m, i, ED, int32(2))
	a = m.M
	EG = Fn423(m, WF)
	a = m.M
	if EG < EF {
		HL = EF
		goto b7
	}
	oe = EG
	goto cj
hh:
	if EO == 0 {
		goto ha
	}
	EP = 2248
	WM = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[18])))
	cH = Fn382(m, WN)
	a = m.M
	if cH == 0 {
		kd = EP
		ke = of
		goto A
	}
	WO = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	WP = m.G43
	if WO == WP {
		goto lv
	}
	EU = -2147483647
	hH = cH
	oi = 0
	EV = bK
lw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oi
	er = Fn399(m, hH, EV, EU)
	a = m.M
	Fn368(m, oi)
	a = m.M
	EW = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < EW {
		goto eR
	}
	EX = EW + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = EX
	if EX != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
eR:
	if er != 0 {
		goto lx
	}
	kd = EP
	ke = 0
	goto A
lv:
	og = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	oh = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	EQ = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < EQ {
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(oh))) = EQ + 1
ly:
	ER = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < ER {
		goto lz
	}
	*(*int32)(unsafe.Add(a, uint32(og))) = ER + 1
lz:
	ES = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ES {
		goto eS
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ET
	if ET != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
eS:
	EU = 2
	hH = og
	oi = oh
	EV = b + 160
	goto lw
lx:
	WQ = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[23])))
	es = Fn700(m, er, WR, 28)
	a = m.M
	if es == 0 {
		ps = er
		pt = 2248
		pu = 0
		goto aN
	}
	EY = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < EY {
		goto eT
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = EZ
	if EZ != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
eT:
	E0 = 0
	WS = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[24])))
	b2 = Fn567(m, es, WT, 65, E0)
	a = m.M
	if b2 == 0 {
		bE = 0
		jP = c
		jQ = 2248
		jR = i
		jS = bE
		jT = bE
		jU = bE
		jV = bE
		jW = es
		jX = bE
		jY = bE
		jZ = bE
		j0 = bE
		j1 = bE
		j2 = bE
		j3 = E0
		j4 = bE
		goto C
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < E1 {
		goto eU
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = E2
	if E2 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
eU:
	WU = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[8])))
	WW = m.G5
	et = m.Env.PyNumber_Power(m, WV, b2, WW)
	a = m.M
	if et == 0 {
		oj = 0
		lj = c
		lk = d
		ll = f
		lm = g
		ln = h
		lo = 2249
		lp = e
		lq = i
		lr = oj
		ls = b2
		lt = oj
		lu = oj
		goto ab
	}
	an = m.Env.PyNumber_Divmod(m, et, c)
	a = m.M
	if an == 0 {
		aI = 0
		h2 = c
		h3 = et
		h4 = 2249
		h5 = i
		h6 = b2
		h7 = aI
		h8 = aI
		h9 = aI
		ia = aI
		ib = aI
		ic = aI
		id = aI
		ie = aI
		ig = aI
		ih = aI
		ii = aI
		ij = aI
		ik = aI
		goto k
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < E3 {
		goto eV
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = E4
	if E4 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
eV:
	E5 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	WX = m.G21
	if E5 == WX {
		goto lA
	}
	WY = m.G20
	if E5 != WY {
		goto lB
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if E6 != 2 {
		hI = E6
		goto eW
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(E7)))
	E8 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < E8 {
		E9 = E7
		goto lC
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = E8 + 1
	WZ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	E9 = WZ
lC:
	ok = *(*int32)(unsafe.Add(a, uint32(E9)+4))
	Fa = *(*int32)(unsafe.Add(a, uint32(ok)))
	if Fa <= 1073741823 {
		Fh = jI
		Fi = Fa
		on = ok
		goto eX
	}
	hJ = jI
	hK = ok
eY:
	Fj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < Fj {
		cI = hJ
		u = hK
		goto n
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = Fk
	if Fk == 0 {
		FI = hJ
		FJ = an
		FK = hK
		goto cg
	}
	cI = hJ
	u = hK
	goto n
lD:
	Fl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < Fl {
		goto eZ
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = Fm
	if Fm != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
eZ:
	W7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(W7)+112))
	c9 = m.T0[oo].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	if c9 != 0 {
		goto lE
	}
	Hn = 0
	goto b9
e0:
	oC = 2249
	oD = 0
	goto aV
lB:
	aU = m.Env.PyObject_GetIter(m, an)
	a = m.M
	if aU != 0 {
		goto lD
	}
	goto e0
eX:
	*(*int32)(unsafe.Add(a, uint32(on))) = Fi + 1
	hJ = Fh
	hK = on
	goto eY
lF:
	jJ = *(*int32)(unsafe.Add(a, uint32(an)+16))
	Ff = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < Ff {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = Ff + 1
lG:
	om = *(*int32)(unsafe.Add(a, uint32(an)+20))
	Fg = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741824 <= Fg {
		hJ = jJ
		hK = om
		goto eY
	}
	Fh = jJ
	Fi = Fg
	on = om
	goto eX
eW:
	if hI < 3 {
		goto lH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	W0 = m.G1
	W1 = m.G25
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)))
	W3 = m.Env.PyErr_Format(m, W2, W0+122481, b+112)
	a = m.M
	goto e0
lA:
	Fb = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if Fb == 2 {
		goto lF
	}
	hI = Fb
	goto eW
lH:
	ol = 0
	Fc = 2249
	if hI < ol {
		oC = Fc
		oD = ol
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hI
	Fd = m.G1
	if hI == 1 {
		goto lI
	}
	Fe = 30144
lJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Fd + Fe
	W4 = m.G25
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)))
	W6 = m.Env.PyErr_Format(m, W5, Fd+59132, b+128)
	a = m.M
	oC = Fc
	oD = ol
	goto aV
lI:
	Fe = 122975
	goto lJ
lE:
	hL = m.T0[oo].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	if hL == 0 {
		Hn = 1
		goto b9
	}
	Fn = 0
	W8 = m.T0[oo].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	W9 = Fn556(m, W8)
	a = m.M
	if Fn <= W9 {
		goto hc
	}
	bF = 0
	Fo = aU
	Fp = c9
	Fq = 2249
	Fr = Fn
	Fs = bF
	Ft = i
	Fu = b2
	Fv = bF
	Fw = bF
	Fx = bF
	Fy = bF
	Fz = bF
	FA = bF
	FB = bF
	FC = bF
	FD = bF
	FE = bF
	FF = hL
	goto ch
hb:
	FN = 0
	FO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if FN <= FO {
		FT = FO
		goto cd
	}
	FV = 2250
	FW = FN
	goto cc
e1:
	oB = 0
	dB = b
	dC = Hg
	dD = d
	dE = f
	dF = g
	dG = h
	dH = Hh
	dI = e
	dJ = i
	dK = oB
	dL = u
	dM = Hi
	dN = ar
	dO = oB
	dP = oB
	goto e
e2:
	Hg = ac
	Hh = He
	Hi = Hf
	goto e1
lK:
	Xo = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[4])))
	ev = Fn700(m, l2, Xp, 10)
	a = m.M
	if ev != 0 {
		goto lL
	}
	He = 2259
	Hf = 0
	goto e2
lM:
	ot = 0
	dB = b
	dC = hM
	dD = d
	dE = f
	dF = g
	dG = h
	dH = 2252
	dI = e
	dJ = i
	dK = ot
	dL = u
	dM = or
	dN = os
	dO = ot
	dP = ot
	goto e
g7:
	F1 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < F1 {
		goto e3
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = F2
	if F2 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
e3:
	if F0 == 0 {
		goto lK
	}
	or = 0
	Xi = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[8])))
	hM = Fn567(m, ac, Xj, 5, 1)
	a = m.M
	if hM == 0 {
		He = 2253
		Hf = or
		goto e2
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < F3 {
		goto e4
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = F4
	if F4 != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
e4:
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[6])))
	F5 = 1
	os = Fn393(m, ar, Xl, F5, F5)
	a = m.M
	if os == 0 {
		Hg = hM
		Hh = 2254
		Hi = or
		goto e1
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < F6 {
		goto e5
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = F7
	if F7 != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
e5:
	Xm = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[8])))
	F8 = Fn566(m, hM, Xn, 5)
	a = m.M
	if F8 != 0 {
		ac = hM
		eu = F8
		ar = os
		goto g6
	}
	goto lM
lL:
	F9 = 0
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[25])))
	E = Fn567(m, ev, Xr, 3, F9)
	a = m.M
	if E == 0 {
		Hj = 2259
		Hk = ev
		Hl = F9
		goto g8
	}
	Ga = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < Ga {
		goto e6
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = Gb
	if Gb != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
e6:
	Xs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Xt = m.G17
	if Xs != Xt {
		goto lN
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Gc {
		da = E
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Gc + 1
	da = E
e7:
	Ge = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if Ge != -1 {
		goto lO
	}
	Gj = 2260
	Gk = 0
	Gl = da
lP:
	Gm = 0
	Ke = ac
	Kf = g
	Kg = Gj
	Kh = Gk
	Ki = ar
	Kj = E
	Kk = u
	Kl = Gl
	Km = Gm
	Kn = Gm
	goto b3
e8:
	Hd = 0
	dB = b
	dC = ac
	dD = d
	dE = f
	dF = g
	dG = h
	dH = Hb
	dI = e
	dJ = i
	dK = E
	dL = u
	dM = Hc
	dN = ar
	dO = Hd
	dP = Hd
	goto e
e9:
	Hb = Ha
	Hc = 0
	goto e8
fa:
	Ha = 2260
	goto e9
lN:
	Gd = m.Env.PyObject_Str(m, E)
	a = m.M
	if Gd == 0 {
		goto fa
	}
	da = Gd
	goto e7
lQ:
	Gn = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < Gn {
		goto fb
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = Go
	if Go != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
fb:
	if Gi == 0 {
		goto lR
	}
	Gp = m.G5
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	if 1073741823 < Gq {
		G9 = Gp
		goto lS
	}
	Gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(Gr))) = Gq + 1
	G9 = Gr
lS:
	cL = 0
	Lu = 0
	Lv = cL
	Lw = ac
	Lx = ar
	Ly = E
	Lz = cL
	LA = cL
	LB = cL
	LC = cL
	LD = cL
	LE = u
	LF = cL
	LG = cL
	LH = G9
	goto bT
lO:
	Gf = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < Gf {
		goto fc
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Gg
	if Gg != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
fc:
	ew = m.Env.PyLong_FromSsize_t(m, Ge)
	a = m.M
	if ew == 0 {
		goto fa
	}
	Gh = 0
	Gi = Fn595(m, f, ew)
	a = m.M
	if Gh <= Gi {
		goto lQ
	}
	Gj = 2260
	Gk = Gh
	Gl = ew
	goto lP
lR:
	Xu = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[26])))
	cf = Fn382(m, Xv)
	a = m.M
	if cf == 0 {
		Ha = 2263
		goto e9
	}
	Gs = 0
	hN = Fn572(m, ar, d, Gs)
	a = m.M
	if hN == 0 {
		b3 = 0
		h2 = ac
		h3 = cf
		h4 = 2263
		h5 = i
		h6 = ar
		h7 = E
		h8 = u
		h9 = b3
		ia = b3
		ib = b3
		ic = b3
		id = b3
		ie = b3
		ig = b3
		ih = b3
		ii = Gs
		ij = b3
		ik = b3
		goto k
	}
	Xw = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	Xx = m.G43
	if Xw == Xx {
		goto lT
	}
	hO = cf
	Gx = -2147483646
	ow = 0
	Gy = bK
lU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ow
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hN
	aV = Fn399(m, hO, Gy, Gx)
	a = m.M
	Fn368(m, ow)
	a = m.M
	Gz = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < Gz {
		goto fd
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = GA
	if GA != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
fd:
	GB = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < GB {
		goto fe
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = GC
	if GC != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
fe:
	GD = 0
	if aV != 0 {
		goto lV
	}
	Hb = 2263
	Hc = GD
	goto e8
lT:
	ou = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	Gt = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < Gt {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(ov))) = Gt + 1
lW:
	Gu = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < Gu {
		goto lX
	}
	*(*int32)(unsafe.Add(a, uint32(ou))) = Gu + 1
lX:
	Gv = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < Gv {
		goto ff
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = Gw
	if Gw != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ff:
	hO = ou
	Gx = 3
	ow = ov
	Gy = b + 160
	goto lU
lV:
	GE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < GE {
		goto fg
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = GF
	if GF != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
fg:
	Xy = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[26])))
	cg = Fn382(m, Xz)
	a = m.M
	if cg != 0 {
		goto lY
	}
	G7 = 2264
	G8 = GD
lZ:
	KZ = ac
	K0 = g
	K1 = G7
	K2 = E
	K3 = u
	K4 = G8
	K5 = aV
	goto bZ
lY:
	GG = 0
	hP = Fn572(m, g, d, GG)
	a = m.M
	if hP == 0 {
		ch = 0
		F = cg
		G = d
		H = f
		I = g
		J = 2264
		K = ac
		L = e
		N = GG
		O = ch
		P = i
		Q = aV
		R = E
		S = u
		T = ch
		U = ch
		V = ch
		W = ch
		X = ch
		Y = ch
		Z = ch
		aa = ch
		goto a
	}
	XA = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	XB = m.G43
	if XA == XB {
		goto l0
	}
	hQ = cg
	GL = -2147483646
	oz = 0
	GM = bK
l1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oz
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hP
	cJ = Fn399(m, hQ, GM, GL)
	a = m.M
	Fn368(m, oz)
	a = m.M
	GN = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < GN {
		goto fh
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = GO
	if GO != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
fh:
	GP = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < GP {
		goto fi
	}
	GQ = GP + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = GQ
	if GQ != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
fi:
	if cJ != 0 {
		goto l2
	}
	G7 = 2264
	G8 = 0
	goto lZ
l0:
	ox = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	GH = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < GH {
		goto l3
	}
	*(*int32)(unsafe.Add(a, uint32(oy))) = GH + 1
l3:
	GI = *(*int32)(unsafe.Add(a, uint32(ox)))
	if 1073741823 < GI {
		goto l4
	}
	*(*int32)(unsafe.Add(a, uint32(ox))) = GI + 1
l4:
	GJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < GJ {
		goto fj
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = GK
	if GK != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
fj:
	hQ = ox
	GL = 3
	oz = oy
	GM = b + 160
	goto l1
l2:
	GR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < GR {
		goto fk
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = GS
	if GS != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
fk:
	XC = m.G5
	if aV == XC {
		goto l5
	}
	XD = m.G5
	if cJ != XD {
		goto l6
	}
l5:
	GT = 0
	GU = m.G5
	GV = *(*int32)(unsafe.Add(a, uint32(GU)))
	if 1073741823 < GV {
		jL = GT
		jM = GU
		goto bm
	}
	GW = m.G5
	*(*int32)(unsafe.Add(a, uint32(GW))) = GV + 1
	jL = GT
	jM = GW
bm:
	cK = 0
	K8 = jL
	K9 = cK
	La = ac
	Lb = E
	Lc = cK
	Ld = cK
	Le = cK
	Lf = cK
	Lg = cK
	Lh = u
	Li = cK
	Lj = aV
	Lk = cK
	Ll = jM
	Lm = cJ
	goto bX
l6:
	oA = 0
	GX = Fn559(m, aV, E)
	a = m.M
	if !(oA <= GX) {
		aY = ac
		aZ = 2268
		a0 = E
		a1 = u
		a2 = oA
		a3 = aV
		a4 = cJ
		goto b
	}
	if GX == 0 {
		goto l7
	}
	GY = 0
	GZ = m.G5
	G2 = *(*int32)(unsafe.Add(a, uint32(GZ)))
	if 1073741823 < G2 {
		jL = GY
		jM = GZ
		goto bm
	}
	G3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(G3))) = G2 + 1
	jL = GY
	jM = G3
	goto bm
l7:
	XE = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[9])))
	jK = Fn701(m, XF, aV)
	a = m.M
	if jK == 0 {
		aY = ac
		aZ = 2270
		a0 = E
		a1 = u
		a2 = oA
		a3 = aV
		a4 = cJ
		goto b
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < G4 {
		r = jK
		A = E
		B = u
		z = aV
		w = cJ
		goto l
	}
	G6 = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = G6
	if G6 != 0 {
		r = jK
		A = E
		B = u
		z = aV
		w = cJ
		goto l
	}
	Jo = ac
	Jp = jK
	Jq = E
	Jr = u
	Js = aV
	Jt = cJ
	goto b4
g3:
	Hr = 122975
	goto g4
g1:
	ey = Fn702(m, c, ex)
	a = m.M
	if ey == 0 {
		aJ = 0
		F = ex
		G = d
		H = f
		I = g
		J = 2201
		K = c
		L = e
		N = aJ
		O = aJ
		P = i
		Q = aJ
		R = aJ
		S = aJ
		T = aJ
		U = aJ
		V = aJ
		W = aJ
		X = aJ
		Y = aJ
		Z = aJ
		aa = aJ
		goto a
	}
	HO = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < HO {
		goto fl
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = HP
	if HP != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
fl:
	HQ = 0
	HR = Fn630(m, ey, c)
	a = m.M
	if !(HQ <= HR) {
		ps = ey
		pt = 2201
		pu = HQ
		goto aN
	}
	HS = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < HS {
		goto fm
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = HT
	if HT != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
fm:
	if HR == 0 {
		goto l8
	}
	HU = 0
	HV = m.G5
	HW = *(*int32)(unsafe.Add(a, uint32(HV)))
	if 1073741823 < HW {
		jN = HU
		jO = HV
		goto D
	}
	HX = m.G5
	*(*int32)(unsafe.Add(a, uint32(HX))) = HW + 1
	jN = HU
	jO = HX
	goto D
l8:
	HY = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[0])))
	oG = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[18])))
	XL = *(*int32)(unsafe.Add(a, uint32(oG)+12))
	hR = m.Env.X_PyDict_GetItem_KnownHash(m, XK, oG, XL)
	a = m.M
	if hR == 0 {
		goto l9
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < HZ {
		ci = hR
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = HZ + 1
	ci = hR
	goto aS
l9:
	H0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if H0 == 0 {
		goto fn
	}
	XM = m.G11
	XN = *(*int32)(unsafe.Add(a, uint32(XM)))
	XO = m.Env.PyErr_GivenExceptionMatches(m, H0, XN)
	a = m.M
	if XO != 0 {
		goto ma
	}
	LN = 2204
	LO = 0
	goto bO
fn:
	H1 = Fn410(m, oG)
	a = m.M
	if H1 != 0 {
		ci = H1
		goto aS
	}
	goto bP
ma:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto fn
gY:
	oH = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	H2 = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < H2 {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(oI))) = H2 + 1
mb:
	H3 = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < H3 {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(oH))) = H3 + 1
mc:
	H4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < H4 {
		goto fo
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = H5
	if H5 != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
fo:
	H6 = 2
	hS = oH
	ez = oI
	H7 = b + 160
	goto gZ
g0:
	Id = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < Id {
		goto fp
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = Ie
	if Ie != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
fp:
	XT = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[27])))
	eB = Fn700(m, l2, XU, 93)
	a = m.M
	if eB == 0 {
		oJ = 0
		lj = c
		lk = d
		ll = f
		lm = g
		ln = h
		lo = 2231
		lp = e
		lq = i
		lr = oJ
		ls = bI
		lt = oJ
		lu = oJ
		goto ab
	}
	If = 0
	XV = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[24])))
	ad = Fn567(m, eB, XW, 65, If)
	a = m.M
	if ad == 0 {
		cj = 0
		Ik = c
		Il = 2231
		Im = bI
		In = cj
		Io = cj
		Ip = eB
		Iq = cj
		Ir = cj
		Is = cj
		It = cj
		Iu = cj
		Iv = cj
		Iw = If
		Ix = cj
		goto b5
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < Ig {
		goto fq
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Ih
	if Ih != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
fq:
	XX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	XY = m.G17
	if XX != XY {
		goto md
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Ii {
		db = ad
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = Ii + 1
	db = ad
	goto aR
md:
	Ij = m.Env.PyObject_Str(m, ad)
	a = m.M
	if Ij != 0 {
		db = Ij
		goto aR
	}
	goto bS
me:
	IF = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < IF {
		goto fr
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = IG
	if IG != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
fr:
	if IC == 0 {
		goto mf
	}
	IH = m.G5
	II = *(*int32)(unsafe.Add(a, uint32(IH)))
	if 1073741823 < II {
		Lt = IH
		goto bU
	}
	IJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(IJ))) = II + 1
	Lt = IJ
	goto bU
gW:
	Iz = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Iz {
		goto fs
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = IA
	if IA != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
fs:
	eC = m.Env.PyLong_FromSsize_t(m, Iy)
	a = m.M
	if eC == 0 {
		goto bS
	}
	IB = 0
	IC = Fn595(m, f, eC)
	a = m.M
	if IB <= IC {
		goto me
	}
	ID = eC
	IE = IB
	goto gX
mf:
	XZ = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[26])))
	ck = Fn382(m, X0)
	a = m.M
	if ck == 0 {
		LI = 2236
		goto bR
	}
	IK = 0
	hT = Fn572(m, bI, d, IK)
	a = m.M
	if hT == 0 {
		b5 = 0
		F = ck
		G = d
		H = f
		I = g
		J = 2236
		K = c
		L = e
		N = IK
		O = b5
		P = i
		Q = bI
		R = ad
		S = b5
		T = b5
		U = b5
		V = b5
		W = b5
		X = b5
		Y = b5
		Z = b5
		aa = b5
		goto a
	}
	X1 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	X2 = m.G43
	if X1 == X2 {
		goto mg
	}
	hU = ck
	IP = -2147483646
	oN = 0
	IQ = bK
mh:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hT
	b6 = Fn399(m, hU, IQ, IP)
	a = m.M
	Fn368(m, oN)
	a = m.M
	IR = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < IR {
		goto ft
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = IS
	if IS != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
ft:
	IT = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < IT {
		goto fu
	}
	IU = IT + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = IU
	if IU != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
fu:
	IV = 0
	if b6 != 0 {
		goto mi
	}
	LJ = 2236
	LK = IV
	goto bQ
mg:
	oL = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	IL = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < IL {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(oM))) = IL + 1
mj:
	IM = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < IM {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(oL))) = IM + 1
mk:
	IN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < IN {
		goto fv
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = IO
	if IO != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
fv:
	hU = oL
	IP = 3
	oN = oM
	IQ = b + 160
	goto mh
mi:
	IW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < IW {
		goto fw
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = IX
	if IX != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
fw:
	X3 = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[26])))
	cl = Fn382(m, X4)
	a = m.M
	if cl == 0 {
		Ln = 2237
		Lo = IV
		goto bW
	}
	IY = 0
	hV = Fn572(m, g, d, IY)
	a = m.M
	if hV == 0 {
		oO = 0
		Ko = c
		Kp = g
		Kq = 2237
		Kr = IY
		Ks = b6
		Kt = ad
		Ku = oO
		Kv = cl
		Kw = oO
		Kx = oO
		goto b2
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	X6 = m.G43
	if X5 == X6 {
		goto ml
	}
	oR = 0
	I3 = -2147483646
	I4 = bK
	hW = cl
mm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oR
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hV
	dc = Fn399(m, hW, I4, I3)
	a = m.M
	Fn368(m, oR)
	a = m.M
	I5 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < I5 {
		goto fx
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = I6
	if I6 != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
fx:
	I7 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < I7 {
		goto fy
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = I8
	if I8 != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
fy:
	if dc != 0 {
		goto mn
	}
	Ln = 2237
	Lo = 0
	goto bW
ml:
	oP = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	IZ = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < IZ {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(oQ))) = IZ + 1
mo:
	I0 = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < I0 {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(oP))) = I0 + 1
mp:
	I1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < I1 {
		goto fz
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = I2
	if I2 != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
fz:
	oR = oQ
	I3 = 3
	I4 = b + 160
	hW = oP
	goto mm
mn:
	I9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I9 {
		goto fA
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Ja
	if Ja != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
fA:
	X7 = m.G5
	if b6 == X7 {
		goto mq
	}
	X8 = m.G5
	if dc != X8 {
		goto mr
	}
mq:
	Jb = 0
	Jc = m.G5
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)))
	if 1073741823 < Jd {
		kb = Jb
		kc = Jc
		goto B
	}
	Je = m.G5
	*(*int32)(unsafe.Add(a, uint32(Je))) = Jd + 1
	kb = Jb
	kc = Je
	goto B
mr:
	Jf = 0
	Jg = Fn559(m, b6, ad)
	a = m.M
	if !(Jf <= Jg) {
		K7 = 2241
		goto bY
	}
	if Jg == 0 {
		goto ms
	}
	Jh = 0
	Ji = m.G5
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)))
	if 1073741823 < Jj {
		kb = Jh
		kc = Ji
		goto B
	}
	Jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(Jk))) = Jj + 1
	kb = Jh
	kc = Jk
	goto B
ms:
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[8])))
	Yb = m.G5
	j5 = m.Env.PyNumber_Power(m, Ya, b6, Yb)
	a = m.M
	if j5 == 0 {
		K7 = 2243
		goto bY
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Jl {
		r = j5
		A = ad
		B = 0
		z = b6
		w = dc
		goto l
	}
	Jm = Jl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Jm
	Jn = 0
	if Jm != 0 {
		r = j5
		A = ad
		B = Jn
		z = b6
		w = dc
		goto l
	}
	Jo = c
	Jp = j5
	Jq = ad
	Jr = Jn
	Js = b6
	Jt = dc
	goto b4
aQ:
	Yq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Yr = m.G17
	if Yq != Yr {
		goto mt
	}
	JE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < JE {
		b7 = r
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = JE + 1
	b7 = r
fB:
	JH = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if JH == -1 {
		goto fC
	}
	eE = m.Env.PyLong_FromSsize_t(m, JH)
	a = m.M
	if eE == 0 {
		goto fC
	}
	JI = 0
	JJ = Fn675(m, eE, l2)
	a = m.M
	if JI <= JJ {
		goto mu
	}
	J9 = 2280
	Ka = JI
	Kb = eE
mv:
	Kc = 0
	Ky = b7
	Kz = r
	KA = w
	KB = J9
	KC = Ka
	KD = z
	KE = A
	KF = B
	KG = Kb
	KH = Kc
	KI = Kc
	goto b1
gV:
	Yi = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[7])))
	if Yj == 0 {
		goto aQ
	}
	Yk = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[4])))
	eD = Fn566(m, r, Yl, 10)
	a = m.M
	if eD == 0 {
		aY = r
		aZ = 2278
		a0 = A
		a1 = B
		a2 = j6
		a3 = z
		a4 = w
		goto b
	}
	Jx = 0
	Ym = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[5])))
	Jy = Fn599(m, eD, Yn)
	a = m.M
	if !(Jx <= Jy) {
		Jz = 0
		Ke = r
		Kf = w
		Kg = 2278
		Kh = Jx
		Ki = z
		Kj = A
		Kk = B
		Kl = eD
		Km = Jz
		Kn = Jz
		goto b3
	}
	JA = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < JA {
		goto fD
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = JB
	if JB != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
fD:
	if Jy != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0
	j8 = 2278
	hZ = m.Env.PyTuple_FromArray(m, b+160, int32(1))
	a = m.M
	if hZ == 0 {
		aY = r
		aZ = j8
		a0 = A
		a1 = B
		a2 = 0
		a3 = z
		a4 = w
		goto b
	}
	j9 = 0
	Yo = m.G23
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)))
	Fn401(m, Yp, hZ, j9)
	a = m.M
	JC = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < JC {
		aY = r
		aZ = j8
		a0 = A
		a1 = B
		a2 = j9
		a3 = z
		a4 = w
		goto b
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = JD
	if JD != 0 {
		aY = r
		aZ = j8
		a0 = A
		a1 = B
		a2 = j9
		a3 = z
		a4 = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
	aY = r
	aZ = j8
	a0 = A
	a1 = B
	a2 = j9
	a3 = z
	a4 = w
	goto b
mt:
	JF = m.Env.PyObject_Str(m, r)
	a = m.M
	if JF != 0 {
		b7 = JF
		goto fB
	}
	JG = 0
	dB = b
	dC = r
	dD = d
	dE = f
	dF = w
	dG = h
	dH = 2279
	dI = e
	dJ = i
	dK = A
	dL = B
	dM = JG
	dN = z
	dO = JG
	dP = gT
	goto e
fC:
	Kd = 0
	rv = b7
	rw = b
	rx = r
	ry = d
	rz = f
	rA = w
	rB = h
	rC = 2280
	rD = e
	rE = i
	rF = A
	rG = B
	rH = Kd
	rI = z
	rJ = Kd
	rK = gT
	goto bt
mu:
	JK = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < JK {
		goto fE
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = JL
	if JL != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
fE:
	if JJ == 0 {
		goto mw
	}
	JM = m.G5
	JN = *(*int32)(unsafe.Add(a, uint32(JM)))
	if 1073741823 < JN {
		J8 = JM
		goto mx
	}
	JO = m.G5
	*(*int32)(unsafe.Add(a, uint32(JO))) = JN + 1
	J8 = JO
mx:
	b8 = 0
	a5 = 0
	a6 = b7
	co = b
	a7 = r
	a8 = d
	a9 = f
	ba = w
	bb = h
	bc = e
	bd = i
	be = A
	bf = b8
	bg = b8
	bh = b8
	bi = b8
	bj = b8
	bk = B
	bl = b8
	bm = b8
	bn = z
	bo = b8
	bp = b8
	cp = J8
	bq = b8
	goto d
mw:
	eF = m.Env.PyNumber_Negative(m, z)
	a = m.M
	if eF != 0 {
		goto my
	}
	JV = w
	JW = 2282
	JX = 0
mz:
	JY = 0
	rv = b7
	rw = b
	rx = r
	ry = d
	rz = f
	rA = JV
	rB = h
	rC = JW
	rD = e
	rE = i
	rF = A
	rG = B
	rH = JX
	rI = z
	rJ = JY
	rK = JY
	goto bt
mA:
	Yu = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	Yv = m.G43
	if Yu == Yv {
		goto mB
	}
	h1 = cN
	oU = 0
	J3 = l9
	J4 = -2147483645
mC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oU
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b7
	Yw = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Yx
	J5 = Fn399(m, h1, J3, J4)
	a = m.M
	Fn368(m, oU)
	a = m.M
	J6 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < J6 {
		goto fF
	}
	J7 = J6 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = J7
	if J7 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
fF:
	C = 0
	if J5 != 0 {
		a5 = C
		a6 = b7
		co = b
		a7 = r
		a8 = d
		a9 = f
		ba = h0
		bb = h
		bc = e
		bd = i
		be = A
		bf = C
		bg = C
		bh = C
		bi = C
		bj = C
		bk = B
		bl = C
		bm = C
		bn = z
		bo = C
		bp = C
		cp = J5
		bq = C
		goto d
	}
	gp = C
	gq = b7
	gr = b
	gs = r
	gt = d
	gu = f
	gv = h0
	gw = h
	gx = JU
	gy = e
	gz = i
	gA = A
	gB = C
	gC = C
	gD = C
	gE = C
	gF = C
	gG = B
	gH = C
	gI = C
	gJ = z
	gK = C
	gL = C
	gM = C
	goto h
my:
	JP = 0
	h0 = Fn394(m, eF, w, JP)
	a = m.M
	if h0 == 0 {
		J9 = 2282
		Ka = JP
		Kb = eF
		goto mv
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < JQ {
		goto fG
	}
	JR = JQ + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = JR
	if JR != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
fG:
	JS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < JS {
		goto fH
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = JT
	if JT != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
fH:
	JU = 2283
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[13])))
	cN = Fn382(m, Yt)
	a = m.M
	if cN != 0 {
		goto mA
	}
	JV = h0
	JW = JU
	JX = 0
	goto mz
mB:
	oS = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	JZ = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < JZ {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(oT))) = JZ + 1
mD:
	J0 = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < J0 {
		goto mE
	}
	*(*int32)(unsafe.Add(a, uint32(oS))) = J0 + 1
mE:
	J1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < J1 {
		goto fI
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = J2
	if J2 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fI:
	h1 = oS
	oU = oT
	J3 = b + 160
	J4 = 4
	goto mC
gU:
	Yy = *(*int32)(unsafe.Add(a, uint32(d)))
	LT = il
	pG = Yy
	goto gL
q:
	if eH != 0 {
		in = eH
		goto bM
	}
	kf = im
	kg = 2172
	goto x
mF:
	LZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if LX != 0 {
		goto mG
	}
	L0 = LZ
mH:
	YJ = m.Env.PyLong_FromLong(m, L0+1)
	a = m.M
	eH = YJ
	goto q
gM:
	YG = m.G35
	if LV != YG {
		goto mI
	}
	ZH = *(*float64)(unsafe.Add(a, uint32(f)+8))
	YH = m.Env.PyFloat_FromDouble(m, base.F64_add(ZH, float64(1)))
	a = m.M
	eH = YH
	goto q
gN:
	LX = pH & 2
	LY = int32(uint32(pH) >> 3)
	if LY == 1 {
		goto mF
	}
	if LY != 2 {
		goto mJ
	}
	Zr = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	Zs = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	Pl = Zr<<30 | Zs
	if LX != 0 {
		goto mK
	}
	Pm = Pl
mL:
	YB = m.Env.PyLong_FromLongLong(m, Pm+1)
	a = m.M
	eH = YB
	goto q
mJ:
	YC = m.G36
	YD = *(*int32)(unsafe.Add(a, uint32(YC)+48))
	YE = *(*int32)(unsafe.Add(a, uint32(YD)))
	YF = m.T0[YE].(func(*base.Module, int32, int32) int32)(m, f, eG)
	a = m.M
	eH = YF
	goto q
mK:
	Pm = 0 - Pl
	goto mL
mI:
	YI = m.Env.PyNumber_InPlaceAdd(m, f, eG)
	a = m.M
	eH = YI
	goto q
mG:
	L0 = 0 - LZ
	goto mH
gl:
	pI = 0 - Mc
	goto gm
gj:
	YL = *(*int32)(unsafe.Add(a, uint32(c)))
	Mf = io
	pJ = YL
	goto ga
r:
	if eJ != 0 {
		iq = eJ
		goto bE
	}
	k6 = ip
	k7 = 2166
	goto t
mM:
	Ml = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Mj != 0 {
		goto mN
	}
	Mm = Ml
mO:
	YW = m.Env.PyLong_FromLong(m, Mm+1)
	a = m.M
	eJ = YW
	goto r
gb:
	YT = m.G35
	if Mh != YT {
		goto mP
	}
	ZI = *(*float64)(unsafe.Add(a, uint32(g)+8))
	YU = m.Env.PyFloat_FromDouble(m, base.F64_add(ZI, float64(1)))
	a = m.M
	eJ = YU
	goto r
gc:
	Mj = pK & 2
	Mk = int32(uint32(pK) >> 3)
	if Mk == 1 {
		goto mM
	}
	if Mk != 2 {
		goto mQ
	}
	Zt = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	Zu = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	Pn = Zt<<30 | Zu
	if Mj != 0 {
		goto mR
	}
	Po = Pn
mS:
	YO = m.Env.PyLong_FromLongLong(m, Po+1)
	a = m.M
	eJ = YO
	goto r
mQ:
	YP = m.G36
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)+48))
	YR = *(*int32)(unsafe.Add(a, uint32(YQ)))
	YS = m.T0[YR].(func(*base.Module, int32, int32) int32)(m, g, eI)
	a = m.M
	eJ = YS
	goto r
mR:
	Po = 0 - Pn
	goto mS
mP:
	YV = m.Env.PyNumber_InPlaceAdd(m, g, eI)
	a = m.M
	eJ = YV
	goto r
mN:
	Mm = 0 - Ml
	goto mO
}
func Fn9432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, yw, b, c, yx, yy, ke, fL, yz, yA, yB, dp, yC, yD, kf, yE int32
	var kg, yF, yG, fM, kh, yH, fN, yI, bH, ki, kj, yJ, yK, yL, kk, fO int32
	var bI, yM, yN, yO, yP, kl, km, yQ, kn, yR, ko, yS, kp, yT, yU, yV int32
	var yW, yX, kq, yY, yZ, kr, bJ, y0, y1, y2, y3, ks, kt, ku, y4, bK int32
	var y5, y6, kv, a5, y7, y8, y9, za, zb, zc, dq, kw, a6, fP, kx, ky int32
	var fQ, fR, fS, kz, zd, ze, fT, kA, fU, kB, zf, zg, fV, kC, dr, zh int32
	var fW, kD, zi, zj, zk, kE, fX, fY, kF, zl, fZ, zm, bL, kG, kH, zn int32
	var zo, zp, kI, f0, bM, bN, zq, zr, kJ, kK, kL, bO, kM, zs, f1, zt int32
	var bP, kN, kO, zu, zv, zw, kP, f2, aL, zx, kQ, zy, kR, zz, zA, f3 int32
	var kS, kT, ds, zB, dt, kU, kV, kW, f4, f5, kX, zC, zD, f6, kY, f7 int32
	var kZ, zE, zF, a7, k0, k1, zG, du, k2, k3, k4, k5, k6, f8, zH, a8 int32
	var k7, zI, k8, dv, k9, la, zJ, dw, zK, zL, zM, lb, f9, lc, ld, bQ int32
	var zN, zO, zP, zQ, a9, zR, zS, zT, zU, zV, le, lf, dx, ga, lg, lh int32
	var li, lj, lk, dy, zW, p, gb, ll, zX, zY, lm, zZ, ln, z0, z1, z2 int32
	var gc, z3, bR, gd, lo, lp, z4, lq, z5, z6, z7, z8, z9, lr, Aa, ls int32
	var Ab, bS, ge, lt, Ac, lu, dz, lv, lw, dA, lx, Ad, Ae, ac, aM, Af int32
	var ly, Ag, lz, Ah, Ai, gf, lA, lB, dB, Aj, Ak, ap, Al, lC, Am, lD int32
	var An, Ao, ad, lE, lF, Ap, Aq, gg, gh, lG, lH, lI, lJ, lK, bT, gi int32
	var lL, Ar, lM, lN, lO, As, ae, gj, At, lP, Au, lQ, Av, Aw, ba, lR int32
	var lS, gk, Ax, Ay, gl, gm, lT, lU, gn, gp, gq, lV, lW, dC, dD, Az int32
	var AA, lX, AB, AC, lY, lZ, gr, l3, l4, gs, aN, AD, AE, AF, AG, dE int32
	var l5, AH, dF, l6, l7, l8, gt, l9, gu, AI, AJ, aq, AK, ma, AL, mb int32
	var AM, AN, gv, mc, md, gw, AO, AP, gx, gy, me, mf, gz, gA, gB, mg int32
	var mh, dG, dH, AQ, AR, gC, AS, AT, AU, gD, mi, mj, dI, dJ, mk, ml int32
	var AV, gE, AW, AX, mm, mn, gF, gG, mo, bU, bV, bW, dK, bX, dL, dM int32
	var bb, AY, AZ, A0, A1, A2, A3, dN, mp, mq, mr, A4, A5, A6, ms, gH int32
	var mt, A7, mu, dO, A8, A9, ar, Ba, mv, Bb, mw, Bc, Bd, af, mx, my int32
	var Be, Bf, dP, gI, mz, mA, mB, mC, bY, mD, mE, mF, Bg, Bh, Bi, Bj int32
	var mG, dQ, Bk, mH, mI, Bl, gJ, gK, bZ, dR, gL, mJ, mK, aO, Bm, Bn int32
	var Bo, Bp, Bq, Br, gM, mL, Bs, Bt, Bu, mM, mN, gN, mO, mP, dS, Bv int32
	var Bw, Bx, By, Bz, BA, gO, gP, mQ, BB, BC, gQ, mR, gR, mS, BD, BE int32
	var mT, mU, gS, mV, gT, mW, BF, BG, gU, mX, gV, mY, BH, BI, mZ, m0 int32
	var dT, m1, BJ, BK, dU, gW, BL, gX, m2, m3, m4, m5, gY, gZ, m6, BM int32
	var g0, m7, BN, BO, BP, g1, m8, g2, m9, BQ, BR, na, nb, g3, BS, g4 int32
	var nc, BT, BU, BV, nd, g5, g6, ne, BW, BX, nf, g7, as, BY, ng, BZ int32
	var dV, nh, ni, nj, nk, g8, dW, g9, ag, nl, B0, nm, nn, B1, B2, no int32
	var B3, B4, B5, B6, B7, b0, B8, B9, Ca, Cb, ha, np, nq, nr, Cc, Cd int32
	var Ce, hb, ns, bc, nt, hc, nu, nv, nw, b1, Cf, Cg, nx, Ch, Ci, Cj int32
	var Ck, Cl, Cm, dX, Cn, hd, ny, nz, dY, nA, nB, nC, Co, b2, Cp, Cq int32
	var Cr, he, nD, hf, b3, Cs, Ct, Cu, Cv, Cw, nE, nF, dZ, hg, nG, nH int32
	var ah, nI, nJ, Cx, hh, Cy, b4, nK, nL, Cz, CA, CB, nM, hi, d0, CC int32
	var nN, CD, nO, CE, CF, aP, hj, nP, nQ, CG, CH, CI, CJ, CK, CL, b5 int32
	var nR, CM, nS, CN, CO, CP, nT, nU, nV, nW, hk, nX, nY, hl, nZ, n0 int32
	var n1, n2, hm, n3, n4, n5, CQ, CR, d1, n6, n7, n8, CS, b6, CT, CU int32
	var CV, CW, n9, oa, ob, b7, CX, CY, CZ, C0, C1, C2, oc, hn, d2, ho int32
	var od, oe, b8, of, C3, C4, og, oh, oi, hp, C5, oj, hq, d3, aQ, b9 int32
	var C6, C7, ok, C8, hr, ol, hs, om, ht, on, d4, hu, oo, C9, Da, Db int32
	var hv, op, oq, y, or, os, Dc, Dd, ot, ou, hw, ov, De, hx, hy, ow int32
	var Df, hz, d5, ox, Dg, hA, hB, oy, Dh, oz, d6, oA, oB, ca, Di, Dj int32
	var Dk, Dl, hC, oC, oD, oE, Dm, Dn, Do, d7, oF, d8, oG, cb, oH, d9 int32
	var oI, cc, oJ, hD, hE, hF, hG, hH, hI, oK, oL, ea, z, hJ, oM, oN int32
	var oO, Dp, Dq, bd, aR, oP, Dr, hK, at, Ds, cd, Dt, be, Du, ce, Dv int32
	var Dw, oQ, oR, eb, ec, ed, ee, ef, eg, oS, oT, eh, oU, oV, ei, oW int32
	var oX, hL, oY, oZ, ej, o0, o1, o2, hM, hN, o3, Dx, Dy, hO, o4, hP int32
	var o5, Dz, DA, hQ, o6, ek, o7, o8, ai, DB, DC, o9, hR, pa, DD, pb int32
	var DE, DF, pc, pd, DG, pe, DH, DI, pf, DJ, DK, DL, hS, pg, ph, DM int32
	var el, DN, DO, DP, cf, DQ, DR, pi, pj, DS, DT, P, bf, bg, DU, au int32
	var C, pk, hT, pl, DV, pm, hU, pn, po, DW, DX, DY, DZ, cg, hV, pp int32
	var pq, D0, pr, ps, pt, ch, hW, pu, pv, em, D1, pw, px, D2, D3, D4 int32
	var en, D5, D6, py, pz, D7, ci, hX, pA, pB, Q, pC, hY, pD, pE, pF int32
	var pG, hZ, pH, eo, D8, pI, D9, pJ, pK, pL, bh, pM, Ea, ep, Eb, pN int32
	var pO, eq, Ec, pP, pQ, pR, cj, Ed, Ee, Ef, Eg, pS, pT, h0, pU, pV int32
	var bi, pW, Eh, Ei, Ej, Ek, pX, pY, pZ, ck, El, Em, En, Eo, Ep, Eq int32
	var p0, er, h1, p1, p2, p3, es, Er, bj, p4, p5, Es, cl, Et, Eu, Ev int32
	var Ew, p6, p7, p8, p9, h2, Ex, bk, qa, qb, Ey, aj, h3, qc, Ez, qd int32
	var h4, qe, EA, qf, cm, EB, h5, EC, qg, ED, qh, qi, EE, qj, qk, ql int32
	var bl, bm, cn, co, qm, qn, qo, EF, EG, EH, EI, EJ, qp, h6, qq, cp int32
	var qr, EK, EL, qs, qt, h7, qu, h8, EM, qv, h9, ia, qw, et, qx, qy int32
	var ib, D, bn, cq, EN, EO, qz, EP, ic, qA, id, qB, ie, qC, eu, ig int32
	var ak, aS, qD, EQ, ER, qE, qF, ev, qG, ES, qH, ih, qI, qJ, ET, EU int32
	var EV, qK, cr, EW, EX, EY, EZ, ii, qL, qM, qN, E0, E1, E2, cs, qO int32
	var ij, qP, ik, il, qQ, qR, ew, E, im, qS, qT, in, E3, io, bo, qU int32
	var qV, qW, qX, qY, E4, qZ, q0, E5, E6, E7, q1, E8, E9, q2, q3, A int32
	var q4, Fa, Fb, q5, q6, ip, q7, Fc, q8, iq, q9, ra, ct, Fd, Fe, Ff int32
	var Fg, ir, rb, rc, rd, Fh, Fi, Fj, ex, re, is, rf, it, rg, rh, ey int32
	var F, iu, ri, rj, iv, Fk, iw, av, rk, rl, rm, rn, ix, Fl, ro, Fm int32
	var Fn, rp, rq, ez, iy, rr, rs, iz, Fo, rt, ru, aw, rv, Fp, Fq, rw int32
	var rx, cu, ry, Fr, rz, iA, rA, rB, cv, Fs, Ft, Fu, Fv, iB, rC, rD int32
	var rE, Fw, Fx, Fy, cw, rF, iC, rG, iD, rH, rI, iE, iF, iG, rJ, rK int32
	var eA, G, iH, rL, rM, iI, Fz, iJ, bp, cx, rN, rO, rP, rQ, FA, rR int32
	var rS, FB, FC, FD, rT, FE, FF, rU, rV, eB, eC, eD, rW, rX, eE, rY int32
	var rZ, r0, FG, r1, FH, iK, FI, r2, r3, FJ, r4, FK, eF, FL, r5, r6 int32
	var FM, iL, aT, FN, r7, iM, r8, iN, r9, FO, sa, sb, sc, FP, iO, FQ int32
	var cy, sd, se, FR, FS, FT, iP, aU, FU, sf, FV, sg, FW, FX, H, sh int32
	var si, sj, FY, iQ, FZ, cz, sk, sl, F0, F1, F2, iR, aV, F3, sm, F4 int32
	var sn, F5, F6, eG, so, sp, F7, F8, iS, cA, sq, sr, iT, iU, ss, st int32
	var ax, eH, eI, F9, Ga, Gb, Gc, cB, su, Gd, eJ, sv, sw, iV, sx, sy int32
	var iW, sz, sA, sB, sC, sD, iX, sE, sF, cC, Ge, Gf, Gg, Gh, sG, sH int32
	var sI, Gi, iY, Gj, cD, sJ, sK, Gk, Gl, Gm, iZ, ay, Gn, Go, bq, cE int32
	var sL, sM, i0, i1, sN, sO, eK, az, eL, eM, Gp, sP, Gq, sQ, sR, i2 int32
	var sS, sT, eN, sU, sV, cF, Gr, Gs, Gt, Gu, sW, sX, aA, sY, sZ, Gv int32
	var i3, Gw, cG, s0, s1, Gx, Gy, Gz, s2, al, GA, s3, GB, s4, GC, GD int32
	var aW, s5, s6, s7, s8, GE, i4, GF, cH, s9, ta, GG, GH, GI, tb, am int32
	var GJ, tc, GK, td, GL, GM, i5, te, tf, GN, tg, GO, GP, GQ, th, ti int32
	var tj, tk, i6, tl, tm, tn, eO, to, tp, GR, cI, tq, GS, tr, GT, GU int32
	var GV, ts, tt, eP, tu, tv, GW, cJ, tw, tx, cK, GX, GY, GZ, G2, ty int32
	var tz, eQ, tA, G3, tB, G4, G6, G7, i7, G8, Ha, eR, tC, tD, cL, Hb int32
	var Hc, Hd, He, tE, tF, cM, Hf, Hg, Hh, Hi, tG, tH, eS, tI, Hj, tJ int32
	var Hk, Hl, Hm, Hn, i8, Ho, Hp, tK, tL, i9, tM, tN, ja, tO, tP, Hq int32
	var Hr, Hs, Ht, aB, aC, tQ, tR, q, eT, tS, tT, Z, aa, tU, eU, tV int32
	var tW, jb, tX, tY, jc, jd, Hu, Hv, eV, tZ, je, t0, t1, Hw, Hx, Hy int32
	var jf, cN, aX, t2, eW, t3, t4, t5, eX, t6, t7, t8, t9, Hz, aY, aD int32
	var HA, ua, HB, HC, HD, HE, HF, jg, ub, jh, uc, HG, ud, ji, ue, HH int32
	var HI, jj, uf, jk, ug, HJ, jl, aZ, HK, uh, jm, HL, HM, eY, ui, uj int32
	var uk, ul, HN, cO, cP, um, eZ, un, HO, HP, jn, uo, up, uq, e0, ur int32
	var us, ut, e1, uu, uv, uw, e2, ux, uy, uz, e3, HQ, uA, e4, e5, uB int32
	var uC, uD, uE, uF, uG, HR, uH, uI, cQ, cR, jo, uJ, uK, e6, HS, HT int32
	var HU, HV, HW, HX, uL, cS, HY, uM, uN, HZ, H0, cT, uO, uP, H1, H2 int32
	var H3, H4, uQ, uR, uS, uT, uU, jp, jq, uV, H5, H6, H7, uW, e7, jr int32
	var uX, uY, js, uZ, H8, u0, jt, u1, u2, u3, e8, H9, e9, fa, u4, u5 int32
	var u6, u7, u8, u9, ju, va, vb, fb, fc, fd, vc, vd, a0, Ia, ve, Ib int32
	var vf, Ic, Id, jv, vg, vh, jw, cU, Ie, vi, jx, vj, vk, jy, vl, vm int32
	var vn, vo, If, Ig, cV, Ih, Ii, Ij, jz, cW, Ik, Il, Im, In, vp, vq int32
	var vr, cX, Io, Ip, Iq, Ir, vs, vt, vu, cY, Is, It, Iu, Iv, vv, vw int32
	var vx, cZ, Iw, Ix, Iy, Iz, vy, vz, vA, c0, IA, IB, IC, ID, vB, vC int32
	var vD, c1, IE, IF, IG, IH, vE, vF, vG, c2, II, IJ, IK, IL, vH, vI int32
	var vJ, R, aE, br, vK, IM, IN, IO, IP, vL, IQ, IR, IS, IT, vM, IU int32
	var IV, IW, IX, vN, IY, IZ, I0, I1, vO, I2, I3, I4, I5, vP, I6, I7 int32
	var I8, I9, c3, Ja, Jb, Jc, Jd, bs, jA, bt, vQ, vR, Je, Jf, jB, vS int32
	var vT, Jg, fe, vU, Jh, Ji, Jj, a1, vV, vW, Jk, Jl, Jm, vX, vY, vZ int32
	var jC, v0, v1, bu, Jn, Jo, Jp, Jq, jD, v2, v3, v4, ff, v5, bv, jE int32
	var v6, v7, fg, v8, Jr, v9, Js, jF, Jt, Ju, Jv, Jw, fh, wa, wb, Jx int32
	var wc, Jy, Jz, jG, wd, JA, c4, JB, JC, jH, jI, we, wf, jJ, jK, jL int32
	var wg, wh, fi, fj, jM, JD, JE, JF, fk, wi, wj, jN, wk, wl, wm, wn int32
	var fl, wo, JG, wp, jO, JH, JI, wq, fm, wr, ws, JJ, fn, wt, fo, wu int32
	var JK, JL, wv, ww, JM, JN, JO, JP, JQ, wx, wy, fp, wz, wA, JR, jP int32
	var wB, wC, JS, wD, jQ, JT, wE, JU, JV, an, wF, JW, JX, JY, JZ, wG int32
	var wH, J0, fq, wI, wJ, wK, c5, J1, J2, J3, J4, wL, wM, wN, wO, J5 int32
	var J6, c6, J7, wP, J8, wQ, J9, Ka, ab, wR, jR, wS, wT, Kb, Kc, jS int32
	var fr, wU, wV, wW, wX, wY, wZ, w0, Kd, Ke, Kf, Kg, Kh, Ki, Kj, w1 int32
	var Kk, Kl, jT, w2, w3, jU, fs, w4, w5, w6, Km, Kn, c7, Ko, w7, Kp int32
	var w8, Kq, Kr, jV, w9, jW, xa, xb, jX, Ks, Kt, bw, jY, xc, xd, jZ int32
	var j0, j1, xe, xf, c8, ft, fu, Ku, Kv, Kw, Kx, Ky, Kz, xg, KA, j2 int32
	var xh, xi, j3, fv, xj, xk, xl, KB, j4, aF, KC, xm, c9, xn, fw, xo int32
	var KD, j5, j6, xp, KE, xq, j7, xr, xs, bx, xt, B, da, db, xu, xv int32
	var xw, fx, xx, xy, xz, fy, xA, xB, xC, dc, fz, xD, xE, xF, fA, i int32
	var a2, KF, KG, KH, KI, KJ, xG, fB, xH, j8, KK, KL, KM, fC, xI, xJ int32
	var fD, KN, KO, KP, KQ, xK, KR, KS, KT, j9, xL, KU, xM, ka, xN, KV int32
	var xO, fE, xP, xQ, by, bz, bA, bB, xR, I, J, K, L, N, kb, xS int32
	var kc, xT, dd, KW, KX, bC, xU, xV, fF, KY, KZ, K0, K1, K2, xW, xX int32
	var xY, fG, xZ, bD, kd, x0, x1, a3, aG, j, k, l, n, o, d, e int32
	var f, g, h, r, s, t, u, v, w, x2, S, T, O, U, V, W int32
	var X, Y, K3, x3, x4, x5, x6, x7, x8, x9, de, ya, yb, yc, df, dg int32
	var bE, dh, di, dj, dk, dl, fH, yd, ye, bF, dm, ao, aH, dn, aI, aJ int32
	var aK, fI, yf, yg, fJ, yh, yi, yj, yk, yl, ym, yn, yo, fK, yp, yq int32
	var yr, ys, K4, yt, a4, bG, do, K5, yu, yv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = B6, Cb, Ce, Dl, Do, EJ, EZ, E2, E7, Fg, Fj, Fv, Fy, FD, Hy
	x = 0
	yw = m.G0
	b = yw - 368
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = x
	yx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch yx {
	case 0:
		goto dY
	case 1:
		goto dZ
	case 2:
		goto d0
	case 3:
		goto d1
	default:
		yu = b
		yv = x
	}
d2:
	m.G0 = yu + 368
	return yv
t:
	K5 = *(*int32)(unsafe.Add(a, uint32(do)+364))
	yu = do
	yv = K5
	goto d2
i:
	*(*int32)(unsafe.Add(a, uint32(a4)+56)) = -1
	Fn8975(m, a4)
	a = m.M
	do = bG
	goto t
n:
	fI = *(*int32)(unsafe.Add(a, uint32(ao)+352))
	if fI == 0 {
		goto G
	}
	yf = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < yf {
		goto G
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = yg
	if yg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
G:
	fJ = *(*int32)(unsafe.Add(a, uint32(ao)+348))
	if fJ == 0 {
		goto H
	}
	yh = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < yh {
		goto H
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = yi
	if yi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
H:
	if aH == 0 {
		goto I
	}
	yj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yj {
		goto I
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yk
	if yk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	if aI == 0 {
		goto J
	}
	yl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < yl {
		goto J
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ym
	if ym != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	if aJ == 0 {
		goto K
	}
	yn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < yn {
		goto K
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = yo
	if yo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	fK = *(*int32)(unsafe.Add(a, uint32(ao)+304))
	if fK == 0 {
		goto L
	}
	yp = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < yp {
		goto L
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = yq
	if yq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
L:
	if aK == 0 {
		goto M
	}
	yr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < yr {
		goto M
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ys
	if ys != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
M:
	K4 = *(*int32)(unsafe.Add(a, uint32(dm)+88))
	if K4 == 0 {
		a4 = bF
		bG = ao
		goto i
	}
	yt = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, yt+10549, dn, yt+918)
	a = m.M
	a4 = bF
	bG = ao
	goto i
aM:
	fH = *(*int32)(unsafe.Add(a, uint32(bE)+356))
	if fH == 0 {
		bF = df
		dm = dg
		ao = bE
		aH = dh
		dn = di
		aI = dj
		aJ = dk
		aK = dl
		goto n
	}
	yd = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < yd {
		bF = df
		dm = dg
		ao = bE
		aH = dh
		dn = di
		aI = dj
		aJ = dk
		aK = dl
		goto n
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = ye
	if ye != 0 {
		bF = df
		dm = dg
		ao = bE
		aH = dh
		dn = di
		aI = dj
		aJ = dk
		aK = dl
		goto n
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	bF = df
	dm = dg
	ao = bE
	aH = dh
	dn = di
	aI = dj
	aJ = dk
	aK = dl
	goto n
aN:
	if de == 0 {
		goto N
	}
	yb = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < yb {
		goto N
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = yc
	if yc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
N:
	df = x3
	dg = x4
	bE = x5
	dh = x6
	di = x7
	dj = x8
	dk = x9
	dl = ya
	goto aM
f:
	K3 = *(*int32)(unsafe.Add(a, uint32(O)+360))
	x3 = S
	x4 = T
	x5 = O
	x6 = U
	x7 = V
	x8 = W
	x9 = X
	de = K3
	ya = Y
	goto aN
c:
	x2 = 0
	S = r
	T = s
	O = t
	U = x2
	V = u
	W = v
	X = w
	Y = x2
	goto f
a:
	r = d
	s = e
	t = f
	u = g
	v = h
	w = 0
	goto c
aO:
	d = l0
	e = l1
	f = b
	g = 1393
	h = 0
	goto a
b:
	r = j
	s = k
	t = l
	u = n
	v = 0
	w = o
	goto c
aP:
	d = l0
	e = l1
	f = b
	g = 1395
	h = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aG
	d = l0
	e = l1
	f = b
	g = a3
	h = aG
	goto a
aQ:
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[28])))
	bC = m.Env.PyUnicode_Concat(m, KX, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bC
	if bC == 0 {
		goto aP
	}
	xU = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < xU {
		goto aR
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = xV
	if xV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aR:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fF
	KY = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = KY
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bC
	KZ = m.G25
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	K1 = Fn8957(m, K0, b+260, -2147483647, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = K1
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn8899(m, K2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fF
	xW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < xW {
		goto aS
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = xX
	if xX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aS:
	xY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = xY
	fG = 1394
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if xZ == xY {
		j = l0
		k = l1
		l = b
		n = fG
		o = fF
		goto b
	}
	bD = 0
	Fn8996(m, xZ, bD, bD, bD)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(b)+352))
	x0 = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < x0 {
		a3 = fG
		aG = bD
		goto h
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = x1
	if x1 != 0 {
		a3 = fG
		aG = bD
		goto h
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
	a3 = fG
	aG = bD
	goto h
aT:
	d = l0
	e = l1
	f = b
	g = 1396
	h = xT
	goto a
O:
	d = l0
	e = l1
	f = b
	g = 1397
	h = kc
	goto a
aU:
	d = l0
	e = l1
	f = b
	g = 1398
	h = xS
	goto a
e:
	kb = 0
	df = I
	dg = J
	bE = K
	dh = kb
	di = L
	dj = N
	dk = kb
	dl = kb
	goto aM
j:
	xR = 0
	r = by
	s = bz
	t = bA
	u = bB
	v = xR
	w = xR
	goto c
d3:
	j9 = *(*int32)(unsafe.Add(a, uint32(da)+136))
	xL = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < xL {
		xM = j9
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = xL + 1
	KU = *(*int32)(unsafe.Add(a, uint32(da)+136))
	xM = KU
d4:
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = xM
	ka = *(*int32)(unsafe.Add(a, uint32(da)+104))
	xN = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < xN {
		xO = ka
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = xN + 1
	KV = *(*int32)(unsafe.Add(a, uint32(da)+104))
	xO = KV
d5:
	*(*int32)(unsafe.Add(a, uint32(dc)+20)) = xO
	fE = *(*int32)(unsafe.Add(a, uint32(B)+364))
	*(*int32)(unsafe.Add(a, uint32(B)+364)) = dc
	if fE == 0 {
		a4 = bx
		bG = B
		goto i
	}
	xP = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < xP {
		a4 = bx
		bG = B
		goto i
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = xQ
	if xQ != 0 {
		a4 = bx
		bG = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	a4 = bx
	bG = B
	goto i
aV:
	a2 = 0
	Fn8899(m, a2)
	a = m.M
	Fn8899(m, a2)
	a = m.M
	Fn8899(m, a2)
	a = m.M
	KF = *(*int32)(unsafe.Add(a, uint32(i)+360))
	Fn8899(m, KF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+360)) = a2
	KG = *(*int32)(unsafe.Add(a, uint32(i)+356))
	Fn8899(m, KG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+356)) = a2
	KH = *(*int32)(unsafe.Add(a, uint32(i)+304))
	Fn8899(m, KH)
	a = m.M
	Fn8899(m, a2)
	a = m.M
	KI = *(*int32)(unsafe.Add(a, uint32(i)+352))
	Fn8899(m, KI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+352)) = a2
	KJ = *(*int32)(unsafe.Add(a, uint32(i)+348))
	Fn8899(m, KJ)
	a = m.M
	xG = m.G1
	Fn8947(m, xG+10515, 1513, xG+918)
	a = m.M
	Fn8948(m, fA, i+352, i+360, i+348)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(c)+136))
	xH = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < xH {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = xH + 1
d6:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+260)) = j8
	*(*int32)(unsafe.Add(a, uint32(i)+256)) = fB
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[29])))
	KM = m.Env.PyObject_VectorcallMethod(m, KL, i+256, int32(-2147483647), j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+356)) = KM
	Fn8899(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+304)) = j8
	fC = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if fC != 0 {
		goto d7
	}
	xK = 1515
d8:
	KR = *(*int32)(unsafe.Add(a, uint32(i)+340))
	KS = *(*int32)(unsafe.Add(a, uint32(i)+336))
	KT = *(*int32)(unsafe.Add(a, uint32(i)+332))
	Fn8949(m, fA, KR, KS, KT)
	a = m.M
	d = xF
	e = fA
	f = i
	g = xK
	h = 0
	goto a
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = j6
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = xp
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = j5
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fz == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	xD = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < xD {
		goto P
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = xE
	if xE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	do = b
	goto t
aW:
	if db == 0 {
		goto Q
	}
	xu = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < xu {
		goto Q
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = xv
	if xv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
Q:
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(B)+340)) = xw
	fx = *(*int32)(unsafe.Add(a, uint32(B)+336))
	if fx == xw {
		goto R
	}
	xx = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < xx {
		goto R
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = xy
	if xy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
R:
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(B)+336)) = xz
	fy = *(*int32)(unsafe.Add(a, uint32(B)+332))
	if fy == xz {
		goto S
	}
	xA = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < xA {
		goto S
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = xB
	if xB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
S:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(B)+332)) = xC
	dc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+348)) = dc
	if dc != 0 {
		goto d3
	}
	r = bx
	s = xt
	t = B
	u = 1518
	v = 0
	w = xC
	goto c
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	wd = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < wd {
		c4 = jG
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = wd + 1
	JA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	c4 = JA
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c4
	JB = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	JC = m.G43
	if JB == JC {
		goto eb
	}
	fi = b + 260
	fj = -2147483648
T:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jM
	JD = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = JD
	JE = *(*int32)(unsafe.Add(a, uint32(b)+356))
	JF = Fn8957(m, JE, fi, fj, jM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = JF
	fk = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if fk == jM {
		goto U
	}
	wi = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < wi {
		goto U
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = wj
	if wj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	jN = *(*int32)(unsafe.Add(a, uint32(b)+356))
	wk = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < wk {
		goto aY
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = wl
	if wl != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
aY:
	wm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = wm
	wn = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if wn != 0 {
		goto ec
	}
	r = l0
	s = l1
	t = b
	u = 1498
	v = 0
	w = wm
	goto c
ed:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fg
	v8 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < v8 {
		v9 = fg
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = v8 + 1
	Jr = *(*int32)(unsafe.Add(a, uint32(b)+356))
	v9 = Jr
ee:
	Js = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Js
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = v9
	jF = 0
	Jt = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[30])))
	Jv = m.Env.PyObject_VectorcallMethod(m, Ju, b+256, int32(-2147483646), jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Jv
	Jw = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn8899(m, Jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = jF
	fh = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if fh != 0 {
		goto ef
	}
	d = l0
	e = l1
	f = b
	g = 1408
	h = jF
	goto a
eg:
	vK = 0
	IM = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[31])))
	IO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	IP = m.Env.PyDict_SetItem(m, R, IN, IO)
	a = m.M
	if IP < vK {
		j = l0
		k = l1
		l = b
		n = aE
		o = vK
		goto b
	}
	vL = 0
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[32])))
	IS = *(*int32)(unsafe.Add(a, uint32(c)+116))
	IT = m.Env.PyDict_SetItem(m, R, IR, IS)
	a = m.M
	if IT < vL {
		j = l0
		k = l1
		l = b
		n = aE
		o = vL
		goto b
	}
	vM = 0
	IU = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[33])))
	IW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	IX = m.Env.PyDict_SetItem(m, R, IV, IW)
	a = m.M
	if IX < vM {
		j = l0
		k = l1
		l = b
		n = aE
		o = vM
		goto b
	}
	vN = 0
	IY = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[34])))
	I0 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	I1 = m.Env.PyDict_SetItem(m, R, IZ, I0)
	a = m.M
	if I1 < vN {
		j = l0
		k = l1
		l = b
		n = aE
		o = vN
		goto b
	}
	vO = 0
	I2 = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[35])))
	I4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I5 = m.Env.PyDict_SetItem(m, R, I3, I4)
	a = m.M
	if I5 < vO {
		j = l0
		k = l1
		l = b
		n = aE
		o = vO
		goto b
	}
	vP = 0
	I6 = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[36])))
	I8 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	I9 = m.Env.PyDict_SetItem(m, R, I7, I8)
	a = m.M
	if I9 < vP {
		j = l0
		k = l1
		l = b
		n = aE
		o = vP
		goto b
	}
	c3 = 0
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[37])))
	Jc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Jd = m.Env.PyDict_SetItem(m, R, Jb, Jc)
	a = m.M
	if Jd < c3 {
		j = l0
		k = l1
		l = b
		n = aE
		o = c3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = R
	bs = Fn9437(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bs
	jA = 1404
	if bs == 0 {
		j = l0
		k = l1
		l = b
		n = jA
		o = c3
		goto b
	}
	bt = Fn9418(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bt
	if bt == 0 {
		j = l0
		k = l1
		l = b
		n = jA
		o = c3
		goto b
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < vQ {
		goto aZ
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = vR
	if vR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aZ:
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[38])))
	jB = m.Env.PyUnicode_Join(m, Jf, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jB
	if jB == 0 {
		j = l0
		k = l1
		l = b
		n = jA
		o = c3
		goto b
	}
	vS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < vS {
		fe = jB
		goto eh
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = vT
	if vT != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ei:
	Jg = *(*int32)(unsafe.Add(a, uint32(b)+352))
	fe = Jg
eh:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fe
	vU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = vU
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = vU
	Jh = m.G5
	if fe != Jh {
		a1 = fe
		goto ej
	}
	Ji = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[39])))
	a1 = Jj
ej:
	vV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < vV {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = vV + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a1
	vW = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	vX = Jm + 76
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = vX
	vY = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	vZ = Fn9300(m, b+256, 3, vX, vY<<25>>31+int32(uint32(vY)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = vZ
	if vZ != 0 {
		goto el
	}
	d = l0
	e = l1
	f = b
	g = 1406
	h = 0
	goto a
k:
	d = l0
	e = l1
	f = b
	g = br
	h = 0
	goto a
a0:
	Ia = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[42])))
	Ib = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(Ib)+72))
	if vf == 0 {
		goto em
	}
	Ic = m.T0[vf].(func(*base.Module, int32, int32) int32)(m, a0, ve)
	a = m.M
	jv = Ic
en:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jv
	if jv == 0 {
		goto aO
	}
	vg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vg {
		goto a1
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = vh
	if vh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a1:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = jw
	cU = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+352))
	vi = Fn9253(m, cU, Ie)
	a = m.M
	if jw <= vi {
		goto eo
	}
	jx = 0
	x3 = l0
	x4 = l1
	x5 = b
	x6 = jx
	x7 = 1393
	x8 = jw
	x9 = jx
	de = cU
	ya = jx
	goto aN
a2:
	d = l0
	e = l1
	f = b
	g = 1411
	h = vd
	goto a
u:
	vc = 0
	S = l0
	T = l1
	O = b
	U = fb
	V = fc
	W = vc
	X = fd
	Y = vc
	goto f
v:
	u3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	e8 = *(*int32)(unsafe.Add(a, uint32(u3)))
	H9 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(u3))) = H9
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if e8 == 0 {
		goto V
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < u4 {
		goto V
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = u5
	if u5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
V:
	if fa == 0 {
		goto W
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < u6 {
		goto W
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = u7
	if u7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
W:
	if e9 == 0 {
		goto X
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < u8 {
		goto X
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = u9
	if u9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
X:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+352))
	va = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < va {
		goto a3
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = vb
	if vb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	goto aX
Y:
	js = *(*int32)(unsafe.Add(a, uint32(c)+120))
	uZ = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < uZ {
		u0 = js
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = uZ + 1
	H8 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	u0 = H8
ep:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = u0
	u1 = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < u1 {
		goto v
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = u2
	if u2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
	goto v
a4:
	ib = qw
	D = qx
	bn = qy
a5:
	switch ib {
	case 0:
		goto eq
	default:
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if eT == 0 {
		Z = D
		aa = bn
		goto l
	}
	tS = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < tS {
		Z = D
		aa = bn
		goto l
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = tT
	if tT != 0 {
		Z = D
		aa = bn
		goto l
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	Z = D
	aa = bn
l:
	tU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = tU
	eU = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if eU == tU {
		cN = Z
		aX = aa
		goto w
	}
	tV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < tV {
		cN = Z
		aX = aa
		goto w
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = tW
	if tW != 0 {
		cN = Z
		aX = aa
		goto w
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	cN = Z
	aX = aa
w:
	t2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = t2
	eW = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if eW == t2 {
		goto Z
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < t3 {
		goto Z
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = t4
	if t4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
Z:
	t5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = t5
	eX = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if eX == t5 {
		goto aa
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < t6 {
		goto aa
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = t7
	if t7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
aa:
	t8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	Hz = m.G67
	if t9 == t8 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t9)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Hz)))
	if aY == aD {
		goto ab
	}
	HA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ua = *(*int32)(unsafe.Add(a, uint32(HA)+84))
	if ua&67108864 == 0 {
		goto er
	}
	HB = Fn8965(m, aY, aD)
	a = m.M
	jj = HB
a6:
	if jj == 0 {
		goto x
	}
ab:
	uf = m.G1
	Fn8947(m, uf+10515, aX, uf+918)
	a = m.M
	Fn8948(m, l1, b+360, b+356, b+348)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ug = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < ug {
		jl = jk
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = ug + 1
	HJ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jl = HJ
es:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jl
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	HK = m.G5
	if aZ == HK {
		cO = jl
		goto a7
	}
	uh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < uh {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = uh + 1
et:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jm
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aZ
	eY = m.Env.PyObject_VectorcallMethod(m, HM, b+256, int32(-2147483647), jm)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ui {
		goto a8
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = uj
	if uj != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a8:
	if eY != 0 {
		goto eu
	}
	uH = 1487
	uI = jm
ev:
	cQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cR
	Fn8899(m, cR)
	a = m.M
	Fn8899(m, cR)
	a = m.M
	Fn8899(m, cR)
	a = m.M
	Fn8899(m, uI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cR
	Fn9316(m, cQ, b+320, b+324, b+328)
	a = m.M
	Fn8948(m, cQ, b+308, b+312, b+316)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	uJ = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < uJ {
		goto a9
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = uK
	if uK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
a9:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e6
	HS = *(*int32)(unsafe.Add(a, uint32(b)+320))
	HT = *(*int32)(unsafe.Add(a, uint32(b)+324))
	HU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn8949(m, cQ, HS, HT, HU)
	a = m.M
	HV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	HW = *(*int32)(unsafe.Add(a, uint32(b)+312))
	HX = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn8992(m, cQ, HV, HW, HX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e6
	uQ = cQ
	uR = b + 328
	uS = b + 324
	uT = uH
	uU = b + 320
ew:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(uS))) = jp
	*(*int32)(unsafe.Add(a, uint32(uU))) = jp
	*(*int32)(unsafe.Add(a, uint32(uR))) = jp
	jq = uQ
	uV = uT
ex:
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Fn8949(m, jq, H5, H6, H7)
	a = m.M
	d = l0
	e = jq
	f = b
	g = uV
	h = 0
	goto a
ba:
	qp = 0
	h6 = m.Env.PyList_New(m, qp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h6
	if h6 != 0 {
		goto ey
	}
	d = l0
	e = l1
	f = b
	g = 1463
	h = qp
	goto a
bb:
	nk = l2
	g8 = nj
bc:
	switch g8 {
	case 0:
		goto ez
	default:
	}
	CS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nk
	Fn8899(m, CS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	CT = m.G31
	if b6 == CT {
		goto bd
	}
	CU = m.G30
	if b6 == CU {
		goto bd
	}
	CV = m.G5
	if b6 != CV {
		goto eA
	}
bd:
	CW = m.G31
	ob = base.B2i32(b6 == CW)
eB:
	if ob != 0 {
		goto eC
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b7
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = CY
	CZ = m.G67
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	C1 = Fn8957(m, C0, b+260, -2147483647, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = C1
	C2 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn8899(m, C2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b7
	oc = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if oc != 0 {
		goto eD
	}
	hn = 0
	bF = l0
	dm = l1
	ao = b
	aH = hn
	dn = 1446
	aI = hn
	aJ = hn
	aK = b7
	goto n
be:
	if kr != 0 {
		goto bf
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	y0 = m.G31
	if bJ == y0 {
		goto bg
	}
	y1 = m.G30
	if bJ == y1 {
		goto bg
	}
	y2 = m.G5
	if bJ != y2 {
		goto eE
	}
bg:
	y3 = m.G31
	ku = base.B2i32(bJ == y3)
eF:
	if ku != 0 {
		goto bf
	}
	y4 = m.G1
	bK = 0
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	y6 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[44])))
	kv = Fn9433(m, y5, y6)
	a = m.M
	if bK <= kv {
		goto eG
	}
	d = l0
	e = l1
	f = b
	g = 1412
	h = bK
	goto a
eH:
	qw = 1
	et = yW
	qx = yX
	qy = 1483
	goto a4
bh:
	nj = 1
	goto bb
d1:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	yY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = kq
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = yZ
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yY
	if l2 != 0 {
		bx = l0
		xt = l1
		B = b
		da = c
		db = kq
		goto aW
	}
	xF = l0
	fA = l1
	i = b
	goto aV
d0:
	yS = *(*int32)(unsafe.Add(a, uint32(c)+144))
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = kp
	yT = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = kp
	yU = *(*int32)(unsafe.Add(a, uint32(c)+160))
	yV = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = yS
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = yT
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = yV
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yU
	if l2 != 0 {
		goto Y
	}
	yW = *(*int32)(unsafe.Add(a, uint32(c)+164))
	yX = *(*int32)(unsafe.Add(a, uint32(c)+148))
	goto eH
dZ:
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = yQ
	yR = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = yR
	if l2 != 0 {
		goto eI
	}
	d = l0
	e = l1
	f = b
	g = 1442
	h = kn
	goto a
dY:
	yy = m.G5
	if l2 == yy {
		goto eJ
	}
	ke = 1386
	fL = 0
	if l2 == fL {
		d = l0
		e = l1
		f = b
		g = ke
		h = fL
		goto a
	}
	yz = m.G1
	yA = m.G10
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	m.Env.PyErr_SetString(m, yB, yz+77816)
	a = m.M
	d = l0
	e = l1
	f = b
	g = ke
	h = fL
	goto a
eJ:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+132))
	yC = m.G5
	if dp == yC {
		goto eK
	}
	yD = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[45])))
	yE = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(yE)+72))
	if kg == 0 {
		goto eL
	}
	yF = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, dp, kf)
	a = m.M
	fM = yF
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fM
	if fM != 0 {
		goto eN
	}
	I = l0
	J = l1
	K = b
	L = 1393
	N = 0
	goto e
eK:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yM = m.G31
	if bI == yM {
		goto bi
	}
	yN = m.G30
	if bI == yN {
		goto bi
	}
	yO = m.G5
	if bI != yO {
		goto eO
	}
bi:
	yP = m.G31
	kr = base.B2i32(bI == yP)
	goto be
eL:
	yG = m.Env.PyObject_GetAttr(m, dp, kf)
	a = m.M
	fM = yG
	goto eM
eN:
	kh = m.G1
	yH = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[46])))
	fN = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[47])))
	yI = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, yH, fN, yI)
	a = m.M
	if bH == 0 {
		goto eP
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ki {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ki + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bH
	a0 = bH
	goto a0
eP:
	kj = m.Env.PyErr_Occurred(m)
	a = m.M
	if kj == 0 {
		goto bj
	}
	yJ = m.G11
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	yL = m.Env.PyErr_GivenExceptionMatches(m, kj, yK)
	a = m.M
	if yL != 0 {
		goto eR
	}
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = kk
	d = l0
	e = l1
	f = b
	g = 1393
	h = kk
	goto a
bj:
	fO = Fn8967(m, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fO
	if fO != 0 {
		a0 = fO
		goto a0
	}
	goto aO
eR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
eO:
	kl = 0
	km = m.Env.PyObject_IsTrue(m, bI)
	a = m.M
	if kl <= km {
		kr = km
		goto be
	}
	vd = kl
	goto a2
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l2
	ko = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ko {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ko + 1
	goto bh
bk:
	gY = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gY
	if gY != 0 {
		goto eS
	}
	r = l0
	s = l1
	t = b
	u = 1436
	v = 0
	w = bO
	goto c
bl:
	*(*int32)(unsafe.Add(a, uint32(gX)+16)) = m3
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(m4))) = m5
	*(*int32)(unsafe.Add(a, uint32(m2))) = m5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gX
	goto ba
bf:
	kF = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[46])))
	fZ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[47])))
	zm = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, zl, fZ, zm)
	a = m.M
	if bL == 0 {
		goto eT
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kG {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = kG + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bL
	bM = bL
eV:
	bN = 1415
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[48])))
	kJ = m.Env.PyObject_HasAttrWithError(m, bM, zr)
	a = m.M
	if kJ == -1 {
		br = bN
		goto k
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kK {
		goto bm
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kL
	if kL != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bm:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bO
	if kJ == bO {
		goto bk
	}
	kM = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[46])))
	f1 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[47])))
	zt = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, zs, f1, zt)
	a = m.M
	if bP == 0 {
		goto eW
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kN {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = kN + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bP
	aL = bP
eY:
	zx = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[48])))
	zy = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(zy)+72))
	if kR == 0 {
		goto eZ
	}
	zz = m.T0[kR].(func(*base.Module, int32, int32) int32)(m, aL, kQ)
	a = m.M
	f3 = zz
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = f3
	if f3 == 0 {
		br = bN
		goto k
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kS {
		goto bn
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kT
	if kT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bn:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ds
	zB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+356))
	kU = Fn9253(m, zB, dt)
	a = m.M
	if kU < ds {
		d = l0
		e = l1
		f = b
		g = bN
		h = ds
		goto a
	}
	kV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < kV {
		goto bo
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kW
	if kW != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bo:
	if kU == 0 {
		goto bk
	}
	f4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = f4
	if f4 != 0 {
		goto e1
	}
	d = l0
	e = l1
	f = b
	g = 1416
	h = ds
	goto a
eE:
	ks = 0
	kt = m.Env.PyObject_IsTrue(m, bJ)
	a = m.M
	if kt < ks {
		vd = ks
		goto a2
	}
	ku = kt
	goto eF
eG:
	if kv == 0 {
		goto e2
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a5
	y7 = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = y8
	y9 = m.G25
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	zb = Fn8957(m, za, b+260, -2147483647, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn8899(m, zc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a5
	dq = 1413
	kw = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if kw == a5 {
		j = l0
		k = l1
		l = b
		n = dq
		o = a5
		goto b
	}
	a6 = 0
	Fn8996(m, kw, a6, a6, a6)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(b)+352))
	kx = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < kx {
		a3 = dq
		aG = a6
		goto h
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = ky
	if ky != 0 {
		a3 = dq
		aG = a6
		goto h
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	d = l0
	e = l1
	f = b
	g = dq
	h = a6
	goto a
e2:
	fQ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fQ
	fR = 1414
	if fQ == 0 {
		d = l0
		e = l1
		f = b
		g = fR
		h = bK
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < kz {
		fT = fQ
		kA = fS
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = kz + 1
	zd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ze = *(*int32)(unsafe.Add(a, uint32(b)+352))
	fT = ze
	kA = zd
e3:
	*(*int32)(unsafe.Add(a, uint32(fT)+16)) = kA
	fU = *(*int32)(unsafe.Add(a, uint32(c)+100))
	kB = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < kB {
		fV = fT
		kC = fU
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = kB + 1
	zf = *(*int32)(unsafe.Add(a, uint32(c)+100))
	zg = *(*int32)(unsafe.Add(a, uint32(b)+352))
	fV = zg
	kC = zf
e4:
	*(*int32)(unsafe.Add(a, uint32(fV)+20)) = kC
	dr = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dr
	if dr == 0 {
		d = l0
		e = l1
		f = b
		g = fR
		h = bK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+16)) = fV
	zh = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[50])))
	kD = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < kD {
		kE = fW
		fX = dr
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = kD + 1
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[50])))
	zk = *(*int32)(unsafe.Add(a, uint32(b)+356))
	kE = zj
	fX = zk
e5:
	*(*int32)(unsafe.Add(a, uint32(fX)+20)) = kE
	fY = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fY
	if fY == 0 {
		d = l0
		e = l1
		f = b
		g = fR
		h = bK
		goto a
	}
	gX = fY
	m2 = b + 352
	m3 = fX
	m4 = b + 356
	goto bl
eT:
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto bp
	}
	zn = m.G11
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	zp = m.Env.PyErr_GivenExceptionMatches(m, kH, zo)
	a = m.M
	if zp != 0 {
		goto e6
	}
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = kI
	d = l0
	e = l1
	f = b
	g = 1415
	h = kI
	goto a
bp:
	f0 = Fn8967(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f0
	if f0 != 0 {
		bM = f0
		goto eV
	}
	d = l0
	e = l1
	f = b
	g = 1415
	h = 0
	goto a
e6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
eW:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto bq
	}
	zu = m.G11
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	zw = m.Env.PyErr_GivenExceptionMatches(m, kO, zv)
	a = m.M
	if zw != 0 {
		goto e7
	}
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = kP
	d = l0
	e = l1
	f = b
	g = bN
	h = kP
	goto a
bq:
	f2 = Fn8967(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f2
	if f2 == 0 {
		br = bN
		goto k
	}
	aL = f2
	goto eY
e7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
eZ:
	zA = m.Env.PyObject_GetAttr(m, aL, kQ)
	a = m.M
	f3 = zA
	goto e0
e1:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	kX = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < kX {
		f6 = f4
		kY = f5
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = kX + 1
	zC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	zD = *(*int32)(unsafe.Add(a, uint32(b)+356))
	f6 = zD
	kY = zC
e8:
	*(*int32)(unsafe.Add(a, uint32(f6)+16)) = kY
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	kZ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < kZ {
		a7 = f6
		k0 = f7
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = kZ + 1
	zE = *(*int32)(unsafe.Add(a, uint32(c)+116))
	zF = *(*int32)(unsafe.Add(a, uint32(b)+356))
	a7 = zF
	k0 = zE
e9:
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a7
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k1 {
		du = a7
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = k1 + 1
	zG = *(*int32)(unsafe.Add(a, uint32(b)+356))
	du = zG
fa:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(du)))
	if k3 < 1073741824 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	k6 = k2
fc:
	f8 = k6
fd:
	zH = *(*int32)(unsafe.Add(a, uint32(b)+352))
	a8 = *(*int32)(unsafe.Add(a, uint32(zH+f8<<2+16)))
	k7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k7 {
		k8 = f8
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = k7 + 1
	zI = *(*int32)(unsafe.Add(a, uint32(b)+344))
	k8 = zI
fe:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k8 + 1
	if dv == 0 {
		dw = a8
		goto br
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < k9 {
		dw = a8
		goto br
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = la
	if la != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
ff:
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dw = zJ
br:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	zK = m.G5
	if dw == zK {
		goto fg
	}
	zL = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(zL)+87)))
	if zM&16 == 0 {
		goto fh
	}
fg:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if lb <= 1 {
		f8 = lb
		goto fd
	}
fi:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	lc = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < lc {
		goto bs
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = ld
	if ld != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	zN = m.G31
	if bQ == zN {
		goto bt
	}
	zO = m.G30
	if bQ == zO {
		goto bt
	}
	zP = m.G5
	if bQ != zP {
		goto fj
	}
bt:
	zQ = m.G31
	lk = base.B2i32(bQ == zQ)
fk:
	if lk == 0 {
		goto y
	}
	dy = 0
	zW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	p = Fn9272(m, zW, dy, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = p
	gb = 1420
	if p == dy {
		j = l0
		k = l1
		l = b
		n = gb
		o = dy
		goto b
	}
	ll = 0
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[44])))
	lm = Fn9262(m, p, zY)
	a = m.M
	if lm < ll {
		j = l0
		k = l1
		l = b
		n = gb
		o = ll
		goto b
	}
	if lm == 0 {
		goto fl
	}
	zZ = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[51])))
	if p != ln {
		goto fm
	}
	dz = 0
ac:
	lv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lv {
		goto bu
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lw
	if lw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bu:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dA
	if dz == dA {
		goto y
	}
	Fn8945(m, l1, b+340, b+336, b+332)
	a = m.M
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = lx
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[52])))
	ac = Fn8951(m, Ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ac
	aM = 1422
	if ac == lx {
		mo = dA
		goto bv
	}
	Af = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[53])))
	Ag = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(Ag)+72))
	if lz == 0 {
		goto fn
	}
	Ah = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, ac, ly)
	a = m.M
	gf = Ah
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gf
	if gf == 0 {
		bU = ac
		bV = aM
		bW = dA
		goto o
	}
	lA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lA {
		goto bw
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lB
	if lB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bw:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dB
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[54])))
	ap = Fn8951(m, Ak)
	a = m.M
	if ap == dB {
		gF = dB
		gG = aM
		goto ad
	}
	Al = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[52])))
	Am = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(Am)+72))
	if lD == 0 {
		goto fp
	}
	An = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, ap, lC)
	a = m.M
	ad = An
fq:
	if ad == 0 {
		bU = dB
		bV = aM
		bW = ap
		goto o
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lE {
		goto bx
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lF
	if lF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bx:
	Ap = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	Aq = m.G43
	if Ap == Aq {
		goto fr
	}
	lK = b + 260
	bT = ad
	gi = 0
	lL = -2147483647
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gi
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Ar
	lM = Fn8957(m, bT, lK, lL, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = lM
	Fn8899(m, gi)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lN {
		ae = lM
		goto ft
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lO
	if lO != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
fu:
	As = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ae = As
ft:
	gj = 0
	if ae == gj {
		mo = gj
		goto bv
	}
	At = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[55])))
	Au = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(Au)+72))
	if lQ == 0 {
		goto fv
	}
	Av = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, ae, lP)
	a = m.M
	ba = Av
fw:
	if ba == 0 {
		bU = ae
		bV = aM
		bW = gj
		goto o
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lR {
		goto by
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lS
	if lS != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Ax = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	Ay = m.G43
	if Ax == Ay {
		goto fx
	}
	dC = b + 260
	dD = -2147483647
ae:
	Az = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Az
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ba
	AA = *(*int32)(unsafe.Add(a, uint32(b)+360))
	lX = 0
	AB = Fn8957(m, AA, dC, dD, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = AB
	AC = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn8899(m, AC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lY {
		goto bz
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lZ
	if lZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bz:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+360))
	l3 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < l3 {
		goto bA
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = l4
	if l4 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
bA:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gs
	aN = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if aN == gs {
		gF = gs
		gG = aM
		goto ad
	}
	AD = m.G31
	if aN == AD {
		goto bB
	}
	AE = m.G30
	if aN == AE {
		goto bB
	}
	AF = m.G5
	if aN != AF {
		goto fy
	}
bB:
	AG = m.G31
	dF = aN
	l6 = base.B2i32(aN != AG)
fz:
	l7 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < l7 {
		goto bC
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = l8
	if l8 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bC:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gt
	if l6 != 0 {
		goto bD
	}
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l9
	gu = 1423
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[54])))
	aq = Fn8951(m, AJ)
	a = m.M
	if aq == l9 {
		gF = gt
		gG = gu
		goto ad
	}
	AK = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[56])))
	AL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(AL)+72))
	if mb == 0 {
		goto fA
	}
	AM = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, aq, ma)
	a = m.M
	gv = AM
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gv
	if gv != 0 {
		goto fC
	}
	dK = gt
	bX = gu
	dL = 0
	dM = aq
af:
	bb = 0
	Fn8899(m, bb)
	a = m.M
	Fn8899(m, dL)
	a = m.M
	Fn8899(m, dM)
	a = m.M
	AY = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn8899(m, AY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bb
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn8899(m, AZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bb
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn8899(m, A0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bb
	Fn8899(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bb
	A1 = m.G68
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	A3 = Fn8946(m, l1, A2)
	a = m.M
	if A3 == bb {
		goto fD
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = mp
	if dN == mp {
		goto z
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < mq {
		goto z
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = mr
	if mr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
z:
	By = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+336))
	BA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn8949(m, l1, By, Bz, BA)
	a = m.M
y:
	gO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gO
	if gO != 0 {
		goto fE
	}
	I = l0
	J = l1
	K = b
	L = 1432
	N = 0
	goto e
fj:
	li = 0
	lj = m.Env.PyObject_IsTrue(m, bQ)
	a = m.M
	if li <= lj {
		lk = lj
		goto fk
	}
	d = l0
	e = l1
	f = b
	g = 1420
	h = li
	goto a
fh:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a9
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = zS
	zT = m.G10
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	zV = Fn8957(m, zU, b+260, -2147483647, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = zV
	Fn8899(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = a9
	le = 1418
	lf = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if lf == a9 {
		j = l0
		k = l1
		l = b
		n = le
		o = a9
		goto b
	}
	dx = 0
	Fn8996(m, lf, dx, dx, dx)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(b)+356))
	lg = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < lg {
		goto bE
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = lh
	if lh != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	d = l0
	e = l1
	f = b
	g = le
	h = dx
	goto a
fb:
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = k4
	if k4 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if 1 < k5 {
		goto fi
	}
	k6 = k5
	goto fc
o:
	dK = bU
	bX = bV
	dL = bW
	dM = 0
	goto af
bv:
	bU = 0
	bV = aM
	bW = mo
	goto o
ad:
	bU = gF
	bV = gG
	bW = 0
	goto o
fl:
	mm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mm {
		goto bF
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mn
	if mn != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	goto y
fm:
	z0 = m.G5
	if p == z0 {
		dz = 1
		goto ac
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z2 = m.G17
	if z1 != z2 {
		goto fG
	}
	gc = 1
	z3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if z3 != gc {
		ge = gc
		goto bG
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gd = bR & 32
	lo = int32(uint32(bR)>>2) & 7
	if lo == 1 {
		goto fH
	}
	if lo != 2 {
		goto fI
	}
	if gd == 0 {
		goto fJ
	}
	if bR&64 != 0 {
		goto fK
	}
	lp = 28
fL:
	z4 = int32(*(*uint16)(unsafe.Add(a, uint32(p+lp))))
	bS = z4
A:
	if bS != 0 {
		ge = gc
		goto bG
	}
	ge = 0
bG:
	dz = ge
	goto ac
fG:
	lt = 0
	Ac = m.Env.PyObject_RichCompare(m, p, ln, int32(3))
	a = m.M
	lu = Fn9258(m, Ac)
	a = m.M
	if lu < lt {
		j = l0
		k = l1
		l = b
		n = gb
		o = lt
		goto b
	}
	dz = lu
	goto ac
fI:
	if gd == 0 {
		goto fM
	}
	if bR&64 != 0 {
		goto fN
	}
	lr = 28
fO:
	ls = p + lr
fP:
	Ab = *(*int32)(unsafe.Add(a, uint32(ls)))
	bS = Ab
	goto A
fJ:
	z8 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	z9 = int32(*(*uint16)(unsafe.Add(a, uint32(z8))))
	bS = z9
	goto A
fH:
	if gd == 0 {
		goto fQ
	}
	if bR&64 != 0 {
		goto fR
	}
	lq = 28
fS:
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+lq))))
	bS = z5
	goto A
fK:
	lp = 20
	goto fL
fQ:
	z6 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(z6))))
	bS = z7
	goto A
fR:
	lq = 20
	goto fS
fM:
	Aa = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ls = Aa
	goto fP
fN:
	lr = 20
	goto fO
fn:
	Ai = m.Env.PyObject_GetAttr(m, ac, ly)
	a = m.M
	gf = Ai
	goto fo
fp:
	Ao = m.Env.PyObject_GetAttr(m, ap, lC)
	a = m.M
	ad = Ao
	goto fq
fr:
	gg = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < lG {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = lG + 1
fT:
	lH = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < lH {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = lH + 1
fU:
	lI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lI {
		goto bH
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lJ
	if lJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bH:
	lK = b + 256
	bT = gg
	gi = gh
	lL = 2
	goto fs
fv:
	Aw = m.Env.PyObject_GetAttr(m, ae, lP)
	a = m.M
	ba = Aw
	goto fw
fx:
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < lT {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = lT + 1
fV:
	lU = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < lU {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = lU + 1
fW:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gm
	gp = 2
	gq = b + 256
	lV = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < lV {
		dC = gq
		dD = gp
		goto ae
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = lW
	if lW != 0 {
		dC = gq
		dD = gp
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
	dC = gq
	dD = gp
	goto ae
fy:
	dE = 0
	l5 = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	if l5 < dE {
		dK = dE
		bX = aM
		dL = dE
		dM = dE
		goto af
	}
	AH = *(*int32)(unsafe.Add(a, uint32(b)+352))
	dF = AH
	l6 = base.B2i32(l5 == 0)
	goto fz
bD:
	AV = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Fn8899(m, AV)
	a = m.M
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gE
	AW = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn8899(m, AW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gE
	AX = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn8899(m, AX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gE
	goto y
fA:
	AN = m.Env.PyObject_GetAttr(m, aq, ma)
	a = m.M
	gv = AN
	goto fB
fC:
	mc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mc {
		goto bI
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = md
	if md != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bI:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+356))
	AO = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	AP = m.G43
	if AO == AP {
		goto fX
	}
	dG = -2147483647
	dH = b + 260
ag:
	AQ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = AQ
	AR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = AR
	gC = 0
	AS = *(*int32)(unsafe.Add(a, uint32(b)+356))
	AT = Fn8957(m, AS, dH, dG, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = AT
	AU = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn8899(m, AU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(b)+356))
	mi = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < mi {
		goto bJ
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = mj
	if mj != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
bJ:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if dJ == dI {
		dK = gC
		bX = gu
		dL = dI
		dM = dI
		goto af
	}
	mk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < mk {
		goto bK
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ml
	if ml != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	goto bD
fX:
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	me = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < me {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = me + 1
fY:
	mf = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < mf {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = mf + 1
fZ:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gy
	gA = 2
	gB = b + 256
	mg = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < mg {
		dG = gA
		dH = gB
		goto ag
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = mh
	if mh != 0 {
		dG = gA
		dH = gB
		goto ag
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
	dG = gA
	dH = gB
	goto ag
fD:
	A4 = m.G67
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = Fn8946(m, l1, A5)
	a = m.M
	if A6 == 0 {
		gM = l1
		mL = bX
		goto f0
	}
	ms = m.G1
	Fn8947(m, ms+10515, bX, ms+918)
	a = m.M
	Fn8948(m, l1, b+352, b+356, b+360)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+356))
	mt = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < mt {
		mu = gH
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = mt + 1
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	mu = A7
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mu
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dO
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[58])))
	ar = Fn8951(m, A9)
	a = m.M
	if ar == dO {
		gJ = dO
		gK = dO
		goto bL
	}
	Ba = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[59])))
	Bb = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(Bb)+72))
	if mw == 0 {
		goto f2
	}
	Bc = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, ar, mv)
	a = m.M
	af = Bc
f3:
	if af != 0 {
		goto f4
	}
	gJ = 0
	gK = ar
bL:
	bZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dR
	Fn8899(m, gK)
	a = m.M
	Fn8899(m, dR)
	a = m.M
	Fn8899(m, dR)
	a = m.M
	Fn8899(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dR
	Fn9316(m, bZ, b+316, b+312, b+308)
	a = m.M
	Fn8948(m, bZ, b+328, b+324, b+320)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mJ = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < mJ {
		goto bM
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = mK
	if mK != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
bM:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aO
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn8949(m, bZ, Bm, Bn, Bo)
	a = m.M
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Bq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Br = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn8992(m, bZ, Bp, Bq, Br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aO
	gM = bZ
	mL = 1428
f0:
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn8949(m, gM, Bs, Bt, Bu)
	a = m.M
	d = l0
	e = gM
	f = b
	g = mL
	h = 0
	goto a
f5:
	mM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < mM {
		goto bN
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mN
	if mN != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bN:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mO = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < mO {
		goto bO
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = mP
	if mP != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bO:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dS
	Bv = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn8899(m, Bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dS
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn8899(m, Bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dS
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn8899(m, Bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dS
	goto z
f2:
	Bd = m.Env.PyObject_GetAttr(m, ar, mv)
	a = m.M
	af = Bd
	goto f3
f4:
	mx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mx {
		goto bP
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = my
	if my != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bP:
	Be = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Bf = m.G43
	if Be == Bf {
		goto f6
	}
	bY = af
	mD = b + 256 | 4
	mE = 0
	mF = -2147483645
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = mE
	Bg = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Bg
	Bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Bh
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Bj
	mG = 0
	dQ = Fn8957(m, bY, mD, mF, mG)
	a = m.M
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+348))
	Fn8899(m, Bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mH {
		goto bQ
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mI
	if mI != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bQ:
	if dQ != 0 {
		goto f5
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+348))
	gJ = Bl
	gK = 0
	goto bL
f6:
	dP = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dP
	gI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < mz {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = mz + 1
f8:
	mA = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < mA {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = mA + 1
f9:
	mB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mB {
		goto bR
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mC
	if mC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bR:
	bY = gI
	mD = b + 256
	mE = dP
	mF = 4
	goto f7
fE:
	gP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < mQ {
		gQ = gO
		mR = gP
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = mQ + 1
	BB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	BC = *(*int32)(unsafe.Add(a, uint32(b)+360))
	gQ = BC
	mR = BB
ga:
	*(*int32)(unsafe.Add(a, uint32(gQ)+16)) = mR
	gR = *(*int32)(unsafe.Add(a, uint32(c)+100))
	mS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < mS {
		mT = gQ
		mU = gR
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = mS + 1
	BD = *(*int32)(unsafe.Add(a, uint32(c)+100))
	BE = *(*int32)(unsafe.Add(a, uint32(b)+360))
	mT = BE
	mU = BD
gb:
	*(*int32)(unsafe.Add(a, uint32(mT)+20)) = mU
	gS = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gS
	mV = 0
	if gS == 0 {
		d = l0
		e = l1
		f = b
		g = 1433
		h = mV
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mW = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < mW {
		gU = gS
		mX = gT
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = mW + 1
	BF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	BG = *(*int32)(unsafe.Add(a, uint32(b)+356))
	gU = BG
	mX = BF
gc:
	*(*int32)(unsafe.Add(a, uint32(gU)+16)) = mX
	gV = *(*int32)(unsafe.Add(a, uint32(c)+116))
	mY = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < mY {
		mZ = gU
		m0 = gV
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = mY + 1
	BH = *(*int32)(unsafe.Add(a, uint32(c)+116))
	BI = *(*int32)(unsafe.Add(a, uint32(b)+356))
	mZ = BI
	m0 = BH
gd:
	*(*int32)(unsafe.Add(a, uint32(mZ)+20)) = m0
	dT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dT
	m1 = 1432
	if dT == 0 {
		d = l0
		e = l1
		f = b
		g = m1
		h = mV
		goto a
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(dT)+16)) = BJ
	BK = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(dT)+20)) = BK
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dU
	gW = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gW
	if gW == dU {
		j = l0
		k = l1
		l = b
		n = m1
		o = dU
		goto b
	}
	BL = *(*int32)(unsafe.Add(a, uint32(b)+352))
	gX = gW
	m2 = b + 356
	m3 = BL
	m4 = b + 352
	goto bl
eS:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gY
	gZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gZ
	m6 = 1437
	if gZ == 0 {
		j = l0
		k = l1
		l = b
		n = m6
		o = bO
		goto b
	}
	BM = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[44])))
	m7 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < m7 {
		g1 = gZ
		m8 = g0
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = m7 + 1
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[44])))
	BP = *(*int32)(unsafe.Add(a, uint32(b)+356))
	g1 = BP
	m8 = BO
ge:
	*(*int32)(unsafe.Add(a, uint32(g1)+16)) = m8
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m9 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < m9 {
		na = g1
		nb = g2
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = m9 + 1
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	BR = *(*int32)(unsafe.Add(a, uint32(b)+356))
	na = BR
	nb = BQ
gf:
	*(*int32)(unsafe.Add(a, uint32(na)+20)) = nb
	g3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g3
	if g3 == 0 {
		j = l0
		k = l1
		l = b
		n = m6
		o = bO
		goto b
	}
	BS = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[61])))
	nc = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < nc {
		nd = g4
		g5 = g3
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = nc + 1
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[61])))
	BV = *(*int32)(unsafe.Add(a, uint32(b)+352))
	nd = BU
	g5 = BV
gg:
	*(*int32)(unsafe.Add(a, uint32(g5)+16)) = nd
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ne = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < ne {
		nf = g6
		g7 = g5
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = ne + 1
	BW = *(*int32)(unsafe.Add(a, uint32(c)+116))
	BX = *(*int32)(unsafe.Add(a, uint32(b)+352))
	nf = BW
	g7 = BX
gh:
	*(*int32)(unsafe.Add(a, uint32(g7)+20)) = nf
	as = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = as
	if as == 0 {
		I = l0
		J = l1
		K = b
		L = 1437
		N = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = g7
	BY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = BY
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = as
	ng = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ng {
		dV = as
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ng + 1
	BZ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	dV = BZ
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	nh = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < nh {
		goto bS
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = ni
	if ni != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bS:
	nj = 0
	goto bb
bT:
	fb = he
	fc = 1443
	fd = ah
	goto u
ah:
	d = l0
	e = l1
	f = b
	g = 1448
	h = 0
	goto a
p:
	qm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qm {
		goto bU
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qn
	if qn != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bU:
	qo = 0
	EF = Fn9329(m)
	a = m.M
	if EF != 0 {
		S = l0
		T = l1
		O = b
		U = bl
		V = ea
		W = aR
		X = bm
		Y = qo
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cn
	EG = m.G1
	EH = m.G25
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	EJ = m.Env.PyErr_Format(m, EI, EG+59132, b+192)
	a = m.M
	S = l0
	T = l1
	O = b
	U = bl
	V = ea
	W = aR
	X = bm
	Y = qo
	goto f
gj:
	pF = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < pF {
		goto bV
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = pG
	if pG != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bV:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hZ
	pH = m.Env.PyList_New(m, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = pH
	if pH != 0 {
		goto gk
	}
	qj = 0
	qk = hZ
gl:
	ql = 0
	S = l0
	T = l1
	O = b
	U = ql
	V = 1455
	W = qj
	X = qk
	Y = ql
	goto f
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
gm:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+352))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if 1 < g9 {
		goto gj
	}
	ag = *(*int32)(unsafe.Add(a, uint32(dW+g9<<2+16)))
	nl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nl {
		nm = g9
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = nl + 1
	B0 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	nm = B0
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = nm + 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ag
	nn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	B1 = m.G21
	if nn == B1 {
		goto gp
	}
	B2 = m.G5
	if ag == B2 {
		goto bW
	}
	no = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(nn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = no + 79163
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = B3
	B4 = m.G10
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	B6 = m.Env.PyErr_Format(m, B5, no+29915, b+240)
	a = m.M
bX:
	d = l0
	e = l1
	f = b
	g = 1437
	h = 0
	goto a
gq:
	Cq = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(Cq)+87)))
	if Cr&4 == 0 {
		goto bY
	}
	he = 0
	nD = m.Env.PyObject_Size(m, b2)
	a = m.M
	if nD == 2 {
		goto gr
	}
	if nD != -1 {
		goto bY
	}
	hf = 0
	S = l0
	T = l1
	O = b
	U = he
	V = 1439
	W = hf
	X = hf
	Y = hf
	goto f
ai:
	if dX != -1 {
		goto bZ
	}
	Cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cn == 0 {
		goto bZ
	}
	r = l0
	s = l1
	t = b
	u = 1437
	v = 0
	w = bc
	goto c
gs:
	Cm = Fn9435(m, b1)
	a = m.M
	dX = Cm
	goto ai
gt:
	Cl = m.Env.PyLong_AsLong(m, b1)
	a = m.M
	dX = Cl
	goto ai
bW:
	Ci = m.G1
	Cj = m.G10
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	m.Env.PyErr_SetString(m, Ck, Ci+81099)
	a = m.M
	goto bX
gp:
	B7 = m.G5
	if ag == B7 {
		goto bW
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if b0 == 2 {
		goto gu
	}
	if b0 < 3 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	B8 = m.G1
	B9 = m.G25
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)))
	Cb = m.Env.PyErr_Format(m, Ca, B8+122481, b+208)
	a = m.M
	goto bX
gu:
	hb = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hb
	ns = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < ns {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = ns + 1
gw:
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	nt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nt {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = nt + 1
gx:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+360))
	nu = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < nu {
		goto b0
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = nv
	if nv != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
b0:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = nw
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Cf = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(Cf)+87)))
	if Cg&1 == nw {
		goto gs
	}
	nx = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if 15 < uint32(nx) {
		goto gt
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	dX = Ch * (1 - nx&3)
	goto ai
gv:
	ha = 0
	np = 1437
	if b0 < ha {
		d = l0
		e = l1
		f = b
		g = np
		h = ha
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b0
	nq = m.G1
	if b0 == 1 {
		goto gy
	}
	nr = 30144
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nq + nr
	Cc = m.G25
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	Ce = m.Env.PyErr_Format(m, Cd, nq+59132, b+224)
	a = m.M
	d = l0
	e = l1
	f = b
	g = np
	h = ha
	goto a
gy:
	nr = 122975
	goto gz
bZ:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+356))
	ny = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < ny {
		goto b1
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = nz
	if nz != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = nA
	if dY == nA {
		b2 = bc
		goto b2
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < nB {
		b2 = bc
		goto b2
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = nC
	if nC != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
gA:
	Co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = Co
b2:
	Cp = m.G5
	if b2 == Cp {
		goto gm
	}
	goto gq
gr:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+128))
	nI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nI {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = nI + 1
gB:
	nJ = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[46])))
	hh = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[47])))
	Cy = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, Cx, hh, Cy)
	a = m.M
	if b4 == 0 {
		goto gC
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nK {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = nK + 1
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b4
	d0 = b4
gE:
	CC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[62])))
	CD = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(CD)+72))
	if nO == 0 {
		goto gF
	}
	CE = m.T0[nO].(func(*base.Module, int32, int32) int32)(m, d0, nN)
	a = m.M
	aP = CE
gG:
	if aP == 0 {
		goto bT
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+356))
	nP = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < nP {
		goto b3
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = nQ
	if nQ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ah
	CG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	CH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = CH
	CI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = CI
	CJ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = CJ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = CG
	CK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = CK
	CL = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = b5
	if b5 != 0 {
		goto gH
	}
	n0 = aP
	n1 = ah
gI:
	S = l0
	T = l1
	O = b
	U = he
	V = 1442
	W = n0
	X = n1
	Y = 0
	goto f
bY:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b3
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Ct
	Cu = m.G10
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)))
	Cw = Fn8957(m, Cv, b+260, -2147483647, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = Cw
	Fn8899(m, b3)
	a = m.M
	nE = 1440
	nF = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if nF == b3 {
		I = l0
		J = l1
		K = b
		L = nE
		N = b3
		goto e
	}
	dZ = 0
	Fn8996(m, nF, dZ, dZ, dZ)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+360))
	nG = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < nG {
		goto b4
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = nH
	if nH != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	I = l0
	J = l1
	K = b
	L = nE
	N = dZ
	goto e
gC:
	nL = m.Env.PyErr_Occurred(m)
	a = m.M
	if nL == 0 {
		goto b5
	}
	Cz = m.G11
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	CB = m.Env.PyErr_GivenExceptionMatches(m, nL, CA)
	a = m.M
	if CB != 0 {
		goto gJ
	}
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = nM
	r = l0
	s = l1
	t = b
	u = 1443
	v = nM
	w = ah
	goto c
b5:
	hi = Fn8967(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hi
	if hi == 0 {
		goto bT
	}
	d0 = hi
	goto gE
gJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
gF:
	CF = m.Env.PyObject_GetAttr(m, d0, nN)
	a = m.M
	aP = CF
	goto gG
gK:
	n2 = Fn9287(m, l0, nZ, b+364)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+360))
	n3 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < n3 {
		goto b6
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = n4
	if n4 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
b6:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = n5
	if n2 == 1 {
		goto gL
	}
	if n2 == 0 {
		goto gM
	}
	I = l0
	J = l1
	K = b
	L = 1442
	N = n5
	goto e
gH:
	nR = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nR {
		nS = b5
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = nR + 1
	CM = *(*int32)(unsafe.Add(a, uint32(b)+356))
	nS = CM
gN:
	CN = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[65])))
	CP = m.Env.PyObject_VectorcallMethod(m, CO, b+256, int32(-2147483646), nS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = CP
	nT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nT {
		goto b7
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nU
	if nU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b7:
	nV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nV {
		goto b8
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nW
	if nW != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b8:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+356))
	nX = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < nX {
		goto b9
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = nY
	if nY != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
b9:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hl
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if nZ != 0 {
		goto gK
	}
	n0 = hl
	n1 = hl
	goto gI
gM:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = n8
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	nk = n8
	g8 = 1
	goto bc
gL:
	CQ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = CQ
	CR = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = CR
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d1 == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < n6 {
		goto aj
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = n7
	if n7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	do = b
	goto t
eC:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	of = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	C3 = m.G20
	if of == C3 {
		goto gO
	}
	C4 = m.G21
	if of != C4 {
		goto gP
	}
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b8
	og = 0
	oh = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < oh {
		hq = og
		d3 = og
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = oh + 1
	oi = 0
	hq = oi
	d3 = oi
ca:
	aQ = hq
gQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if d3 != 0 {
		goto gR
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	C7 = m.G20
	ok = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if C6 != C7 {
		goto gS
	}
	if ok <= aQ {
		goto B
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(C8+aQ<<2)))
	ol = *(*int32)(unsafe.Add(a, uint32(hr)))
	if ol < 1073741824 {
		ht = hr
		on = ol
		goto cb
	}
	d4 = hr
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d4
	y = d4
	or = aQ + 1
gT:
	os = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Dc = m.G21
	if os == Dc {
		goto gU
	}
	Dd = m.G20
	if os != Dd {
		goto gV
	}
	ot = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ot != 5 {
		ca = ot
		goto cd
	}
	ou = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < ov {
		hx = ou
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = ov + 1
	De = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hx = De
gW:
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < ow {
		hz = hx
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = ow + 1
	Df = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hz = Df
gX:
	d5 = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	ox = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ox {
		hA = hz
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = ox + 1
	Dg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hA = Dg
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = d5
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	oy = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < oy {
		oz = hA
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = oy + 1
	Dh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	oz = Dh
gZ:
	d6 = *(*int32)(unsafe.Add(a, uint32(oz)+16))
	oA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < oA {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = oA + 1
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d6
	hD = d6
	hE = hw
	hF = hy
	hG = hB
	hH = d5
ce:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+356))
	oK = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < oK {
		goto cf
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = oL
	if oL != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	eb = hD
	ec = hE
	ed = hF
	ee = hG
	ef = hH
ak:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ec
	if eg == 0 {
		goto al
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < oS {
		goto al
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = oT
	if oT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
al:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ed
	if eh == 0 {
		goto am
	}
	oU = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < oU {
		goto am
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = oV
	if oV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
am:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ef
	if ei == 0 {
		goto an
	}
	oW = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < oW {
		goto an
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = oX
	if oX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
an:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	oY = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < oY {
		goto cg
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = oZ
	if oZ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
cg:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eb
	if ej == 0 {
		goto ao
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < o0 {
		goto ao
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = o1
	if o1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
ao:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = o2
	hM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hM
	if hM != 0 {
		goto g1
	}
	d = l0
	e = l1
	f = b
	g = 1449
	h = o2
	goto a
eD:
	d2 = 0
	Fn8996(m, oc, d2, d2, d2)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+360))
	od = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < od {
		goto ch
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = oe
	if oe != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	I = l0
	J = l1
	K = b
	L = 1446
	N = d2
	goto e
g2:
	d = l0
	e = l1
	f = b
	g = 1445
	h = n9
	goto a
eA:
	n9 = 0
	oa = m.Env.PyObject_IsTrue(m, b6)
	a = m.M
	if oa < n9 {
		goto g2
	}
	ob = oa
	goto eB
gP:
	hp = m.Env.PyObject_GetIter(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hp
	if hp == 0 {
		I = l0
		J = l1
		K = b
		L = 1448
		N = 0
		goto e
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(C5)+112))
	if oj == 0 {
		goto ah
	}
	hq = -1
	d3 = oj
	goto ca
B:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+360))
	op = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < op {
		goto ci
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = oq
	if oq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ci:
	g8 = 0
	goto bc
gR:
	hu = m.T0[d3].(func(*base.Module, int32) int32)(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hu
	if hu != 0 {
		y = hu
		or = aQ
		goto gT
	}
	oo = m.Env.PyErr_Occurred(m)
	a = m.M
	if oo == 0 {
		goto B
	}
	C9 = m.G22
	Da = *(*int32)(unsafe.Add(a, uint32(C9)))
	Db = Fn8997(m, oo, Da)
	a = m.M
	if Db == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
cb:
	*(*int32)(unsafe.Add(a, uint32(ht))) = on + 1
	d4 = ht
	goto cc
gS:
	if ok <= aQ {
		goto B
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b9+aQ<<2+16)))
	om = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < om {
		d4 = hs
		goto cc
	}
	ht = hs
	on = om
	goto cb
gV:
	ea = 1448
	z = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if z == 0 {
		br = ea
		goto k
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	oM = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < oM {
		goto cj
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = oN
	if oN != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
cj:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = oO
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(Dq)+112))
	aR = m.T0[bd].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aR != 0 {
		goto g3
	}
	oP = 0
	bl = oP
	bm = oO
	cn = Dp + 30144
	co = oP
	goto p
g4:
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	oF = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < oF {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = oF + 1
g5:
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	oG = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < oG {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = oG + 1
g6:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cb
	oH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < oH {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = oH + 1
g7:
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	oI = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < oI {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = oI + 1
g8:
	cc = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cc
	oJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < oJ {
		hD = cc
		hE = d7
		hF = d8
		hG = d9
		hH = cb
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = oJ + 1
	hD = cc
	hE = d7
	hF = d8
	hG = d9
	hH = cb
	goto ce
cd:
	if ca < 6 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 5
	Di = m.G1
	Dj = m.G25
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)))
	Dl = m.Env.PyErr_Format(m, Dk, Di+122481, b+160)
	a = m.M
	goto ah
gU:
	oB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if oB == 5 {
		goto g4
	}
	ca = oB
	goto cd
g9:
	hC = 0
	oC = 1448
	if ca < hC {
		d = l0
		e = l1
		f = b
		g = oC
		h = hC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ca
	oD = m.G1
	if ca == 1 {
		goto ha
	}
	oE = 30144
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = oD + oE
	Dm = m.G25
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	Do = m.Env.PyErr_Format(m, Dn, oD+59132, b+176)
	a = m.M
	d = l0
	e = l1
	f = b
	g = oC
	h = hC
	goto a
ha:
	oE = 122975
	goto hb
g3:
	Dr = m.G1
	hK = 0
	at = m.T0[bd].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if at == 0 {
		bl = hK
		bm = 0
		cn = Dr + 122975
		co = 1
		goto p
	}
	Ds = m.G1
	cd = m.T0[bd].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if cd == 0 {
		bl = hK
		bm = at
		cn = Ds + 30144
		co = 2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cd
	Dt = m.G1
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if be == 0 {
		bl = hK
		bm = at
		cn = Dt + 30144
		co = 3
		goto p
	}
	Du = m.G1
	ce = m.T0[bd].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ce == 0 {
		bl = be
		bm = at
		cn = Du + 30144
		co = 4
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ce
	Dv = m.T0[bd].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	Dw = Fn9332(m, Dv, 5)
	a = m.M
	if !(0 <= Dw) {
		S = l0
		T = l1
		O = b
		U = be
		V = ea
		W = aR
		X = at
		Y = z
		goto f
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oQ {
		eb = ce
		ec = aR
		ed = at
		ee = be
		ef = cd
		goto ak
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oR
	if oR != 0 {
		eb = ce
		ec = aR
		ed = at
		ee = be
		ef = cd
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eb = ce
	ec = aR
	ed = at
	ee = be
	ef = cd
	goto ak
g1:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	o3 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < o3 {
		hO = hM
		o4 = hN
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = o3 + 1
	Dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Dy = *(*int32)(unsafe.Add(a, uint32(b)+356))
	hO = Dy
	o4 = Dx
hc:
	*(*int32)(unsafe.Add(a, uint32(hO)+16)) = o4
	hP = *(*int32)(unsafe.Add(a, uint32(c)+92))
	o5 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < o5 {
		hQ = hO
		o6 = hP
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = o5 + 1
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+92))
	DA = *(*int32)(unsafe.Add(a, uint32(b)+356))
	hQ = DA
	o6 = Dz
hd:
	*(*int32)(unsafe.Add(a, uint32(hQ)+20)) = o6
	ek = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hQ
	if ek == 0 {
		goto ap
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < o7 {
		goto ap
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = o8
	if o8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
ap:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ai
	DB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	DC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	o9 = m.Env.PyDict_Contains(m, DB, DC)
	a = m.M
	if !(ai <= o9) {
		d = l0
		e = l1
		f = b
		g = 1450
		h = ai
		goto a
	}
	if o9 != 0 {
		goto he
	}
	hR = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hR
	pa = 1451
	if hR == 0 {
		d = l0
		e = l1
		f = b
		g = pa
		h = ai
		goto a
	}
	DD = m.G5
	pb = *(*int32)(unsafe.Add(a, uint32(DD)))
	if 1073741823 < pb {
		goto hf
	}
	DE = m.G5
	*(*int32)(unsafe.Add(a, uint32(DE))) = pb + 1
hf:
	DF = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	pc = m.G5
	*(*int32)(unsafe.Add(a, uint32(DF))) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < pd {
		goto hg
	}
	DG = m.G5
	*(*int32)(unsafe.Add(a, uint32(DG))) = pd + 1
hg:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+356))
	DH = *(*int32)(unsafe.Add(a, uint32(pe)+12))
	DI = m.G5
	*(*int32)(unsafe.Add(a, uint32(DH)+4)) = DI
	pf = 0
	DJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	DK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	DL = m.Env.PyDict_SetItem(m, DJ, DK, pe)
	a = m.M
	if DL < pf {
		j = l0
		k = l1
		l = b
		n = pa
		o = pf
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+356))
	pg = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < pg {
		goto ck
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = ph
	if ph != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
he:
	DM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	el = *(*int32)(unsafe.Add(a, uint32(c)+76))
	DN = m.Env.PyDict_GetItemRef(m, DM, el, b+256)
	a = m.M
	if DN != 0 {
		goto q
	}
	DO = *(*int32)(unsafe.Add(a, uint32(el)+4))
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(DO)+87)))
	if DP&4 == 0 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	cf = m.Env.PyTuple_Pack(m, int32(1), b+144)
	a = m.M
	if cf == 0 {
		goto q
	}
	DQ = m.G54
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	m.Env.PyErr_SetObject(m, DR, cf)
	a = m.M
	pi = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < pi {
		goto q
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = pj
	if pj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = P
	bf = 1452
	if P == 0 {
		d = l0
		e = l1
		f = b
		g = bf
		h = ai
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	DU = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bg != DU {
		goto hi
	}
	pk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if -1 < C {
		hT = C
		goto hj
	}
	hT = pk + C
hj:
	if uint32(pk) <= uint32(hT) {
		goto C
	}
	pl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < pl {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = pl + 1
hk:
	DV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	pm = DV + hT<<2
	hU = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = au
	pn = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < pn {
		goto aq
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = po
	if po != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
aq:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	pD = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < pD {
		goto cl
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = pE
	if pE != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	aQ = or
	goto gQ
hh:
	DS = m.G54
	DT = *(*int32)(unsafe.Add(a, uint32(DS)))
	m.Env.PyErr_SetObject(m, DT, el)
	a = m.M
	goto q
g:
	pC = 0
	if Q < pC {
		j = l0
		k = l1
		l = b
		n = bf
		o = pC
		goto b
	}
	goto aq
C:
	ci = m.Env.PyLong_FromSsize_t(m, C)
	a = m.M
	if ci == 0 {
		d = l0
		e = l1
		f = b
		g = bf
		h = ai
		goto a
	}
	hX = m.Env.PyObject_SetItem(m, P, ci, au)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pA {
		Q = hX
		goto g
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pB
	if pB != 0 {
		Q = hX
		goto g
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	Q = hX
	goto g
hi:
	DW = m.G9
	if bg != DW {
		goto hl
	}
	DX = m.G9
	DY = *(*int32)(unsafe.Add(a, uint32(DX)+56))
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)+8))
	cg = m.Env.PyLong_FromSsize_t(m, C)
	a = m.M
	if cg == 0 {
		d = l0
		e = l1
		f = b
		g = bf
		h = ai
		goto a
	}
	hV = m.T0[DZ].(func(*base.Module, int32, int32, int32) int32)(m, P, cg, au)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < pp {
		Q = hV
		goto g
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = pq
	if pq != 0 {
		Q = hV
		goto g
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	Q = hV
	goto g
hl:
	D0 = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	pr = D0 & 96
	if pr == 32 {
		goto ar
	}
	ps = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if ps == 0 {
		goto ar
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+8))
	if pt == 0 {
		goto ar
	}
	ch = m.Env.PyLong_FromSsize_t(m, C)
	a = m.M
	if ch == 0 {
		d = l0
		e = l1
		f = b
		g = bf
		h = ai
		goto a
	}
	hW = m.T0[pt].(func(*base.Module, int32, int32, int32) int32)(m, P, ch, au)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < pu {
		Q = hW
		goto g
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = pv
	if pv != 0 {
		Q = hW
		goto g
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	Q = hW
	goto g
ar:
	em = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	if em == 0 {
		goto cm
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(em)+20))
	if D1 == 0 {
		goto cm
	}
	if -1 < C {
		en = C
		goto as
	}
	pw = *(*int32)(unsafe.Add(a, uint32(em)))
	if pw == 0 {
		en = C
		goto as
	}
	px = m.T0[pw].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if px < 0 {
		goto hm
	}
	en = px + C
as:
	D5 = *(*int32)(unsafe.Add(a, uint32(em)+20))
	D6 = m.T0[D5].(func(*base.Module, int32, int32, int32) int32)(m, P, en, au)
	a = m.M
	Q = D6
	goto g
cm:
	if pr != 32 {
		goto C
	}
	py = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if py == 0 {
		goto C
	}
	pz = *(*int32)(unsafe.Add(a, uint32(py)+8))
	if pz == 0 {
		goto C
	}
	D7 = Fn9436(m, P, pz, C, au)
	a = m.M
	Q = D7
	goto g
hm:
	D2 = m.G44
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)))
	D4 = m.Env.PyErr_ExceptionMatches(m, D3)
	a = m.M
	if D4 == 0 {
		d = l0
		e = l1
		f = b
		g = bf
		h = ai
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	en = C
	goto as
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D8 = m.Env.PyDict_Size(m, eo)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < pI {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = pI + 1
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eo
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn8899(m, D9)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = pJ
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	pK = pJ
ho:
	pL = 1456
	bh = 0
	pM = 1
	Ea = Fn9328(m, pK, D8, b+344, b+356, b+304, pM)
	a = m.M
	switch Ea + pM {
	case 0:
		S = l0
		T = l1
		O = b
		U = bh
		V = pL
		W = bh
		X = bh
		Y = bh
		goto f
	case 1:
		goto hp
	default:
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Eb = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Eb
	if ep == 0 {
		goto at
	}
	pN = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < pN {
		goto at
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = pO
	if pO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
at:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Ec
	pP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = pP
	if eq == pP {
		goto au
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < pQ {
		goto au
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = pR
	if pR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Ed = m.G31
	if cj == Ed {
		goto cn
	}
	Ee = m.G30
	if cj == Ee {
		goto cn
	}
	Ef = m.G5
	if cj != Ef {
		goto hq
	}
cn:
	Eg = m.G31
	p3 = base.B2i32(cj == Eg)
hr:
	if p3 == 0 {
		goto hs
	}
	es = 0
	Er = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = Fn9272(m, Er, es, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bj
	if bj == es {
		p6 = es
		goto co
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < p4 {
		goto cp
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = p5
	if p5 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	Es = m.G5
	if bj == Es {
		goto cq
	}
hs:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Et = m.G31
	if cl == Et {
		goto cr
	}
	Eu = m.G30
	if cl == Eu {
		goto cr
	}
	Ev = m.G5
	if cl != Ev {
		goto ht
	}
cr:
	Ew = m.G31
	p9 = base.B2i32(cl == Ew)
hu:
	if p9 == 0 {
		goto hv
	}
	h2 = 0
	Ex = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = Fn9272(m, Ex, 1, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bk
	if bk == h2 {
		qg = h2
		goto cs
	}
	qa = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < qa {
		goto ct
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = qb
	if qb != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	Ey = m.G5
	if bk == Ey {
		goto cq
	}
hv:
	aj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aj
	if aj == 0 {
		d = l0
		e = l1
		f = b
		g = pL
		h = bh
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	qc = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < qc {
		qd = h3
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = qc + 1
	Ez = *(*int32)(unsafe.Add(a, uint32(c)+72))
	qd = Ez
hw:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = qd
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qe = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < qe {
		qf = h4
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = qe + 1
	EA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qf = EA
hx:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = qf
	cm = *(*int32)(unsafe.Add(a, uint32(b)+352))
	EB = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if EB <= h5 {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = h5 + 1
	EC = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	*(*int32)(unsafe.Add(a, uint32(EC+h5<<2))) = aj
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
cq:
	EE = *(*int32)(unsafe.Add(a, uint32(b)+360))
	pK = EE
	goto ho
hy:
	ED = m.Env.PyList_Append(m, cm, aj)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < qh {
		goto cu
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = qi
	if qi != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cu:
	if ED == 0 {
		goto hz
	}
	qj = bh
	qk = 0
	goto gl
cs:
	r = l0
	s = l1
	t = b
	u = 1458
	v = 0
	w = qg
	goto c
ht:
	p7 = 0
	p8 = m.Env.PyObject_IsTrue(m, cl)
	a = m.M
	if p8 < p7 {
		qg = p7
		goto cs
	}
	p9 = p8
	goto hu
co:
	r = l0
	s = l1
	t = b
	u = 1457
	v = 0
	w = p6
	goto c
hp:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	pU = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < pU {
		goto cv
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = pV
	if pV != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
cv:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi
	pW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = pW
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = pW
	Eh = m.G31
	if bi == Eh {
		goto cw
	}
	Ei = m.G30
	if bi == Ei {
		goto cw
	}
	Ej = m.G5
	if bi != Ej {
		goto hA
	}
cw:
	Ek = m.G31
	pZ = base.B2i32(bi == Ek)
hB:
	if pZ != 0 {
		goto ba
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ck
	El = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Em
	En = m.G25
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	Ep = Fn8957(m, Eo, b+260, -2147483647, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Ep
	Eq = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn8899(m, Eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ck
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if p0 != 0 {
		goto hC
	}
	I = l0
	J = l1
	K = b
	L = 1461
	N = ck
	goto e
hq:
	pS = 0
	pT = m.Env.PyObject_IsTrue(m, cj)
	a = m.M
	if pS <= pT {
		p3 = pT
		goto hr
	}
	p6 = pS
	goto co
hA:
	pX = 0
	pY = m.Env.PyObject_IsTrue(m, bi)
	a = m.M
	if pX <= pY {
		pZ = pY
		goto hB
	}
	d = l0
	e = l1
	f = b
	g = 1460
	h = pX
	goto a
hC:
	er = 0
	Fn8996(m, p0, er, er, er)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	p1 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < p1 {
		goto cx
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = p2
	if p2 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	d = l0
	e = l1
	f = b
	g = 1461
	h = er
	goto a
ey:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h6
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = qq
	cp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qr = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	EK = m.G20
	if qr == EK {
		goto hD
	}
	EL = m.G21
	if qr != EL {
		goto hE
	}
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cp
	qs = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qs {
		h9 = 0
		ia = qq
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = qs + 1
	qt = 0
	h9 = qt
	ia = qt
cy:
	qw = 0
	et = h9
	qx = ia
	qy = x
	goto a4
hE:
	h7 = m.Env.PyObject_GetIter(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h7
	qu = 1466
	h8 = 0
	if h7 == h8 {
		j = l0
		k = l1
		l = b
		n = qu
		o = h8
		goto b
	}
	EM = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(EM)+112))
	if qv == 0 {
		j = l0
		k = l1
		l = b
		n = qu
		o = h8
		goto b
	}
	h9 = qv
	ia = -1
	goto cy
cz:
	e7 = 0
	Fn8996(m, uW, e7, e7, e7)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+352))
	uX = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < uX {
		goto cA
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = uY
	if uY != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	d = l0
	e = l1
	f = b
	g = 1496
	h = e7
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	cN = aS
	aX = jf
	goto w
hF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rl
	t0 = m.G1
	if av != 0 {
		goto hG
	}
	t1 = 30144
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t0 + t1
	Hw = m.G25
	Hx = *(*int32)(unsafe.Add(a, uint32(Hw)))
	Hy = m.Env.PyErr_Format(m, Hx, t0+59132, b+80)
	a = m.M
	fb = av
	fc = ey
	fd = ix
	goto u
D:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+352))
	tX = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < tX {
		goto cB
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = tY
	if tY != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
cB:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Hu = *(*int32)(unsafe.Add(a, uint32(jd)+8))
	if Hu == jc {
		goto hI
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(Hv)))
	tZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < tZ {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = tZ + 1
hJ:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eV
	uW = eV
	goto cz
hK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
eq:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if et != 0 {
		goto hL
	}
	EN = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	EO = m.G20
	qz = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if EN != EO {
		goto hM
	}
	if qz <= D {
		goto D
	}
	EP = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(EP+D<<2)))
	qA = *(*int32)(unsafe.Add(a, uint32(ic)))
	if qA < 1073741824 {
		ie = ic
		qC = qA
		goto cC
	}
	eu = ic
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eu
	ak = eu
	aS = D + 1
hN:
	qD = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	EQ = m.G21
	if qD == EQ {
		goto hO
	}
	ER = m.G20
	if qD != ER {
		goto hP
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if qE != 2 {
		cr = qE
		goto cE
	}
	qF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(qF)))
	qG = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < qG {
		qH = qF
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = qG + 1
	ES = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	qH = ES
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ev
	ih = *(*int32)(unsafe.Add(a, uint32(qH)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < qI {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = qI + 1
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ih
	ik = ev
cF:
	il = *(*int32)(unsafe.Add(a, uint32(b)+360))
	qQ = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < qQ {
		goto cG
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = qR
	if qR != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	A = ik
aw:
	q4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fa = m.G21
	if q4 == Fa {
		goto hS
	}
	Fb = m.G20
	if q4 != Fb {
		goto hT
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if q5 != 2 {
		ct = q5
		goto cH
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < q7 {
		q8 = q6
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = q7 + 1
	Fc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	q8 = Fc
hU:
	iq = *(*int32)(unsafe.Add(a, uint32(q8)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < q9 {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = q9 + 1
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = iq
	it = ip
cI:
	rg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rg {
		goto cJ
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rh
	if rh != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	ez = it
ax:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ez
	rr = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < rr {
		goto cK
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = rs
	if rs != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cK:
	iz = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = Fo
	rt = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < rt {
		goto cL
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = ru
	if ru != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+356))
	rv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Fp = m.G21
	if rv == Fp {
		goto hW
	}
	Fq = m.G20
	if rv != Fq {
		goto hX
	}
	rw = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if rw != 2 {
		cv = rw
		goto cM
	}
	rx = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(rx)))
	ry = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ry {
		rz = rx
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ry + 1
	Fr = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	rz = Fr
hY:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cu
	iA = *(*int32)(unsafe.Add(a, uint32(rz)+4))
	rA = *(*int32)(unsafe.Add(a, uint32(iA)))
	if rA <= 1073741823 {
		iD = iA
		rH = cu
		rI = rA
		goto cN
	}
	iE = iA
	iF = cu
cO:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+356))
	rJ = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < rJ {
		goto cP
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = rK
	if rK != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	eB = iE
	eC = iF
ay:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = eC
	if eD == 0 {
		goto az
	}
	rW = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < rW {
		goto az
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = rX
	if rX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
az:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = eB
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = rY
	if eE == rY {
		goto aA
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < rZ {
		goto aA
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = r0
	if r0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aA:
	FG = m.G5
	r1 = *(*int32)(unsafe.Add(a, uint32(FG)))
	if 1073741823 < r1 {
		goto hZ
	}
	FH = m.G5
	*(*int32)(unsafe.Add(a, uint32(FH))) = r1 + 1
hZ:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	FI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = FI
	r2 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < r2 {
		goto cQ
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = r3
	if r3 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
cQ:
	FJ = m.G5
	r4 = *(*int32)(unsafe.Add(a, uint32(FJ)))
	if 1073741823 < r4 {
		goto h0
	}
	FK = m.G5
	*(*int32)(unsafe.Add(a, uint32(FK))) = r4 + 1
h0:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	FL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = FL
	if eF == 0 {
		goto aB
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < r5 {
		goto aB
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = r6
	if r6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
aB:
	FM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	iL = FM
h1:
	aT = *(*int32)(unsafe.Add(a, uint32(iL)))
	if aT == 0 {
		goto h2
	}
	FN = m.G5
	if aT != FN {
		goto h3
	}
h2:
	r7 = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	if r7 != 0 {
		iL = r7
		goto h1
	}
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iM
	sa = iM
h4:
	sb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = sb
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = sa
	sc = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[46])))
	iO = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[47])))
	FQ = *(*int32)(unsafe.Add(a, uint32(iO)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, FP, iO, FQ)
	a = m.M
	if cy == sb {
		goto h5
	}
	sd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < sd {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = sd + 1
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cy
	aU = cy
h7:
	FU = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[47])))
	FV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	sg = *(*int32)(unsafe.Add(a, uint32(FV)+72))
	if sg == 0 {
		goto h8
	}
	FW = m.T0[sg].(func(*base.Module, int32, int32) int32)(m, aU, sf)
	a = m.M
	H = FW
h9:
	if H != 0 {
		goto ia
	}
	q = 1470
d:
	ib = 1
	D = aS
	bn = q
	goto a5
hP:
	ew = 1465
	E = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	if E == 0 {
		br = ew
		goto k
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+360))
	qS = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < qS {
		goto cR
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = qT
	if qT != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cR:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = in
	E3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	io = *(*int32)(unsafe.Add(a, uint32(E3)+112))
	bo = m.T0[io].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bo
	if bo == in {
		qV = in
		goto ib
	}
	qU = m.T0[io].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = qU
	if qU != 0 {
		goto ic
	}
	qV = 1
ib:
	qW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qW {
		goto cS
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qX
	if qX != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cS:
	qY = 0
	E4 = Fn9329(m)
	a = m.M
	if E4 != 0 {
		d = l0
		e = l1
		f = b
		g = ew
		h = qY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qV
	qZ = m.G1
	if bo != 0 {
		goto id
	}
	q0 = 30144
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qZ + q0
	E5 = m.G25
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	E7 = m.Env.PyErr_Format(m, E6, qZ+59132, b+128)
	a = m.M
	d = l0
	e = l1
	f = b
	g = ew
	h = qY
	goto a
ig:
	cs = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cs
	qO = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < qO {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = qO + 1
ih:
	ij = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ij
	qP = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < qP {
		ik = cs
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = qP + 1
	ik = cs
	goto cF
cE:
	if cr < 3 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	EW = m.G1
	EX = m.G25
	EY = *(*int32)(unsafe.Add(a, uint32(EX)))
	EZ = m.Env.PyErr_Format(m, EY, EW+122481, b+96)
	a = m.M
	d = l0
	e = l1
	f = b
	g = 1465
	h = 0
	goto a
hO:
	qK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if qK == 2 {
		goto ig
	}
	cr = qK
	goto cE
ij:
	qJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qJ == 0 {
		goto D
	}
	ET = m.G22
	EU = *(*int32)(unsafe.Add(a, uint32(ET)))
	EV = Fn8997(m, qJ, EU)
	a = m.M
	if EV != 0 {
		goto hK
	}
	d = l0
	e = l1
	f = b
	g = 1466
	h = 0
	goto a
hL:
	ig = m.T0[et].(func(*base.Module, int32) int32)(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ig
	if ig == 0 {
		goto ij
	}
	ak = ig
	aS = D
	goto hN
cC:
	*(*int32)(unsafe.Add(a, uint32(ie))) = qC + 1
	eu = ie
	goto cD
hM:
	if qz <= D {
		goto D
	}
	id = *(*int32)(unsafe.Add(a, uint32(cq+D<<2+16)))
	qB = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < qB {
		eu = id
		goto cD
	}
	ie = id
	qC = qB
	goto cC
ii:
	ii = 0
	qL = 1465
	if cr < ii {
		d = l0
		e = l1
		f = b
		g = qL
		h = ii
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	qM = m.G1
	if cr == 1 {
		goto ik
	}
	qN = 30144
il:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qM + qN
	E0 = m.G25
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	E2 = m.Env.PyErr_Format(m, E1, qM+59132, b+112)
	a = m.M
	d = l0
	e = l1
	f = b
	g = qL
	h = ii
	goto a
ik:
	qN = 122975
	goto il
ic:
	q1 = 0
	E8 = m.T0[io].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	E9 = Fn9332(m, E8, 2)
	a = m.M
	if E9 < q1 {
		fb = E
		fc = ew
		fd = q1
		goto u
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < q2 {
		A = bo
		goto aw
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = q3
	if q3 != 0 {
		A = bo
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	A = bo
	goto aw
id:
	q0 = 122975
	goto ie
hT:
	ey = 1465
	F = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if F == 0 {
		by = l0
		bz = l1
		bA = b
		bB = ey
		goto j
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ri = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < ri {
		goto cT
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = rj
	if rj != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
cT:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iv
	Fk = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(Fk)+112))
	av = m.T0[iw].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if av == iv {
		rl = iv
		goto im
	}
	rk = m.T0[iw].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = rk
	if rk != 0 {
		goto in
	}
	rl = 1
im:
	rm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < rm {
		goto cU
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = rn
	if rn != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cU:
	ix = 0
	Fl = Fn9329(m)
	a = m.M
	if Fl == ix {
		goto hF
	}
	fb = av
	fc = ey
	fd = ix
	goto u
io:
	ex = *(*int32)(unsafe.Add(a, uint32(A)+16))
	re = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < re {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = re + 1
ip:
	is = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = is
	rf = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < rf {
		it = ex
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = rf + 1
	it = ex
	goto cI
cH:
	if ct < 3 {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	Fd = m.G1
	Fe = m.G25
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	Fg = m.Env.PyErr_Format(m, Ff, Fd+122481, b+48)
	a = m.M
	by = l0
	bz = l1
	bA = b
	bB = 1465
	goto j
hS:
	ra = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ra == 2 {
		goto io
	}
	ct = ra
	goto cH
iq:
	ir = 0
	rb = 1465
	if ct < ir {
		j = l0
		k = l1
		l = b
		n = rb
		o = ir
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	rc = m.G1
	if ct == 1 {
		goto ir
	}
	rd = 30144
is:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rc + rd
	Fh = m.G25
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)))
	Fj = m.Env.PyErr_Format(m, Fi, rc+59132, b+64)
	a = m.M
	r = l0
	s = l1
	t = b
	u = rb
	v = 0
	w = ir
	goto c
ir:
	rd = 122975
	goto is
in:
	ro = 0
	Fm = m.T0[iw].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	Fn = Fn9332(m, Fm, 2)
	a = m.M
	if !(ro <= Fn) {
		S = l0
		T = l1
		O = b
		U = av
		V = ey
		W = 0
		X = F
		Y = ro
		goto f
	}
	rp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < rp {
		ez = av
		goto ax
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = rq
	if rq != 0 {
		ez = av
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ez = av
	goto ax
hX:
	eA = 1466
	G = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if G == 0 {
		by = l0
		bz = l1
		bA = b
		bB = eA
		goto j
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+356))
	rL = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < rL {
		goto cV
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = rM
	if rM != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
cV:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iI
	Fz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(Fz)+112))
	bp = m.T0[iJ].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bp
	if bp == iI {
		rN = iI
		goto it
	}
	cx = m.T0[iJ].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if cx != 0 {
		goto iu
	}
	rN = 1
it:
	rO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < rO {
		goto cW
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = rP
	if rP != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cW:
	rQ = 0
	FA = Fn9329(m)
	a = m.M
	if FA != 0 {
		j = l0
		k = l1
		l = b
		n = eA
		o = rQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rN
	rR = m.G1
	if bp != 0 {
		goto iv
	}
	rS = 30144
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rR + rS
	FB = m.G25
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	FD = m.Env.PyErr_Format(m, FC, rR+59132, b+32)
	a = m.M
	r = l0
	s = l1
	t = b
	u = eA
	v = 0
	w = rQ
	goto c
cN:
	*(*int32)(unsafe.Add(a, uint32(iD))) = rI + 1
	iE = iD
	iF = rH
	goto cO
ix:
	cw = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cw
	rF = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < rF {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = rF + 1
iy:
	iC = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	rG = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741824 <= rG {
		iE = iC
		iF = cw
		goto cO
	}
	iD = iC
	rH = cw
	rI = rG
	goto cN
cM:
	if cv < 3 {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	Fs = m.G1
	Ft = m.G25
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)))
	Fv = m.Env.PyErr_Format(m, Fu, Fs+122481, b)
	a = m.M
	by = l0
	bz = l1
	bA = b
	bB = 1466
	goto j
hW:
	rB = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if rB == 2 {
		goto ix
	}
	cv = rB
	goto cM
iz:
	iB = 0
	rC = 1466
	if cv < iB {
		j = l0
		k = l1
		l = b
		n = rC
		o = iB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cv
	rD = m.G1
	if cv == 1 {
		goto iA
	}
	rE = 30144
iB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rD + rE
	Fw = m.G25
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)))
	Fy = m.Env.PyErr_Format(m, Fx, rD+59132, b+16)
	a = m.M
	r = l0
	s = l1
	t = b
	u = rC
	v = 0
	w = iB
	goto c
iA:
	rE = 122975
	goto iB
iu:
	rT = 0
	FE = m.T0[iJ].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	FF = Fn9332(m, FE, 2)
	a = m.M
	if rT <= FF {
		goto iC
	}
	S = l0
	T = l1
	O = b
	U = cx
	V = eA
	W = 0
	X = G
	Y = rT
	goto f
iv:
	rS = 122975
	goto iw
iC:
	rU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < rU {
		eB = cx
		eC = bp
		goto ay
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = rV
	if rV != 0 {
		eB = cx
		eC = bp
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	eB = cx
	eC = bp
	goto ay
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aT
	r8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < r8 {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = r8 + 1
iD:
	iN = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iN
	r9 = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < r9 {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = r9 + 1
iE:
	FO = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	sa = FO
	goto h4
h8:
	FX = m.Env.PyObject_GetAttr(m, aU, sf)
	a = m.M
	H = FX
	goto h9
iF:
	q = 1470
	goto d
h5:
	se = m.Env.PyErr_Occurred(m)
	a = m.M
	if se == 0 {
		goto cX
	}
	FR = m.G11
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	FT = m.Env.PyErr_GivenExceptionMatches(m, se, FS)
	a = m.M
	if FT != 0 {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	q = 1470
	goto d
cX:
	iP = Fn8967(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iP
	if iP == 0 {
		goto iF
	}
	aU = iP
	goto h7
iG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cX
ia:
	sh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < sh {
		goto cY
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = si
	if si != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cY:
	sj = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[46])))
	iQ = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[47])))
	FZ = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, FY, iQ, FZ)
	a = m.M
	if cz == 0 {
		goto iH
	}
	sk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < sk {
		goto iI
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = sk + 1
iI:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cz
	aV = cz
iJ:
	F3 = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[62])))
	F4 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	sn = *(*int32)(unsafe.Add(a, uint32(F4)+72))
	if sn == 0 {
		goto iK
	}
	F5 = m.T0[sn].(func(*base.Module, int32, int32) int32)(m, aV, sm)
	a = m.M
	eG = F5
iL:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eG
	if eG != 0 {
		goto iM
	}
	aB = H
	aC = 1471
r:
	tQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < tQ {
		q = aC
		goto d
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = tR
	if tR != 0 {
		q = aC
		goto d
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	q = aC
	goto d
iK:
	F6 = m.Env.PyObject_GetAttr(m, aV, sm)
	a = m.M
	eG = F6
	goto iL
iN:
	aB = H
	aC = 1471
	goto r
iH:
	sl = m.Env.PyErr_Occurred(m)
	a = m.M
	if sl == 0 {
		goto cZ
	}
	F0 = m.G11
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)))
	F2 = m.Env.PyErr_GivenExceptionMatches(m, sl, F1)
	a = m.M
	if F2 != 0 {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	aB = H
	aC = 1471
	goto r
cZ:
	iR = Fn8967(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iR
	if iR == 0 {
		goto iN
	}
	aV = iR
	goto iJ
iO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cZ
iM:
	so = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < so {
		goto c0
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = sp
	if sp != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c0:
	F7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	F8 = m.G43
	if F7 == F8 {
		goto iP
	}
	ax = H
	eH = -2147483648
	eI = b + 256 | 4
aC:
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F9
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eG
	Ga = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Ga
	Gb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Gb
	Gc = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cB
	if cB == 0 {
		goto iQ
	}
	su = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < su {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = su + 1
iR:
	Gd = m.Env.PyObject_Vectorcall(m, ax, eI, eH, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = Gd
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if eJ == 0 {
		goto aD
	}
	sv = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < sv {
		goto aD
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = sw
	if sw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(b)+348))
	sx = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < sx {
		goto c1
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = sy
	if sy != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(b)+304))
	sz = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < sz {
		goto c2
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = sA
	if sA != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	sB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < sB {
		goto c3
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = sC
	if sC != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
c3:
	sD = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if sD != 0 {
		goto iS
	}
	Z = aS
	aa = 1470
	goto l
iP:
	iS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iS
	cA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	sq = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < sq {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = sq + 1
iT:
	sr = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < sr {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = sr + 1
iU:
	iT = 1
	iU = b + 256
	ss = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ss {
		ax = cA
		eH = iT
		eI = iU
		goto aC
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = st
	if st != 0 {
		ax = cA
		eH = iT
		eI = iU
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ax = cA
	eH = iT
	eI = iU
	goto aC
iQ:
	aB = ax
	aC = 1470
	goto r
iS:
	iX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < sE {
		goto c4
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = sF
	if sF != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Ge = m.G31
	if cC == Ge {
		goto c5
	}
	Gf = m.G30
	if cC == Gf {
		goto c5
	}
	Gg = m.G5
	if cC != Gg {
		goto iV
	}
c5:
	Gh = m.G31
	sH = base.B2i32(cC == Gh)
iW:
	if sH == 0 {
		goto c6
	}
	sI = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[46])))
	iY = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[68])))
	Gj = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, Gi, iY, Gj)
	a = m.M
	if cD == 0 {
		goto iX
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < sJ {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = sJ + 1
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cD
	ay = cD
iZ:
	Gn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Go = m.G43
	if Gn == Go {
		goto i0
	}
	eK = ay
	az = 0
	eL = -2147483647
	eM = b + 260
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = az
	Gp = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Gp
	sP = 0
	Gq = Fn8957(m, eK, eM, eL, sP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = Gq
	if az == sP {
		goto aF
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < sQ {
		goto aF
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = sR
	if sR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aF:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	sS = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < sS {
		goto c7
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = sT
	if sT != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if eN != 0 {
		goto i1
	}
	Z = aS
	aa = 1473
	goto l
c6:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Gr = m.G31
	if cF == Gr {
		goto c8
	}
	Gs = m.G30
	if cF == Gs {
		goto c8
	}
	Gt = m.G5
	if cF != Gt {
		goto i2
	}
c8:
	Gu = m.G31
	sX = base.B2i32(cF == Gu)
i3:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if sX == 0 {
		cI = aA
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aA
	sY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < sY {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = sY + 1
i5:
	sZ = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[46])))
	i3 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[47])))
	Gw = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, Gv, i3, Gw)
	a = m.M
	if cG == 0 {
		goto i6
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < s0 {
		al = cG
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = s0 + 1
	al = cG
c9:
	GA = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[69])))
	GB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(GB)+72))
	if s4 == 0 {
		goto i7
	}
	GC = m.T0[s4].(func(*base.Module, int32, int32) int32)(m, al, s3)
	a = m.M
	aW = GC
i8:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aW
	s5 = 1476
	if aW == 0 {
		aB = al
		aC = s5
		goto r
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < s6 {
		goto da
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = s7
	if s7 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
da:
	s8 = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[46])))
	i4 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[47])))
	GF = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, GE, i4, GF)
	a = m.M
	if cH == 0 {
		goto i9
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < s9 {
		am = cH
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = s9 + 1
	am = cH
db:
	GJ = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[70])))
	GK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	td = *(*int32)(unsafe.Add(a, uint32(GK)+72))
	if td == 0 {
		goto ja
	}
	GL = m.T0[td].(func(*base.Module, int32, int32) int32)(m, am, tc)
	a = m.M
	i5 = GL
jb:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = i5
	if i5 == 0 {
		aB = am
		aC = s5
		goto r
	}
	te = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < te {
		goto dc
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = tf
	if tf != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aW
	GN = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = GN
	tg = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = GO
	GP = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aA
	GQ = m.Env.PyObject_VectorcallMethod(m, GP, b+256, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = GQ
	th = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < th {
		goto dd
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ti
	if ti != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	tj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < tj {
		goto de
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = tk
	if tk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	tl = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < tl {
		goto df
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = tm
	if tm != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
df:
	tn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = tn
	eO = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if eO == tn {
		jf = 1475
		goto av
	}
	to = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < to {
		goto dg
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = tp
	if tp != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	GR = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cI = GR
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cI
	tq = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < tq {
		tr = cI
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = tq + 1
	GS = *(*int32)(unsafe.Add(a, uint32(b)+356))
	tr = GS
jc:
	GT = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = GT
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = tr
	GU = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[30])))
	ts = 0
	tt = m.Env.PyObject_VectorcallMethod(m, GV, b+256, int32(-2147483646), ts)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = tt
	eP = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if eP == ts {
		cJ = tt
		goto jd
	}
	tu = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < tu {
		goto dh
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = tv
	if tv != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
dh:
	GW = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cJ = GW
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	if cJ != 0 {
		goto je
	}
	q = 1477
	goto d
i0:
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	sL = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < sL {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = sL + 1
jf:
	sM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sM {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = sM + 1
jg:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bq
	i0 = 2
	i1 = b + 256
	sN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < sN {
		eK = bq
		az = cE
		eL = i0
		eM = i1
		goto aE
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = sO
	if sO != 0 {
		eK = bq
		az = cE
		eL = i0
		eM = i1
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	eK = bq
	az = cE
	eL = i0
	eM = i1
	goto aE
jh:
	q = 1473
	goto d
iX:
	sK = m.Env.PyErr_Occurred(m)
	a = m.M
	if sK == 0 {
		goto di
	}
	Gk = m.G11
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)))
	Gm = m.Env.PyErr_GivenExceptionMatches(m, sK, Gl)
	a = m.M
	if Gm != 0 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	q = 1473
	goto d
jj:
	q = 1472
	goto d
iV:
	sG = m.Env.PyObject_IsTrue(m, cC)
	a = m.M
	if sG < 0 {
		goto jj
	}
	sH = sG
	goto iW
di:
	iZ = Fn8967(m, iY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iZ
	if iZ == 0 {
		goto jh
	}
	ay = iZ
	goto iZ
ji:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto di
i1:
	sU = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < sU {
		goto dj
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = sV
	if sV != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	goto c6
i7:
	GD = m.Env.PyObject_GetAttr(m, al, s3)
	a = m.M
	aW = GD
	goto i8
jk:
	q = 1476
	goto d
i6:
	s1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s1 == 0 {
		goto dk
	}
	Gx = m.G11
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	Gz = m.Env.PyErr_GivenExceptionMatches(m, s1, Gy)
	a = m.M
	if Gz != 0 {
		goto jl
	}
	q = 1476
	goto d
jm:
	q = 1474
	goto d
i2:
	sW = m.Env.PyObject_IsTrue(m, cF)
	a = m.M
	if sW < 0 {
		goto jm
	}
	sX = sW
	goto i3
dk:
	s2 = Fn8967(m, i3)
	a = m.M
	if s2 == 0 {
		goto jk
	}
	al = s2
	goto c9
jl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dk
ja:
	GM = m.Env.PyObject_GetAttr(m, am, tc)
	a = m.M
	i5 = GM
	goto jb
jn:
	q = 1476
	goto d
i9:
	ta = m.Env.PyErr_Occurred(m)
	a = m.M
	if ta == 0 {
		goto dl
	}
	GG = m.G11
	GH = *(*int32)(unsafe.Add(a, uint32(GG)))
	GI = m.Env.PyErr_GivenExceptionMatches(m, ta, GH)
	a = m.M
	if GI != 0 {
		goto jo
	}
	q = 1476
	goto d
dl:
	tb = Fn8967(m, i4)
	a = m.M
	if tb == 0 {
		goto jn
	}
	am = tb
	goto db
jo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dl
je:
	tw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < tw {
		goto dm
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = tx
	if tx != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	GX = m.G31
	if cK == GX {
		goto dn
	}
	GY = m.G30
	if cK == GY {
		goto dn
	}
	GZ = m.G5
	if cK != GZ {
		goto jp
	}
dn:
	G2 = m.G31
	tz = base.B2i32(cK == G2)
jq:
	if tz == 0 {
		goto jr
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eQ
	tA = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < tA {
		tB = eQ
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = tA + 1
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	tB = G3
js:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = tB
	G4 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = G4
	G6 = m.G1
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)+uint32(_consts[72])))
	i7 = 0
	G8 = m.Env.PyObject_VectorcallMethod(m, G7, b+256, int32(-2147483646), i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = G8
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn8899(m, Ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = i7
	eR = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if eR == i7 {
		jf = 1480
		goto av
	}
	tC = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < tC {
		goto do
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = tD
	if tD != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
jr:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Hb = m.G31
	if cL == Hb {
		goto dp
	}
	Hc = m.G30
	if cL == Hc {
		goto dp
	}
	Hd = m.G5
	if cL != Hd {
		goto jt
	}
dp:
	He = m.G31
	tF = base.B2i32(cL == He)
ju:
	if tF == 0 {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Hf = m.G31
	if cM == Hf {
		goto dq
	}
	Hg = m.G30
	if cM == Hg {
		goto dq
	}
	Hh = m.G5
	if cM != Hh {
		goto jv
	}
dq:
	Hi = m.G31
	tH = base.B2i32(cM == Hi)
jw:
	if tH != 0 {
		goto Y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eS
	tI = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < tI {
		tJ = eS
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = tI + 1
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+356))
	tJ = Hj
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = tJ
	Hk = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Hk
	Hl = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Hl
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[73])))
	i8 = 0
	Ho = m.Env.PyObject_VectorcallMethod(m, Hn, b+256, int32(-2147483645), i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = Ho
	Hp = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn8899(m, Hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = i8
	tK = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if tK == i8 {
		jf = 1483
		goto av
	}
	tL = Fn9287(m, l0, tK, b+364)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	tM = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < tM {
		goto dr
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = tN
	if tN != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	if tL == 1 {
		goto jy
	}
	if tL != 0 {
		Z = aS
		aa = 1483
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+364))
	tO = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < tO {
		goto ds
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = tP
	if tP != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	goto Y
jy:
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = Hs
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Ht
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aS
	Fn8985(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	do = b
	goto t
jz:
	q = 1482
	goto d
jv:
	tG = m.Env.PyObject_IsTrue(m, cM)
	a = m.M
	if tG < 0 {
		goto jz
	}
	tH = tG
	goto jw
jA:
	q = 1481
	goto d
jt:
	tE = m.Env.PyObject_IsTrue(m, cL)
	a = m.M
	if tE < 0 {
		goto jA
	}
	tF = tE
	goto ju
jB:
	q = 1479
	goto d
jp:
	ty = m.Env.PyObject_IsTrue(m, cK)
	a = m.M
	if ty < 0 {
		goto jB
	}
	tz = ty
	goto jq
hI:
	je = Fn9269(m, jd, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = je
	if je != 0 {
		uW = je
		goto cz
	}
	r = l0
	s = l1
	t = b
	u = 1496
	v = 0
	w = jc
	goto c
hG:
	t1 = 122975
	goto hH
E:
	ib = 0
	D = cN
	bn = aX
	goto a5
x:
	uL = m.G1
	Fn8947(m, uL+10515, aX, uL+918)
	a = m.M
	Fn8948(m, l1, b+348, b+356, b+360)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(c)+132))
	HY = m.G5
	if cS == HY {
		goto dt
	}
	uM = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < uM {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = uM + 1
jC:
	uN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = uN
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cS
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[29])))
	cT = m.Env.PyObject_VectorcallMethod(m, H0, b+256, int32(-2147483647), uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cT
	Fn8899(m, cS)
	a = m.M
	if cT != 0 {
		goto jD
	}
	jq = l1
	uV = 1491
	goto ex
er:
	HC = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	HD = *(*int32)(unsafe.Add(a, uint32(HC)+84))
	if -1 < HD {
		goto F
	}
	if -1 < ua {
		goto F
	}
	HE = *(*int32)(unsafe.Add(a, uint32(aY)+84))
	if HE&1073741824 == 0 {
		goto F
	}
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+87)))
	if HF&64 == 0 {
		goto F
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aY)+172))
	if jg == 0 {
		goto jE
	}
	ub = *(*int32)(unsafe.Add(a, uint32(jg)+8))
	if ub < 1 {
		goto x
	}
	jh = jg + 16
	uc = ub
jF:
	HG = *(*int32)(unsafe.Add(a, uint32(jh)))
	if HG == aD {
		goto ab
	}
	ud = uc + -1
	if ud == 0 {
		goto x
	}
	jh = jh + 4
	uc = ud
	goto jF
F:
	HI = m.Env.PyErr_GivenExceptionMatches(m, aY, aD)
	a = m.M
	jj = HI
	goto a6
jE:
	ji = aY
jG:
	if ji == 0 {
		goto jH
	}
	ue = *(*int32)(unsafe.Add(a, uint32(ji)+128))
	if ue != aD {
		ji = ue
		goto jG
	}
	goto ab
jH:
	HH = m.G14
	jj = base.B2i32(aD == HH)
	goto a6
a7:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	um = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if um <= eZ {
		goto du
	}
	if eZ <= um>>1 {
		goto du
	}
	un = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < un {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = un + 1
jI:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = eZ + 1
	HO = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	*(*int32)(unsafe.Add(a, uint32(HO+eZ<<2))) = cO
jJ:
	jn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	uo = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < uo {
		goto dv
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = up
	if up != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
dv:
	uq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = uq
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if e0 == uq {
		goto aG
	}
	ur = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ur {
		goto aG
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = us
	if us != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
aG:
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ut
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if e1 == ut {
		goto aH
	}
	uu = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < uu {
		goto aH
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = uv
	if uv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
aH:
	uw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = uw
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if e2 == uw {
		goto aI
	}
	ux = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ux {
		goto aI
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = uy
	if uy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
aI:
	uz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	e3 = *(*int32)(unsafe.Add(a, uint32(uz)))
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(uz))) = HQ
	uA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = uA
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if e3 == uA {
		goto aJ
	}
	uB = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < uB {
		goto aJ
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = uC
	if uC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
aJ:
	if e5 == 0 {
		goto aK
	}
	uD = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < uD {
		goto aK
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = uE
	if uE != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
aK:
	if e4 == 0 {
		goto E
	}
	uF = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < uF {
		goto E
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = uG
	if uG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	goto E
eu:
	uk = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < uk {
		goto dw
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = ul
	if ul != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	HN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cO = HN
	goto a7
jK:
	HR = *(*int32)(unsafe.Add(a, uint32(b)+304))
	uH = 1488
	uI = HR
	goto ev
du:
	HP = m.Env.PyList_Append(m, cP, cO)
	a = m.M
	if HP == -1 {
		goto jK
	}
	goto jJ
dt:
	H1 = m.Env.PyThreadState_Get(m)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn8992(m, H1, H2, H3, H4)
	a = m.M
	uQ = l1
	uR = b + 360
	uS = b + 356
	uT = 1492
	uU = b + 348
	goto ew
jD:
	uO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < uO {
		goto dx
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = uP
	if uP != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	goto dt
em:
	Id = m.Env.PyObject_GetAttr(m, a0, ve)
	a = m.M
	jv = Id
	goto en
eo:
	vj = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < vj {
		goto dy
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = vk
	if vk != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	jy = *(*int32)(unsafe.Add(a, uint32(b)+352))
	vl = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < vl {
		goto dz
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = vm
	if vm != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
dz:
	vn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = vn
	if vi == vn {
		goto jL
	}
	vo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = vo
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cV = m.Env.PyObject_Repr(m, Ig)
	a = m.M
	if cV != 0 {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	d = l0
	e = l1
	f = b
	g = 1395
	h = vo
	goto a
jL:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Ik = m.G31
	if cW == Ik {
		goto dA
	}
	Il = m.G30
	if cW == Il {
		goto dA
	}
	Im = m.G5
	if cW != Im {
		goto jN
	}
dA:
	In = m.G31
	vr = base.B2i32(cW == In)
jO:
	if vr != 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Io = m.G31
	if cX == Io {
		goto dB
	}
	Ip = m.G30
	if cX == Ip {
		goto dB
	}
	Iq = m.G5
	if cX != Iq {
		goto jP
	}
dB:
	Ir = m.G31
	vu = base.B2i32(cX == Ir)
jQ:
	if vu != 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Is = m.G31
	if cY == Is {
		goto dC
	}
	It = m.G30
	if cY == It {
		goto dC
	}
	Iu = m.G5
	if cY != Iu {
		goto jR
	}
dC:
	Iv = m.G31
	vx = base.B2i32(cY == Iv)
jS:
	if vx != 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Iw = m.G31
	if cZ == Iw {
		goto dD
	}
	Ix = m.G30
	if cZ == Ix {
		goto dD
	}
	Iy = m.G5
	if cZ != Iy {
		goto jT
	}
dD:
	Iz = m.G31
	vA = base.B2i32(cZ == Iz)
jU:
	if vA != 0 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	IA = m.G31
	if c0 == IA {
		goto dE
	}
	IB = m.G30
	if c0 == IB {
		goto dE
	}
	IC = m.G5
	if c0 != IC {
		goto jV
	}
dE:
	ID = m.G31
	vD = base.B2i32(c0 == ID)
jW:
	if vD != 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	IE = m.G31
	if c1 == IE {
		goto dF
	}
	IF = m.G30
	if c1 == IF {
		goto dF
	}
	IG = m.G5
	if c1 != IG {
		goto jX
	}
dF:
	IH = m.G31
	vG = base.B2i32(c1 == IH)
jY:
	if vG != 0 {
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	II = m.G31
	if c2 == II {
		goto dG
	}
	IJ = m.G30
	if c2 == IJ {
		goto dG
	}
	IK = m.G5
	if c2 != IK {
		goto jZ
	}
dG:
	IL = m.G31
	vJ = base.B2i32(c2 == IL)
j0:
	if vJ == 0 {
		goto ed
	}
m:
	R = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = R
	aE = 1400
	if R != 0 {
		goto eg
	}
	br = aE
	goto k
jM:
	Ih = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[74])))
	Ii = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	Ij = m.G17
	if Ii == Ij {
		*(*int32)(unsafe.Add(a, uint32(b)+356)) = cV
		dd = cV
		goto aQ
	}
	jz = Fn9299(m, cV, Ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = jz
	if jz != 0 {
		dd = jz
		goto aQ
	}
	goto aP
jN:
	vp = 0
	vq = m.Env.PyObject_IsTrue(m, cW)
	a = m.M
	if vq < vp {
		xT = vp
		goto aT
	}
	vr = vq
	goto jO
jP:
	vs = 0
	vt = m.Env.PyObject_IsTrue(m, cX)
	a = m.M
	if vt < vs {
		xT = vs
		goto aT
	}
	vu = vt
	goto jQ
jR:
	vv = 0
	vw = m.Env.PyObject_IsTrue(m, cY)
	a = m.M
	if vw < vv {
		kc = vv
		goto O
	}
	vx = vw
	goto jS
jT:
	vy = 0
	vz = m.Env.PyObject_IsTrue(m, cZ)
	a = m.M
	if vz < vy {
		kc = vy
		goto O
	}
	vA = vz
	goto jU
jV:
	vB = 0
	vC = m.Env.PyObject_IsTrue(m, c0)
	a = m.M
	if vC < vB {
		kc = vB
		goto O
	}
	vD = vC
	goto jW
jX:
	vE = 0
	vF = m.Env.PyObject_IsTrue(m, c1)
	a = m.M
	if vF < vE {
		xS = vE
		goto aU
	}
	vG = vF
	goto jY
jZ:
	vH = 0
	vI = m.Env.PyObject_IsTrue(m, c2)
	a = m.M
	if vI < vH {
		xS = vH
		goto aU
	}
	vJ = vI
	goto j0
el:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+360))
	v0 = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < v0 {
		goto dH
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = v1
	if v1 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
dH:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bu
	Jn = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Jn
	Jo = m.G25
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)))
	Jq = Fn8957(m, Jp, b+300, -2147483647, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Jq
	Fn8899(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bu
	jD = *(*int32)(unsafe.Add(a, uint32(b)+356))
	v2 = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < v2 {
		goto dI
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = v3
	if v3 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
dI:
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = v4
	ff = 1405
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if v5 == v4 {
		j = l0
		k = l1
		l = b
		n = ff
		o = bu
		goto b
	}
	bv = 0
	Fn8996(m, v5, bv, bv, bv)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(b)+352))
	v6 = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < v6 {
		a3 = ff
		aG = bv
		goto h
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = v7
	if v7 != 0 {
		a3 = ff
		aG = bv
		goto h
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	d = l0
	e = l1
	f = b
	g = ff
	h = bv
	goto a
ef:
	wa = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < wa {
		goto dJ
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = wb
	if wb != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	Jx = m.G5
	wc = *(*int32)(unsafe.Add(a, uint32(Jx)))
	if 1073741823 < wc {
		goto j1
	}
	Jy = m.G5
	*(*int32)(unsafe.Add(a, uint32(Jy))) = wc + 1
j1:
	Jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = Jz
	goto aX
eb:
	jH = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	we = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < we {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = we + 1
j2:
	wf = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < wf {
		goto j3
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = wf + 1
j3:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = jI
	jK = 1
	jL = b + 256
	wg = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < wg {
		fi = jL
		fj = jK
		goto T
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = wh
	if wh != 0 {
		fi = jL
		fj = jK
		goto T
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
	fi = jL
	fj = jK
	goto T
ec:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = wn
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fl
	wo = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < wo {
		wp = fl
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = wo + 1
	JG = *(*int32)(unsafe.Add(a, uint32(b)+356))
	wp = JG
j4:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jO
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = wp
	JH = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[75])))
	wq = m.Env.PyObject_VectorcallMethod(m, JI, b+256, int32(-2147483647), jO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = wq
	fm = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if fm == jO {
		fn = wq
		goto j5
	}
	wr = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < wr {
		goto dK
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = ws
	if ws != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
dK:
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	fn = JJ
j5:
	wt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = wt
	if fn == 0 {
		r = l0
		s = l1
		t = b
		u = 1499
		v = 0
		w = wt
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fo
	wu = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < wu {
		wv = fn
		ww = fo
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = wu + 1
	JK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	JL = *(*int32)(unsafe.Add(a, uint32(b)+356))
	wv = JK
	ww = JL
j6:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ww
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = wv
	JM = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = JM
	JN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = JN
	JO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = JO
	JP = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[76])))
	wx = 0
	wy = m.Env.PyObject_VectorcallMethod(m, JQ, b+256, int32(-2147483643), wx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = wy
	fp = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if fp == wx {
		jP = wy
		goto j7
	}
	wz = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < wz {
		goto dL
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = wA
	if wA != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
dL:
	JR = *(*int32)(unsafe.Add(a, uint32(b)+352))
	jP = JR
j7:
	wB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = wB
	if jP == 0 {
		r = l0
		s = l1
		t = b
		u = 1500
		v = 0
		w = wB
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = jP
	wC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = wC
	JS = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[77])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	JT = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(JT)+72))
	if wE == wC {
		goto j8
	}
	JU = m.T0[wE].(func(*base.Module, int32, int32) int32)(m, jQ, wD)
	a = m.M
	an = JU
j9:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = an
	wF = 1502
	if an == 0 {
		by = l0
		bz = l1
		bA = b
		bB = wF
		goto j
	}
	JW = m.G31
	if an == JW {
		goto dM
	}
	JX = m.G30
	if an == JX {
		goto dM
	}
	JY = m.G5
	if an != JY {
		goto ka
	}
dM:
	JZ = m.G31
	fq = an
	wI = base.B2i32(an != JZ)
kb:
	wJ = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < wJ {
		goto dN
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = wK
	if wK != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	if wI != 0 {
		goto dO
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	J1 = m.G31
	if c5 == J1 {
		goto dP
	}
	J2 = m.G30
	if c5 == J2 {
		goto dP
	}
	J3 = m.G5
	if c5 != J3 {
		goto kc
	}
dP:
	J4 = m.G31
	wN = base.B2i32(c5 == J4)
kd:
	if wN == 0 {
		goto ke
	}
	wO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = wO
	J5 = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[58])))
	c6 = Fn8951(m, J6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c6
	if c6 != 0 {
		goto kf
	}
	I = l0
	J = l1
	K = b
	L = 1504
	N = wO
	goto e
j8:
	JV = m.Env.PyObject_GetAttr(m, jQ, wD)
	a = m.M
	an = JV
	goto j9
ka:
	wG = 0
	wH = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if wH < wG {
		j = l0
		k = l1
		l = b
		n = wF
		o = wG
		goto b
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	fq = J0
	wI = base.B2i32(wH == 0)
	goto kb
dO:
	KB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	j4 = KB
kg:
	aF = *(*int32)(unsafe.Add(a, uint32(j4)))
	if aF == 0 {
		goto kh
	}
	KC = m.G5
	if aF != KC {
		goto ki
	}
kh:
	xm = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	if xm != 0 {
		j4 = xm
		goto kg
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c9
	j5 = c9
	j6 = c9
	xp = c9
kj:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = j6
	KE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	xq = Fn9287(m, l0, KE, b+364)
	a = m.M
	if xq == 1 {
		goto d9
	}
	if xq != 0 {
		xF = l0
		fA = l1
		i = b
		goto aV
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	xr = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < xr {
		goto dQ
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = xs
	if xs != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	bx = l0
	xt = l1
	B = b
	da = c
	db = j5
	goto aW
kc:
	wL = 0
	wM = m.Env.PyObject_IsTrue(m, c5)
	a = m.M
	if wL <= wM {
		wN = wM
		goto kd
	}
	r = l0
	s = l1
	t = b
	u = 1503
	v = 0
	w = wL
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	goto dO
dR:
	m.Env.X_Py_Dealloc(m, xl)
	a = m.M
	goto s
ke:
	w6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = w6
	Km = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[58])))
	c7 = Fn8951(m, Kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c7
	if c7 != 0 {
		goto kk
	}
	r = l0
	s = l1
	t = b
	u = 1508
	v = 0
	w = w6
	goto c
kf:
	J7 = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[78])))
	J8 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	wQ = *(*int32)(unsafe.Add(a, uint32(J8)+72))
	if wQ == 0 {
		goto kl
	}
	J9 = m.T0[wQ].(func(*base.Module, int32, int32) int32)(m, c6, wP)
	a = m.M
	ab = J9
km:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ab
	wR = 1504
	if ab == 0 {
		by = l0
		bz = l1
		bA = b
		bB = wR
		goto j
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b)+360))
	wS = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < wS {
		goto dS
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = wT
	if wT != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	Kb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Kc = m.G43
	if Kb == Kc {
		goto kn
	}
	wY = ab
	wZ = -2147483643
	w0 = b + 256 | 4
ko:
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Kd
	Ke = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Ke
	Kf = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Kg
	Kh = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Kh
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Kj
	w1 = 0
	Kk = Fn8957(m, wY, w0, wZ, w1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Kk
	Kl = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn8899(m, Kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = w1
	jT = *(*int32)(unsafe.Add(a, uint32(b)+348))
	w2 = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < w2 {
		goto dT
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = w3
	if w3 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
dT:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jU
	fs = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if fs == jU {
		j = l0
		k = l1
		l = b
		n = wR
		o = jU
		goto b
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < w4 {
		goto s
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = w5
	if w5 == 0 {
		xl = fs
		goto dR
	}
	goto s
kl:
	Ka = m.Env.PyObject_GetAttr(m, c6, wP)
	a = m.M
	ab = Ka
	goto km
kn:
	jS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = jS
	fr = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	wU = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < wU {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = wU + 1
kp:
	wV = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < wV {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = wV + 1
kq:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fr
	wW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < wW {
		goto dU
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = wX
	if wX != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dU:
	wY = fr
	wZ = 6
	w0 = b + 256
	goto ko
kk:
	Ko = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[80])))
	Kp = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	w8 = *(*int32)(unsafe.Add(a, uint32(Kp)+72))
	if w8 == 0 {
		goto kr
	}
	Kq = m.T0[w8].(func(*base.Module, int32, int32) int32)(m, c7, w7)
	a = m.M
	jV = Kq
ks:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jV
	w9 = 1508
	if jV != 0 {
		goto kt
	}
	I = l0
	J = l1
	K = b
	L = w9
	N = 0
	goto e
kr:
	Kr = m.Env.PyObject_GetAttr(m, c7, w7)
	a = m.M
	jV = Kr
	goto ks
kt:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+356))
	xa = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < xa {
		goto dV
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = xb
	if xb != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	jX = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Ks = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	Kt = m.G43
	if Ks == Kt {
		goto ku
	}
	c8 = 0
	ft = -2147483644
	fu = b + 256 | 4
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c8
	Ku = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Ku
	Kv = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Kv
	Kw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Kw
	Kx = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Ky
	Kz = *(*int32)(unsafe.Add(a, uint32(b)+360))
	xg = 0
	KA = Fn8957(m, Kz, fu, ft, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = KA
	Fn8899(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = xg
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	xh = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < xh {
		goto dW
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = xi
	if xi != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
dW:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j3
	fv = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if fv == j3 {
		I = l0
		J = l1
		K = b
		L = w9
		N = j3
		goto e
	}
	xj = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < xj {
		goto s
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = xk
	if xk != 0 {
		goto s
	}
	xl = fv
	goto dR
ku:
	bw = *(*int32)(unsafe.Add(a, uint32(jX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bw
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+8))
	xc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < xc {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = xc + 1
kv:
	xd = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < xd {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = xd + 1
kw:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jY
	j0 = 5
	j1 = b + 256
	xe = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < xe {
		c8 = bw
		ft = j0
		fu = j1
		goto aL
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = xf
	if xf != 0 {
		c8 = bw
		ft = j0
		fu = j1
		goto aL
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
	c8 = bw
	ft = j0
	fu = j1
	goto aL
ki:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aF
	xn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < xn {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = xn + 1
kx:
	fw = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fw
	xo = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < xo {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = xo + 1
ky:
	KD = m.Env.PyException_GetTraceback(m, aF)
	a = m.M
	j5 = fw
	j6 = KD
	xp = aF
	goto kj
d7:
	xI = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < xI {
		goto dX
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = xJ
	if xJ != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
dX:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(i)+356)) = fD
	KN = m.Env.PyThreadState_Get(m)
	a = m.M
	KO = *(*int32)(unsafe.Add(a, uint32(i)+352))
	KP = *(*int32)(unsafe.Add(a, uint32(i)+360))
	KQ = *(*int32)(unsafe.Add(a, uint32(i)+348))
	Fn8992(m, KN, KO, KP, KQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+360)) = fD
	*(*int32)(unsafe.Add(a, uint32(i)+352)) = fD
	*(*int32)(unsafe.Add(a, uint32(i)+348)) = fD
	xK = 1516
	goto d8
}
