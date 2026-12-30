//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p13"
	"unsafe"
)

func Fn262(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var O, Mp, b, qr, qs, Mq, Mr, qt, fb, qu, Ms, aw, qv, qw, Mt, dD int32
	var Mu, Mv, jQ, jR, qx, qy, jS, jT, jU, qz, qA, fc, fd, Mw, Mx, My int32
	var Mz, jV, jW, qB, qC, MA, aZ, jX, MB, qD, MC, MD, ME, MF, MG, MH int32
	var MI, MJ, MK, ML, MM, MN, dE, MO, MP, MQ, qE, MR, qF, fe, qG, qH int32
	var MS, dF, MT, MU, jY, jZ, qI, qJ, j0, j1, j2, qK, qL, ff, fg, MV int32
	var MW, MX, MY, j3, j4, qM, qN, MZ, a0, j5, M0, qO, M1, M2, M3, M4 int32
	var M5, M6, M7, M8, M9, Na, Nb, Nc, dG, Nd, Ne, qP, Nf, qQ, Ng, Nh int32
	var c, Ni, qR, Nj, qS, Nk, qT, Nl, Nm, d, Nn, cm, qU, qV, fh, No int32
	var Np, qW, j6, Nq, dH, l, qX, Nr, qY, Ns, qZ, Nt, Nu, fi, Nv, fj int32
	var q0, q1, Nw, q2, j7, q3, q4, q5, Nx, dI, Ny, Nz, j8, NA, NB, NC int32
	var ND, NE, ax, NF, NG, NH, NI, NJ, j9, q6, q7, NK, q8, q9, NL, ra int32
	var NM, rb, NN, NO, fk, NP, fl, rc, rd, re, NQ, rf, ka, rg, rh, ri int32
	var NR, dJ, NS, NT, kb, NU, NV, NW, NX, NY, ay, rj, NZ, N0, N1, N2 int32
	var N3, kc, rk, rl, N4, rm, rn, kd, fm, N5, ke, a1, N6, ro, dK, rp int32
	var fn, rq, N7, az, ai, aA, rr, N8, N9, kf, kg, rs, rt, kh, ki, kj int32
	var ru, rv, fo, fp, Oa, Ob, Oc, fq, rw, rx, kk, ry, rz, rA, cn, dL int32
	var Od, dM, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, fr, Oe, kl, a2 int32
	var Of, rL, dN, fs, rM, rN, rO, ft, rP, rQ, rR, fu, rS, rT, rU, fv int32
	var rV, rW, rX, fw, rY, rZ, Og, r0, Oh, r1, bP, a3, Oi, r2, Oj, Ok int32
	var Ol, Om, On, km, Oo, r3, r4, kn, Op, r5, ko, r6, Oq, Or, kp, r7 int32
	var fx, r8, Os, aB, aj, aC, r9, Ot, Ou, kq, kr, sa, sb, ks, kt, ku int32
	var sc, sd, fy, fz, Ov, Ow, Ox, fA, se, sf, kv, sg, sh, si, co, Oy int32
	var sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, Oz, kw int32
	var OA, fB, sx, fC, sy, sz, sA, fD, sB, sC, sD, fE, sE, sF, sG, fF int32
	var sH, sI, sJ, fG, sK, sL, OB, sM, OC, sN, fH, fI, bQ, a4, OD, sO int32
	var OE, OF, OG, OH, OI, kx, OJ, sP, sQ, ky, OK, sR, kz, sS, OL, OM int32
	var kA, sT, ON, OO, OP, sU, OQ, sV, OR, OS, kB, sW, OT, bR, sX, sY int32
	var OU, kC, OV, dO, sZ, s0, OW, OX, OY, s1, bS, fJ, R, s2, s3, kD int32
	var OZ, s4, s5, O0, O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa, fK, Pb int32
	var fL, kE, s6, ak, s7, Pc, Pd, Pe, s8, dP, s9, ta, Pf, Pg, Ph, tb int32
	var Pi, fM, tc, td, te, tf, fN, tg, th, ti, tj, cp, fO, fP, Pj, Pk int32
	var fQ, tk, tl, tm, tn, to, tp, fR, fS, fT, cq, cr, kF, dQ, bT, tq int32
	var tr, fU, ts, tt, tu, tv, tw, fV, tx, ty, kG, tz, aD, Pl, Pm, tA int32
	var tB, kH, tC, dR, tD, kI, tE, cs, kJ, ct, tF, tG, tH, fW, tI, tJ int32
	var tK, tL, tM, tN, cu, fX, fY, Pn, Po, fZ, tO, tP, tQ, tR, tS, tT int32
	var cv, Pp, Pq, Pr, Ps, a5, a6, dS, a7, a8, tU, f0, tV, tW, tX, tY int32
	var dT, tZ, t0, kK, Pt, Pu, kL, kM, t1, t2, kN, kO, kP, t3, t4, f1 int32
	var f2, Pv, Pw, Px, Py, f3, t5, t6, kQ, t7, t8, kR, t9, ua, ub, Pz int32
	var f4, kS, kT, uc, ud, ue, uf, f5, PA, kU, ug, f6, uh, S, ui, PB int32
	var kV, PC, dU, uj, uk, PD, PE, PF, ul, bU, um, f7, un, uo, bV, kW int32
	var PG, up, PH, PI, PJ, PK, PL, PM, PN, PO, PP, PQ, PR, PS, dV, a9 int32
	var kX, uq, ur, us, PT, PU, PV, ut, uu, uv, uw, ux, PW, PX, PY, PZ int32
	var uy, uz, kY, uA, uB, f8, f9, uC, uD, uE, uF, cw, ga, gb, P0, P1 int32
	var gc, uG, uH, uI, uJ, uK, uL, dW, aE, cx, aF, dX, bW, uM, uN, gd int32
	var uO, uP, uQ, uR, uS, ge, uT, uU, kZ, uV, aG, P2, P3, uW, uX, k0 int32
	var uY, dY, uZ, k1, u0, k2, cy, cz, u1, u2, u3, gf, u4, u5, u6, u7 int32
	var u8, u9, cA, gg, gh, P4, P5, gi, va, vb, vc, vd, ve, vf, cB, P6 int32
	var P7, P8, P9, ba, bb, dZ, bc, bd, vg, gj, vh, vi, vj, vk, d0, vl int32
	var vm, cC, cD, cE, k3, X, Qa, bX, vn, Qb, Qc, vo, vp, Qd, d1, k4 int32
	var Qe, Qf, k5, k6, vq, vr, k7, k8, k9, vs, vt, gk, gl, Qg, Qh, Qi int32
	var Qj, Qk, Ql, vu, la, vv, vw, Qm, vx, gm, lb, vy, vz, vA, Qn, Qo int32
	var Qp, vB, Qq, vC, Qr, Qs, bY, Qt, vD, vE, lc, vF, Qu, vG, gn, Qv int32
	var vH, Qw, vI, Qx, Qy, gp, Qz, vJ, gq, QA, QB, QC, QD, vK, aH, ld int32
	var vL, vM, vN, QE, d2, QF, QG, QH, QI, le, QJ, vO, vP, vQ, vR, vS int32
	var QK, vT, QL, QM, QN, vU, vV, QO, bZ, vW, vX, vY, vZ, lf, gr, QP int32
	var lg, be, QQ, v0, d3, v1, gs, v2, QR, al, aI, aJ, v3, QS, QT, lh int32
	var li, v4, v5, lj, lk, ll, v6, v7, gt, gu, QU, QV, QW, gv, v8, v9 int32
	var lm, wa, wb, wc, cF, d4, QX, d5, wd, we, wf, wg, wh, wi, wj, wk int32
	var wl, wm, gw, QY, ln, bf, QZ, wn, d6, gx, wo, wp, wq, gy, wr, ws int32
	var wt, gz, wu, wv, ww, gA, wx, wy, wz, gB, wA, wB, Q0, wC, Q1, wD int32
	var b0, bg, Q2, wE, Q3, Q4, Q5, Q6, Q7, lo, Q8, wF, wG, lp, Q9, wH int32
	var lq, wI, Ra, Rb, lr, wJ, gC, wK, Rc, am, aK, aL, wL, Rd, Re, ls int32
	var lt, wM, wN, lu, lv, lw, wO, wP, gD, gE, Rf, Rg, Rh, gF, wQ, wR int32
	var lx, wS, wT, wU, cG, Ri, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4 int32
	var w5, w6, w7, w8, Rj, ly, Rk, gG, w9, gH, xa, xb, xc, gI, xd, xe int32
	var xf, gJ, xg, xh, xi, gK, xj, xk, xl, gL, xm, xn, Rl, xo, Rm, xp int32
	var gM, gN, b1, bh, Rn, xq, Ro, Rp, Rq, Rr, Rs, lz, Rt, xr, xs, lA int32
	var Ru, xt, lB, xu, Rv, Rw, lC, xv, Rx, Ry, Rz, xw, RA, xx, RB, RC int32
	var lD, xy, gO, xz, P, xA, RD, lE, RE, d7, xB, xC, RF, RG, RH, lF int32
	var xD, xE, gP, Y, lG, xF, xG, lH, RI, xH, RJ, RK, RL, RM, RN, RO int32
	var RP, RQ, RR, RS, RT, gQ, xI, xJ, lI, xK, RU, RV, RW, xL, d8, lJ int32
	var xM, xN, xO, RX, RY, RZ, xP, xQ, xR, xS, gR, xT, xU, xV, gS, R0 int32
	var R1, R2, R3, xW, xX, xY, xZ, aM, cH, aN, d9, b2, x0, x1, gT, x2 int32
	var x3, x4, gU, x5, x6, x7, x8, x9, ya, aO, lK, R4, yb, yc, lL, yd int32
	var ea, ye, lM, yf, cI, cJ, lN, yg, yh, yi, gV, yj, yk, yl, ym, yn int32
	var yo, cK, gW, gX, R5, R6, gY, yp, yq, yr, ys, yt, yu, cL, R7, R8 int32
	var R9, Sa, bi, bj, bk, bl, eb, yv, gZ, yw, yx, yy, yz, ec, yA, yB int32
	var lO, Sb, Sc, lP, lQ, yC, yD, lR, lS, lT, yE, yF, g0, g1, Sd, Se int32
	var Sf, Sg, g2, yG, yH, lU, yI, yJ, lV, yK, yL, yM, Sh, g3, yN, yO int32
	var yP, lW, Si, lX, yQ, Sj, b3, yR, yS, Sk, lY, Sl, ed, yT, yU, Sm int32
	var Sn, So, yV, b4, g4, T, yW, yX, lZ, Sp, yY, yZ, Sq, Sr, Ss, St int32
	var Su, Sv, Sw, Sx, Sy, Sz, SA, g5, SB, l8, g6, y0, an, y1, SC, SD int32
	var SE, y2, ee, y3, y4, SF, SG, SH, y5, SI, g7, y6, y7, y8, y9, g8 int32
	var za, zb, zc, zd, cM, g9, ha, SJ, SK, hb, ze, zf, zg, zh, zi, zj int32
	var hc, hd, he, cN, cO, l9, ef, b5, zk, zl, hf, zm, zn, zo, hg, zp int32
	var zq, zr, zs, zt, zu, aP, SL, SM, zv, zw, zx, ma, zy, eg, zz, mb int32
	var zA, cP, cQ, mc, zB, zC, zD, hh, zE, zF, zG, zH, zI, zJ, cR, hi int32
	var hj, SN, SO, hk, zK, zL, zM, zN, zO, zP, cS, SP, SQ, SR, SS, bm int32
	var bn, bo, bp, eh, zQ, hl, zR, zS, zT, zU, ei, zV, zW, ab, ac, ad int32
	var md, hm, me, ST, SU, zX, SV, SW, zY, zZ, z0, z1, z2, z3, z4, z5 int32
	var z6, mf, z7, z8, mg, SX, SY, mh, mi, z9, Aa, mj, mk, ml, Ab, Ac int32
	var hn, ho, SZ, S0, S1, S2, S3, mm, Ad, Ae, Af, mn, Ag, Ah, S4, Ai int32
	var hp, mo, Aj, Ak, Al, S5, mp, ej, ek, el, em, en, eo, ep, mq, mr int32
	var ms, mt, mu, Am, S6, S7, An, Ao, mv, Ap, S8, mw, mx, Aq, S9, Ar int32
	var my, As, At, eq, Au, Ta, Tb, Tc, Td, mz, Av, mA, Aw, Te, Tf, Tg int32
	var mB, Ax, mC, Ay, mD, Az, Th, hq, U, Ti, hr, AA, Tj, AB, Tk, AC int32
	var Tl, Tm, AD, Tn, To, AE, AF, e, hs, f, AG, AH, ht, g, AI, Tp int32
	var Tq, AJ, AK, Tr, er, mE, Ts, Tt, mF, mG, AL, AM, mH, mI, mJ, AN int32
	var AO, hu, hv, Tu, Tv, Tw, Tx, Ty, Tz, AP, mK, AQ, AR, TA, AS, hw int32
	var mL, AT, AU, TB, TC, TD, AV, TE, AW, TF, TG, b6, TH, AX, AY, es int32
	var AZ, TI, A0, hx, TJ, A1, TK, A2, TL, TM, bq, TN, TO, hy, mM, TP int32
	var TQ, TR, TS, A3, TT, TU, A4, TV, A5, TW, TX, hz, TY, A6, A7, A8 int32
	var TZ, A9, mN, Ba, Bb, Bc, hA, hB, T1, mO, br, T2, Bd, et, Be, hC int32
	var Bf, T3, ao, aQ, aR, Bg, T4, T5, mP, mQ, Bh, Bi, mR, mS, mT, Bj int32
	var Bk, hD, hE, T6, T7, T8, hF, Bl, Bm, mU, Bn, Bo, Bp, cT, T9, Bq int32
	var Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, hG, Ua, mV, bs, Ub, BA, eu int32
	var hH, BB, BC, BD, hI, BE, BF, BG, hJ, BH, BI, BJ, hK, BK, BL, BM int32
	var hL, BN, BO, Uc, BP, Ud, BQ, hM, hN, b7, bt, Ue, BR, Uf, Ug, Uh int32
	var Ui, Uj, mW, Uk, BS, BT, mX, Ul, BU, mY, BV, Um, Un, mZ, BW, hO int32
	var BX, Uo, ev, hP, hQ, BY, Up, Uq, m0, m1, BZ, B0, m2, m3, m4, B1 int32
	var B2, hR, hS, Ur, Us, Ut, hT, B3, B4, m5, B5, B6, hU, B7, B8, B9 int32
	var Ca, Uu, Uv, m6, m7, Cb, Cc, m8, m9, na, Cd, Ce, hV, hW, Uw, Ux int32
	var Uy, hX, Cf, Cg, nb, Ch, Ci, hY, Cj, Ck, cU, Cl, Cm, Uz, Cn, Co int32
	var nc, UA, UB, nd, ne, Cp, Cq, nf, ng, nh, Cr, Cs, hZ, h0, UC, UD int32
	var UE, UF, UG, ni, Ct, Cu, nj, Cv, Cw, Cx, UH, h1, Cy, Cz, CA, CB int32
	var UI, nk, UJ, h2, CC, CD, UK, UL, UM, CE, UN, CF, UO, UP, CG, UQ int32
	var CH, UR, US, nl, UT, CI, aS, h3, UU, UV, CJ, UW, CK, nm, UX, UY int32
	var CL, nn, UZ, CM, U0, CN, U1, no, CO, CP, np, CQ, CR, U2, CS, U3 int32
	var U4, U5, U6, U7, nq, U8, CT, U9, nr, Va, ns, CU, nt, Vb, CV, Vc int32
	var Vd, CW, Ve, Vf, Vg, Vh, CX, Vi, CY, Vj, nu, CZ, C0, nv, C1, C2 int32
	var nw, C3, C4, ew, C5, C6, nx, h4, Vk, ny, bu, Vl, C7, ex, C8, h5 int32
	var C9, Vm, b8, bv, b9, Da, Vn, Vo, nz, nA, Db, Dc, nB, nC, nD, Dd int32
	var De, h6, h7, Vp, Vq, Vr, h8, Df, Dg, nE, Dh, Di, Dj, h9, Dk, Dl int32
	var Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Vs, Vt, ia, Dx, Dy int32
	var Dz, ib, DA, DB, DC, ic, DD, DE, DF, id, DG, DH, DI, DJ, Vu, DK int32
	var bw, ap, Vv, DL, Vw, Vx, Vy, Vz, VA, DM, nF, DN, nG, nH, DO, DP int32
	var nI, DQ, VB, ey, DR, VC, nJ, DS, nK, DT, VD, ca, DU, ez, VE, VF int32
	var cV, ie, V, DV, DW, nL, VG, DX, DY, VH, VI, VJ, VK, VL, VM, VN int32
	var VO, VP, VQ, VR, ig, VS, nM, ih, DZ, aq, D0, VT, VU, VV, D1, D2 int32
	var eA, D3, D4, VW, VX, VY, nN, VZ, V0, D5, D6, D7, ii, D8, D9, eB int32
	var V1, V2, V3, V4, Ea, Eb, eC, eD, eE, ij, bx, V5, V6, Ec, Ed, V7 int32
	var V8, V9, Wa, Wb, Wc, cW, Wd, We, Wf, cX, cY, cZ, nO, Ee, ik, Ef int32
	var Eg, Eh, Ei, Wg, il, Wh, Ej, Ek, Wi, Wj, nP, nQ, El, Em, nR, nS int32
	var nT, En, Eo, im, in, Wk, Wl, Wm, Wn, Wo, io, Ep, Eq, Er, nU, Es int32
	var Et, Wp, ip, Eu, Ev, nV, Ew, Ex, Wq, Ey, Ez, nW, Wr, Ws, nX, nY int32
	var EA, EB, nZ, n0, n1, EC, ED, iq, ir, Wt, Wu, Wv, Ww, Wx, n2, EE int32
	var EF, n3, EG, EH, EI, Wy, is, EJ, EK, EL, it, iu, iv, iw, ix, iy int32
	var h, aT, i, j, k, Wz, n4, WA, WB, EM, iz, EN, EO, WC, EP, n5 int32
	var WD, n6, WE, EQ, WF, ER, WG, WH, iA, WI, WJ, ES, WK, ET, n7, EU int32
	var EV, n8, EW, EX, n9, EY, EZ, WL, E0, by, E1, WM, E2, WN, E3, WO int32
	var WP, bz, WQ, oa, E4, WR, c0, WS, c1, E5, E6, E7, E8, ob, c2, WT int32
	var E9, Fa, WU, WV, WW, oc, c3, WX, Fb, Fc, WY, Fd, WZ, c4, W0, od int32
	var Fe, Ff, Fg, Fh, oe, W1, W2, of, og, Fi, Fj, oh, oi, oj, Fk, Fl int32
	var iB, iC, W3, W4, W5, W6, Fm, Fn, ok, Fo, Fp, Fq, W7, iD, Fr, Fs int32
	var Ft, ol, Fu, W8, W9, Xa, iE, Fv, Fw, Fx, Xb, Fy, om, Xc, Xd, Fz int32
	var iF, FA, FB, Xe, eF, Xf, FC, FD, Xg, FE, on, FF, Xh, Xi, Xj, iG int32
	var FG, FH, Xk, Xl, bA, FI, Xm, Xn, oo, c5, FJ, FK, op, oq, FL, FM int32
	var iH, cb, iI, Xo, Xp, Xq, FN, FO, iJ, FP, FQ, c6, Xr, Xs, Xt, FR int32
	var FS, Xu, FT, FU, aU, Xv, Xw, Xx, Xy, Xz, XA, XB, XC, FV, W, iK int32
	var XD, XE, or, eG, FW, os, FX, FY, cc, ot, XF, FZ, XG, XH, XI, XJ int32
	var XK, XL, XM, XN, XO, XP, XQ, XR, eH, ou, XS, XT, c7, ov, F0, F1 int32
	var ow, ox, oy, F2, F3, iL, iM, eI, XU, XV, XW, oz, F4, F5, F6, oA int32
	var F7, F8, XX, iN, F9, Ga, Gb, XY, XZ, oB, oC, Gc, Gd, oD, oE, oF int32
	var Ge, Gf, iO, iP, X0, X1, X2, X3, oG, Gg, Gh, Gi, iQ, Gj, Gk, eJ int32
	var X4, X5, X6, Gl, X7, X8, X9, bB, Ya, Yb, Yc, Yd, Ye, Yf, Yg, Yh int32
	var Gm, oH, Gn, Yi, cd, Go, eK, Yj, Yk, c8, Gp, Gq, Gr, Gs, ce, oI int32
	var Yl, Gt, Ym, Yn, Yo, Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, eL, bC int32
	var oJ, Gu, Gv, Gw, Gx, Yy, Yz, YA, Gy, Gz, GA, GB, YB, YC, oK, YD int32
	var YE, eM, YF, oL, GC, GD, GE, GF, GG, eN, YG, YH, YI, YJ, c9, da int32
	var iR, aV, YK, YL, YM, GH, GI, YN, YO, YP, YQ, YR, YS, db, GJ, YT int32
	var YU, YV, YW, oM, oN, GK, GL, oO, oP, oQ, GM, GN, iS, iT, YX, YY int32
	var YZ, Y0, GO, oR, GP, GQ, Y1, iU, GR, GS, GT, iV, GU, Y2, Y3, oS int32
	var oT, GV, GW, oU, oV, oW, GX, GY, iW, iX, Y4, Y5, Y6, Y7, oX, GZ int32
	var G2, G3, iY, G4, G6, dc, Y8, Y9, Za, G7, G8, Zb, dd, G9, Zc, bD int32
	var Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Ha, oY, Hb, Zl, cf, Hc, Zm, Zn int32
	var oZ, eO, o0, Z, o1, Hd, He, o2, Zo, Hf, Zp, Zq, Zr, Zs, Zt, Zu int32
	var Zv, Zw, Zx, Zy, Zz, iZ, o3, ZA, ZB, o4, o5, Hg, Hh, o6, o7, o8 int32
	var Hi, Hj, i0, i1, ZC, ZD, ZE, ZF, Hk, Hl, o9, Hm, Hn, Ho, ZG, i2 int32
	var Hp, Hq, pa, Hr, Hs, ZH, Ht, Hu, ZI, ZJ, pb, de, Hv, Hw, pc, pd int32
	var Hx, Hy, i3, cg, i4, ZK, ZL, ZM, ZN, pe, Hz, HA, HB, HC, HD, ZO int32
	var i5, HE, HF, pf, HG, HH, ZP, HI, HJ, pg, ZQ, ZR, df, ph, HK, HL int32
	var pi, pj, pk, HM, HN, i6, i7, eP, ZS, ZT, ZU, pl, HO, HP, HQ, pm int32
	var HR, HS, ZV, i8, HT, HU, HV, HW, HX, HY, HZ, H0, pn, H1, ZW, ZX int32
	var ZY, H2, eQ, po, H3, H4, i9, ZZ, Z0, Z1, ja, Z2, H5, H6, H7, H8 int32
	var eR, Z3, Z4, Z5, Z6, dg, dh, jb, eS, Z7, Z8, H9, Ia, Z9, aaa, aab int32
	var aac, aad, aae, di, Ib, aaf, aag, aah, aai, pp, Ic, Id, pq, Ie, aaj, aak int32
	var aal, If, Ig, pr, Ih, Ii, ps, aam, aan, aao, aap, pt, Ij, Ik, Il, jc int32
	var Im, In, eT, aaq, aar, aas, dj, dk, jd, je, aat, aau, aav, Io, Ip, aaw int32
	var aax, aay, aaz, aaA, aaB, dl, Iq, aaC, aaD, aaE, aaF, ch, ci, cj, Ir, jf int32
	var jg, Is, It, Iu, jh, Iv, Iw, Ix, ji, Iy, Iz, IA, jj, IB, IC, ID int32
	var jk, IE, IF, IG, IH, aaG, bE, ar, aaH, II, aaI, aaJ, aaK, aaL, aaM, IJ int32
	var pu, IK, pv, pw, IL, IM, px, IN, aaN, eU, IO, aaO, py, IP, pz, IQ int32
	var jl, IR, ae, eV, aaP, aaQ, dm, IS, IT, IU, ck, pA, aaR, IV, aaS, aaT int32
	var aaU, aaV, aaW, aaX, aaY, aaZ, aa0, aa1, aa2, aa3, eW, bF, pB, IW, IX, IY int32
	var aa4, aa5, aa6, IZ, I0, I1, I2, aa7, I3, aa8, aa9, aba, pC, I4, I5, pD int32
	var jm, I6, I7, eX, abb, abc, abd, abe, I8, I9, eY, eZ, e0, jn, bG, abf int32
	var abg, Ja, Jb, abh, abi, abj, abk, abl, abm, dn, abn, abo, abp, do, dp, dq int32
	var pE, Jc, jo, Jd, Je, Jf, Jg, abq, jp, abr, Jh, Ji, abs, abt, abu, pF int32
	var Jj, jq, Jk, Q, Jl, abv, pG, abw, e1, Jm, Jn, abx, aby, abz, pH, Jo int32
	var Jp, jr, aa, pI, Jq, Jr, pJ, abA, Js, abB, abC, abD, abE, abF, abG, abH int32
	var abI, abJ, abK, abL, js, Jt, Ju, pK, Jv, abM, abN, abO, Jw, e2, pL, Jx int32
	var Jy, Jz, abP, abQ, abR, JA, JB, JC, JD, jt, JE, JF, JG, ju, abS, abT int32
	var abU, abV, JH, JI, JJ, JK, aW, dr, aX, e3, cl, JL, JM, jv, JN, JO int32
	var JP, JQ, JR, jw, JS, JT, pM, JU, aY, abW, abX, JV, JW, pN, JX, e4 int32
	var JY, pO, JZ, ds, dt, pP, J0, J1, J2, jx, J3, J4, J5, J6, J7, J8 int32
	var du, jy, jz, abY, abZ, jA, J9, Ka, Kb, Kc, Kd, Ke, dv, ab0, ab1, ab2 int32
	var ab3, bH, bI, bJ, bK, e5, Kf, jB, Kg, Kh, Ki, Kj, e6, Kk, Kl, Km int32
	var Kn, Ko, jC, ab4, ab5, ab6, ab7, Kp, bL, pQ, pR, ab8, ab9, Kq, aca, acb int32
	var Kr, Ks, Kt, Ku, Kv, Kw, pS, Kx, Ky, Kz, KA, pT, acc, acd, pU, pV int32
	var KB, KC, pW, pX, pY, KD, KE, jD, jE, ace, acf, acg, ach, aci, pZ, KF int32
	var KG, p0, KH, KI, KJ, acj, KK, jF, p1, KL, KM, ack, u, v, w, x int32
	var y, z, A, KN, p2, n, o, p, q, r, s, t, KO, p3, p4, KP int32
	var KQ, acl, p5, acm, KR, acn, aco, acp, p6, p7, bM, bN, bO, as, at, au int32
	var av, KS, KT, KU, KV, KW, KX, p8, KY, KZ, K0, K1, acq, acr, K2, p9 int32
	var K3, K4, K5, qa, acs, act, qb, e7, K6, K7, qc, qd, qe, K8, K9, jG int32
	var e8, jH, acu, acv, acw, qf, La, Lb, Lc, qg, Ld, Le, acx, Lf, jI, qh int32
	var Lg, Lh, acy, qi, Li, Lj, Lk, Ll, acz, acA, Lm, qj, Ln, Lo, acB, acC int32
	var qk, ql, Lp, Lq, Lr, Ls, Lt, Lu, e9, acD, acE, acF, acG, qm, Lv, Lw int32
	var Lx, Ly, Lz, acH, LA, jJ, qn, LB, LC, acI, qo, qp, LD, LE, LF, af int32
	var ag, ah, LG, LH, LI, LJ, LK, LL, fa, E, B, F, G, C, H, D int32
	var I, J, K, L, N, jK, LM, LN, jL, LO, LP, LQ, LR, jM, LS, LT int32
	var jN, LU, LV, jO, LW, LX, LY, LZ, jP, L0, L2, L4, Ma, acJ, dw, qq int32
	var dx, dy, dz, dA, dB, dC, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk int32
	var Ml, Mm, Mn, Mo int32
	_, _, _, _, _, _, _, _, _, _, _, _ = Pk, Po, P1, P5, QN, R6, SK, SO, Tc, Tg, abZ, acp
	O = 0
	Mp = m.G0
	b = Mp - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	qr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < qr {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = qr + 1
hq:
	qs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < qs {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = qs + 1
hr:
	Mq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+64))
	if Mr != 0 {
		goto hs
	}
	qt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qt
	fb = 657
	qu = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[0])))
	aw = Fn883(m, Ms)
	a = m.M
	if aw != 0 {
		goto ht
	}
	af = qt
	ag = fb
	ah = qu + 2447
d:
	LG = 0
	LH = af
	LI = ag
	LJ = LG
	LK = ah
	LL = LG
hu:
	fa = 0
	E = l1
	B = LH
	F = LI
	G = fa
	C = LJ
	H = LK
	D = LL
	I = fa
	J = fa
	K = fa
	L = fa
	N = l2
c:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jK == 0 {
		goto Y
	}
	LM = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < LM {
		goto Y
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = LN
	if LN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
Y:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if jL == 0 {
		goto Z
	}
	LO = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < LO {
		goto Z
	}
	LP = LO + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = LP
	if LP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
Z:
	if C == 0 {
		goto aa
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < LQ {
		goto aa
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = LR
	if LR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if jM == 0 {
		goto ab
	}
	LS = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < LS {
		goto ab
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = LT
	if LT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
ab:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if jN == 0 {
		goto ac
	}
	LU = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < LU {
		goto ac
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = LV
	if LV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
ac:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jO == 0 {
		goto ad
	}
	LW = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < LW {
		goto ad
	}
	LX = LW + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = LX
	if LX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
ad:
	if D == 0 {
		goto ae
	}
	LY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < LY {
		goto ae
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = LZ
	if LZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if jP == 0 {
		goto af
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < L0 {
		goto af
	}
	L2 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = L2
	if L2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
af:
	if B == 0 {
		goto ag
	}
	L4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L4 {
		goto ag
	}
	Ma = L4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Ma
	if Ma != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	acJ = m.G1
	Fn886(m, acJ+53687, F, H)
	a = m.M
	dw = E
	qq = 0
	dx = G
	dy = I
	dz = J
	dA = K
	dB = L
	dC = N
dn:
	if dx == 0 {
		goto ah
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < Mb {
		goto ah
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = Mc
	if Mc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ah:
	if dz == 0 {
		goto ai
	}
	Md = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Md {
		goto ai
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Me
	if Me != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ai:
	if dy == 0 {
		goto aj
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Mf {
		goto aj
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Mg
	if Mg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aj:
	if dB == 0 {
		goto ak
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Mh {
		goto ak
	}
	Mi = Mh + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Mi
	if Mi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ak:
	if dA == 0 {
		goto al
	}
	Mj = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Mj {
		goto al
	}
	Mk = Mj + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Mk
	if Mk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
al:
	if dw == 0 {
		goto am
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Ml {
		goto am
	}
	Mm = Ml + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Mm
	if Mm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
am:
	if dC == 0 {
		goto an
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Mn {
		goto an
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Mo
	if Mo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
an:
	m.G0 = b + 160
	return qq
do:
	LH = LD
	LI = LE
	LJ = aw
	LK = LF
	LL = 0
	goto hu
ao:
	LD = qo
	LE = 658
	LF = qp
	goto do
dp:
	qi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Li = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < Li {
		goto dq
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(qi))) = Lj
	if Lj != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, qi)
	a = m.M
dq:
	Lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Lk
	Ll = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[1])))
	acA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Lm = m.Env.PyUnicode_Concat(m, acz, acA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Lm
	if Lm != 0 {
		goto hv
	}
	LD = Lk
	LE = fb
	LF = Ll + 2447
	goto do
hs:
	MP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(MP)+87)))
	if MQ&4 != 0 {
		goto hw
	}
	qE = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[0])))
	qF = Fn883(m, MR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = qF
	fe = 660
	if qF != 0 {
		goto hx
	}
	af = 0
	ag = fe
	ah = qE + 2447
	goto d
ht:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = qv
	qw = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[2])))
	dD = Fn883(m, Mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dD
	if dD == 0 {
		qo = qv
		qp = qw + 2447
		goto ao
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	Mv = m.G22
	if Mu == Mv {
		goto hy
	}
	fc = b + 116
	fd = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	Mw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Mw
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	My = Fn895(m, Mx, fc, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = My
	Mz = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, Mz)
	a = m.M
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	qB = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < qB {
		goto dr
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = qC
	if qC != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	MA = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aZ != 0 {
		goto hz
	}
	qo = jV
	qp = MA + 2447
	goto ao
hy:
	jQ = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	qx = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < qx {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(jQ))) = qx + 1
hA:
	qy = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < qy {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = qy + 1
hB:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jR
	jT = 2
	jU = b + 112
	qz = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < qz {
		fc = jU
		fd = jT
		goto ap
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = qA
	if qA != 0 {
		fc = jU
		fd = jT
		goto ap
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
	fc = jU
	fd = jT
	goto ap
hz:
	jX = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	MB = m.G25
	if jX != MB {
		goto hC
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if qD < 1073741824 {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	goto dp
B:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dE
	MO = m.G1
	if dE != 0 {
		goto dp
	}
	qo = jV
	qp = MO + 2447
	goto ao
hC:
	MD = m.G24
	if jX != MD {
		goto hE
	}
	ME = m.G24
	MF = *(*int32)(unsafe.Add(a, uint32(ME)+44))
	MG = m.T0[MF].(func(*base.Module, int32) int32)(m, aZ)
	a = m.M
	dE = MG
	goto B
hD:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qD + 1
	MC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	dE = MC
	goto B
hE:
	MH = m.G23
	if jX == MH {
		MI = m.G23
		MJ = *(*int32)(unsafe.Add(a, uint32(MI)+44))
		MK = m.T0[MJ].(func(*base.Module, int32) int32)(m, aZ)
		a = m.M
		dE = MK
		goto B
	}
	ML = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[3])))
	MN = m.Env.PyObject_Format(m, aZ, MM)
	a = m.M
	dE = MN
	goto B
ds:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	KY = *(*int32)(unsafe.Add(a, uint32(p8)))
	if 1073741823 < KY {
		goto dt
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(p8))) = KZ
	if KZ != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, p8)
	a = m.M
dt:
	K0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K0
	K1 = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[4])))
	acr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	K2 = m.Env.PyUnicode_Concat(m, acq, acr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K2
	if K2 != 0 {
		goto hF
	}
	af = K0
	ag = fe
	ah = K1 + 2447
	goto d
hw:
	Ne = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[5])))
	Nf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(Nf)+72))
	if qQ == 0 {
		goto hG
	}
	Ng = m.T0[qQ].(func(*base.Module, int32, int32) int32)(m, l0, qP)
	a = m.M
	c = Ng
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	Ni = m.G1
	qR = 0
	if c != 0 {
		goto hI
	}
	af = qR
	ag = 663
	ah = Ni + 2447
	goto d
hx:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qG
	qH = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[2])))
	dF = Fn883(m, MS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dF
	if dF == 0 {
		af = qG
		ag = 661
		ah = qH + 2447
		goto d
	}
	MT = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	MU = m.G22
	if MT == MU {
		goto hJ
	}
	ff = b + 116
	fg = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	MV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = MV
	MW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	MX = Fn895(m, MW, ff, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = MX
	MY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn871(m, MY)
	a = m.M
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	qM = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < qM {
		goto du
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = qN
	if qN != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	MZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 != 0 {
		goto hK
	}
	af = j3
	ag = 661
	ah = MZ + 2447
	goto d
hJ:
	jY = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	qI = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < qI {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = qI + 1
hL:
	qJ = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < qJ {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = qJ + 1
hM:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jZ
	j1 = 2
	j2 = b + 112
	qK = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < qK {
		ff = j2
		fg = j1
		goto aq
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = qL
	if qL != 0 {
		ff = j2
		fg = j1
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
	ff = j2
	fg = j1
	goto aq
hK:
	j5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	M0 = m.G25
	if j5 != M0 {
		goto hN
	}
	qO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if qO < 1073741824 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	goto ds
C:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dG
	Nd = m.G1
	if dG != 0 {
		goto ds
	}
	af = j3
	ag = 661
	ah = Nd + 2447
	goto d
hN:
	M2 = m.G24
	if j5 != M2 {
		goto hP
	}
	M3 = m.G24
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)+44))
	M5 = m.T0[M4].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	dG = M5
	goto C
hO:
	*(*int32)(unsafe.Add(a, uint32(a0))) = qO + 1
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dG = M1
	goto C
hP:
	M6 = m.G23
	if j5 == M6 {
		M7 = m.G23
		M8 = *(*int32)(unsafe.Add(a, uint32(M7)+44))
		M9 = m.T0[M8].(func(*base.Module, int32) int32)(m, a0)
		a = m.M
		dG = M9
		goto C
	}
	Na = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[3])))
	Nc = m.Env.PyObject_Format(m, a0, Nb)
	a = m.M
	dG = Nc
	goto C
hG:
	Nh = m.Env.PyObject_GetAttr(m, l0, qP)
	a = m.M
	c = Nh
	goto hH
hI:
	Nj = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[6])))
	Nk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(Nk)+72))
	if qT == 0 {
		goto hQ
	}
	Nl = m.T0[qT].(func(*base.Module, int32, int32) int32)(m, l0, qS)
	a = m.M
	d = Nl
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	Nn = m.G1
	if d != 0 {
		goto hS
	}
	cm = 0
	E = l1
	B = qR
	F = 664
	G = c
	C = cm
	H = Nn + 2447
	D = cm
	I = cm
	J = cm
	K = cm
	L = cm
	N = l2
	goto c
hQ:
	Nm = m.Env.PyObject_GetAttr(m, l0, qS)
	a = m.M
	d = Nm
	goto hR
hS:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qU
	qV = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[7])))
	No = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[8])))
	Np = m.Env.PyObject_GetOptionalAttr(m, l1, No, b+112)
	a = m.M
	if Np != 0 {
		goto hT
	}
	qW = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < qW {
		l = fh
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = qW + 1
	l = fh
dv:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qX
	Nr = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[9])))
	Ns = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(Ns)+72))
	if qZ == qX {
		goto hU
	}
	Nt = m.T0[qZ].(func(*base.Module, int32, int32) int32)(m, l0, qY)
	a = m.M
	fi = Nt
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fi
	Nv = m.G1
	fj = 667
	if fi != 0 {
		goto hW
	}
	p6 = fj
	p7 = Nv + 2447
dw:
	bM = 0
	bN = p6
	bO = p7
h:
	as = bM
	at = bN
	au = bO
	av = 0
f:
	KS = as
	KT = at
	KU = 0
	KV = au
	KW = av
hX:
	KX = 0
	E = l1
	B = KS
	F = KT
	G = c
	C = KU
	H = KV
	D = KW
	I = l
	J = d
	K = KX
	L = KX
	N = l2
	goto c
hT:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j6
	Nq = m.G1
	if j6 != 0 {
		l = j6
		goto dv
	}
	dH = 0
	E = l1
	B = qU
	F = 666
	G = c
	C = dH
	H = Nq + 2447
	D = dH
	I = dH
	J = d
	K = dH
	L = dH
	N = l2
	goto c
hU:
	Nu = m.Env.PyObject_GetAttr(m, l0, qY)
	a = m.M
	fi = Nu
	goto hV
hW:
	q0 = 0
	q1 = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[10])))
	q2 = Fn1057(m, fi, Nw)
	a = m.M
	if !(q0 <= q2) {
		bM = q0
		bN = fj
		bO = q1 + 2447
		goto h
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	q3 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < q3 {
		goto dx
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = q4
	if q4 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
dx:
	q5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q5
	if q2 == q5 {
		goto dy
	}
	Nx = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[11])))
	Ny = m.G5
	if dI != Ny {
		goto hY
	}
	Nz = m.G5
	if l != Nz {
		goto D
	}
ar:
	Am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S6 = m.G32
	if Am == S6 {
		goto hZ
	}
	S7 = m.G37
	if Am != S7 {
		goto h0
	}
	An = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if An != 3 {
		eq = An
		goto dz
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(Ao)))
	Ap = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < Ap {
		mw = Ao
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = Ap + 1
	S8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	mw = S8
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mv
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+4))
	Aq = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < Aq {
		Ar = mw
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(mx))) = Aq + 1
	S9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Ar = S9
h2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(Ar)+8))
	As = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < As {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(my))) = As + 1
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = my
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hs
	f = *(*int32)(unsafe.Add(a, uint32(b)+148))
	AG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < AG {
		goto dA
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = AH
	if AH != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
dA:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ht
	AI = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[12])))
	Tq = m.Env.PyObject_HasAttrWithError(m, e, Tp)
	a = m.M
	switch Tq + 1 {
	case 0:
		E = l1
		B = hs
		F = 669
		G = c
		C = ht
		H = AI + 2447
		D = ht
		I = l
		J = d
		K = g
		L = e
		N = f
		goto c
	case 1:
		goto h4
	default:
	}
	TC = m.G5
	if l7 == TC {
		goto dB
	}
	TD = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[13])))
	TE = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	AW = *(*int32)(unsafe.Add(a, uint32(TE)+72))
	if AW == 0 {
		goto h5
	}
	TF = m.T0[AW].(func(*base.Module, int32, int32) int32)(m, l7, AV)
	a = m.M
	b6 = TF
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	TH = m.G1
	if b6 != 0 {
		goto h7
	}
	u = l1
	v = hs
	w = 671
	x = TH + 2447
	y = g
	z = e
	A = f
b:
	KN = 0
	E = u
	B = v
	F = w
	G = c
	C = KN
	H = x
	D = KN
	I = l
	J = d
	K = y
	L = z
	N = A
	goto c
as:
	KP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < KP {
		goto dC
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = KQ
	if KQ != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
dC:
	acl = m.G1
	p5 = 0
	acm = Fn1027(m)
	a = m.M
	if acm == p5 {
		goto h8
	}
	bM = p5
	bN = hq
	bO = acl + 2447
	goto h
a:
	KO = 0
	E = n
	B = KO
	F = o
	G = c
	C = KO
	H = p
	D = q
	I = l
	J = d
	K = r
	L = s
	N = t
	goto c
at:
	n = l1
	o = 673
	p = p2
	q = es
	r = g
	s = e
	t = f
	goto a
dD:
	Km = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Km {
		goto dE
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Kn
	if Kn != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dE:
	Ko = m.G1
	jC = m.Env.PyObject_Repr(m, e)
	a = m.M
	if jC != 0 {
		goto h9
	}
	p2 = Ko + 2447
	goto at
n:
	Kf = *(*int32)(unsafe.Add(a, uint32(hB)+92))
	jB = *(*int32)(unsafe.Add(a, uint32(Kf)))
	*(*int32)(unsafe.Add(a, uint32(Kf))) = e5
	if jB == 0 {
		goto au
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < Kg {
		goto au
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = Kh
	if Kh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
au:
	if bJ == 0 {
		goto av
	}
	Ki = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Ki {
		goto av
	}
	Kj = Ki + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Kj
	if Kj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
av:
	e6 = 0
	if bH == e6 {
		u = l1
		v = e6
		w = bI
		x = bK
		y = g
		z = e
		A = f
		goto b
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < Kk {
		u = l1
		v = e6
		w = bI
		x = bK
		y = g
		z = e
		A = f
		goto b
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = Kl
	if Kl != 0 {
		u = l1
		v = e6
		w = bI
		x = bK
		y = g
		z = e
		A = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	u = l1
	v = e6
	w = bI
	x = bK
	y = g
	z = e
	A = f
	goto b
E:
	abu = m.G1
	Fn886(m, abu+53687, hM, hN)
	a = m.M
	Fn887(m, hB, b+152, b+140, b+148)
	a = m.M
	pF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Jj = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < Jj {
		Q = pF
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(pF))) = Jj + 1
	jq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Jk = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < Jk {
		Q = jq
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = Jk + 1
	Q = jq
dF:
	Jl = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[14])))
	pG = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[2])))
	abw = *(*int32)(unsafe.Add(a, uint32(pG)+12))
	e1 = m.Env.X_PyDict_GetItem_KnownHash(m, abv, pG, abw)
	a = m.M
	if e1 == 0 {
		goto ia
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < Jm {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = Jm + 1
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e1
	Jo = e1
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	Jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Jp
	jr = 678
	aa = Fn895(m, Jo, b+116, -2147483647)
	a = m.M
	if aa != 0 {
		goto id
	}
	aW = Q
	dr = jr
	aX = Jp
o:
	e3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	if aX == cl {
		goto aw
	}
	JL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < JL {
		goto aw
	}
	JM = JL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = JM
	if JM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aw:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jv == 0 {
		goto ax
	}
	JN = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < JN {
		goto ax
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = JO
	if JO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
ax:
	JP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = JP
	if aW == JP {
		goto ay
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < JQ {
		goto ay
	}
	JR = JQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = JR
	if JR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ay:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if jw == 0 {
		goto az
	}
	JS = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < JS {
		goto az
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = JT
	if JT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
az:
	pM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = pM
	JU = *(*int32)(unsafe.Add(a, uint32(e3)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(JU)))
	abW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(JU))) = abW
	if aY == pM {
		goto ie
	}
	abX = m.G5
	if aY != abX {
		goto ig
	}
ie:
	if aY == 0 {
		goto aA
	}
	JV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < JV {
		goto aA
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = JW
	if JW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aA:
	JZ = 0
	ds = JZ
	dt = JZ
	pP = pM
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ds
	Fn887(m, e3, b+96, b+92, b+88)
	a = m.M
	J0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < J0 {
		goto dG
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = J1
	if J1 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dG:
	J2 = *(*int32)(unsafe.Add(a, uint32(e3)+92))
	jx = *(*int32)(unsafe.Add(a, uint32(J2)))
	*(*int32)(unsafe.Add(a, uint32(J2))) = pP
	if jx == 0 {
		goto aB
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < J3 {
		goto aB
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = J4
	if J4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
aB:
	if dt == 0 {
		goto aC
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < J5 {
		goto aC
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = J6
	if J6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aC:
	if ds == 0 {
		goto aD
	}
	J7 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < J7 {
		goto aD
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = J8
	if J8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aD:
	du = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jz == 0 {
		goto dH
	}
	abY = *(*int32)(unsafe.Add(a, uint32(jz)+20))
	if abY == du {
		goto dH
	}
	abZ = m.Env.PyException_SetTraceback(m, jz, du)
	a = m.M
dH:
	jA = *(*int32)(unsafe.Add(a, uint32(e3)+88))
	*(*int32)(unsafe.Add(a, uint32(e3)+88)) = jz
	if jA == 0 {
		goto aE
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < J9 {
		goto aE
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = Ka
	if Ka != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
aE:
	if jy == 0 {
		goto aF
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < Kb {
		goto aF
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = Kc
	if Kc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
aF:
	if du == 0 {
		goto aG
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Kd {
		goto aG
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Ke
	if Ke != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
aG:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
	ab0 = m.G1
	ab1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ab2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bH = ab1
	bI = dr
	bJ = ab3
	bK = ab0 + 2447
	e5 = ab2
	goto n
dI:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jg == 0 {
		goto aH
	}
	Is = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < Is {
		goto aH
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = It
	if It != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
aH:
	Iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Iu
	jh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if jh == Iu {
		goto aI
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < Iv {
		goto aI
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = Iw
	if Iw != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
aI:
	Ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Ix
	ji = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ji == Ix {
		goto aJ
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < Iy {
		goto aJ
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Iz
	if Iz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
aJ:
	IA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = IA
	jj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if jj == IA {
		goto aK
	}
	IB = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < IB {
		goto aK
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = IC
	if IC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
aK:
	ID = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ID
	jk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jk == ID {
		goto aL
	}
	IE = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < IE {
		goto aL
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = IF
	if IF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
aL:
	IG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = IG
	IH = *(*int32)(unsafe.Add(a, uint32(hG)+88))
	aaG = m.G53
	if IH == IG {
		do = ev
		dp = jf
		dq = hP
		pE = hQ
		goto dJ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(IH)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aaG)))
	if bE == ar {
		goto ii
	}
	aaH = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	II = *(*int32)(unsafe.Add(a, uint32(aaH)+84))
	if II&67108864 == 0 {
		goto ij
	}
	aaI = Fn900(m, bE, ar)
	a = m.M
	py = aaI
dK:
	if py == 0 {
		do = ev
		dp = jf
		dq = hP
		pE = hQ
		goto dJ
	}
ii:
	IP = m.G1
	Fn886(m, IP+53687, jf, IP+2447)
	a = m.M
	Fn887(m, hG, b+148, b+140, b+152)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	IQ = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < IQ {
		ae = pz
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(pz))) = IQ + 1
	jl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	IR = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < IR {
		ae = jl
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = IR + 1
	ae = jl
dL:
	eV = 684
	aaP = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[2])))
	dm = Fn883(m, aaQ)
	a = m.M
	if dm != 0 {
		goto ik
	}
	I8 = ae
	I9 = eV
il:
	eY = I8
	eZ = 0
	e0 = I9
F:
	jn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	Fn871(m, eY)
	a = m.M
	abf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, abf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bG
	Fn871(m, eZ)
	a = m.M
	abg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, abg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	Fn1031(m, jn, b+88, b+92, b+96)
	a = m.M
	Fn887(m, jn, b+76, b+80, b+84)
	a = m.M
	Ja = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Ja {
		goto dM
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Jb
	if Jb != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
dM:
	abh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	abi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	abj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn888(m, jn, abh, abi, abj)
	a = m.M
	abk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	abl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	abm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn925(m, jn, abk, abl, abm)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dn
	abn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	abo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	abp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	do = abn
	dp = e0
	dq = abp
	pE = abo
dJ:
	Jc = *(*int32)(unsafe.Add(a, uint32(hG)+92))
	jo = *(*int32)(unsafe.Add(a, uint32(Jc)))
	*(*int32)(unsafe.Add(a, uint32(Jc))) = pE
	if jo == 0 {
		goto aM
	}
	Jd = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Jd {
		goto aM
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = Je
	if Je != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
aM:
	if dq == 0 {
		goto aN
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < Jf {
		goto aN
	}
	Jg = Jf + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = Jg
	if Jg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aN:
	abq = m.G1
	jp = 0
	if do != 0 {
		goto im
	}
	u = l1
	v = jp
	w = dp
	x = abq + 2447
	y = g
	z = e
	A = f
	goto b
i:
	Ir = 0
	E = ew
	B = Ir
	F = ch
	G = c
	C = Ir
	H = ci
	D = cj
	I = l
	J = d
	K = g
	L = e
	N = f
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	Wz = m.G5
	if l7 == Wz {
		goto dN
	}
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n4
	WA = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[15])))
	EM = Fn895(m, WB, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = EM
	iz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iz == n4 {
		EP = EM
		goto in
	}
	EN = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < EN {
		goto dO
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = EO
	if EO != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
dO:
	WC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	EP = WC
in:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n5
	WD = m.G1
	n6 = 758
	if EP != 0 {
		goto io
	}
	n = h
	o = n6
	p = WD + 2447
	q = n5
	r = i
	s = j
	t = k
	goto a
G:
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
	h = it
	aT = iu
	i = iw
	j = ix
	k = iy
	goto g
dy:
	NL = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[9])))
	NM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(NM)+72))
	if rb == 0 {
		goto ip
	}
	NN = m.T0[rb].(func(*base.Module, int32, int32) int32)(m, l0, ra)
	a = m.M
	fk = NN
iq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fk
	NP = m.G1
	fl = 696
	if fk != 0 {
		goto ir
	}
	rc = 0
	as = rc
	at = fl
	au = NP + 2447
	av = rc
	goto f
dP:
	if q9 != 0 {
		goto ar
	}
	goto dy
D:
	NE = m.G1
	ax = m.Env.PyObject_RichCompare(m, l, dI, int32(2))
	a = m.M
	if ax != 0 {
		goto is
	}
	p6 = fj
	p7 = NE + 2447
	goto dw
hY:
	j8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	NA = m.G23
	if j8 == NA {
		goto D
	}
	NB = m.G24
	if j8 != NB {
		goto it
	}
	if l == dI {
		goto ar
	}
	goto D
it:
	NC = m.G25
	if j8 != NC {
		goto D
	}
	if l == dI {
		goto ar
	}
	ND = m.Env.PyUnicode_Equal(m, l, dI)
	a = m.M
	q9 = base.B2i32(ND != 0)
	goto dP
is:
	NF = m.G12
	if ax == NF {
		goto dQ
	}
	NG = m.G11
	if ax == NG {
		goto dQ
	}
	NH = m.G5
	if ax != NH {
		goto iu
	}
dQ:
	NI = m.G12
	j9 = base.B2i32(ax == NI)
iv:
	q6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < q6 {
		goto dR
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = q7
	if q7 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dR:
	NK = m.G1
	q8 = 0
	if q8 <= j9 {
		q9 = j9
		goto dP
	}
	bM = q8
	bN = fj
	bO = NK + 2447
	goto h
iu:
	NJ = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	j9 = NJ
	goto iv
ip:
	NO = m.Env.PyObject_GetAttr(m, l0, ra)
	a = m.M
	fk = NO
	goto iq
ir:
	rd = 0
	re = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[10])))
	rf = Fn1057(m, fk, NQ)
	a = m.M
	if !(rd <= rf) {
		as = 0
		at = fl
		au = re + 2447
		av = rd
		goto f
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rg = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < rg {
		goto dS
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = rh
	if rh != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
dS:
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ri
	if rf == ri {
		goto dT
	}
	NR = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[16])))
	NS = m.G5
	if dJ != NS {
		goto iw
	}
	NT = m.G5
	if l != NT {
		goto H
	}
aO:
	k3 = 0
	X = Fn896(m, l2, k3, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	Qa = m.G1
	if X != 0 {
		goto ix
	}
	as = 0
	at = 723
	au = Qa + 2447
	av = k3
	goto f
dT:
	kd = b + 116
	fm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	N5 = *(*int32)(unsafe.Add(a, uint32(fm)+92))
	ke = N5
iy:
	a1 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if a1 == 0 {
		goto iz
	}
	N6 = m.G5
	if a1 != N6 {
		goto iA
	}
iz:
	ro = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	if ro != 0 {
		ke = ro
		goto iy
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	az = dK
	ai = dK
	aA = dK
iB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	rr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rr {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rr + 1
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	N8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N9 = m.G22
	if N8 == N9 {
		goto iD
	}
	fo = -2147483647
	fp = kd
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Oa
	Ob = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Oc = Fn895(m, Ob, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Oc
	fq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fq == 0 {
		goto aQ
	}
	rw = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < rw {
		goto aQ
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = rx
	if rx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ry = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < ry {
		goto dU
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = rz
	if rz != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
dU:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = rA
	cn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cn != 0 {
		goto iE
	}
	dL = 743
iF:
	Od = m.G1
	if cn != 0 {
		goto iG
	}
	dM = Od + 2447
iH:
	if cn == 0 {
		goto iI
	}
	rB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < rB {
		goto dV
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = rC
	if rC != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
dV:
	rD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = rD
	if aA == rD {
		goto aR
	}
	rE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < rE {
		goto aR
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = rF
	if rF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aR:
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rG
	if az == rG {
		goto aS
	}
	rH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < rH {
		goto aS
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = rI
	if rI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	if ai == 0 {
		goto aT
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rJ {
		goto aT
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rK
	if rK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aT:
	fr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Oe = *(*int32)(unsafe.Add(a, uint32(fr)+92))
	kl = Oe
iJ:
	a2 = *(*int32)(unsafe.Add(a, uint32(kl)))
	if a2 == 0 {
		goto iK
	}
	Of = m.G5
	if a2 != Of {
		goto iL
	}
iK:
	rL = *(*int32)(unsafe.Add(a, uint32(kl)+4))
	if rL != 0 {
		kl = rL
		goto iJ
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dN
	aB = dN
	aj = dN
	aC = dN
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	r9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r9 {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r9 + 1
iN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	Ot = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ou = m.G22
	if Ot == Ou {
		goto iO
	}
	fy = -2147483647
	fz = kd
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	Ov = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ov
	Ow = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Ox = Fn895(m, Ow, fz, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ox
	fA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fA == 0 {
		goto aV
	}
	se = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < se {
		goto aV
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = sf
	if sf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	sg = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < sg {
		goto dW
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = sh
	if sh != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
dW:
	si = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = si
	co = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Oy = m.G1
	if co == si {
		goto iP
	}
	sj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < sj {
		goto dX
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = sk
	if sk != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dX:
	sl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = sl
	if aC == sl {
		goto aW
	}
	sm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < sm {
		goto aW
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = sn
	if sn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aW:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = so
	if aB == so {
		goto aX
	}
	sp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < sp {
		goto aX
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = sq
	if sq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aX:
	sr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sr
	if aj == sr {
		goto aY
	}
	ss = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ss {
		goto aY
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = st
	if st != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aY:
	su = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = su
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = su
	sv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sv {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = sv + 1
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	sw = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[14])))
	kw = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[17])))
	OA = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	fB = m.Env.X_PyDict_GetItem_KnownHash(m, Oz, kw, OA)
	a = m.M
	if fB == 0 {
		goto iR
	}
	sx = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < sx {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = sx + 1
iS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fB
iT:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Pt = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	Pu = m.G22
	if Pt == Pu {
		goto iU
	}
	f1 = -2147483647
	f2 = kd
aZ:
	Pv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Pv
	Pw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Pw
	Px = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Py = Fn895(m, Px, f2, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Py
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if f3 == 0 {
		goto a0
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < t5 {
		goto a0
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = t6
	if t6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	t7 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < t7 {
		goto dY
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = t8
	if t8 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t9 = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < t9 {
		goto dZ
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = ua
	if ua != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
dZ:
	ub = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ub
	Pz = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f4 != 0 {
		goto iV
	}
	kS = Pz + 2447
	kT = ub
d0:
	as = 0
	at = 752
	au = kS
	av = kT
	goto f
d1:
	if rn != 0 {
		goto aO
	}
	goto dT
H:
	NY = m.G1
	ay = m.Env.PyObject_RichCompare(m, l, dJ, int32(2))
	a = m.M
	if ay != 0 {
		goto iW
	}
	rj = 0
	as = rj
	at = fl
	au = NY + 2447
	av = rj
	goto f
iw:
	kb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	NU = m.G23
	if kb == NU {
		goto H
	}
	NV = m.G24
	if kb != NV {
		goto iX
	}
	if l == dJ {
		goto aO
	}
	goto H
iX:
	NW = m.G25
	if kb != NW {
		goto H
	}
	if l == dJ {
		goto aO
	}
	NX = m.Env.PyUnicode_Equal(m, l, dJ)
	a = m.M
	rn = base.B2i32(NX != 0)
	goto d1
iW:
	NZ = m.G12
	if ay == NZ {
		goto d2
	}
	N0 = m.G11
	if ay == N0 {
		goto d2
	}
	N1 = m.G5
	if ay != N1 {
		goto iY
	}
d2:
	N2 = m.G12
	kc = base.B2i32(ay == N2)
iZ:
	rk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rk {
		goto d3
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = rl
	if rl != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
d3:
	N4 = m.G1
	rm = 0
	if rm <= kc {
		rn = kc
		goto d1
	}
	as = 0
	at = fl
	au = N4 + 2447
	av = rm
	goto f
iY:
	N3 = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	kc = N3
	goto iZ
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	rp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < rp {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = rp + 1
i0:
	fn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn
	rq = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < rq {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = rq + 1
i1:
	N7 = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	az = a1
	ai = N7
	aA = fn
	goto iB
iD:
	kf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rs = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < rs {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = rs + 1
i2:
	rt = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < rt {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(kg))) = rt + 1
i3:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kg
	ki = 2
	kj = b + 112
	ru = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < ru {
		fo = ki
		fp = kj
		goto aP
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = rv
	if rv != 0 {
		fo = ki
		fp = kj
		goto aP
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
	fo = ki
	fp = kj
	goto aP
iE:
	dL = rA
	goto iF
iG:
	dM = 0
	goto iH
j:
	as = 0
	at = cC
	au = cD
	av = cE
	goto f
p:
	vg = *(*int32)(unsafe.Add(a, uint32(fm)+92))
	gj = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = dZ
	if gj == 0 {
		goto a1
	}
	vh = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < vh {
		goto a1
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = vi
	if vi != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
a1:
	if bd == 0 {
		goto a2
	}
	vj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < vj {
		goto a2
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = vk
	if vk != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a2:
	d0 = 0
	if bc == d0 {
		cC = ba
		cD = bb
		cE = d0
		goto j
	}
	vl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < vl {
		cC = ba
		cD = bb
		cE = d0
		goto j
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = vm
	if vm != 0 {
		cC = ba
		cD = bb
		cE = d0
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	as = 0
	at = ba
	au = bb
	av = d0
	goto f
I:
	PA = m.G1
	Fn886(m, PA+53687, dL, dM)
	a = m.M
	Fn887(m, fm, b+144, b+152, b+140)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ug = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < ug {
		S = kU
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(kU))) = ug + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	uh = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < uh {
		S = f6
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = uh + 1
	S = f6
d4:
	ui = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[14])))
	kV = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[2])))
	PC = *(*int32)(unsafe.Add(a, uint32(kV)+12))
	dU = m.Env.X_PyDict_GetItem_KnownHash(m, PB, kV, PC)
	a = m.M
	if dU == 0 {
		goto i4
	}
	uj = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < uj {
		bU = dU
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = uj + 1
	bU = dU
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	um = Fn895(m, bU, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = um
	f7 = 745
	if um != 0 {
		goto i5
	}
	aE = bU
	cx = f7
	aF = S
q:
	dX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	if aE == bW {
		goto a3
	}
	uM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < uM {
		goto a3
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = uN
	if uN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a3:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gd == 0 {
		goto a4
	}
	uO = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < uO {
		goto a4
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = uP
	if uP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
a4:
	uQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = uQ
	if aF == uQ {
		goto a5
	}
	uR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < uR {
		goto a5
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = uS
	if uS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ge == 0 {
		goto a6
	}
	uT = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < uT {
		goto a6
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = uU
	if uU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
a6:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kZ
	uV = *(*int32)(unsafe.Add(a, uint32(dX)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(uV)))
	P2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(uV))) = P2
	if aG == kZ {
		goto i6
	}
	P3 = m.G5
	if aG != P3 {
		goto i7
	}
i6:
	if aG == 0 {
		goto a7
	}
	uW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < uW {
		goto a7
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = uX
	if uX != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a7:
	u0 = 0
	k2 = kZ
	cy = u0
	cz = u0
i8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	Fn887(m, dX, b+76, b+80, b+84)
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < u1 {
		goto d6
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = u2
	if u2 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
d6:
	u3 = *(*int32)(unsafe.Add(a, uint32(dX)+92))
	gf = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = k2
	if gf == 0 {
		goto a8
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < u4 {
		goto a8
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = u5
	if u5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
a8:
	if cz == 0 {
		goto a9
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < u6 {
		goto a9
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = u7
	if u7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
a9:
	if cy == 0 {
		goto ba
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < u8 {
		goto ba
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = u9
	if u9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if gh == 0 {
		goto d7
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(gh)+20))
	if P4 == cA {
		goto d7
	}
	P5 = m.Env.PyException_SetTraceback(m, gh, cA)
	a = m.M
d7:
	gi = *(*int32)(unsafe.Add(a, uint32(dX)+88))
	*(*int32)(unsafe.Add(a, uint32(dX)+88)) = gh
	if gi == 0 {
		goto bb
	}
	va = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < va {
		goto bb
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = vb
	if vb != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
bb:
	if gg == 0 {
		goto bc
	}
	vc = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < vc {
		goto bc
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = vd
	if vd != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bc:
	if cA == 0 {
		goto bd
	}
	ve = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ve {
		goto bd
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = vf
	if vf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bd:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	P6 = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ba = cx
	bb = P6 + 2447
	dZ = P8
	bc = P7
	bd = P9
	goto p
iL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	r7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < r7 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = r7 + 1
i9:
	fx = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fx
	r8 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < r8 {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = r8 + 1
ja:
	Os = m.Env.PyException_GetTraceback(m, a2)
	a = m.M
	aB = a2
	aj = Os
	aC = fx
	goto iM
iI:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fs == 0 {
		goto be
	}
	rM = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < rM {
		goto be
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = rN
	if rN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
be:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = rO
	ft = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ft == rO {
		goto bf
	}
	rP = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < rP {
		goto bf
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = rQ
	if rQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bf:
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = rR
	fu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fu == rR {
		goto bg
	}
	rS = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < rS {
		goto bg
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = rT
	if rT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bg:
	rU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rU
	fv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if fv == rU {
		goto bh
	}
	rV = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < rV {
		goto bh
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = rW
	if rW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bh:
	rX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = rX
	fw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fw == rX {
		goto bi
	}
	rY = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < rY {
		goto bi
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = rZ
	if rZ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Og = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(fm)+88))
	Oh = m.G53
	r1 = 743
	if r0 == 0 {
		ba = r1
		bb = Og + 2447
		dZ = az
		bc = ai
		bd = aA
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(Oh)))
	if bP == a3 {
		goto I
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(Oi)+84))
	if r2&67108864 == 0 {
		goto jb
	}
	Oj = Fn900(m, bP, a3)
	a = m.M
	kp = Oj
d8:
	if kp != 0 {
		goto I
	}
	ba = dL
	bb = dM
	dZ = az
	bc = ai
	bd = aA
	goto p
jb:
	Ok = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	Ol = *(*int32)(unsafe.Add(a, uint32(Ok)+84))
	if -1 < Ol {
		goto J
	}
	if -1 < r2 {
		goto J
	}
	Om = *(*int32)(unsafe.Add(a, uint32(bP)+84))
	if Om&1073741824 == 0 {
		goto J
	}
	On = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if On&64 == 0 {
		goto J
	}
	km = *(*int32)(unsafe.Add(a, uint32(bP)+172))
	if km == 0 {
		goto jc
	}
	Oo = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(km)+8))
	if 1 <= r3 {
		goto jd
	}
	ba = r1
	bb = Oo + 2447
	dZ = az
	bc = ai
	bd = aA
	goto p
J:
	Or = m.Env.PyErr_GivenExceptionMatches(m, bP, a3)
	a = m.M
	kp = Or
	goto d8
jc:
	ko = bP
je:
	if ko == 0 {
		goto jf
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ko)+128))
	if r6 == a3 {
		goto I
	}
	ko = r6
	goto je
jd:
	r4 = r3
	kn = km + 16
jg:
	Op = *(*int32)(unsafe.Add(a, uint32(kn)))
	if Op == a3 {
		goto I
	}
	r5 = r4 + -1
	if r5 != 0 {
		r4 = r5
		kn = kn + 4
		goto jg
	}
	ba = dL
	bb = dM
	dZ = az
	bc = ai
	bd = aA
	goto p
jf:
	Oq = m.G19
	kp = base.B2i32(a3 == Oq)
	goto d8
iO:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sa = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < sa {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = sa + 1
jh:
	sb = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < sb {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = sb + 1
ji:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kr
	kt = 2
	ku = b + 112
	sc = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < sc {
		fy = kt
		fz = ku
		goto aU
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = sd
	if sd != 0 {
		fy = kt
		fz = ku
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
	fy = kt
	fz = ku
	goto aU
iV:
	uc = *(*int32)(unsafe.Add(a, uint32(f4)))
	if uc <= 1073741823 {
		goto jj
	}
	ud = 0
	h = l1
	aT = b + 152
	i = ud
	j = ud
	k = l2
	goto g
r:
	tU = *(*int32)(unsafe.Add(a, uint32(fr)+92))
	f0 = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = dS
	if f0 == 0 {
		goto bj
	}
	tV = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < tV {
		goto bj
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = tW
	if tW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
bj:
	if a8 == 0 {
		goto bk
	}
	tX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < tX {
		goto bk
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = tY
	if tY != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bk:
	dT = 0
	if a7 == dT {
		cC = a5
		cD = a6
		cE = dT
		goto j
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < tZ {
		cC = a5
		cD = a6
		cE = dT
		goto j
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = t0
	if t0 != 0 {
		cC = a5
		cD = a6
		cE = dT
		goto j
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	as = 0
	at = a5
	au = a6
	av = dT
	goto f
K:
	OS = m.G1
	Fn886(m, OS+53687, fH, fI)
	a = m.M
	Fn887(m, fr, b+140, b+144, b+152)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	sW = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < sW {
		bR = kB
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(kB))) = sW + 1
	OT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bR = OT
jk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	sX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sX {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = sX + 1
jl:
	sY = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[14])))
	kC = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[2])))
	OV = *(*int32)(unsafe.Add(a, uint32(kC)+12))
	dO = m.Env.X_PyDict_GetItem_KnownHash(m, OU, kC, OV)
	a = m.M
	if dO == 0 {
		goto jm
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < sZ {
		bS = dO
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = sZ + 1
	bS = dO
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fJ = 750
	R = Fn895(m, bS, b+116, -2147483647)
	a = m.M
	if R != 0 {
		goto jn
	}
	cq = 0
	cr = bS
	kF = fJ
ea:
	dQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	if cq == bT {
		goto bl
	}
	tq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < tq {
		goto bl
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = tr
	if tr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bl:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fU == 0 {
		goto bm
	}
	ts = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < ts {
		goto bm
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = tt
	if tt != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
bm:
	tu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = tu
	if cr == tu {
		goto bn
	}
	tv = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < tv {
		goto bn
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = tw
	if tw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bn:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fV == 0 {
		goto bo
	}
	tx = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < tx {
		goto bo
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = ty
	if ty != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
bo:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kG
	tz = *(*int32)(unsafe.Add(a, uint32(dQ)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(tz)))
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(tz))) = Pl
	if aD == kG {
		goto jo
	}
	Pm = m.G5
	if aD != Pm {
		goto jp
	}
jo:
	if aD == 0 {
		goto bp
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < tA {
		goto bp
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = tB
	if tB != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bp:
	tE = 0
	cs = tE
	kJ = kG
	ct = tE
jq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	Fn887(m, dQ, b+96, b+92, b+88)
	a = m.M
	tF = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tF {
		goto eb
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tG
	if tG != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
eb:
	tH = *(*int32)(unsafe.Add(a, uint32(dQ)+92))
	fW = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = kJ
	if fW == 0 {
		goto bq
	}
	tI = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < tI {
		goto bq
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = tJ
	if tJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
bq:
	if ct == 0 {
		goto br
	}
	tK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < tK {
		goto br
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = tL
	if tL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
br:
	if cs == 0 {
		goto bs
	}
	tM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < tM {
		goto bs
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = tN
	if tN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bs:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fY == 0 {
		goto ec
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(fY)+20))
	if Pn == cu {
		goto ec
	}
	Po = m.Env.PyException_SetTraceback(m, fY, cu)
	a = m.M
ec:
	fZ = *(*int32)(unsafe.Add(a, uint32(dQ)+88))
	*(*int32)(unsafe.Add(a, uint32(dQ)+88)) = fY
	if fZ == 0 {
		goto bt
	}
	tO = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < tO {
		goto bt
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = tP
	if tP != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
bt:
	if fX == 0 {
		goto bu
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < tQ {
		goto bu
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = tR
	if tR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
bu:
	if cu == 0 {
		goto bv
	}
	tS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < tS {
		goto bv
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = tT
	if tT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bv:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	Pp = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Ps = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a5 = kF
	a6 = Pp + 2447
	dS = Pr
	a7 = Pq
	a8 = Ps
	goto r
iR:
	sT = m.Env.PyErr_Occurred(m)
	a = m.M
	if sT == 0 {
		goto ed
	}
	ON = m.G17
	OO = *(*int32)(unsafe.Add(a, uint32(ON)))
	OP = m.Env.PyErr_GivenExceptionMatches(m, sT, OO)
	a = m.M
	if OP != 0 {
		goto jr
	}
	sU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sU
	OQ = m.G1
	kS = OQ + 2447
	kT = sU
	goto d0
iP:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fC == 0 {
		goto bw
	}
	sy = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < sy {
		goto bw
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = sz
	if sz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bw:
	sA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sA
	fD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fD == sA {
		goto bx
	}
	sB = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < sB {
		goto bx
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = sC
	if sC != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
bx:
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = sD
	fE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fE == sD {
		goto by
	}
	sE = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < sE {
		goto by
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = sF
	if sF != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
by:
	sG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sG
	fF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if fF == sG {
		goto bz
	}
	sH = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < sH {
		goto bz
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = sI
	if sI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bz:
	sJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = sJ
	fG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fG == sJ {
		goto bA
	}
	sK = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < sK {
		goto bA
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = sL
	if sL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	OB = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(fr)+88))
	OC = m.G53
	sN = 748
	if sM == 0 {
		a5 = sN
		a6 = OB + 2447
		dS = aB
		a7 = aj
		a8 = aC
		goto r
	}
	if co != 0 {
		goto js
	}
	fH = 748
jt:
	if co != 0 {
		goto ju
	}
	fI = Oy + 2447
jv:
	bQ = *(*int32)(unsafe.Add(a, uint32(sM)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(OC)))
	if bQ == a4 {
		goto K
	}
	OD = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(OD)+84))
	if sO&67108864 == 0 {
		goto jw
	}
	OE = Fn900(m, bQ, a4)
	a = m.M
	kA = OE
ee:
	if kA != 0 {
		goto K
	}
	a5 = fH
	a6 = fI
	dS = aB
	a7 = aj
	a8 = aC
	goto r
js:
	fH = dL
	goto jt
ju:
	fI = dM
	goto jv
jw:
	OF = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	OG = *(*int32)(unsafe.Add(a, uint32(OF)+84))
	if -1 < OG {
		goto L
	}
	if -1 < sO {
		goto L
	}
	OH = *(*int32)(unsafe.Add(a, uint32(bQ)+84))
	if OH&1073741824 == 0 {
		goto L
	}
	OI = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if OI&64 == 0 {
		goto L
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bQ)+172))
	if kx == 0 {
		goto jx
	}
	OJ = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kx)+8))
	if 1 <= sP {
		goto jy
	}
	a5 = sN
	a6 = OJ + 2447
	dS = aB
	a7 = aj
	a8 = aC
	goto r
L:
	OM = m.Env.PyErr_GivenExceptionMatches(m, bQ, a4)
	a = m.M
	kA = OM
	goto ee
jx:
	kz = bQ
jz:
	if kz == 0 {
		goto jA
	}
	sS = *(*int32)(unsafe.Add(a, uint32(kz)+128))
	if sS == a4 {
		goto K
	}
	kz = sS
	goto jz
jy:
	sQ = sP
	ky = kx + 16
jB:
	OK = *(*int32)(unsafe.Add(a, uint32(ky)))
	if OK == a4 {
		goto K
	}
	sR = sQ + -1
	if sR != 0 {
		sQ = sR
		ky = ky + 4
		goto jB
	}
	a5 = fH
	a6 = fI
	dS = aB
	a7 = aj
	a8 = aC
	goto r
jA:
	OL = m.G19
	kA = base.B2i32(a4 == OL)
	goto ee
ed:
	sV = Fn899(m, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sV
	OR = m.G1
	if sV != 0 {
		goto iT
	}
	kS = OR + 2447
	kT = 0
	goto d0
jr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ed
M:
	cq = fS
	cr = 0
	kF = fT
	goto ea
ef:
	fS = 0
	fT = 750
	goto M
jm:
	s0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s0 == 0 {
		goto jC
	}
	OW = m.G17
	OX = *(*int32)(unsafe.Add(a, uint32(OW)))
	OY = m.Env.PyErr_GivenExceptionMatches(m, s0, OX)
	a = m.M
	if OY == 0 {
		goto ef
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jC:
	s1 = Fn899(m, kC)
	a = m.M
	if s1 == 0 {
		goto ef
	}
	bS = s1
	goto d9
jn:
	s2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < s2 {
		goto eg
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = s3
	if s3 != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
eg:
	kD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	OZ = m.G25
	if kD != OZ {
		goto jD
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if s4 <= 1073741823 {
		goto jE
	}
	ak = R
bB:
	s7 = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Pc
	Pd = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Pd
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	Pe = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	s8 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	dP = Fn1025(m, b+112, 3, Pe+41, s8<<25>>31+int32(uint32(s8)>>2)&7)
	a = m.M
	if dP != 0 {
		goto jF
	}
	cq = 0
	cr = ak
	kF = fJ
	goto ea
eh:
	if 1073741823 < kE {
		ak = fL
		goto bB
	}
	s6 = kE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = s6
	if s6 != 0 {
		ak = fL
		goto bB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ak = fL
	goto bB
jD:
	O0 = m.G24
	if kD != O0 {
		goto jG
	}
	O1 = m.G24
	O2 = *(*int32)(unsafe.Add(a, uint32(O1)+44))
	O3 = m.T0[O2].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	fK = O3
ei:
	if fK == 0 {
		fS = R
		fT = fJ
		goto M
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(R)))
	fL = fK
	kE = Pb
	goto eh
jE:
	s5 = s4 + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = s5
	fL = R
	kE = s5
	goto eh
jG:
	O4 = m.G23
	if kD == O4 {
		O5 = m.G23
		O6 = *(*int32)(unsafe.Add(a, uint32(O5)+44))
		O7 = m.T0[O6].(func(*base.Module, int32) int32)(m, R)
		a = m.M
		fK = O7
		goto ei
	}
	O8 = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[3])))
	Pa = m.Env.PyObject_Format(m, R, O9)
	a = m.M
	fK = Pa
	goto ei
jF:
	s9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < s9 {
		goto ej
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ta
	if ta != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	Pf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Pf
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[20])))
	tb = 0
	Pi = m.Env.PyObject_VectorcallMethod(m, Ph, b+64, int32(-2147483646), tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Pi
	fM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fM == tb {
		goto bC
	}
	tc = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < tc {
		goto bC
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = td
	if td != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	te = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < te {
		goto ek
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = tf
	if tf != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
ek:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fN == 0 {
		fS = 0
		fT = fJ
		goto M
	}
	tg = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < tg {
		goto el
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = th
	if th != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
el:
	ti = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ti
	tj = m.Env.PyThreadState_Get(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if fP == ti {
		goto em
	}
	Pj = *(*int32)(unsafe.Add(a, uint32(fP)+20))
	if Pj == cp {
		goto em
	}
	Pk = m.Env.PyException_SetTraceback(m, fP, cp)
	a = m.M
em:
	fQ = *(*int32)(unsafe.Add(a, uint32(tj)+88))
	*(*int32)(unsafe.Add(a, uint32(tj)+88)) = fP
	if fQ == 0 {
		goto bD
	}
	tk = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < tk {
		goto bD
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = tl
	if tl != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
bD:
	if fO == 0 {
		goto bE
	}
	tm = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < tm {
		goto bE
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = tn
	if tn != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
bE:
	if cp == 0 {
		goto bF
	}
	to = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < to {
		goto bF
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = tp
	if tp != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bF:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fR
	fS = fR
	fT = 751
	goto M
jp:
	kH = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < tC {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = tC + 1
jH:
	dR = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if dR != 0 {
		goto jI
	}
	kI = 0
en:
	cs = kI
	kJ = aD
	ct = kH
	goto jq
jI:
	tD = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < tD {
		kI = dR
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = tD + 1
	kI = dR
	goto en
iU:
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(kK)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < t1 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = t1 + 1
jJ:
	t2 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < t2 {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(kM))) = t2 + 1
jK:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kM
	kO = 2
	kP = b + 112
	t3 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < t3 {
		f1 = kO
		f2 = kP
		goto aZ
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = t4
	if t4 != 0 {
		f1 = kO
		f2 = kP
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
	f1 = kO
	f2 = kP
	goto aZ
jj:
	ue = uc + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = ue
	uf = b + 152
	f5 = 0
	if ue != 0 {
		h = l1
		aT = uf
		i = f5
		j = f5
		k = l2
		goto g
	}
	it = l1
	iu = uf
	iv = f4
	iw = f5
	ix = f5
	iy = l2
	goto G
eo:
	aE = 0
	cx = 745
	aF = S
	goto q
i4:
	uk = m.Env.PyErr_Occurred(m)
	a = m.M
	if uk == 0 {
		goto jL
	}
	PD = m.G17
	PE = *(*int32)(unsafe.Add(a, uint32(PD)))
	PF = m.Env.PyErr_GivenExceptionMatches(m, uk, PE)
	a = m.M
	if PF == 0 {
		goto eo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jL:
	ul = Fn899(m, kV)
	a = m.M
	if ul == 0 {
		goto eo
	}
	bU = ul
	goto d5
i5:
	un = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < un {
		goto ep
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = uo
	if uo != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ep:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	PG = m.G25
	if kW != PG {
		goto jM
	}
	up = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < up {
		a9 = bV
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = up + 1
	PH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dV = PH
bG:
	if dV != 0 {
		a9 = dV
		goto eq
	}
	aE = 0
	cx = f7
	aF = S
	goto q
eq:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	uq = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < uq {
		goto er
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = ur
	if ur != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
er:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	us = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = PT
	PU = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = PU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	PV = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ut = 31
	uu = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	uv = Fn1025(m, b+112, 3, PV+ut, uu<<25>>(uint(ut)%32)+int32(uint32(uu)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = uv
	if uv != 0 {
		goto jN
	}
	aE = a9
	cx = f7
	aF = S
	goto q
jM:
	PI = m.G24
	if kW == PI {
		PJ = m.G24
		PK = *(*int32)(unsafe.Add(a, uint32(PJ)+44))
		PL = m.T0[PK].(func(*base.Module, int32) int32)(m, bV)
		a = m.M
		dV = PL
		goto bG
	}
	PM = m.G23
	if kW == PM {
		PN = m.G23
		PO = *(*int32)(unsafe.Add(a, uint32(PN)+44))
		PP = m.T0[PO].(func(*base.Module, int32) int32)(m, bV)
		a = m.M
		dV = PP
		goto bG
	}
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[3])))
	PS = m.Env.PyObject_Format(m, bV, PR)
	a = m.M
	dV = PS
	goto bG
jN:
	uw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < uw {
		goto es
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ux
	if ux != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
es:
	PW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = PW
	PX = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	PZ = m.Env.PyObject_VectorcallMethod(m, PY, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = PZ
	uy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < uy {
		goto et
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = uz
	if uz != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
et:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	uA = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < uA {
		goto eu
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = uB
	if uB != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
eu:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f9 == f8 {
		aE = f8
		cx = f7
		aF = f8
		goto q
	}
	uC = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < uC {
		goto ev
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = uD
	if uD != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
ev:
	uE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = uE
	uF = m.Env.PyThreadState_Get(m)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gb == uE {
		goto ew
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(gb)+20))
	if P0 == cw {
		goto ew
	}
	P1 = m.Env.PyException_SetTraceback(m, gb, cw)
	a = m.M
ew:
	gc = *(*int32)(unsafe.Add(a, uint32(uF)+88))
	*(*int32)(unsafe.Add(a, uint32(uF)+88)) = gb
	if gc == 0 {
		goto bH
	}
	uG = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < uG {
		goto bH
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = uH
	if uH != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bH:
	if ga == 0 {
		goto bI
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < uI {
		goto bI
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = uJ
	if uJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bI:
	if cw == 0 {
		goto bJ
	}
	uK = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < uK {
		goto bJ
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = uL
	if uL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bJ:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dW
	aE = dW
	cx = 746
	aF = dW
	goto q
i7:
	k0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	uY = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < uY {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(k0))) = uY + 1
jO:
	dY = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if dY != 0 {
		goto jP
	}
	k1 = 0
ex:
	k2 = aG
	cy = k1
	cz = k0
	goto i8
jP:
	uZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < uZ {
		k1 = dY
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = uZ + 1
	k1 = dY
	goto ex
ix:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bX
	vn = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[12])))
	Qc = m.Env.PyObject_HasAttrWithError(m, X, Qb)
	a = m.M
	switch Qc + 1 {
	case 0:
		E = l1
		B = bX
		F = 724
		G = c
		C = bX
		H = vn + 2447
		D = bX
		I = l
		J = d
		K = bX
		L = X
		N = l2
		goto c
	case 1:
		goto jQ
	default:
	}
	Qo = m.G5
	if l7 == Qo {
		goto ey
	}
	Qp = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[13])))
	Qq = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	vC = *(*int32)(unsafe.Add(a, uint32(Qq)+72))
	if vC == 0 {
		goto jR
	}
	Qr = m.T0[vC].(func(*base.Module, int32, int32) int32)(m, l7, vB)
	a = m.M
	bY = Qr
jS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bY
	Qt = m.G1
	if bY != 0 {
		goto jT
	}
	em = bX
	en = 726
	eo = Qt + 2447
	ep = 0
N:
	mq = em
	mr = en
	ms = 0
	mt = eo
	mu = ep
ez:
	E = l1
	B = mq
	F = mr
	G = c
	C = ms
	H = mt
	D = mu
	I = l
	J = d
	K = 0
	L = X
	N = l2
	goto c
s:
	em = 0
	en = ej
	eo = ek
	ep = el
	goto N
jQ:
	vo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = vo
	vp = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[0])))
	d1 = Fn883(m, Qd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d1
	k4 = 725
	if d1 == 0 {
		ej = k4
		ek = vp + 2447
		el = vo
		goto s
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	Qf = m.G22
	if Qe == Qf {
		goto jU
	}
	gk = -2147483647
	gl = b + 116
bK:
	Qg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Qg
	Qh = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Qi
	Qj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Qk = Fn895(m, Qj, gl, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Qk
	Ql = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn871(m, Ql)
	a = m.M
	vu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = vu
	la = *(*int32)(unsafe.Add(a, uint32(b)+152))
	vv = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < vv {
		goto eA
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = vw
	if vw != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	Qm = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if vx != 0 {
		goto jV
	}
	ej = k4
	ek = Qm + 2447
	el = vu
	goto s
jU:
	k5 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	vq = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < vq {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(k5))) = vq + 1
jW:
	vr = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < vr {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(k6))) = vr + 1
jX:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k6
	k8 = 2
	k9 = b + 112
	vs = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < vs {
		gk = k8
		gl = k9
		goto bK
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = vt
	if vt != 0 {
		gk = k8
		gl = k9
		goto bK
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
	gk = k8
	gl = k9
	goto bK
jV:
	gm = 0
	Fn934(m, vx, gm, gm, gm)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vy = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < vy {
		goto eB
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = vz
	if vz != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
eB:
	vA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vA
	Qn = m.G1
	em = gm
	en = k4
	eo = Qn + 2447
	ep = vA
	goto N
bL:
	ej = 728
	ek = mp
	el = lc
	goto s
eC:
	me = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ST
	SU = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = SU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	zX = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hm
	SV = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	SW = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	zY = *(*int32)(unsafe.Add(a, uint32(hm)+16))
	zZ = 25
	z0 = 31
	z1 = 2
	z2 = 7
	z3 = Fn1025(m, b+112, 4, SV+SW+45, zY<<(uint(zZ)%32)>>(uint(z0)%32)+int32(uint32(zY)>>(uint(z1)%32))&z2|(zX<<(uint(zZ)%32)>>(uint(z0)%32)+int32(uint32(zX)>>(uint(z1)%32))&z2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z3
	if z3 != 0 {
		goto jY
	}
	z4 = 0
	mq = z4
	mr = gn
	ms = aH
	mt = me + 2447
	mu = z4
	goto ez
ey:
	vQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+56))
	if vR == 0 {
		goto jZ
	}
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+4))
	if vS != 0 {
		goto j0
	}
jZ:
	QK = *(*int32)(unsafe.Add(a, uint32(vQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = QK
	vT = m.G1
	QL = m.G13
	QM = *(*int32)(unsafe.Add(a, uint32(QL)))
	QN = m.Env.PyErr_Format(m, QM, vT+52717, b)
	a = m.M
	vU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vU
	vW = vU
	vX = vT + 2447
j1:
	em = vW
	en = 729
	eo = vX
	ep = 0
	goto N
jR:
	Qs = m.Env.PyObject_GetAttr(m, l7, vB)
	a = m.M
	bY = Qs
	goto jS
jT:
	vD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < vD {
		goto eD
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = vE
	if vE != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
eD:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lc
	if X == bY {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	vF = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[0])))
	vG = Fn883(m, Qu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = vG
	gn = 727
	if vG == 0 {
		ej = gn
		ek = vF + 2447
		el = lc
		goto s
	}
	Qv = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[13])))
	Qw = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	vI = *(*int32)(unsafe.Add(a, uint32(Qw)+72))
	if vI == 0 {
		goto j2
	}
	Qx = m.T0[vI].(func(*base.Module, int32, int32) int32)(m, l7, vH)
	a = m.M
	gp = Qx
j3:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gp
	Qz = m.G1
	if gp != 0 {
		goto j4
	}
	mp = Qz + 2447
	goto bL
j2:
	Qy = m.Env.PyObject_GetAttr(m, l7, vH)
	a = m.M
	gp = Qy
	goto j3
j4:
	vJ = m.G1
	gq = m.Env.PyObject_Repr(m, gp)
	a = m.M
	if gq == 0 {
		mp = vJ + 2447
		goto bL
	}
	QA = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[3])))
	QB = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	QC = m.G25
	if QB == QC {
		aH = gq
		goto eE
	}
	QD = m.G1
	vK = Fn1021(m, gq, QA)
	a = m.M
	if vK != 0 {
		aH = vK
		goto eE
	}
	mp = QD + 2447
	goto bL
eE:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+156))
	vL = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < vL {
		goto eF
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = vM
	if vM != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
eF:
	vN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vN
	QE = m.G1
	d2 = m.Env.PyObject_Repr(m, X)
	a = m.M
	if d2 != 0 {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	QF = m.G1
	vO = QF + 2447
	vP = vN
j6:
	mq = 0
	mr = 728
	ms = aH
	mt = vO
	mu = vP
	goto ez
j5:
	QG = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[3])))
	QH = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	QI = m.G25
	if QH == QI {
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = d2
		hm = d2
		goto eC
	}
	le = Fn1021(m, d2, QG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = le
	QJ = m.G1
	if le != 0 {
		hm = le
		goto eC
	}
	vO = QJ + 2447
	vP = 0
	goto j6
j7:
	vY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < vY {
		goto eG
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = vZ
	if vZ != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
eG:
	lf = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	QP = *(*int32)(unsafe.Add(a, uint32(gr)+92))
	lg = QP
j8:
	be = *(*int32)(unsafe.Add(a, uint32(lg)))
	if be == 0 {
		goto j9
	}
	QQ = m.G5
	if be != QQ {
		goto ka
	}
j9:
	v0 = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	if v0 != 0 {
		lg = v0
		goto j8
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d3
	al = d3
	aI = d3
	aJ = d3
kb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	v3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v3 {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v3 + 1
kc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	QS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QT = m.G22
	if QS == QT {
		goto kd
	}
	gt = -2147483647
	gu = lf
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	QU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = QU
	QV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	QW = Fn895(m, QV, gu, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = QW
	gv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gv == 0 {
		goto bN
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < v8 {
		goto bN
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = v9
	if v9 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	wa = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < wa {
		goto eH
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = wb
	if wb != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
eH:
	wc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = wc
	cF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cF != 0 {
		goto ke
	}
	d4 = 731
kf:
	QX = m.G1
	if cF != 0 {
		goto kg
	}
	d5 = QX + 2447
kh:
	if cF == 0 {
		goto ki
	}
	wd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < wd {
		goto eI
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = we
	if we != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
eI:
	wf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wf
	if aI == wf {
		goto bO
	}
	wg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < wg {
		goto bO
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = wh
	if wh != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bO:
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wi
	if aJ == wi {
		goto bP
	}
	wj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < wj {
		goto bP
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = wk
	if wk != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bP:
	if al == 0 {
		goto bQ
	}
	wl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < wl {
		goto bQ
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = wm
	if wm != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bQ:
	gw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	QY = *(*int32)(unsafe.Add(a, uint32(gw)+92))
	ln = QY
kj:
	bf = *(*int32)(unsafe.Add(a, uint32(ln)))
	if bf == 0 {
		goto kk
	}
	QZ = m.G5
	if bf != QZ {
		goto kl
	}
kk:
	wn = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	if wn != 0 {
		ln = wn
		goto kj
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d6
	am = d6
	aK = d6
	aL = d6
km:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	wL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < wL {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = wL + 1
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	Rd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Re = m.G22
	if Rd == Re {
		goto ko
	}
	gD = -2147483647
	gE = lf
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
	Rf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Rf
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Rh = Fn895(m, Rg, gE, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Rh
	gF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gF == 0 {
		goto bS
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < wQ {
		goto bS
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = wR
	if wR != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	wS = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < wS {
		goto eJ
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = wT
	if wT != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
eJ:
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wU
	cG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ri = m.G1
	if cG == wU {
		goto kp
	}
	wV = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < wV {
		goto eK
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = wW
	if wW != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
eK:
	wX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wX
	if aK == wX {
		goto bT
	}
	wY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < wY {
		goto bT
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = wZ
	if wZ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bT:
	w0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w0
	if aL == w0 {
		goto bU
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < w1 {
		goto bU
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = w2
	if w2 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bU:
	w3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w3
	if am == w3 {
		goto bV
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < w4 {
		goto bV
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = w5
	if w5 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bV:
	w6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w6
	w7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w7 {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w7 + 1
kq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	w8 = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[14])))
	ly = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[25])))
	Rk = *(*int32)(unsafe.Add(a, uint32(ly)+12))
	gG = m.Env.X_PyDict_GetItem_KnownHash(m, Rj, ly, Rk)
	a = m.M
	if gG == 0 {
		goto kr
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < w9 {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = w9 + 1
ks:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gG
kt:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Sb = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	Sc = m.G22
	if Sb == Sc {
		goto ku
	}
	g0 = -2147483647
	g1 = lf
bW:
	Sd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Sd
	Se = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Se
	Sf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Sg = Fn895(m, Sf, g1, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Sg
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if g2 == 0 {
		goto bX
	}
	yG = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < yG {
		goto bX
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = yH
	if yH != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	lU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	yI = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < yI {
		goto eL
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = yJ
	if yJ != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yK = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < yK {
		goto eM
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = yL
	if yL != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
eM:
	yM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = yM
	Sh = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if g3 != 0 {
		goto kv
	}
	ab = 740
	ac = Sh + 2447
	ad = yM
e:
	md = 0
	E = l1
	B = md
	F = ab
	G = c
	C = md
	H = ac
	D = ad
	I = l
	J = d
	K = md
	L = X
	N = bZ
	goto c
j0:
	vV = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[26])))
	bZ = m.T0[vS].(func(*base.Module, int32, int32) int32)(m, l2, QO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bZ
	if bZ != 0 {
		goto j7
	}
	vW = bX
	vX = vV + 2447
	goto j1
ka:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	v1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < v1 {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = v1 + 1
kw:
	gs = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gs
	v2 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < v2 {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = v2 + 1
kx:
	QR = m.Env.PyException_GetTraceback(m, be)
	a = m.M
	al = QR
	aI = gs
	aJ = be
	goto kb
kd:
	lh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v4 = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < v4 {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(lh))) = v4 + 1
ky:
	v5 = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < v5 {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(li))) = v5 + 1
kz:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = li
	lk = 2
	ll = b + 112
	v6 = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < v6 {
		gt = lk
		gu = ll
		goto bM
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = v7
	if v7 != 0 {
		gt = lk
		gu = ll
		goto bM
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
	gt = lk
	gu = ll
	goto bM
ke:
	d4 = wc
	goto kf
kg:
	d5 = 0
	goto kh
t:
	zQ = *(*int32)(unsafe.Add(a, uint32(gr)+92))
	hl = *(*int32)(unsafe.Add(a, uint32(zQ)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = eh
	if hl == 0 {
		goto bY
	}
	zR = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < zR {
		goto bY
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = zS
	if zS != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bY:
	if bo == 0 {
		goto bZ
	}
	zT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < zT {
		goto bZ
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = zU
	if zU != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bZ:
	ei = 0
	if bm == ei {
		ab = bn
		ac = bp
		ad = ei
		goto e
	}
	zV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < zV {
		ab = bn
		ac = bp
		ad = ei
		goto e
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = zW
	if zW != 0 {
		ab = bn
		ac = bp
		ad = ei
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	ab = bn
	ac = bp
	ad = ei
	goto e
O:
	Si = m.G1
	Fn886(m, Si+53687, d4, d5)
	a = m.M
	Fn887(m, gr, b+148, b+144, b+140)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	yQ = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < yQ {
		b3 = lX
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(lX))) = yQ + 1
	Sj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b3 = Sj
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b3
	yR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < yR {
		goto kB
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = yR + 1
kB:
	yS = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[14])))
	lY = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[2])))
	Sl = *(*int32)(unsafe.Add(a, uint32(lY)+12))
	ed = m.Env.X_PyDict_GetItem_KnownHash(m, Sk, lY, Sl)
	a = m.M
	if ed == 0 {
		goto kC
	}
	yT = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < yT {
		b4 = ed
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = yT + 1
	b4 = ed
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	g4 = 733
	T = Fn895(m, b4, b+116, -2147483647)
	a = m.M
	if T != 0 {
		goto kD
	}
	cN = 0
	cO = b4
	l9 = g4
eO:
	ef = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b5
	if cN == b5 {
		goto b0
	}
	zk = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < zk {
		goto b0
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = zl
	if zl != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
b0:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hf == 0 {
		goto b1
	}
	zm = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < zm {
		goto b1
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = zn
	if zn != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
b1:
	zo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = zo
	hg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hg == zo {
		goto b2
	}
	zp = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < zp {
		goto b2
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = zq
	if zq != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
b2:
	zr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = zr
	if cO == zr {
		goto b3
	}
	zs = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < zs {
		goto b3
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = zt
	if zt != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
b3:
	zu = *(*int32)(unsafe.Add(a, uint32(ef)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(zu)))
	SL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(zu))) = SL
	if aP == 0 {
		goto kE
	}
	SM = m.G5
	if aP != SM {
		goto kF
	}
kE:
	zv = 0
	if aP == zv {
		goto b4
	}
	zw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < zw {
		goto b4
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = zx
	if zx != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b4:
	zA = 0
	cP = zA
	cQ = zA
	mc = zv
kG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	Fn887(m, ef, b+76, b+80, b+84)
	a = m.M
	zB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < zB {
		goto eP
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = zC
	if zC != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
eP:
	zD = *(*int32)(unsafe.Add(a, uint32(ef)+92))
	hh = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = mc
	if hh == 0 {
		goto b5
	}
	zE = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < zE {
		goto b5
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = zF
	if zF != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
b5:
	if cQ == 0 {
		goto b6
	}
	zG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < zG {
		goto b6
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = zH
	if zH != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
b6:
	if cP == 0 {
		goto b7
	}
	zI = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < zI {
		goto b7
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = zJ
	if zJ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
b7:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if hj == 0 {
		goto eQ
	}
	SN = *(*int32)(unsafe.Add(a, uint32(hj)+20))
	if SN == cR {
		goto eQ
	}
	SO = m.Env.PyException_SetTraceback(m, hj, cR)
	a = m.M
eQ:
	hk = *(*int32)(unsafe.Add(a, uint32(ef)+88))
	*(*int32)(unsafe.Add(a, uint32(ef)+88)) = hj
	if hk == 0 {
		goto b8
	}
	zK = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < zK {
		goto b8
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = zL
	if zL != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
b8:
	if hi == 0 {
		goto b9
	}
	zM = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < zM {
		goto b9
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = zN
	if zN != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
b9:
	if cR == 0 {
		goto ca
	}
	zO = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < zO {
		goto ca
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = zP
	if zP != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ca:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	SP = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	SR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	SS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bm = SQ
	bn = l9
	bo = SS
	bp = SP + 2447
	eh = SR
	goto t
kl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	wJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < wJ {
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = wJ + 1
kH:
	gC = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gC
	wK = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < wK {
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = wK + 1
kI:
	Rc = m.Env.PyException_GetTraceback(m, bf)
	a = m.M
	am = Rc
	aK = gC
	aL = bf
	goto km
ki:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gx == 0 {
		goto cb
	}
	wo = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < wo {
		goto cb
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = wp
	if wp != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
cb:
	wq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wq
	gy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gy == wq {
		goto cc
	}
	wr = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < wr {
		goto cc
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = ws
	if ws != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
cc:
	wt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = wt
	gz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if gz == wt {
		goto cd
	}
	wu = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < wu {
		goto cd
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = wv
	if wv != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
cd:
	ww = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ww
	gA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gA == ww {
		goto ce
	}
	wx = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < wx {
		goto ce
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = wy
	if wy != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
ce:
	wz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = wz
	gB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gB == wz {
		goto cf
	}
	wA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < wA {
		goto cf
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = wB
	if wB != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Q0 = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(gr)+88))
	Q1 = m.G53
	wD = 731
	if wC == 0 {
		bm = al
		bn = wD
		bo = aI
		bp = Q0 + 2447
		eh = aJ
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(wC)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(Q1)))
	if b0 == bg {
		goto O
	}
	Q2 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(Q2)+84))
	if wE&67108864 == 0 {
		goto kJ
	}
	Q3 = Fn900(m, b0, bg)
	a = m.M
	lr = Q3
eR:
	if lr != 0 {
		goto O
	}
	bm = al
	bn = d4
	bo = aI
	bp = d5
	eh = aJ
	goto t
kJ:
	Q4 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)+84))
	if -1 < Q5 {
		goto P
	}
	if -1 < wE {
		goto P
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if Q6&1073741824 == 0 {
		goto P
	}
	Q7 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if Q7&64 == 0 {
		goto P
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b0)+172))
	if lo == 0 {
		goto kK
	}
	Q8 = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(lo)+8))
	if 1 <= wF {
		goto kL
	}
	bm = al
	bn = wD
	bo = aI
	bp = Q8 + 2447
	eh = aJ
	goto t
P:
	Rb = m.Env.PyErr_GivenExceptionMatches(m, b0, bg)
	a = m.M
	lr = Rb
	goto eR
kK:
	lq = b0
kM:
	if lq == 0 {
		goto kN
	}
	wI = *(*int32)(unsafe.Add(a, uint32(lq)+128))
	if wI == bg {
		goto O
	}
	lq = wI
	goto kM
kL:
	wG = wF
	lp = lo + 16
kO:
	Q9 = *(*int32)(unsafe.Add(a, uint32(lp)))
	if Q9 == bg {
		goto O
	}
	wH = wG + -1
	if wH != 0 {
		wG = wH
		lp = lp + 4
		goto kO
	}
	bm = al
	bn = d4
	bo = aI
	bp = d5
	eh = aJ
	goto t
kN:
	Ra = m.G19
	lr = base.B2i32(bg == Ra)
	goto eR
ko:
	ls = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wM = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < wM {
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = wM + 1
kP:
	wN = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < wN {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(lt))) = wN + 1
kQ:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lt
	lv = 2
	lw = b + 112
	wO = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < wO {
		gD = lv
		gE = lw
		goto bR
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = wP
	if wP != 0 {
		gD = lv
		gE = lw
		goto bR
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
	gD = lv
	gE = lw
	goto bR
u:
	yv = *(*int32)(unsafe.Add(a, uint32(gw)+92))
	gZ = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yv))) = eb
	if gZ == 0 {
		goto cg
	}
	yw = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < yw {
		goto cg
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = yx
	if yx != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
cg:
	if bk == 0 {
		goto ch
	}
	yy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < yy {
		goto ch
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = yz
	if yz != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ch:
	ec = 0
	if bi == ec {
		ab = bj
		ac = bl
		ad = ec
		goto e
	}
	yA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < yA {
		ab = bj
		ac = bl
		ad = ec
		goto e
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = yB
	if yB != 0 {
		ab = bj
		ac = bl
		ad = ec
		goto e
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	ab = bj
	ac = bl
	ad = ec
	goto e
Q:
	RC = m.G1
	Fn886(m, RC+53687, gM, gN)
	a = m.M
	Fn887(m, gw, b+140, b+148, b+144)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xy = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < xy {
		P = lD
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(lD))) = xy + 1
	gO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xz = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < xz {
		P = gO
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = xz + 1
	P = gO
eS:
	xA = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[14])))
	lE = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[2])))
	RE = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	d7 = m.Env.X_PyDict_GetItem_KnownHash(m, RD, lE, RE)
	a = m.M
	if d7 == 0 {
		goto kR
	}
	xB = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < xB {
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = xB + 1
kS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d7
	xD = d7
kT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	xE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = xE
	gP = 738
	Y = Fn895(m, xD, b+116, -2147483647)
	a = m.M
	if Y != 0 {
		goto kU
	}
	aM = P
	cH = gP
	aN = xE
v:
	d9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b2
	if aM == b2 {
		goto ci
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < x0 {
		goto ci
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = x1
	if x1 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ci:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gT == 0 {
		goto cj
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < x2 {
		goto cj
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = x3
	if x3 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
cj:
	x4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x4
	gU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gU == x4 {
		goto ck
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < x5 {
		goto ck
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = x6
	if x6 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
ck:
	x7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x7
	if aN == x7 {
		goto cl
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < x8 {
		goto cl
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = x9
	if x9 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cl:
	ya = *(*int32)(unsafe.Add(a, uint32(d9)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(ya)))
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(ya))) = lK
	if aO == lK {
		goto kV
	}
	R4 = m.G5
	if aO != R4 {
		goto kW
	}
kV:
	if aO == 0 {
		goto cm
	}
	yb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < yb {
		goto cm
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = yc
	if yc != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cm:
	yf = 0
	cI = yf
	cJ = yf
	lN = lK
kX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cI
	Fn887(m, d9, b+96, b+92, b+88)
	a = m.M
	yg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < yg {
		goto eT
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = yh
	if yh != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
eT:
	yi = *(*int32)(unsafe.Add(a, uint32(d9)+92))
	gV = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = lN
	if gV == 0 {
		goto cn
	}
	yj = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < yj {
		goto cn
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = yk
	if yk != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
cn:
	if cJ == 0 {
		goto co
	}
	yl = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < yl {
		goto co
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ym
	if ym != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
co:
	if cI == 0 {
		goto cp
	}
	yn = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < yn {
		goto cp
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = yo
	if yo != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cp:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if gX == 0 {
		goto eU
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(gX)+20))
	if R5 == cK {
		goto eU
	}
	R6 = m.Env.PyException_SetTraceback(m, gX, cK)
	a = m.M
eU:
	gY = *(*int32)(unsafe.Add(a, uint32(d9)+88))
	*(*int32)(unsafe.Add(a, uint32(d9)+88)) = gX
	if gY == 0 {
		goto cq
	}
	yp = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < yp {
		goto cq
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = yq
	if yq != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
cq:
	if gW == 0 {
		goto cr
	}
	yr = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < yr {
		goto cr
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = ys
	if ys != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
cr:
	if cK == 0 {
		goto cs
	}
	yt = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < yt {
		goto cs
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = yu
	if yu != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cs:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	R7 = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Sa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bi = R8
	bj = cH
	bk = Sa
	bl = R7 + 2447
	eb = R9
	goto u
kr:
	xv = m.Env.PyErr_Occurred(m)
	a = m.M
	if xv == 0 {
		goto eV
	}
	Rx = m.G17
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)))
	Rz = m.Env.PyErr_GivenExceptionMatches(m, xv, Ry)
	a = m.M
	if Rz != 0 {
		goto kY
	}
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xw
	RA = m.G1
	ab = 740
	ac = RA + 2447
	ad = xw
	goto e
kp:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gH == 0 {
		goto ct
	}
	xa = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < xa {
		goto ct
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = xb
	if xb != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
ct:
	xc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xc
	gI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gI == xc {
		goto cu
	}
	xd = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < xd {
		goto cu
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = xe
	if xe != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
cu:
	xf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xf
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if gJ == xf {
		goto cv
	}
	xg = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < xg {
		goto cv
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = xh
	if xh != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
cv:
	xi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xi
	gK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gK == xi {
		goto cw
	}
	xj = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < xj {
		goto cw
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = xk
	if xk != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
cw:
	xl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xl
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gL == xl {
		goto cx
	}
	xm = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < xm {
		goto cx
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = xn
	if xn != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Rl = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(gw)+88))
	Rm = m.G53
	xp = 736
	if xo == 0 {
		bi = am
		bj = xp
		bk = aK
		bl = Rl + 2447
		eb = aL
		goto u
	}
	if cG != 0 {
		goto kZ
	}
	gM = 736
k0:
	if cG != 0 {
		goto k1
	}
	gN = Ri + 2447
k2:
	b1 = *(*int32)(unsafe.Add(a, uint32(xo)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(Rm)))
	if b1 == bh {
		goto Q
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	xq = *(*int32)(unsafe.Add(a, uint32(Rn)+84))
	if xq&67108864 == 0 {
		goto k3
	}
	Ro = Fn900(m, b1, bh)
	a = m.M
	lC = Ro
eW:
	if lC != 0 {
		goto Q
	}
	bi = am
	bj = gM
	bk = aK
	bl = gN
	eb = aL
	goto u
kZ:
	gM = d4
	goto k0
k1:
	gN = d5
	goto k2
k3:
	Rp = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	Rq = *(*int32)(unsafe.Add(a, uint32(Rp)+84))
	if -1 < Rq {
		goto R
	}
	if -1 < xq {
		goto R
	}
	Rr = *(*int32)(unsafe.Add(a, uint32(b1)+84))
	if Rr&1073741824 == 0 {
		goto R
	}
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+87)))
	if Rs&64 == 0 {
		goto R
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b1)+172))
	if lz == 0 {
		goto k4
	}
	Rt = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(lz)+8))
	if 1 <= xr {
		goto k5
	}
	bi = am
	bj = xp
	bk = aK
	bl = Rt + 2447
	eb = aL
	goto u
R:
	Rw = m.Env.PyErr_GivenExceptionMatches(m, b1, bh)
	a = m.M
	lC = Rw
	goto eW
k4:
	lB = b1
k6:
	if lB == 0 {
		goto k7
	}
	xu = *(*int32)(unsafe.Add(a, uint32(lB)+128))
	if xu == bh {
		goto Q
	}
	lB = xu
	goto k6
k5:
	xs = xr
	lA = lz + 16
k8:
	Ru = *(*int32)(unsafe.Add(a, uint32(lA)))
	if Ru == bh {
		goto Q
	}
	xt = xs + -1
	if xt != 0 {
		xs = xt
		lA = lA + 4
		goto k8
	}
	bi = am
	bj = gM
	bk = aK
	bl = gN
	eb = aL
	goto u
k7:
	Rv = m.G19
	lC = base.B2i32(bh == Rv)
	goto eW
eV:
	xx = Fn899(m, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xx
	RB = m.G1
	if xx != 0 {
		goto kt
	}
	ab = 740
	ac = RB + 2447
	ad = 0
	goto e
kY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eV
eX:
	xZ = 0
	*(*int32)(unsafe.Add(a, uint32(xW))) = xZ
	aM = xX
	cH = xY
	aN = xZ
	goto v
kR:
	xC = m.Env.PyErr_Occurred(m)
	a = m.M
	if xC == 0 {
		goto eY
	}
	RF = m.G17
	RG = *(*int32)(unsafe.Add(a, uint32(RF)))
	RH = m.Env.PyErr_GivenExceptionMatches(m, xC, RG)
	a = m.M
	if RH != 0 {
		goto k9
	}
	xW = b + 156
	xX = P
	xY = 738
	goto eX
eY:
	lF = Fn899(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lF
	if lF != 0 {
		xD = lF
		goto kT
	}
	aM = P
	cH = 738
	aN = 0
	goto v
k9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto eY
kU:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xF = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < xF {
		goto eZ
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = xG
	if xG != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	RI = m.G25
	if lH != RI {
		goto la
	}
	xH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < xH {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = xH + 1
lb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
lc:
	xI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < xI {
		goto e0
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = xJ
	if xJ != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
e0:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lI
	xK = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = RU
	RV = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = RV
	RW = *(*int32)(unsafe.Add(a, uint32(lI)+8))
	xL = *(*int32)(unsafe.Add(a, uint32(lI)+16))
	d8 = Fn1025(m, b+112, 3, RW+35, xL<<25>>31+int32(uint32(xL)>>2)&7)
	a = m.M
	if d8 != 0 {
		goto ld
	}
	aM = P
	cH = gP
	aN = 0
	goto v
la:
	RJ = m.G24
	if lH != RJ {
		goto le
	}
	RK = m.G24
	RL = *(*int32)(unsafe.Add(a, uint32(RK)+44))
	RM = m.T0[RL].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	gQ = RM
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gQ
	if gQ != 0 {
		goto lc
	}
	aM = P
	cH = gP
	aN = Y
	goto v
le:
	RN = m.G23
	if lH == RN {
		RO = m.G23
		RP = *(*int32)(unsafe.Add(a, uint32(RO)+44))
		RQ = m.T0[RP].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		gQ = RQ
		goto e1
	}
	RR = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[3])))
	RT = m.Env.PyObject_Format(m, Y, RS)
	a = m.M
	gQ = RT
	goto e1
ld:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xM = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < xM {
		goto e2
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = xN
	if xN != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
e2:
	xO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	RZ = m.Env.PyObject_VectorcallMethod(m, RY, b+64, int32(-2147483646), xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = RZ
	xP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < xP {
		goto e3
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = xQ
	if xQ != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
e3:
	xR = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < xR {
		goto e4
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = xS
	if xS != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
e4:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gR == 0 {
		xT = 0
		aM = xT
		cH = gP
		aN = xT
		goto v
	}
	xU = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < xU {
		goto e5
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = xV
	if xV != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
e5:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gS
	R0 = m.Env.PyThreadState_Get(m)
	a = m.M
	R1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn925(m, R0, R1, R2, R3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gS
	xW = b + 144
	xX = gS
	xY = 739
	goto eX
kW:
	lL = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	yd = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < yd {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = yd + 1
lf:
	ea = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if ea != 0 {
		goto lg
	}
	lM = 0
e6:
	cI = lM
	cJ = lL
	lN = aO
	goto kX
lg:
	ye = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ye {
		lM = ea
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ye + 1
	lM = ea
	goto e6
ku:
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(lO)+8))
	yC = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < yC {
		goto lh
	}
	*(*int32)(unsafe.Add(a, uint32(lP))) = yC + 1
lh:
	yD = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < yD {
		goto li
	}
	*(*int32)(unsafe.Add(a, uint32(lQ))) = yD + 1
li:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lQ
	lS = 2
	lT = b + 112
	yE = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < yE {
		g0 = lS
		g1 = lT
		goto bW
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = yF
	if yF != 0 {
		g0 = lS
		g1 = lT
		goto bW
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
	g0 = lS
	g1 = lT
	goto bW
kv:
	yN = *(*int32)(unsafe.Add(a, uint32(g3)))
	if !(yN <= 1073741823) {
		h = l1
		aT = b + 144
		i = 0
		j = X
		k = bZ
		goto g
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = yO
	yP = b + 144
	lW = 0
	if yO == lW {
		it = l1
		iu = yP
		iv = g3
		iw = lW
		ix = X
		iy = bZ
		goto G
	}
	h = l1
	aT = yP
	i = lW
	j = X
	k = bZ
	goto g
S:
	cN = hd
	cO = 0
	l9 = he
	goto eO
e7:
	hd = 0
	he = 733
	goto S
kC:
	yU = m.Env.PyErr_Occurred(m)
	a = m.M
	if yU == 0 {
		goto lj
	}
	Sm = m.G17
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)))
	So = m.Env.PyErr_GivenExceptionMatches(m, yU, Sn)
	a = m.M
	if So == 0 {
		goto e7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lj:
	yV = Fn899(m, lY)
	a = m.M
	if yV == 0 {
		goto e7
	}
	b4 = yV
	goto eN
kD:
	yW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < yW {
		goto e8
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = yX
	if yX != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
e8:
	lZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Sp = m.G25
	if lZ != Sp {
		goto lk
	}
	yY = *(*int32)(unsafe.Add(a, uint32(T)))
	if yY <= 1073741823 {
		goto ll
	}
	an = T
cy:
	y1 = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = SC
	SD = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = SD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	SE = *(*int32)(unsafe.Add(a, uint32(an)+8))
	y2 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ee = Fn1025(m, b+112, 3, SE+23, y2<<25>>31+int32(uint32(y2)>>2)&7)
	a = m.M
	if ee != 0 {
		goto lm
	}
	cN = 0
	cO = an
	l9 = g4
	goto eO
e9:
	if 1073741823 < l8 {
		an = g6
		goto cy
	}
	y0 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = y0
	if y0 != 0 {
		an = g6
		goto cy
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	an = g6
	goto cy
lk:
	Sq = m.G24
	if lZ != Sq {
		goto ln
	}
	Sr = m.G24
	Ss = *(*int32)(unsafe.Add(a, uint32(Sr)+44))
	St = m.T0[Ss].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	g5 = St
fa:
	if g5 == 0 {
		hd = T
		he = g4
		goto S
	}
	SB = *(*int32)(unsafe.Add(a, uint32(T)))
	l8 = SB
	g6 = g5
	goto e9
ll:
	yZ = yY + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = yZ
	l8 = yZ
	g6 = T
	goto e9
ln:
	Su = m.G23
	if lZ == Su {
		Sv = m.G23
		Sw = *(*int32)(unsafe.Add(a, uint32(Sv)+44))
		Sx = m.T0[Sw].(func(*base.Module, int32) int32)(m, T)
		a = m.M
		g5 = Sx
		goto fa
	}
	Sy = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[3])))
	SA = m.Env.PyObject_Format(m, T, Sz)
	a = m.M
	g5 = SA
	goto fa
lm:
	y3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < y3 {
		goto fb
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = y4
	if y4 != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	SF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = SF
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[20])))
	y5 = 0
	SI = m.Env.PyObject_VectorcallMethod(m, SH, b+64, int32(-2147483646), y5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = SI
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g7 == y5 {
		goto cz
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < y6 {
		goto cz
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = y7
	if y7 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	y8 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < y8 {
		goto fc
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = y9
	if y9 != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
fc:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if g8 == 0 {
		hd = 0
		he = g4
		goto S
	}
	za = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < za {
		goto fd
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = zb
	if zb != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
fd:
	zc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = zc
	zd = m.Env.PyThreadState_Get(m)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ha == zc {
		goto fe
	}
	SJ = *(*int32)(unsafe.Add(a, uint32(ha)+20))
	if SJ == cM {
		goto fe
	}
	SK = m.Env.PyException_SetTraceback(m, ha, cM)
	a = m.M
fe:
	hb = *(*int32)(unsafe.Add(a, uint32(zd)+88))
	*(*int32)(unsafe.Add(a, uint32(zd)+88)) = ha
	if hb == 0 {
		goto cA
	}
	ze = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < ze {
		goto cA
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = zf
	if zf != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
cA:
	if g9 == 0 {
		goto cB
	}
	zg = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < zg {
		goto cB
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = zh
	if zh != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cB:
	if cM == 0 {
		goto cC
	}
	zi = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < zi {
		goto cC
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = zj
	if zj != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cC:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hc
	hd = hc
	he = 734
	goto S
kF:
	ma = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	zy = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < zy {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(ma))) = zy + 1
lo:
	eg = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if eg != 0 {
		goto lp
	}
	mb = 0
ff:
	cP = mb
	cQ = ma
	mc = aP
	goto kG
lp:
	zz = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < zz {
		mb = eg
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = zz + 1
	mb = eg
	goto ff
jY:
	z5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < z5 {
		goto fg
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = z6
	if z6 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
fg:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	z7 = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < z7 {
		goto fh
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = z8
	if z8 != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	SX = *(*int32)(unsafe.Add(a, uint32(mg)+4))
	SY = m.G22
	if SX == SY {
		goto lq
	}
	hn = -2147483647
	ho = b + 68
cD:
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = SZ
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S0
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	S2 = Fn895(m, S1, ho, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S2
	S3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, S3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Ad = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < Ad {
		goto fi
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = Ae
	if Ae != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
fi:
	Af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Af
	mn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ag = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < Ag {
		goto fj
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(mn))) = Ah
	if Ah != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, mn)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	S4 = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if Ai != 0 {
		goto lr
	}
	ej = gn
	ek = S4 + 2447
	el = Af
	goto s
lq:
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(mg)+8))
	z9 = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < z9 {
		goto ls
	}
	*(*int32)(unsafe.Add(a, uint32(mh))) = z9 + 1
ls:
	Aa = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < Aa {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(mi))) = Aa + 1
lt:
	mj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mi
	mk = 2
	ml = b + 64
	Ab = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < Ab {
		hn = mk
		ho = ml
		goto cD
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = Ac
	if Ac != 0 {
		hn = mk
		ho = ml
		goto cD
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
	hn = mk
	ho = ml
	goto cD
lr:
	hp = 0
	Fn934(m, Ai, hp, hp, hp)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Aj = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < Aj {
		goto fk
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = Ak
	if Ak != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
fk:
	Al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Al
	S5 = m.G1
	em = hp
	en = gn
	eo = S5 + 2447
	ep = Al
	goto N
h0:
	Th = m.G1
	hq = 668
	U = m.Env.PyObject_GetIter(m, l2)
	a = m.M
	if U != 0 {
		goto lu
	}
	p6 = hq
	p7 = Th + 2447
	goto dw
lv:
	mB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mB
	Ax = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < Ax {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(mB))) = Ax + 1
lw:
	mC = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mC
	Ay = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < Ay {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(mC))) = Ay + 1
lx:
	mD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mD
	Az = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < Az {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = Az + 1
	goto m
dz:
	if eq < 4 {
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	Au = m.G1
	Ta = m.G26
	Tb = *(*int32)(unsafe.Add(a, uint32(Ta)))
	Tc = m.Env.PyErr_Format(m, Tb, Au+104471, b+16)
	a = m.M
	bM = 0
	bN = 668
	bO = Au + 2447
	goto h
hZ:
	At = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if At == 3 {
		goto lv
	}
	eq = At
	goto dz
ly:
	Td = m.G1
	mz = 0
	Av = 668
	if !(mz <= eq) {
		bM = mz
		bN = Av
		bO = Td + 2447
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eq
	mA = m.G1
	if eq == 1 {
		goto lz
	}
	Aw = 21106
lA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mA + Aw
	Te = m.G26
	Tf = *(*int32)(unsafe.Add(a, uint32(Te)))
	Tg = m.Env.PyErr_Format(m, Tf, mA+41674, b+32)
	a = m.M
	bM = mz
	bN = Av
	bO = mA + 2447
	goto h
lz:
	Aw = 104795
	goto lA
lu:
	Ti = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(Ti)+112))
	AA = m.T0[hr].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = AA
	Tj = m.G1
	if AA == 0 {
		p3 = Tj + 21106
		p4 = 0
		goto as
	}
	AB = m.T0[hr].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = AB
	Tk = m.G1
	if AB == 0 {
		p3 = Tk + 104795
		p4 = 1
		goto as
	}
	AC = m.T0[hr].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = AC
	Tl = m.G1
	if AC == 0 {
		p3 = Tl + 21106
		p4 = 2
		goto as
	}
	Tm = m.G1
	AD = 0
	Tn = m.T0[hr].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	To = Fn1032(m, Tn, 3)
	a = m.M
	if !(AD <= To) {
		KS = AD
		KT = hq
		KU = U
		KV = Tm + 2447
		KW = 0
		goto hX
	}
	AE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < AE {
		goto m
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = AF
	if AF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto m
h4:
	AJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = AJ
	AK = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[0])))
	er = Fn883(m, Tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = er
	mE = 670
	if er == 0 {
		u = l1
		v = AJ
		w = mE
		x = AK + 2447
		y = g
		z = e
		A = f
		goto b
	}
	Ts = *(*int32)(unsafe.Add(a, uint32(er)+4))
	Tt = m.G22
	if Ts == Tt {
		goto lB
	}
	hu = -2147483647
	hv = b + 116
cE:
	Tu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Tu
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Tw
	Tx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Ty = Fn895(m, Tx, hv, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Ty
	Tz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, Tz)
	a = m.M
	AP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = AP
	mK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	AQ = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < AQ {
		goto fl
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = AR
	if AR != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	TA = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if AS != 0 {
		goto lC
	}
	u = l1
	v = AP
	w = mE
	x = TA + 2447
	y = g
	z = e
	A = f
	goto b
lB:
	mF = *(*int32)(unsafe.Add(a, uint32(er)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(er)+8))
	AL = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < AL {
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(mF))) = AL + 1
lD:
	AM = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < AM {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(mG))) = AM + 1
lE:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mG
	mI = 2
	mJ = b + 112
	AN = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < AN {
		hu = mI
		hv = mJ
		goto cE
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = AO
	if AO != 0 {
		hu = mI
		hv = mJ
		goto cE
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
	hu = mI
	hv = mJ
	goto cE
lC:
	hw = 0
	Fn934(m, AS, hw, hw, hw)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	AT = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < AT {
		goto fm
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = AU
	if AU != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	TB = m.G1
	u = l1
	v = hw
	w = mE
	x = TB + 2447
	y = g
	z = e
	A = f
	goto b
dB:
	TU = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[9])))
	TV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A5 = *(*int32)(unsafe.Add(a, uint32(TV)+72))
	if A5 == 0 {
		goto lF
	}
	TW = m.T0[A5].(func(*base.Module, int32, int32) int32)(m, l0, A4)
	a = m.M
	hz = TW
lG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hz
	TY = m.G1
	A6 = 674
	if hz != 0 {
		goto lH
	}
	u = l1
	v = hs
	w = A6
	x = TY + 2447
	y = g
	z = e
	A = f
	goto b
h5:
	TG = m.Env.PyObject_GetAttr(m, l7, AV)
	a = m.M
	b6 = TG
	goto h6
h7:
	AX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < AX {
		goto fn
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = AY
	if AY != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
fn:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = es
	if e == b6 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	AZ = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[0])))
	A0 = Fn883(m, TI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A0
	hx = 672
	if A0 == 0 {
		n = l1
		o = hx
		p = AZ + 2447
		q = es
		r = g
		s = e
		t = f
		goto a
	}
	TJ = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[13])))
	TK = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	A2 = *(*int32)(unsafe.Add(a, uint32(TK)+72))
	if A2 == 0 {
		goto lI
	}
	TL = m.T0[A2].(func(*base.Module, int32, int32) int32)(m, l7, A1)
	a = m.M
	bq = TL
lJ:
	TN = m.G1
	if bq != 0 {
		goto lK
	}
	p2 = TN + 2447
	goto at
lI:
	TM = m.Env.PyObject_GetAttr(m, l7, A1)
	a = m.M
	bq = TM
	goto lJ
lK:
	TO = m.G1
	hy = m.Env.PyObject_Repr(m, bq)
	a = m.M
	if hy == 0 {
		mM = 0
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = mM
		TP = m.G1
		E = l1
		B = mM
		F = 673
		G = c
		C = bq
		H = TP + 2447
		D = mM
		I = l
		J = d
		K = g
		L = e
		N = f
		goto c
	}
	TQ = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[3])))
	TR = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	TS = m.G25
	if TR == TS {
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = hy
		goto dD
	}
	A3 = Fn1021(m, hy, TQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = A3
	TT = m.G1
	if A3 != 0 {
		goto dD
	}
	E = l1
	B = 0
	F = 673
	G = c
	C = bq
	H = TT + 2447
	D = es
	I = l
	J = d
	K = g
	L = e
	N = f
	goto c
lF:
	TX = m.Env.PyObject_GetAttr(m, l0, A4)
	a = m.M
	hz = TX
	goto lG
lH:
	A7 = 0
	A8 = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[30])))
	A9 = Fn1057(m, hz, TZ)
	a = m.M
	if !(A7 <= A9) {
		u = l1
		v = A7
		w = A6
		x = A8 + 2447
		y = g
		z = e
		A = f
		goto b
	}
	mN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Ba = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < Ba {
		goto fo
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = Bb
	if Bb != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
fo:
	Bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Bc
	if A9 == Bc {
		goto lL
	}
	hA = b + 116
	hB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	T1 = *(*int32)(unsafe.Add(a, uint32(hB)+92))
	mO = T1
lM:
	br = *(*int32)(unsafe.Add(a, uint32(mO)))
	if br == 0 {
		goto lN
	}
	T2 = m.G5
	if br != T2 {
		goto lO
	}
lN:
	Bd = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	if Bd != 0 {
		mO = Bd
		goto lM
	}
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	ao = et
	aQ = et
	aR = et
lP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	Bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Bg {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Bg + 1
lQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	T4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T5 = m.G22
	if T4 == T5 {
		goto lR
	}
	hD = -2147483647
	hE = hA
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	T6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T6
	T7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	T8 = Fn895(m, T7, hE, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T8
	hF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if hF == 0 {
		goto cG
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < Bl {
		goto cG
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Bm
	if Bm != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	mU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Bn = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < Bn {
		goto fp
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = Bo
	if Bo != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
fp:
	Bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Bp
	cT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	T9 = m.G1
	if cT == Bp {
		goto lS
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < Bq {
		goto fq
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = Br
	if Br != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
fq:
	Bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Bs
	if aQ == Bs {
		goto cH
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Bt {
		goto cH
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Bu
	if Bu != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cH:
	Bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Bv
	if aR == Bv {
		goto cI
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Bw {
		goto cI
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Bx
	if Bx != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cI:
	if ao == 0 {
		goto cJ
	}
	By = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < By {
		goto cJ
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Bz
	if Bz != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cJ:
	hG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Ua = *(*int32)(unsafe.Add(a, uint32(hG)+92))
	mV = Ua
lT:
	bs = *(*int32)(unsafe.Add(a, uint32(mV)))
	if bs == 0 {
		goto lU
	}
	Ub = m.G5
	if bs != Ub {
		goto lV
	}
lU:
	BA = *(*int32)(unsafe.Add(a, uint32(mV)+4))
	if BA != 0 {
		mV = BA
		goto lT
	}
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eu
	ev = eu
	hP = eu
	hQ = eu
lW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ev
	BY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < BY {
		goto lX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = BY + 1
lX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	Up = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Uq = m.G22
	if Up == Uq {
		goto lY
	}
	hR = -2147483647
	hS = hA
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	Ur = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ur
	Us = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Ut = Fn895(m, Us, hS, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Ut
	hT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if hT == 0 {
		goto cL
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < B3 {
		goto cL
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = B4
	if B4 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	B5 = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < B5 {
		goto fr
	}
	B6 = B5 + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = B6
	if B6 != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if hU != 0 {
		goto lZ
	}
	jf = 681
	goto dI
lL:
	CB = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[14])))
	nk = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[31])))
	UJ = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	h2 = m.Env.X_PyDict_GetItem_KnownHash(m, UI, nk, UJ)
	a = m.M
	if h2 == 0 {
		goto l0
	}
	CC = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < CC {
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(h2))) = CC + 1
l1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h2
l2:
	UP = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[12])))
	UQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	CH = *(*int32)(unsafe.Add(a, uint32(UQ)+72))
	if CH == 0 {
		goto l3
	}
	UR = m.T0[CH].(func(*base.Module, int32, int32) int32)(m, e, CG)
	a = m.M
	nl = UR
l4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nl
	UT = m.G1
	CI = 0
	aS = 688
	if nl != 0 {
		goto l5
	}
	n = l1
	o = aS
	p = UT + 2447
	q = CI
	r = g
	s = e
	t = f
	goto a
lO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	Be = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Be {
		goto l6
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = Be + 1
l6:
	hC = *(*int32)(unsafe.Add(a, uint32(br)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hC
	Bf = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < Bf {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = Bf + 1
l7:
	T3 = m.Env.PyException_GetTraceback(m, br)
	a = m.M
	ao = T3
	aQ = hC
	aR = br
	goto lP
lR:
	mP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Bh = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < Bh {
		goto l8
	}
	*(*int32)(unsafe.Add(a, uint32(mP))) = Bh + 1
l8:
	Bi = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < Bi {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(mQ))) = Bi + 1
l9:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mQ
	mS = 2
	mT = b + 112
	Bj = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < Bj {
		hD = mS
		hE = mT
		goto cF
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = Bk
	if Bk != 0 {
		hD = mS
		hE = mT
		goto cF
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
	hD = mS
	hE = mT
	goto cF
lV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	BW = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < BW {
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = BW + 1
ma:
	hO = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hO
	BX = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < BX {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = BX + 1
mb:
	Uo = m.Env.PyException_GetTraceback(m, bs)
	a = m.M
	ev = Uo
	hP = hO
	hQ = bs
	goto lW
lS:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hH == 0 {
		goto cM
	}
	BB = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < BB {
		goto cM
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = BC
	if BC != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
cM:
	BD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = BD
	hI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hI == BD {
		goto cN
	}
	BE = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < BE {
		goto cN
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = BF
	if BF != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
cN:
	BG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = BG
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if hJ == BG {
		goto cO
	}
	BH = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < BH {
		goto cO
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = BI
	if BI != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
cO:
	BJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = BJ
	hK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hK == BJ {
		goto cP
	}
	BK = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < BK {
		goto cP
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = BL
	if BL != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
cP:
	BM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = BM
	hL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if hL == BM {
		goto cQ
	}
	BN = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < BN {
		goto cQ
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = BO
	if BO != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Uc = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(hB)+88))
	Ud = m.G53
	BQ = 676
	if BP == 0 {
		bH = ao
		bI = BQ
		bJ = aQ
		bK = Uc + 2447
		e5 = aR
		goto n
	}
	if cT != 0 {
		goto mc
	}
	hM = 676
md:
	if cT != 0 {
		goto me
	}
	hN = T9 + 2447
mf:
	b7 = *(*int32)(unsafe.Add(a, uint32(BP)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(Ud)))
	if b7 == bt {
		goto E
	}
	Ue = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	BR = *(*int32)(unsafe.Add(a, uint32(Ue)+84))
	if BR&67108864 == 0 {
		goto mg
	}
	Uf = Fn900(m, b7, bt)
	a = m.M
	mZ = Uf
fs:
	if mZ != 0 {
		goto E
	}
	bH = ao
	bI = hM
	bJ = aQ
	bK = hN
	e5 = aR
	goto n
mc:
	hM = 0
	goto md
me:
	hN = 0
	goto mf
mg:
	Ug = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug)+84))
	if -1 < Uh {
		goto T
	}
	if -1 < BR {
		goto T
	}
	Ui = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if Ui&1073741824 == 0 {
		goto T
	}
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+87)))
	if Uj&64 == 0 {
		goto T
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b7)+172))
	if mW == 0 {
		goto mh
	}
	Uk = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(mW)+8))
	if 1 <= BS {
		goto mi
	}
	bH = ao
	bI = BQ
	bJ = aQ
	bK = Uk + 2447
	e5 = aR
	goto n
T:
	Un = m.Env.PyErr_GivenExceptionMatches(m, b7, bt)
	a = m.M
	mZ = Un
	goto fs
mh:
	mY = b7
mj:
	if mY == 0 {
		goto mk
	}
	BV = *(*int32)(unsafe.Add(a, uint32(mY)+128))
	if BV == bt {
		goto E
	}
	mY = BV
	goto mj
mi:
	BT = BS
	mX = mW + 16
ml:
	Ul = *(*int32)(unsafe.Add(a, uint32(mX)))
	if Ul == bt {
		goto E
	}
	BU = BT + -1
	if BU != 0 {
		BT = BU
		mX = mX + 4
		goto ml
	}
	bH = ao
	bI = hM
	bJ = aQ
	bK = hN
	e5 = aR
	goto n
mk:
	Um = m.G19
	mZ = base.B2i32(bt == Um)
	goto fs
lY:
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	BZ = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < BZ {
		goto mm
	}
	*(*int32)(unsafe.Add(a, uint32(m0))) = BZ + 1
mm:
	B0 = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < B0 {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(m1))) = B0 + 1
mn:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = m1
	m3 = 2
	m4 = b + 112
	B1 = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < B1 {
		hR = m3
		hS = m4
		goto cK
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = B2
	if B2 != 0 {
		hR = m3
		hS = m4
		goto cK
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
	hR = m3
	hS = m4
	goto cK
lZ:
	B7 = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < B7 {
		goto ft
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = B8
	if B8 != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
ft:
	B9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B9
	Ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Ca {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Ca + 1
mo:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	Uu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Uv = m.G22
	if Uu == Uv {
		goto mp
	}
	hV = -2147483647
	hW = hA
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	Uw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Uw
	Ux = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Uy = Fn895(m, Ux, hW, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Uy
	hX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hX == 0 {
		goto cS
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Cf {
		goto cS
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Cg
	if Cg != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	nb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ch = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < Ch {
		goto fu
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = Ci
	if Ci != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if hY != 0 {
		goto mq
	}
	jf = 682
	goto dI
mp:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Cb = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < Cb {
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(m6))) = Cb + 1
mr:
	Cc = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < Cc {
		goto ms
	}
	*(*int32)(unsafe.Add(a, uint32(m7))) = Cc + 1
ms:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m7
	m9 = 2
	na = b + 112
	Cd = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Cd {
		hV = m9
		hW = na
		goto cR
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = Ce
	if Ce != 0 {
		hV = m9
		hW = na
		goto cR
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
	hV = m9
	hW = na
	goto cR
mq:
	Cj = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < Cj {
		goto fv
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = Ck
	if Ck != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
fv:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cU
	Fn871(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU
	Fn871(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	Fn871(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU
	Cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Cl {
		goto mt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Cl + 1
mt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	Cm = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[32])))
	Cn = Fn883(m, Uz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Cn
	Co = 686
	if Cn == 0 {
		u = l1
		v = cU
		w = Co
		x = Cm + 2447
		y = g
		z = e
		A = f
		goto b
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	UA = *(*int32)(unsafe.Add(a, uint32(nc)+4))
	UB = m.G22
	if UA == UB {
		goto mu
	}
	hZ = -2147483647
	h0 = hA
cT:
	UC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = UC
	UD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = UD
	UE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	UF = Fn895(m, UE, h0, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = UF
	UG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn871(m, UG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ni = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Ct = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < Ct {
		goto fw
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = Cu
	if Cu != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	nj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Cv = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < Cv {
		goto fx
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = Cw
	if Cw != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
fx:
	Cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Cx
	UH = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if h1 != 0 {
		goto mv
	}
	u = l1
	v = Cx
	w = Co
	x = UH + 2447
	y = g
	z = e
	A = f
	goto b
mu:
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(nc)+8))
	Cp = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < Cp {
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(nd))) = Cp + 1
mw:
	Cq = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < Cq {
		goto mx
	}
	*(*int32)(unsafe.Add(a, uint32(ne))) = Cq + 1
mx:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ne
	ng = 2
	nh = b + 112
	Cr = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < Cr {
		hZ = ng
		h0 = nh
		goto cT
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = Cs
	if Cs != 0 {
		hZ = ng
		h0 = nh
		goto cT
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
	hZ = ng
	h0 = nh
	goto cT
mv:
	Cy = *(*int32)(unsafe.Add(a, uint32(h1)))
	if !(Cy <= 1073741823) {
		h = l1
		aT = b + 152
		i = g
		j = e
		k = f
		goto g
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = Cz
	CA = b + 152
	if Cz == 0 {
		it = l1
		iu = CA
		iv = h1
		iw = g
		ix = e
		iy = f
		goto G
	}
	h = l1
	aT = CA
	i = g
	j = e
	k = f
	goto g
l0:
	CD = m.Env.PyErr_Occurred(m)
	a = m.M
	if CD == 0 {
		goto fy
	}
	UK = m.G17
	UL = *(*int32)(unsafe.Add(a, uint32(UK)))
	UM = m.Env.PyErr_GivenExceptionMatches(m, CD, UL)
	a = m.M
	if UM != 0 {
		goto my
	}
	CE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = CE
	UN = m.G1
	n = l1
	o = 688
	p = UN + 2447
	q = CE
	r = g
	s = e
	t = f
	goto a
fy:
	CF = Fn899(m, nk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = CF
	UO = m.G1
	if CF != 0 {
		goto l2
	}
	n = l1
	o = 688
	p = UO + 2447
	q = 0
	r = g
	s = e
	t = f
	goto a
my:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto fy
l3:
	US = m.Env.PyObject_GetAttr(m, e, CG)
	a = m.M
	nl = US
	goto l4
l5:
	h3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h3
	UU = m.G1
	if h3 == 0 {
		n = l1
		o = aS
		p = UU + 2447
		q = CI
		r = g
		s = e
		t = f
		goto a
	}
	UV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(h3)+16)) = UV
	CJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < CJ {
		CK = h3
		goto mz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = CJ + 1
	UW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	CK = UW
mz:
	*(*int32)(unsafe.Add(a, uint32(CK)+20)) = e
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nm
	UX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	UY = m.G32
	if UX != UY {
		goto mA
	}
	CL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < CL {
		goto mB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = CL + 1
mB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	CM = f
mC:
	U0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	CN = m.Env.PyNumber_Add(m, U0, CM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = CN
	U1 = m.G1
	if CN != 0 {
		goto mD
	}
	n = l1
	o = aS
	p = U1 + 2447
	q = nm
	r = g
	s = e
	t = f
	goto a
mA:
	nn = m.Env.PySequence_Tuple(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nn
	UZ = m.G1
	if nn != 0 {
		CM = nn
		goto mC
	}
	n = l1
	o = aS
	p = UZ + 2447
	q = nm
	r = g
	s = e
	t = f
	goto a
mD:
	no = *(*int32)(unsafe.Add(a, uint32(b)+156))
	CO = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < CO {
		goto fz
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = CP
	if CP != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(b)+148))
	CQ = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < CQ {
		goto fA
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = CR
	if CR != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	U2 = m.G5
	if g == U2 {
		CS = m.G1
		U3 = m.G13
		U4 = *(*int32)(unsafe.Add(a, uint32(U3)))
		m.Env.PyErr_SetString(m, U4, CS+49899)
		a = m.M
		U5 = m.G5
		n = l1
		o = aS
		p = CS + 2447
		q = 0
		r = U5
		s = e
		t = f
		goto a
	}
	U6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U7 = m.G10
	if U6 != U7 {
		goto mE
	}
	nq = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nq
	U8 = m.G1
	if nq != 0 {
		ns = nq
		goto fB
	}
	n = l1
	o = aS
	p = U8 + 2447
	q = 0
	r = g
	s = e
	t = f
	goto a
fB:
	CU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	nt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Vb = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	CV = *(*int32)(unsafe.Add(a, uint32(Vb)+64))
	if CV == 0 {
		goto mF
	}
	Vc = m.G1
	Vd = m.Env.Py_EnterRecursiveCall(m, Vc+8445)
	a = m.M
	if Vd != 0 {
		goto cU
	}
	CW = m.T0[CV].(func(*base.Module, int32, int32, int32) int32)(m, nt, CU, ns)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if CW == 0 {
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = CW
mH:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	CZ = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < CZ {
		goto fC
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = C0
	if C0 != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	nv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	C1 = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < C1 {
		goto fD
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = C2
	if C2 != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	nw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	C3 = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < C3 {
		goto fE
	}
	C4 = C3 + -1
	*(*int32)(unsafe.Add(a, uint32(nw))) = C4
	if C4 != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(b)+156))
	C5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C5 {
		goto fF
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = C6
	if C6 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
fF:
	nx = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	h4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Vk = *(*int32)(unsafe.Add(a, uint32(h4)+92))
	ny = Vk
mI:
	bu = *(*int32)(unsafe.Add(a, uint32(ny)))
	if bu == 0 {
		goto mJ
	}
	Vl = m.G5
	if bu != Vl {
		goto mK
	}
mJ:
	C7 = *(*int32)(unsafe.Add(a, uint32(ny)+4))
	if C7 != 0 {
		ny = C7
		goto mI
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ex
	b8 = ex
	bv = ex
	b9 = ex
mL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	Da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Da {
		goto mM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Da + 1
mM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	Vn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vo = m.G22
	if Vn == Vo {
		goto mN
	}
	h6 = nx
	h7 = -2147483647
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ew
	Vp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Vp
	Vq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Vr = Fn895(m, Vq, h6, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Vr
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if h8 == 0 {
		goto cW
	}
	Df = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < Df {
		goto cW
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = Dg
	if Dg != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	nE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Dh = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < Dh {
		goto fG
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = Di
	if Di != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
fG:
	Dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Dj
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h9 == Dj {
		goto mO
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Dk {
		goto fH
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Dl
	if Dl != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
fH:
	Dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Dm
	if b8 == Dm {
		goto cX
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Dn {
		goto cX
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Do
	if Do != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cX:
	Dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Dp
	if b9 == Dp {
		goto cY
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Dq {
		goto cY
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Dr
	if Dr != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cY:
	Ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Ds
	if bv == Ds {
		goto cZ
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Dt {
		goto cZ
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Du
	if Du != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cZ:
	Dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Dv
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Dv
	Dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Dw {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Dw + 1
mP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	Vs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vt = m.G22
	if Vs == Vt {
		goto mQ
	}
	im = -2147483647
	in = nx
c0:
	Wk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Wk
	Wl = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Wm
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Wo = Fn895(m, Wn, in, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Wo
	io = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if io == 0 {
		goto c1
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < Ep {
		goto c1
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = Eq
	if Eq != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
c1:
	Er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Er
	nU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Es = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < Es {
		goto fI
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = Et
	if Et != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	Wp = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ip != 0 {
		goto mR
	}
	ch = 694
	ci = Wp + 2447
	cj = Er
	goto i
mE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	CT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = CT
	U9 = m.G10
	nr = Fn895(m, U9, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nr
	Va = m.G1
	if nr != 0 {
		ns = nr
		goto fB
	}
	n = l1
	o = aS
	p = Va + 2447
	q = CT
	r = g
	s = e
	t = f
	goto a
mF:
	CY = m.Env.PyObject_Call(m, nt, CU, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = CY
	Vj = m.G1
	if CY != 0 {
		goto mH
	}
	n = l1
	o = aS
	p = Vj + 2447
	q = 0
	r = g
	s = e
	t = f
	goto a
cU:
	CX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = CX
	Vi = m.G1
	u = l1
	v = CX
	w = aS
	x = Vi + 2447
	y = g
	z = e
	A = f
	goto b
mG:
	Ve = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ve != 0 {
		goto cU
	}
	Vf = m.G1
	Vg = m.G18
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)))
	m.Env.PyErr_SetString(m, Vh, Vf+40250)
	a = m.M
	goto cU
mK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	C8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < C8 {
		goto mS
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = C8 + 1
mS:
	h5 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h5
	C9 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < C9 {
		goto mT
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = C9 + 1
mT:
	Vm = m.Env.PyException_GetTraceback(m, bu)
	a = m.M
	b8 = h5
	bv = Vm
	b9 = bu
	goto mL
mN:
	nz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Db = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < Db {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(nz))) = Db + 1
mU:
	Dc = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < Dc {
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(nA))) = Dc + 1
mV:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nA
	nC = 2
	nD = b + 112
	Dd = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < Dd {
		h6 = nD
		h7 = nC
		goto cV
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = De
	if De != 0 {
		h6 = nD
		h7 = nC
		goto cV
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
	h6 = nD
	h7 = nC
	goto cV
mQ:
	nP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	El = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < El {
		goto mW
	}
	*(*int32)(unsafe.Add(a, uint32(nP))) = El + 1
mW:
	Em = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < Em {
		goto mX
	}
	*(*int32)(unsafe.Add(a, uint32(nQ))) = Em + 1
mX:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nQ
	nS = 2
	nT = b + 112
	En = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < En {
		im = nS
		in = nT
		goto c0
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = Eo
	if Eo != 0 {
		im = nS
		in = nT
		goto c0
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
	im = nS
	in = nT
	goto c0
mO:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ia == 0 {
		goto c2
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Dx {
		goto c2
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Dy
	if Dy != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
c2:
	Dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Dz
	ib = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ib == Dz {
		goto c3
	}
	DA = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < DA {
		goto c3
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = DB
	if DB != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
c3:
	DC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = DC
	ic = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ic == DC {
		goto c4
	}
	DD = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < DD {
		goto c4
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = DE
	if DE != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
c4:
	DF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = DF
	id = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if id == DF {
		goto c5
	}
	DG = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < DG {
		goto c5
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = DH
	if DH != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
c5:
	DI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = DI
	DJ = *(*int32)(unsafe.Add(a, uint32(h4)+88))
	Vu = m.G53
	DK = 690
	if DJ == DI {
		cX = b8
		cY = bv
		cZ = DK
		nO = b9
		goto fJ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(DJ)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(Vu)))
	if bw == ap {
		goto mY
	}
	Vv = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	DL = *(*int32)(unsafe.Add(a, uint32(Vv)+84))
	if DL&67108864 == 0 {
		goto mZ
	}
	Vw = Fn900(m, bw, ap)
	a = m.M
	nJ = Vw
fK:
	if nJ == 0 {
		cX = b8
		cY = bv
		cZ = DK
		nO = b9
		goto fJ
	}
mY:
	DS = m.G1
	Fn886(m, DS+53687, 690, DS+2447)
	a = m.M
	Fn887(m, h4, b+156, b+140, b+148)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	DT = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < DT {
		ca = nK
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(nK))) = DT + 1
	VD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ca = VD
m0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ca
	DU = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < DU {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = DU + 1
m1:
	ez = 692
	VE = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[2])))
	cV = Fn883(m, VF)
	a = m.M
	if cV != 0 {
		goto m2
	}
	Ea = 0
	Eb = ez
m3:
	eC = 0
	eD = Ea
	eE = Eb
U:
	ij = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	Fn871(m, eD)
	a = m.M
	V5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, V5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn871(m, eC)
	a = m.M
	V6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, V6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bx
	Fn1031(m, ij, b+84, b+80, b+76)
	a = m.M
	Fn887(m, ij, b+96, b+92, b+88)
	a = m.M
	Ec = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Ec {
		goto fL
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Ed
	if Ed != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
fL:
	V7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	V8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	V9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn888(m, ij, V7, V8, V9)
	a = m.M
	Wa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Wb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Wc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn925(m, ij, Wa, Wb, Wc)
	a = m.M
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cW
	Wd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	We = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Wf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cX = Wf
	cY = Wd
	cZ = eE
	nO = We
fJ:
	Ee = *(*int32)(unsafe.Add(a, uint32(h4)+92))
	ik = *(*int32)(unsafe.Add(a, uint32(Ee)))
	*(*int32)(unsafe.Add(a, uint32(Ee))) = nO
	if ik == 0 {
		goto c6
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < Ef {
		goto c6
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = Eg
	if Eg != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
c6:
	if cX == 0 {
		goto c7
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Eh {
		goto c7
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Ei
	if Ei != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
c7:
	Wg = m.G1
	il = 0
	if cY != 0 {
		goto m4
	}
	ch = cZ
	ci = Wg + 2447
	cj = il
	goto i
mZ:
	Vx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	Vy = *(*int32)(unsafe.Add(a, uint32(Vx)+84))
	if -1 < Vy {
		goto V
	}
	if -1 < DL {
		goto V
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	if Vz&1073741824 == 0 {
		goto V
	}
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if VA&64 == 0 {
		goto V
	}
	DM = 1
	if bw == ap {
		ey = DM
		goto w
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bw)+172))
	if nF == 0 {
		goto m5
	}
	DN = *(*int32)(unsafe.Add(a, uint32(nF)+8))
	if 1 <= DN {
		goto m6
	}
	DR = 0
m7:
	nJ = DR
	goto fK
V:
	VC = m.Env.PyErr_GivenExceptionMatches(m, bw, ap)
	a = m.M
	nJ = VC
	goto fK
w:
	DR = ey
	goto m7
m5:
	nI = bw
m8:
	if nI == 0 {
		goto m9
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(nI)+128))
	if DQ != ap {
		nI = DQ
		goto m8
	}
	ey = DM
	goto w
m6:
	nG = nF + 16
	nH = DN + -1
na:
	DO = *(*int32)(unsafe.Add(a, uint32(nG)))
	DP = base.B2i32(DO == ap)
	if DO == ap {
		ey = DP
		goto w
	}
	if nH != 0 {
		nG = nG + 4
		nH = nH + -1
		goto na
	}
	ey = DP
	goto w
m9:
	VB = m.G19
	ey = base.B2i32(ap == VB)
	goto w
m2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ie
	V = Fn895(m, cV, b+116, -2147483647)
	a = m.M
	if V == ie {
		eC = ie
		eD = cV
		eE = ez
		goto U
	}
	DV = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < DV {
		goto fM
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = DW
	if DW != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
fM:
	nL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	VG = m.G25
	if nL != VG {
		goto nb
	}
	DX = *(*int32)(unsafe.Add(a, uint32(V)))
	if DX <= 1073741823 {
		goto nc
	}
	aq = V
c8:
	D0 = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = VT
	VU = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = VU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	VV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	D1 = 31
	D2 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	eA = Fn1025(m, b+112, 3, VV+D1, D2<<25>>(uint(D1)%32)+int32(uint32(D2)>>2)&7)
	a = m.M
	if eA != 0 {
		goto nd
	}
	eC = ie
	eD = aq
	eE = ez
	goto U
fN:
	if 1073741823 < nM {
		aq = ih
		goto c8
	}
	DZ = nM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = DZ
	if DZ != 0 {
		aq = ih
		goto c8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aq = ih
	goto c8
nb:
	VH = m.G24
	if nL != VH {
		goto ne
	}
	VI = m.G24
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)+44))
	VK = m.T0[VJ].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	ig = VK
fO:
	if ig != 0 {
		goto nf
	}
	eC = V
	eD = 0
	eE = ez
	goto U
nc:
	DY = DX + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = DY
	nM = DY
	ih = V
	goto fN
ne:
	VL = m.G23
	if nL == VL {
		VM = m.G23
		VN = *(*int32)(unsafe.Add(a, uint32(VM)+44))
		VO = m.T0[VN].(func(*base.Module, int32) int32)(m, V)
		a = m.M
		ig = VO
		goto fO
	}
	VP = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[3])))
	VR = m.Env.PyObject_Format(m, V, VQ)
	a = m.M
	ig = VR
	goto fO
nf:
	VS = *(*int32)(unsafe.Add(a, uint32(V)))
	nM = VS
	ih = ig
	goto fN
nd:
	D3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < D3 {
		goto fP
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = D4
	if D4 != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
fP:
	VW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = VW
	VX = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eA
	nN = 0
	VZ = m.Env.PyObject_VectorcallMethod(m, VY, b+64, int32(-2147483646), nN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = VZ
	V0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, V0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nN
	D5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < D5 {
		goto fQ
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = D6
	if D6 != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
fQ:
	D7 = 0
	ii = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ii == D7 {
		eC = D7
		eD = nN
		eE = ez
		goto U
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < D8 {
		goto fR
	}
	D9 = D8 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = D9
	if D9 != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
fR:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eB
	V1 = m.Env.PyThreadState_Get(m)
	a = m.M
	V2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	V3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	V4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn925(m, V1, V2, V3, V4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eB
	Ea = eB
	Eb = 693
	goto m3
m4:
	Wh = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(cY)))
	if !(Ej <= 1073741823) {
		ch = cZ
		ci = Wh + 2447
		cj = il
		goto i
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Ek
	Wi = m.G1
	if Ek != 0 {
		ch = cZ
		ci = Wi + 2447
		cj = il
		goto i
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	Wj = m.G1
	ch = cZ
	ci = Wj + 2447
	cj = il
	goto i
mR:
	Eu = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Eu {
		goto fS
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Ev
	if Ev != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
fS:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nV
	Ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Ew {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Ew + 1
ng:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	Ex = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[17])))
	Ey = Fn883(m, Wq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Ey
	Ez = 695
	if Ey == 0 {
		ch = Ez
		ci = Ex + 2447
		cj = nV
		goto i
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Wr = *(*int32)(unsafe.Add(a, uint32(nW)+4))
	Ws = m.G22
	if Wr == Ws {
		goto nh
	}
	iq = -2147483647
	ir = nx
c9:
	Wt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Wt
	Wu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Wu
	Wv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ww = Fn895(m, Wv, ir, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Ww
	Wx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, Wx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	EE = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < EE {
		goto fT
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(n2))) = EF
	if EF != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	EG = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < EG {
		goto fU
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = EH
	if EH != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
fU:
	EI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = EI
	Wy = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if is != 0 {
		goto ni
	}
	ch = Ez
	ci = Wy + 2447
	cj = EI
	goto i
nh:
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(nW)+8))
	EA = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < EA {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(nX))) = EA + 1
nj:
	EB = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < EB {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(nY))) = EB + 1
nk:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nY
	n0 = 2
	n1 = b + 112
	EC = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < EC {
		iq = n0
		ir = n1
		goto c9
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = ED
	if ED != 0 {
		iq = n0
		ir = n1
		goto c9
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
	iq = n0
	ir = n1
	goto c9
ni:
	EJ = *(*int32)(unsafe.Add(a, uint32(is)))
	if !(EJ <= 1073741823) {
		h = ew
		aT = b + 148
		i = g
		j = e
		k = f
		goto g
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = EK
	EL = b + 148
	if EK != 0 {
		h = ew
		aT = EL
		i = g
		j = e
		k = f
		goto g
	}
	it = ew
	iu = EL
	iv = is
	iw = g
	ix = e
	iy = f
	goto G
dN:
	Xb = m.G5
	if l4 == Xb {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	Fy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Fy {
		goto nl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Fy + 1
nl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	om = 0
	Xc = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[34])))
	Fz = m.Env.PyObject_VectorcallMethod(m, Xd, b+112, int32(-2147483645), om)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Fz
	iF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if iF == om {
		eF = Fz
		goto nm
	}
	FA = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < FA {
		goto fW
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = FB
	if FB != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
fW:
	Xe = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eF = Xe
nm:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Xf = m.G1
	if eF != 0 {
		goto nn
	}
	n = h
	o = 769
	p = Xf + 2447
	q = om
	r = i
	s = j
	t = k
	goto a
io:
	WE = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[35])))
	WF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ER = *(*int32)(unsafe.Add(a, uint32(WF)+72))
	if ER == 0 {
		goto no
	}
	WG = m.T0[ER].(func(*base.Module, int32, int32) int32)(m, l0, EQ)
	a = m.M
	iA = WG
np:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iA
	WI = m.G1
	if iA != 0 {
		goto nq
	}
	n = h
	o = n6
	p = WI + 2447
	q = n5
	r = i
	s = j
	t = k
	goto a
no:
	WH = m.Env.PyObject_GetAttr(m, l0, EQ)
	a = m.M
	iA = WH
	goto np
nq:
	WJ = m.G1
	ES = 0
	WK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ET = m.Env.PySequence_Contains(m, iA, WK)
	a = m.M
	if !(ES <= ET) {
		n = h
		o = n6
		p = WJ + 2447
		q = ES
		r = i
		s = j
		t = k
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	EU = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < EU {
		goto fX
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(n7))) = EV
	if EV != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, n7)
	a = m.M
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	EW = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < EW {
		goto fY
	}
	EX = EW + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = EX
	if EX != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if ET != 1 {
		goto nr
	}
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n9
	EY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < EY {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = EY + 1
ns:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	EZ = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[36])))
	E0 = Fn883(m, WL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E0
	by = 759
	if E0 != 0 {
		goto nt
	}
	n = h
	o = by
	p = EZ + 2447
	q = n9
	r = i
	s = j
	t = k
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto dN
fZ:
	m.Env.X_Py_Dealloc(m, Fx)
	a = m.M
	goto x
nr:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	Ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Ft {
		goto nu
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Ft + 1
nu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	ol = 0
	Fu = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[37])))
	W9 = m.Env.PyObject_VectorcallMethod(m, W8, b+112, int32(-2147483646), ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W9
	Xa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, Xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ol
	iE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iE != 0 {
		goto nv
	}
	n = h
	o = 761
	p = Fu + 2447
	q = ol
	r = i
	s = j
	t = k
	goto a
nt:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l0
	E1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < E1 {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = E1 + 1
nw:
	WM = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[35])))
	WN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E3 = *(*int32)(unsafe.Add(a, uint32(WN)+72))
	if E3 == 0 {
		goto nx
	}
	WO = m.T0[E3].(func(*base.Module, int32, int32) int32)(m, l0, E2)
	a = m.M
	bz = WO
ny:
	WQ = m.G1
	if bz != 0 {
		goto nz
	}
	n = h
	o = by
	p = WQ + 2447
	q = n9
	r = i
	s = j
	t = k
	goto a
nx:
	WP = m.Env.PyObject_GetAttr(m, l0, E2)
	a = m.M
	bz = WP
	goto ny
nz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oa
	E4 = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[15])))
	c0 = Fn895(m, WR, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c0
	if c0 == 0 {
		E = h
		B = 0
		F = by
		G = c
		C = bz
		H = E4 + 2447
		D = oa
		I = l
		J = d
		K = i
		L = j
		N = k
		goto c
	}
	WS = m.G1
	c1 = Fn1030(m, bz, c0)
	a = m.M
	if c1 == 0 {
		E = h
		B = 0
		F = by
		G = c
		C = bz
		H = WS + 2447
		D = oa
		I = l
		J = d
		K = i
		L = j
		N = k
		goto c
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < E5 {
		goto f0
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = E6
	if E6 != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
f0:
	E7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < E7 {
		goto f1
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = E8
	if E8 != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
f1:
	ob = 0
	c2 = Fn896(m, c1, ob, ob)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	WT = m.G1
	if c2 == 0 {
		E = h
		B = c1
		F = by
		G = c
		C = 0
		H = WT + 2447
		D = ob
		I = l
		J = d
		K = i
		L = j
		N = k
		goto c
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < E9 {
		goto f2
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = Fa
	if Fa != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
f2:
	WU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = WU
	WV = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c2
	oc = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, WW, b+112, int32(-2147483646), oc)
	a = m.M
	WX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, WX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oc
	Fb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Fb {
		goto f3
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Fc
	if Fc != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	WY = m.G1
	if c3 == 0 {
		n = h
		o = by
		p = WY + 2447
		q = oc
		r = i
		s = j
		t = k
		goto a
	}
	Fd = 0
	WZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c4 = Fn997(m, WZ, c3, Fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	W0 = m.G1
	if c4 == 0 {
		E = h
		B = 0
		F = by
		G = c
		C = Fd
		H = W0 + 2447
		D = c3
		I = l
		J = d
		K = i
		L = j
		N = k
		goto c
	}
	od = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fe = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < Fe {
		goto f4
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = Ff
	if Ff != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	Fg = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Fg {
		goto f5
	}
	Fh = Fg + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Fh
	if Fh != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
f5:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+148))
	W1 = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	W2 = m.G22
	if W1 == W2 {
		goto nA
	}
	iB = -2147483647
	iC = b + 116
da:
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	W5 = Fn895(m, W4, iC, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W5
	W6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, W6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	Fm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Fm {
		goto f6
	}
	Fn = Fm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Fn
	if Fn != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ok = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fo = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < Fo {
		goto f7
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = Fp
	if Fp != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
f7:
	Fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Fq
	W7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iD != 0 {
		goto nB
	}
	n = h
	o = by
	p = W7 + 2447
	q = Fq
	r = i
	s = j
	t = k
	goto a
nA:
	of = *(*int32)(unsafe.Add(a, uint32(oe)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = of
	og = *(*int32)(unsafe.Add(a, uint32(oe)+8))
	Fi = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < Fi {
		goto nC
	}
	*(*int32)(unsafe.Add(a, uint32(of))) = Fi + 1
nC:
	Fj = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < Fj {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(og))) = Fj + 1
nD:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = og
	oi = 2
	oj = b + 112
	Fk = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < Fk {
		iB = oi
		iC = oj
		goto da
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = Fl
	if Fl != 0 {
		iB = oi
		iC = oj
		goto da
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
	iB = oi
	iC = oj
	goto da
nB:
	Fr = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < Fr {
		goto x
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = Fs
	if Fs == 0 {
		Fx = iD
		goto fZ
	}
	goto x
nv:
	Fv = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < Fv {
		goto x
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = Fw
	if Fw != 0 {
		goto x
	}
	Fx = iE
	goto fZ
fV:
	Xg = m.G5
	if l5 == Xg {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	FE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < FE {
		goto nE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = FE + 1
nE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	on = 0
	FF = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[39])))
	Xi = m.Env.PyObject_VectorcallMethod(m, Xh, b+112, int32(-2147483645), on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Xi
	Xj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, Xj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = on
	iG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iG != 0 {
		goto nF
	}
	n = h
	o = 772
	p = FF + 2447
	q = on
	r = i
	s = j
	t = k
	goto a
nn:
	FC = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < FC {
		goto f9
	}
	FD = FC + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = FD
	if FD != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto fV
f8:
	Xk = m.G5
	if l3 == Xk {
		goto ga
	}
	Xl = m.G5
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l6 != Xl {
		goto nG
	}
	Fn882(m, bA, b+100, b+104, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	FI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < FI {
		goto nH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = FI + 1
nH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Xm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xn = m.G22
	if Xm == Xn {
		goto nI
	}
	iH = -2147483647
	cb = c
	iI = b + 116
db:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	Xo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Xo
	Xp = Fn895(m, cb, iI, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Xp
	Xq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, Xq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	FN = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < FN {
		goto gb
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = FO
	if FO != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
gb:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iJ == 0 {
		goto nJ
	}
	FP = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < FP {
		goto gc
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = FQ
	if FQ != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
gc:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	Xr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn871(m, Xr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	Xs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn871(m, Xs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	Xt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn871(m, Xt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c6
	FR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < FR {
		goto nK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = FR + 1
nK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	FS = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[40])))
	FT = Fn883(m, Xu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = FT
	FU = 781
	if FT != 0 {
		goto nL
	}
	n = h
	o = FU
	p = FS + 2447
	q = c6
	r = i
	s = j
	t = k
	goto a
nF:
	FG = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < FG {
		goto gd
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = FH
	if FH != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto f8
ge:
	aaC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aaD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aaE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn888(m, bA, aaC, aaD, aaE)
	a = m.M
	aaF = m.G1
	u = h
	v = aU
	w = Iq
	x = aaF + 2447
	y = i
	z = j
	A = k
	goto b
k:
	jd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = je
	Fn871(m, dk)
	a = m.M
	aat = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, aat)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = je
	aau = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, aau)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = je
	aav = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, aav)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = je
	Fn1031(m, jd, b+88, b+92, b+96)
	a = m.M
	Fn887(m, jd, b+76, b+80, b+84)
	a = m.M
	Io = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Io {
		goto gf
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Ip
	if Ip != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
gf:
	aaw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn888(m, jd, aaw, aax, aay)
	a = m.M
	aaz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aaA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aaB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn925(m, jd, aaz, aaA, aaB)
	a = m.M
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl
	Iq = dj
	goto ge
gg:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Ic = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < Ic {
		goto gh
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(pp))) = Id
	if Id != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, pp)
	a = m.M
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	pq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pq
	Ie = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aaj
	aak = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aak
	aal = *(*int32)(unsafe.Add(a, uint32(pq)+8))
	If = *(*int32)(unsafe.Add(a, uint32(pq)+16))
	Ig = Fn1025(m, b+112, 3, aal+23, If<<25>>31+int32(uint32(If)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Ig
	if Ig != 0 {
		goto nM
	}
	dj = eG
	dk = W
	goto k
gi:
	aaf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn888(m, iV, aaf, aag, aah)
	a = m.M
	aai = m.G1
	u = h
	v = bD
	w = Ib
	x = aai + 2447
	y = i
	z = j
	A = k
	goto b
l:
	jb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eS
	Fn871(m, dh)
	a = m.M
	Fn871(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eS
	Z7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, Z7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	Z8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, Z8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eS
	Fn1031(m, jb, b+88, b+92, b+96)
	a = m.M
	Fn887(m, jb, b+76, b+80, b+84)
	a = m.M
	H9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < H9 {
		goto gj
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = Ia
	if Ia != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
gj:
	Z9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aaa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn888(m, jb, Z9, aaa, aab)
	a = m.M
	aac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn925(m, jb, aac, aad, aae)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = di
	Ib = dg
	goto gi
gk:
	HZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < HZ {
		goto gl
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = H0
	if H0 != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
gl:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pn
	H1 = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ZW
	ZX = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ZX
	ZY = *(*int32)(unsafe.Add(a, uint32(pn)+8))
	H2 = *(*int32)(unsafe.Add(a, uint32(pn)+16))
	eQ = Fn1025(m, b+112, 3, ZY+23, H2<<25>>31+int32(uint32(H2)>>2)&7)
	a = m.M
	if eQ != 0 {
		goto nN
	}
	dg = eO
	dh = 0
	goto l
ga:
	HW = m.G5
	HX = *(*int32)(unsafe.Add(a, uint32(HW)))
	if 1073741823 < HX {
		dw = h
		qq = HW
		dx = c
		dy = l
		dz = d
		dA = i
		dB = j
		dC = k
		goto dn
	}
	HY = m.G5
	*(*int32)(unsafe.Add(a, uint32(HY))) = HX + 1
	dw = h
	qq = HY
	dx = c
	dy = l
	dz = d
	dA = i
	dB = j
	dC = k
	goto dn
y:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto ga
gm:
	m.Env.X_Py_Dealloc(m, HV)
	a = m.M
	goto y
nG:
	Fn882(m, bA, b+108, b+104, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Gb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Gb {
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Gb + 1
nO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	XY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XZ = m.G22
	if XY == XZ {
		goto nP
	}
	iO = -2147483647
	iP = b + 116
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l6
	X0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X0
	X1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	X2 = Fn895(m, X1, iP, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X2
	X3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn871(m, X3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Gg = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < Gg {
		goto gn
	}
	Gh = Gg + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = Gh
	if Gh != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
gn:
	Gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Gi
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if iQ == Gi {
		goto nQ
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < Gj {
		goto gp
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = Gk
	if Gk != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
gp:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eJ
	X4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn871(m, X4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eJ
	X5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn871(m, X5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	X6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn871(m, X6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eJ
	Gl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Gl {
		goto nR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Gl + 1
nR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	X7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X8 = m.G22
	if X7 == X8 {
		goto nS
	}
	iS = b + 116
	iT = -2147483647
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	YX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = YX
	YY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	YZ = Fn895(m, YY, iS, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = YZ
	Y0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, Y0)
	a = m.M
	GO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = GO
	oR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	GP = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < GP {
		goto gq
	}
	GQ = GP + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = GQ
	if GQ != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Y1 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iU != 0 {
		goto nT
	}
	n = h
	o = 792
	p = Y1 + 2447
	q = GO
	r = i
	s = j
	t = k
	goto a
nI:
	oo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oo
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	FJ = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < FJ {
		goto nU
	}
	*(*int32)(unsafe.Add(a, uint32(oo))) = FJ + 1
nU:
	FK = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < FK {
		goto nV
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = FK + 1
nV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	op = 2
	oq = b + 112
	FL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < FL {
		iH = op
		cb = c5
		iI = oq
		goto db
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = FM
	if FM != 0 {
		iH = op
		cb = c5
		iI = oq
		goto db
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	iH = op
	cb = c5
	iI = oq
	goto db
nL:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+140))
	XS = *(*int32)(unsafe.Add(a, uint32(ou)+4))
	XT = m.G22
	if XS == XT {
		goto nW
	}
	iL = b + 116
	iM = -2147483647
	eI = 0
de:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eI
	XU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = XU
	XV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	XW = Fn895(m, XV, iL, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = XW
	Fn871(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	oz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	F4 = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < F4 {
		goto gr
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(oz))) = F5
	if F5 != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, oz)
	a = m.M
gr:
	F6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F6
	oA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	F7 = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < F7 {
		goto gs
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = F8
	if F8 != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, oA)
	a = m.M
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	XX = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if iN != 0 {
		goto nX
	}
	n = h
	o = FU
	p = XX + 2447
	q = F6
	r = i
	s = j
	t = k
	goto a
nJ:
	aU = 0
	Fn871(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	Xv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, Xv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aU
	Xw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, Xw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aU
	Fn871(m, aU)
	a = m.M
	Xx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, Xx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	Xy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, Xy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	Xz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn871(m, Xz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	XA = m.G53
	XB = *(*int32)(unsafe.Add(a, uint32(XA)))
	XC = Fn885(m, bA, XB)
	a = m.M
	if XC == 0 {
		Iq = 777
		goto ge
	}
	FV = m.G1
	Fn886(m, FV+53687, 777, FV+2447)
	a = m.M
	Fn887(m, bA, b+140, b+72, b+148)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iK {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = iK + 1
	if iK == 1073741823 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = iK + 2
gt:
	XD = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[2])))
	or = Fn883(m, XE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = or
	eG = 779
	if or == 0 {
		dj = eG
		dk = W
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	FW = Fn895(m, or, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = FW
	if FW == 0 {
		dj = eG
		dk = W
		goto k
	}
	os = *(*int32)(unsafe.Add(a, uint32(b)+144))
	FX = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < FX {
		goto gu
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = FY
	if FY != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ot = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	XF = m.G25
	if ot != XF {
		goto nY
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if FZ < 1073741824 {
		goto nZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	goto gg
W:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eH
	if eH != 0 {
		goto gg
	}
	dj = eG
	dk = W
	goto k
nY:
	XH = m.G24
	if ot != XH {
		goto n0
	}
	XI = m.G24
	XJ = *(*int32)(unsafe.Add(a, uint32(XI)+44))
	XK = m.T0[XJ].(func(*base.Module, int32) int32)(m, cc)
	a = m.M
	eH = XK
	goto W
nZ:
	*(*int32)(unsafe.Add(a, uint32(cc))) = FZ + 1
	XG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eH = XG
	goto W
n0:
	XL = m.G23
	if ot == XL {
		XM = m.G23
		XN = *(*int32)(unsafe.Add(a, uint32(XM)+44))
		XO = m.T0[XN].(func(*base.Module, int32) int32)(m, cc)
		a = m.M
		eH = XO
		goto W
	}
	XP = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[3])))
	XR = m.Env.PyObject_Format(m, cc, XQ)
	a = m.M
	eH = XR
	goto W
nW:
	c7 = *(*int32)(unsafe.Add(a, uint32(ou)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+8))
	F0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < F0 {
		goto n1
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = F0 + 1
n1:
	F1 = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < F1 {
		goto n2
	}
	*(*int32)(unsafe.Add(a, uint32(ov))) = F1 + 1
n2:
	ow = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ov
	ox = 2
	oy = b + 112
	F2 = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < F2 {
		iL = oy
		iM = ox
		eI = c7
		goto de
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = F3
	if F3 != 0 {
		iL = oy
		iM = ox
		eI = c7
		goto de
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
	iL = oy
	iM = ox
	eI = c7
	goto de
nX:
	F9 = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < F9 {
		goto y
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = Ga
	if Ga == 0 {
		HV = iN
		goto gm
	}
	goto y
nP:
	oB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Gc = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < Gc {
		goto n3
	}
	*(*int32)(unsafe.Add(a, uint32(oB))) = Gc + 1
n3:
	Gd = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < Gd {
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(oC))) = Gd + 1
n4:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oC
	oE = 2
	oF = b + 112
	Ge = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Ge {
		iO = oE
		iP = oF
		goto dc
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = Gf
	if Gf != 0 {
		iO = oE
		iP = oF
		goto dc
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
	iO = oE
	iP = oF
	goto dc
nS:
	oM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	GK = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < GK {
		goto n5
	}
	*(*int32)(unsafe.Add(a, uint32(oM))) = GK + 1
n5:
	GL = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < GL {
		goto n6
	}
	*(*int32)(unsafe.Add(a, uint32(oN))) = GL + 1
n6:
	oO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oN
	oP = 2
	oQ = b + 112
	GM = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < GM {
		iS = oQ
		iT = oP
		goto dd
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = GN
	if GN != 0 {
		iS = oQ
		iT = oP
		goto dd
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
	iS = oQ
	iT = oP
	goto dd
nQ:
	X9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn871(m, X9)
	a = m.M
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	Ya = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, Ya)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	Yb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, Yb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	Fn871(m, bB)
	a = m.M
	Yc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, Yc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, Yd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	Ye = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn871(m, Ye)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	Yf = m.G53
	Yg = *(*int32)(unsafe.Add(a, uint32(Yf)))
	Yh = Fn885(m, bA, Yg)
	a = m.M
	if Yh != 0 {
		goto n7
	}
	GJ = 788
n8:
	YT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	YU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	YV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn888(m, bA, YT, YU, YV)
	a = m.M
	YW = m.G1
	u = h
	v = bB
	w = GJ
	x = YW + 2447
	y = i
	z = j
	A = k
	goto b
n7:
	Gm = m.G1
	Fn886(m, Gm+53687, 788, Gm+2447)
	a = m.M
	Fn887(m, bA, b+148, b+152, b+140)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Gn = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < Gn {
		cd = oH
		goto n9
	}
	*(*int32)(unsafe.Add(a, uint32(oH))) = Gn + 1
	Yi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cd = Yi
n9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	Go = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Go {
		goto oa
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = Go + 1
oa:
	eK = 790
	Yj = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[2])))
	c8 = Fn883(m, Yk)
	a = m.M
	if c8 != 0 {
		goto ob
	}
	c9 = eK
	da = 0
z:
	iR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	Fn871(m, da)
	a = m.M
	YK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn871(m, YK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	YL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, YL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	YM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, YM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	Fn1031(m, iR, b+84, b+80, b+76)
	a = m.M
	Fn887(m, iR, b+96, b+92, b+88)
	a = m.M
	GH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < GH {
		goto gv
	}
	GI = GH + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = GI
	if GI != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
gv:
	YN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	YO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	YP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn888(m, iR, YN, YO, YP)
	a = m.M
	YQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	YR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	YS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn925(m, iR, YQ, YR, YS)
	a = m.M
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db
	GJ = c9
	goto n8
ob:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	Gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Gp
	Gq = Fn895(m, c8, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Gq
	if Gq == Gp {
		c9 = eK
		da = c8
		goto z
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Gr {
		goto gw
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Gs
	if Gs != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
gw:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+144))
	oI = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	Yl = m.G25
	if oI != Yl {
		goto oc
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < Gt {
		bC = ce
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = Gt + 1
	Ym = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eL = Ym
df:
	if eL != 0 {
		bC = eL
		goto gx
	}
	c9 = eK
	da = 0
	goto z
gx:
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Gu = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < Gu {
		goto gy
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(oJ))) = Gv
	if Gv != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
gy:
	Gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Gw
	Gx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Yy
	Yz = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Yz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	YA = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	Gy = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	Gz = Fn1025(m, b+112, 3, YA+30, Gy<<25>>31+int32(uint32(Gy)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Gz
	if Gz == Gw {
		c9 = eK
		da = bC
		goto z
	}
	GA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < GA {
		goto gz
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = GB
	if GB != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
gz:
	YB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = YB
	YC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = YC
	oK = 0
	YD = m.G1
	YE = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[20])))
	eM = m.Env.PyObject_VectorcallMethod(m, YE, b+64, int32(-2147483646), oK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eM
	YF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, YF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	GC = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < GC {
		goto gA
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = GD
	if GD != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
gA:
	GE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = GE
	if eM == GE {
		c9 = eK
		da = oK
		goto z
	}
	GF = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < GF {
		goto gB
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = GG
	if GG != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
gB:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eN
	YG = m.Env.PyThreadState_Get(m)
	a = m.M
	YH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	YI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	YJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn925(m, YG, YH, YI, YJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eN
	c9 = 791
	da = eN
	goto z
oc:
	Yn = m.G24
	if oI == Yn {
		Yo = m.G24
		Yp = *(*int32)(unsafe.Add(a, uint32(Yo)+44))
		Yq = m.T0[Yp].(func(*base.Module, int32) int32)(m, ce)
		a = m.M
		eL = Yq
		goto df
	}
	Yr = m.G23
	if oI == Yr {
		Ys = m.G23
		Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+44))
		Yu = m.T0[Yt].(func(*base.Module, int32) int32)(m, ce)
		a = m.M
		eL = Yu
		goto df
	}
	Yv = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[3])))
	Yx = m.Env.PyObject_Format(m, ce, Yw)
	a = m.M
	eL = Yx
	goto df
nT:
	GR = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < GR {
		goto gC
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = GS
	if GS != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
gC:
	GT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = GT
	iV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn882(m, iV, b+100, b+104, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = GT
	GU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < GU {
		goto od
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = GU + 1
od:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	Y2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y3 = m.G22
	if Y2 == Y3 {
		goto oe
	}
	iW = b + 116
	iX = -2147483647
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	Y4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y4
	Y5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Y6 = Fn895(m, Y5, iW, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y6
	Y7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, Y7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	GZ = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < GZ {
		goto gD
	}
	G2 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = G2
	if G2 != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
gD:
	G3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G3
	iY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if iY == G3 {
		goto of
	}
	G4 = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < G4 {
		goto gE
	}
	G6 = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = G6
	if G6 != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
gE:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dc
	Y8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn871(m, Y8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	Y9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn871(m, Y9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	Za = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn871(m, Za)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	G7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G7 {
		goto og
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G7 + 1
og:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	G8 = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[43])))
	dd = Fn883(m, Zb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	G9 = 798
	if dd != 0 {
		goto oh
	}
	n = h
	o = G9
	p = G8 + 2447
	q = dc
	r = i
	s = j
	t = k
	goto a
oe:
	oS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	GV = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < GV {
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(oS))) = GV + 1
oi:
	GW = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < GW {
		goto oj
	}
	*(*int32)(unsafe.Add(a, uint32(oT))) = GW + 1
oj:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oT
	oV = 2
	oW = b + 112
	GX = *(*int32)(unsafe.Add(a, uint32(oU)))
	if 1073741823 < GX {
		iW = oW
		iX = oV
		goto dg
	}
	GY = GX + -1
	*(*int32)(unsafe.Add(a, uint32(oU))) = GY
	if GY != 0 {
		iW = oW
		iX = oV
		goto dg
	}
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
	iW = oW
	iX = oV
	goto dg
oh:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ZA = *(*int32)(unsafe.Add(a, uint32(o3)+4))
	ZB = m.G22
	if ZA == ZB {
		goto ok
	}
	i0 = b + 116
	i1 = -2147483647
dh:
	ZC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ZC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	ZD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ZE = Fn895(m, ZD, i0, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ZE
	ZF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, ZF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	Hk = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Hk {
		goto gF
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = Hl
	if Hl != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Hm = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < Hm {
		goto gG
	}
	Hn = Hm + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = Hn
	if Hn != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
gG:
	Ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ho
	ZG = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if i2 != 0 {
		goto ol
	}
	n = h
	o = G9
	p = ZG + 2447
	q = Ho
	r = i
	s = j
	t = k
	goto a
of:
	Zc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn871(m, Zc)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	Zd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, Zd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	Ze = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, Ze)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	Fn871(m, bD)
	a = m.M
	Zf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, Zf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bD
	Zg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, Zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bD
	Zh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn871(m, Zh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	Zi = m.G53
	Zj = *(*int32)(unsafe.Add(a, uint32(Zi)))
	Zk = Fn885(m, iV, Zj)
	a = m.M
	if Zk == 0 {
		Ib = 794
		goto gi
	}
	Ha = m.G1
	Fn886(m, Ha+53687, 794, Ha+2447)
	a = m.M
	Fn887(m, iV, b+140, b+152, b+148)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Hb = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < Hb {
		cf = oY
		goto om
	}
	*(*int32)(unsafe.Add(a, uint32(oY))) = Hb + 1
	Zl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cf = Zl
om:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	Hc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < Hc {
		goto on
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = Hc + 1
on:
	Zm = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[2])))
	oZ = Fn883(m, Zn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oZ
	eO = 796
	if oZ == 0 {
		dg = eO
		dh = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o0
	Z = Fn895(m, oZ, b+116, -2147483647)
	a = m.M
	if Z == o0 {
		dg = eO
		dh = o0
		goto l
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Hd = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < Hd {
		goto gH
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = He
	if He != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	Zo = m.G25
	if o2 != Zo {
		goto oo
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < Hf {
		goto op
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = Hf + 1
op:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	goto gk
oo:
	Zp = m.G24
	if o2 != Zp {
		goto oq
	}
	Zq = m.G24
	Zr = *(*int32)(unsafe.Add(a, uint32(Zq)+44))
	Zs = m.T0[Zr].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	iZ = Zs
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iZ
	if iZ != 0 {
		goto gk
	}
	dg = eO
	dh = Z
	goto l
oq:
	Zt = m.G23
	if o2 == Zt {
		Zu = m.G23
		Zv = *(*int32)(unsafe.Add(a, uint32(Zu)+44))
		Zw = m.T0[Zv].(func(*base.Module, int32) int32)(m, Z)
		a = m.M
		iZ = Zw
		goto gI
	}
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[3])))
	Zz = m.Env.PyObject_Format(m, Z, Zy)
	a = m.M
	iZ = Zz
	goto gI
ok:
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(o3)+8))
	Hg = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < Hg {
		goto or
	}
	*(*int32)(unsafe.Add(a, uint32(o4))) = Hg + 1
or:
	Hh = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 1073741823 < Hh {
		goto os
	}
	*(*int32)(unsafe.Add(a, uint32(o5))) = Hh + 1
os:
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o5
	o7 = 2
	o8 = b + 112
	Hi = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < Hi {
		i0 = o8
		i1 = o7
		goto dh
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = Hj
	if Hj != 0 {
		i0 = o8
		i1 = o7
		goto dh
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
	i0 = o8
	i1 = o7
	goto dh
ol:
	Hp = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < Hp {
		goto gJ
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = Hq
	if Hq != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
gJ:
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pa
	Hr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Hr {
		goto ot
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Hr + 1
ot:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	Hs = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[17])))
	Ht = Fn883(m, ZH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Ht
	Hu = 800
	if Ht == 0 {
		n = h
		o = Hu
		p = Hs + 2447
		q = pa
		r = i
		s = j
		t = k
		goto a
	}
	ZI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZJ = m.G22
	if ZI == ZJ {
		goto ou
	}
	i3 = b + 116
	cg = d
	i4 = -2147483647
di:
	ZK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ZK
	ZL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ZL
	ZM = Fn895(m, cg, i3, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ZM
	ZN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn871(m, ZN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	pe = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Hz = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < Hz {
		goto gK
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = HA
	if HA != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	HB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < HB {
		goto gL
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = HC
	if HC != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
gL:
	HD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HD
	ZO = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if i5 != 0 {
		goto ov
	}
	n = h
	o = Hu
	p = ZO + 2447
	q = HD
	r = i
	s = j
	t = k
	goto a
ou:
	pb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pb
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Hv = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < Hv {
		goto ow
	}
	*(*int32)(unsafe.Add(a, uint32(pb))) = Hv + 1
ow:
	Hw = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < Hw {
		goto ox
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = Hw + 1
ox:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = de
	pc = 2
	pd = b + 112
	Hx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Hx {
		i3 = pd
		cg = de
		i4 = pc
		goto di
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Hy
	if Hy != 0 {
		i3 = pd
		cg = de
		i4 = pc
		goto di
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i3 = pd
	cg = de
	i4 = pc
	goto di
ov:
	HE = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < HE {
		goto gM
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = HF
	if HF != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
gM:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pf
	HG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < HG {
		goto oy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = HG + 1
oy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	HH = m.G1
	ZP = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[36])))
	HI = Fn883(m, ZP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = HI
	HJ = 805
	if HI == 0 {
		n = h
		o = HJ
		p = HH + 2447
		q = pf
		r = i
		s = j
		t = k
		goto a
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ZQ = *(*int32)(unsafe.Add(a, uint32(pg)+4))
	ZR = m.G22
	if ZQ == ZR {
		goto oz
	}
	i6 = b + 116
	i7 = -2147483647
	eP = 0
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eP
	ZS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ZS
	ZT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ZU = Fn895(m, ZT, i6, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ZU
	Fn871(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	pl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	HO = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < HO {
		goto gN
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(pl))) = HP
	if HP != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, pl)
	a = m.M
gN:
	HQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = HQ
	pm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	HR = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < HR {
		goto gO
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = HS
	if HS != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, pm)
	a = m.M
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ZV = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if i8 != 0 {
		goto oA
	}
	n = h
	o = HJ
	p = ZV + 2447
	q = HQ
	r = i
	s = j
	t = k
	goto a
oz:
	df = *(*int32)(unsafe.Add(a, uint32(pg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = df
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+8))
	HK = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < HK {
		goto oB
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = HK + 1
oB:
	HL = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < HL {
		goto oC
	}
	*(*int32)(unsafe.Add(a, uint32(ph))) = HL + 1
oC:
	pi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ph
	pj = 2
	pk = b + 112
	HM = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < HM {
		i6 = pk
		i7 = pj
		eP = df
		goto dj
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(pi))) = HN
	if HN != 0 {
		i6 = pk
		i7 = pj
		eP = df
		goto dj
	}
	m.Env.X_Py_Dealloc(m, pi)
	a = m.M
	i6 = pk
	i7 = pj
	eP = df
	goto dj
oA:
	HT = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < HT {
		goto y
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = HU
	if HU != 0 {
		goto y
	}
	HV = i8
	goto gm
nN:
	po = *(*int32)(unsafe.Add(a, uint32(b)+156))
	H3 = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < H3 {
		goto gP
	}
	H4 = H3 + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = H4
	if H4 != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, po)
	a = m.M
gP:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i9
	ZZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ZZ
	Z0 = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eQ
	ja = m.Env.PyObject_VectorcallMethod(m, Z1, b+64, int32(-2147483646), i9)
	a = m.M
	Z2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn871(m, Z2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i9
	H5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < H5 {
		goto gQ
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = H6
	if H6 != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
gQ:
	if ja == 0 {
		dg = eO
		dh = i9
		goto l
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < H7 {
		goto gR
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = H8
	if H8 != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
gR:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eR
	Z3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Z4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Z5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Z6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn925(m, Z3, Z4, Z5, Z6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eR
	dg = 797
	dh = eR
	goto l
nM:
	pr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Ih = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < Ih {
		goto gS
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = Ii
	if Ii != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
gS:
	ps = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ps
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	aam = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aam
	aan = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[20])))
	aap = m.Env.PyObject_VectorcallMethod(m, aao, b+64, int32(-2147483646), ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aap
	Fn871(m, W)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Ij = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < Ij {
		goto gT
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = Ik
	if Ik != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, pt)
	a = m.M
gT:
	Il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Il
	jc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if jc == Il {
		dj = eG
		dk = ps
		goto k
	}
	Im = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < Im {
		goto gU
	}
	In = Im + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = In
	if In != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
gU:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eT
	aaq = m.Env.PyThreadState_Get(m)
	a = m.M
	aar = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aas = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn925(m, aaq, aar, W, aas)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eT
	dj = 780
	dk = eT
	goto k
ij:
	aaJ = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	aaK = *(*int32)(unsafe.Add(a, uint32(aaJ)+84))
	if -1 < aaK {
		goto X
	}
	if -1 < II {
		goto X
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aaL&1073741824 == 0 {
		goto X
	}
	aaM = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if aaM&64 == 0 {
		goto X
	}
	IJ = 1
	if bE == ar {
		eU = IJ
		goto A
	}
	pu = *(*int32)(unsafe.Add(a, uint32(bE)+172))
	if pu == 0 {
		goto oD
	}
	IK = *(*int32)(unsafe.Add(a, uint32(pu)+8))
	if 1 <= IK {
		goto oE
	}
	IO = 0
oF:
	py = IO
	goto dK
X:
	aaO = m.Env.PyErr_GivenExceptionMatches(m, bE, ar)
	a = m.M
	py = aaO
	goto dK
A:
	IO = eU
	goto oF
oD:
	px = bE
oG:
	if px == 0 {
		goto oH
	}
	IN = *(*int32)(unsafe.Add(a, uint32(px)+128))
	if IN != ar {
		px = IN
		goto oG
	}
	eU = IJ
	goto A
oE:
	pv = pu + 16
	pw = IK + -1
oI:
	IL = *(*int32)(unsafe.Add(a, uint32(pv)))
	IM = base.B2i32(IL == ar)
	if IL == ar {
		eU = IM
		goto A
	}
	if pw != 0 {
		pv = pv + 4
		pw = pw + -1
		goto oI
	}
	eU = IM
	goto A
oH:
	aaN = m.G19
	eU = base.B2i32(ar == aaN)
	goto A
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	IS = Fn895(m, dm, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = IS
	if IS == 0 {
		eY = ae
		eZ = dm
		e0 = eV
		goto F
	}
	IT = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < IT {
		goto gV
	}
	IU = IT + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = IU
	if IU != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
gV:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+144))
	pA = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	aaR = m.G25
	if pA != aaR {
		goto oJ
	}
	IV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < IV {
		bF = ck
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = IV + 1
	aaS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eW = aaS
dk:
	if eW != 0 {
		bF = eW
		goto gW
	}
	eY = ae
	eZ = 0
	e0 = eV
	goto F
gW:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	IW = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < IW {
		goto gX
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = IX
	if IX != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	IY = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa4
	aa5 = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	aa6 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	IZ = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	I0 = Fn1025(m, b+112, 3, aa6+35, IZ<<25>>31+int32(uint32(IZ)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I0
	if I0 != 0 {
		goto oK
	}
	eY = ae
	eZ = bF
	e0 = eV
	goto F
oJ:
	aaT = m.G24
	if pA == aaT {
		aaU = m.G24
		aaV = *(*int32)(unsafe.Add(a, uint32(aaU)+44))
		aaW = m.T0[aaV].(func(*base.Module, int32) int32)(m, ck)
		a = m.M
		eW = aaW
		goto dk
	}
	aaX = m.G23
	if pA == aaX {
		aaY = m.G23
		aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)+44))
		aa0 = m.T0[aaZ].(func(*base.Module, int32) int32)(m, ck)
		a = m.M
		eW = aa0
		goto dk
	}
	aa1 = m.G1
	aa2 = *(*int32)(unsafe.Add(a, uint32(aa1)+uint32(_consts[3])))
	aa3 = m.Env.PyObject_Format(m, ck, aa2)
	a = m.M
	eW = aa3
	goto dk
oK:
	I1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < I1 {
		goto gY
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = I2
	if I2 != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aa7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa7
	I3 = 0
	aa8 = m.G1
	aa9 = *(*int32)(unsafe.Add(a, uint32(aa8)+uint32(_consts[20])))
	aba = m.Env.PyObject_VectorcallMethod(m, aa9, b+64, int32(-2147483646), I3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aba
	Fn871(m, ae)
	a = m.M
	pC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	I4 = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < I4 {
		goto gZ
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = I5
	if I5 != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
gZ:
	pD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = pD
	jm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jm == pD {
		eY = I3
		eZ = pD
		e0 = eV
		goto F
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < I6 {
		goto g0
	}
	I7 = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = I7
	if I7 != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
g0:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	abb = m.Env.PyThreadState_Get(m)
	a = m.M
	abc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	abd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	abe = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn925(m, abb, abc, abd, abe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eX
	I8 = eX
	I9 = 685
	goto il
im:
	abr = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(do)))
	if !(Jh <= 1073741823) {
		u = l1
		v = jp
		w = dp
		x = abr + 2447
		y = g
		z = e
		A = f
		goto b
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = Ji
	abs = m.G1
	if Ji != 0 {
		u = l1
		v = jp
		w = dp
		x = abs + 2447
		y = g
		z = e
		A = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	abt = m.G1
	u = l1
	v = jp
	w = dp
	x = abt + 2447
	y = g
	z = e
	A = f
	goto b
g1:
	JK = 0
	*(*int32)(unsafe.Add(a, uint32(JH))) = JK
	aW = JI
	dr = JJ
	aX = JK
	goto o
ia:
	Jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jn == 0 {
		goto g2
	}
	abx = m.G17
	aby = *(*int32)(unsafe.Add(a, uint32(abx)))
	abz = m.Env.PyErr_GivenExceptionMatches(m, Jn, aby)
	a = m.M
	if abz != 0 {
		goto oL
	}
	JH = b + 144
	JI = Q
	JJ = 678
	goto g1
g2:
	pH = Fn899(m, pG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = pH
	if pH != 0 {
		Jo = pH
		goto ic
	}
	aW = Q
	dr = 678
	aX = 0
	goto o
oL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g2
id:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Jq = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < Jq {
		goto g3
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = Jr
	if Jr != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	pJ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	abA = m.G25
	if pJ != abA {
		goto oM
	}
	Js = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Js {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = Js + 1
oN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
oO:
	Jt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Jt {
		goto g4
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Ju
	if Ju != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g4:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pK
	Jv = m.G1
	abM = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = abM
	abN = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = abN
	abO = *(*int32)(unsafe.Add(a, uint32(pK)+8))
	Jw = *(*int32)(unsafe.Add(a, uint32(pK)+16))
	e2 = Fn1025(m, b+112, 3, abO+23, Jw<<25>>31+int32(uint32(Jw)>>2)&7)
	a = m.M
	if e2 != 0 {
		goto oP
	}
	aW = Q
	dr = jr
	aX = 0
	goto o
oM:
	abB = m.G24
	if pJ != abB {
		goto oQ
	}
	abC = m.G24
	abD = *(*int32)(unsafe.Add(a, uint32(abC)+44))
	abE = m.T0[abD].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	js = abE
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = js
	if js != 0 {
		goto oO
	}
	aW = Q
	dr = jr
	aX = aa
	goto o
oQ:
	abF = m.G23
	if pJ == abF {
		abG = m.G23
		abH = *(*int32)(unsafe.Add(a, uint32(abG)+44))
		abI = m.T0[abH].(func(*base.Module, int32) int32)(m, aa)
		a = m.M
		js = abI
		goto g5
	}
	abJ = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(abJ)+uint32(_consts[3])))
	abL = m.Env.PyObject_Format(m, aa, abK)
	a = m.M
	js = abL
	goto g5
oP:
	pL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Jx = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < Jx {
		goto g6
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = Jy
	if Jy != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
g6:
	Jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Jz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2
	abP = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(abP)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	abR = m.Env.PyObject_VectorcallMethod(m, abQ, b+64, int32(-2147483646), Jz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = abR
	JA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < JA {
		goto g7
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = JB
	if JB != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g7:
	JC = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < JC {
		goto g8
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = JD
	if JD != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
g8:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if jt == 0 {
		JE = 0
		aW = JE
		dr = jr
		aX = JE
		goto o
	}
	JF = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < JF {
		goto g9
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = JG
	if JG != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
g9:
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ju
	abS = m.Env.PyThreadState_Get(m)
	a = m.M
	abT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	abU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	abV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn925(m, abS, abT, abU, abV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ju
	JH = b + 148
	JI = ju
	JJ = 679
	goto g1
ig:
	pN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	JX = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < JX {
		goto oR
	}
	*(*int32)(unsafe.Add(a, uint32(pN))) = JX + 1
oR:
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if e4 != 0 {
		goto oS
	}
	pO = 0
ha:
	ds = pO
	dt = pN
	pP = aY
	goto ih
oS:
	JY = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < JY {
		pO = e4
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = JY + 1
	pO = e4
	goto ha
h9:
	ab4 = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[3])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(jC)+4))
	ab6 = m.G25
	if ab5 == ab6 {
		bL = jC
		goto hb
	}
	ab7 = m.G1
	Kp = Fn1021(m, jC, ab4)
	a = m.M
	if Kp != 0 {
		bL = Kp
		goto hb
	}
	p2 = ab7 + 2447
	goto at
hb:
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pQ
	pR = m.G1
	ab8 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab8
	ab9 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab9
	Kq = *(*int32)(unsafe.Add(a, uint32(pQ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	aca = *(*int32)(unsafe.Add(a, uint32(pQ)+8))
	acb = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	Kr = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	Ks = 25
	Kt = 31
	Ku = 2
	Kv = 7
	Kw = Fn1025(m, b+112, 4, aca+acb+48, Kr<<(uint(Ks)%32)>>(uint(Kt)%32)+int32(uint32(Kr)>>(uint(Ku)%32))&Kv|(Kq<<(uint(Ks)%32)>>(uint(Kt)%32)+int32(uint32(Kq)>>(uint(Ku)%32))&Kv))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Kw
	if Kw == 0 {
		E = l1
		B = 0
		F = hx
		G = c
		C = bL
		H = pR + 2447
		D = es
		I = l
		J = d
		K = g
		L = e
		N = f
		goto c
	}
	pS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Kx = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < Kx {
		goto hc
	}
	Ky = Kx + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = Ky
	if Ky != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, pS)
	a = m.M
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	Kz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Kz {
		goto hd
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = KA
	if KA != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
hd:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	acc = *(*int32)(unsafe.Add(a, uint32(pT)+4))
	acd = m.G22
	if acc == acd {
		goto oT
	}
	jD = -2147483647
	jE = b + 68
dl:
	ace = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ace
	acf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = acf
	acg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ach = Fn895(m, acg, jE, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ach
	aci = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn871(m, aci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	KF = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < KF {
		goto he
	}
	KG = KF + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = KG
	if KG != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
he:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	KH = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < KH {
		goto hf
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(p0))) = KI
	if KI != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
hf:
	KJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = KJ
	acj = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if KK != 0 {
		goto oU
	}
	u = l1
	v = KJ
	w = hx
	x = acj + 2447
	y = g
	z = e
	A = f
	goto b
oT:
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(pT)+8))
	KB = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < KB {
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(pU))) = KB + 1
oV:
	KC = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < KC {
		goto oW
	}
	*(*int32)(unsafe.Add(a, uint32(pV))) = KC + 1
oW:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pV
	pX = 2
	pY = b + 64
	KD = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < KD {
		jD = pX
		jE = pY
		goto dl
	}
	KE = KD + -1
	*(*int32)(unsafe.Add(a, uint32(pW))) = KE
	if KE != 0 {
		jD = pX
		jE = pY
		goto dl
	}
	m.Env.X_Py_Dealloc(m, pW)
	a = m.M
	jD = pX
	jE = pY
	goto dl
oU:
	jF = 0
	Fn934(m, KK, jF, jF, jF)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	KL = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < KL {
		goto hg
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = KM
	if KM != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, p1)
	a = m.M
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ack = m.G1
	u = l1
	v = jF
	w = hx
	x = ack + 2447
	y = g
	z = e
	A = f
	goto b
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p3
	KR = m.G1
	acn = m.G26
	aco = *(*int32)(unsafe.Add(a, uint32(acn)))
	acp = m.Env.PyErr_Format(m, aco, KR+41674, b+48)
	a = m.M
	bM = p5
	bN = hq
	bO = KR + 2447
	goto h
hF:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	K3 = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < K3 {
		goto hh
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = K4
	if K4 != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
hh:
	K5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K5
	qa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	acs = *(*int32)(unsafe.Add(a, uint32(qa)+4))
	act = m.G22
	if acs == act {
		goto oX
	}
	jG = -2147483647
	e8 = K5
	jH = b + 116
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e8
	acu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = acu
	acv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	acw = Fn895(m, acv, jH, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = acw
	Fn871(m, e8)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	La = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < La {
		goto hi
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = Lb
	if Lb != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, qf)
	a = m.M
hi:
	Lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Lc
	qg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Ld = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 1073741823 < Ld {
		goto hj
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(qg))) = Le
	if Le != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, qg)
	a = m.M
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	acx = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Lf != 0 {
		goto oY
	}
	af = Lc
	ag = fe
	ah = acx + 2447
	goto d
oX:
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(qa)+12))
	K6 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < K6 {
		goto oZ
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = K6 + 1
oZ:
	K7 = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < K7 {
		goto o0
	}
	*(*int32)(unsafe.Add(a, uint32(qb))) = K7 + 1
o0:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = qb
	qd = 2
	qe = b + 112
	K8 = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < K8 {
		jG = qd
		e8 = e7
		jH = qe
		goto dm
	}
	K9 = K8 + -1
	*(*int32)(unsafe.Add(a, uint32(qc))) = K9
	if K9 != 0 {
		jG = qd
		e8 = e7
		jH = qe
		goto dm
	}
	m.Env.X_Py_Dealloc(m, qc)
	a = m.M
	jG = qd
	e8 = e7
	jH = qe
	goto dm
oY:
	jI = 0
	Fn934(m, Lf, jI, jI, jI)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Lg = *(*int32)(unsafe.Add(a, uint32(qh)))
	if 1073741823 < Lg {
		goto hk
	}
	Lh = Lg + -1
	*(*int32)(unsafe.Add(a, uint32(qh))) = Lh
	if Lh != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, qh)
	a = m.M
hk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	acy = m.G1
	af = jI
	ag = fe
	ah = acy + 2447
	goto d
hv:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Ln = *(*int32)(unsafe.Add(a, uint32(qj)))
	if 1073741823 < Ln {
		goto hl
	}
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(qj))) = Lo
	if Lo != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, qj)
	a = m.M
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	acB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	acC = m.G22
	if acB == acC {
		goto o1
	}
	Lt = b + 116
	Lu = -2147483647
	e9 = aw
o2:
	acD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = acD
	acE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = acE
	acF = Fn895(m, e9, Lt, Lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = acF
	acG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, acG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	qm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Lv = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < Lv {
		goto hm
	}
	Lw = Lv + -1
	*(*int32)(unsafe.Add(a, uint32(qm))) = Lw
	if Lw != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, qm)
	a = m.M
hm:
	Lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Lx
	Ly = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Ly {
		goto hn
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Lz
	if Lz != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
hn:
	acH = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if LA != 0 {
		goto o3
	}
	af = Lx
	ag = fb
	ah = acH + 2447
	goto d
o1:
	qk = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qk
	ql = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	Lp = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < Lp {
		goto o4
	}
	*(*int32)(unsafe.Add(a, uint32(qk))) = Lp + 1
o4:
	Lq = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < Lq {
		goto o5
	}
	*(*int32)(unsafe.Add(a, uint32(ql))) = Lq + 1
o5:
	Lr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Lr {
		goto ho
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Ls
	if Ls != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ho:
	Lt = b + 112
	Lu = 2
	e9 = ql
	goto o2
o3:
	jJ = 0
	Fn934(m, LA, jJ, jJ, jJ)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	LB = *(*int32)(unsafe.Add(a, uint32(qn)))
	if 1073741823 < LB {
		goto hp
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(qn))) = LC
	if LC != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, qn)
	a = m.M
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	acI = m.G1
	af = jJ
	ag = fb
	ah = acI + 2447
	goto d
}
func Fn8500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bg, lG, b, ey, lH, lI, lJ, ez, lK, eA, lL, lM, Y, eB, eC, eD int32
	var eE, lN, lO, lP, cO, lQ, lR, lS, eF, lT, eG, lU, lV, Z, eH, eI int32
	var eJ, eK, lW, lX, lY, cP, aR, D, lZ, cQ, aa, l5, eL, cR, eM, cS int32
	var eN, l6, E, e, d, aS, l7, cT, ab, l8, eO, cU, eP, cV, eQ, l9 int32
	var F, G, H, ma, eR, mb, eS, mc, md, v, eT, eU, eV, eW, me, mf int32
	var mg, mh, ac, eX, eY, cW, eZ, e0, e1, e2, e3, e4, bh, mi, mj, mk int32
	var cX, e5, ml, e6, mm, mn, r, cY, mo, e7, mp, e8, mq, mr, l, e9 int32
	var fa, ms, mt, mu, mv, fb, fc, fd, fe, ff, mw, fg, mx, fh, my, mz int32
	var ad, fi, fj, cZ, fk, fl, bR, mA, mB, mC, I, fm, fn, fo, fp, fq int32
	var fr, mD, mE, mF, mG, bS, fs, J, K, L, bT, ft, fu, fv, bU, fw int32
	var fx, fy, fz, fA, fB, fC, fD, n, bV, fE, fF, w, fG, mH, ae, N int32
	var mI, fH, mJ, mK, mL, mM, mN, c0, fI, c1, fJ, mO, fK, c2, fL, mP int32
	var mQ, c3, bW, mR, c4, mS, bX, fM, fN, mT, mU, mV, fO, fP, mW, fQ int32
	var af, O, mX, fR, mY, mZ, m0, m1, m2, c5, fS, c6, fT, m3, fU, c7 int32
	var fV, m4, m5, c8, fW, bi, m6, c9, ag, m7, fX, da, fY, db, fZ, m8 int32
	var ah, ai, aj, m9, f0, na, f1, nb, nc, x, nd, ne, nf, ng, f2, nh int32
	var ni, aT, f3, f4, dc, f5, f6, f7, f8, f9, ga, bY, gb, gc, gd, bZ int32
	var ge, gf, gg, b0, gh, gi, gj, b1, gk, gl, gm, gn, gp, gq, gr, gs int32
	var y, nj, gt, nk, gu, nl, nm, nn, no, np, dd, aU, nq, o, nr, ns int32
	var z, nt, gv, nu, gw, nv, nw, ak, nx, ny, de, df, gx, gy, gz, gA int32
	var aV, gB, gC, b2, nz, al, gD, bj, gE, gF, gG, gH, gI, gJ, gK, nA int32
	var nB, bk, bl, gL, gM, dg, dh, gN, gO, bm, am, b3, b4, di, gP, gQ int32
	var gR, gS, dj, b5, dk, gT, dl, gU, gV, dm, gW, gX, dn, gY, gZ, do int32
	var g0, g1, dp, g2, g3, dq, g4, g5, dr, ds, g6, dt, du, dv, dw, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, nC, dx, nD, bn int32
	var hk, hl, nE, nF, nG, hm, s, nH, hn, nI, ho, nJ, nK, an, b6, dy int32
	var nL, nM, dz, dA, hp, hq, hr, hs, ht, hu, aW, ao, nN, ap, hv, nO int32
	var hw, hx, hy, hz, hA, hB, hC, hD, bo, dB, hE, hF, hG, b7, aq, nP int32
	var nQ, aX, bp, hH, hI, dC, dD, hJ, hK, P, ar, b8, b9, hL, dE, hM int32
	var hN, hO, hP, dF, hQ, hR, hS, bq, as, hT, hU, dG, hV, hW, dH, hX int32
	var hY, dI, hZ, h0, br, h1, ca, h2, h3, h4, h5, h6, h7, Q, R, cb int32
	var h8, h9, ia, ib, ic, id, ie, at, au, av, aw, ax, ay, az, aA, ig int32
	var cc, ih, ii, ij, ik, bs, il, im, in, h, nR, io, nS, ip, nT, nU int32
	var aB, iq, ir, nV, nW, nX, nY, cd, nZ, n0, bt, n1, n2, S, dJ, n3 int32
	var is, n4, it, n5, n6, f, dK, n7, dL, iu, iv, n8, n9, oa, ob, oc int32
	var od, oe, of, og, oh, oi, bu, oj, aC, dM, iw, ok, ix, ol, iy, om int32
	var on, g, dN, oo, dO, iz, iA, op, oq, or, os, ot, ou, ov, ow, ox int32
	var oy, oz, bv, oA, dP, aD, iB, dQ, oB, oC, oD, iC, oE, oF, iD, iE int32
	var iF, iG, iH, aY, iI, iJ, iK, iL, oG, oH, oI, oJ, aZ, a0, iM, iN int32
	var dR, dS, iO, iP, aE, bw, ce, cf, iQ, a1, iR, iS, iT, iU, dT, cg int32
	var iV, iW, bx, oK, dU, aF, oL, iX, dV, iY, dW, iZ, oM, dX, A, B int32
	var oN, i0, oO, i1, oP, oQ, t, i2, i3, i4, i5, oR, oS, oT, oU, i int32
	var i6, i7, ch, oV, oW, ci, by, i8, i9, ja, cj, jb, p, jc, jd, oX int32
	var dY, oY, bz, je, jf, oZ, o0, o1, jg, dZ, T, o2, jh, o3, ji, o4 int32
	var o5, a2, o6, o7, a3, a4, jj, jk, d0, d1, jl, jm, U, ck, cl, aG int32
	var jn, aH, jo, jp, jq, jr, js, jt, d2, o8, d3, o9, pa, ju, jv, jw int32
	var cm, a5, jx, jy, pb, V, jz, pc, pd, d4, cn, jA, jB, jC, jD, jE int32
	var jF, c, pe, jG, pf, jH, pg, ph, pi, pj, pk, d5, pl, pm, jI, pn int32
	var jJ, po, pp, aI, jK, jL, jM, jN, pq, pr, ps, d6, aJ, pt, pu, j int32
	var jO, pv, pw, q, px, jP, py, jQ, pz, pA, C, pB, jR, pC, jS, pD int32
	var pE, k, jT, pF, pG, pH, jU, jV, jW, pI, d7, co, jX, W, pJ, pK int32
	var d8, d9, jY, jZ, j0, j1, cp, j2, a6, j3, pL, aK, j4, pM, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, bA, cq, kd, ke, kf, kg, pN, pO, pP, cr int32
	var ea, kh, ki, kj, kk, eb, bB, kl, km, kn, ec, ko, kp, kq, kr, ed int32
	var a7, ks, kt, ee, ku, kv, ef, kw, kx, cs, eg, eh, ky, kz, ct, cu int32
	var cv, cw, kA, kB, cx, kC, kD, kE, kF, kG, kH, ei, cy, cz, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, cA, cB, cC, cD, cE, cF, cG int32
	var aL, bC, ej, ek, el, em, en, eo, ep, eq, er, kT, cH, kU, kV, kW int32
	var kX, kY, kZ, k0, aM, aN, X, k1, es, et, aO, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, k2, eu, a8, a9, ev, ba, bb, bc, ew, bd, be, ex int32
	var bf, cI, k3, k4, cJ, k5, k6, cK, k7, k8, cL, k9, la, lb, lc, cM int32
	var ld, le, cN, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr int32
	var ls, lt, lu, lv, bM, bN, bO, bP, bQ, lw, lx, ly, lz, lA, lB, lC int32
	var lD, aP, u, aQ, lE, lF int32
	bg = 0
	lG = m.G0
	b = lG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	ey = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ey {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ey + 1
bT:
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[45])))
	if lI == 0 {
		goto o
	}
	lJ = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[46])))
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if eA == 0 {
		goto bU
	}
	lL = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, l0, ez)
	a = m.M
	Y = lL
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	eB = 1103
	if Y == 0 {
		k1 = eB
		goto aw
	}
	eC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eC {
		goto ax
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eD
	if eD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ax:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eE
	lN = m.G5
	if Y != lN {
		goto bW
	}
	lO = m.G52
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	cO = 0
	Fn8322(m, lP, cO, cO, cO)
	a = m.M
	es = eB
	et = eE
ay:
	aO = 0
	bD = aO
	bE = aO
	bF = es
	bG = et
	bH = aO
	bI = aO
	bJ = aO
	bK = aO
	bL = aO
h:
	k2 = 0
	eu = l3
	a8 = bD
	a9 = bE
	ev = bF
	ba = bG
	bb = bH
	bc = bI
	ew = k2
	bd = bJ
	be = bK
	ex = k2
	bf = bL
az:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cI == 0 {
		goto p
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k3 {
		goto p
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = k4
	if k4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
p:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cJ == 0 {
		goto q
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < k5 {
		goto q
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k6
	if k6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
q:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cK == 0 {
		goto r
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < k7 {
		goto r
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = k8
	if k8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
r:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cL == 0 {
		goto s
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < k9 {
		goto s
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = la
	if la != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
s:
	if a8 == 0 {
		goto t
	}
	lb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lb {
		goto t
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lc
	if lc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
t:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cM == 0 {
		goto u
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ld {
		goto u
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = le
	if le != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
u:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cN == 0 {
		goto v
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lf {
		goto v
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lg
	if lg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
v:
	if be == 0 {
		goto w
	}
	lh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lh {
		goto w
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = li
	if li != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	if bd == 0 {
		goto x
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lj {
		goto x
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lk
	if lk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	if bc == 0 {
		goto y
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ll {
		goto y
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lm
	if lm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
y:
	if bb == 0 {
		goto z
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ln {
		goto z
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lo
	if lo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	if a9 == 0 {
		goto A
	}
	lp = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lp {
		goto A
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lq
	if lq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if bf == 0 {
		goto B
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lr {
		goto B
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ls
	if ls != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	if ba == 0 {
		goto C
	}
	lt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lt {
		goto C
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lu
	if lu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	lv = m.G1
	Fn8287(m, lv+38738, ev, lv+1665)
	a = m.M
	bM = 0
	bN = eu
	bO = b
	bP = ew
	bQ = ex
bX:
	if bQ == 0 {
		goto D
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lw {
		goto D
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lx
	if lx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
D:
	if bP == 0 {
		aP = bM
		u = bN
		aQ = bO
		goto b
	}
	ly = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ly {
		aP = bM
		u = bN
		aQ = bO
		goto b
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = lz
	if lz != 0 {
		aP = bM
		u = bN
		aQ = bO
		goto b
	}
	lA = bM
	lB = bN
	lC = bO
	lD = bP
bY:
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
	aP = lA
	u = lB
	aQ = lC
b:
	if u == 0 {
		goto E
	}
	lE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lE {
		goto E
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lF
	if lF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	m.G0 = aQ + 64
	return aP
aw:
	es = k1
	et = 0
	goto ay
o:
	aR = b + 20
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(D)+92))
	cQ = lZ
bZ:
	aa = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if aa == 0 {
		goto b0
	}
	l5 = m.G5
	if aa != l5 {
		goto b1
	}
b0:
	eL = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if eL != 0 {
		cQ = eL
		goto bZ
	}
	cR = 0
	E = cR
	e = cR
	d = cR
b2:
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	cT = l7
b3:
	ab = *(*int32)(unsafe.Add(a, uint32(cT)))
	if ab == 0 {
		goto b4
	}
	l8 = m.G5
	if ab != l8 {
		goto b5
	}
b4:
	eO = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if eO != 0 {
		cT = eO
		goto b3
	}
	cU = 0
	F = cU
	G = cU
	H = cU
b6:
	ma = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[47])))
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if eS == 0 {
		goto b7
	}
	mc = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, l0, eR)
	a = m.M
	v = mc
b8:
	if v == 0 {
		goto aA
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+52))
	eV = *(*int32)(unsafe.Add(a, uint32(eT)+56))
	if eV == 0 {
		goto aB
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	if eW == 0 {
		goto aB
	}
	me = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, l1, v)
	a = m.M
	ac = me
aC:
	if ac == 0 {
		goto aA
	}
	eX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eX {
		goto aD
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eY
	if eY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	if G == cW {
		goto F
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto F
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if F == 0 {
		goto G
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto G
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if H == 0 {
		I = ac
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e3 {
		I = ac
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e4
	if e4 != 0 {
		I = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = ac
i:
	if d == 0 {
		goto H
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fm {
		goto H
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fn
	if fn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	fo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fo {
		goto I
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fp
	if fp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if e == 0 {
		h = I
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fq {
		h = I
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fr
	if fr != 0 {
		h = I
		goto c
	}
	in = I
b9:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = in
c:
	nR = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[48])))
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if ip == 0 {
		goto ca
	}
	nT = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, l0, io)
	a = m.M
	aB = nT
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if aB != 0 {
		goto cc
	}
	aM = 1123
	aN = 0
d:
	X = 0
	eu = l3
	a8 = X
	a9 = X
	ev = aM
	ba = aN
	bb = X
	bc = X
	ew = X
	bd = X
	be = X
	ex = h
	bf = X
	goto az
bU:
	lM = m.Env.PyObject_GetAttr(m, l0, ez)
	a = m.M
	Y = lM
	goto bV
bW:
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[45])))
	if lR == 0 {
		goto o
	}
	lS = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[47])))
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if eG == 0 {
		goto cd
	}
	lU = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l0, eF)
	a = m.M
	Z = lU
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	eH = 1104
	if Z == 0 {
		k1 = eH
		goto aw
	}
	eI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eI {
		goto aE
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eJ
	if eJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	lW = m.G5
	if Z != lW {
		goto o
	}
	lX = m.G52
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	cP = 0
	Fn8322(m, lY, cP, cP, cP)
	a = m.M
	es = eH
	et = eK
	goto ay
cd:
	lV = m.Env.PyObject_GetAttr(m, l0, eF)
	a = m.M
	Z = lV
	goto ce
b1:
	eM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM + 1
cf:
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eN + 1
cg:
	l6 = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	E = aa
	e = l6
	d = cS
	goto b2
b5:
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eP + 1
ch:
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eQ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eQ + 1
ci:
	l9 = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	F = ab
	G = cV
	H = l9
	goto b6
b7:
	md = m.Env.PyObject_GetAttr(m, l0, eR)
	a = m.M
	v = md
	goto b8
f:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bV == 0 {
		goto J
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fE {
		goto J
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fF
	if fF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
J:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	fG = *(*int32)(unsafe.Add(a, uint32(D)+88))
	mH = m.G51
	if fG == w {
		Q = n
		R = w
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	N = *(*int32)(unsafe.Add(a, uint32(mH)))
	if ae == N {
		goto K
	}
	mI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(mI)+84))
	if fH&67108864 == 0 {
		goto cj
	}
	mJ = Fn8443(m, ae, N)
	a = m.M
	c3 = mJ
aF:
	if c3 == 0 {
		goto L
	}
K:
	bW = m.G1
	Fn8287(m, bW+38738, n, bW+1665)
	a = m.M
	Fn8433(m, D, b+52, b+60, b+56)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[49])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[50])))
	mS = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, mR, c4, mS)
	a = m.M
	if bX == 0 {
		goto ck
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fM {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fM + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
cm:
	hj = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[49])))
	dx = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[51])))
	nD = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, nC, dx, nD)
	a = m.M
	if bn == 0 {
		goto cn
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hk {
		s = bn
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hk + 1
	s = bn
aG:
	nH = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[46])))
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if ho == 0 {
		goto co
	}
	nJ = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, l0, hn)
	a = m.M
	an = nJ
cp:
	b6 = 1115
	if an != 0 {
		goto cq
	}
	dy = 0
	h8 = dy
	h9 = b6
	ia = dy
	ib = dy
	ic = s
	id = w
cr:
	ie = 0
	at = ie
	au = h8
	av = h9
	aw = ia
	ax = ib
	ay = ic
	az = ie
	aA = id
M:
	ig = *(*int32)(unsafe.Add(a, uint32(D)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = E
	if cc == 0 {
		goto N
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ih {
		goto N
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ii
	if ii != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto O
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ik
	if ik != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	bs = 0
	if e == bs {
		bD = at
		bE = au
		bF = av
		bG = bs
		bH = aw
		bI = ax
		bJ = ay
		bK = az
		bL = aA
		goto h
	}
	il = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < il {
		bD = at
		bE = au
		bF = av
		bG = bs
		bH = aw
		bI = ax
		bJ = ay
		bK = az
		bL = aA
		goto h
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = im
	if im != 0 {
		bD = at
		bE = au
		bF = av
		bG = bs
		bH = aw
		bI = ax
		bJ = ay
		bK = az
		bL = aA
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bD = at
	bE = au
	bF = av
	bG = bs
	bH = aw
	bI = ax
	bJ = ay
	bK = az
	bL = aA
	goto h
g:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8441(m, aS, G, F, H)
	a = m.M
	if bT == 0 {
		goto P
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ft {
		goto P
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fu
	if fu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
P:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fv
	bU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bU == fv {
		goto Q
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fw {
		goto Q
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fx
	if fx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
Q:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fy
	if J == fy {
		goto R
	}
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fz {
		goto R
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fA
	if fA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fB
	if L == fB {
		n = K
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fC {
		n = K
		goto f
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fD
	if fD != 0 {
		n = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = K
	goto f
aH:
	J = 0
	K = fs
	L = bh
	goto g
cs:
	mD = m.Env.PyThreadState_Get(m)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8312(m, mD, mE, mF, mG)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	Fn8441(m, aS, G, F, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	n = 1113
	goto f
aA:
	Fn8256(m, v)
	a = m.M
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	Fn8256(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	mi = m.G51
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = Fn8440(m, aS, mj)
	a = m.M
	if mk != 0 {
		goto ct
	}
	fs = 1108
	goto aH
aB:
	if eU == 0 {
		goto cu
	}
	mf = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	if mf != 0 {
		mg = Fn8295(m, l1, v)
		a = m.M
		ac = mg
		goto aC
	}
cu:
	mh = Fn8296(m, l1, v)
	a = m.M
	ac = mh
	goto aC
ct:
	cX = m.G1
	Fn8287(m, cX+38738, 1108, cX+1665)
	a = m.M
	Fn8433(m, aS, b+56, b+60, b+52)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[52])))
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if e6 == 0 {
		goto cv
	}
	mm = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, l0, e5)
	a = m.M
	r = mm
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	cY = 1110
	if r == 0 {
		fs = cY
		goto aH
	}
	mo = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[53])))
	mp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if e8 == 0 {
		goto cx
	}
	mq = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, r, e7)
	a = m.M
	l = mq
cy:
	if l == 0 {
		J = r
		K = cY
		L = bh
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e9 {
		goto aI
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fa
	if fa != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ms = m.G12
	if l == ms {
		goto aJ
	}
	mt = m.G11
	if l == mt {
		goto aJ
	}
	mu = m.G5
	if l != mu {
		goto cz
	}
aJ:
	mv = m.G12
	fd = base.B2i32(l == mv)
cA:
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	if fd == 0 {
		goto cs
	}
	mw = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[46])))
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if fh == 0 {
		goto cB
	}
	my = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, l0, fg)
	a = m.M
	ad = my
cC:
	fi = 1111
	fj = 0
	if ad != 0 {
		goto cD
	}
	J = fj
	K = fi
	L = 0
	goto g
cv:
	mn = m.Env.PyObject_GetAttr(m, l0, e5)
	a = m.M
	r = mn
	goto cw
cx:
	mr = m.Env.PyObject_GetAttr(m, r, e7)
	a = m.M
	l = mr
	goto cy
cz:
	fb = 0
	fc = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fb <= fc {
		fd = fc
		goto cA
	}
	J = fb
	K = cY
	L = l
	goto g
cB:
	mz = m.Env.PyObject_GetAttr(m, l0, fg)
	a = m.M
	ad = mz
	goto cC
cD:
	cZ = Fn8278(m, l1, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cZ
	if cZ == 0 {
		J = fj
		K = fi
		L = ad
		goto g
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aL:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	mA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8256(m, mA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bR
	mB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8256(m, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	mC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8256(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	Fn8441(m, aS, G, F, H)
	a = m.M
	I = cZ
	goto i
a:
	cb = 0
	h8 = cb
	h9 = Q
	ia = cb
	ib = cb
	ic = cb
	id = R
	goto cr
S:
	Q = 1115
	R = w
	goto a
aM:
	h1 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = E
	if ca == 0 {
		goto T
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h2 {
		goto T
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h3
	if h3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
T:
	if d == 0 {
		goto U
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h4 {
		goto U
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h5
	if h5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if e == 0 {
		aP = br
		u = l3
		aQ = b
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h6 {
		aP = br
		u = l3
		aQ = b
		goto b
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h7
	if h7 == 0 {
		lA = br
		lB = l3
		lC = b
		lD = e
		goto bY
	}
	aP = br
	u = l3
	aQ = b
	goto b
L:
	mW = m.G13
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if fQ == 0 {
		Q = n
		R = w
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	O = *(*int32)(unsafe.Add(a, uint32(mW)))
	if af == O {
		goto V
	}
	mX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(mX)+84))
	if fR&67108864 == 0 {
		goto cE
	}
	mY = Fn8443(m, af, O)
	a = m.M
	c8 = mY
aN:
	if c8 == 0 {
		Q = n
		R = w
		goto a
	}
V:
	fW = m.G1
	Fn8287(m, fW+38738, n, fW+1665)
	a = m.M
	Fn8433(m, D, b+56, b+60, b+52)
	a = m.M
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	c9 = m6
cF:
	ag = *(*int32)(unsafe.Add(a, uint32(c9)))
	if ag == 0 {
		goto cG
	}
	m7 = m.G5
	if ag != m7 {
		goto cH
	}
cG:
	fX = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if fX != 0 {
		c9 = fX
		goto cF
	}
	da = 0
	ah = da
	ai = da
	aj = da
cI:
	m9 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[46])))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if f1 == 0 {
		goto cJ
	}
	nb = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, l0, f0)
	a = m.M
	x = nb
cK:
	if x != 0 {
		goto cL
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gs = nd
cM:
	Fn8256(m, gs)
	a = m.M
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	Fn8256(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	nj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8256(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	gt = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	if gt == y {
		gu = y
		goto cN
	}
	nk = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	gu = nk
cN:
	nl = m.G13
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.G4
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = Fn8323(m, gu, no, nm)
	a = m.M
	if np != 0 {
		goto cO
	}
	dr = 1119
	ds = y
aO:
	g6 = 0
	dt = g6
	du = dr
	dv = g6
	dw = ds
aP:
	g7 = dt
	g8 = du
	g9 = dv
	ha = 0
	hb = dw
cP:
	hc = 0
	hd = g7
	he = g8
	hf = g9
	hg = ha
	hh = hb
cQ:
	Fn8441(m, bi, aj, ah, ai)
	a = m.M
	hi = 0
	at = hc
	au = hd
	av = he
	aw = hf
	ax = hi
	ay = hi
	az = hg
	aA = hh
	goto M
cj:
	mK = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+84))
	if -1 < mL {
		goto j
	}
	if -1 < fH {
		goto j
	}
	mM = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if mM&1073741824 == 0 {
		goto j
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if mN&64 == 0 {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+172))
	if c0 == 0 {
		goto cR
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if fI < 1 {
		goto L
	}
	c1 = c0 + 16
	fJ = fI
cS:
	mO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if mO == N {
		goto K
	}
	fK = fJ + -1
	if fK == 0 {
		goto L
	}
	c1 = c1 + 4
	fJ = fK
	goto cS
j:
	mQ = m.Env.PyErr_GivenExceptionMatches(m, ae, N)
	a = m.M
	c3 = mQ
	goto aF
cR:
	c2 = ae
cT:
	if c2 == 0 {
		goto cU
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if fL != N {
		c2 = fL
		goto cT
	}
	goto K
cU:
	mP = m.G19
	c3 = base.B2i32(N == mP)
	goto aF
ck:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto aQ
	}
	mT = m.G17
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_GivenExceptionMatches(m, fN, mU)
	a = m.M
	if mV != 0 {
		goto cV
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fO
	Q = 1115
	R = fO
	goto a
aQ:
	fP = Fn8290(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fP
	if fP != 0 {
		goto cm
	}
	goto S
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cE:
	mZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+84))
	if -1 < m0 {
		goto k
	}
	if -1 < fR {
		goto k
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if m1&1073741824 == 0 {
		goto k
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if m2&64 == 0 {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if c5 == 0 {
		goto cW
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if fS < 1 {
		Q = n
		R = w
		goto a
	}
	c6 = c5 + 16
	fT = fS
cX:
	m3 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if m3 == O {
		goto V
	}
	fU = fT + -1
	if fU == 0 {
		Q = n
		R = w
		goto a
	}
	c6 = c6 + 4
	fT = fU
	goto cX
k:
	m5 = m.Env.PyErr_GivenExceptionMatches(m, af, O)
	a = m.M
	c8 = m5
	goto aN
cW:
	c7 = af
cY:
	if c7 == 0 {
		goto cZ
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c7)+128))
	if fV != O {
		c7 = fV
		goto cY
	}
	goto V
cZ:
	m4 = m.G19
	c8 = base.B2i32(O == m4)
	goto aN
cH:
	fY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fY {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY + 1
c0:
	db = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fZ {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = fZ + 1
c1:
	m8 = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	ah = ag
	ai = m8
	aj = db
	goto cI
cJ:
	nc = m.Env.PyObject_GetAttr(m, l0, f0)
	a = m.M
	x = nc
	goto cK
cL:
	ne = *(*int32)(unsafe.Add(a, uint32(x)+4))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ne)+87)))
	if nf&16 == 0 {
		goto aR
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if f2 == 0 {
		goto aR
	}
	nh = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, l1, x)
	a = m.M
	aT = nh
c2:
	if aT != 0 {
		goto c3
	}
	gs = 0
	goto cM
aR:
	ni = m.Env.PyObject_GetAttr(m, l1, x)
	a = m.M
	aT = ni
	goto c2
c3:
	f3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f3 {
		goto aS
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f4
	if f4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	if aj == dc {
		goto W
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f5 {
		goto W
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f6
	if f6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if ah == 0 {
		goto X
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f7 {
		goto X
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f8
	if f8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	if ai == 0 {
		goto Y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f9 {
		goto Y
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ga
	if ga != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bY == 0 {
		goto Z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gb {
		goto Z
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gc
	if gc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Z:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gd
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bZ == gd {
		goto aa
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ge {
		goto aa
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gf
	if gf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aa:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gg
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b0 == gg {
		goto ab
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gh {
		goto ab
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gi
	if gi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ab:
	gj = *(*int32)(unsafe.Add(a, uint32(D)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = E
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gk
	if b1 == gk {
		goto ac
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gl {
		goto ac
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gm
	if gm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ac:
	if d == 0 {
		goto ad
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gn {
		goto ad
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gp
	if gp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if e == 0 {
		h = aT
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gq {
		h = aT
		goto c
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gr
	if gr == 0 {
		in = aT
		goto b9
	}
	h = aT
	goto c
cO:
	dd = m.G1
	Fn8287(m, dd+38738, 1119, dd+1665)
	a = m.M
	Fn8433(m, bi, b+48, b+44, b+40)
	a = m.M
	aU = 1121
	nq = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[50])))
	o = Fn8273(m, nq)
	a = m.M
	if o == 0 {
		dr = aU
		ds = y
		goto aO
	}
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[51])))
	z = Fn8273(m, ns)
	a = m.M
	if z == 0 {
		gK = y
		goto aT
	}
	nt = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[46])))
	nu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if gw == 0 {
		goto c4
	}
	nv = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, l0, gv)
	a = m.M
	ak = nv
c5:
	if ak == 0 {
		dt = z
		du = aU
		dv = o
		dw = y
		goto aP
	}
	nx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ny = m.G22
	if nx == ny {
		goto c6
	}
	aV = z
	gB = aR
	gC = -2147483648
	b2 = 0
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	nz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[54])))
	if al != 0 {
		goto c8
	}
	g7 = aV
	g8 = aU
	g9 = o
	ha = b2
	hb = ak
	goto cP
c9:
	nA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nB = m.G22
	if nA == nB {
		goto da
	}
	bm = 0
	am = o
	b3 = aR
	b4 = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	di = Fn8274(m, am, b3, b4, 0)
	a = m.M
	Fn8256(m, bm)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gP {
		goto aU
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gQ
	if gQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aU:
	gR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gR {
		goto aV
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gS
	if gS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aV:
	dj = 0
	if di == dj {
		dr = aU
		ds = dj
		goto aO
	}
	b5 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b5 != 0 {
		goto db
	}
	dk = 0
	hc = di
	hd = dk
	he = aU
	hf = dk
	hg = dk
	hh = dj
	goto cQ
aT:
	dt = 0
	du = aU
	dv = o
	dw = gK
	goto aP
c4:
	nw = m.Env.PyObject_GetAttr(m, l0, gv)
	a = m.M
	ak = nw
	goto c5
c6:
	de = *(*int32)(unsafe.Add(a, uint32(z)+8))
	df = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gx {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gx + 1
dc:
	gy = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gy {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gy + 1
dd:
	gz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gz {
		goto aW
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gA
	if gA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aW:
	aV = de
	gB = b + 16
	gC = 1
	b2 = df
	goto c7
c8:
	gD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gD {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gD + 1
de:
	bj = m.Env.PyObject_Vectorcall(m, aV, gB, gC, al)
	a = m.M
	Fn8256(m, b2)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gE {
		goto aX
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gF
	if gF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aX:
	gG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gG {
		goto aY
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gH
	if gH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aY:
	gI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aZ:
	if bj != 0 {
		goto c9
	}
	gK = 0
	goto aT
da:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gL {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gL + 1
df:
	gM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gM {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gM + 1
dg:
	dg = 3
	dh = b + 16
	gN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gN {
		bm = bl
		am = bk
		b3 = dh
		b4 = dg
		goto ae
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gO
	if gO != 0 {
		bm = bl
		am = bk
		b3 = dh
		b4 = dg
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bm = bl
	am = bk
	b3 = dh
	b4 = dg
	goto ae
db:
	gT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gT {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gT + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = di
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = l1
	dl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gU = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gU {
		goto a0
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = gV
	if gV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gW = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gW {
		goto a1
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = gX
	if gX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gY = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gY {
		goto a2
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = gZ
	if gZ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g0 {
		goto a3
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = g1
	if g1 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g2 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < g2 {
		goto a4
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = g3
	if g3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < g4 {
		goto a5
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = g5
	if g5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn8441(m, bi, aj, ah, ai)
	a = m.M
	br = b5
	goto aM
cn:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto di
	}
	nE = m.G17
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_GivenExceptionMatches(m, hl, nF)
	a = m.M
	if nG == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	hm = Fn8290(m, dx)
	a = m.M
	if hm == 0 {
		goto S
	}
	s = hm
	goto aG
co:
	nK = m.Env.PyObject_GetAttr(m, l0, hn)
	a = m.M
	an = nK
	goto cp
cq:
	nL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	nM = m.G22
	if nL == nM {
		goto dj
	}
	ht = -2147483648
	hu = aR
	aW = s
	ao = 0
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	nN = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[54])))
	if ap == 0 {
		hE = an
		hF = aW
		hG = ao
		goto dl
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hv {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv + 1
dm:
	nO = m.Env.PyObject_Vectorcall(m, aW, hu, ht, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nO
	if ao == 0 {
		goto af
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hw {
		goto af
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hx
	if hx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	hy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hy {
		goto a6
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hz
	if hz != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a6:
	hA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hA {
		goto a7
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hB
	if hB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a7:
	hC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hC {
		goto a8
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hD
	if hD != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a8:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bo != 0 {
		goto dn
	}
	dB = 0
	hE = dB
	hF = dB
	hG = dB
dl:
	b7 = 0
	at = b7
	au = b7
	av = b6
	aw = b7
	ax = hE
	ay = hF
	az = hG
	aA = b7
	goto M
dj:
	dz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hp {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = hp + 1
do:
	hq = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hq {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hq + 1
dp:
	hr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hr {
		goto a9
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hs
	if hs != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a9:
	ht = 1
	hu = b + 16
	aW = dz
	ao = dA
	goto dk
dn:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nP = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	nQ = m.G22
	if nP == nQ {
		goto dq
	}
	P = 0
	ar = aq
	b8 = aR
	b9 = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	hL = 0
	dE = Fn8274(m, ar, b8, b9, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	if P == hL {
		goto ah
	}
	hM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hM {
		goto ah
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hN
	if hN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	hO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hO {
		goto ba
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hP
	if hP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ba:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dF
	hQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hQ {
		goto bb
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hR
	if hR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bb:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hS
	if dE == hS {
		Q = b6
		R = dF
		goto a
	}
	bq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	as = 0
	if bq == as {
		at = as
		au = as
		av = b6
		aw = as
		ax = as
		ay = as
		az = as
		aA = dF
		goto M
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hT {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hT + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = l1
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hU
	dG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hV = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < hV {
		goto bc
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = hW
	if hW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hX = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hX {
		goto bd
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = hY
	if hY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hZ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hZ {
		goto be
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = h0
	if h0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	br = bq
	goto aM
dq:
	aX = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hH {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hH + 1
ds:
	hI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hI {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hI + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	dC = 3
	dD = b + 16
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hJ {
		P = bp
		ar = aX
		b8 = dD
		b9 = dC
		goto ag
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hK
	if hK != 0 {
		P = bp
		ar = aX
		b8 = dD
		b9 = dC
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	P = bp
	ar = aX
	b8 = dD
	b9 = dC
	goto ag
ca:
	nU = m.Env.PyObject_GetAttr(m, l0, io)
	a = m.M
	aB = nU
	goto cb
cc:
	iq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iq {
		goto bf
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ir
	if ir != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	nV = m.G5
	if aB != nV {
		goto du
	}
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[45])))
	if nX == 0 {
		goto bg
	}
	nY = m.G5
	if l4 != nY {
		goto bg
	}
	cd = 0
	nZ = m.G52
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	Fn8322(m, n0, cd, cd, cd)
	a = m.M
	aM = 1124
	aN = cd
	goto d
ai:
	aM = 1126
	aN = bt
	goto d
bh:
	aM = 1127
	aN = bt
	goto d
du:
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	dU = oK
dv:
	aF = *(*int32)(unsafe.Add(a, uint32(dU)))
	if aF == 0 {
		goto dw
	}
	oL = m.G5
	if aF != oL {
		goto dx
	}
dw:
	iX = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if iX != 0 {
		dU = iX
		goto dv
	}
	dV = 0
	dX = dV
	A = dV
	B = dV
dy:
	oN = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[48])))
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if i1 == 0 {
		goto dz
	}
	oP = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, l0, i0)
	a = m.M
	t = oP
dA:
	if t == 0 {
		goto bi
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+52))
	i4 = *(*int32)(unsafe.Add(a, uint32(i2)+56))
	if i4 == 0 {
		goto bj
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	if i5 == 0 {
		goto bj
	}
	oR = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, t, h)
	a = m.M
	i = oR
bk:
	if i == 0 {
		goto bi
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < i6 {
		goto bl
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = i7
	if i7 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bl:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	oV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(oV)+87)))
	if oW&4 == ch {
		goto dB
	}
	cj = l3
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	jb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jb {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = jb + 1
dD:
	p = m.Env.PySequence_List(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p == 0 {
		goto aj
	}
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jc
	jd = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[49])))
	dY = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[55])))
	oY = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, oX, dY, oY)
	a = m.M
	if bz == jc {
		goto dE
	}
	je = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < je {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = je + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz
	T = bz
dG:
	o2 = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[56])))
	o3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(o3)+72))
	if ji == 0 {
		goto dH
	}
	o4 = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, i, jh)
	a = m.M
	a2 = o4
dI:
	if a2 == 0 {
		goto aj
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o7 = m.G22
	if o6 == o7 {
		goto dJ
	}
	U = 0
	ck = -2147483647
	cl = aR
	aG = T
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	jn = 0
	aH = Fn8274(m, aG, cl, ck, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	if U == jn {
		goto al
	}
	jo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jo {
		goto al
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jp
	if jp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jq {
		goto bm
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jr
	if jr != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bm:
	js = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < js {
		goto bn
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jt
	if jt != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bn:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d2
	if aH == d2 {
		aL = d2
		goto e
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if o8 <= d3 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d3 + 1
	o9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(o9+d3<<2))) = aH
dL:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	a5 = m.Env.PyList_AsTuple(m, p)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jx {
		goto bo
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jy
	if jy != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	if a5 == 0 {
		aL = cm
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	pb = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	if V == 0 {
		aL = cm
		goto e
	}
	jz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jz {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jz + 1
dM:
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[58])))
	d4 = m.Env.PyObject_VectorcallMethod(m, pd, b+16, int32(-2147483645), V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	cn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn == 0 {
		goto am
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jA {
		goto am
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jB
	if jB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	jC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jC {
		goto bp
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jD
	if jD != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jE {
		goto bq
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jF
	if jF != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if d4 != 0 {
		goto dN
	}
	aL = cm
e:
	bC = 0
	ej = bC
	ek = bC
	el = 1147
	em = aL
	en = bC
	eo = bC
	ep = i
	eq = cj
	er = bC
br:
	kT = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = dX
	if cH == 0 {
		goto an
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kU {
		goto an
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kV
	if kV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
an:
	if B == 0 {
		goto ao
	}
	kW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kW {
		goto ao
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kX
	if kX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	kY = 0
	if A == kY {
		goto ap
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kZ {
		goto ap
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = k0
	if k0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	eu = eq
	a8 = ej
	a9 = ek
	ev = el
	ba = em
	bb = en
	bc = eo
	ew = ep
	bd = er
	be = 0
	ex = h
	bf = kY
	goto az
bg:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[59])))
	S = Fn8273(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	dJ = 1125
	if S == bt {
		aM = dJ
		aN = bt
		goto d
	}
	n3 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[60])))
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if it == 0 {
		goto dO
	}
	n5 = m.T0[it].(func(*base.Module, int32, int32) int32)(m, l0, is)
	a = m.M
	f = n5
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f == 0 {
		goto ai
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n7 = m.G25
	if dK != n7 {
		goto dQ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		iv = dL
		goto dR
	}
	iu = dL + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = iu
	iv = iu
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	aC = f
	dM = iv
dS:
	if 1073741823 < dM {
		goto bs
	}
	iw = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iw
	if iw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bs:
	ok = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[61])))
	ol = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	if iy == 0 {
		goto dT
	}
	om = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, l4, ix)
	a = m.M
	g = om
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g == 0 {
		goto bh
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oo = m.G25
	if dN != oo {
		goto dV
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dO {
		iA = dO
		goto dW
	}
	iz = dO + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = iz
	iA = iz
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	dP = iA
	aD = g
dX:
	if 1073741823 < dP {
		goto bt
	}
	iB = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iB
	if iB != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bt:
	dQ = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	iC = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	oE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	oF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	iE = 25
	iF = 31
	iG = 2
	iH = 7
	aY = Fn8468(m, b+16, 5, oE+oF+103, iD<<(uint(iE)%32)>>(uint(iF)%32)+int32(uint32(iD)>>(uint(iG)%32))&iH|(iC<<(uint(iE)%32)>>(uint(iF)%32)+int32(uint32(iC)>>(uint(iG)%32))&iH))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	if aY == 0 {
		goto ai
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iI {
		goto bu
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iJ
	if iJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iK {
		goto bv
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iL
	if iL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oH = m.G22
	if oG == oH {
		goto dY
	}
	oI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aE = oI
	bw = oJ
	ce = b + 12
	cf = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	iQ = 0
	a1 = Fn8274(m, aE, ce, cf, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	Fn8256(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iR {
		goto bw
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iS
	if iS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iT {
		goto bx
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iU
	if iU != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bx:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	if a1 == dT {
		aM = dJ
		aN = dT
		goto d
	}
	cg = 0
	Fn8322(m, a1, cg, cg, cg)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iV {
		goto by
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iW
	if iW != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aM = dJ
	aN = cg
	goto d
dO:
	n6 = m.Env.PyObject_GetAttr(m, l0, is)
	a = m.M
	f = n6
	goto dP
dQ:
	n8 = m.G24
	if dK != n8 {
		goto dZ
	}
	n9 = m.G24
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+44))
	ob = m.T0[oa].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bu = ob
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu
	if bu == 0 {
		goto ai
	}
	oj = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = bu
	dM = oj
	goto dS
dZ:
	oc = m.G23
	if dK == oc {
		od = m.G23
		oe = *(*int32)(unsafe.Add(a, uint32(od)+44))
		of = m.T0[oe].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bu = of
		goto bz
	}
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[65])))
	oi = m.Env.PyObject_Format(m, f, oh)
	a = m.M
	bu = oi
	goto bz
dT:
	on = m.Env.PyObject_GetAttr(m, l4, ix)
	a = m.M
	g = on
	goto dU
dV:
	op = m.G24
	if dN != op {
		goto d0
	}
	oq = m.G24
	or = *(*int32)(unsafe.Add(a, uint32(oq)+44))
	os = m.T0[or].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	bv = os
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	if bv == 0 {
		goto bh
	}
	oA = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = oA
	aD = bv
	goto dX
d0:
	ot = m.G23
	if dN == ot {
		ou = m.G23
		ov = *(*int32)(unsafe.Add(a, uint32(ou)+44))
		ow = m.T0[ov].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		bv = ow
		goto bA
	}
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[65])))
	oz = m.Env.PyObject_Format(m, g, oy)
	a = m.M
	bv = oz
	goto bA
dY:
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iM {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iM + 1
d1:
	iN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iN {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = iN + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	dR = 2
	dS = b + 8
	iO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iO {
		aE = a0
		bw = aZ
		ce = dS
		cf = dR
		goto aq
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iP
	if iP != 0 {
		aE = a0
		bw = aZ
		ce = dS
		cf = dR
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aE = a0
	bw = aZ
	ce = dS
	cf = dR
	goto aq
dx:
	iY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iY {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = iY + 1
d3:
	dW = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < iZ {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = iZ + 1
d4:
	oM = m.Env.PyException_GetTraceback(m, aF)
	a = m.M
	dX = aF
	A = oM
	B = dW
	goto dy
dz:
	oQ = m.Env.PyObject_GetAttr(m, l0, i0)
	a = m.M
	t = oQ
	goto dA
aj:
	aL = 0
	goto e
l:
	ej = cA
	ek = cB
	el = cC
	em = cD
	en = cE
	eo = cF
	ep = 0
	eq = l3
	er = cG
	goto br
bB:
	kS = 0
	cA = kS
	cB = kN
	cC = kO
	cD = kP
	cE = kQ
	cF = kR
	cG = kS
	goto l
bC:
	kN = kJ
	kO = kK
	kP = kL
	kQ = kM
	kR = 0
	goto bB
m:
	kI = 0
	kJ = kI
	kK = cy
	kL = cz
	kM = kI
	goto bC
ar:
	cy = 1136
	cz = ei
	goto m
n:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(bx)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = dX
	if cx == kA {
		goto as
	}
	kC = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kC {
		goto as
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kD
	if kD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
as:
	if B == 0 {
		goto at
	}
	kE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kE {
		goto at
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kF
	if kF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
at:
	if A == 0 {
		goto au
	}
	kG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kG {
		goto au
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kH
	if kH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	bM = ct
	bN = cw
	bO = b
	bP = cv
	bQ = h
	goto bX
dN:
	ct = d4
	cu = b + 56
	cv = i
	cw = cj
	goto n
bi:
	c = 0
	Fn8256(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	Fn8256(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	Fn8256(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn8256(m, c)
	a = m.M
	Fn8256(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	pe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8256(m, pe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn8256(m, c)
	a = m.M
	Fn8256(m, c)
	a = m.M
	Fn8256(m, c)
	a = m.M
	Fn8256(m, c)
	a = m.M
	Fn8256(m, c)
	a = m.M
	Fn8256(m, c)
	a = m.M
	Fn8256(m, c)
	a = m.M
	Fn8256(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	jG = *(*int32)(unsafe.Add(a, uint32(bx)+88))
	if jG == c {
		jH = c
		goto d5
	}
	pf = *(*int32)(unsafe.Add(a, uint32(jG)+4))
	jH = pf
d5:
	pg = m.G13
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.G51
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = Fn8323(m, jH, pj, ph)
	a = m.M
	if pk != 0 {
		goto d6
	}
	cy = 1131
	cz = c
	goto m
bj:
	if i3 == 0 {
		goto d7
	}
	oS = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	if oS != 0 {
		oT = Fn8295(m, t, h)
		a = m.M
		i = oT
		goto bk
	}
d7:
	oU = Fn8296(m, t, h)
	a = m.M
	i = oU
	goto bk
dB:
	ci = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	if ci == 0 {
		by = 0
		ej = by
		ek = by
		el = 1146
		em = ch
		en = by
		eo = by
		ep = i
		eq = l3
		er = by
		goto br
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i8 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i8 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = l3
	i9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i9 {
		goto bD
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = ja
	if ja != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cj = ci
	goto dC
dE:
	jf = m.Env.PyErr_Occurred(m)
	a = m.M
	if jf == 0 {
		goto bE
	}
	oZ = m.G17
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_GivenExceptionMatches(m, jf, o0)
	a = m.M
	if o1 != 0 {
		goto d9
	}
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jg
	aL = jg
	goto e
bE:
	dZ = Fn8290(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dZ
	if dZ == 0 {
		goto aj
	}
	T = dZ
	goto dG
d9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
dH:
	o5 = m.Env.PyObject_GetAttr(m, i, jh)
	a = m.M
	a2 = o5
	goto dI
dJ:
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jj {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = jj + 1
ea:
	jk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jk {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = jk + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	d0 = 2
	d1 = b + 16
	jl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jl {
		U = a3
		ck = d0
		cl = d1
		aG = a4
		goto ak
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jm
	if jm != 0 {
		U = a3
		ck = d0
		cl = d1
		aG = a4
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	U = a3
	ck = d0
	cl = d1
	aG = a4
	goto ak
dK:
	pa = m.Env.PyList_Append(m, p, aH)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ju {
		goto bF
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jv
	if jv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bF:
	jw = 0
	if pa < jw {
		aL = jw
		goto e
	}
	goto dL
d6:
	d5 = m.G1
	Fn8287(m, d5+38738, 1131, d5+1665)
	a = m.M
	Fn8433(m, bx, b+56, b+60, b+40)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[45])))
	if pl == 0 {
		goto ec
	}
	pm = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[48])))
	pn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if jJ == 0 {
		goto ed
	}
	po = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, l0, jI)
	a = m.M
	aI = po
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	jK = 1135
	if aI == 0 {
		cy = jK
		cz = c
		goto m
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jL {
		goto bG
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jM
	if jM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bG:
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jN
	pq = m.G5
	if aI == pq {
		pr = m.G52
		ps = *(*int32)(unsafe.Add(a, uint32(pr)))
		d6 = 0
		Fn8322(m, ps, d6, d6, d6)
		a = m.M
		cy = jK
		cz = jN
		goto m
	}
ec:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[50])))
	j = Fn8273(m, pu)
	a = m.M
	if j == aJ {
		ei = aJ
		goto ar
	}
	jO = 1137
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[66])))
	q = Fn8273(m, pw)
	a = m.M
	if q != 0 {
		goto ef
	}
	kJ = 0
	kK = jO
	kL = aJ
	kM = j
	goto bC
ed:
	pp = m.Env.PyObject_GetAttr(m, l0, jI)
	a = m.M
	aI = pp
	goto ee
ef:
	px = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[46])))
	py = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(py)+72))
	if jQ == 0 {
		goto eg
	}
	pz = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, l0, jP)
	a = m.M
	C = pz
eh:
	if C != 0 {
		goto ei
	}
	kN = 0
	kO = 1138
	kP = aJ
	kQ = j
	kR = q
	goto bB
eg:
	pA = m.Env.PyObject_GetAttr(m, l0, jP)
	a = m.M
	C = pA
	goto eh
ei:
	pB = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[48])))
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if jS == 0 {
		goto ej
	}
	pD = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, l0, jR)
	a = m.M
	k = pD
ek:
	if k != 0 {
		goto el
	}
	jT = 0
	cA = jT
	cB = jT
	cC = 1140
	cD = aJ
	cE = j
	cF = q
	cG = C
	goto l
ej:
	pE = m.Env.PyObject_GetAttr(m, l0, jR)
	a = m.M
	k = pE
	goto ek
el:
	pF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pG = m.G37
	if pF != pG {
		goto bH
	}
	pH = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, k)
	a = m.M
	if pH == 0 {
		goto bH
	}
	jU = *(*int32)(unsafe.Add(a, uint32(k)))
	if jU <= 1073741823 {
		goto em
	}
	W = k
av:
	pJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pK = m.G22
	if pJ == pK {
		goto en
	}
	cp = 0
	j2 = -2147483648
	a6 = q
	j3 = b + 16 | 4
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	pL = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[67])))
	if aK != 0 {
		goto ep
	}
	kd = cp
	ke = W
	kf = a6
	kg = C
eq:
	cA = kd
	cB = 0
	cC = jO
	cD = ke
	cE = j
	cF = kf
	cG = kg
	goto l
bI:
	if 1073741823 < d7 {
		W = co
		goto av
	}
	jX = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jX
	if jX != 0 {
		W = co
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	W = co
	goto av
bH:
	jW = m.Env.PySequence_List(m, k)
	a = m.M
	if jW != 0 {
		goto er
	}
	cA = 0
	cB = k
	cC = 1140
	cD = aJ
	cE = j
	cF = q
	cG = C
	goto l
em:
	jV = jU + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = jV
	d7 = jV
	co = k
	goto bI
er:
	pI = *(*int32)(unsafe.Add(a, uint32(k)))
	d7 = pI
	co = jW
	goto bI
en:
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < jY {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = jY + 1
es:
	jZ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < jZ {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = jZ + 1
et:
	j0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j0 {
		goto bJ
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = j1
	if j1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bJ:
	cp = d9
	j2 = 1
	a6 = d8
	j3 = b + 16
	goto eo
eu:
	pN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pO = m.G22
	if pN == pO {
		goto ev
	}
	pP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eb = pP
	bB = j
	kl = aR
	km = -2147483646
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	kn = 0
	ec = Fn8274(m, bB, kl, km, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	Fn8256(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ko {
		goto bK
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kp
	if kp != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kq {
		goto bL
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kr
	if kr != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bL:
	ed = 0
	if ec == ed {
		ei = ed
		goto ar
	}
	a7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a7 == 0 {
		ei = ed
		goto ar
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ks {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ks + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = l1
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kt
	Fn8256(m, kt)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ku = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ku {
		goto bM
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = kv
	if kv != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kw = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < kw {
		goto bN
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = kx
	if kx != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bN:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cs
	eg = b + 40
	eh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ky = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ky <= 1073741823 {
		goto ey
	}
	ct = a7
	cu = eg
	cv = cs
	cw = l3
	goto n
ep:
	j4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j4 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = j4 + 1
ez:
	pM = m.Env.PyObject_Vectorcall(m, a6, j3, j2, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pM
	Fn8256(m, cp)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < j5 {
		goto bO
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = j6
	if j6 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bO:
	j7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < j7 {
		goto bP
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = j8
	if j8 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bP:
	j9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j9 {
		goto bQ
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ka
	if ka != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bQ:
	kb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kb {
		goto bR
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kc
	if kc != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bR:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bA != 0 {
		goto eu
	}
	cq = 0
	kd = cq
	ke = cq
	kf = cq
	kg = cq
	goto eq
ev:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cr
	ea = *(*int32)(unsafe.Add(a, uint32(j)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kh {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = kh + 1
eA:
	ki = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ki {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ki + 1
eB:
	kj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kj {
		goto bS
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kk
	if kk != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bS:
	eb = cr
	bB = ea
	kl = b + 16
	km = 3
	goto ew
ey:
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = kz
	if kz != 0 {
		ct = a7
		cu = eg
		cv = cs
		cw = l3
		goto n
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	ct = a7
	cu = eg
	cv = cs
	cw = l3
	goto n
}
