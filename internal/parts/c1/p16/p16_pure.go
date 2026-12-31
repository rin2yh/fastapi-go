//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p15"
	"unsafe"
)

func Fn1141(m *base.Module, l0 int32) int32 {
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
	LF = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[0])))
	kd = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[1])))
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
	LL = m.G32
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
	c = Fn772(m, fs, pe, pf)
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
	Fn780(m, Lj+41252, fq, Lj+2244)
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
	LH = m.G20
	LI = *(*int32)(unsafe.Add(a, uint32(LH)))
	LJ = m.Env.PyErr_GivenExceptionMatches(m, o8, LI)
	a = m.M
	if LJ == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	o9 = Fn783(m, kd)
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
	LM = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[0])))
	kh = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[2])))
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
	LS = m.G32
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
	am = Fn772(m, fu, pu, pv)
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
	LO = m.G20
	LP = *(*int32)(unsafe.Add(a, uint32(LO)))
	LQ = m.Env.PyErr_GivenExceptionMatches(m, po, LP)
	a = m.M
	if LQ == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gA:
	pp = Fn783(m, kh)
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
	LT = m.G13
	if pC == LT {
		goto gD
	}
	LU = m.G11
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
	Mf = m.G11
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
	Mk = m.G26
	if q == Mk {
		goto bz
	}
	Ml = m.G14
	if q == Ml {
		goto bz
	}
	Mm = m.G5
	if q != Mm {
		goto gI
	}
bz:
	Mn = m.G26
	p9 = base.B2i32(q == Mn)
gJ:
	if p9 == 0 {
		goto bA
	}
	hX = 0
	W = Fn948(m, q, hX, hX)
	a = m.M
	if W == hX {
		qb = hX
		goto bB
	}
	Mo = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[3])))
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
	X = Fn948(m, q, hY, hY)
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
	aaf = Fn1035(m)
	a = m.M
	if aaf != 0 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = Km
	Kp = m.G1
	if dz != 0 {
		goto gO
	}
	Kq = 29282
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = Kp + Kq
	aag = m.G34
	aah = *(*int32)(unsafe.Add(a, uint32(aag)))
	aai = m.Env.PyErr_Format(m, aah, Kp+55781, b+672)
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
	LX = m.G34
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	LZ = m.Env.PyErr_Format(m, LY, LW+107006, b+640)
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
	pL = 29282
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pK + pL
	L0 = m.G34
	L2 = *(*int32)(unsafe.Add(a, uint32(L0)))
	Ma = m.Env.PyErr_Format(m, L2, pK+55781, b+656)
	a = m.M
	oy = pJ
	oz = kl
	goto aB
gV:
	pL = 107542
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
	Md = Fn1038(m, Mc, 2)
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
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[4])))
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
	aab = Fn1035(m)
	a = m.M
	if aab != 0 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Jx
	JA = m.G1
	if dU != 0 {
		goto gY
	}
	JB = 29282
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = JA + JB
	aac = m.G34
	aad = *(*int32)(unsafe.Add(a, uint32(aac)))
	aae = m.Env.PyErr_Format(m, aad, JA+55781, b+352)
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
	Z9 = m.G12
	aaa = *(*int32)(unsafe.Add(a, uint32(Z9)))
	Fn815(m, aaa, hm, jz)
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
	Z5 = Fn1035(m)
	a = m.M
	if Z5 != 0 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = IJ
	IM = m.G1
	if d1 != 0 {
		goto g3
	}
	IN = 29282
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = IM + IN
	Z6 = m.G34
	Z7 = *(*int32)(unsafe.Add(a, uint32(Z6)))
	Z8 = m.Env.PyErr_Format(m, Z7, IM+55781, b+272)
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
	Z1 = Fn1035(m)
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
	Iz = 29282
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Iy + Iz
	Z2 = m.G34
	Z3 = *(*int32)(unsafe.Add(a, uint32(Z2)))
	Z4 = m.Env.PyErr_Format(m, Z3, Iy+55781, b+64)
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
	ZX = Fn1035(m)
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
	Is = 29282
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Ir + Is
	ZY = m.G34
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZY)))
	Z0 = m.Env.PyErr_Format(m, ZZ, Ir+55781, b+112)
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
	ZS = Fn1035(m)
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
	ZI = Fn1026(m, g, bv)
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
	Zl = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[5])))
	Hi = 2628
	Zm = m.G5
	cE = Fn769(m, Zl)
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
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[6])))
	cy = Fn769(m, Yd)
	a = m.M
	if cy == 0 {
		e6 = i4
		e7 = i5
		e8 = Q
		e9 = Fl
		goto k
	}
	Ye = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	Yf = m.G32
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
	J = Fn772(m, gW, Fq, Fr)
	a = m.M
	Fn746(m, na)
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
	Yg = m.G26
	if n == Yg {
		goto cp
	}
	Yh = m.G14
	if n == Yh {
		goto cp
	}
	Yi = m.G5
	if n != Yi {
		goto hh
	}
cp:
	Yj = m.G26
	Fw = base.B2i32(n == Yj)
hi:
	if Fw == 0 {
		goto hj
	}
	Fx = 0
	d2 = Fn948(m, n, Fx, Fx)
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
	ai = Fn948(m, e, mM, mM)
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
	Vm = m.G32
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
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = Vo
	eT = Fn772(m, gE, B9, B8)
	a = m.M
	Fn746(m, mG)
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
	Vp = Fn1026(m, bK, eT)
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
	q1 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[8])))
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
	Nn = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[0])))
	kA = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[9])))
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
	Nt = m.G32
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
	P = Fn772(m, fH, rq, rp)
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
	Fn746(m, sa)
	a = m.M
	Fn746(m, sc)
	a = m.M
	Fn746(m, r9)
	a = m.M
	Fn746(m, sd)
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
	NW = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[10])))
	ca = Fn769(m, NW)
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
	Fn1040(m, b9, N2, N3, N4)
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
	ql = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[11])))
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
	Mr = m.G33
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
	qi = Fn963(m, MB)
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
	MG = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[0])))
	ks = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[10])))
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
	qr = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[12])))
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
	MI = m.G20
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)))
	MK = m.Env.PyErr_GivenExceptionMatches(m, qp, MJ)
	a = m.M
	if MK == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hZ:
	qq = Fn783(m, ks)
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
	eo = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[13])))
	qv = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < qv {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = qv + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = r
	MQ = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[14])))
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
	MS = m.G33
	if qz == MS {
		goto h1
	}
	MT = m.G5
	if b7 != MT {
		qA = m.G1
		MU = *(*int32)(unsafe.Add(a, uint32(qz)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = qA + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = MU
		MV = m.G16
		MW = *(*int32)(unsafe.Add(a, uint32(MV)))
		MX = m.Env.PyErr_Format(m, MW, qA+29047, b)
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
	MZ = m.G32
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
	bp = Fn772(m, fD, qF, qG)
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
	M1 = m.G11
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
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[4])))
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
	M9 = m.G33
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
	q9 = Fn963(m, Nj)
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
	TE = m.G26
	if I == TE {
		goto cI
	}
	TF = m.G14
	if I == TF {
		goto cI
	}
	TG = m.G5
	if I != TG {
		goto ir
	}
cI:
	TH = m.G26
	zX = base.B2i32(I == TH)
is:
	if zX == 0 {
		goto cJ
	}
	iK = 0
	ag = Fn948(m, I, iK, iK)
	a = m.M
	if ag == iK {
		zZ = iK
		goto cK
	}
	TI = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[15])))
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
	AT = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[16])))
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
	Ul = m.G26
	if bl == Ul {
		goto cO
	}
	Um = m.G14
	if bl == Um {
		goto cO
	}
	Un = m.G5
	if bl != Un {
		goto ix
	}
cO:
	Uo = m.G26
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
	A1 = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[17])))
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
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[18])))
	A4 = Fn1142(m, dX, Uu)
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
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[10])))
	cc = Fn769(m, O7)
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
	aa = Fn948(m, O, k3, k3)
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
	N8 = m.G26
	if A == N8 {
		goto cV
	}
	N9 = m.G14
	if A == N9 {
		goto cV
	}
	Oa = m.G5
	if A != Oa {
		goto iI
	}
cV:
	Ob = m.G26
	sr = base.B2i32(A == Ob)
iJ:
	if sr != 0 {
		goto iK
	}
	Oc = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[10])))
	cb = Fn769(m, Od)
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
	Np = m.G20
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)))
	Nr = m.Env.PyErr_GivenExceptionMatches(m, rj, Nq)
	a = m.M
	if Nr == 0 {
		goto cW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iM:
	rk = Fn783(m, kA)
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
	Nu = m.G13
	if rv == Nu {
		goto iP
	}
	Nv = m.G11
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
	rW = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[19])))
	NI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rX = *(*int32)(unsafe.Add(a, uint32(NI)+76))
	if rX == 0 {
		goto iS
	}
	NJ = m.G26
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
	NR = Fn1035(m)
	a = m.M
	if NR != 0 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = r1
	r4 = m.G1
	if dE != 0 {
		goto iX
	}
	r5 = 29282
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = r4 + r5
	NS = m.G34
	NT = *(*int32)(unsafe.Add(a, uint32(NS)))
	NU = m.Env.PyErr_Format(m, NT, r4+55781, b+624)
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
	Ny = m.G34
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	NA = m.Env.PyErr_Format(m, Nz, Nx+107006, b+592)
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
	rD = 29282
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rC + rD
	NB = m.G34
	NC = *(*int32)(unsafe.Add(a, uint32(NB)))
	ND = m.Env.PyErr_Format(m, NC, rC+55781, b+608)
	a = m.M
	eu = P
	ev = kF
	ew = dD
	goto r
i3:
	rD = 107542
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
	NG = Fn1038(m, NF, 2)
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
	NL = m.G26
	NM = m.Env.PyObject_SetAttr(m, c, rW, NL)
	a = m.M
	rY = NM
	goto iT
iU:
	NN = Fn1026(m, c, dF)
	a = m.M
	if NN == -1 {
		r0 = 2516
		goto iV
	}
	NO = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn746(m, NO)
	a = m.M
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kJ
	NP = *(*int32)(unsafe.Add(a, uint32(b)+688))
	Fn746(m, NP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kJ
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn746(m, NQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kJ
	A = et
	an = dF
	goto cU
iX:
	r5 = 107542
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
	Fn1040(m, b9, N5, N6, N7)
	a = m.M
	A = kQ
	an = kR
	goto cU
hE:
	NX = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[20])))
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
	N1 = Fn804(m, dG, ez)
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
	Fn805(m, b9, dG, ex, ey)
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
	Z = Fn948(m, A, h8, h8)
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
	ss = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[20])))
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
	Oj = m.G32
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
	Ol = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = Ol
	fQ = Fn772(m, fP, sB, sA)
	a = m.M
	Fn746(m, kZ)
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
	Fn815(m, fQ, h7, h7)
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
	sH = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[8])))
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
	Op = m.G33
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
	sP = Fn963(m, Oz)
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
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[22])))
	eC = Fn769(m, OB)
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
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[23])))
	eD = Fn779(m, eC, OD, sS)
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
	OE = Fn1026(m, c, eD)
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
	OH = m.G16
	OI = *(*int32)(unsafe.Add(a, uint32(OH)))
	OJ = m.Env.PyErr_Format(m, OI, OG+71878, b+576)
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
	s3 = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[16])))
	ON = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(ON)+76))
	if s4 == 0 {
		goto jD
	}
	OO = m.G26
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
	OL = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[24])))
	k2 = m.T0[sZ].(func(*base.Module, int32, int32) int32)(m, A, OL)
	a = m.M
	if k2 != 0 {
		goto jC
	}
	goto jB
jD:
	OQ = m.G26
	OR = m.Env.PyObject_SetAttr(m, c, s3, OQ)
	a = m.M
	s5 = OR
	goto jE
iF:
	OS = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[25])))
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
	OV = m.G33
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
	tf = Fn963(m, O5)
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
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[22])))
	eF = Fn769(m, Ph)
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
	tk = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[20])))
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
	Pd = m.G32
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
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = Pf
	fW = Fn772(m, fV, ts, tt)
	a = m.M
	Fn746(m, k7)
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
	Fn815(m, fW, ib, ib)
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
	Pj = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[27])))
	eG = Fn779(m, eF, Pj, tA)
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
	Pk = Fn1026(m, c, eG)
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
	Pn = m.G16
	Po = *(*int32)(unsafe.Add(a, uint32(Pn)))
	Pp = m.Env.PyErr_Format(m, Po, Pm+71878, b+16)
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
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[24])))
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
	Ps = m.G26
	if ab == Ps {
		goto dm
	}
	Pt = m.G14
	if ab == Pt {
		goto dm
	}
	Pu = m.G5
	if ab != Pu {
		goto j5
	}
dm:
	Pv = m.G26
	tP = base.B2i32(ab == Pv)
j6:
	if tP == 0 {
		goto dn
	}
	ic = 0
	dH = Fn948(m, ab, ic, ic)
	a = m.M
	if dH == ic {
		uD = ic
		goto do
	}
	Pw = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[28])))
	eH = Fn769(m, Px)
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
	uG = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[16])))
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
	P1 = m.G26
	if bk == P1 {
		goto dq
	}
	P2 = m.G14
	if bk == P2 {
		goto dq
	}
	P3 = m.G5
	if bk != P3 {
		goto kc
	}
dq:
	P4 = m.G26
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
	P7 = m.G26
	if l == P7 {
		goto ds
	}
	P8 = m.G14
	if l == P8 {
		goto ds
	}
	P9 = m.G5
	if l != P9 {
		goto ke
	}
ds:
	Qa = m.G26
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
	ac = Fn948(m, l, ik, ik)
	a = m.M
	if ac == ik {
		jJ = Qd
		jK = lk
		jL = ik
		goto A
	}
	Qe = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[29])))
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
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[30])))
	cd = Fn769(m, Pz)
	a = m.M
	if cd == 0 {
		li = 0
		lj = tW
		goto a1
	}
	PA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	PB = m.G32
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
	R = Fn772(m, fX, t1, t2)
	a = m.M
	Fn746(m, lb)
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
	PC = m.G13
	if t5 == PC {
		goto kl
	}
	PD = m.G11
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
	PP = Fn1026(m, c, dK)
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
	PQ = Fn1035(m)
	a = m.M
	if PQ != 0 {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = uy
	uB = m.G1
	if dI != 0 {
		goto ks
	}
	uC = 29282
kt:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = uB + uC
	PR = m.G34
	PS = *(*int32)(unsafe.Add(a, uint32(PR)))
	PT = m.Env.PyErr_Format(m, PS, uB+55781, b+560)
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
	PG = m.G34
	PH = *(*int32)(unsafe.Add(a, uint32(PG)))
	PI = m.Env.PyErr_Format(m, PH, PF+107006, b+528)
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
	ue = 29282
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ud + ue
	PJ = m.G34
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	PL = m.Env.PyErr_Format(m, PK, ud+55781, b+544)
	a = m.M
	ig = uc
	ih = R
	ii = 0
	ij = le
	goto a2
kz:
	ue = 107542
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
	PO = Fn1038(m, PN, 2)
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
	uC = 107542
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
	Qh = m.G33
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
	uY = Fn963(m, Qr)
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
	Qv = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[31])))
	u1 = 2538
	Qw = m.G5
	cf = Fn769(m, Qv)
	a = m.M
	if cf == 0 {
		jJ = Qw
		jK = u1
		jL = 0
		goto A
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	Qy = m.G32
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
	ao = Fn772(m, f4, u7, u6)
	a = m.M
	Fn746(m, lp)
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
	QA = m.G13
	if vb == QA {
		goto kW
	}
	QB = m.G11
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
	vC = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[32])))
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
	Tz = Fn1035(m)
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
	QE = m.G34
	QF = *(*int32)(unsafe.Add(a, uint32(QE)))
	QG = m.Env.PyErr_Format(m, QF, QD+107006, b+480)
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
	vk = 29282
k9:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = vj + vk
	QJ = m.G34
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)))
	QL = m.Env.PyErr_Format(m, QK, vj+55781, b+496)
	a = m.M
	QM = m.G5
	mk = vi
	ml = lr
	mm = QM
	goto a3
k8:
	vk = 107542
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
	QQ = Fn1038(m, QP, 2)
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
	vE = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[17])))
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
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[18])))
	vH = Fn1042(m, dL, Q4)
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
	Q5 = m.G26
	if p == Q5 {
		goto dX
	}
	Q6 = m.G14
	if p == Q6 {
		goto dX
	}
	Q7 = m.G5
	if p != Q7 {
		goto lf
	}
dX:
	Q8 = m.G26
	wv = base.B2i32(p == Q8)
lg:
	if wv == 0 {
		goto dY
	}
	iw = 0
	ad = Fn948(m, p, iw, iw)
	a = m.M
	if ad == iw {
		wx = iw
		goto dZ
	}
	RH = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[15])))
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
	xB = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[11])))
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
	Tu = Fn1035(m)
	a = m.M
	if Tu != 0 {
		goto ll
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = zm
	zp = m.G1
	if dN != 0 {
		goto lm
	}
	zq = 29282
ln:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = zp + zq
	Tv = m.G34
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)))
	Tx = m.Env.PyErr_Format(m, Tw, zp+55781, b+464)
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
	Tb = m.G11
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
	Fn746(m, eM)
	a = m.M
	Tg = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[33])))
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
	xz = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[11])))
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
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[34])))
	cj = Fn769(m, RW)
	a = m.M
	if cj == 0 {
		goto dV
	}
	RX = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	RY = m.G32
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
	S = Fn772(m, gj, wO, wN)
	a = m.M
	Fn746(m, lN)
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
	RZ = m.G13
	if wR == RZ {
		goto lC
	}
	R0 = m.G11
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
	Sc = m.G26
	if aO == Sc {
		goto eh
	}
	Sd = m.G14
	if aO == Sd {
		goto eh
	}
	Se = m.G5
	if aO != Se {
		goto lF
	}
eh:
	Sf = m.G26
	xj = base.B2i32(aO == Sf)
lG:
	if xj == 0 {
		br = aO
		bs = bF
		goto U
	}
	iA = 0
	ae = Fn948(m, aO, iA, iA)
	a = m.M
	if ae == iA {
		xl = iA
		goto ei
	}
	Sg = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[15])))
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
	Fn1044(m, ga, b+684, b+688, b+692)
	a = m.M
	gb = 0
	Q9 = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[35])))
	ch = Fn769(m, Ra)
	a = m.M
	if ch == gb {
		ir = gb
		is = gb
		it = gb
		iu = gb
		goto a9
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	Rc = m.G32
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
	ap = Fn772(m, gc, vQ, vR)
	a = m.M
	Fn746(m, lx)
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
	Fn746(m, is)
	a = m.M
	Fn746(m, iu)
	a = m.M
	Fn746(m, ir)
	a = m.M
	Fn746(m, it)
	a = m.M
	lJ = 0
	Fn746(m, lJ)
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
	Fn1040(m, ga, RE, RF, RG)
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
	Rd = m.G13
	if vV == Rd {
		goto lO
	}
	Re = m.G11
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
	Rq = m.G26
	if ba == Rq {
		goto es
	}
	Rr = m.G14
	if ba == Rr {
		goto es
	}
	Rs = m.G5
	if ba != Rs {
		goto lR
	}
es:
	Rt = m.G26
	wm = base.B2i32(ba == Rt)
lS:
	Ru = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Fn746(m, Ru)
	a = m.M
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = lE
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+688))
	Fn746(m, Rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lE
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+692))
	Fn746(m, Rw)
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
	RA = Fn1035(m)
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
	Rh = m.G34
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)))
	Rj = m.Env.PyErr_Format(m, Ri, Rg+107006, b+384)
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
	v3 = 29282
lZ:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = v2 + v3
	Rk = m.G34
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)))
	Rm = m.Env.PyErr_Format(m, Rl, v2+55781, b+400)
	a = m.M
	iq = lA
	goto X
lY:
	v3 = 107542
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
	Rp = Fn1038(m, Ro, 2)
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
	Fn1040(m, ga, Rx, Ry, Rz)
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
	wr = 29282
l2:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = wq + wr
	RB = m.G34
	RC = *(*int32)(unsafe.Add(a, uint32(RB)))
	RD = m.Env.PyErr_Format(m, RC, wq+55781, b+416)
	a = m.M
	lG = lF
	lH = 0
	lI = ci
	goto el
l1:
	wr = 107542
	goto l2
lI:
	RJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	RK = m.G33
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
	wF = Fn963(m, RU)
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
	R3 = m.G34
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)))
	R5 = m.Env.PyErr_Format(m, R4, R2+107006, b+432)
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
	w0 = 29282
mq:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = wZ + w0
	R6 = m.G34
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)))
	R8 = m.Env.PyErr_Format(m, R7, wZ+55781, b+448)
	a = m.M
	iF = wY
	iG = S
	iH = lP
	goto a4
mp:
	w0 = 107542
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
	Sb = Fn1038(m, Sa, 2)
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
	Sj = m.G33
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
	xt = Fn963(m, St)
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
	SE = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[10])))
	cl = Fn769(m, SE)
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
	SO = Fn1026(m, c, o)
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
	xE = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[12])))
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
	SK = m.G32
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
	SM = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = SM
	eK = Fn772(m, gr, xN, xM)
	a = m.M
	Fn746(m, lX)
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
	SN = Fn1026(m, ck, eK)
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
	SP = m.G11
	if xX == SP {
		goto mS
	}
	SQ = m.G13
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
	SV = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[10])))
	x2 = 2568
	l3 = 0
	SW = m.G5
	cm = Fn769(m, SV)
	a = m.M
	if cm == l3 {
		yl = l3
		ym = SW
		goto eF
	}
	SX = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[12])))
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
	S3 = m.G32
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
	S5 = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = S5
	eL = Fn772(m, gs, yd, yc)
	a = m.M
	Fn746(m, l6)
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
	S7 = Fn1026(m, bH, eL)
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
	To = m.G16
	Tp = *(*int32)(unsafe.Add(a, uint32(To)))
	Tq = m.Env.PyErr_Format(m, Tp, Tn+10760, b+368)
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
	Td = m.G15
	Te = *(*int32)(unsafe.Add(a, uint32(Td)))
	Tf = Fn804(m, yy, Te)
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
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[38])))
	yF = Fn962(m, dP, Tl)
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
	Ts = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[39])))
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
	zq = 107542
	goto ln
k2:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = zs
	zw = m.G1
	if cg != 0 {
		goto nb
	}
	zx = 29282
nc:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = zw + zx
	TA = m.G34
	TB = *(*int32)(unsafe.Add(a, uint32(TA)))
	TC = m.Env.PyErr_Format(m, TB, zw+55781, b+512)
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
	zx = 107542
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
	T1 = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[5])))
	cn = Fn769(m, T1)
	a = m.M
	if cn == 0 {
		goto bX
	}
	T2 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	T3 = m.G32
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
	ar = Fn772(m, gw, Aj, Ai)
	a = m.M
	Fn746(m, mt)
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
	T4 = m.G13
	if Am == T4 {
		goto nf
	}
	T5 = m.G11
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
	TL = m.G33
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
	z7 = Fn963(m, TV)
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
	T8 = m.G34
	T9 = *(*int32)(unsafe.Add(a, uint32(T8)))
	Ua = m.Env.PyErr_Format(m, T9, T7+107006, b+320)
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
	Av = 29282
nG:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = Au + Av
	Ub = m.G34
	Uc = *(*int32)(unsafe.Add(a, uint32(Ub)))
	Ud = m.Env.PyErr_Format(m, Uc, Au+55781, b+336)
	a = m.M
	n1 = At
	n2 = mv
	goto aH
nF:
	Av = 107542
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
	Ug = Fn1038(m, Uf, 2)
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
	U7 = m.G26
	if e == U7 {
		goto eX
	}
	U8 = m.G14
	if e == U8 {
		goto eX
	}
	U9 = m.G5
	if e != U9 {
		goto nH
	}
eX:
	Va = m.G26
	BK = base.B2i32(e == Va)
nI:
	if BK != 0 {
		goto hl
	}
	Vb = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[11])))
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
	Uw = m.G14
	Ux = m.G26
	A7 = base.B2i32(e == Ux) | (base.B2i32(e == Uw) | base.B2i32(e == Uv))
	if A7 != 1 {
		goto nM
	}
	Uy = m.G26
	Ba = base.B2i32(e == Uy)
nN:
	if Ba == 0 {
		goto nO
	}
	iO = 0
	ah = Fn948(m, e, iO, iO)
	a = m.M
	if ah == iO {
		Bc = iO
		goto eY
	}
	Uz = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[15])))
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
	UN = Fn1026(m, g, f)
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
	Bp = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[11])))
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
	UC = m.G33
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
	Bk = Fn963(m, UM)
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
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[40])))
	if UQ == 0 {
		goto b1
	}
	if A7 != 0 {
		UR = m.G26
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
	UX = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[10])))
	co = Fn769(m, UX)
	a = m.M
	if co == mA {
		hi = iQ
		hj = bt
		hk = mA
		hl = y
		goto p
	}
	UY = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[12])))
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
	U3 = m.G32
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
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = U5
	eS = Fn772(m, gD, BA, Bz)
	a = m.M
	Fn746(m, mD)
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
	U6 = Fn1026(m, bt, eS)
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
	Vg = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[10])))
	cp = Fn769(m, Vg)
	a = m.M
	if cp == 0 {
		goto b5
	}
	Vh = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[12])))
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
	Vq = Fn1026(m, g, f)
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
	Vu = m.G11
	if Ck == Vu {
		goto oo
	}
	Vv = m.G13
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
	Vy = m.G11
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
	Fn746(m, gF)
	a = m.M
	VG = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[33])))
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
	CI = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = Cx + 14832
	VD = m.G43
	VE = *(*int32)(unsafe.Add(a, uint32(VD)))
	VF = m.Env.PyErr_Format(m, VE, Cx+10711, b+304)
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
	VA = m.G15
	VB = *(*int32)(unsafe.Add(a, uint32(VA)))
	VC = Fn804(m, Cu, VB)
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
	VL = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[42])))
	CD = Fn962(m, dZ, VL)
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
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[43])))
	iU = Fn1143(m, d0, VR)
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
	VS = Fn1026(m, g, at)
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
	CP = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[44])))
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
	CR = *(*int32)(unsafe.Add(a, uint32(VX)+uint32(_consts[45])))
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
	CX = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[15])))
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
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[10])))
	cs = Fn769(m, Wg)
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
	V4 = m.G33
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
	C5 = Fn963(m, We)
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
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[22])))
	eU = Fn769(m, Wx)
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
	C9 = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[20])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[46])))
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
	Wn = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[14])))
	ct = m.Env.PyObject_VectorcallMethod(m, Wn, b+696, int32(-2147483646), Df)
	a = m.M
	Fn746(m, iW)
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
	Wo = m.G33
	if Dg == Wo {
		goto o5
	}
	Wp = m.G5
	if ct != Wp {
		Dh = m.G1
		Wq = *(*int32)(unsafe.Add(a, uint32(Dg)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = Dh + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+292)) = Wq
		Wr = m.G16
		Ws = *(*int32)(unsafe.Add(a, uint32(Wr)))
		Wt = m.Env.PyErr_Format(m, Ws, Dh+29047, b+288)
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
	Wv = m.G32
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
	gJ = Fn772(m, gI, Dm, Dn)
	a = m.M
	Fn746(m, mQ)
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
	Fn815(m, gJ, iX, iX)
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
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[47])))
	eV = Fn779(m, eU, Wz, Du)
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
	WA = Fn1026(m, g, eV)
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
	WD = m.G16
	WE = *(*int32)(unsafe.Add(a, uint32(WD)))
	WF = m.Env.PyErr_Format(m, WE, WC+71878, b+144)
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
	WH = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[24])))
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
	WI = m.G26
	if N == WI {
		goto fp
	}
	WJ = m.G14
	if N == WJ {
		goto fp
	}
	WK = m.G5
	if N != WK {
		goto pd
	}
fp:
	WL = m.G26
	DG = base.B2i32(N == WL)
pe:
	if DG == 0 {
		bg = N
		au = f
		goto bd
	}
	mS = 0
	aj = Fn948(m, N, mS, mS)
	a = m.M
	if aj == mS {
		goto fq
	}
	WM = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[15])))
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
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[34])))
	cu = Fn769(m, W1)
	a = m.M
	if cu == 0 {
		nL = N
		nM = f
		nN = k
		nO = DS
		goto aL
	}
	W2 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	W3 = m.G32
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
	T = Fn772(m, gM, DY, DX)
	a = m.M
	Fn746(m, mW)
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
	W4 = m.G13
	if D1 == W4 {
		goto pi
	}
	W5 = m.G11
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
	Xh = Fn1026(m, g, aP)
	a = m.M
	if Xh != -1 {
		goto pl
	}
	nK = 2607
	goto aM
pm:
	Fa = 0
	X1 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[47])))
	eX = Fn779(m, eW, X2, Fa)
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
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[10])))
	cw = Fn769(m, XL)
	a = m.M
	if cw != 0 {
		goto po
	}
	hg = 0
	hh = 2610
	goto q
bd:
	XI = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[22])))
	eW = Fn769(m, XJ)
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
	WP = m.G33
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
	DP = Fn963(m, WZ)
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
	W8 = m.G34
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)))
	Xa = m.Env.PyErr_Format(m, W9, W7+107006, b+240)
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
	Ea = 29282
pN:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = D9 + Ea
	Xb = m.G34
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)))
	Xd = m.Env.PyErr_Format(m, Xc, D9+55781, b+256)
	a = m.M
	e1 = N
	e2 = f
	e3 = D8
	e4 = T
	e5 = mY
	goto l
pM:
	Ea = 107542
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
	Xg = Fn1038(m, Xf, 2)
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
	Et = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[44])))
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
	Ev = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[48])))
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
	Xq = m.G26
	if U == Xq {
		goto fE
	}
	Xr = m.G14
	if U == Xr {
		goto fE
	}
	Xs = m.G5
	if U != Xs {
		goto pU
	}
fE:
	Xt = m.G26
	EC = base.B2i32(U == Xt)
pV:
	if EC == 0 {
		goto fz
	}
	m2 = 0
	ak = Fn948(m, U, m2, m2)
	a = m.M
	if ak == m2 {
		goto fF
	}
	Xu = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[15])))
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
	Xx = m.G33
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
	EL = Fn963(m, XH)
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
	EO = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[20])))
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
	i2 = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[49])))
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
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[14])))
	cx = m.Env.PyObject_VectorcallMethod(m, XS, b+696, int32(-2147483646), EU)
	a = m.M
	Fn746(m, i2)
	a = m.M
	if cx == 0 {
		EV = 0
		IA = EV
		IB = EV
		goto ce
	}
	EW = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	XT = m.G33
	if EW == XT {
		goto qh
	}
	XU = m.G5
	if cx != XU {
		EX = m.G1
		XV = *(*int32)(unsafe.Add(a, uint32(EW)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = EX + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = XV
		XW = m.G16
		XX = *(*int32)(unsafe.Add(a, uint32(XW)))
		XY = m.Env.PyErr_Format(m, XX, EX+29047, b+224)
		a = m.M
		IA = cx
		IB = 0
		goto ce
	}
qh:
	XZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	X0 = m.G32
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
	gU = Fn772(m, gT, E3, E2)
	a = m.M
	Fn746(m, m6)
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
	Fn815(m, gU, gV, gV)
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
	X3 = Fn1026(m, g, eX)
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
	X6 = m.G16
	X7 = *(*int32)(unsafe.Add(a, uint32(X6)))
	X8 = m.Env.PyErr_Format(m, X7, X5+71878, b+160)
	a = m.M
	nL = bg
	nM = au
	nN = k
	nO = 2613
	goto aL
qo:
	Fi = 0
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[24])))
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
	Zj = Fn1026(m, J, bM)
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
	YS = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[22])))
	eZ = Fn769(m, YS)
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
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[50])))
	eY = Fn769(m, Yl)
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
	Yn = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[51])))
	cz = Fn769(m, Yn)
	a = m.M
	if cz == 0 {
		jh = FF
		goto H
	}
	Yo = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	Yp = m.G32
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
	V = Fn772(m, gX, FL, FK)
	a = m.M
	Fn746(m, ne)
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
	Yq = m.G13
	if FO == Yq {
		goto qz
	}
	Yr = m.G11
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
	al = Fn948(m, n, Gg, Gg)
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
	Yu = m.G34
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)))
	Yw = m.Env.PyErr_Format(m, Yv, Yt+107006, b+32)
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
	FX = 29282
qM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FW + FX
	Yx = m.G34
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)))
	Yz = m.Env.PyErr_Format(m, Yy, FW+55781, b+48)
	a = m.M
	jp = V
	jq = FV
	jr = ng
	goto E
qL:
	FX = 107542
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
	YC = Fn1038(m, YB, 2)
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
	Gh = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[29])))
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
	YG = m.G33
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
	Gp = Fn963(m, YQ)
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
	Y3 = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[52])))
	cB = Fn769(m, Y3)
	a = m.M
	if cB == 0 {
		jh = GF
		goto H
	}
	Y4 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	Y5 = m.G32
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
	av = Fn772(m, g4, GL, GK)
	a = m.M
	Fn746(m, no)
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
	Y6 = m.G13
	if GO == Y6 {
		goto q4
	}
	Y7 = m.G11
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
	YU = *(*int32)(unsafe.Add(a, uint32(YT)+uint32(_consts[53])))
	e0 = Fn779(m, eZ, YU, Gv)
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
	YX = m.G16
	YY = *(*int32)(unsafe.Add(a, uint32(YX)))
	YZ = m.Env.PyErr_Format(m, YY, YW+71878, b+128)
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
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[24])))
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
	Za = m.G34
	Zb = *(*int32)(unsafe.Add(a, uint32(Za)))
	Zc = m.Env.PyErr_Format(m, Zb, Y9+107006, b+80)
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
	GX = 29282
ri:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = GW + GX
	Zd = m.G34
	Ze = *(*int32)(unsafe.Add(a, uint32(Zd)))
	Zf = m.Env.PyErr_Format(m, Ze, GW+55781, b+96)
	a = m.M
	nI = GV
	nJ = nq
	goto aN
rh:
	GX = 107542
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
	Zi = Fn1038(m, Zh, 2)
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
	Zo = m.G32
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
	aw = Fn772(m, g9, Hn, Ho)
	a = m.M
	Fn746(m, ny)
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
	Zq = m.G13
	if Hr == Zq {
		goto ro
	}
	Zr = m.G11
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
	Zu = m.G34
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)))
	Zw = m.Env.PyErr_Format(m, Zv, Zt+107006, b+176)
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
	HA = 29282
ry:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Hz + HA
	Zz = m.G34
	ZA = *(*int32)(unsafe.Add(a, uint32(Zz)))
	ZB = m.Env.PyErr_Format(m, ZA, Hz+55781, b+192)
	a = m.M
	ZC = m.G5
	nE = Hy
	nF = nA
	nG = ZC
	goto aO
rx:
	HA = 107542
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
	ZG = Fn1038(m, ZF, 2)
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
	ZK = *(*int32)(unsafe.Add(a, uint32(ZJ)+uint32(_consts[40])))
	if ZK == 0 {
		goto gl
	}
	ZL = m.G26
	if ax == ZL {
		goto gm
	}
	ZM = m.G14
	if ax == ZM {
		goto gm
	}
	ZN = m.G5
	if ax != ZN {
		goto rB
	}
gm:
	ZO = m.G26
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
	ZP = m.G12
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)))
	Fn815(m, ZQ, he, 0)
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
	Il = 29282
rH:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Ik + Il
	ZT = m.G34
	ZU = *(*int32)(unsafe.Add(a, uint32(ZT)))
	ZV = m.Env.PyErr_Format(m, ZU, Ik+55781, b+208)
	a = m.M
	ZW = m.G5
	Im = ZW
	goto ha
rG:
	Il = 107542
	goto rH
g7:
	Is = 107542
	goto g8
g5:
	Iz = 107542
	goto g6
g3:
	IN = 107542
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
	JB = 107542
	goto gZ
gO:
	Kq = 107542
	goto gP
}
func Fn8854(m *base.Module, l0 int32) int32 {
	a := m.M
	var d5, rU, b, rV, gu, rW, rX, rY, gv, gw, d6, eL, gx, gy, gz, gA int32
	var gB, gC, eM, rZ, r0, r1, r2, eN, gD, eO, gE, r3, gF, eP, r4, gG int32
	var r5, gH, gI, gJ, gK, gL, gM, gN, eQ, H, cE, gO, gP, eR, r6, r7 int32
	var bz, d7, aM, r8, r9, gQ, gR, sa, gS, gT, eS, cF, sb, sc, eT, d8 int32
	var eU, eV, d9, ea, eW, eX, eb, eY, sd, gU, gV, ec, se, ed, gW, gX int32
	var sf, gY, gZ, eZ, ee, g0, sg, g1, g2, e0, e1, g3, g4, g5, g6, g7 int32
	var e2, g8, sh, si, sj, g9, cG, sk, ha, e3, sl, hb, sm, hc, sn, so int32
	var hd, cH, he, hf, hg, hh, sp, sq, hi, sr, ss, e4, st, hj, su, sv int32
	var sw, e5, sx, sy, sz, sA, e6, sB, sC, hk, sD, sE, sF, sG, sH, sI int32
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, I int32
	var sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, cI, bA, e7 int32
	var hl, tb, tc, td, hm, hn, ho, te, tf, aj, hp, tg, hq, bB, hr, th int32
	var ti, tj, hs, ht, hu, hv, hw, tk, tl, ak, hx, tm, hy, bC, hz, tn int32
	var to, tp, hA, hB, hC, hD, hE, tq, tr, al, hF, ts, hG, bD, hH, tt int32
	var tu, tv, hI, hJ, hK, hL, hM, tw, tx, am, hN, ty, hO, bE, hP, tz int32
	var tA, tB, hQ, hR, hS, hT, cJ, tC, tD, tE, tF, A, cK, hU, hV, hW int32
	var hX, V, hY, bF, hZ, tG, tH, tI, h0, h1, bG, h2, tJ, tK, tL, h3 int32
	var h4, bH, h5, tM, tN, tO, h6, h7, bI, h8, tP, tQ, tR, h9, ia, bJ int32
	var ib, tS, tT, tU, ic, id, ie, ig, ih, tV, tW, an, ii, tX, ij, bK int32
	var ik, tY, tZ, t0, il, im, in, io, e8, t1, t2, t3, t4, e9, t5, t6 int32
	var t7, t8, cL, cM, t9, ua, ub, uc, J, ud, ue, uf, ip, iq, ir, ug int32
	var uh, is, ui, uj, uk, it, ul, um, iu, iv, un, uo, up, iw, ix, cN int32
	var cO, uq, ur, us, ut, K, uu, uv, uw, iy, iz, iA, ux, uy, iB, uz int32
	var uA, uB, iC, uC, uD, iD, iE, uE, uF, uG, iF, iG, fa, cP, uH, uI int32
	var uJ, uK, aN, uL, iH, uM, uN, uO, iI, iJ, fb, cQ, uP, uQ, uR, uS int32
	var aO, uT, iK, uU, uV, uW, iL, iM, fc, cR, uX, uY, uZ, u0, aP, u1 int32
	var iN, u2, u3, u4, iO, iP, fd, cS, u5, u6, u7, u8, aQ, u9, iQ, va int32
	var vb, vc, iR, iS, fe, cT, vd, ve, vf, vg, aR, vh, iT, vi, vj, vk int32
	var iU, iV, ff, cU, vl, vm, vn, vo, aS, vp, iW, vq, vr, vs, iX, iY int32
	var fg, cV, vt, vu, vv, vw, aT, vx, iZ, vy, vz, vA, i0, i1, fh, cW int32
	var vB, vC, vD, vE, aU, vF, i2, vG, vH, vI, i3, i4, fi, cX, vJ, vK int32
	var vL, vM, aV, vN, i5, vO, vP, vQ, i6, i7, fj, cY, vR, vS, vT, vU int32
	var aW, vV, i8, vW, vX, vY, i9, ja, fk, cZ, vZ, v0, v1, v2, aX, v3 int32
	var jb, v4, v5, v6, jc, jd, fl, c0, v7, v8, v9, wa, aY, wb, je, wc int32
	var wd, we, jf, jg, t, aZ, c1, wf, wg, bL, wh, wi, W, jh, ji, wj int32
	var wk, bM, wl, wm, ao, jj, jk, jl, wn, wo, bN, wp, wq, bO, jm, jn int32
	var bP, jo, jp, jq, jr, js, jt, ju, wr, ws, wt, jv, jw, ef, wu, wv int32
	var bQ, ww, wx, X, jx, jy, jz, wy, wz, bR, wA, wB, ap, jA, jB, jC int32
	var wC, wD, bS, wE, wF, bT, jD, jE, bU, jF, jG, jH, jI, jJ, jK, jL int32
	var wG, wH, wI, jM, jN, c2, wJ, wK, bV, wL, wM, Y, jO, jP, wN, wO int32
	var bW, wP, wQ, aq, jQ, jR, jS, wR, wS, bX, wT, wU, bY, jT, jU, bZ int32
	var jV, jW, jX, jY, jZ, j0, j1, wV, wW, wX, j2, j3, c3, wY, wZ, b0 int32
	var w0, w1, Z, j4, j5, w2, w3, b1, w4, w5, ar, j6, j7, j8, w6, w7 int32
	var b2, w8, w9, b3, j9, ka, b4, kb, kc, kd, ke, kf, kg, kh, xa, xb int32
	var xc, ki, kj, xd, b5, kk, kl, km, kn, xe, xf, xg, ko, kp, fm, c4 int32
	var xh, xi, xj, xk, a0, xl, kq, xm, xn, xo, kr, ks, fn, c5, xp, xq int32
	var xr, xs, a1, xt, kt, xu, xv, xw, ku, kv, b6, kw, xx, fo, xy, b7 int32
	var xz, kx, b8, xA, xB, xC, fp, xD, xE, xF, eg, ky, kz, kA, xG, xH int32
	var xI, kB, kC, kD, kE, xJ, fq, xK, xL, kF, xM, xN, c6, xO, xP, b9 int32
	var kG, kH, kI, kJ, xQ, xR, xS, kK, kL, eh, c7, xT, xU, xV, xW, R int32
	var xX, xY, xZ, kM, kN, fr, x0, x1, kO, x2, x3, kP, kQ, x4, x5, x6 int32
	var kR, kS, ei, x7, kT, x8, x9, o, ya, yb, yc, kU, yd, ye, yf, yg int32
	var kV, kW, yh, yi, kX, kY, kZ, yj, yk, k0, k1, fs, ej, c8, yl, ym int32
	var yn, yo, a2, yp, a3, k2, k3, yq, yr, ys, k4, yt, yu, k5, k6, k7 int32
	var k8, k9, ft, c9, yv, yw, yx, yy, a4, yz, la, yA, yB, yC, lb, lc int32
	var ld, ek, da, yD, yE, yF, yG, as, yH, yI, yJ, yK, le, yL, yM, lf int32
	var lg, lh, li, lj, el, db, yN, yO, yP, yQ, at, yR, yS, yT, yU, lk int32
	var yV, yW, ll, lm, ln, lo, lp, yX, yY, lq, yZ, a5, y0, lr, ls, y1 int32
	var y2, y3, lt, lu, lv, lw, lx, y4, y5, dc, ca, ly, lz, lA, lB, y6 int32
	var y7, y8, lC, lD, fu, dd, y9, za, zb, zc, a6, zd, lE, ze, zf, zg int32
	var lF, lG, fv, de, zh, zi, zj, zk, a7, zl, lH, zm, zn, zo, lI, lJ int32
	var fw, df, zp, zq, zr, zs, a8, zt, lK, zu, zv, zw, lL, lM, em, zx int32
	var lN, zy, zz, h, zA, zB, lO, lP, lQ, zC, zD, lR, fx, lS, zE, zF int32
	var cb, lT, zG, zH, zI, lU, lV, dg, en, zJ, zK, dh, cc, lW, lX, zL int32
	var zM, di, a9, lY, lZ, l1, l2, zN, zO, zP, l3, zQ, zR, l4, l5, l6 int32
	var l7, l8, eo, dj, zS, zT, zU, zV, au, zW, zX, zY, zZ, l9, z0, z1 int32
	var ma, mb, mc, md, me, ep, dk, z2, z3, z4, z5, aa, z6, z7, fy, mf int32
	var z8, z9, Aa, mg, Ab, Ac, mh, mi, mj, mk, ml, eq, dl, Ad, Ae, Af int32
	var Ag, av, Ah, Ai, Aj, Ak, mm, Al, Am, mn, mo, mp, mq, mr, er, dm int32
	var An, Ao, Ap, Aq, aw, Ar, As, At, Au, ms, Av, Aw, mt, mu, mv, mw int32
	var fz, fA, Ax, Ay, cd, ba, mx, my, Az, AA, AB, mz, AC, AD, mA, mB int32
	var mC, mD, mE, AE, AF, mF, AG, bb, AH, mG, mH, AI, AJ, AK, mI, mJ int32
	var mK, mL, ce, es, AL, AM, AN, fB, AO, ax, fC, mM, mN, mO, cf, AP int32
	var AQ, AR, mP, mQ, cg, AS, AT, AU, mR, mS, ch, AV, AW, AX, mT, mU int32
	var mV, mW, AY, fD, AZ, A0, A1, A2, A3, ci, A4, A5, A6, et, mX, mY int32
	var mZ, A7, A8, A9, m0, eu, Ba, m1, Bb, Bc, n, m2, Bd, Be, cj, m3 int32
	var Bf, Bg, Bh, m4, m5, m6, Bi, Bj, bc, Bk, Bl, Bm, m7, Bn, Bo, m8 int32
	var m9, na, nb, nc, ev, dn, Bp, Bq, Br, Bs, ay, Bt, Bu, Bv, Bw, nd int32
	var Bx, By, ne, nf, ng, nh, ni, ew, do, Bz, BA, BB, BC, ab, BD, BE int32
	var fE, nj, BF, BG, BH, nk, BI, BJ, nl, nm, nn, no, fF, ex, dp, BK int32
	var BL, BM, BN, ck, BO, np, BP, BQ, bd, nq, nr, BR, BS, BT, ns, BU int32
	var BV, nt, nu, nv, nw, fG, fH, BW, BX, cl, be, nx, ny, BY, BZ, B0 int32
	var nz, B1, B2, nA, nB, nC, nD, nE, B3, B4, nF, B5, bf, B6, nG, nH int32
	var B7, B8, B9, nI, nJ, nK, nL, fI, dq, Ca, Cb, Cc, Cd, bg, Ce, nM int32
	var Cf, Cg, Ch, nN, nO, fJ, dr, Ci, Cj, Ck, Cl, bh, Cm, nP, Cn, Co int32
	var Cp, nQ, nR, Cq, Cr, cm, nS, Cs, Ct, cn, nT, nU, nV, nW, Cu, Cv int32
	var Cw, nX, nY, ey, ds, Cx, Cy, Cz, CA, B, CB, CC, CD, nZ, CE, CF int32
	var co, n0, n1, n2, n3, CG, n4, cp, n5, n6, CH, CI, n7, CJ, CK, fK int32
	var CL, n8, CM, CN, CO, n9, CP, CQ, CR, CS, oa, CT, CU, ob, oc, CV int32
	var CW, CX, od, oe, dt, of, CY, CZ, C0, C1, az, C2, C3, fL, og, oh int32
	var oi, C4, C5, C6, oj, ok, fM, du, C7, C8, C9, Da, bi, Db, ol, Dc int32
	var Dd, De, om, on, cq, oo, Df, fN, Dg, cr, Dh, op, cs, Di, Dj, Dk int32
	var fO, Dl, Dm, Dn, ez, oq, or, os, Do, Dp, Dq, ot, ou, ov, ow, Dr int32
	var fP, Ds, Dt, fQ, dv, Du, Dv, Dw, Dx, bj, Dy, ox, Dz, DA, DB, oy int32
	var oz, fR, dw, DC, DD, DE, DF, bk, DG, oA, DH, DI, DJ, oB, oC, dx int32
	var oD, DK, DL, DM, DN, aA, DO, DP, fS, oE, oF, oG, DQ, DR, DS, oH int32
	var oI, fT, dy, DT, DU, DV, DW, bl, DX, oJ, DY, DZ, D0, oK, oL, fU int32
	var dz, D1, D2, D3, D4, bm, D5, oM, D6, D7, D8, oN, oO, fV, dA, D9 int32
	var Ea, Eb, Ec, bn, Ed, oP, Ee, Ef, Eg, oQ, oR, oS, eA, Eh, oT, Ei int32
	var Ej, p, dB, oU, Ek, El, Em, En, aB, Eo, Ep, Eq, Er, oV, Es, Et int32
	var oW, oX, oY, oZ, fW, dC, Eu, Ev, Ew, Ex, ac, Ey, Ez, fX, o0, EA int32
	var EB, EC, o1, ED, EE, o2, o3, o4, o5, fY, dD, EF, EG, EH, EI, ad int32
	var EJ, EK, fZ, o6, EL, EM, EN, o7, EO, EP, o8, o9, pa, pb, pc, eB int32
	var dE, EQ, ER, ES, ET, ct, EU, pd, EV, EW, bo, pe, pf, EX, EY, EZ int32
	var pg, E0, E1, ph, pi, pj, pk, f0, dF, E2, E3, E4, E5, aC, E6, E7 int32
	var E8, E9, pl, Fa, Fb, pm, pn, po, pp, pq, Fc, Fd, Fe, bp, Ff, pr int32
	var ps, Fg, Fh, Fi, pt, pu, pv, pw, f1, f2, Fj, px, Fk, l, dG, py int32
	var Fl, Fm, Fn, Fo, aD, Fp, Fq, Fr, Fs, pz, Ft, Fu, pA, pB, pC, pD int32
	var f3, dH, Fv, Fw, Fx, Fy, aE, Fz, FA, FB, FC, pE, FD, FE, pF, pG int32
	var pH, pI, f4, dI, FF, FG, FH, FI, aF, FJ, FK, FL, FM, pJ, FN, FO int32
	var pK, pL, pM, pN, f5, dJ, FP, FQ, FR, FS, aG, FT, FU, FV, FW, pO int32
	var FX, FY, pP, pQ, pR, pS, pT, eC, dK, FZ, F0, F1, F2, cu, F3, pU int32
	var F4, F5, bq, pV, pW, F6, F7, F8, pX, F9, Ga, pY, pZ, p0, p1, p2 int32
	var eD, dL, Gb, Gc, Gd, Ge, cv, Gf, p3, Gg, Gh, br, p4, p5, Gi, Gj int32
	var Gk, p6, Gl, Gm, p7, p8, p9, qa, qb, Gn, Go, Gp, bs, Gq, qc, qd int32
	var Gr, Gs, Gt, qe, qf, qg, qh, Gu, Gv, cw, qi, qj, Gw, Gx, Gy, qk int32
	var ql, f6, f7, Gz, qm, GA, q, dM, qn, GB, GC, GD, GE, aH, GF, GG int32
	var GH, GI, qo, GJ, GK, qp, qq, qr, qs, f8, dN, GL, GM, GN, GO, aI int32
	var GP, GQ, GR, GS, qt, GT, GU, qu, qv, qw, qx, f9, dO, GV, GW, GX int32
	var GY, ae, GZ, G4, ga, qy, Ha, Hb, Hc, qz, Hd, He, qA, qB, qC, qD int32
	var Hf, Hg, cx, bt, qE, qF, qG, Hh, Hi, Hj, qH, Hk, Hl, qI, qJ, qK int32
	var qL, qM, Hm, Hn, Ho, bu, Hp, qN, qO, Hq, Hr, Hs, qP, qQ, qR, qS int32
	var gb, dP, Ht, Hu, Hv, Hw, bv, Hx, qT, Hy, Hz, HA, qU, qV, HB, HC int32
	var cy, HD, HE, dQ, gc, cz, qW, qX, qY, qZ, q0, q1, HF, HG, HH, q2 int32
	var q3, q4, q5, gd, HI, q6, HJ, HK, q7, ge, cA, q8, HL, HM, cB, HN int32
	var q9, cC, HO, HP, HQ, gf, HR, HS, HT, eE, ra, rb, rc, HU, HV, HW int32
	var rd, re, rf, rg, HX, gg, HY, HZ, cD, rh, ri, H0, H1, H2, rj, rk int32
	var H3, H4, H5, H6, H7, H8, H9, Ia, Ib, c, rl, rm, rn, ro, rp, rq int32
	var rr, rs, af, ag, ah, ai, rt, L, N, O, gh, gi, gj, ru, aJ, aK int32
	var aL, rv, P, Q, rw, S, T, U, d, e, f, g, rx, eF, dR, eG int32
	var eH, eI, eJ, ry, rz, dS, dT, dU, dV, dW, rA, rB, dX, dY, dZ, d0 int32
	var d1, C, D, E, z, F, G, rC, rD, gk, gl, gm, gn, gp, u, v int32
	var w, x, y, rE, rF, d2, bw, d3, d4, rG, rH, i, j, k, rI, rJ int32
	var bx, by, rK, rL, rM, Ic, Id, Ie, gq, gr, rN, rO, r, s, If, rP int32
	var Ig, Ih, gs, rQ, eK, Ii, rR, rS, Ij, Ik, Il, Im, In, Io, rT, gt int32
	var Ip, Iq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r3, ud, uu, uL, uT, u1, u9, vh, vp, vx, vF, vN, vV, v3, wb, xl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xt, xX, yp, yz, yH, yR, y0, zd, zl, zt, zW, z6, Ah, Ar, AH, Bt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BD, BO, B6, Ce, Cm, CB, C2, Db, Dy, DG, DO, DX, D5, Ed, Eo, Ey
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EJ, EU, E6, Ff, Fp, Fz, FJ, FT, F3, Gf, Gq, GF, GP, GZ, Hp, Hx
	d5 = 0
	rU = m.G0
	b = rU - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	rV = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[54])))
	if gu == d5 {
		goto cu
	}
	if gu == l0 {
		gt = d5
		goto x
	}
	rW = m.G1
	rX = m.G6
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	m.Env.PyErr_SetString(m, rY, rW+102579)
	a = m.M
	gt = -1
x:
	m.G0 = b + 272
	return gt
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gv {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gv + 1
cv:
	gw = m.G1
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[54]))) = l0
	d6 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[55]))) = d6
	eL = 0
	if d6 != 0 {
		goto cw
	}
	r = eL
	s = 1
d:
	If = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[54])))
	if rP == 0 {
		goto cx
	}
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[55])))
	if r^1|base.B2i32(Ih == 0) != 0 {
		eK = rP
		goto cy
	}
	gs = m.G1
	Fn8894(m, gs+21898, s, gs+1770)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[54])))
	if rQ == 0 {
		goto l
	}
	eK = rQ
cy:
	Ii = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[54]))) = 0
	rR = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < rR {
		goto l
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rS
	if rS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
l:
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[54])))
	if Io != 0 {
		goto cz
	}
	rT = -1
cA:
	gt = rT
	goto x
cw:
	gx = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gx {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gx + 1
cB:
	gy = m.G1
	gz = m.Env.PyImport_AddModuleRef(m, gy+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[56]))) = gz
	if gz == 0 {
		r = eL
		s = 1
		goto d
	}
	gA = m.G1
	gB = m.Env.PyImport_AddModuleRef(m, gA+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[57]))) = gB
	if gB == 0 {
		r = eL
		s = 1
		goto d
	}
	gC = 0
	eM = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[54])))
	r0 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[56])))
	r1 = m.Env.PyObject_SetAttrString(m, rZ, eM+88690, r0)
	a = m.M
	if !(gC <= r1) {
		r = gC
		s = 1
		goto d
	}
	r2 = m.G7
	eN = *(*int32)(unsafe.Add(a, uint32(r2)))
	if eN&-65536 == 51314688 {
		goto cC
	}
	gD = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eN) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eN)>>(uint(gD)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eO + 21903
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eO + 58180
	gE = b + 64
	r3 = m.Env.PyOS_snprintf(m, gE, int32(200), eO+79676, b+gD)
	a = m.M
	gF = 1
	eP = 0
	r4 = m.Env.PyErr_WarnEx(m, eP, gE, gF)
	a = m.M
	if r4 < eP {
		r = eP
		s = gF
		goto d
	}
cC:
	gG = 0
	r5 = m.G1
	gH = m.Env.PyTuple_New(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[58]))) = gH
	if gH == 0 {
		r = gG
		s = 1
		goto d
	}
	gI = 0
	gJ = m.G1
	gK = m.Env.PyBytes_FromStringAndSize(m, gJ+107542, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[59]))) = gK
	if gK == 0 {
		r = gI
		s = 1
		goto d
	}
	gL = 0
	gM = m.G1
	gN = m.Env.PyUnicode_FromStringAndSize(m, gM+107542, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[60]))) = gN
	if gN == 0 {
		r = gL
		s = 1
		goto d
	}
	eQ = 0
	H = m.Env.PyBytes_FromStringAndSize(m, eQ, int32(11873))
	a = m.M
	if H == eQ {
		r = eQ
		s = 1
		goto d
	}
	cE = H + 16
	gO = 0
	gP = gO
	eR = gO
cD:
	r6 = m.G1
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(r6+481728+eR))))
	bz = gP
	d7 = r7 | 65280
	aM = eR + 1
cE:
	if d7&1 == 0 {
		goto cF
	}
	r8 = m.G1
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r8+481728+aM))))
	*(*uint8)(unsafe.Add(a, uint32(cE+bz))) = uint8(r9)
	gQ = 1
	d9 = bz + gQ
	ea = aM + gQ
cG:
	if 11873 <= uint32(d9) {
		goto cH
	}
	if d7&512 == 0 {
		gP = d9
		eR = ea
		goto cD
	}
	bz = d9
	d7 = int32(uint32(d7) >> 1)
	aM = ea
	goto cE
cH:
	if ea != 7475 {
		goto cI
	}
	eW = 0
	eX = eW
	eb = eW
	eY = eW
cJ:
	sd = m.G1
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(sd+479760+eb))))
	gV = 0
	ec = m.Env.PyUnicode_DecodeUTF8(m, cE+eX, gU, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
	if ec == gV {
		ed = ec
		goto y
	}
	if uint32(eY) < 61 {
		ed = ec
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ed = se
y:
	if ed != 0 {
		goto cK
	}
	gW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gW {
		goto z
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gX
	if gX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	r = 0
	s = 1
	goto d
cF:
	gR = aM + 2
	sa = m.G1
	gS = sa + 481728 + aM
	gT = int32(*(*int8)(unsafe.Add(a, uint32(gS))))
	eS = gT & 255
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(gS+1))))
	if gT <= -1 {
		goto cL
	}
	eT = gR
	d8 = cF
	eU = eS
A:
	eV = d8 + 3
	if eV == 0 {
		goto cM
	}
	base.MemoryCopy(m, cE+bz, cE+(bz-(eU+d8))+-3, eV)
cM:
	d9 = eV + bz
	ea = eT
	goto cG
cL:
	if !(base.I32_extend8_s(cF) < 0) {
		eT = gR
		d8 = cF & 31
		eU = cF<<2&384 + eS
		goto A
	}
	sb = m.G1
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(sb+481728+aM+2))))
	eT = aM + 3
	d8 = sc
	eU = cF<<7&16256 + eS
	goto A
cI:
	Ic = m.G1
	Id = m.G6
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)))
	m.Env.PyErr_SetString(m, Ie, Ic+78180)
	a = m.M
	gq = 1
	gr = 0
	rN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rN {
		r = gr
		s = gq
		goto d
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = rO
	if rO != 0 {
		r = gr
		s = gq
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = gr
	s = gq
	goto d
cN:
	eZ = gY
	ee = -276
cO:
	g0 = m.G1
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(g0+481440+ee+276))))
	g1 = sg & 511
	g2 = m.Env.PyBytes_FromStringAndSize(m, cE+eZ, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0+986484+ee+2560))) = g2
	if g2 != 0 {
		goto cP
	}
	e0 = 1
	e1 = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g3 {
		r = e1
		s = e0
		goto d
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g4
	if g4 != 0 {
		r = e1
		s = e0
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = e1
	s = e0
	goto d
cK:
	sf = m.G1
	*(*int32)(unsafe.Add(a, uint32(sf+986484+eb+616))) = ed
	gY = eX + gU
	gZ = eY + 1
	if gZ != 417 {
		eX = gY
		eb = eb + 4
		eY = gZ
		goto cJ
	}
	goto cN
cQ:
	g6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	e2 = 616
cR:
	g8 = 1
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh+986484+e2)))
	sj = m.Env.PyObject_Hash(m, si)
	a = m.M
	if sj == -1 {
		goto cS
	}
	g9 = e2 + 4
	if g9 == 2560 {
		goto cT
	}
	e2 = g9
	goto cR
cP:
	g5 = ee + 4
	if g5 != 0 {
		eZ = eZ + g1
		ee = g5
		goto cO
	}
	goto cQ
cT:
	cG = 0
	sk = m.G1
	ha = m.Env.PyLong_FromLong(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[61]))) = ha
	if ha == cG {
		r = cG
		s = g8
		goto d
	}
	e3 = 1
	sl = m.G1
	hb = m.Env.PyLong_FromLong(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[62]))) = hb
	if hb == 0 {
		r = cG
		s = e3
		goto d
	}
	sm = m.G1
	hc = m.Env.PyLong_FromLong(m, int32(128))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[63]))) = hc
	if hc == 0 {
		r = cG
		s = e3
		goto d
	}
	sn = m.Env.PyErr_Occurred(m)
	a = m.M
	if sn != 0 {
		goto e
	}
	so = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = so
	hd = 1
	cH = m.Env.PyTuple_Pack(m, hd, b)
	a = m.M
	if cH == 0 {
		goto cU
	}
	he = m.G1
	hf = Fn8855(m, 0, he+851728, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[64]))) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < hg {
		hi = hf
		goto cV
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = hh
	if hh != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cW:
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[64])))
	hi = sq
cV:
	if hi != 0 {
		goto C
	}
cU:
	sr = m.Env.PyErr_Occurred(m)
	a = m.M
	if sr == 0 {
		goto C
	}
	r = hd
	s = 1
	goto d
cS:
	r = 0
	s = g8
	goto d
e:
	rM = 1
	r = rM
	s = rM
	goto d
C:
	ss = m.Env.PyErr_Occurred(m)
	a = m.M
	if ss != 0 {
		goto e
	}
	e4 = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[64])))
	hj = Fn8855(m, st, e4+851816, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[65]))) = hj
	if hj != 0 {
		goto cX
	}
	su = m.Env.PyErr_Occurred(m)
	a = m.M
	if su != 0 {
		goto e
	}
cX:
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[66])))
	if sw == 0 {
		goto cY
	}
	e5 = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[54])))
	sy = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[67])))
	sz = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[68])))
	sA = m.Env.PyObject_SetAttr(m, sx, sy, sz)
	a = m.M
	if sA < 0 {
		goto e
	}
cY:
	e6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if e6 == 0 {
		goto e
	}
	sB = m.G1
	sC = m.Env.PyDict_GetItemString(m, e6, sB+21903)
	a = m.M
	if sC != 0 {
		goto cZ
	}
	hk = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[54])))
	sE = m.Env.PyDict_SetItemString(m, e6, hk+21903, sD)
	a = m.M
	if sE < 0 {
		goto e
	}
cZ:
	sF = Fn8856(m)
	a = m.M
	if sF < 0 {
		goto e
	}
	sG = Fn8857(m)
	a = m.M
	if sG < 0 {
		goto e
	}
	sH = Fn8858(m)
	a = m.M
	if sH < 0 {
		goto e
	}
	sI = Fn8859(m)
	a = m.M
	if sI < 0 {
		goto e
	}
	sJ = Fn8860(m)
	a = m.M
	if sJ < 0 {
		goto e
	}
	sK = Fn8861(m)
	a = m.M
	if sK < 0 {
		goto e
	}
	sL = Fn8862(m)
	a = m.M
	if sL < 0 {
		goto e
	}
	sM = Fn8863(m)
	a = m.M
	if sM < 0 {
		goto e
	}
	sN = Fn8864(m)
	a = m.M
	if sN < 0 {
		goto e
	}
	sO = Fn8865(m)
	a = m.M
	if sO < 0 {
		goto e
	}
	sP = Fn8866(m)
	a = m.M
	if sP < 0 {
		goto e
	}
	sQ = Fn8867(m)
	a = m.M
	if sQ < 0 {
		goto e
	}
	sR = Fn8868(m)
	a = m.M
	if sR < 0 {
		goto e
	}
	sS = Fn8869(m)
	a = m.M
	if sS < 0 {
		goto e
	}
	sT = Fn8870(m)
	a = m.M
	if sT < 0 {
		goto e
	}
	sU = Fn8871(m)
	a = m.M
	if sU < 0 {
		goto e
	}
	sV = Fn8872(m)
	a = m.M
	if sV < 0 {
		goto e
	}
	sW = Fn8873(m)
	a = m.M
	if sW < 0 {
		goto e
	}
	sX = Fn8874(m)
	a = m.M
	if sX < 0 {
		goto e
	}
	I = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sY
	sZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sZ
	Ip = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Ip
	s0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s0
	s1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s5
	s6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s6
	s7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s7
	s8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s8
	s9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s9
	ta = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ta
	cI = 1
	bA = Fn8875(m, b+64, 15)
	a = m.M
	if bA == 0 {
		r = cI
		s = 12
		goto d
	}
	e7 = 0
	hl = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[55])))
	tc = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[83])))
	td = m.Env.PyDict_SetItem(m, tb, tc, bA)
	a = m.M
	if e7 <= td {
		goto c0
	}
	d = 12
	e = bA
	f = e7
	g = 0
b:
	rx = 0
	eF = d
	dR = e
	eG = f
	eH = g
	eI = rx
	eJ = rx
D:
	ry = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ry {
		goto E
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = rz
	if rz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
E:
	if eG == 0 {
		dX = eF
		dY = eH
		dZ = eI
		d0 = eJ
		goto o
	}
	dS = eF
	dT = eG
	dU = eH
	dV = eI
	dW = eJ
F:
	rA = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < rA {
		dX = dS
		dY = dU
		dZ = dV
		d0 = dW
		goto o
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = rB
	if rB != 0 {
		dX = dS
		dY = dU
		dZ = dV
		d0 = dW
		goto o
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	dX = dS
	dY = dU
	dZ = dV
	d0 = dW
o:
	d1 = 0
	if dY == d1 {
		gk = dX
		gl = d1
		gm = d1
		gn = dZ
		gp = d0
		goto c1
	}
	C = dX
	D = d1
	E = d1
	z = dY
	F = dZ
	G = d0
g:
	rC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < rC {
		goto G
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = rD
	if rD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	gk = C
	gl = E
	gm = D
	gn = F
	gp = G
c1:
	if gn == 0 {
		d2 = gk
		bw = gl
		d3 = gm
		d4 = gp
		goto p
	}
	u = gk
	v = gl
	w = gm
	x = gn
	y = gp
f:
	rE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rE {
		d2 = u
		bw = v
		d3 = w
		d4 = y
		goto p
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = rF
	if rF != 0 {
		d2 = u
		bw = v
		d3 = w
		d4 = y
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d2 = u
	bw = v
	d3 = w
	d4 = y
p:
	if bw == 0 {
		goto q
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rG {
		goto q
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rH
	if rH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
q:
	if d4 == 0 {
		bx = d2
		by = d3
		goto r
	}
	i = d2
	j = d3
	k = d4
c:
	rI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < rI {
		bx = i
		by = j
		goto r
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = rJ
	if rJ != 0 {
		bx = i
		by = j
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bx = i
	by = j
r:
	if by == 0 {
		r = cI
		s = bx
		goto d
	}
	rK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rK {
		r = cI
		s = bx
		goto d
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rL
	if rL != 0 {
		r = cI
		s = bx
		goto d
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	r = cI
	s = bx
	goto d
c0:
	hm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hm {
		goto H
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hn
	if hn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
H:
	ho = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = te
	tf = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[85])))
	aj = Fn8876(m, tf, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	if aj != 0 {
		goto c2
	}
	c = 17
a:
	r = 1
	s = c
	goto d
j:
	d = S
	e = T
	f = U
	g = 0
	goto b
h:
	rw = 0
	d = P
	e = Q
	f = rw
	g = rw
	goto b
m:
	rv = 0
	C = aJ
	D = aK
	E = rv
	z = t
	F = aL
	G = rv
	goto g
s:
	ru = 0
	C = gh
	D = ru
	E = gi
	z = t
	F = gj
	G = ru
	goto g
i:
	d = L
	e = N
	f = 0
	g = O
	goto b
k:
	rt = 0
	eF = af
	dR = ag
	eG = rt
	eH = ah
	eI = ai
	eJ = rt
	goto D
I:
	eF = ro
	dR = rp
	eG = rq
	eH = rr
	eI = 0
	eJ = rs
	goto D
J:
	ro = rl
	rp = n
	rq = 0
	rr = rm
	rs = rn
	goto I
c2:
	hp = 17
	tg = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[84])))
	bB = Fn8877(m, aj, hq)
	a = m.M
	if bB == 0 {
		S = hp
		T = aj
		U = e7
		goto j
	}
	hr = 0
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[55])))
	tj = m.Env.PyDict_SetItem(m, ti, hq, bB)
	a = m.M
	if !(hr <= tj) {
		d = hp
		e = aj
		f = bB
		g = hr
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hs {
		goto K
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ht
	if ht != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
K:
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hu {
		goto L
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hv
	if hv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	hw = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[87])))
	ak = Fn8876(m, tl, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	if ak == 0 {
		c = 18
		goto a
	}
	hx = 18
	tm = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[86])))
	bC = Fn8877(m, ak, hy)
	a = m.M
	if bC == 0 {
		P = hx
		Q = ak
		goto h
	}
	hz = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[55])))
	tp = m.Env.PyDict_SetItem(m, to, hy, bC)
	a = m.M
	if tp < hz {
		d = hx
		e = ak
		f = bC
		g = hz
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hA {
		goto M
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hB
	if hB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
M:
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hC {
		goto N
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hD
	if hD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	hE = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[89])))
	al = Fn8876(m, tr, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	if al == 0 {
		c = 20
		goto a
	}
	hF = 20
	ts = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[88])))
	bD = Fn8877(m, al, hG)
	a = m.M
	if bD == 0 {
		P = hF
		Q = al
		goto h
	}
	hH = 0
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[55])))
	tv = m.Env.PyDict_SetItem(m, tu, hG, bD)
	a = m.M
	if tv < hH {
		d = hF
		e = al
		f = bD
		g = hH
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hI {
		goto O
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hJ
	if hJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
O:
	hK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hK {
		goto P
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hL
	if hL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	hM = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tw
	tx = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[91])))
	am = Fn8876(m, tx, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	if am == 0 {
		c = 21
		goto a
	}
	hN = 21
	ty = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[90])))
	bE = Fn8877(m, am, hO)
	a = m.M
	if bE == 0 {
		P = hN
		Q = am
		goto h
	}
	hP = 0
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[55])))
	tB = m.Env.PyDict_SetItem(m, tA, hO, bE)
	a = m.M
	if tB < hP {
		d = hN
		e = am
		f = bE
		g = hP
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hQ {
		goto Q
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hR
	if hR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
Q:
	hS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hS {
		goto R
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hT
	if hT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
R:
	cJ = m.G1
	Iq = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Iq
	tC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[96])))
	A = Fn8876(m, tF, b+64, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	if A == 0 {
		c = 22
		goto a
	}
	cK = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[95])))
	hV = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[94])))
	hW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[93])))
	hX = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[97])))
	V = 22
	hY = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[92])))
	bF = Fn8877(m, A, hY)
	a = m.M
	if bF == 0 {
		P = V
		Q = A
		goto h
	}
	hZ = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[55])))
	tI = m.Env.PyDict_SetItem(m, tH, hY, bF)
	a = m.M
	if tI < hZ {
		d = V
		e = A
		f = bF
		g = hZ
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h0 {
		goto S
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h1
	if h1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
S:
	bG = Fn8877(m, A, hX)
	a = m.M
	if bG == 0 {
		P = V
		Q = A
		goto h
	}
	h2 = 0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[55])))
	tL = m.Env.PyDict_SetItem(m, tK, hX, bG)
	a = m.M
	if tL < h2 {
		d = V
		e = A
		f = bG
		g = h2
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < h3 {
		goto T
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = h4
	if h4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
T:
	bH = Fn8877(m, A, hW)
	a = m.M
	if bH == 0 {
		P = V
		Q = A
		goto h
	}
	h5 = 0
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[55])))
	tO = m.Env.PyDict_SetItem(m, tN, hW, bH)
	a = m.M
	if tO < h5 {
		d = V
		e = A
		f = bH
		g = h5
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < h6 {
		goto U
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h7
	if h7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
U:
	bI = Fn8877(m, A, hV)
	a = m.M
	if bI == 0 {
		P = V
		Q = A
		goto h
	}
	h8 = 0
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[55])))
	tR = m.Env.PyDict_SetItem(m, tQ, hV, bI)
	a = m.M
	if tR < h8 {
		d = V
		e = A
		f = bI
		g = h8
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < h9 {
		goto V
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ia
	if ia != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
V:
	bJ = Fn8877(m, A, hU)
	a = m.M
	if bJ == 0 {
		P = V
		Q = A
		goto h
	}
	ib = 0
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[55])))
	tU = m.Env.PyDict_SetItem(m, tT, hU, bJ)
	a = m.M
	if tU < ib {
		d = V
		e = A
		f = bJ
		g = ib
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ic {
		goto W
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = id
	if id != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
W:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto X
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	ih = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[99])))
	an = Fn8876(m, tW, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	if an == 0 {
		c = 23
		goto a
	}
	ii = 23
	tX = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[98])))
	bK = Fn8877(m, an, ij)
	a = m.M
	if bK == 0 {
		P = ii
		Q = an
		goto h
	}
	ik = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[55])))
	t0 = m.Env.PyDict_SetItem(m, tZ, ij, bK)
	a = m.M
	if t0 < ik {
		d = ii
		e = an
		f = bK
		g = ik
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < il {
		goto Y
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = im
	if im != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Y:
	in = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < in {
		goto Z
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = io
	if io != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	e8 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[55])))
	t2 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[71])))
	t3 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[100])))
	t4 = m.Env.PyDict_SetItem(m, t1, t2, t3)
	a = m.M
	if !(0 <= t4) {
		c = 32
		goto a
	}
	e9 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[55])))
	t6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[101])))
	t7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[102])))
	t8 = m.Env.PyDict_SetItem(m, t5, t6, t7)
	a = m.M
	if !(0 <= t8) {
		c = 34
		goto a
	}
	cL = 0
	cM = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[69])))
	ua = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[103])))
	ub = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[55])))
	uc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[104])))
	J = Fn8878(m, cM+850816, cL, t9, cL, ua, ub, uc)
	a = m.M
	if J == 0 {
		c = 35
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[105])))
	ip = 0
	iq = m.Env.PyObject_CallObject(m, uf, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = iq
	ir = 35
	if iq == ip {
		S = ir
		T = J
		U = cL
		goto j
	}
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[71])))
	is = Fn8879(m, uh)
	a = m.M
	if is == 0 {
		d = 37
		e = J
		f = cL
		g = 0
		goto b
	}
	ui = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(ui)+8)) = is
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[101])))
	it = Fn8879(m, uk)
	a = m.M
	if it == 0 {
		d = 38
		e = J
		f = cL
		g = 0
		goto b
	}
	ul = *(*int32)(unsafe.Add(a, uint32(J)+56))
	*(*int32)(unsafe.Add(a, uint32(ul)+12)) = it
	um = m.G2
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = um + 5045
	iu = 0
	iv = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[55])))
	uo = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[69])))
	up = m.Env.PyDict_SetItem(m, un, uo, J)
	a = m.M
	if up < iu {
		S = ir
		T = J
		U = iu
		goto j
	}
	iw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iw {
		goto aa
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ix
	if ix != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	cN = 0
	cO = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[70])))
	ur = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[103])))
	us = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[55])))
	ut = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[106])))
	K = Fn8878(m, cO+850832, cN, uq, cN, ur, us, ut)
	a = m.M
	if K == 0 {
		c = 65
		goto a
	}
	uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[105])))
	iy = 0
	iz = m.Env.PyObject_CallObject(m, uw, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = iz
	iA = 65
	if iz == iy {
		S = iA
		T = K
		U = cN
		goto j
	}
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[71])))
	iB = Fn8879(m, uy)
	a = m.M
	if iB == 0 {
		d = 66
		e = K
		f = cN
		g = 0
		goto b
	}
	uz = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(uz)+8)) = iB
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[101])))
	iC = Fn8879(m, uB)
	a = m.M
	if iC == 0 {
		d = 67
		e = K
		f = cN
		g = 0
		goto b
	}
	uC = *(*int32)(unsafe.Add(a, uint32(K)+56))
	*(*int32)(unsafe.Add(a, uint32(uC)+12)) = iC
	uD = m.G2
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = uD + 5046
	iD = 0
	iE = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[55])))
	uF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[70])))
	uG = m.Env.PyDict_SetItem(m, uE, uF, K)
	a = m.M
	if uG < iD {
		S = iA
		T = K
		U = iD
		goto j
	}
	iF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iF {
		goto ab
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iG
	if iG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	fa = 0
	cP = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[107])))
	uI = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[103])))
	uJ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[55])))
	uK = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[108])))
	aN = Fn8878(m, cP+850848, fa, uH, fa, uI, uJ, uK)
	a = m.M
	if aN == 0 {
		c = 89
		goto a
	}
	uL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	iH = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[55])))
	uN = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[107])))
	uO = m.Env.PyDict_SetItem(m, uM, uN, aN)
	a = m.M
	if !(0 <= uO) {
		d = 89
		e = aN
		f = fa
		g = 0
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iI {
		goto ac
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iJ
	if iJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ac:
	fb = 0
	cQ = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[109])))
	uQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[103])))
	uR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[55])))
	uS = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[110])))
	aO = Fn8878(m, cQ+850864, fb, uP, fb, uQ, uR, uS)
	a = m.M
	if aO == 0 {
		c = 96
		goto a
	}
	uT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	iK = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[55])))
	uV = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[109])))
	uW = m.Env.PyDict_SetItem(m, uU, uV, aO)
	a = m.M
	if !(0 <= uW) {
		d = 96
		e = aO
		f = fb
		g = 0
		goto b
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iL {
		goto ad
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iM
	if iM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ad:
	fc = 0
	cR = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[111])))
	uY = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[103])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[55])))
	u0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[112])))
	aP = Fn8878(m, cR+850880, fc, uX, fc, uY, uZ, u0)
	a = m.M
	if aP == 0 {
		c = 103
		goto a
	}
	u1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	iN = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[55])))
	u3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[111])))
	u4 = m.Env.PyDict_SetItem(m, u2, u3, aP)
	a = m.M
	if !(0 <= u4) {
		d = 103
		e = aP
		f = fc
		g = 0
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iO {
		goto ae
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iP
	if iP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ae:
	fd = 0
	cS = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[113])))
	u6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[103])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[55])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[114])))
	aQ = Fn8878(m, cS+850896, fd, u5, fd, u6, u7, u8)
	a = m.M
	if aQ == 0 {
		c = 110
		goto a
	}
	u9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iQ = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[55])))
	vb = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[113])))
	vc = m.Env.PyDict_SetItem(m, va, vb, aQ)
	a = m.M
	if !(0 <= vc) {
		d = 110
		e = aQ
		f = fd
		g = 0
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iR {
		goto af
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iS
	if iS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
af:
	fe = 0
	cT = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[115])))
	ve = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[103])))
	vf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[55])))
	vg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[116])))
	aR = Fn8878(m, cT+850912, fe, vd, fe, ve, vf, vg)
	a = m.M
	if aR == 0 {
		c = 117
		goto a
	}
	vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iT = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[55])))
	vj = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[115])))
	vk = m.Env.PyDict_SetItem(m, vi, vj, aR)
	a = m.M
	if !(0 <= vk) {
		d = 117
		e = aR
		f = fe
		g = 0
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iU {
		goto ag
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iV
	if iV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ag:
	ff = 0
	cU = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[117])))
	vm = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[103])))
	vn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[55])))
	vo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[118])))
	aS = Fn8878(m, cU+850928, ff, vl, ff, vm, vn, vo)
	a = m.M
	if aS == 0 {
		c = 124
		goto a
	}
	vp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	iW = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[55])))
	vr = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[117])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, aS)
	a = m.M
	if !(0 <= vs) {
		d = 124
		e = aS
		f = ff
		g = 0
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iX {
		goto ah
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iY
	if iY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	fg = 0
	cV = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[119])))
	vu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[103])))
	vv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[55])))
	vw = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[120])))
	aT = Fn8878(m, cV+850944, fg, vt, fg, vu, vv, vw)
	a = m.M
	if aT == 0 {
		c = 131
		goto a
	}
	vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	iZ = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[55])))
	vz = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[119])))
	vA = m.Env.PyDict_SetItem(m, vy, vz, aT)
	a = m.M
	if !(0 <= vA) {
		d = 131
		e = aT
		f = fg
		g = 0
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < i0 {
		goto ai
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = i1
	if i1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	fh = 0
	cW = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[121])))
	vC = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[103])))
	vD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[55])))
	vE = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[122])))
	aU = Fn8878(m, cW+850960, fh, vB, fh, vC, vD, vE)
	a = m.M
	if aU == 0 {
		c = 138
		goto a
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	i2 = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[55])))
	vH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[121])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, aU)
	a = m.M
	if !(0 <= vI) {
		d = 138
		e = aU
		f = fh
		g = 0
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i3 {
		goto aj
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i4
	if i4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aj:
	fi = 0
	cX = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[123])))
	vK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[103])))
	vL = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[55])))
	vM = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[124])))
	aV = Fn8878(m, cX+850976, fi, vJ, fi, vK, vL, vM)
	a = m.M
	if aV == 0 {
		c = 145
		goto a
	}
	vN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	i5 = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[55])))
	vP = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[123])))
	vQ = m.Env.PyDict_SetItem(m, vO, vP, aV)
	a = m.M
	if !(0 <= vQ) {
		d = 145
		e = aV
		f = fi
		g = 0
		goto b
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i6 {
		goto ak
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i7
	if i7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ak:
	fj = 0
	cY = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[125])))
	vS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[103])))
	vT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[55])))
	vU = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[126])))
	aW = Fn8878(m, cY+850992, fj, vR, fj, vS, vT, vU)
	a = m.M
	if aW == 0 {
		c = 152
		goto a
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	i8 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[55])))
	vX = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[125])))
	vY = m.Env.PyDict_SetItem(m, vW, vX, aW)
	a = m.M
	if !(0 <= vY) {
		d = 152
		e = aW
		f = fj
		g = 0
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i9 {
		goto al
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ja
	if ja != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	fk = 0
	cZ = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[127])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[103])))
	v1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[55])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[128])))
	aX = Fn8878(m, cZ+851008, fk, vZ, fk, v0, v1, v2)
	a = m.M
	if aX == 0 {
		c = 159
		goto a
	}
	v3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	jb = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[55])))
	v5 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[127])))
	v6 = m.Env.PyDict_SetItem(m, v4, v5, aX)
	a = m.M
	if !(0 <= v6) {
		d = 159
		e = aX
		f = fk
		g = 0
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jc {
		goto am
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jd
	if jd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
am:
	fl = 0
	c0 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[129])))
	v8 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[103])))
	v9 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[55])))
	wa = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[130])))
	aY = Fn8878(m, c0+851024, fl, v7, fl, v8, v9, wa)
	a = m.M
	if aY == 0 {
		c = 166
		goto a
	}
	wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	je = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[55])))
	wd = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[129])))
	we = m.Env.PyDict_SetItem(m, wc, wd, aY)
	a = m.M
	if !(0 <= we) {
		d = 166
		e = aY
		f = fl
		g = 0
		goto b
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jf {
		goto an
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jg
	if jg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
an:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		c = 174
		goto a
	}
	aZ = 174
	c1 = 0
	wf = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[107])))
	bL = Fn8879(m, wg)
	a = m.M
	if bL == 0 {
		aJ = aZ
		aK = c1
		aL = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wi
	W = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if W == 0 {
		aJ = aZ
		aK = c1
		aL = bL
		goto m
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jh {
		goto ao
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ji
	if ji != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ao:
	wj = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[109])))
	bM = Fn8879(m, wk)
	a = m.M
	if bM != 0 {
		goto c3
	}
	jj = 0
c4:
	C = 175
	D = c1
	E = W
	z = t
	F = jj
	G = 0
	goto g
c5:
	jk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jk {
		goto ap
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jl
	if jl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ap:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[111])))
	bN = Fn8879(m, wo)
	a = m.M
	if bN != 0 {
		goto c6
	}
	C = 176
	D = c1
	E = W
	z = t
	F = 0
	G = ao
	goto g
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wm
	ao = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ao != 0 {
		goto c5
	}
	jj = bM
	goto c4
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wq
	bO = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if bO == 0 {
		C = 176
		D = c1
		E = W
		z = t
		F = bN
		G = ao
		goto g
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jm {
		goto aq
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jn
	if jn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	bP = Fn8875(m, b+64, 3)
	a = m.M
	if bP == 0 {
		C = aZ
		D = bO
		E = W
		z = t
		F = 0
		G = ao
		goto g
	}
	jo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jo {
		goto ar
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jp
	if jp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	jq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jq {
		goto as
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jr
	if jr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	js = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < js {
		goto at
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jt
	if jt != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
at:
	ju = 0
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[134])))
	wt = m.Env.PyDict_SetItem(m, t, ws, bP)
	a = m.M
	if wt < ju {
		aJ = aZ
		aK = ju
		aL = bP
		goto m
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jv {
		goto au
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jw
	if jw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
au:
	ef = 0
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[113])))
	bQ = Fn8879(m, wv)
	a = m.M
	if bQ != 0 {
		goto c7
	}
	jx = 0
c8:
	gh = 177
	gi = ef
	gj = jx
	goto s
c9:
	jy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jy {
		goto av
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jz
	if jz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
av:
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[115])))
	bR = Fn8879(m, wz)
	a = m.M
	if bR != 0 {
		goto da
	}
	jA = 0
db:
	C = 178
	D = X
	E = ef
	z = t
	F = jA
	G = 0
	goto g
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	ww = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wx
	X = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if X != 0 {
		goto c9
	}
	jx = bQ
	goto c8
dc:
	jB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jB {
		goto aw
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jC
	if jC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aw:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[117])))
	bS = Fn8879(m, wD)
	a = m.M
	if bS != 0 {
		goto dd
	}
	C = 179
	D = X
	E = ef
	z = t
	F = 0
	G = ap
	goto g
da:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	wA = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wB
	ap = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ap != 0 {
		goto dc
	}
	jA = bR
	goto db
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wF
	bT = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if bT == 0 {
		C = 179
		D = X
		E = ef
		z = t
		F = bS
		G = ap
		goto g
	}
	jD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jD {
		goto ax
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jE
	if jE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	bU = Fn8875(m, b+64, 3)
	a = m.M
	if bU == 0 {
		C = 177
		D = X
		E = bT
		z = t
		F = 0
		G = ap
		goto g
	}
	jF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jF {
		goto ay
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jG
	if jG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	jH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jH {
		goto az
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jI
	if jI != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	jJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jJ {
		goto aA
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jK
	if jK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aA:
	jL = 0
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[132])))
	wI = m.Env.PyDict_SetItem(m, t, wH, bU)
	a = m.M
	if wI < jL {
		aJ = aZ
		aK = jL
		aL = bU
		goto m
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jM {
		goto aB
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jN
	if jN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aB:
	c2 = 0
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[119])))
	bV = Fn8879(m, wK)
	a = m.M
	if bV == 0 {
		aJ = 180
		aK = c2
		aL = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wM
	Y = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if Y == 0 {
		aJ = 180
		aK = c2
		aL = bV
		goto m
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jO {
		goto aC
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jP
	if jP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aC:
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[121])))
	bW = Fn8879(m, wO)
	a = m.M
	if bW != 0 {
		goto de
	}
	jQ = 0
df:
	C = 181
	D = c2
	E = Y
	z = t
	F = jQ
	G = 0
	goto g
dg:
	jR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jR {
		goto aD
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jS
	if jS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aD:
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[123])))
	bX = Fn8879(m, wS)
	a = m.M
	if bX != 0 {
		goto dh
	}
	C = 182
	D = c2
	E = Y
	z = t
	F = 0
	G = aq
	goto g
de:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wQ
	aq = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if aq != 0 {
		goto dg
	}
	jQ = bW
	goto df
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	wT = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wU
	bY = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if bY == 0 {
		C = 182
		D = c2
		E = Y
		z = t
		F = bX
		G = aq
		goto g
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jT {
		goto aE
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jU
	if jU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	bZ = Fn8875(m, b+64, 3)
	a = m.M
	if bZ == 0 {
		C = 180
		D = bY
		E = Y
		z = t
		F = 0
		G = aq
		goto g
	}
	jV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jV {
		goto aF
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jW
	if jW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	jX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jX {
		goto aG
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jY
	if jY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	jZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jZ {
		goto aH
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = j0
	if j0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aH:
	j1 = 0
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[131])))
	wX = m.Env.PyDict_SetItem(m, t, wW, bZ)
	a = m.M
	if wX < j1 {
		aJ = aZ
		aK = j1
		aL = bZ
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j2 {
		goto aI
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j3
	if j3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aI:
	c3 = 0
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[125])))
	b0 = Fn8879(m, wZ)
	a = m.M
	if b0 == 0 {
		gh = 183
		gi = c3
		gj = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w1
	Z = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if Z == 0 {
		gh = 183
		gi = c3
		gj = b0
		goto s
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < j4 {
		goto aJ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = j5
	if j5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aJ:
	w2 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[127])))
	b1 = Fn8879(m, w3)
	a = m.M
	if b1 != 0 {
		goto di
	}
	j6 = 0
dj:
	C = 184
	D = Z
	E = c3
	z = t
	F = j6
	G = 0
	goto g
dk:
	j7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j7 {
		goto aK
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = j8
	if j8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aK:
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[129])))
	b2 = Fn8879(m, w7)
	a = m.M
	if b2 != 0 {
		goto dl
	}
	C = 185
	D = Z
	E = c3
	z = t
	F = 0
	G = ar
	goto g
di:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w5
	ar = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ar != 0 {
		goto dk
	}
	j6 = b1
	goto dj
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w9
	b3 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if b3 == 0 {
		C = 185
		D = Z
		E = c3
		z = t
		F = b2
		G = ar
		goto g
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < j9 {
		goto aL
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ka
	if ka != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	b4 = Fn8875(m, b+64, 3)
	a = m.M
	if b4 == 0 {
		C = 183
		D = Z
		E = b3
		z = t
		F = 0
		G = ar
		goto g
	}
	kb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kb {
		goto aM
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kc
	if kc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	kd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kd {
		goto aN
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ke
	if ke != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aN:
	kf = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kf {
		goto aO
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kg
	if kg != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aO:
	kh = 0
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[133])))
	xc = m.Env.PyDict_SetItem(m, t, xb, b4)
	a = m.M
	if xc < kh {
		aJ = aZ
		aK = kh
		aL = b4
		goto m
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ki {
		goto aP
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = kj
	if kj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	xd = m.G10
	b5 = Fn8882(m, xd, b+68, -2147483647)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kk {
		goto aQ
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kl
	if kl != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	if b5 == 0 {
		c = 173
		goto a
	}
	km = 0
	kn = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[55])))
	xf = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[135])))
	xg = m.Env.PyDict_SetItem(m, xe, xf, b5)
	a = m.M
	if !(km <= xg) {
		d = 173
		e = b5
		f = km
		g = 0
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ko {
		goto aR
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kp
	if kp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aR:
	fm = 0
	c4 = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[72])))
	xi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[103])))
	xj = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[55])))
	xk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[136])))
	a0 = Fn8878(m, c4+851040, fm, xh, fm, xi, xj, xk)
	a = m.M
	if a0 == 0 {
		c = 188
		goto a
	}
	xl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	kq = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[55])))
	xn = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[72])))
	xo = m.Env.PyDict_SetItem(m, xm, xn, a0)
	a = m.M
	if !(0 <= xo) {
		d = 188
		e = a0
		f = fm
		g = 0
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kr {
		goto aS
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ks
	if ks != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aS:
	fn = 0
	c5 = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[74])))
	xq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[103])))
	xr = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[55])))
	xs = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[137])))
	a1 = Fn8878(m, c5+851056, fn, xp, fn, xq, xr, xs)
	a = m.M
	if a1 == 0 {
		c = 206
		goto a
	}
	xt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	kt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[55])))
	xv = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[74])))
	xw = m.Env.PyDict_SetItem(m, xu, xv, a1)
	a = m.M
	if !(0 <= xw) {
		d = 206
		e = a1
		f = fn
		g = 0
		goto b
	}
	ku = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ku {
		goto aT
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kv
	if kv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aT:
	b6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8883(m, b6, b+60, b+56, b+52)
	a = m.M
	kw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xx
	fo = 0
	xy = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[138])))
	b7 = Fn8876(m, xy, b+64, 1)
	a = m.M
	if b7 == fo {
		fp = fo
		goto aU
	}
	xz = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[74])))
	b8 = Fn8877(m, b7, kx)
	a = m.M
	if b8 == 0 {
		fp = fo
		goto aU
	}
	xA = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[55])))
	xC = m.Env.PyDict_SetItem(m, xB, kx, b8)
	a = m.M
	if 0 <= xC {
		goto dm
	}
	fp = b8
aU:
	Fn8853(m, b7)
	a = m.M
	Fn8853(m, fp)
	a = m.M
	xD = m.G3
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = Fn8884(m, b6, xE)
	a = m.M
	if xF == 0 {
		goto dn
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+88)) = ky
	if eg == ky {
		goto t
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < kz {
		goto t
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = kA
	if kA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
t:
	xG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	xH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8885(m, b6, xG, xH, xI)
	a = m.M
do:
	kF = 235
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[139])))
	c6 = Fn8879(m, xN)
	a = m.M
	if c6 == 0 {
		c = kF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xP
	b9 = Fn8882(m, c6, b+68, -2147483647)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kG {
		goto aV
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kH
	if kH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aV:
	if b9 == 0 {
		c = kF
		goto a
	}
	kI = 0
	kJ = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[55])))
	xR = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[140])))
	xS = m.Env.PyDict_SetItem(m, xQ, xR, b9)
	a = m.M
	if kI <= xS {
		goto dp
	}
	d = 235
	e = b9
	f = kI
	g = 0
	goto b
aW:
	c = 1198
	goto a
dq:
	H9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ia = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ib = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8885(m, cA, H9, Ia, Ib)
	a = m.M
	c = 1206
	goto a
dr:
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8885(m, cq, H6, H7, H8)
	a = m.M
	c = 738
	goto a
ds:
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8885(m, ce, H3, H4, H5)
	a = m.M
	c = 438
	goto a
aX:
	m0 = 0
	eu = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[58])))
	m1 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[78])))
	Bb = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[103])))
	Bc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[141])))
	n = Fn8887(m, m0, Ba, m1, m1, Bb, Bc)
	a = m.M
	if n != 0 {
		goto dt
	}
	c = 443
	goto a
n:
	Fn8853(m, ax)
	a = m.M
	Fn8853(m, ci)
	a = m.M
	A4 = m.G3
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = Fn8884(m, ce, A5)
	a = m.M
	if A6 == 0 {
		goto ds
	}
	et = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(ce)+88)) = mX
	if et == mX {
		goto u
	}
	mY = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mY {
		goto u
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = mZ
	if mZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
u:
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8885(m, ce, A7, A8, A9)
	a = m.M
	goto aX
aY:
	ci = 0
	goto n
dn:
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8885(m, b6, A1, A2, A3)
	a = m.M
	c = 226
	goto a
dm:
	kB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kB {
		goto aZ
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kC
	if kC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aZ:
	kD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kD {
		goto a0
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kE
	if kE != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a0:
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8853(m, xJ)
	a = m.M
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fq
	xK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8853(m, xK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fq
	xL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8853(m, xL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fq
	goto do
dp:
	kK = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kK {
		goto a1
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kL
	if kL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
a1:
	eh = 0
	c7 = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[76])))
	xU = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[103])))
	xV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[55])))
	xW = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[142])))
	R = Fn8878(m, c7+851072, eh, xT, eh, xU, xV, xW)
	a = m.M
	if R == 0 {
		c = 237
		goto a
	}
	xX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[143])))
	kM = 0
	kN = m.Env.PyObject_CallObject(m, xZ, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = kN
	fr = 237
	if kN == kM {
		S = fr
		T = R
		U = eh
		goto j
	}
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[140])))
	kO = Fn8879(m, x1)
	a = m.M
	if kO == 0 {
		S = fr
		T = R
		U = eh
		goto j
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(R)+56))
	*(*int32)(unsafe.Add(a, uint32(x2)+8)) = kO
	x3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = x3 + 5047
	kP = 0
	kQ = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[55])))
	x5 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[76])))
	x6 = m.Env.PyDict_SetItem(m, x4, x5, R)
	a = m.M
	if x6 < kP {
		S = fr
		T = R
		U = kP
		goto j
	}
	kR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kR {
		goto a2
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kS
	if kS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a2:
	ei = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[58])))
	kT = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[144])))
	x8 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[103])))
	x9 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[145])))
	o = Fn8887(m, 0, x7, kT, kT, x8, x9)
	a = m.M
	if o == 0 {
		c = 273
		goto a
	}
	ya = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yb = m.G9
	yc = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[146])))
	if ya != yb {
		goto du
	}
	yd = m.G5
	ye = m.Env.PyDict_SetItem(m, o, kU, yd)
	a = m.M
	kV = ye
dv:
	kW = 0
	if kW <= kV {
		goto dw
	}
	d = 278
	e = o
	f = kW
	g = 0
	goto b
du:
	yf = m.G5
	yg = m.Env.PyObject_SetItem(m, o, kU, yf)
	a = m.M
	kV = yg
	goto dv
dw:
	yh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yi = m.G9
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[58])))
	kZ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[147])))
	if yh != yi {
		goto dx
	}
	yj = m.Env.PyDict_SetItem(m, o, kZ, kY)
	a = m.M
	k0 = yj
dy:
	k1 = 0
	if k1 <= k0 {
		goto dz
	}
	d = 279
	e = o
	f = k1
	g = 0
	goto b
dx:
	yk = m.Env.PyObject_SetItem(m, o, kZ, kY)
	a = m.M
	k0 = yk
	goto dy
dz:
	fs = 281
	ej = 0
	c8 = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[148])))
	ym = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[103])))
	yn = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[55])))
	yo = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[149])))
	a2 = Fn8878(m, c8+851088, 2, yl, ej, ym, yn, yo)
	a = m.M
	if a2 == ej {
		L = fs
		N = o
		O = ej
		goto i
	}
	yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	a3 = Fn8888(m, a2)
	a = m.M
	if a3 == 0 {
		d = fs
		e = o
		f = a2
		g = ej
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < k2 {
		goto a3
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = k3
	if k3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a3:
	yq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yr = m.G9
	ys = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[150])))
	if yq != yr {
		goto dA
	}
	yt = m.Env.PyDict_SetItem(m, o, k4, a3)
	a = m.M
	k5 = yt
dB:
	k6 = 0
	if k6 <= k5 {
		goto dC
	}
	d = fs
	e = o
	f = k6
	g = a3
	goto b
dA:
	yu = m.Env.PyObject_SetItem(m, o, k4, a3)
	a = m.M
	k5 = yu
	goto dB
dC:
	k7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k7 {
		goto a4
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = k8
	if k8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a4:
	k9 = 284
	ft = 0
	c9 = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[151])))
	yw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[103])))
	yx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[55])))
	yy = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[152])))
	a4 = Fn8878(m, c9+851104, 1, yv, ft, yw, yx, yy)
	a = m.M
	if a4 == ft {
		S = k9
		T = o
		U = ft
		goto j
	}
	yz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	la = 0
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[153])))
	yC = Fn8889(m, o, yB, a4)
	a = m.M
	if yC < la {
		d = k9
		e = o
		f = la
		g = a4
		goto b
	}
	lb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lb {
		goto a5
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lc
	if lc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a5:
	ld = 289
	ek = 0
	da = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[154])))
	yE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[103])))
	yF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[55])))
	yG = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[155])))
	as = Fn8878(m, da+851120, ek, yD, ek, yE, yF, yG)
	a = m.M
	if as == ek {
		S = ld
		T = o
		U = ek
		goto j
	}
	yH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	yI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yJ = m.G9
	yK = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[156])))
	if yI != yJ {
		goto dD
	}
	yL = m.Env.PyDict_SetItem(m, o, le, as)
	a = m.M
	lf = yL
dE:
	lg = 0
	if lf < lg {
		d = ld
		e = o
		f = lg
		g = as
		goto b
	}
	lh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lh {
		goto a6
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = li
	if li != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a6:
	lj = 292
	el = 0
	db = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[157])))
	yO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[103])))
	yP = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[55])))
	yQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[158])))
	at = Fn8878(m, db+851136, el, yN, el, yO, yP, yQ)
	a = m.M
	if at == el {
		S = lj
		T = o
		U = el
		goto j
	}
	yR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	yS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	yT = m.G9
	yU = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[159])))
	if yS != yT {
		goto dF
	}
	yV = m.Env.PyDict_SetItem(m, o, lk, at)
	a = m.M
	ll = yV
dG:
	lm = 0
	if ll < lm {
		d = lj
		e = o
		f = lm
		g = at
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ln {
		goto a7
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lo
	if lo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a7:
	lp = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[58])))
	yY = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[144])))
	lq = 273
	yZ = m.G8
	a5 = Fn8890(m, yZ, yY, yX, o)
	a = m.M
	if a5 == 0 {
		P = lq
		Q = o
		goto h
	}
	y0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	lr = 0
	ls = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[55])))
	y2 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[144])))
	y3 = m.Env.PyDict_SetItem(m, y1, y2, a5)
	a = m.M
	if y3 < lr {
		d = lq
		e = o
		f = lr
		g = a5
		goto b
	}
	lt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lt {
		goto a8
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lu
	if lu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a8:
	lv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lv {
		goto a9
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lw
	if lw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a9:
	lx = 295
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[144])))
	dc = Fn8879(m, y5)
	a = m.M
	if dc == 0 {
		c = lx
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ca = Fn8882(m, dc, b+68, -2147483648)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ly {
		goto ba
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lz
	if lz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ba:
	if ca == 0 {
		c = lx
		goto a
	}
	lA = 0
	lB = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[55])))
	y7 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[82])))
	y8 = m.Env.PyDict_SetItem(m, y6, y7, ca)
	a = m.M
	if lA <= y8 {
		goto dH
	}
	d = 295
	e = ca
	f = lA
	g = 0
	goto b
dD:
	yM = m.Env.PyObject_SetItem(m, o, le, as)
	a = m.M
	lf = yM
	goto dE
dF:
	yW = m.Env.PyObject_SetItem(m, o, lk, at)
	a = m.M
	ll = yW
	goto dG
dH:
	lC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lC {
		goto bb
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lD
	if lD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bb:
	fu = 0
	dd = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[160])))
	za = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[103])))
	zb = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[55])))
	zc = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[161])))
	a6 = Fn8878(m, dd+851152, fu, y9, fu, za, zb, zc)
	a = m.M
	if a6 == 0 {
		c = 297
		goto a
	}
	zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	lE = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[55])))
	zf = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[160])))
	zg = m.Env.PyDict_SetItem(m, ze, zf, a6)
	a = m.M
	if !(0 <= zg) {
		d = 297
		e = a6
		f = fu
		g = 0
		goto b
	}
	lF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lF {
		goto bc
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lG
	if lG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bc:
	fv = 0
	de = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[162])))
	zi = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[103])))
	zj = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[55])))
	zk = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[163])))
	a7 = Fn8878(m, de+851168, fv, zh, fv, zi, zj, zk)
	a = m.M
	if a7 == 0 {
		c = 313
		goto a
	}
	zl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	lH = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[55])))
	zn = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[162])))
	zo = m.Env.PyDict_SetItem(m, zm, zn, a7)
	a = m.M
	if !(0 <= zo) {
		d = 313
		e = a7
		f = fv
		g = 0
		goto b
	}
	lI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lI {
		goto bd
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lJ
	if lJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bd:
	fw = 0
	df = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[164])))
	zq = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[103])))
	zr = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[55])))
	zs = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[165])))
	a8 = Fn8878(m, df+851184, fw, zp, fw, zq, zr, zs)
	a = m.M
	if a8 == 0 {
		c = 359
		goto a
	}
	zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	lK = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[55])))
	zv = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[164])))
	zw = m.Env.PyDict_SetItem(m, zu, zv, a8)
	a = m.M
	if !(0 <= zw) {
		d = 359
		e = a8
		f = fw
		g = 0
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lL {
		goto be
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lM
	if lM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
be:
	em = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[58])))
	lN = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[77])))
	zy = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[103])))
	zz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[166])))
	h = Fn8887(m, 0, zx, lN, lN, zy, zz)
	a = m.M
	if h == 0 {
		c = 369
		goto a
	}
	zA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zB = m.G9
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[167])))
	lQ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[147])))
	if zA != zB {
		goto dI
	}
	zC = m.Env.PyDict_SetItem(m, h, lQ, lP)
	a = m.M
	lR = zC
dJ:
	fx = 0
	if fx <= lR {
		goto dK
	}
	d = 374
	e = h
	f = fx
	g = 0
	goto b
dI:
	zD = m.Env.PyObject_SetItem(m, h, lQ, lP)
	a = m.M
	lR = zD
	goto dJ
dK:
	lS = 377
	zE = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[162])))
	cb = Fn8879(m, zF)
	a = m.M
	if cb == 0 {
		S = lS
		T = h
		U = fx
		goto j
	}
	lT = 0
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[153])))
	zI = Fn8889(m, h, zH, cb)
	a = m.M
	if !(lT <= zI) {
		d = lS
		e = h
		f = cb
		g = lT
		goto b
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lU {
		goto bf
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = lV
	if lV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bf:
	dg = 378
	en = 0
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[90])))
	dh = Fn8879(m, zK)
	a = m.M
	if dh == en {
		L = dg
		N = h
		O = en
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cc = Fn8882(m, dh, b+68, -2147483648)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lW {
		goto bg
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lX
	if lX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bg:
	if cc == 0 {
		L = dg
		N = h
		O = en
		goto i
	}
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[164])))
	di = Fn8879(m, zM)
	a = m.M
	if di == 0 {
		af = dg
		ag = h
		ah = en
		ai = cc
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	a9 = Fn8882(m, cc, b+68, -2147483647)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lY {
		goto bh
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lZ
	if lZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bh:
	l1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < l1 {
		goto bi
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = l2
	if l2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bi:
	if a9 == 0 {
		P = dg
		Q = h
		goto h
	}
	zN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zO = m.G9
	zP = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[156])))
	if zN != zO {
		goto dL
	}
	zQ = m.Env.PyDict_SetItem(m, h, l3, a9)
	a = m.M
	l4 = zQ
dM:
	l5 = 0
	if l5 <= l4 {
		goto dN
	}
	d = dg
	e = h
	f = a9
	g = l5
	goto b
dL:
	zR = m.Env.PyObject_SetItem(m, h, l3, a9)
	a = m.M
	l4 = zR
	goto dM
dN:
	l6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < l6 {
		goto bj
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = l7
	if l7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bj:
	l8 = 380
	eo = 0
	dj = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[168])))
	zT = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[103])))
	zU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[55])))
	zV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[169])))
	au = Fn8878(m, dj+851200, eo, zS, eo, zT, zU, zV)
	a = m.M
	if au == eo {
		L = l8
		N = h
		O = eo
		goto i
	}
	zW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	zX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zY = m.G9
	zZ = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[170])))
	if zX != zY {
		goto dO
	}
	z0 = m.Env.PyDict_SetItem(m, h, l9, au)
	a = m.M
	ma = z0
dP:
	mb = 0
	if mb <= ma {
		goto dQ
	}
	d = l8
	e = h
	f = au
	g = mb
	goto b
dO:
	z1 = m.Env.PyObject_SetItem(m, h, l9, au)
	a = m.M
	ma = z1
	goto dP
dQ:
	mc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mc {
		goto bk
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = md
	if md != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bk:
	me = 395
	ep = 0
	dk = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[171])))
	z3 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[103])))
	z4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[55])))
	z5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[172])))
	aa = Fn8878(m, dk+851216, ep, z2, ep, z3, z4, z5)
	a = m.M
	if aa == ep {
		L = me
		N = h
		O = ep
		goto i
	}
	z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	z7 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = fy
	mf = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mf {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = mf + 1
dR:
	z8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z9 = m.G9
	Aa = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(Aa)+uint32(_consts[174])))
	if z8 != z9 {
		goto dS
	}
	Ab = m.Env.PyDict_SetItem(m, h, mg, aa)
	a = m.M
	mh = Ab
dT:
	mi = 0
	if mi <= mh {
		goto dU
	}
	d = me
	e = h
	f = aa
	g = mi
	goto b
dS:
	Ac = m.Env.PyObject_SetItem(m, h, mg, aa)
	a = m.M
	mh = Ac
	goto dT
dU:
	mj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mj {
		goto bl
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mk
	if mk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bl:
	ml = 400
	eq = 0
	dl = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[175])))
	Ae = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[103])))
	Af = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[55])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[176])))
	av = Fn8878(m, dl+851232, eq, Ad, eq, Ae, Af, Ag)
	a = m.M
	if av == eq {
		L = ml
		N = h
		O = eq
		goto i
	}
	Ah = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	Ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Aj = m.G9
	Ak = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[159])))
	if Ai != Aj {
		goto dV
	}
	Al = m.Env.PyDict_SetItem(m, h, mm, av)
	a = m.M
	mn = Al
dW:
	mo = 0
	if mo <= mn {
		goto dX
	}
	d = ml
	e = h
	f = av
	g = mo
	goto b
dV:
	Am = m.Env.PyObject_SetItem(m, h, mm, av)
	a = m.M
	mn = Am
	goto dW
dX:
	mp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mp {
		goto bm
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = mq
	if mq != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bm:
	mr = 404
	er = 0
	dm = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[177])))
	Ao = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[103])))
	Ap = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[55])))
	Aq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[178])))
	aw = Fn8878(m, dm+851248, er, An, er, Ao, Ap, Aq)
	a = m.M
	if aw == er {
		L = mr
		N = h
		O = er
		goto i
	}
	Ar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	As = *(*int32)(unsafe.Add(a, uint32(h)+4))
	At = m.G9
	Au = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[179])))
	if As != At {
		goto dY
	}
	Av = m.Env.PyDict_SetItem(m, h, ms, aw)
	a = m.M
	mt = Av
dZ:
	mu = 0
	if mu <= mt {
		goto d0
	}
	d = mr
	e = h
	f = aw
	g = mu
	goto b
dY:
	Aw = m.Env.PyObject_SetItem(m, h, ms, aw)
	a = m.M
	mt = Aw
	goto dZ
d0:
	mv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mv {
		goto bn
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mw
	if mw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bn:
	fz = 434
	fA = 0
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[97])))
	cd = Fn8879(m, Ay)
	a = m.M
	if cd == fA {
		L = fz
		N = h
		O = fA
		goto i
	}
	ba = Fn8888(m, cd)
	a = m.M
	if ba == 0 {
		d = fz
		e = h
		f = cd
		g = fA
		goto b
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mx {
		goto bo
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = my
	if my != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bo:
	Az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	AA = m.G9
	AB = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[180])))
	if Az != AA {
		goto d1
	}
	AC = m.Env.PyDict_SetItem(m, h, mz, ba)
	a = m.M
	mA = AC
d2:
	mB = 0
	if mA < mB {
		af = fz
		ag = h
		ah = mB
		ai = ba
		goto k
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mC {
		goto bp
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mD
	if mD != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bp:
	mE = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[58])))
	AF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[77])))
	mF = 369
	AG = m.G8
	bb = Fn8890(m, AG, AF, AE, h)
	a = m.M
	if bb == 0 {
		P = mF
		Q = h
		goto h
	}
	AH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	mG = 0
	mH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[55])))
	AJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[77])))
	AK = m.Env.PyDict_SetItem(m, AI, AJ, bb)
	a = m.M
	if AK < mG {
		af = mF
		ag = h
		ah = mG
		ai = bb
		goto k
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mI {
		goto bq
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mJ
	if mJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bq:
	mK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mK {
		goto br
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mL
	if mL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
br:
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8883(m, ce, b+52, b+56, b+60)
	a = m.M
	es = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AL
	AM = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = AM
	AN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AN
	fB = 0
	AO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[138])))
	ax = Fn8876(m, AO, b+64, 3)
	a = m.M
	if ax == fB {
		ci = fB
		goto n
	}
	fC = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[144])))
	mN = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[82])))
	mO = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[77])))
	cf = Fn8877(m, ax, mO)
	a = m.M
	if cf == 0 {
		ci = fB
		goto n
	}
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[55])))
	AR = m.Env.PyDict_SetItem(m, AQ, mO, cf)
	a = m.M
	if 0 <= AR {
		goto d3
	}
	ci = cf
	goto n
d1:
	AD = m.Env.PyObject_SetItem(m, h, mz, ba)
	a = m.M
	mA = AD
	goto d2
d3:
	mP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mP {
		goto bs
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = mQ
	if mQ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bs:
	cg = Fn8877(m, ax, mN)
	a = m.M
	if cg == 0 {
		goto aY
	}
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[55])))
	AU = m.Env.PyDict_SetItem(m, AT, mN, cg)
	a = m.M
	if AU < 0 {
		ci = cg
		goto n
	}
	mR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mR {
		goto bt
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mS
	if mS != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bt:
	ch = Fn8877(m, ax, mM)
	a = m.M
	if ch == 0 {
		goto aY
	}
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[55])))
	AX = m.Env.PyDict_SetItem(m, AW, mM, ch)
	a = m.M
	if AX < 0 {
		ci = ch
		goto n
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mT {
		goto bu
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mU
	if mU != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bu:
	mV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mV {
		goto bv
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mW
	if mW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bv:
	AY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8853(m, AY)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fD
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8853(m, AZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fD
	A0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8853(m, A0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fD
	goto aX
dt:
	m2 = 450
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[162])))
	cj = Fn8879(m, Be)
	a = m.M
	if cj == 0 {
		L = m2
		N = n
		O = m0
		goto i
	}
	m3 = 0
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[153])))
	Bh = Fn8889(m, n, Bg, cj)
	a = m.M
	if Bh < m3 {
		af = m2
		ag = n
		ah = m3
		ai = cj
		goto k
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < m4 {
		goto bw
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = m5
	if m5 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bw:
	m6 = 451
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[164])))
	bc = Fn8879(m, Bj)
	a = m.M
	if bc == 0 {
		P = m6
		Q = n
		goto h
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Bl = m.G9
	Bm = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[156])))
	if Bk != Bl {
		goto d4
	}
	Bn = m.Env.PyDict_SetItem(m, n, m7, bc)
	a = m.M
	m8 = Bn
d5:
	m9 = 0
	if m8 < m9 {
		af = m6
		ag = n
		ah = m9
		ai = bc
		goto k
	}
	na = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < na {
		goto bx
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nb
	if nb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bx:
	nc = 453
	ev = 0
	dn = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[181])))
	Bq = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[103])))
	Br = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[55])))
	Bs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[182])))
	ay = Fn8878(m, dn+851264, ev, Bp, ev, Bq, Br, Bs)
	a = m.M
	if ay == ev {
		L = nc
		N = n
		O = ev
		goto i
	}
	Bt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	Bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Bv = m.G9
	Bw = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[183])))
	if Bu != Bv {
		goto d6
	}
	Bx = m.Env.PyDict_SetItem(m, n, nd, ay)
	a = m.M
	ne = Bx
d7:
	nf = 0
	if ne < nf {
		af = nc
		ag = n
		ah = nf
		ai = ay
		goto k
	}
	ng = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ng {
		goto by
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nh
	if nh != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
by:
	ni = 472
	ew = 0
	do = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[184])))
	BA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[103])))
	BB = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[55])))
	BC = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[185])))
	ab = Fn8878(m, do+851280, ew, Bz, ew, BA, BB, BC)
	a = m.M
	if ab == ew {
		L = ni
		N = n
		O = ew
		goto i
	}
	BD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	BE = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = fE
	nj = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nj {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = nj + 1
d8:
	BF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	BG = m.G9
	BH = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[174])))
	if BF != BG {
		goto d9
	}
	BI = m.Env.PyDict_SetItem(m, n, nk, ab)
	a = m.M
	nl = BI
ea:
	nm = 0
	if nl < nm {
		af = ni
		ag = n
		ah = nm
		ai = ab
		goto k
	}
	nn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nn {
		goto bz
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = no
	if no != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bz:
	fF = 491
	ex = 0
	dp = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[186])))
	BL = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[103])))
	BM = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[55])))
	BN = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[187])))
	ck = Fn8878(m, dp+851296, ex, BK, ex, BL, BM, BN)
	a = m.M
	if ck == ex {
		L = fF
		N = n
		O = ex
		goto i
	}
	BO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = np
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[188])))
	bd = Fn8882(m, BQ, b+68, -2147483647)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nq {
		goto bA
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = nr
	if nr != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bA:
	if bd == 0 {
		L = fF
		N = n
		O = np
		goto i
	}
	BR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	BS = m.G9
	BT = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[189])))
	if BR != BS {
		goto eb
	}
	BU = m.Env.PyDict_SetItem(m, n, ns, bd)
	a = m.M
	nt = BU
ec:
	nu = 0
	if nt < nu {
		af = fF
		ag = n
		ah = nu
		ai = bd
		goto k
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nv {
		goto bB
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nw
	if nw != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bB:
	fG = 495
	fH = 0
	BW = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[97])))
	cl = Fn8879(m, BX)
	a = m.M
	if cl == fH {
		L = fG
		N = n
		O = fH
		goto i
	}
	be = Fn8888(m, cl)
	a = m.M
	if be == 0 {
		af = fG
		ag = n
		ah = fH
		ai = cl
		goto k
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nx {
		goto bC
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ny
	if ny != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bC:
	BY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	BZ = m.G9
	B0 = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[180])))
	if BY != BZ {
		goto ed
	}
	B1 = m.Env.PyDict_SetItem(m, n, nz, be)
	a = m.M
	nA = B1
ee:
	nB = 0
	if nA < nB {
		rl = fG
		rm = nB
		rn = be
		goto J
	}
	nC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nC {
		goto bD
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nD
	if nD != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bD:
	nE = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[58])))
	B4 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[78])))
	nF = 443
	B5 = m.G8
	bf = Fn8890(m, B5, B4, B3, n)
	a = m.M
	if bf == 0 {
		P = nF
		Q = n
		goto h
	}
	B6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	nG = 0
	nH = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[55])))
	B8 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[78])))
	B9 = m.Env.PyDict_SetItem(m, B7, B8, bf)
	a = m.M
	if B9 < nG {
		rl = nF
		rm = nG
		rn = bf
		goto J
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nI {
		goto bE
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nJ
	if nJ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bE:
	nK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nK {
		goto bF
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nL
	if nL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bF:
	fI = 0
	dq = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[190])))
	Cb = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[103])))
	Cc = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[55])))
	Cd = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[191])))
	bg = Fn8878(m, dq+851312, fI, Ca, fI, Cb, Cc, Cd)
	a = m.M
	if bg != 0 {
		goto ef
	}
	c = 500
	goto a
d4:
	Bo = m.Env.PyObject_SetItem(m, n, m7, bc)
	a = m.M
	m8 = Bo
	goto d5
d6:
	By = m.Env.PyObject_SetItem(m, n, nd, ay)
	a = m.M
	ne = By
	goto d7
d9:
	BJ = m.Env.PyObject_SetItem(m, n, nk, ab)
	a = m.M
	nl = BJ
	goto ea
eb:
	BV = m.Env.PyObject_SetItem(m, n, ns, bd)
	a = m.M
	nt = BV
	goto ec
ed:
	B2 = m.Env.PyObject_SetItem(m, n, nz, be)
	a = m.M
	nA = B2
	goto ee
ef:
	Ce = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	nM = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[55])))
	Cg = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[190])))
	Ch = m.Env.PyDict_SetItem(m, Cf, Cg, bg)
	a = m.M
	if !(0 <= Ch) {
		d = 500
		e = bg
		f = fI
		g = 0
		goto b
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nN {
		goto bG
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nO
	if nO != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bG:
	fJ = 0
	dr = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[192])))
	Cj = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[103])))
	Ck = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[55])))
	Cl = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[193])))
	bh = Fn8878(m, dr+851328, fJ, Ci, fJ, Cj, Ck, Cl)
	a = m.M
	if bh == 0 {
		c = 505
		goto a
	}
	Cm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	nP = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[55])))
	Co = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[192])))
	Cp = m.Env.PyDict_SetItem(m, Cn, Co, bh)
	a = m.M
	if !(0 <= Cp) {
		d = 505
		e = bh
		f = fJ
		g = 0
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nQ {
		goto bH
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nR
	if nR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bH:
	Cq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[86])))
	cm = Fn8879(m, Cr)
	a = m.M
	if cm == 0 {
		c = 520
		goto a
	}
	nS = 0
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[194])))
	cn = Fn8891(m, cm, Ct, nS)
	a = m.M
	if cn == 0 {
		d = 520
		e = cm
		f = nS
		g = 0
		goto b
	}
	nT = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nT {
		goto bI
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = nU
	if nU != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bI:
	nV = 0
	nW = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[55])))
	Cv = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[195])))
	Cw = m.Env.PyDict_SetItem(m, Cu, Cv, cn)
	a = m.M
	if !(nV <= Cw) {
		i = 520
		j = nV
		k = cn
		goto c
	}
	nX = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nX {
		goto bJ
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nY
	if nY != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bJ:
	ey = 0
	ds = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[196])))
	Cy = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[103])))
	Cz = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[55])))
	CA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[197])))
	B = Fn8878(m, ds+851344, ey, Cx, ey, Cy, Cz, CA)
	a = m.M
	if B == 0 {
		c = 522
		goto a
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	CC = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[198])))
	nZ = m.Env.PyObject_CallObject(m, CD, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = nZ
	if nZ == 0 {
		i = 522
		j = ey
		k = B
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	CE = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[199])))
	co = Fn8882(m, CF, b+68, -2147483648)
	a = m.M
	if co == 0 {
		i = 523
		j = ey
		k = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	n0 = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if n0 == 0 {
		n1 = 0
		ro = 523
		rp = co
		rq = n1
		rr = n1
		rs = B
		goto I
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < n2 {
		goto bK
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = n3
	if n3 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bK:
	CG = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(CG)+8)) = n0
	n4 = 0
	cp = m.Env.PySet_New(m, n4)
	a = m.M
	if cp == 0 {
		i = 524
		j = n4
		k = B
		goto c
	}
	n5 = 0
	n6 = 524
	CH = m.G27
	CI = m.Env.PySet_Add(m, cp, CH)
	a = m.M
	if !(n5 <= CI) {
		u = n6
		v = n5
		w = 0
		x = cp
		y = B
		goto f
	}
	n7 = 0
	CJ = m.G33
	CK = m.Env.PySet_Add(m, cp, CJ)
	a = m.M
	if !(n7 <= CK) {
		u = n6
		v = n7
		w = 0
		x = cp
		y = B
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = cp
	CL = m.G13
	n8 = *(*int32)(unsafe.Add(a, uint32(CL)))
	if 1073741823 < n8 {
		goto eg
	}
	CM = m.G13
	*(*int32)(unsafe.Add(a, uint32(CM))) = n8 + 1
eg:
	CN = m.G13
	*(*int32)(unsafe.Add(a, uint32(fK)+16)) = CN
	CO = m.G8
	n9 = *(*int32)(unsafe.Add(a, uint32(CO)))
	if 1073741823 < n9 {
		goto eh
	}
	CP = m.G8
	*(*int32)(unsafe.Add(a, uint32(CP))) = n9 + 1
eh:
	CQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(fK)+20)) = CQ
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[200])))
	oa = Fn8892(m, CS)
	a = m.M
	if oa == 0 {
		i = 525
		j = 0
		k = B
		goto c
	}
	CT = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(CT)+24)) = oa
	CU = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = CU + 5048
	ob = 0
	oc = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[55])))
	CW = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[196])))
	CX = m.Env.PyDict_SetItem(m, CV, CW, B)
	a = m.M
	if !(ob <= CX) {
		i = 522
		j = ob
		k = B
		goto c
	}
	od = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < od {
		goto bL
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oe
	if oe != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bL:
	dt = m.G1
	of = 0
	CY = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[75])))
	CZ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[103])))
	C0 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[55])))
	C1 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[201])))
	az = Fn8878(m, dt+851360, of, CY, of, CZ, C0, C1)
	a = m.M
	if az == 0 {
		c = 555
		goto a
	}
	C2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	C3 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = fL
	og = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < og {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = og + 1
ei:
	oh = 0
	oi = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[55])))
	C5 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[75])))
	C6 = m.Env.PyDict_SetItem(m, C4, C5, az)
	a = m.M
	if !(oh <= C6) {
		i = 555
		j = oh
		k = az
		goto c
	}
	oj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oj {
		goto bM
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ok
	if ok != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bM:
	fM = 0
	du = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[203])))
	C8 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[103])))
	C9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[55])))
	Da = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[204])))
	bi = Fn8878(m, du+851376, fM, C7, fM, C8, C9, Da)
	a = m.M
	if bi == 0 {
		c = 604
		goto a
	}
	Db = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	ol = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[55])))
	Dd = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[203])))
	De = m.Env.PyDict_SetItem(m, Dc, Dd, bi)
	a = m.M
	if !(0 <= De) {
		i = 604
		j = fM
		k = bi
		goto c
	}
	om = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < om {
		goto bN
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = on
	if on != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bN:
	cq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8883(m, cq, b+60, b+56, b+52)
	a = m.M
	oo = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Df
	fN = 0
	Dg = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[138])))
	cr = Fn8876(m, Dg, b+64, 1)
	a = m.M
	if cr == fN {
		fO = fN
		goto bO
	}
	Dh = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[203])))
	cs = Fn8877(m, cr, op)
	a = m.M
	if cs == 0 {
		fO = fN
		goto bO
	}
	Di = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[55])))
	Dk = m.Env.PyDict_SetItem(m, Dj, op, cs)
	a = m.M
	if 0 <= Dk {
		goto ej
	}
	fO = cs
bO:
	Fn8853(m, fO)
	a = m.M
	Fn8853(m, cr)
	a = m.M
	Dl = m.G3
	Dm = *(*int32)(unsafe.Add(a, uint32(Dl)))
	Dn = Fn8884(m, cq, Dm)
	a = m.M
	if Dn == 0 {
		goto dr
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cq)+88))
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+88)) = oq
	if ez == oq {
		goto v
	}
	or = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < or {
		goto v
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = os
	if os != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
v:
	Do = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8885(m, cq, Do, Dp, Dq)
	a = m.M
ek:
	fQ = 0
	dv = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[73])))
	Dv = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[103])))
	Dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[55])))
	Dx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[205])))
	bj = Fn8878(m, dv+851392, fQ, Du, fQ, Dv, Dw, Dx)
	a = m.M
	if bj != 0 {
		goto el
	}
	c = 747
	goto a
ej:
	ot = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ot {
		goto bP
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ou
	if ou != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bP:
	ov = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ov {
		goto bQ
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ow
	if ow != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bQ:
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8853(m, Dr)
	a = m.M
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fP
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8853(m, Ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fP
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8853(m, Dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	goto ek
el:
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	ox = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[55])))
	DA = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[73])))
	DB = m.Env.PyDict_SetItem(m, Dz, DA, bj)
	a = m.M
	if !(0 <= DB) {
		i = 747
		j = fQ
		k = bj
		goto c
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oy {
		goto bR
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = oz
	if oz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bR:
	fR = 0
	dw = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[206])))
	DD = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[103])))
	DE = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[55])))
	DF = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[207])))
	bk = Fn8878(m, dw+851408, fR, DC, fR, DD, DE, DF)
	a = m.M
	if bk == 0 {
		c = 756
		goto a
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	oA = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[55])))
	DI = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[206])))
	DJ = m.Env.PyDict_SetItem(m, DH, DI, bk)
	a = m.M
	if !(0 <= DJ) {
		i = 756
		j = fR
		k = bk
		goto c
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oB {
		goto bS
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oC
	if oC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bS:
	dx = m.G1
	oD = 0
	DK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[208])))
	DL = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[103])))
	DM = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[55])))
	DN = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[209])))
	aA = Fn8878(m, dx+851424, oD, DK, oD, DL, DM, DN)
	a = m.M
	if aA == 0 {
		c = 783
		goto a
	}
	DO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	DP = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = fS
	oE = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < oE {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = oE + 1
em:
	oF = 0
	oG = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[55])))
	DR = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[208])))
	DS = m.Env.PyDict_SetItem(m, DQ, DR, aA)
	a = m.M
	if !(oF <= DS) {
		i = 783
		j = oF
		k = aA
		goto c
	}
	oH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oH {
		goto bT
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oI
	if oI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bT:
	fT = 0
	dy = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[210])))
	DU = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[103])))
	DV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[55])))
	DW = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[211])))
	bl = Fn8878(m, dy+851440, fT, DT, fT, DU, DV, DW)
	a = m.M
	if bl == 0 {
		c = 828
		goto a
	}
	DX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	oJ = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[55])))
	DZ = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[210])))
	D0 = m.Env.PyDict_SetItem(m, DY, DZ, bl)
	a = m.M
	if !(0 <= D0) {
		i = 828
		j = fT
		k = bl
		goto c
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oK {
		goto bU
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oL
	if oL != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bU:
	fU = 0
	dz = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[212])))
	D2 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[103])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[55])))
	D4 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[213])))
	bm = Fn8878(m, dz+851456, fU, D1, fU, D2, D3, D4)
	a = m.M
	if bm == 0 {
		c = 870
		goto a
	}
	D5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	oM = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[55])))
	D7 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[212])))
	D8 = m.Env.PyDict_SetItem(m, D6, D7, bm)
	a = m.M
	if !(0 <= D8) {
		i = 870
		j = fU
		k = bm
		goto c
	}
	oN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oN {
		goto bV
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oO
	if oO != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bV:
	fV = 0
	dA = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[79])))
	Ea = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[103])))
	Eb = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[55])))
	Ec = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[214])))
	bn = Fn8878(m, dA+851472, fV, D9, fV, Ea, Eb, Ec)
	a = m.M
	if bn == 0 {
		c = 896
		goto a
	}
	Ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	oP = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[55])))
	Ef = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[79])))
	Eg = m.Env.PyDict_SetItem(m, Ee, Ef, bn)
	a = m.M
	if !(0 <= Eg) {
		i = 896
		j = fV
		k = bn
		goto c
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oQ {
		goto bW
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oR
	if oR != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bW:
	oS = 0
	eA = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[58])))
	oT = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[80])))
	Ei = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[103])))
	Ej = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[215])))
	p = Fn8887(m, oS, Eh, oT, oT, Ei, Ej)
	a = m.M
	if p == 0 {
		c = 1016
		goto a
	}
	dB = m.G1
	oU = 0
	Ek = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[216])))
	El = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[103])))
	Em = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[55])))
	En = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[217])))
	aB = Fn8878(m, dB+851488, oU, Ek, oU, El, Em, En)
	a = m.M
	if aB == 0 {
		i = 1023
		j = oS
		k = p
		goto c
	}
	Eo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	Ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Eq = m.G9
	Er = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[218])))
	if Ep != Eq {
		goto en
	}
	Es = m.Env.PyDict_SetItem(m, p, oV, aB)
	a = m.M
	oW = Es
eo:
	oX = 0
	if oX <= oW {
		goto ep
	}
	u = 1023
	v = oX
	w = 0
	x = aB
	y = p
	goto f
en:
	Et = m.Env.PyObject_SetItem(m, p, oV, aB)
	a = m.M
	oW = Et
	goto eo
ep:
	oY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < oY {
		goto bX
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = oZ
	if oZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bX:
	fW = 0
	dC = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[219])))
	Ev = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[103])))
	Ew = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[55])))
	Ex = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[220])))
	ac = Fn8878(m, dC+851504, fW, Eu, fW, Ev, Ew, Ex)
	a = m.M
	if ac == 0 {
		i = 1030
		j = fW
		k = p
		goto c
	}
	Ey = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	Ez = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = fX
	o0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < o0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = o0 + 1
eq:
	EA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EB = m.G9
	EC = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[221])))
	if EA != EB {
		goto er
	}
	ED = m.Env.PyDict_SetItem(m, p, o1, ac)
	a = m.M
	o2 = ED
es:
	o3 = 0
	if o3 <= o2 {
		goto et
	}
	u = 1030
	v = o3
	w = 0
	x = ac
	y = p
	goto f
er:
	EE = m.Env.PyObject_SetItem(m, p, o1, ac)
	a = m.M
	o2 = EE
	goto es
et:
	o4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < o4 {
		goto bY
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = o5
	if o5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bY:
	fY = 0
	dD = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[222])))
	EG = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[103])))
	EH = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[55])))
	EI = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[223])))
	ad = Fn8878(m, dD+851520, fY, EF, fY, EG, EH, EI)
	a = m.M
	if ad == 0 {
		i = 1037
		j = fY
		k = p
		goto c
	}
	EJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	EK = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = fZ
	o6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < o6 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = o6 + 1
eu:
	EL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EM = m.G9
	EN = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[174])))
	if EL != EM {
		goto ev
	}
	EO = m.Env.PyDict_SetItem(m, p, o7, ad)
	a = m.M
	o8 = EO
ew:
	o9 = 0
	if o9 <= o8 {
		goto ex
	}
	u = 1037
	v = o9
	w = 0
	x = ad
	y = p
	goto f
ev:
	EP = m.Env.PyObject_SetItem(m, p, o7, ad)
	a = m.M
	o8 = EP
	goto ew
ex:
	pa = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pa {
		goto bZ
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pb
	if pb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bZ:
	pc = 1040
	eB = 0
	dE = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[224])))
	ER = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[103])))
	ES = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[55])))
	ET = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[225])))
	ct = Fn8878(m, dE+851536, eB, EQ, eB, ER, ES, ET)
	a = m.M
	if ct == eB {
		i = pc
		j = eB
		k = p
		goto c
	}
	EU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	pd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pd
	EV = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[188])))
	bo = Fn8882(m, EW, b+68, -2147483647)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < pe {
		goto b0
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = pf
	if pf != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
b0:
	if bo == 0 {
		i = pc
		j = pd
		k = p
		goto c
	}
	EX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	EY = m.G9
	EZ = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[189])))
	if EX != EY {
		goto ey
	}
	E0 = m.Env.PyDict_SetItem(m, p, pg, bo)
	a = m.M
	ph = E0
ez:
	pi = 0
	if pi <= ph {
		goto eA
	}
	u = 1040
	v = pi
	w = 0
	x = bo
	y = p
	goto f
ey:
	E1 = m.Env.PyObject_SetItem(m, p, pg, bo)
	a = m.M
	ph = E1
	goto ez
eA:
	pj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pj {
		goto b1
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pk
	if pk != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b1:
	f0 = 0
	dF = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[226])))
	E3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[103])))
	E4 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[55])))
	E5 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[227])))
	aC = Fn8878(m, dF+851552, f0, E2, f0, E3, E4, E5)
	a = m.M
	if aC == 0 {
		i = 1044
		j = f0
		k = p
		goto c
	}
	E6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	E7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E8 = m.G9
	E9 = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[156])))
	if E7 != E8 {
		goto eB
	}
	Fa = m.Env.PyDict_SetItem(m, p, pl, aC)
	a = m.M
	pm = Fa
eC:
	pn = 0
	if pn <= pm {
		goto eD
	}
	u = 1044
	v = pn
	w = 0
	x = aC
	y = p
	goto f
eB:
	Fb = m.Env.PyObject_SetItem(m, p, pl, aC)
	a = m.M
	pm = Fb
	goto eC
eD:
	po = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < po {
		goto b2
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = pp
	if pp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b2:
	pq = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[58])))
	Fd = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[80])))
	Fe = m.G8
	bp = Fn8890(m, Fe, Fd, Fc, p)
	a = m.M
	if bp == 0 {
		i = 1016
		j = 0
		k = p
		goto c
	}
	Ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	pr = 0
	ps = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[55])))
	Fh = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[80])))
	Fi = m.Env.PyDict_SetItem(m, Fg, Fh, bp)
	a = m.M
	if !(pr <= Fi) {
		u = 1016
		v = pr
		w = 0
		x = bp
		y = p
		goto f
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pt {
		goto b3
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pu
	if pu != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b3:
	pv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pv {
		goto b4
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pw
	if pw != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b4:
	f1 = 0
	f2 = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[58])))
	px = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[228])))
	Fk = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[103])))
	l = Fn8887(m, f1, Fj, px, px, Fk, f1)
	a = m.M
	if l == 0 {
		c = 1054
		goto a
	}
	dG = m.G1
	py = 0
	Fl = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[229])))
	Fm = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[103])))
	Fn = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[55])))
	Fo = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[230])))
	aD = Fn8878(m, dG+851568, py, Fl, py, Fm, Fn, Fo)
	a = m.M
	if aD == 0 {
		i = 1055
		j = f1
		k = l
		goto c
	}
	Fp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	Fq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fr = m.G9
	Fs = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[218])))
	if Fq != Fr {
		goto eE
	}
	Ft = m.Env.PyDict_SetItem(m, l, pz, aD)
	a = m.M
	pA = Ft
eF:
	pB = 0
	if pB <= pA {
		goto eG
	}
	u = 1055
	v = pB
	w = 0
	x = aD
	y = l
	goto f
eE:
	Fu = m.Env.PyObject_SetItem(m, l, pz, aD)
	a = m.M
	pA = Fu
	goto eF
eG:
	pC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < pC {
		goto b5
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = pD
	if pD != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b5:
	f3 = 0
	dH = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[231])))
	Fw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[103])))
	Fx = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[55])))
	Fy = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[232])))
	aE = Fn8878(m, dH+851584, f3, Fv, f3, Fw, Fx, Fy)
	a = m.M
	if aE == 0 {
		i = 1077
		j = f3
		k = l
		goto c
	}
	Fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	FA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	FB = m.G9
	FC = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[156])))
	if FA != FB {
		goto eH
	}
	FD = m.Env.PyDict_SetItem(m, l, pE, aE)
	a = m.M
	pF = FD
eI:
	pG = 0
	if pG <= pF {
		goto eJ
	}
	u = 1077
	v = pG
	w = 0
	x = aE
	y = l
	goto f
eH:
	FE = m.Env.PyObject_SetItem(m, l, pE, aE)
	a = m.M
	pF = FE
	goto eI
eJ:
	pH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pH {
		goto b6
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pI
	if pI != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b6:
	f4 = 0
	dI = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[233])))
	FG = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[103])))
	FH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[55])))
	FI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[234])))
	aF = Fn8878(m, dI+851600, f4, FF, f4, FG, FH, FI)
	a = m.M
	if aF == 0 {
		i = 1090
		j = f4
		k = l
		goto c
	}
	FJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	FK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	FL = m.G9
	FM = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[170])))
	if FK != FL {
		goto eK
	}
	FN = m.Env.PyDict_SetItem(m, l, pJ, aF)
	a = m.M
	pK = FN
eL:
	pL = 0
	if pL <= pK {
		goto eM
	}
	u = 1090
	v = pL
	w = 0
	x = aF
	y = l
	goto f
eK:
	FO = m.Env.PyObject_SetItem(m, l, pJ, aF)
	a = m.M
	pK = FO
	goto eL
eM:
	pM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pM {
		goto b7
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = pN
	if pN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b7:
	f5 = 0
	dJ = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[235])))
	FQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[103])))
	FR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[55])))
	FS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[236])))
	aG = Fn8878(m, dJ+851616, f5, FP, f5, FQ, FR, FS)
	a = m.M
	if aG == 0 {
		i = 1114
		j = f5
		k = l
		goto c
	}
	FT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	FU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	FV = m.G9
	FW = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[237])))
	if FU != FV {
		goto eN
	}
	FX = m.Env.PyDict_SetItem(m, l, pO, aG)
	a = m.M
	pP = FX
eO:
	pQ = 0
	if pQ <= pP {
		goto eP
	}
	u = 1114
	v = pQ
	w = 0
	x = aG
	y = l
	goto f
eN:
	FY = m.Env.PyObject_SetItem(m, l, pO, aG)
	a = m.M
	pP = FY
	goto eO
eP:
	pR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < pR {
		goto b8
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = pS
	if pS != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
b8:
	pT = 1122
	eC = 0
	dK = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[238])))
	F0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[103])))
	F1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[55])))
	F2 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[239])))
	cu = Fn8878(m, dK+851632, eC, FZ, eC, F0, F1, F2)
	a = m.M
	if cu == eC {
		i = pT
		j = eC
		k = l
		goto c
	}
	F3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pU
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[188])))
	bq = Fn8882(m, F5, b+68, -2147483647)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pV {
		goto b9
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pW
	if pW != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
b9:
	if bq == 0 {
		i = pT
		j = pU
		k = l
		goto c
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F7 = m.G9
	F8 = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[240])))
	if F6 != F7 {
		goto eQ
	}
	F9 = m.Env.PyDict_SetItem(m, l, pX, bq)
	a = m.M
	pY = F9
eR:
	pZ = 0
	if pZ <= pY {
		goto eS
	}
	u = 1122
	v = pZ
	w = 0
	x = bq
	y = l
	goto f
eQ:
	Ga = m.Env.PyObject_SetItem(m, l, pX, bq)
	a = m.M
	pY = Ga
	goto eR
eS:
	p0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < p0 {
		goto ca
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = p1
	if p1 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ca:
	p2 = 1126
	eD = 0
	dL = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[241])))
	Gc = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[103])))
	Gd = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[55])))
	Ge = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[242])))
	cv = Fn8878(m, dL+851648, eD, Gb, eD, Gc, Gd, Ge)
	a = m.M
	if cv == eD {
		i = p2
		j = eD
		k = l
		goto c
	}
	Gf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p3
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[188])))
	br = Fn8882(m, Gh, b+68, -2147483647)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < p4 {
		goto cb
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = p5
	if p5 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cb:
	if br == 0 {
		i = p2
		j = p3
		k = l
		goto c
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Gj = m.G9
	Gk = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[221])))
	if Gi != Gj {
		goto eT
	}
	Gl = m.Env.PyDict_SetItem(m, l, p6, br)
	a = m.M
	p7 = Gl
eU:
	p8 = 0
	if p8 <= p7 {
		goto eV
	}
	u = 1126
	v = p8
	w = 0
	x = br
	y = l
	goto f
eT:
	Gm = m.Env.PyObject_SetItem(m, l, p6, br)
	a = m.M
	p7 = Gm
	goto eU
eV:
	p9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cc:
	qb = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[58])))
	Go = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[228])))
	Gp = m.G8
	bs = Fn8890(m, Gp, Go, Gn, l)
	a = m.M
	if bs == 0 {
		i = 1054
		j = 0
		k = l
		goto c
	}
	Gq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	qc = 0
	qd = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[55])))
	Gs = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[228])))
	Gt = m.Env.PyDict_SetItem(m, Gr, Gs, bs)
	a = m.M
	if !(qc <= Gt) {
		u = 1054
		v = qc
		w = 0
		x = bs
		y = l
		goto f
	}
	qe = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qe {
		goto cd
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qf
	if qf != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cd:
	qg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < qg {
		goto ce
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = qh
	if qh != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[199])))
	cw = Fn8882(m, Gv, b+68, -2147483648)
	a = m.M
	if cw == 0 {
		c = 1135
		goto a
	}
	qi = 0
	qj = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[55])))
	Gx = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[243])))
	Gy = m.Env.PyDict_SetItem(m, Gw, Gx, cw)
	a = m.M
	if !(qi <= Gy) {
		i = 1135
		j = qi
		k = cw
		goto c
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < qk {
		goto cf
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ql
	if ql != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cf:
	f6 = 0
	f7 = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[58])))
	qm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[81])))
	GA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[103])))
	q = Fn8887(m, f6, Gz, qm, qm, GA, f6)
	a = m.M
	if q == 0 {
		c = 1137
		goto a
	}
	dM = m.G1
	qn = 0
	GB = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[244])))
	GC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[103])))
	GD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[55])))
	GE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[245])))
	aH = Fn8878(m, dM+851664, qn, GB, qn, GC, GD, GE)
	a = m.M
	if aH == 0 {
		i = 1138
		j = f6
		k = q
		goto c
	}
	GF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	GH = m.G9
	GI = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[218])))
	if GG != GH {
		goto eW
	}
	GJ = m.Env.PyDict_SetItem(m, q, qo, aH)
	a = m.M
	qp = GJ
eX:
	qq = 0
	if qq <= qp {
		goto eY
	}
	u = 1138
	v = qq
	w = 0
	x = aH
	y = q
	goto f
eW:
	GK = m.Env.PyObject_SetItem(m, q, qo, aH)
	a = m.M
	qp = GK
	goto eX
eY:
	qr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < qr {
		goto cg
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = qs
	if qs != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cg:
	f8 = 0
	dN = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[246])))
	GM = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[103])))
	GN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[55])))
	GO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[247])))
	aI = Fn8878(m, dN+851680, f8, GL, f8, GM, GN, GO)
	a = m.M
	if aI == 0 {
		i = 1144
		j = f8
		k = q
		goto c
	}
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	GQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	GR = m.G9
	GS = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[248])))
	if GQ != GR {
		goto eZ
	}
	GT = m.Env.PyDict_SetItem(m, q, qt, aI)
	a = m.M
	qu = GT
e0:
	qv = 0
	if qv <= qu {
		goto e1
	}
	u = 1144
	v = qv
	w = 0
	x = aI
	y = q
	goto f
eZ:
	GU = m.Env.PyObject_SetItem(m, q, qt, aI)
	a = m.M
	qu = GU
	goto e0
e1:
	qw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < qw {
		goto ch
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = qx
	if qx != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ch:
	f9 = 0
	dO = m.G1
	GV = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[249])))
	GW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[103])))
	GX = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[55])))
	GY = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[250])))
	ae = Fn8878(m, dO+851696, f9, GV, f9, GW, GX, GY)
	a = m.M
	if ae == 0 {
		i = 1153
		j = f9
		k = q
		goto c
	}
	GZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	G4 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = ga
	qy = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < qy {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = qy + 1
e2:
	Ha = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Hb = m.G9
	Hc = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[174])))
	if Ha != Hb {
		goto e3
	}
	Hd = m.Env.PyDict_SetItem(m, q, qz, ae)
	a = m.M
	qA = Hd
e4:
	qB = 0
	if qB <= qA {
		goto e5
	}
	u = 1153
	v = qB
	w = 0
	x = ae
	y = q
	goto f
e3:
	He = m.Env.PyObject_SetItem(m, q, qz, ae)
	a = m.M
	qA = He
	goto e4
e5:
	qC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qC {
		goto ci
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qD
	if qD != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ci:
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[97])))
	cx = Fn8879(m, Hg)
	a = m.M
	if cx == 0 {
		i = 1180
		j = 0
		k = q
		goto c
	}
	bt = Fn8888(m, cx)
	a = m.M
	if bt == 0 {
		qE = 0
		u = 1180
		v = qE
		w = qE
		x = cx
		y = q
		goto f
	}
	qF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < qF {
		goto cj
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = qG
	if qG != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cj:
	Hh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Hi = m.G9
	Hj = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[180])))
	if Hh != Hi {
		goto e6
	}
	Hk = m.Env.PyDict_SetItem(m, q, qH, bt)
	a = m.M
	qI = Hk
e7:
	qJ = 0
	if qJ <= qI {
		goto e8
	}
	dS = 1180
	dT = bt
	dU = 0
	dV = qJ
	dW = q
	goto F
e6:
	Hl = m.Env.PyObject_SetItem(m, q, qH, bt)
	a = m.M
	qI = Hl
	goto e7
e8:
	qK = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qK {
		goto ck
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qL
	if qL != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ck:
	qM = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[58])))
	Hn = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[81])))
	Ho = m.G8
	bu = Fn8890(m, Ho, Hn, Hm, q)
	a = m.M
	if bu == 0 {
		i = 1137
		j = 0
		k = q
		goto c
	}
	Hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	qN = 0
	qO = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[55])))
	Hr = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[81])))
	Hs = m.Env.PyDict_SetItem(m, Hq, Hr, bu)
	a = m.M
	if !(qN <= Hs) {
		dS = 1137
		dT = bu
		dU = 0
		dV = qN
		dW = q
		goto F
	}
	qP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qP {
		goto cl
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qQ
	if qQ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cl:
	qR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < qR {
		goto cm
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = qS
	if qS != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cm:
	gb = 0
	dP = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[251])))
	Hu = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[103])))
	Hv = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[55])))
	Hw = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[252])))
	bv = Fn8878(m, dP+851712, gb, Ht, gb, Hu, Hv, Hw)
	a = m.M
	if bv == 0 {
		c = 1182
		goto a
	}
	Hx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	qT = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[55])))
	Hz = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[251])))
	HA = m.Env.PyDict_SetItem(m, Hy, Hz, bv)
	a = m.M
	if !(0 <= HA) {
		i = 1182
		j = gb
		k = bv
		goto c
	}
	qU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qU {
		goto cn
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qV
	if qV != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cn:
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[251])))
	cy = Fn8879(m, HC)
	a = m.M
	if cy == 0 {
		goto aW
	}
	HD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[76])))
	dQ = Fn8879(m, HE)
	a = m.M
	if dQ == 0 {
		gc = 0
		u = 1198
		v = gc
		w = gc
		x = cy
		y = gc
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	cz = Fn8882(m, cy, b+68, -2147483647)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < qW {
		goto co
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = qX
	if qX != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
co:
	qY = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qY {
		goto cp
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qZ
	if qZ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cp:
	if cz == 0 {
		goto aW
	}
	q0 = 0
	q1 = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[55])))
	HG = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[76])))
	HH = m.Env.PyDict_SetItem(m, HF, HG, cz)
	a = m.M
	if !(q0 <= HH) {
		i = 1198
		j = q0
		k = cz
		goto c
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < q2 {
		goto cq
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = q3
	if q3 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cq:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[251])))
	gd = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[54])))
	HI = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	q6 = *(*int32)(unsafe.Add(a, uint32(HI)+76))
	if q6 == 0 {
		goto e9
	}
	HJ = m.T0[q6].(func(*base.Module, int32, int32, int32) int32)(m, gd, q5, 0)
	a = m.M
	q7 = HJ
fa:
	ge = 0
	if ge <= q7 {
		goto fb
	}
	c = 1199
	goto a
e9:
	HK = m.Env.PyObject_SetAttr(m, gd, q5, int32(0))
	a = m.M
	q7 = HK
	goto fa
fb:
	cA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8883(m, cA, b+52, b+56, b+60)
	a = m.M
	q8 = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = HL
	HM = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[138])))
	cB = Fn8876(m, HM, b+64, 1)
	a = m.M
	if cB == 0 {
		gf = ge
		goto cr
	}
	HN = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[76])))
	cC = Fn8877(m, cB, q9)
	a = m.M
	if cC == 0 {
		gf = ge
		goto cr
	}
	HO = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[55])))
	HQ = m.Env.PyDict_SetItem(m, HP, q9, cC)
	a = m.M
	if 0 <= HQ {
		goto fc
	}
	gf = cC
cr:
	Fn8853(m, gf)
	a = m.M
	Fn8853(m, cB)
	a = m.M
	HR = m.G3
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	HT = Fn8884(m, cA, HS)
	a = m.M
	if HT == 0 {
		goto dq
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cA)+88))
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(cA)+88)) = ra
	if eE == ra {
		goto w
	}
	rb = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < rb {
		goto w
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = rc
	if rc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
w:
	HU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8885(m, cA, HU, HV, HW)
	a = m.M
fd:
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		goto e
	}
	rh = 0
	ri = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[55])))
	H1 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[253])))
	H2 = m.Env.PyDict_SetItem(m, H0, H1, cD)
	a = m.M
	if rh <= H2 {
		goto fe
	}
	i = 1
	j = rh
	k = cD
	goto c
fc:
	rd = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rd {
		goto cs
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = re
	if re != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cs:
	rf = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < rf {
		goto ct
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = rg
	if rg != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ct:
	HX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8853(m, HX)
	a = m.M
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gg
	HY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8853(m, HY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gg
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8853(m, HZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gg
	goto fd
fe:
	rj = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rj {
		goto l
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rk
	if rk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	goto l
cx:
	Ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ij != 0 {
		goto l
	}
	Ik = m.G1
	Il = m.G3
	Im = *(*int32)(unsafe.Add(a, uint32(Il)))
	m.Env.PyErr_SetString(m, Im, Ik+21898)
	a = m.M
	goto l
cz:
	rT = 0
	goto cA
}
func Fn9164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, g, ad, j, k, d, v, ae, af, ag, w, x, ah, ai, y, z int32
	var p, l, A, aj, B, q, b, n, e, ak, al, C, am, r, D, s int32
	var E, F, t, u, G, H, an, ao, ap, I, J, K, L, N, O, P int32
	var o, Q, R, aq, c, S, ar, as, at, T, au, U, V, W, av, X int32
	var aw, Y, ax, Z, ay, az, h, i, aA, aa, f, ab int32
	_, _ = ag, at
	ac = m.G0
	g = ac - 32
	m.G0 = g
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ad != 0 {
		ab = 0
		goto k
	}
	j = 0
	if l2 == j {
		h = j
		i = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d != 0 {
		goto l
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 98732
	ae = m.G43
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, v+10711, g)
	a = m.M
	w = 0
	h = w
	i = w
b:
	Fn8853(m, i)
	a = m.M
	Fn8853(m, h)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aA == 0 {
		f = j
		goto a
	}
	aa = m.G1
	Fn9129(m)
	a = m.M
	Fn8894(m, aa+37302, 812, aa+1770)
	a = m.M
	f = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8907(m, l0)
	a = m.M
	ab = f
k:
	m.G0 = g + 32
	return ab
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = m.G11
	if x == ah {
		goto m
	}
	ai = m.G13
	if x != ai {
		goto n
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y <= 1073741823 {
		goto o
	}
	q = 0
	b = d
	n = 0
e:
	e = q
p:
	if n != 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = m.G11
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak != al {
		goto r
	}
	if C <= e {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(am+e<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if D < 1073741824 {
		F = D
		t = r
		goto f
	}
	u = r
g:
	O = e + 1
	P = u
s:
	o = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	if o == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if c != 0 {
		goto t
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S + 66200
	ar = m.G17
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, S+67918, g+16)
	a = m.M
u:
	h = 0
	i = b
	goto b
n:
	p = 0
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l == p {
		h = p
		i = p
		goto b
	}
	A = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	if B == A {
		h = A
		i = l
		goto b
	}
	q = -1
	b = l
	n = B
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	z = 0
	q = z
	b = d
	n = z
	goto e
h:
	av = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < X {
		goto v
	}
	aw = m.G26
	*(*int32)(unsafe.Add(a, uint32(aw))) = X + 1
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = m.G26
	if 1073741823 < Y {
		f = ax
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	ay = m.G26
	if Z != 0 {
		f = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	az = m.G26
	f = az
	goto a
t:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
w:
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = m.Env.PyObject_IsSubclass(m, au, c)
	a = m.M
	if U != -1 {
		goto x
	}
	h = c
	i = b
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	K = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		f = K
		goto a
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	f = N
	goto a
q:
	G = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if G != 0 {
		O = e
		P = G
		goto s
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto c
	}
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = Fn8918(m, H, ao)
	a = m.M
	if ap == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
	u = t
	goto g
r:
	if C <= e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		u = s
		goto g
	}
	F = E
	t = s
	goto f
x:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if U == 0 {
		e = O
		goto p
	}
	goto h
	goto h
}
