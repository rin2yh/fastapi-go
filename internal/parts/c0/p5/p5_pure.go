//go:build !arm64 && !amd64

package p5

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p4"
	"unsafe"
)

func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn1196(m *base.Module, l0 int32) int32 {
	a := m.M
	var c6, Mo, b, Mp, n3, Mq, Mr, Ms, n4, n5, gZ, cs, n6, n7, n8, n9 int32
	var oa, ob, iL, Mt, Mu, Mv, Mw, iM, oc, iN, od, Mx, iO, My, iP, Mz int32
	var oe, iQ, of, og, iR, oh, oi, iS, be, fs, oj, ok, iT, MA, MB, dU int32
	var g0, c7, MC, MD, ol, om, ME, on, oo, iU, ft, MF, MG, iV, g1, iW int32
	var iX, g2, g3, iY, g4, iZ, i0, MH, MI, op, oq, g5, MJ, g6, or, os int32
	var MK, ot, ou, ML, ct, ov, MM, ow, MN, ox, MO, oy, MP, oz, MQ, oA int32
	var MR, oB, MS, oC, oD, oE, i1, oF, MT, MU, MV, oG, fu, MW, oH, oI int32
	var MX, oJ, fv, oK, oL, oM, oN, MY, MZ, oO, M0, M1, M2, i2, oP, M3 int32
	var oQ, M4, M5, M6, oR, i3, M7, M8, M9, Na, i4, Nb, Nc, oS, oT, Nd int32
	var Ne, oU, Nf, oV, Ng, oW, Nh, oX, Ni, oY, Nj, oZ, Nk, g7, Nl, Nm int32
	var c8, o0, o1, Nn, No, Np, o2, o3, i5, Nq, Nr, c9, o4, o5, o6, Ns int32
	var Nt, Nu, o7, o8, i6, Nv, Nw, Nx, bw, o9, pa, pb, g8, pc, dV, pd int32
	var Ny, Nz, NA, pe, pf, dW, pg, NB, NC, ND, ph, pi, pj, pk, pl, NE int32
	var pm, NF, cu, pn, po, NG, pp, dX, pq, NH, NI, NJ, pr, ps, pt, pu int32
	var pv, NK, pw, NL, cv, px, py, NM, pz, dY, pA, NN, NO, NP, pB, pC int32
	var pD, pE, pF, NQ, cw, NR, cx, pG, pH, NS, pI, dZ, pJ, NT, NU, NV int32
	var pK, pL, pM, pN, bY, NW, NX, NY, NZ, N0, N1, N2, da, pO, cy, N3 int32
	var N4, N5, N6, N7, N8, i7, pP, d0, N9, Oa, Ob, pQ, pR, pS, pT, pU int32
	var pV, i8, Oc, Od, Oe, Of, i9, ja, Og, Oh, Oi, Oj, pW, Ok, Ol, fw int32
	var pX, Om, On, d1, pY, pZ, p0, p1, Oo, Op, Oq, p2, p3, Or, Os, d2 int32
	var p4, jb, p5, aN, p6, p7, p8, aj, p9, qa, a2, qb, jc, qc, qd, Ot int32
	var jd, qe, Ou, Ov, qf, qg, fx, bx, qh, qi, Ow, Ox, Oy, qj, qk, Oz int32
	var OA, OB, je, fy, OC, OD, OE, OF, bZ, OG, fz, jf, OH, OI, OJ, ql int32
	var OK, OL, qm, qn, qo, qp, OM, ON, OO, db, qq, OP, qr, qs, OQ, OR int32
	var OS, qt, qu, jg, qv, qw, qx, qy, qz, qA, OT, OU, d3, as, qB, qC int32
	var qD, qE, g9, qF, qG, OV, aO, qH, jh, OW, qI, OX, ak, OY, qJ, OZ int32
	var O0, qK, qL, by, qM, ji, qN, O1, O2, O3, qO, qP, O4, O5, O6, qQ int32
	var fA, O7, O8, O9, Pa, b0, Pb, fB, Pc, Pd, Pe, qR, Pf, Pg, qS, qT int32
	var qU, qV, qW, Ph, Pi, Pj, dc, Pk, qX, qY, Pl, Pm, Pn, qZ, q0, q1 int32
	var q2, q3, q4, q5, jj, q6, q7, q8, Po, Pp, jk, jl, a3, jm, q9, ra int32
	var rb, Pq, rc, ha, ac, jn, rd, re, jo, jp, jq, rf, rg, Pr, al, rh int32
	var Ps, Pt, ri, rj, bz, rk, jr, rl, Pu, Pv, Pw, rm, rn, Px, Py, Pz int32
	var js, fC, PA, PB, PC, PD, b1, PE, fD, PF, PG, PH, ro, PI, PJ, rp int32
	var rq, rr, rs, PK, PL, PM, dd, PN, rt, ru, PO, PP, PQ, rv, rw, rx int32
	var ry, jt, rz, rA, rB, rC, rD, PR, PS, d4, rE, rF, rG, rH, de, rI int32
	var rJ, ad, rK, rL, rM, aP, ju, rN, rO, PT, am, jv, rP, PU, PV, PW int32
	var hb, rQ, rR, jw, jx, fE, rS, rT, PX, PY, PZ, rU, rV, P0, P1, P2 int32
	var P3, jy, fF, P4, P5, P6, P7, b2, P8, jz, rW, jA, rX, rY, P9, Qa int32
	var Qb, rZ, Qc, Qd, r0, r1, r2, r3, r4, Qe, Qf, df, Qg, r5, r6, Qh int32
	var Qi, Qj, r7, r8, r9, sa, sb, sc, sd, se, Qk, Ql, d5, sf, sg, sh int32
	var at, si, sj, sk, au, sl, sm, fG, bf, sn, so, sp, sq, Qm, aQ, sr int32
	var ss, Qn, Qo, st, su, bK, sv, sw, Qp, Qq, Qr, sx, sy, Qs, Qt, Qu int32
	var sz, sA, Qv, Qw, Qx, jB, fH, Qy, Qz, QA, QB, jC, QC, QD, fI, QE int32
	var QF, QG, sB, sC, QH, QI, sD, sE, jD, sF, sG, jE, QJ, QK, jF, QL int32
	var sH, sI, QM, QN, QO, QP, jG, sJ, sK, sL, sM, sN, sO, sP, sQ, QQ int32
	var QR, d6, jH, sR, aR, sS, sT, sU, ae, sV, sW, aS, sX, jI, sY, sZ int32
	var QS, jJ, s0, QT, QU, s1, s2, d7, bg, s3, s4, QV, QW, QX, s5, s6 int32
	var QY, QZ, Q0, s7, s8, Q1, Q2, Q3, jK, fJ, Q4, Q5, Q6, Q7, b3, Q8 int32
	var fK, jL, Q9, Ra, Rb, s9, Rc, Rd, ta, tb, tc, td, Re, Rf, Rg, dg int32
	var te, Rh, tf, tg, Ri, Rj, Rk, th, ti, jM, tj, tk, tl, tm, tn, to int32
	var tp, tq, hc, Rl, tr, Rm, Rn, bA, Ro, Rp, ts, tt, tu, Rq, Rr, tv int32
	var jN, tw, Rs, Rt, Ru, dh, Rv, tx, ty, Rw, Rx, Ry, tz, tA, tB, tC int32
	var Rz, RA, d8, tD, av, tE, tF, tG, tH, hd, tI, tJ, jO, RB, aw, jP int32
	var RC, tK, RD, RE, af, RF, tL, RG, RH, tM, tN, b4, tO, tP, tQ, RI int32
	var RJ, RK, RL, RM, RN, tR, RO, RP, tS, tT, tU, tV, RQ, RR, RS, bB int32
	var RT, RU, RV, jQ, he, tW, hf, RW, cz, tX, RX, tY, fL, tZ, t0, jR int32
	var t1, t2, t3, t4, d9, t5, t6, t7, t8, RY, RZ, R0, t9, ua, ub, uc int32
	var ud, ue, uf, ug, jS, uh, ui, uj, R1, R2, jT, jU, a4, jV, uk, ul int32
	var um, R3, un, jW, an, jX, uo, up, hg, jY, jZ, uq, R4, R5, ax, ur int32
	var R6, R7, us, ut, b5, uu, uv, R8, R9, Sa, Sb, Sc, Sd, uw, Se, Sf int32
	var ux, uy, uz, uA, Sg, Sh, Si, bC, Sj, fM, Sk, Sl, ea, hh, uB, Sm int32
	var Sn, di, uC, fN, So, uD, uE, uF, uG, uH, eb, uI, uJ, uK, uL, Sp int32
	var Sq, Sr, uM, uN, uO, uP, uQ, uR, j0, uS, uT, uU, uV, uW, Ss, St int32
	var ec, uX, uY, uZ, u0, dj, u1, u2, aT, u3, u4, u5, bp, j1, u6, Su int32
	var Sv, a5, j2, u7, Sw, Sx, Sy, hi, u8, u9, j3, j4, va, vb, Sz, SA int32
	var SB, SC, SD, SE, vc, vd, SF, SG, ve, vf, j5, vg, vh, j6, SH, SI int32
	var j7, SJ, j8, j9, SK, SL, ed, vi, ka, SM, fO, vj, SN, vk, fP, vl int32
	var kb, vm, vn, vo, vp, vq, vr, SO, ee, vs, vt, vu, vv, SP, SQ, SR int32
	var vw, vx, kc, vy, vz, vA, vB, vC, vD, vE, vF, SS, ST, ef, vG, kd int32
	var vH, ao, vI, vJ, vK, U, vL, vM, vN, ay, ke, vO, SU, SV, kf, vP int32
	var vQ, SW, SX, vR, vS, cA, vT, vU, vV, SY, SZ, S0, kg, S1, S2, S3 int32
	var vW, S4, S5, vX, vY, vZ, v0, v1, S6, S7, S8, bD, S9, Ta, Tb, kh int32
	var hj, v2, hk, Tc, cB, v3, Td, v4, fQ, v5, v6, ki, v7, v8, v9, wa int32
	var eg, wb, wc, wd, we, Te, Tf, Tg, wf, wg, wh, wi, kj, wj, wk, wl int32
	var wm, wn, wo, Th, Ti, eh, az, wp, wq, wr, ws, hl, wt, wu, kk, Tj int32
	var aU, kl, Tk, wv, Tl, Tm, u, Tn, ww, To, Tp, wx, wy, wz, n, fR int32
	var b6, wA, Tq, Tr, Ts, fS, wB, Tt, Tu, Tv, Tw, km, Tx, Ty, fT, wC int32
	var Tz, TA, TB, dk, kn, wD, wE, wF, TC, TD, TE, wG, TF, TG, wH, wI int32
	var wJ, wK, ko, cC, wL, wM, TH, TI, TJ, kp, fU, TK, TL, TM, TN, kq int32
	var TO, TP, fV, TQ, TR, TS, wN, wO, TT, TU, wP, wQ, kr, wR, wS, ks int32
	var TV, TW, cD, wT, TX, TY, TZ, T1, wU, wV, T2, hm, wW, wX, wY, hn int32
	var T3, T4, wZ, w0, w1, T5, T6, w2, kt, ku, dl, w3, w4, T7, T8, T9 int32
	var w5, w6, Ua, Ub, Uc, Ud, w7, kv, Ue, Uf, Ug, Uh, fW, Ui, Uj, Uk int32
	var Ul, b7, Um, Un, kw, w8, kx, w9, xa, xb, xc, xd, xe, Uo, Up, Uq int32
	var xf, xg, Ur, Us, xh, xi, ky, xj, xk, kz, kA, ho, xl, xm, Ut, Uu int32
	var Uv, kB, fX, Uw, Ux, Uy, Uz, b8, UA, kC, xn, kD, xo, xp, UB, UC int32
	var UD, xq, UE, UF, xr, xs, xt, xu, UG, UH, UI, bL, UJ, xv, UK, UL int32
	var fY, xw, xx, xy, xz, UM, xA, xB, xC, xD, xE, UN, UO, UP, UQ, kE int32
	var xF, xG, xH, xI, xJ, xK, xL, xM, kF, xN, xO, xP, UR, US, kG, kH int32
	var a6, kI, xQ, xR, xS, UT, xT, hp, o, kJ, xU, xV, hq, kK, kL, xW int32
	var UU, UV, c, xX, UW, UX, xY, xZ, aV, x0, fZ, x1, UY, UZ, U0, x2 int32
	var x3, U1, U2, U3, x4, x5, U4, U5, U6, x6, x7, U7, U8, U9, Va, Vb int32
	var Vc, x8, Vd, Ve, x9, ya, yb, yc, Vf, Vg, Vh, yd, Vi, Vj, Vk, Vl int32
	var ye, yf, Vm, Vn, Vo, yg, Vp, Vq, Vr, Vs, yh, yi, Vt, Vu, Vv, yj int32
	var Vw, Vx, Vy, Vz, yk, yl, VA, VB, VC, ym, VD, VE, VF, VG, yn, kM int32
	var b9, yo, yp, yq, VH, VI, VJ, kN, f0, VK, VL, VM, VN, kO, VO, VP int32
	var f1, VQ, VR, VS, yr, ys, VT, VU, yt, yu, kP, yv, yw, kQ, VV, VW int32
	var VX, kR, VY, VZ, V0, ei, hr, kS, hs, V1, dm, yx, f2, yy, yz, yA int32
	var yB, yC, V2, ej, yD, yE, yF, yG, V3, V4, V5, yH, yI, kT, yJ, yK int32
	var yL, yM, kU, yN, yO, yP, yQ, yR, V6, V7, ek, yS, yT, yU, yV, dn int32
	var yW, yX, V, yY, yZ, kV, do, aA, kW, y0, V8, V9, kX, kY, y1, Wa int32
	var Wb, Wc, ht, y2, y3, kZ, k0, y4, y5, Wd, We, Wf, k1, Wg, Wh, Wi int32
	var y6, y7, Wj, Wk, y8, y9, k2, za, zb, k3, Wl, Wm, Wn, k4, Wo, zc int32
	var k5, Wp, Wq, el, zd, k6, Wr, dp, ze, f3, zf, zg, zh, zi, zj, zk int32
	var zl, Ws, em, zm, zn, zo, zp, Wt, Wu, Wv, zq, zr, k7, zs, zt, k8 int32
	var zu, zv, zw, zx, zy, zz, Ww, Wx, en, zA, zB, zC, aB, zD, zE, zF int32
	var zG, zH, zI, zJ, Wy, aC, k9, Wz, zK, WA, WB, la, eo, WC, zL, WD int32
	var WE, zM, zN, ca, zO, zP, WF, WG, WH, lb, WI, WJ, WK, zQ, WL, WM int32
	var zR, zS, zT, zU, lc, WN, WO, WP, WQ, bM, WR, ld, WS, WT, ep, zV int32
	var zW, WU, cE, zX, f4, zY, zZ, z0, z1, z2, z3, z4, eq, z5, z6, z7 int32
	var z8, WV, WW, WX, z9, Aa, Ab, Ac, le, Ad, Ae, Af, Ag, lf, Ah, Ai int32
	var hu, WY, WZ, lg, Aj, lh, a7, li, Ak, Al, Am, W0, An, Ao, hv, lj int32
	var Ap, Aq, hw, W1, lk, ll, W2, Ar, W3, W4, ap, W5, As, W6, W7, At int32
	var Au, cF, Av, Aw, W8, W9, Xa, Xb, Xc, Xd, Ax, Xe, Xf, Ay, Az, AA int32
	var AB, Xg, Xh, Xi, Xj, bE, Xk, Xl, Xm, er, hx, AC, hy, Xn, dq, AD int32
	var f5, AE, AF, AG, AH, AI, es, AJ, AK, AL, AM, Xo, Xp, Xq, AN, AO int32
	var AP, AQ, AR, AS, lm, AT, AU, ln, AV, AW, Xr, Xs, lo, lp, AX, lq int32
	var AY, lr, AZ, A0, hz, A1, Xt, A2, hA, A, ls, A3, A4, A5, lt, A6 int32
	var A7, lu, A8, Xu, Xv, h, lv, A9, Xw, Xx, Xy, hB, Ba, Bb, lw, lx int32
	var f6, Bc, Bd, Xz, XA, XB, Be, Bf, XC, XD, XE, XF, XG, XH, XI, Bg int32
	var Bh, XJ, XK, Bi, Bj, ly, Bk, Bl, XL, XM, Bm, Bn, Bo, XN, XO, Bp int32
	var Bq, XP, XQ, XR, Br, XS, XT, XU, XV, Bs, lz, lA, Bt, Bu, XW, XX int32
	var XY, lB, f7, XZ, X0, X1, X2, cb, X3, lC, Bv, lD, Bw, Bx, X4, X5 int32
	var X6, By, X7, X8, Bz, BA, BB, BC, X9, Ya, Yb, bN, Yc, lE, lF, Yd int32
	var Ye, et, BD, lG, Yf, dr, BE, f8, BF, BG, BH, BI, BJ, BK, BL, BM int32
	var BN, BO, Yg, lH, BP, BQ, Yh, Yi, Yj, lI, BR, BS, BT, BU, BV, BW int32
	var lJ, BX, BY, BZ, B0, B1, Yk, Yl, eu, B2, B3, B4, B5, ds, B6, B7 int32
	var aD, B8, B9, lK, Ca, bh, lL, Cb, Ym, Yn, aW, lM, Cc, Yo, Yp, Yq int32
	var hC, Cd, Ce, lN, lO, Cf, Cg, Yr, Ys, Yt, Yu, Yv, Yw, Ch, Ci, Yx int32
	var Yy, Cj, Ck, lP, Cl, Cm, hD, Yz, YA, lQ, YB, hE, YC, YD, ev, Cn int32
	var lR, YE, cG, Co, f9, Cp, Cq, Cr, Cs, Ct, Cu, YF, Cv, Cw, Cx, YG int32
	var lS, Cy, Cz, YH, YI, YJ, lT, CA, CB, lU, CC, CD, CE, CF, CG, CH int32
	var CI, CJ, YK, YL, ew, CK, CL, CM, aq, CN, CO, CP, a8, CQ, CR, CS int32
	var bF, lV, lW, CT, YM, YN, lX, CU, YO, YP, CV, CW, cc, CX, CY, CZ int32
	var YQ, YR, YS, lY, YT, YU, YV, C0, YW, YX, C1, C2, C3, C4, C5, YY int32
	var YZ, Y0, bG, Y1, Y2, Y3, ex, hF, C6, hG, Y4, dt, C7, ga, C8, C9 int32
	var Da, Db, Dc, Dd, De, Df, Y5, lZ, Dg, Dh, Y6, Y7, Y8, l1, Di, Dj int32
	var Dk, Dl, l2, Dm, Dn, Do, Dp, Dq, Dr, Y9, Za, ey, Ds, l3, aE, Dt int32
	var Du, Dv, Dw, l4, Dx, Dy, Zb, aF, l5, Zc, Dz, Zd, Ze, G, DA, Zf int32
	var DB, Zg, Zh, DC, DD, DE, DF, DG, cH, DH, DI, Zi, Zj, Zk, Zl, Zm int32
	var Zn, DJ, Zo, Zp, DK, DL, DM, DN, l6, cI, DO, DP, Zq, Zr, Zs, l7 int32
	var gb, Zt, Zu, Zv, Zw, l8, Zx, Zy, gc, Zz, ZA, ZB, DQ, DR, ZC, ZD int32
	var DS, DT, l9, DU, DV, DW, ZE, ZF, ZG, ma, DX, mb, ZH, mc, md, ZI int32
	var ZJ, ez, DY, me, ZK, du, DZ, gd, D0, D1, D2, D3, D4, D5, D6, ZL int32
	var eA, D7, D8, D9, Ea, ZM, ZN, ZO, Eb, Ec, Ed, mf, Ee, Ef, Eg, Eh int32
	var Ei, Ej, mg, Ek, El, hH, mh, ZP, Em, ZQ, En, cJ, cd, Eo, Ep, Eq int32
	var ZR, ZS, ZT, mi, ZU, ZV, ZW, Er, ZX, ZY, Es, Et, Eu, Ev, bH, Ew int32
	var Ex, mj, Ey, ZZ, Z0, Z1, Ez, EA, Z2, Z3, Z4, mk, ge, Z5, Z6, Z7 int32
	var Z8, ce, Z9, gf, ml, aaa, aab, aac, EB, aad, aae, EC, ED, EE, EF, EG int32
	var aaf, aag, aah, aai, cK, aaj, EH, aak, aal, gg, aam, eB, aan, EI, EJ, EK int32
	var EL, aao, aap, aaq, EM, EN, EO, EP, mm, EQ, ER, mn, ES, aar, aas, eC int32
	var mo, aat, ET, aau, dv, EU, aav, EV, EW, EX, EY, EZ, E0, mp, gh, E1 int32
	var aaw, aax, aay, mq, E2, E3, E4, aaz, aaA, E5, mr, aaB, aaC, cf, aaD, aaE int32
	var E6, hI, ms, aaF, E7, aaG, aaH, E8, aaI, aaJ, aaK, aaL, eD, aaM, eE, E9 int32
	var Fa, mt, Fb, Fc, hJ, Fd, mu, Fe, Ff, Fg, Fh, aaN, aaO, eF, mv, Fi int32
	var Fj, Fk, mw, Fl, Fm, Fn, Fo, aaP, aaQ, aaR, Fp, Fq, aaS, aaT, bO, aaU int32
	var aaV, Fr, mx, Fs, aaW, aaX, eG, aaY, Ft, aaZ, aa0, Fu, aa1, aa2, aa3, aa4 int32
	var eH, aa5, Fv, Fw, Fx, Fy, my, Fz, FA, aa6, eI, mz, FB, FC, FD, mA int32
	var FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, aa7, aa8, aa9, aba, mB int32
	var FP, FQ, FR, abb, abc, FS, eJ, abd, abe, cg, hK, hL, abf, abg, eK, abh int32
	var FT, abi, abj, FU, abk, abl, abm, abn, eL, abo, eM, abp, FV, FW, FX, FY int32
	var mC, eN, FZ, F0, F1, F2, abq, eO, mD, F3, F4, F5, F6, F7, F8, abr int32
	var abs, abt, F9, Ga, abu, abv, eP, Gb, Gc, abw, abx, aby, Gd, Ge, abz, abA int32
	var bP, mE, Gf, abB, abC, ch, abD, abE, eQ, abF, Gg, abG, abH, Gh, abI, abJ int32
	var abK, abL, hM, abM, mF, Gi, Gj, Gk, Gl, mG, Gm, Gn, eR, Go, Gp, mH int32
	var Gq, Gr, mI, Gs, Gt, Gu, Gv, Gw, Gx, Gy, abN, abO, abP, abQ, mJ, Gz int32
	var GA, mK, abR, abS, cL, GB, GC, abT, abU, eS, abV, abW, mL, eT, GD, GE int32
	var mM, GF, GG, GH, GI, abX, gi, GJ, abY, GK, abZ, GL, GM, mN, GN, GO int32
	var GP, GQ, GR, GS, GT, GU, GV, GW, ab0, ab1, ab2, mO, GX, GY, GZ, ab3 int32
	var ab4, G2, mP, ab5, ab6, bQ, ab7, ab8, dw, G4, Ha, ab9, aca, cM, acb, Hb int32
	var acc, Hc, acd, ace, eU, Hd, He, acf, Hf, Hg, Hh, Hi, mQ, Hj, Hk, eV int32
	var Hl, Hm, mR, Hn, Ho, Hp, acg, Hq, mS, Hr, Hs, Ht, Hu, Hv, Hw, ach int32
	var aci, acj, ack, mT, Hx, Hy, hN, acl, acm, Hz, HA, hO, acn, aco, bI, eW int32
	var gj, acp, acq, cN, acr, acs, dx, act, acu, cO, acv, HB, acw, HC, acx, acy int32
	var dy, HD, HE, gk, HF, HG, HH, HI, acz, HJ, HK, HL, HM, mU, HN, eX int32
	var HO, HP, mV, HQ, HR, acA, HS, mW, HT, HU, HV, HW, HX, HY, acB, acC int32
	var acD, acE, mX, mY, HZ, H0, mZ, acF, acG, H1, H2, dz, acH, acI, ci, acJ int32
	var acK, eY, acL, acM, cP, acN, H3, acO, H4, acP, acQ, eZ, H5, H6, acR, H7 int32
	var H8, H9, Ia, m0, Ib, Ic, e0, Id, Ie, m1, If, Ig, Ih, acS, Ii, m2 int32
	var Ij, Ik, Il, Im, In, Io, acT, acU, acV, acW, m3, Ip, Iq, hP, acX, acY int32
	var Ir, Is, hQ, acZ, ac0, cj, gl, hR, ac1, ac2, cQ, ac3, ac4, e1, ac5, ac6 int32
	var cR, ac7, It, ac8, Iu, ac9, ada, e2, Iv, Iw, Ix, gm, Iy, Iz, IA, IB int32
	var m4, adb, IC, ID, IE, IF, IG, IH, e3, II, IJ, m5, IK, IL, adc, IM int32
	var m6, IN, IO, IP, IQ, IR, IS, add, ade, adf, adg, m7, IT, IU, m8, adh int32
	var adi, IV, IW, gn, adj, adk, cS, adl, adm, dA, IX, IY, adn, ado, cT, IZ int32
	var adp, I0, adq, I1, adr, ads, dB, I2, I3, adt, I4, I5, I6, I7, m9, I8 int32
	var I9, e4, Ja, Jb, na, Jc, Jd, Je, adu, Jf, nb, Jg, Jh, Ji, Jj, Jk int32
	var Jl, adv, adw, adx, ady, nc, Jm, Jn, hS, adz, adA, Jo, Jp, hT, adB, adC int32
	var bq, adD, adE, e5, dC, gp, adF, adG, dD, adH, adI, cU, adJ, Jq, adK, Jr int32
	var adL, adM, e6, Js, Jt, Ju, gq, Jv, Jw, Jx, Jy, adN, Jz, JA, JB, JC int32
	var hU, JD, e7, JE, JF, nd, JG, JH, adO, JI, ne, JJ, JK, JL, JM, JN int32
	var JO, JP, adP, adQ, adR, adS, nf, JQ, JR, hV, gr, JS, adT, adU, ng, JT int32
	var adV, JU, e8, adW, adX, adY, nh, adZ, ni, ad0, ad1, ad2, ad3, JV, JW, JX int32
	var nj, JY, JZ, hW, ad4, ad5, ad6, e9, nk, nl, ad7, J0, ad8, ad9, ar, J1 int32
	var ck, J2, J3, aea, aeb, aec, aed, aee, aef, J4, aeg, aeh, J5, J6, J7, J8 int32
	var J9, aei, aej, Ka, aek, bJ, ael, hX, aem, aen, fa, Kb, hY, aeo, dE, Kc int32
	var gs, Kd, Ke, Kf, Kg, Kh, fb, Ki, Kj, Kk, Kl, aep, aeq, aer, Km, Kn int32
	var Ko, Kp, Kq, Kr, aes, nm, aet, aeu, aev, aew, aex, aey, aez, nn, Ks, hZ int32
	var Kt, Ku, aeA, aeB, aeC, no, Kv, Kw, np, aeD, aeE, nq, Kx, gt, Ky, aeF int32
	var aeG, aeH, nr, Kz, KA, ns, nt, KB, KC, aeI, aeJ, aeK, nu, KD, KE, KF int32
	var KG, KH, h0, h1, h2, h3, cV, cW, cX, cY, cZ, aeL, aeM, aeN, nv, nw int32
	var nx, ny, nz, gu, nA, nB, KI, KJ, KK, KL, KM, KN, KO, KP, h4, h5 int32
	var h6, h7, KQ, KR, KS, KT, KU, KV, KW, KX, aG, aH, aI, KY, KZ, K0 int32
	var K1, K2, K3, K4, K5, K6, dF, dG, K7, gv, K8, nC, a9, ba, bb, bc int32
	var K9, La, gw, gx, gy, Lb, Lc, Ld, Le, aX, aY, aZ, fc, fd, fe, ff int32
	var Lf, gz, Lg, nD, nE, h8, h9, ia, ib, ic, Lh, nF, nG, nH, nI, p int32
	var q, r, s, t, Li, nJ, nK, nL, Lj, Lk, id, Ll, Lm, nM, i, j int32
	var k, l, Ln, nN, nO, H, I, J, nP, ie, ig, ih, ii, Lo, br, bs int32
	var bt, bu, bv, B, C, D, E, F, Lp, fg, fh, fi, fj, dH, dI, Lq int32
	var ag, ah, ai, aJ, aK, aL, aM, Lr, dJ, dK, dL, dM, dN, dO, ij, ik int32
	var il, im, in, cl, cm, cn, co, cp, cq, nQ, io, Ls, ip, iq, Lt, Lu int32
	var nR, Lv, nS, nT, nU, Lw, c0, c1, c2, gA, gB, gC, dP, dQ, dR, dS int32
	var fk, fl, bR, bS, bT, Lx, v, w, x, y, z, Ly, W, X, Y, Z int32
	var aa, ab, L, Lz, LA, ir, is, it, iu, iv, iw, nV, N, O, P, Q int32
	var R, S, T, LB, LC, gD, gE, gF, gG, gH, gI, LD, LE, LF, LG, LH int32
	var LI, LJ, fm, fn, c3, fo, fp, fq, fr, LK, LL, bi, LM, nW, LN, LO int32
	var LP, LQ, bU, bV, bW, bX, LR, aeO, aeP, aeQ, nX, LS, LT, LU, nY, LV int32
	var LW, c4, c5, LX, ix, nZ, d, e, f, g, LY, bj, bd, bk, bl, bm int32
	var bn, bo, iy, LZ, L0, gJ, gK, gL, gM, gN, gO, gP, L3, L4, gQ, gR int32
	var gS, gT, dT, gU, L6, Ma, iz, iA, iB, iC, iD, Mb, Mc, gV, gW, gX int32
	var gY, iE, iF, iG, iH, Md, Me, a0, K, a1, iI, Mf, Mg, iJ, Mh, Mi int32
	var aeR, Mj, aeS, aeT, n0, Mk, iK, aeU, Ml, Mm, aeV, aeW, aeX, aeY, cr, aeZ int32
	var ae0, Mn, n1, n2 int32
	var ae1, ae2, ae3, ae4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Mx, OG, OP, Pb, Pk, PE, PN, P8, Qg, QC, QL, Q8, Rh, Rv, RT, Sj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = SJ, S9, Tx, TO, Um, Un, UA, UJ, VO, VY, Wo, WR, Xk, X3, Yc, YB
	_, _, _, _, _, _ = Y1, Zx, ZH, Z9, aaj, ael
	c6 = 0
	Mo = m.G0
	b = Mo - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c6
	Mp = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[0])))
	if n3 == c6 {
		goto gJ
	}
	if n3 == l0 {
		n1 = b
		n2 = c6
		goto ay
	}
	Mq = m.G1
	Mr = m.G6
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	m.Env.PyErr_SetString(m, Ms, Mq+120501)
	a = m.M
	n1 = b
	n2 = -1
ay:
	m.G0 = n1 + 272
	return n2
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n4 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n4 + 1
gK:
	n5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[0]))) = l0
	gZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[1]))) = gZ
	cs = 1
	if gZ == 0 {
		ix = cs
		goto L
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < n6 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = n6 + 1
gL:
	n7 = m.G1
	n8 = m.Env.PyImport_AddModuleRef(m, n7+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[2]))) = n8
	if n8 == 0 {
		ix = cs
		goto L
	}
	n9 = m.G1
	oa = m.Env.PyImport_AddModuleRef(m, n9+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[3]))) = oa
	if oa == 0 {
		ix = cs
		goto L
	}
	ob = 0
	iL = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[0])))
	Mu = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[2])))
	Mv = m.Env.PyObject_SetAttrString(m, Mt, iL+104650, Mu)
	a = m.M
	if Mv < ob {
		c4 = ob
		c5 = cs
		goto v
	}
	Mw = m.G7
	iM = *(*int32)(unsafe.Add(a, uint32(Mw)))
	if iM&-65536 == 51314688 {
		goto gM
	}
	oc = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(iM) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(iM)>>(uint(oc)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	iN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iN + 27882
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iN + 61061
	od = b + 64
	Mx = m.Env.PyOS_snprintf(m, od, int32(200), iN+91543, b+oc)
	a = m.M
	iO = 0
	My = m.Env.PyErr_WarnEx(m, iO, od, int32(1))
	a = m.M
	if My < iO {
		LV = iO
		goto az
	}
gM:
	iP = 0
	Mz = m.G1
	oe = m.Env.PyTuple_New(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[4]))) = oe
	if oe == iP {
		c4 = iP
		c5 = cs
		goto v
	}
	iQ = 0
	of = m.G1
	og = m.Env.PyBytes_FromStringAndSize(m, of+123923, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[5]))) = og
	if og == iQ {
		c4 = iQ
		c5 = cs
		goto v
	}
	iR = 0
	oh = m.G1
	oi = m.Env.PyUnicode_FromStringAndSize(m, oh+123923, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[6]))) = oi
	if oi == iR {
		c4 = iR
		c5 = cs
		goto v
	}
	iS = 0
	be = m.Env.PyBytes_FromStringAndSize(m, iS, int32(7853))
	a = m.M
	if be == iS {
		c4 = iS
		c5 = cs
		goto v
	}
	fs = be + 16
	oj = 0
	ok = oj
	iT = oj
gN:
	MA = m.G1
	MB = int32(*(*uint8)(unsafe.Add(a, uint32(MA+256544+iT))))
	dU = ok
	g0 = MB | 65280
	c7 = iT + 1
gO:
	if g0&1 == 0 {
		goto gP
	}
	MC = m.G1
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(MC+256544+c7))))
	*(*uint8)(unsafe.Add(a, uint32(fs+dU))) = uint8(MD)
	ol = 1
	g2 = dU + ol
	g3 = c7 + ol
gQ:
	if 7853 <= uint32(g2) {
		goto gR
	}
	if g0&512 == 0 {
		ok = g2
		iT = g3
		goto gN
	}
	dU = g2
	g0 = int32(uint32(g0) >> 1)
	c7 = g3
	goto gO
s:
	aeZ = m.G1
	ae0 = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[0])))
	if ae0 != 0 {
		goto gS
	}
	Mn = -1
gT:
	n1 = cr
	n2 = Mn
	goto ay
l:
	iI = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if iI == 0 {
		goto W
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < Mf {
		goto W
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = Mg
	if Mg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
W:
	iJ = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if iJ == 0 {
		goto X
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < Mh {
		goto X
	}
	Mi = Mh + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = Mi
	if Mi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
X:
	aeR = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(aeR)+uint32(_consts[0])))
	if Mj == 0 {
		goto gU
	}
	aeS = m.G1
	aeT = *(*int32)(unsafe.Add(a, uint32(aeS)+uint32(_consts[1])))
	if a0^1|base.B2i32(aeT == 0) != 0 {
		iK = Mj
		goto gV
	}
	n0 = m.G1
	Fn1219(m, n0+27877, a1, n0+2913)
	a = m.M
	Mk = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[0])))
	if Mk == 0 {
		cr = K
		goto s
	}
	iK = Mk
gV:
	aeU = m.G1
	*(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[0]))) = 0
	Ml = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < Ml {
		cr = K
		goto s
	}
	Mm = Ml + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = Mm
	if Mm != 0 {
		cr = K
		goto s
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
	cr = K
	goto s
aA:
	Md = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < Md {
		a0 = iE
		K = iF
		a1 = iG
		goto l
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = Me
	if Me != 0 {
		a0 = iE
		K = iF
		a1 = iG
		goto l
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
	a0 = iE
	K = iF
	a1 = iG
	goto l
M:
	if gY == 0 {
		a0 = gV
		K = gW
		a1 = gX
		goto l
	}
	iE = gV
	iF = gW
	iG = gX
	iH = gY
	goto aA
aB:
	Mb = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < Mb {
		gV = iz
		gW = iA
		gX = iB
		gY = iC
		goto M
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = Mc
	if Mc != 0 {
		gV = iz
		gW = iA
		gX = iB
		gY = iC
		goto M
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
	gV = iz
	gW = iA
	gX = iB
	gY = iC
	goto M
N:
	if dT == 0 {
		goto Y
	}
	L6 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < L6 {
		goto Y
	}
	Ma = L6 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Ma
	if Ma != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
Y:
	if gU == 0 {
		gV = gQ
		gW = gR
		gX = gS
		gY = gT
		goto M
	}
	iz = gQ
	iA = gR
	iB = gS
	iC = gT
	iD = gU
	goto aB
Z:
	L3 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < L3 {
		gQ = gJ
		gR = gK
		gS = gL
		gT = gM
		dT = gN
		gU = gP
		goto N
	}
	L4 = L3 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = L4
	if L4 != 0 {
		gQ = gJ
		gR = gK
		gS = gL
		gT = gM
		dT = gN
		gU = gP
		goto N
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	gQ = gJ
	gR = gK
	gS = gL
	gT = gM
	dT = gN
	gU = gP
	goto N
o:
	iy = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	if iy == 0 {
		goto aa
	}
	LZ = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < LZ {
		goto aa
	}
	L0 = LZ + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = L0
	if L0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
aa:
	if bn == 0 {
		gQ = bj
		gR = bd
		gS = bk
		gT = bl
		dT = bm
		gU = bo
		goto N
	}
	gJ = bj
	gK = bd
	gL = bk
	gM = bl
	gN = bm
	gO = bn
	gP = bo
	goto Z
a:
	LY = 0
	bj = d
	bd = b
	bk = e
	bl = f
	bm = LY
	bn = LY
	bo = g
	goto o
L:
	nZ = 0
	d = nZ
	e = ix
	f = nZ
	g = nZ
	goto a
v:
	LX = 0
	d = c4
	e = c5
	f = LX
	g = LX
	goto a
az:
	LW = 0
	d = LV
	e = 1
	f = LW
	g = LW
	goto a
gR:
	if g3 != 4608 {
		goto gW
	}
	iY = 0
	g4 = iY
	iZ = iY
	i0 = iY
gX:
	MH = m.G1
	MI = int32(*(*uint16)(unsafe.Add(a, uint32(MH+255760+g4))))
	op = MI & 2047
	oq = 0
	g5 = m.Env.PyUnicode_DecodeUTF8(m, fs+iZ, op, oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g5
	if g5 == oq {
		g6 = g5
		goto aC
	}
	if uint32(i0) < 39 {
		g6 = g5
		goto aC
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g6 = MJ
aC:
	if g6 != 0 {
		goto gY
	}
	or = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < or {
		goto aD
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = os
	if os != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aD:
	LV = 0
	goto az
gP:
	om = c7 + 2
	ME = m.G1
	on = ME + 256544 + c7
	oo = int32(*(*int8)(unsafe.Add(a, uint32(on))))
	iU = oo & 255
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(on+1))))
	if oo <= -1 {
		goto gZ
	}
	iV = om
	g1 = ft
	iW = iU
aE:
	iX = g1 + 3
	if iX == 0 {
		goto g0
	}
	base.MemoryCopy(m, fs+dU, fs+(dU-(iW+g1))+-3, iX)
g0:
	g2 = iX + dU
	g3 = iV
	goto gQ
gZ:
	if !(base.I32_extend8_s(ft) < 0) {
		iV = om
		g1 = ft & 31
		iW = ft<<2&384 + iU
		goto aE
	}
	MF = m.G1
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(MF+256544+c7+2))))
	iV = c7 + 3
	g1 = MG
	iW = ft<<7&16256 + iU
	goto aE
aF:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	nY = 0
	d = nY
	e = LU
	f = nY
	g = nY
	goto a
gW:
	aeO = m.G1
	aeP = m.G6
	aeQ = *(*int32)(unsafe.Add(a, uint32(aeP)))
	m.Env.PyErr_SetString(m, aeQ, aeO+89834)
	a = m.M
	nX = 1
	LS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < LS {
		c4 = 0
		c5 = nX
		goto v
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = LT
	if LT != 0 {
		c4 = 0
		c5 = nX
		goto v
	}
	LU = nX
	goto aF
g1:
	ML = m.G1
	ct = fs + ot
	ov = m.Env.PyBytes_FromStringAndSize(m, ct, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[7]))) = ov
	if ov == 0 {
		goto w
	}
	MM = m.G1
	ow = m.Env.PyBytes_FromStringAndSize(m, ct+10, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[8]))) = ow
	if ow == 0 {
		goto w
	}
	MN = m.G1
	ox = m.Env.PyBytes_FromStringAndSize(m, ct+19, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[9]))) = ox
	if ox == 0 {
		goto w
	}
	MO = m.G1
	oy = m.Env.PyBytes_FromStringAndSize(m, ct+24, int32(167))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[10]))) = oy
	if oy == 0 {
		goto w
	}
	MP = m.G1
	oz = m.Env.PyBytes_FromStringAndSize(m, ct+191, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[11]))) = oz
	if oz == 0 {
		goto w
	}
	MQ = m.G1
	oA = m.Env.PyBytes_FromStringAndSize(m, ct+211, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[12]))) = oA
	if oA == 0 {
		goto w
	}
	MR = m.G1
	oB = m.Env.PyBytes_FromStringAndSize(m, ct+218, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[13]))) = oB
	if oB == 0 {
		goto w
	}
	MS = m.G1
	oC = m.Env.PyBytes_FromStringAndSize(m, ct+228, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[14]))) = oC
	if oC == 0 {
		goto w
	}
	oD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < oD {
		goto aG
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = oE
	if oE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aG:
	i1 = 172
g2:
	oF = 1
	MT = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(MT+909364+i1)))
	MV = m.Env.PyObject_Hash(m, MU)
	a = m.M
	if MV == -1 {
		ix = oF
		goto L
	}
	oG = i1 + 4
	if oG != 976 {
		i1 = oG
		goto g2
	}
	fu = 0
	MW = m.G1
	oH = m.Env.PyLong_FromLong(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[15]))) = oH
	if oH != 0 {
		goto g3
	}
	oI = 0
	d = oI
	e = oF
	f = fu
	g = oI
	goto a
gY:
	MK = m.G1
	*(*int32)(unsafe.Add(a, uint32(MK+909364+g4+172))) = g6
	ot = iZ + op
	ou = i0 + 1
	if ou != 193 {
		g4 = g4 + 4
		iZ = ot
		i0 = ou
		goto gX
	}
	goto g1
r:
	LR = 0
	bj = bU
	bd = b
	bk = bV
	bl = bW
	bm = LR
	bn = bX
	bo = LR
	goto o
w:
	nW = 1
	LN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < LN {
		c4 = 0
		c5 = nW
		goto v
	}
	LO = LN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = LO
	LP = 0
	if LO == LP {
		LU = nW
		goto aF
	}
	LQ = 0
	bU = LQ
	bV = nW
	bW = LQ
	bX = LP
	goto r
g3:
	MX = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = MX
	oJ = 1
	fv = m.Env.PyTuple_Pack(m, oJ, b)
	a = m.M
	if fv == 0 {
		goto g4
	}
	oK = m.G1
	oL = Fn1197(m, 0, oK+658272, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[16]))) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < oM {
		oO = oL
		goto g5
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = oN
	if oN != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
g6:
	MY = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[16])))
	oO = MZ
g5:
	if oO != 0 {
		goto g7
	}
g4:
	M0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M0 != 0 {
		d = oJ
		e = 1
		f = fu
		g = 0
		goto a
	}
g7:
	M1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M1 != 0 {
		bi = fu
		goto p
	}
	M2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M2 != 0 {
		bi = fu
		goto p
	}
	i2 = m.G1
	oP = 0
	M3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[16])))
	oQ = Fn1197(m, M3, i2+658360, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[17]))) = oQ
	if oQ != 0 {
		goto g8
	}
	M4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M4 != 0 {
		bi = oP
		goto p
	}
g8:
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[18])))
	if M6 == 0 {
		goto g9
	}
	oR = 0
	i3 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[0])))
	M8 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[19])))
	M9 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[20])))
	Na = m.Env.PyObject_SetAttr(m, M7, M8, M9)
	a = m.M
	if Na < oR {
		bi = oR
		goto p
	}
g9:
	i4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if i4 != 0 {
		goto ha
	}
	bi = 0
p:
	LM = 1
	d = LM
	e = LM
	f = bi
	g = 0
	goto a
ha:
	Nb = m.G1
	Nc = m.Env.PyDict_GetItemString(m, i4, Nb+27882)
	a = m.M
	if Nc != 0 {
		goto hb
	}
	oS = 0
	oT = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[0])))
	Ne = m.Env.PyDict_SetItemString(m, i4, oT+27882, Nd)
	a = m.M
	if Ne < oS {
		bi = oS
		goto p
	}
hb:
	oU = 0
	Nf = Fn1198(m)
	a = m.M
	if Nf < oU {
		bi = oU
		goto p
	}
	oV = 0
	Ng = Fn1199(m)
	a = m.M
	if Ng < oV {
		bi = oV
		goto p
	}
	oW = 0
	Nh = Fn1200(m)
	a = m.M
	if Nh < oW {
		bi = oW
		goto p
	}
	oX = 0
	Ni = Fn1201(m)
	a = m.M
	if Ni < oX {
		bi = oX
		goto p
	}
	oY = 0
	Nj = Fn1202(m)
	a = m.M
	if Nj < oY {
		bi = oY
		goto p
	}
	oZ = 0
	Nk = Fn1203(m)
	a = m.M
	if Nk < oZ {
		bi = oZ
		goto p
	}
	g7 = 0
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[21])))
	c8 = Fn1204(m, Nm, g7, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	if c8 == g7 {
		bi = g7
		goto p
	}
	o0 = 0
	o1 = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[1])))
	No = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[21])))
	Np = m.Env.PyDict_SetItem(m, Nn, No, c8)
	a = m.M
	if o0 <= Np {
		goto hc
	}
	bR = 1
	bS = o0
	bT = c8
t:
	Lx = 0
	v = bR
	w = Lx
	x = Lx
	y = bS
	z = bT
d:
	Ly = 0
	W = v
	X = w
	Y = x
	Z = y
	aa = Ly
	ab = Ly
	L = z
g:
	Lz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Lz {
		goto aH
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = LA
	if LA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	ir = W
	is = X
	it = Y
	iu = Z
	iv = ab
	iw = aa
aI:
	nV = 0
	if iu == nV {
		gD = ir
		gE = is
		gF = it
		gG = nV
		gH = iv
		gI = iw
		goto ab
	}
	N = ir
	O = is
	P = it
	Q = nV
	R = iu
	S = iv
	T = iw
i:
	LB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < LB {
		gD = N
		gE = O
		gF = P
		gG = Q
		gH = S
		gI = T
		goto ab
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = LC
	if LC != 0 {
		gD = N
		gE = O
		gF = P
		gG = Q
		gH = S
		gI = T
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	gD = N
	gE = O
	gF = P
	gG = Q
	gH = S
	gI = T
ab:
	if gE == 0 {
		goto hd
	}
	fm = b
	fn = gD
	c3 = gE
	fo = gF
	fp = gG
	fq = gI
	fr = gH
G:
	LK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < LK {
		goto aJ
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = LL
	if LL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aJ:
	bj = 1
	bd = fm
	bk = fn
	bl = fo
	bm = fp
	bn = fq
	bo = fr
	goto o
aK:
	bj = LD
	bd = LE
	bk = LF
	bl = LG
	bm = LH
	bn = LJ
	bo = LI
	goto o
hc:
	o2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < o2 {
		goto aL
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = o3
	if o3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aL:
	i5 = 0
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[22])))
	c9 = Fn1204(m, Nr, i5, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
	o4 = 1
	if c9 == 0 {
		d = o4
		e = 2
		f = i5
		g = 0
		goto a
	}
	o5 = 0
	o6 = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[1])))
	Nt = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[22])))
	Nu = m.Env.PyDict_SetItem(m, Ns, Nt, c9)
	a = m.M
	if !(o5 <= Nu) {
		bR = 2
		bS = o5
		bT = c9
		goto t
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < o7 {
		goto aM
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = o8
	if o8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aM:
	i6 = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Nv
	Nw = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Nw
	Nx = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[25])))
	bw = Fn1204(m, Nx, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	if bw == 0 {
		o9 = 0
		d = o4
		e = 3
		f = o9
		g = o9
		goto a
	}
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[24])))
	g8 = 3
	pc = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[23])))
	dV = Fn1205(m, bw, pc)
	a = m.M
	if dV == 0 {
		fk = g8
		fl = bw
		goto D
	}
	pd = 0
	Ny = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[1])))
	NA = m.Env.PyDict_SetItem(m, Nz, pc, dV)
	a = m.M
	if NA < pd {
		dP = g8
		dQ = pd
		dR = dV
		dS = bw
		goto z
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < pe {
		goto aN
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = pf
	if pf != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
aN:
	dW = Fn1205(m, bw, pb)
	a = m.M
	if dW == 0 {
		fk = g8
		fl = bw
		goto D
	}
	pg = 0
	NB = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[1])))
	ND = m.Env.PyDict_SetItem(m, NC, pb, dW)
	a = m.M
	if ND < pg {
		dP = g8
		dQ = pg
		dR = dW
		dS = bw
		goto z
	}
	ph = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ph {
		goto aO
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = pi
	if pi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aO:
	pj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pj {
		goto aP
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pk
	if pk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aP:
	pl = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = NE
	pm = 1
	NF = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[27])))
	cu = Fn1204(m, NF, b+64, pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	if cu != 0 {
		goto he
	}
	pn = 0
	d = pm
	e = 4
	f = pn
	g = pn
	goto a
D:
	bR = fk
	bS = 0
	bT = fl
	goto t
z:
	v = dP
	w = dQ
	x = 0
	y = dR
	z = dS
	goto d
he:
	po = 4
	NG = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[26])))
	dX = Fn1205(m, cu, pp)
	a = m.M
	if dX == 0 {
		fk = po
		fl = cu
		goto D
	}
	pq = 0
	NH = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[1])))
	NJ = m.Env.PyDict_SetItem(m, NI, pp, dX)
	a = m.M
	if NJ < pq {
		dP = po
		dQ = pq
		dR = dX
		dS = cu
		goto z
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < pr {
		goto aQ
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ps
	if ps != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
aQ:
	pt = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pt {
		goto aR
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pu
	if pu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aR:
	pv = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = NK
	pw = 1
	NL = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[29])))
	cv = Fn1204(m, NL, b+64, pw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	if cv == 0 {
		px = 0
		d = pw
		e = 5
		f = px
		g = px
		goto a
	}
	py = 5
	NM = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[28])))
	dY = Fn1205(m, cv, pz)
	a = m.M
	if dY == 0 {
		fk = py
		fl = cv
		goto D
	}
	pA = 0
	NN = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[1])))
	NP = m.Env.PyDict_SetItem(m, NO, pz, dY)
	a = m.M
	if NP < pA {
		dP = py
		dQ = pA
		dR = dY
		dS = cv
		goto z
	}
	pB = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pB {
		goto aS
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pC
	if pC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aS:
	pD = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pD {
		goto aT
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = pE
	if pE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aT:
	pF = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = NQ
	cw = 1
	NR = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[22])))
	cx = Fn1204(m, NR, b+64, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	if cx == 0 {
		pG = 0
		d = cw
		e = 6
		f = pG
		g = pG
		goto a
	}
	pH = 6
	NS = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[30])))
	dZ = Fn1205(m, cx, pI)
	a = m.M
	if dZ == 0 {
		fk = pH
		fl = cx
		goto D
	}
	pJ = 0
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[1])))
	NV = m.Env.PyDict_SetItem(m, NU, pI, dZ)
	a = m.M
	if NV < pJ {
		dP = pH
		dQ = pJ
		dR = dZ
		dS = cx
		goto z
	}
	pK = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pK {
		goto aU
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pL
	if pL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aU:
	pM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pM {
		goto aV
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pN
	if pN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aV:
	bY = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = NW
	ae1 = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ae1
	NX = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = NX
	ae2 = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae2
	NY = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = NY
	NZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = NZ
	N0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N1
	N2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[39])))
	da = Fn1204(m, N2, b+64, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = da
	if da == 0 {
		pO = 0
		d = cw
		e = 7
		f = pO
		g = pO
		goto a
	}
	cy = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N3
	ae3 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ae3
	N4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N4
	ae4 = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae4
	N5 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N5
	N6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N6
	N7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N7
	N8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N8
	i7 = 0
hf:
	pP = *(*int32)(unsafe.Add(a, uint32(b+64+i7)))
	d0 = Fn1205(m, da, pP)
	a = m.M
	if d0 == 0 {
		goto aW
	}
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[1])))
	Ob = m.Env.PyDict_SetItem(m, Oa, pP, d0)
	a = m.M
	if Ob < 0 {
		goto aW
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pQ {
		goto aX
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pR
	if pR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aX:
	pS = i7 + 4
	if pS != 40 {
		i7 = pS
		goto hf
	}
	pT = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < pT {
		goto aY
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = pU
	if pU != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aY:
	pV = 0
	i8 = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	Od = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[40])))
	Oe = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[41])))
	Of = m.Env.PyDict_SetItem(m, Oc, Od, Oe)
	a = m.M
	if pV <= Of {
		goto hg
	}
	d = cw
	e = 20
	f = pV
	g = 0
	goto a
H:
	d = gA
	e = gB
	f = gC
	g = 0
	goto a
x:
	bU = c0
	bV = c1
	bW = 0
	bX = c2
	goto r
ac:
	Lw = 0
	v = nS
	w = Lw
	x = nT
	y = Lw
	z = nU
	goto d
aZ:
	v = Lu
	w = nR
	x = Lv
	y = 0
	z = nR
	goto d
a0:
	v = 54
	w = aN
	x = Lt
	y = aj
	z = a2
	goto d
O:
	d = 1
	e = ip
	f = iq
	g = 0
	goto a
ad:
	Ls = 0
	v = nQ
	w = Ls
	x = Ls
	y = io
	z = io
	goto d
u:
	W = cl
	X = cm
	Y = cn
	Z = co
	aa = cq
	ab = 0
	L = cp
	goto g
P:
	cl = ij
	cm = ik
	cn = 0
	co = il
	cp = im
	cq = in
	goto u
A:
	N = dJ
	O = 0
	P = dK
	Q = dL
	R = dM
	S = dN
	T = dO
	goto i
j:
	Lr = 0
	dJ = aJ
	dK = Lr
	dL = aK
	dM = aL
	dN = Lr
	dO = aM
	goto A
h:
	aJ = ag
	aK = 0
	aL = ah
	aM = ai
	goto j
B:
	Lq = 0
	aJ = dH
	aK = Lq
	aL = dI
	aM = Lq
	goto j
E:
	aJ = fg
	aK = fh
	aL = fi
	aM = fj
	goto j
e:
	Lp = 0
	N = B
	O = C
	P = Lp
	Q = D
	R = E
	S = Lp
	T = F
	goto i
q:
	B = br
	C = bs
	D = bt
	E = bu
	F = bv
	goto e
Q:
	Lo = 0
	gJ = ie
	gK = b
	gL = ig
	gM = ih
	gN = Lo
	gO = ii
	gP = Lo
	goto Z
f:
	nP = 0
	fm = b
	fn = H
	c3 = I
	fo = J
	fp = nP
	fq = nP
	fr = nP
	goto G
ae:
	H = nN
	I = nO
	J = 0
	goto f
b:
	Ln = 0
	fm = b
	fn = i
	c3 = j
	fo = k
	fp = Ln
	fq = l
	fr = Ln
	goto G
a1:
	i = Ll
	j = nM
	k = Lm
	l = nM
	goto b
R:
	W = 71
	X = bf
	Y = id
	Z = aQ
	aa = bK
	ab = 0
	L = au
	goto g
a2:
	v = 74
	w = aR
	x = Lk
	y = ae
	z = aS
	goto d
af:
	Lj = 0
	v = nJ
	w = nK
	x = Lj
	y = Lj
	z = nL
	goto d
a3:
	aJ = 89
	aK = 0
	aL = aw
	aM = af
	goto j
c:
	Li = 0
	W = p
	X = q
	Y = Li
	Z = r
	aa = s
	ab = Li
	L = t
	goto g
ag:
	p = nF
	q = 0
	r = nG
	s = nH
	t = nI
	goto c
S:
	Lh = 0
	W = h8
	X = Lh
	Y = h9
	Z = ia
	aa = ib
	ab = Lh
	L = ic
	goto g
ah:
	p = 100
	q = nD
	r = nE
	s = an
	t = ax
	goto c
a4:
	Lg = 0
	p = 100
	q = Lg
	r = Lg
	s = an
	t = ax
	goto c
I:
	p = 111
	q = gz
	r = a5
	s = bp
	t = aT
	goto c
a5:
	h8 = 122
	h9 = Lf
	ia = U
	ib = cA
	ic = ay
	goto S
F:
	W = fc
	X = fd
	Y = 0
	Z = aU
	aa = u
	ab = fe
	L = ff
	goto g
m:
	fc = aX
	fd = 0
	fe = aY
	ff = aZ
	goto F
a6:
	Le = 0
	cl = Ld
	cm = Le
	cn = Le
	co = aU
	cp = n
	cq = u
	goto u
a7:
	fc = ko
	fd = cC
	fe = Lc
	ff = n
	goto F
a8:
	i = 201
	j = c
	k = Lb
	l = o
	goto b
J:
	i = gw
	j = gx
	k = 0
	l = gy
	goto b
a9:
	bU = lh
	bV = 238
	bW = 0
	bX = ap
	goto r
ba:
	i = 238
	j = cF
	k = La
	l = ap
	goto b
n:
	K9 = 0
	fm = b
	fn = a9
	c3 = ba
	fo = bb
	fp = K9
	fq = bc
	fr = K9
	goto G
ai:
	a9 = 258
	ba = h
	bb = nC
	bc = A
	goto n
K:
	K8 = 0
	N = 267
	O = aD
	P = K8
	Q = gv
	R = aW
	S = K8
	T = bh
	goto i
C:
	K7 = 0
	N = 284
	O = bF
	P = K7
	Q = dF
	R = a8
	S = K7
	T = dG
	goto i
bb:
	K6 = 0
	N = 307
	O = cH
	P = K6
	Q = K5
	R = aF
	S = K6
	T = G
	goto i
bc:
	K4 = 0
	N = l6
	O = cI
	P = K4
	Q = K3
	R = aF
	S = K4
	T = G
	goto i
bd:
	K2 = 0
	LD = KY
	LE = b
	LF = KZ
	LG = K0
	LH = K2
	LI = K2
	LJ = K1
	goto aK
be:
	KY = cJ
	KZ = 343
	K0 = 0
	K1 = cK
	goto bd
k:
	d = aG
	e = aH
	f = 0
	g = aI
	goto a
bf:
	aG = mr
	aH = 353
	aI = KX
	goto k
bg:
	B = 372
	C = bP
	D = 0
	E = KV
	F = KW
	goto e
bh:
	aG = eJ
	aH = 379
	aI = KU
	goto k
bi:
	i = GC
	j = cL
	k = GB
	l = eS
	goto b
bj:
	aG = mP
	aH = 380
	aI = KT
	goto k
bk:
	KS = 0
	dJ = eW
	dK = KS
	dL = KS
	dM = bI
	dN = cN
	dO = KR
	goto A
T:
	KQ = 0
	bj = h4
	bd = b
	bk = h5
	bl = KQ
	bm = KQ
	bn = h6
	bo = h7
	goto o
bl:
	KP = 0
	W = 384
	X = KO
	Y = KP
	Z = 0
	aa = KP
	ab = ci
	L = eY
	goto g
bm:
	KN = 0
	W = hR
	X = KK
	Y = KL
	Z = KM
	aa = KN
	ab = KN
	L = cj
	goto g
bn:
	KK = 0
	KL = cQ
	KM = KJ
	goto bm
bo:
	KI = 0
	KK = KI
	KL = KI
	KM = IG
	goto bm
aj:
	bU = gn
	bV = nA
	bW = cS
	bX = nB
	goto r
bp:
	gu = 0
	if nz == gu {
		ir = nv
		is = nw
		it = nx
		iu = ny
		iv = gu
		iw = gu
		goto aI
	}
	W = nv
	X = nw
	Y = nx
	Z = ny
	aa = gu
	ab = gu
	L = nz
	goto g
y:
	aeL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aeM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aeN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1221(m, gr, aeL, aeM, aeN)
	a = m.M
	nv = cV
	nw = cW
	nx = cX
	ny = cY
	nz = cZ
	goto bp
U:
	cV = h0
	cW = h1
	cX = h2
	cY = h3
	cZ = 0
	goto y
bq:
	KH = 1
	aG = KH
	aH = KH
	aI = KG
	goto k
aW:
	KF = 0
	v = 7
	w = KF
	x = KF
	y = d0
	z = da
	goto d
hg:
	i9 = 0
	ja = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	Oh = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[42])))
	Oi = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[43])))
	Oj = m.Env.PyDict_SetItem(m, Og, Oh, Oi)
	a = m.M
	if !(i9 <= Oj) {
		d = cw
		e = 48
		f = i9
		g = 0
		goto a
	}
	pW = 51
	Ok = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[37])))
	fw = Fn1206(m, Ol)
	a = m.M
	if fw == 0 {
		gA = cw
		gB = pW
		gC = i9
		goto H
	}
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pX
	Om = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = On
	d1 = Fn1207(m, fw, b+68, -2147483647)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < pY {
		goto br
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = pZ
	if pZ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
br:
	if d1 == 0 {
		c0 = cw
		c1 = pW
		c2 = pX
		goto x
	}
	p0 = 0
	p1 = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[1])))
	Op = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[44])))
	Oq = m.Env.PyDict_SetItem(m, Oo, Op, d1)
	a = m.M
	if !(p0 <= Oq) {
		bR = 51
		bS = p0
		bT = d1
		goto t
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < p2 {
		goto bs
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = p3
	if p3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bs:
	Or = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[34])))
	d2 = Fn1206(m, Os)
	a = m.M
	if d2 == 0 {
		p4 = 0
		d = cw
		e = 54
		f = p4
		g = p4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	jb = 0
	p5 = 54
	aN = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if aN == jb {
		nS = p5
		nT = jb
		nU = d2
		goto ac
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < p6 {
		goto bt
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = p7
	if p7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bt:
	p8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < p8 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = p8 + 1
hh:
	aj = Fn1208(m, aN)
	a = m.M
	if aj == 0 {
		Lu = p5
		nR = aN
		Lv = jb
		goto aZ
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < p9 {
		goto bu
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qa
	if qa != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bu:
	a2 = Fn1209(m, aj)
	a = m.M
	if a2 == 0 {
		qb = 0
		B = 54
		C = aN
		D = qb
		E = aj
		F = qb
		goto e
	}
	jc = 0
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[45])))
	Ot = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[46])))
	jd = Fn1210(m, a2, aj, qd, qd, Ot, jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jd
	if jd == jc {
		Lt = jc
		goto a0
	}
	if aj == aN {
		goto hi
	}
	qe = 0
	Ou = m.G1
	Ov = m.Env.PyDict_SetItemString(m, jd, Ou+104743, aN)
	a = m.M
	if Ov < qe {
		Lt = qe
		goto a0
	}
hi:
	qf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qf {
		goto bv
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qg
	if qg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bv:
	fx = 55
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		bR = fx
		bS = aj
		bT = a2
		goto t
	}
	qh = 0
	qi = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[47])))
	Ox = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[48])))
	Oy = m.Env.PyDict_SetItem(m, bx, Ow, Ox)
	a = m.M
	if Oy < qh {
		v = fx
		w = bx
		x = qh
		y = aj
		z = a2
		goto d
	}
	qj = 0
	qk = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[49])))
	OA = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[50])))
	OB = m.Env.PyDict_SetItem(m, bx, Oz, OA)
	a = m.M
	if OB < qj {
		v = fx
		w = bx
		x = qj
		y = aj
		z = a2
		goto d
	}
	je = 0
	fy = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[51])))
	OD = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[46])))
	OE = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[1])))
	OF = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[52])))
	bZ = Fn1211(m, fy+658048, je, OC, OD, OE, OF)
	a = m.M
	if bZ == je {
		v = fx
		w = bx
		x = je
		y = aj
		z = a2
		goto d
	}
	OG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = bx
	fz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fz {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fz + 1
	if fz == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fz
	if fz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ak:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OH = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	OI = m.G9
	OJ = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[53])))
	if OH != OI {
		goto hj
	}
	OK = m.Env.PyDict_SetItem(m, jf, ql, bZ)
	a = m.M
	qm = OK
hk:
	qn = 0
	if qm < qn {
		p = fx
		q = qn
		r = aj
		s = bZ
		t = a2
		goto c
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < qo {
		goto bw
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = qp
	if qp != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bw:
	OM = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[45])))
	OO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	db = Fn1212(m, a2, ON, aj, OO)
	a = m.M
	if db != 0 {
		goto hl
	}
	qq = 0
	v = 54
	w = qq
	x = qq
	y = aj
	z = a2
	goto d
hj:
	OL = m.Env.PyObject_SetItem(m, jf, ql, bZ)
	a = m.M
	qm = OL
	goto hk
hl:
	OP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	qr = 0
	qs = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[1])))
	OR = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[45])))
	OS = m.Env.PyDict_SetItem(m, OQ, OR, db)
	a = m.M
	if !(qr <= OS) {
		p = 54
		q = qr
		r = aj
		s = db
		t = a2
		goto c
	}
	qt = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < qt {
		goto bx
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = qu
	if qu != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bx:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qv = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < qv {
		goto by
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = qw
	if qw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < qx {
		goto bz
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = qy
	if qy != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bz:
	qz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < qz {
		goto bA
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = qA
	if qA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bA:
	OT = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[34])))
	d3 = Fn1206(m, OU)
	a = m.M
	if d3 == 0 {
		ip = 58
		iq = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	as = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if as == 0 {
		dH = 58
		dI = d3
		goto B
	}
	qB = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < qB {
		goto bB
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = qC
	if qC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bB:
	qD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qD {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = qD + 1
hm:
	qE = Fn1208(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qE
	g9 = 58
	if qE == 0 {
		nQ = g9
		io = as
		goto ad
	}
	qF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qF {
		goto bC
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = qG
	if qG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bC:
	OV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = Fn1209(m, OV)
	a = m.M
	if aO == 0 {
		fk = g9
		fl = as
		goto D
	}
	qH = m.G1
	jh = 0
	OW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[54])))
	OX = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[46])))
	ak = Fn1210(m, aO, OW, qI, qI, OX, jh)
	a = m.M
	if ak == jh {
		dP = g9
		dQ = jh
		dR = aO
		dS = as
		goto z
	}
	OY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if OY == as {
		goto hn
	}
	qJ = 0
	OZ = m.G1
	O0 = m.Env.PyDict_SetItemString(m, ak, OZ+104743, as)
	a = m.M
	if O0 < qJ {
		ij = g9
		ik = qJ
		il = aO
		im = as
		in = ak
		goto P
	}
hn:
	qK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qK {
		goto bD
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = qL
	if qL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bD:
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		aJ = 59
		aK = 0
		aL = aO
		aM = ak
		goto j
	}
	qM = 0
	ji = 59
	qN = m.G1
	O1 = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[47])))
	O2 = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[48])))
	O3 = m.Env.PyDict_SetItem(m, by, O1, O2)
	a = m.M
	if O3 < qM {
		ij = ji
		ik = qM
		il = aO
		im = by
		in = ak
		goto P
	}
	qO = 0
	qP = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[49])))
	O5 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[50])))
	O6 = m.Env.PyDict_SetItem(m, by, O4, O5)
	a = m.M
	if O6 < qO {
		ij = ji
		ik = qO
		il = aO
		im = by
		in = ak
		goto P
	}
	qQ = 0
	fA = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[55])))
	O8 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[46])))
	O9 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[1])))
	Pa = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[56])))
	b0 = Fn1211(m, fA+658064, qQ, O7, O8, O9, Pa)
	a = m.M
	if b0 == 0 {
		cl = ji
		cm = 0
		cn = qQ
		co = aO
		cp = by
		cq = ak
		goto u
	}
	Pb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = by
	fB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fB + 1
	if fB == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fB
	if fB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
al:
	Pc = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Pd = m.G9
	Pe = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[57])))
	if Pc != Pd {
		goto ho
	}
	Pf = m.Env.PyDict_SetItem(m, ak, qR, b0)
	a = m.M
	qS = Pf
hp:
	qT = 0
	if qT <= qS {
		goto hq
	}
	B = 59
	C = b0
	D = qT
	E = aO
	F = ak
	goto e
ho:
	Pg = m.Env.PyObject_SetItem(m, ak, qR, b0)
	a = m.M
	qS = Pg
	goto hp
hq:
	qU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qU {
		goto bE
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qV
	if qV != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bE:
	qW = 58
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[54])))
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dc = Fn1212(m, aO, Pi, Pj, ak)
	a = m.M
	if dc == 0 {
		ag = qW
		ah = aO
		ai = ak
		goto h
	}
	Pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
	a = m.M
	qX = 0
	qY = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[1])))
	Pm = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[54])))
	Pn = m.Env.PyDict_SetItem(m, Pl, Pm, dc)
	a = m.M
	if !(qX <= Pn) {
		qZ = 0
		N = qW
		O = dc
		P = qZ
		Q = qX
		R = aO
		S = qZ
		T = ak
		goto i
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < q0 {
		goto bF
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = q1
	if q1 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bF:
	q2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < q2 {
		goto bG
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = q3
	if q3 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bG:
	q4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < q4 {
		goto bH
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = q5
	if q5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bH:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q6 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < q6 {
		goto bI
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = q7
	if q7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
bI:
	q8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q8
	Po = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[34])))
	jk = Fn1206(m, Pp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk
	if jk == 0 {
		a0 = 1
		K = b
		a1 = 62
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jk
	jl = 1
	a3 = m.Env.PyTuple_FromArray(m, b+64, jl)
	a = m.M
	if a3 == 0 {
		d = jl
		e = 62
		f = q8
		g = 0
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q9 = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < q9 {
		goto bJ
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = ra
	if ra != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	rb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < rb {
		rc = a3
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = rb + 1
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rc = Pq
hr:
	ha = 62
	ac = Fn1208(m, rc)
	a = m.M
	if ac == 0 {
		dH = ha
		dI = a3
		goto B
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rd = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < rd {
		goto bK
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = re
	if re != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
bK:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jo
	jp = Fn1209(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jp
	if jp == jo {
		fg = ha
		fh = jo
		fi = a3
		fj = ac
		goto E
	}
	jq = 0
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[58])))
	Pr = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[46])))
	al = Fn1210(m, jp, ac, rg, rg, Pr, jq)
	a = m.M
	if al == jq {
		fg = ha
		fh = jq
		fi = a3
		fj = ac
		goto E
	}
	if ac == a3 {
		goto hs
	}
	rh = 0
	Ps = m.G1
	Pt = m.Env.PyDict_SetItemString(m, al, Ps+104743, a3)
	a = m.M
	if Pt < rh {
		br = ha
		bs = al
		bt = rh
		bu = a3
		bv = ac
		goto q
	}
hs:
	ri = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ri {
		goto bL
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = rj
	if rj != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bL:
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		i = 63
		j = al
		k = 0
		l = ac
		goto b
	}
	rk = 0
	jr = 63
	rl = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[47])))
	Pv = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[48])))
	Pw = m.Env.PyDict_SetItem(m, bz, Pu, Pv)
	a = m.M
	if Pw < rk {
		br = jr
		bs = al
		bt = rk
		bu = bz
		bv = ac
		goto q
	}
	rm = 0
	rn = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[49])))
	Py = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[50])))
	Pz = m.Env.PyDict_SetItem(m, bz, Px, Py)
	a = m.M
	if Pz < rm {
		br = jr
		bs = al
		bt = rm
		bu = bz
		bv = ac
		goto q
	}
	js = 0
	fC = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[59])))
	PB = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[46])))
	PC = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	PD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[60])))
	b1 = Fn1211(m, fC+658080, js, PA, PB, PC, PD)
	a = m.M
	if b1 == js {
		br = jr
		bs = al
		bt = js
		bu = bz
		bv = ac
		goto q
	}
	PE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = bz
	fD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fD + 1
	if fD == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fD
	if fD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
am:
	PF = *(*int32)(unsafe.Add(a, uint32(al)+4))
	PG = m.G9
	PH = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[61])))
	if PF != PG {
		goto ht
	}
	PI = m.Env.PyDict_SetItem(m, al, ro, b1)
	a = m.M
	rp = PI
hu:
	rq = 0
	if rq <= rp {
		goto hv
	}
	p = 63
	q = al
	r = rq
	s = ac
	t = b1
	goto c
ht:
	PJ = m.Env.PyObject_SetItem(m, al, ro, b1)
	a = m.M
	rp = PJ
	goto hu
hv:
	rr = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < rr {
		goto bM
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = rs
	if rs != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bM:
	PK = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PM = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[58])))
	dd = Fn1212(m, PL, PM, ac, al)
	a = m.M
	if dd == 0 {
		i = 62
		j = al
		k = 0
		l = ac
		goto b
	}
	PN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	rt = 0
	ru = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[1])))
	PP = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[58])))
	PQ = m.Env.PyDict_SetItem(m, PO, PP, dd)
	a = m.M
	if !(rt <= PQ) {
		p = 62
		q = al
		r = rt
		s = ac
		t = dd
		goto c
	}
	rv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < rv {
		goto bN
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = rw
	if rw != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bN:
	rx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < rx {
		goto bO
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ry
	if ry != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bO:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rz = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < rz {
		goto bP
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = rA
	if rA != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
bP:
	rB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rB
	rC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < rC {
		goto bQ
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = rD
	if rD != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bQ:
	PR = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[34])))
	d4 = Fn1206(m, PS)
	a = m.M
	if d4 == 0 {
		d = jl
		e = 66
		f = rB
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d4
	rE = 1
	rF = m.Env.PyTuple_FromArray(m, b+64, rE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rF
	if rF == 0 {
		ie = rE
		ig = 66
		ih = 0
		ii = d4
		goto Q
	}
	rG = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < rG {
		goto bR
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = rH
	if rH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bR:
	de = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rI = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < rI {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = rI + 1
hw:
	rJ = 1
	ad = Fn1208(m, de)
	a = m.M
	if ad == 0 {
		bU = rJ
		bV = 66
		bW = 0
		bX = de
		goto r
	}
	rK = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < rK {
		goto bS
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = rL
	if rL != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bS:
	rM = 66
	aP = Fn1209(m, ad)
	a = m.M
	if aP == 0 {
		nN = rM
		nO = ad
		goto ae
	}
	ju = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[62])))
	PT = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[46])))
	am = Fn1210(m, aP, ad, rO, rO, PT, ju)
	a = m.M
	if am == ju {
		i = rM
		j = ad
		k = ju
		l = aP
		goto b
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == jv {
		hb = jv
		goto bT
	}
	rP = 0
	PU = m.G1
	PV = m.Env.PyDict_SetItemString(m, am, PU+104743, jv)
	a = m.M
	if rP <= PV {
		goto hx
	}
	p = 66
	q = ad
	r = rP
	s = aP
	t = am
	goto c
bT:
	rQ = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < rQ {
		goto bU
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = rR
	if rR != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
bU:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	jx = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jx
	fE = 67
	if jx == jw {
		p = fE
		q = ad
		r = jw
		s = aP
		t = am
		goto c
	}
	rS = 0
	rT = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[47])))
	PY = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[48])))
	PZ = m.Env.PyDict_SetItem(m, jx, PX, PY)
	a = m.M
	if PZ < rS {
		p = fE
		q = ad
		r = rS
		s = aP
		t = am
		goto c
	}
	rU = m.G1
	rV = 0
	P0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P1 = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[49])))
	P2 = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[50])))
	P3 = m.Env.PyDict_SetItem(m, P0, P1, P2)
	a = m.M
	if P3 < rV {
		p = fE
		q = ad
		r = rV
		s = aP
		t = am
		goto c
	}
	jy = 0
	fF = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[63])))
	P5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[46])))
	P6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	P7 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[64])))
	b2 = Fn1211(m, fF+658096, jy, P4, P5, P6, P7)
	a = m.M
	if b2 == jy {
		p = fE
		q = ad
		r = jy
		s = aP
		t = am
		goto c
	}
	P8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = jz
	rW = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < rW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = rW + 1
	jA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rX = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < rX {
		goto an
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = rY
	if rY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	P9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Qa = m.G9
	Qb = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[65])))
	if P9 != Qa {
		goto hy
	}
	Qc = m.Env.PyDict_SetItem(m, am, rZ, b2)
	a = m.M
	r0 = Qc
hz:
	r1 = 0
	if r1 <= r0 {
		goto hA
	}
	W = fE
	X = ad
	Y = r1
	Z = b2
	aa = aP
	ab = 0
	L = am
	goto g
hx:
	PW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hb = PW
	goto bT
hy:
	Qd = m.Env.PyObject_SetItem(m, am, rZ, b2)
	a = m.M
	r0 = Qd
	goto hz
hA:
	r2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < r2 {
		goto bV
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = r3
	if r3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bV:
	r4 = 66
	Qe = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[62])))
	df = Fn1212(m, aP, Qf, ad, am)
	a = m.M
	if df == 0 {
		p = r4
		q = ad
		r = 0
		s = aP
		t = am
		goto c
	}
	Qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	r5 = 0
	r6 = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[1])))
	Qi = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[62])))
	Qj = m.Env.PyDict_SetItem(m, Qh, Qi, df)
	a = m.M
	if !(r5 <= Qj) {
		W = r4
		X = ad
		Y = r5
		Z = df
		aa = aP
		ab = 0
		L = am
		goto g
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < r7 {
		goto bW
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = r8
	if r8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bW:
	r9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < r9 {
		goto bX
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = sa
	if sa != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bX:
	sb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sb {
		goto bY
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sc
	if sc != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bY:
	sd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < sd {
		goto bZ
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = se
	if se != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bZ:
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[34])))
	d5 = Fn1206(m, Ql)
	a = m.M
	if d5 == 0 {
		sf = 0
		d = rJ
		e = 70
		f = sf
		g = sf
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d5
	sg = 0
	sh = 70
	at = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if at == 0 {
		H = sh
		I = d5
		J = sg
		goto f
	}
	si = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < si {
		goto b0
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = sj
	if sj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
b0:
	sk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < sk {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = sk + 1
hB:
	au = Fn1208(m, at)
	a = m.M
	if au == 0 {
		Ll = sh
		Lm = sg
		nM = at
		goto a1
	}
	sl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < sl {
		goto b1
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = sm
	if sm != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b1:
	fG = 70
	bf = Fn1209(m, au)
	a = m.M
	if bf == 0 {
		sn = 0
		p = fG
		q = sn
		r = sn
		s = at
		t = au
		goto c
	}
	so = 0
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[66])))
	Qm = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[46])))
	aQ = Fn1210(m, bf, au, sq, sq, Qm, so)
	a = m.M
	if aQ == 0 {
		sr = 0
		W = fG
		X = bf
		Y = so
		Z = sr
		aa = at
		ab = sr
		L = au
		goto g
	}
	if au == at {
		goto hC
	}
	ss = 0
	Qn = m.G1
	Qo = m.Env.PyDict_SetItemString(m, aQ, Qn+104743, at)
	a = m.M
	if !(ss <= Qo) {
		W = fG
		X = bf
		Y = ss
		Z = aQ
		aa = at
		ab = 0
		L = au
		goto g
	}
hC:
	st = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < st {
		goto b2
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = su
	if su != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b2:
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		v = 71
		w = bf
		x = 0
		y = aQ
		z = au
		goto d
	}
	sv = 0
	sw = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[67])))
	Qq = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[44])))
	Qr = m.Env.PyDict_SetItem(m, bK, Qp, Qq)
	a = m.M
	if Qr < sv {
		id = sv
		goto R
	}
	sx = 0
	sy = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[47])))
	Qt = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[44])))
	Qu = m.Env.PyDict_SetItem(m, bK, Qs, Qt)
	a = m.M
	if Qu < sx {
		id = sx
		goto R
	}
	sz = 0
	sA = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[49])))
	Qw = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[44])))
	Qx = m.Env.PyDict_SetItem(m, bK, Qv, Qw)
	a = m.M
	if Qx < sz {
		id = sz
		goto R
	}
	jB = 0
	fH = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[68])))
	Qz = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[46])))
	QA = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	QB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[69])))
	jC = Fn1211(m, fH+658112, jB, Qy, Qz, QA, QB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jC
	if jC == jB {
		id = jB
		goto R
	}
	QC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jC)
	a = m.M
	QD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(QD)+76)) = bK
	fI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fI + 1
	if fI == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fI
	if fI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ao:
	QE = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	QF = m.G9
	QG = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[70])))
	sC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if QE != QF {
		goto hD
	}
	QH = m.Env.PyDict_SetItem(m, aQ, sB, sC)
	a = m.M
	sD = QH
hE:
	sE = 0
	if sE <= sD {
		goto hF
	}
	v = 71
	w = bf
	x = sE
	y = aQ
	z = au
	goto d
hD:
	QI = m.Env.PyObject_SetItem(m, aQ, sB, sC)
	a = m.M
	sD = QI
	goto hE
hF:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sF = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < sF {
		goto b3
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = sG
	if sG != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
b3:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jE
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[66])))
	jF = Fn1212(m, bf, QK, au, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jF
	if jF == jE {
		v = fG
		w = bf
		x = jE
		y = aQ
		z = au
		goto d
	}
	QL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	sH = 0
	sI = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[1])))
	QN = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[66])))
	QO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QP = m.Env.PyDict_SetItem(m, QM, QN, QO)
	a = m.M
	if QP < sH {
		v = fG
		w = bf
		x = sH
		y = aQ
		z = au
		goto d
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sJ = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < sJ {
		goto b4
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = sK
	if sK != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	sL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < sL {
		goto b5
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = sM
	if sM != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b5:
	sN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < sN {
		goto b6
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = sO
	if sO != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b6:
	sP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < sP {
		goto b7
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = sQ
	if sQ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
b7:
	QQ = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[34])))
	d6 = Fn1206(m, QR)
	a = m.M
	if d6 == 0 {
		ip = 74
		iq = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	jH = 0
	sR = 74
	aR = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if aR == jH {
		nS = sR
		nT = jH
		nU = d6
		goto ac
	}
	sS = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < sS {
		goto b8
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = sT
	if sT != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
b8:
	sU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < sU {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = sU + 1
hG:
	ae = Fn1208(m, aR)
	a = m.M
	if ae == 0 {
		Lu = sR
		nR = aR
		Lv = jH
		goto aZ
	}
	sV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < sV {
		goto b9
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = sW
	if sW != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b9:
	aS = Fn1209(m, ae)
	a = m.M
	if aS == 0 {
		sX = 0
		B = 74
		C = aR
		D = sX
		E = ae
		F = sX
		goto e
	}
	jI = 0
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[71])))
	QS = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[46])))
	jJ = Fn1210(m, aS, ae, sZ, sZ, QS, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jJ
	if jJ == jI {
		Lk = jI
		goto a2
	}
	if ae == aR {
		goto hH
	}
	s0 = 0
	QT = m.G1
	QU = m.Env.PyDict_SetItemString(m, jJ, QT+104743, aR)
	a = m.M
	if QU < s0 {
		Lk = s0
		goto a2
	}
hH:
	s1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < s1 {
		goto ca
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = s2
	if s2 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ca:
	d7 = 75
	bg = m.Env.PyDict_New(m)
	a = m.M
	if bg == 0 {
		bR = d7
		bS = ae
		bT = aS
		goto t
	}
	s3 = 0
	s4 = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[67])))
	QW = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[44])))
	QX = m.Env.PyDict_SetItem(m, bg, QV, QW)
	a = m.M
	if QX < s3 {
		v = d7
		w = bg
		x = s3
		y = ae
		z = aS
		goto d
	}
	s5 = 0
	s6 = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[47])))
	QZ = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[44])))
	Q0 = m.Env.PyDict_SetItem(m, bg, QY, QZ)
	a = m.M
	if Q0 < s5 {
		v = d7
		w = bg
		x = s5
		y = ae
		z = aS
		goto d
	}
	s7 = 0
	s8 = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[49])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[44])))
	Q3 = m.Env.PyDict_SetItem(m, bg, Q1, Q2)
	a = m.M
	if Q3 < s7 {
		v = d7
		w = bg
		x = s7
		y = ae
		z = aS
		goto d
	}
	jK = 0
	fJ = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[72])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[46])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[73])))
	b3 = Fn1211(m, fJ+658128, jK, Q4, Q5, Q6, Q7)
	a = m.M
	if b3 == jK {
		v = d7
		w = bg
		x = jK
		y = ae
		z = aS
		goto d
	}
	Q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = bg
	fK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fK {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fK + 1
	if fK == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fK
	if fK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ap:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q9 = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	Ra = m.G9
	Rb = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[74])))
	if Q9 != Ra {
		goto hI
	}
	Rc = m.Env.PyDict_SetItem(m, jL, s9, b3)
	a = m.M
	ta = Rc
hJ:
	tb = 0
	if ta < tb {
		p = d7
		q = tb
		r = ae
		s = b3
		t = aS
		goto c
	}
	tc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < tc {
		goto cb
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = td
	if td != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cb:
	Re = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[71])))
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dg = Fn1212(m, aS, Rf, ae, Rg)
	a = m.M
	if dg != 0 {
		goto hK
	}
	te = 0
	v = 74
	w = te
	x = te
	y = ae
	z = aS
	goto d
hI:
	Rd = m.Env.PyObject_SetItem(m, jL, s9, b3)
	a = m.M
	ta = Rd
	goto hJ
hK:
	Rh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
	a = m.M
	tf = 0
	tg = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[1])))
	Rj = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[71])))
	Rk = m.Env.PyDict_SetItem(m, Ri, Rj, dg)
	a = m.M
	if !(tf <= Rk) {
		p = 74
		q = tf
		r = ae
		s = dg
		t = aS
		goto c
	}
	th = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < th {
		goto cc
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ti
	if ti != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cc:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tj = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < tj {
		goto cd
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = tk
	if tk != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	tl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < tl {
		goto ce
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = tm
	if tm != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ce:
	tn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < tn {
		goto cf
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = to
	if to != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cf:
	tp = 0
	tq = 1
	hc = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[4])))
	tr = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[75])))
	Rm = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[46])))
	Rn = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[76])))
	bA = Fn1210(m, tp, Rl, tr, tr, Rm, Rn)
	a = m.M
	if bA == 0 {
		d = tq
		e = 78
		f = tp
		g = 0
		goto a
	}
	Ro = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Rp = m.G9
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[4])))
	tu = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[77])))
	if Ro != Rp {
		goto hL
	}
	Rq = m.Env.PyDict_SetItem(m, bA, tu, tt)
	a = m.M
	tv = Rq
hM:
	jN = 0
	if jN <= tv {
		goto hN
	}
	aJ = 85
	aK = 0
	aL = bA
	aM = jN
	goto j
hL:
	Rr = m.Env.PyObject_SetItem(m, bA, tu, tt)
	a = m.M
	tv = Rr
	goto hM
hN:
	tw = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[4])))
	Rt = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[75])))
	Ru = m.G8
	dh = Fn1212(m, Ru, Rt, Rs, bA)
	a = m.M
	if dh == 0 {
		aJ = 78
		aK = 0
		aL = bA
		aM = jN
		goto j
	}
	Rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dh)
	a = m.M
	tx = 0
	ty = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[1])))
	Rx = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[75])))
	Ry = m.Env.PyDict_SetItem(m, Rw, Rx, dh)
	a = m.M
	if !(tx <= Ry) {
		v = 78
		w = tx
		x = 0
		y = bA
		z = dh
		goto d
	}
	tz = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < tz {
		goto cg
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = tA
	if tA != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cg:
	tB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < tB {
		goto ch
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = tC
	if tC != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ch:
	Rz = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[75])))
	d8 = Fn1206(m, RA)
	a = m.M
	if d8 == 0 {
		tD = 0
		d = tq
		e = 89
		f = tD
		g = tD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d8
	av = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if av == 0 {
		dH = 89
		dI = d8
		goto B
	}
	tE = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < tE {
		goto ci
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = tF
	if tF != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ci:
	tG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < tG {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = tG + 1
hO:
	tH = Fn1208(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tH
	hd = 89
	if tH == 0 {
		nQ = hd
		io = av
		goto ad
	}
	tI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < tI {
		goto cj
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = tJ
	if tJ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cj:
	jO = 0
	RB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aw = Fn1209(m, RB)
	a = m.M
	if aw == jO {
		nJ = hd
		nK = jO
		nL = av
		goto af
	}
	jP = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tK = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[78])))
	RD = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[46])))
	RE = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[79])))
	af = Fn1210(m, aw, RC, tK, tK, RD, RE)
	a = m.M
	if af == 0 {
		dP = hd
		dQ = jO
		dR = aw
		dS = av
		goto z
	}
	RF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if RF == av {
		goto hP
	}
	tL = 0
	RG = m.G1
	RH = m.Env.PyDict_SetItemString(m, af, RG+104743, av)
	a = m.M
	if RH < tL {
		p = hd
		q = tL
		r = aw
		s = af
		t = av
		goto c
	}
hP:
	tM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < tM {
		goto ck
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = tN
	if tN != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ck:
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		goto a3
	}
	tO = 0
	tP = 89
	tQ = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[80])))
	RJ = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[45])))
	RK = m.Env.PyDict_SetItem(m, b4, RI, RJ)
	a = m.M
	if RK < tO {
		p = tP
		q = tO
		r = aw
		s = af
		t = b4
		goto c
	}
	RL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	RM = m.G9
	RN = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[81])))
	if RL != RM {
		goto hQ
	}
	RO = m.Env.PyDict_SetItem(m, af, tR, b4)
	a = m.M
	tS = RO
hR:
	tT = 0
	if tS < tT {
		p = tP
		q = tT
		r = aw
		s = af
		t = b4
		goto c
	}
	tU = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < tU {
		goto cl
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = tV
	if tV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cl:
	RQ = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[78])))
	RS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB = Fn1212(m, aw, RR, RS, af)
	a = m.M
	if bB == 0 {
		goto a3
	}
	RT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	RU = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[26])))
	jQ = Fn1206(m, RV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jQ
	he = 88
	if jQ == 0 {
		nF = he
		nG = aw
		nH = af
		nI = bB
		goto ag
	}
	tW = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tW
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hf
	RW = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cz
	if cz == hf {
		p = he
		q = hf
		r = aw
		s = af
		t = bB
		goto c
	}
	tX = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < tX {
		tY = jQ
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = tX + 1
	RX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	tY = RX
hS:
	fL = m.Env.PyObject_Vectorcall(m, tY, b+68, int32(-2147483648), cz)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < tZ {
		goto cm
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = t0
	if t0 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t1 = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < t1 {
		goto cn
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = t2
	if t2 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
cn:
	t3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t3
	if fL == t3 {
		p = he
		q = hf
		r = aw
		s = af
		t = bB
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	t4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t4
	d9 = Fn1207(m, fL, b+68, -2147483647)
	a = m.M
	t5 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < t5 {
		goto co
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = t6
	if t6 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
co:
	if d9 == 0 {
		h8 = he
		h9 = t4
		ia = aw
		ib = af
		ic = bB
		goto S
	}
	t7 = 0
	t8 = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[1])))
	RZ = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[78])))
	R0 = m.Env.PyDict_SetItem(m, RY, RZ, d9)
	a = m.M
	if t7 <= R0 {
		goto hT
	}
	W = 89
	X = d9
	Y = t7
	Z = aw
	aa = af
	ab = 0
	L = bB
	goto g
hQ:
	RP = m.Env.PyObject_SetItem(m, af, tR, b4)
	a = m.M
	tS = RP
	goto hR
hT:
	t9 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < t9 {
		goto cp
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ua
	if ua != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
cp:
	ub = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ub {
		goto cq
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = uc
	if uc != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cq:
	ud = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ud {
		goto cr
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ue
	if ue != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cr:
	uf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < uf {
		goto cs
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ug
	if ug != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cs:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uh = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < uh {
		goto ct
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = ui
	if ui != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
ct:
	uj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uj
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[75])))
	jT = Fn1206(m, R2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jT
	if jT == 0 {
		a0 = 1
		K = b
		a1 = 100
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jT
	jU = 1
	a4 = m.Env.PyTuple_FromArray(m, b+64, jU)
	a = m.M
	if a4 == 0 {
		d = jU
		e = 100
		f = uj
		g = 0
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uk = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < uk {
		goto cu
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = ul
	if ul != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	um = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < um {
		un = a4
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = um + 1
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	un = R3
hU:
	jW = 100
	an = Fn1208(m, un)
	a = m.M
	if an == 0 {
		dH = jW
		dI = a4
		goto B
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uo = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < uo {
		goto cv
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = up
	if up != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
cv:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hg
	jY = Fn1209(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jY
	if jY == hg {
		fg = jW
		fh = hg
		fi = a4
		fj = an
		goto E
	}
	jZ = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[83])))
	R4 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[46])))
	R5 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[84])))
	ax = Fn1210(m, jY, an, uq, uq, R4, R5)
	a = m.M
	if ax == 0 {
		fg = jW
		fh = hg
		fi = a4
		fj = an
		goto E
	}
	if an == a4 {
		goto hV
	}
	ur = 0
	R6 = m.G1
	R7 = m.Env.PyDict_SetItemString(m, ax, R6+104743, a4)
	a = m.M
	if R7 < ur {
		nD = ur
		nE = a4
		goto ah
	}
hV:
	us = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < us {
		goto cw
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ut
	if ut != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cw:
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		goto a4
	}
	uu = 0
	uv = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[85])))
	R9 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[54])))
	Sa = m.Env.PyDict_SetItem(m, b5, R8, R9)
	a = m.M
	if Sa < uu {
		nD = uu
		nE = b5
		goto ah
	}
	Sb = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Sc = m.G9
	Sd = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Sd)+uint32(_consts[81])))
	if Sb != Sc {
		goto hW
	}
	Se = m.Env.PyDict_SetItem(m, ax, uw, b5)
	a = m.M
	ux = Se
hX:
	uy = 0
	if ux < uy {
		nD = uy
		nE = b5
		goto ah
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < uz {
		goto cx
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = uA
	if uA != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cx:
	Sg = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Si = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[83])))
	bC = Fn1212(m, Sh, Si, an, ax)
	a = m.M
	if bC == 0 {
		goto a4
	}
	Sj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[26])))
	ea = Fn1206(m, Sl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	hh = 99
	if ea == fM {
		p = hh
		q = fM
		r = bC
		s = an
		t = ax
		goto c
	}
	uB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uB
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Sm
	Sn = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[82])))
	if di == 0 {
		p = hh
		q = fM
		r = bC
		s = an
		t = ax
		goto c
	}
	uC = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < uC {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = uC + 1
hY:
	fN = m.Env.PyObject_Vectorcall(m, ea, b+68, int32(-2147483648), di)
	a = m.M
	So = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1195(m, So)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	uD = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < uD {
		goto cy
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = uE
	if uE != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cy:
	uF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < uF {
		goto cz
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = uG
	if uG != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cz:
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uH
	if fN == uH {
		p = hh
		q = fM
		r = bC
		s = an
		t = ax
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eb = Fn1207(m, fN, b+68, -2147483647)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < uI {
		goto cA
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = uJ
	if uJ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cA:
	if eb == 0 {
		nF = hh
		nG = bC
		nH = an
		nI = ax
		goto ag
	}
	uK = 0
	uL = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[1])))
	Sq = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[83])))
	Sr = m.Env.PyDict_SetItem(m, Sp, Sq, eb)
	a = m.M
	if uK <= Sr {
		goto hZ
	}
	W = 100
	X = eb
	Y = uK
	Z = bC
	aa = an
	ab = 0
	L = ax
	goto g
hW:
	Sf = m.Env.PyObject_SetItem(m, ax, uw, b5)
	a = m.M
	ux = Sf
	goto hX
hZ:
	uM = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < uM {
		goto cB
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = uN
	if uN != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cB:
	uO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < uO {
		goto cC
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = uP
	if uP != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cC:
	uQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uQ {
		goto cD
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uR
	if uR != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cD:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uS = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < uS {
		goto cE
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = uT
	if uT != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
cE:
	uU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uU
	uV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < uV {
		goto cF
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = uW
	if uW != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cF:
	Ss = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[75])))
	ec = Fn1206(m, St)
	a = m.M
	if ec == 0 {
		d = jU
		e = 111
		f = uU
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ec
	uX = 1
	uY = m.Env.PyTuple_FromArray(m, b+64, uX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uY
	if uY == 0 {
		ie = uX
		ig = 111
		ih = 0
		ii = ec
		goto Q
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < uZ {
		goto cG
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = u0
	if u0 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
cG:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u1 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < u1 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = u1 + 1
h0:
	u2 = 1
	aT = Fn1208(m, dj)
	a = m.M
	if aT == 0 {
		bU = u2
		bV = 111
		bW = 0
		bX = dj
		goto r
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < u3 {
		goto cH
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = u4
	if u4 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cH:
	u5 = 0
	bp = Fn1209(m, aT)
	a = m.M
	if bp == 0 {
		nJ = 111
		nK = u5
		nL = aT
		goto af
	}
	j1 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[86])))
	Su = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[46])))
	Sv = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[87])))
	a5 = Fn1210(m, bp, aT, u6, u6, Su, Sv)
	a = m.M
	if a5 == 0 {
		p = 111
		q = u5
		r = 0
		s = bp
		t = aT
		goto c
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == j2 {
		hi = j2
		goto h1
	}
	u7 = 0
	Sw = m.G1
	Sx = m.Env.PyDict_SetItemString(m, a5, Sw+104743, j2)
	a = m.M
	if Sx < u7 {
		gz = u7
		goto I
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hi = Sy
h1:
	u8 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < u8 {
		goto cI
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = u9
	if u9 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
cI:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j3
	j4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j4
	if j4 == j3 {
		gz = j3
		goto I
	}
	va = 0
	vb = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[88])))
	SA = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[58])))
	SB = m.Env.PyDict_SetItem(m, j4, Sz, SA)
	a = m.M
	if SB < va {
		gz = va
		goto I
	}
	SC = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	SD = m.G9
	SE = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[81])))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if SC != SD {
		goto h2
	}
	SF = m.Env.PyDict_SetItem(m, a5, vc, vd)
	a = m.M
	ve = SF
h3:
	vf = 0
	if ve < vf {
		gz = vf
		goto I
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vg = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < vg {
		goto cJ
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = vh
	if vh != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
cJ:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j6
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[86])))
	j7 = Fn1212(m, bp, SI, aT, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j7
	if j7 == j6 {
		gz = j6
		goto I
	}
	SJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j7)
	a = m.M
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j8
	j9 = 110
	SK = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[26])))
	ed = Fn1206(m, SL)
	a = m.M
	if ed == j8 {
		p = j9
		q = j8
		r = a5
		s = bp
		t = aT
		goto c
	}
	vi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vi
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ka
	SM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fO
	if fO == ka {
		vq = ed
		goto h4
	}
	vj = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < vj {
		vk = fO
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = vj + 1
	SN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vk = SN
h5:
	fP = m.Env.PyObject_Vectorcall(m, ed, b+68, int32(-2147483648), vk)
	a = m.M
	vl = 0
	Fn1195(m, vl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vl
	kb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vm = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < vm {
		goto cK
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = vn
	if vn != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	vo = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < vo {
		goto cL
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = vp
	if vp != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
cL:
	if fP != 0 {
		goto h6
	}
	vq = 0
h4:
	W = j9
	X = ka
	Y = vq
	Z = a5
	aa = bp
	ab = 0
	L = aT
	goto g
h2:
	SG = m.Env.PyObject_SetItem(m, a5, vc, vd)
	a = m.M
	ve = SG
	goto h3
h6:
	vr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vr
	SO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = SO
	ee = Fn1207(m, fP, b+68, -2147483647)
	a = m.M
	vs = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < vs {
		goto cM
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = vt
	if vt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cM:
	if ee == 0 {
		p = j9
		q = vr
		r = a5
		s = bp
		t = aT
		goto c
	}
	vu = 0
	vv = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[1])))
	SQ = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[86])))
	SR = m.Env.PyDict_SetItem(m, SP, SQ, ee)
	a = m.M
	if !(vu <= SR) {
		W = 111
		X = ee
		Y = vu
		Z = a5
		aa = bp
		ab = 0
		L = aT
		goto g
	}
	vw = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < vw {
		goto cN
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = vx
	if vx != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
cN:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vy = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < vy {
		goto cO
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = vz
	if vz != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	vA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < vA {
		goto cP
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = vB
	if vB != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cP:
	vC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < vC {
		goto cQ
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = vD
	if vD != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cQ:
	vE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < vE {
		goto cR
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = vF
	if vF != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cR:
	SS = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[75])))
	ef = Fn1206(m, ST)
	a = m.M
	if ef == 0 {
		vG = 0
		d = u2
		e = 122
		f = vG
		g = vG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ef
	kd = 0
	vH = 122
	ao = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if ao == kd {
		nJ = vH
		nK = kd
		nL = ef
		goto af
	}
	vI = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < vI {
		goto cS
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = vJ
	if vJ != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
cS:
	vK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vK {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = vK + 1
h7:
	U = Fn1208(m, ao)
	a = m.M
	if U == 0 {
		vL = 0
		cl = vH
		cm = kd
		cn = vL
		co = vL
		cp = ao
		cq = ao
		goto u
	}
	vM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vM {
		goto cT
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vN
	if vN != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cT:
	ay = Fn1209(m, U)
	a = m.M
	if ay == 0 {
		aJ = 122
		aK = 0
		aL = U
		aM = ao
		goto j
	}
	ke = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[89])))
	SU = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[46])))
	SV = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[90])))
	kf = Fn1210(m, ay, U, vO, vO, SU, SV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kf
	if kf == 0 {
		vP = 0
		cl = 122
		cm = vP
		cn = vP
		co = U
		cp = ay
		cq = ao
		goto u
	}
	if U == ao {
		goto h8
	}
	vQ = 0
	SW = m.G1
	SX = m.Env.PyDict_SetItemString(m, kf, SW+104743, ao)
	a = m.M
	if !(vQ <= SX) {
		cl = 122
		cm = 0
		cn = vQ
		co = U
		cp = ay
		cq = ao
		goto u
	}
h8:
	vR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < vR {
		goto cU
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = vS
	if vS != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cU:
	cA = m.Env.PyDict_New(m)
	a = m.M
	if cA == 0 {
		vT = 0
		v = 122
		w = vT
		x = vT
		y = U
		z = ay
		goto d
	}
	vU = 0
	vV = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[91])))
	SZ = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[62])))
	S0 = m.Env.PyDict_SetItem(m, cA, SY, SZ)
	a = m.M
	if S0 < vU {
		Lf = vU
		goto a5
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S1 = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	S2 = m.G9
	S3 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[81])))
	if S1 != S2 {
		goto h9
	}
	S4 = m.Env.PyDict_SetItem(m, kg, vW, cA)
	a = m.M
	vX = S4
ia:
	vY = 0
	if vX < vY {
		Lf = vY
		goto a5
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < vZ {
		goto cV
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = v0
	if v0 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cV:
	v1 = 0
	S6 = m.G1
	S7 = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[89])))
	S8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bD = Fn1212(m, ay, S7, U, S8)
	a = m.M
	if bD != 0 {
		goto ib
	}
	v = 122
	w = 0
	x = v1
	y = U
	z = ay
	goto d
h9:
	S5 = m.Env.PyObject_SetItem(m, kg, vW, cA)
	a = m.M
	vX = S5
	goto ia
ib:
	S9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	Ta = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[26])))
	kh = Fn1206(m, Tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh
	hj = 121
	if kh == 0 {
		h8 = hj
		h9 = v1
		ia = U
		ib = bD
		ic = ay
		goto S
	}
	v2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v2
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hk
	Tc = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Tc)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	if cB == hk {
		p = hj
		q = hk
		r = U
		s = bD
		t = ay
		goto c
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < v3 {
		v4 = kh
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = v3 + 1
	Td = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v4 = Td
ic:
	fQ = m.Env.PyObject_Vectorcall(m, v4, b+68, int32(-2147483648), cB)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < v5 {
		goto cW
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = v6
	if v6 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v7 = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < v7 {
		goto cX
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = v8
	if v8 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
cX:
	v9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v9
	if fQ == v9 {
		p = hj
		q = hk
		r = U
		s = bD
		t = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	wa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wa
	eg = Fn1207(m, fQ, b+68, -2147483647)
	a = m.M
	wb = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < wb {
		goto cY
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = wc
	if wc != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cY:
	if eg == 0 {
		h8 = hj
		h9 = wa
		ia = U
		ib = bD
		ic = ay
		goto S
	}
	wd = 0
	we = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[1])))
	Tf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[89])))
	Tg = m.Env.PyDict_SetItem(m, Te, Tf, eg)
	a = m.M
	if !(wd <= Tg) {
		W = 122
		X = eg
		Y = wd
		Z = U
		aa = bD
		ab = 0
		L = ay
		goto g
	}
	wf = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < wf {
		goto cZ
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = wg
	if wg != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
cZ:
	wh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wh {
		goto c0
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = wi
	if wi != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
c0:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wj = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < wj {
		goto c1
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = wk
	if wk != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < wl {
		goto c2
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = wm
	if wm != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
c2:
	wn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < wn {
		goto c3
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = wo
	if wo != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
c3:
	Th = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[34])))
	eh = Fn1206(m, Ti)
	a = m.M
	if eh == 0 {
		ip = 133
		iq = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eh
	az = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if az == 0 {
		dH = 133
		dI = eh
		goto B
	}
	wp = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < wp {
		goto c4
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = wq
	if wq != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
c4:
	wr = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < wr {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = wr + 1
id:
	ws = Fn1208(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ws
	hl = 133
	if ws == 0 {
		nQ = hl
		io = az
		goto ad
	}
	wt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < wt {
		goto c5
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = wu
	if wu != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c5:
	kk = 0
	Tj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aU = Fn1209(m, Tj)
	a = m.M
	if aU == kk {
		nS = hl
		nT = kk
		nU = az
		goto ac
	}
	kl = m.G1
	Tk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wv = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[92])))
	Tl = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[46])))
	Tm = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[93])))
	u = Fn1210(m, aU, Tk, wv, wv, Tl, Tm)
	a = m.M
	if u == 0 {
		v = hl
		w = 0
		x = kk
		y = aU
		z = az
		goto d
	}
	Tn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Tn == az {
		goto ie
	}
	ww = 0
	To = m.G1
	Tp = m.Env.PyDict_SetItemString(m, u, To+104743, az)
	a = m.M
	if Tp < ww {
		aX = hl
		aY = ww
		aZ = az
		goto m
	}
ie:
	wx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < wx {
		goto c6
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = wy
	if wy != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c6:
	wz = 0
	n = m.Env.PyList_New(m, wz)
	a = m.M
	if n == 0 {
		aJ = 133
		aK = wz
		aL = aU
		aM = u
		goto j
	}
	fR = 169
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		Ld = fR
		goto a6
	}
	wA = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[49])))
	Tr = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[94])))
	Ts = m.Env.PyDict_SetItem(m, b6, Tq, Tr)
	a = m.M
	if Ts < 0 {
		aX = fR
		aY = b6
		aZ = n
		goto m
	}
	fS = m.G1
	wB = 0
	Tt = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[95])))
	Tu = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[46])))
	Tv = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[1])))
	Tw = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[96])))
	km = Fn1211(m, fS+658144, wB, Tt, Tu, Tv, Tw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = km
	if km == wB {
		aX = fR
		aY = b6
		aZ = n
		goto m
	}
	Tx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, km)
	a = m.M
	Ty = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(Ty)+76)) = b6
	fT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fT + 1
	if fT == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fT
	if fT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aq:
	wC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wC
	Tz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Tz
	TA = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[97])))
	dk = Fn1207(m, TB, b+68, -2147483647)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wD = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < wD {
		goto c7
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = wE
	if wE != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
c7:
	wF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wF
	if dk == wF {
		aX = fR
		aY = wC
		aZ = n
		goto m
	}
	TC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	TD = m.G9
	TE = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[98])))
	if TC != TD {
		goto ig
	}
	TF = m.Env.PyDict_SetItem(m, u, wG, dk)
	a = m.M
	wH = TF
ih:
	wI = 0
	if wI <= wH {
		goto ii
	}
	fc = fR
	fd = dk
	fe = wI
	ff = n
	goto F
ig:
	TG = m.Env.PyObject_SetItem(m, u, wG, dk)
	a = m.M
	wH = TG
	goto ih
ii:
	wJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < wJ {
		goto c8
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = wK
	if wK != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
c8:
	ko = 173
	cC = m.Env.PyDict_New(m)
	a = m.M
	if cC == 0 {
		Ld = ko
		goto a6
	}
	wL = 0
	wM = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[49])))
	TI = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[99])))
	TJ = m.Env.PyDict_SetItem(m, cC, TH, TI)
	a = m.M
	if TJ < wL {
		Lc = wL
		goto a7
	}
	kp = 0
	fU = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[100])))
	TL = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[46])))
	TM = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	TN = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[101])))
	kq = Fn1211(m, fU+658160, kp, TK, TL, TM, TN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kq
	if kq == kp {
		Lc = kp
		goto a7
	}
	TO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kq)
	a = m.M
	TP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(TP)+76)) = cC
	fV = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fV + 1
	if fV == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fV
	if fV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ar:
	TQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	TR = m.G9
	TS = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[102])))
	wO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if TQ != TR {
		goto ij
	}
	TT = m.Env.PyDict_SetItem(m, u, wN, wO)
	a = m.M
	wP = TT
ik:
	wQ = 0
	if wP < wQ {
		aX = ko
		aY = wQ
		aZ = n
		goto m
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wR = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < wR {
		goto c9
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = wS
	if wS != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
c9:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ks
	TV = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[31])))
	cD = Fn1206(m, TW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	wT = 175
	if cD == ks {
		aX = wT
		aY = ks
		aZ = n
		goto m
	}
	TX = m.G31
	if cD == TX {
		goto da
	}
	TY = m.G30
	if cD == TY {
		goto da
	}
	TZ = m.G5
	if cD != TZ {
		goto il
	}
da:
	T1 = m.G31
	hm = cD
	wW = base.B2i32(cD != T1)
im:
	wX = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < wX {
		goto db
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = wY
	if wY != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
db:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	if wW == hn {
		goto V
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	T4 = m.G9
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[4])))
	w1 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[77])))
	if T3 != T4 {
		goto in
	}
	T5 = m.Env.PyDict_SetItem(m, u, w1, w0)
	a = m.M
	w2 = T5
io:
	kt = 0
	if kt <= w2 {
		goto ip
	}
	cl = 176
	cm = kt
	cn = 0
	co = aU
	cp = n
	cq = u
	goto u
ij:
	TU = m.Env.PyObject_SetItem(m, u, wN, wO)
	a = m.M
	wP = TU
	goto ik
il:
	wU = 0
	wV = m.Env.PyObject_IsTrue(m, cD)
	a = m.M
	if wV < wU {
		aX = wT
		aY = wU
		aZ = n
		goto m
	}
	T2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hm = T2
	wW = base.B2i32(wV == 0)
	goto im
V:
	UG = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[92])))
	UI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bL = Fn1212(m, aU, UH, UI, u)
	a = m.M
	if bL != 0 {
		goto iq
	}
	cl = 133
	cm = 0
	cn = hn
	co = aU
	cp = n
	cq = u
	goto u
in:
	T6 = m.Env.PyObject_SetItem(m, u, w1, w0)
	a = m.M
	w2 = T6
	goto io
ip:
	ku = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ku
	dl = 178
	if ku == 0 {
		ij = dl
		ik = kt
		il = aU
		im = n
		in = u
		goto P
	}
	w3 = 0
	w4 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[103])))
	T8 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[104])))
	T9 = m.Env.PyDict_SetItem(m, ku, T7, T8)
	a = m.M
	if T9 < w3 {
		aX = dl
		aY = w3
		aZ = n
		goto m
	}
	w5 = m.G1
	w6 = 0
	Ua = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ub = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[105])))
	Uc = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[104])))
	Ud = m.Env.PyDict_SetItem(m, Ua, Ub, Uc)
	a = m.M
	if Ud < w6 {
		aX = dl
		aY = w6
		aZ = n
		goto m
	}
	w7 = m.G1
	kv = 0
	Ue = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Uf = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[49])))
	Ug = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[106])))
	Uh = m.Env.PyDict_SetItem(m, Ue, Uf, Ug)
	a = m.M
	if Uh < kv {
		aX = dl
		aY = kv
		aZ = n
		goto m
	}
	fW = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[107])))
	Uj = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[46])))
	Uk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	Ul = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[108])))
	b7 = Fn1211(m, fW+658176, 2, Ui, Uj, Uk, Ul)
	a = m.M
	if b7 == 0 {
		aX = dl
		aY = kv
		aZ = n
		goto m
	}
	Um = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	Un = m.Env.PyList_Append(m, n, b7)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = kw
	w8 = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < w8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = w8 + 1
	kx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	w9 = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < w9 {
		goto as
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = xa
	if xa != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
as:
	xb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xb
	xc = Fn1213(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xc
	if xc == 0 {
		fc = dl
		fd = b7
		fe = xb
		ff = n
		goto F
	}
	xd = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < xd {
		goto dc
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = xe
	if xe != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dc:
	Uo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Up = m.G9
	Uq = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[109])))
	xg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Uo != Up {
		goto ir
	}
	Ur = m.Env.PyDict_SetItem(m, u, xf, xg)
	a = m.M
	xh = Ur
is:
	xi = 0
	if xh < xi {
		aX = dl
		aY = xi
		aZ = n
		goto m
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+52))
	xj = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < xj {
		goto dd
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = xk
	if xk != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
dd:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kz
	kA = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kA
	ho = 184
	if kA == kz {
		aX = ho
		aY = kz
		aZ = n
		goto m
	}
	xl = 0
	xm = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[49])))
	Uu = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[99])))
	Uv = m.Env.PyDict_SetItem(m, kA, Ut, Uu)
	a = m.M
	if Uv < xl {
		aX = ho
		aY = xl
		aZ = n
		goto m
	}
	kB = 0
	fX = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[100])))
	Ux = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[46])))
	Uy = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	Uz = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[110])))
	b8 = Fn1211(m, fX+658192, kB, Uw, Ux, Uy, Uz)
	a = m.M
	if b8 == kB {
		aX = ho
		aY = kB
		aZ = n
		goto m
	}
	UA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = kC
	xn = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < xn {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = xn + 1
	kD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	xo = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < xo {
		goto at
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = xp
	if xp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	UB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	UC = m.G9
	UD = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[102])))
	if UB != UC {
		goto it
	}
	UE = m.Env.PyDict_SetItem(m, u, xq, b8)
	a = m.M
	xr = UE
iu:
	xs = 0
	if xs <= xr {
		goto iv
	}
	fc = ho
	fd = b8
	fe = xs
	ff = n
	goto F
ir:
	Us = m.Env.PyObject_SetItem(m, u, xf, xg)
	a = m.M
	xh = Us
	goto is
it:
	UF = m.Env.PyObject_SetItem(m, u, xq, b8)
	a = m.M
	xr = UF
	goto iu
iv:
	xt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < xt {
		goto V
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = xu
	if xu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	goto V
iq:
	UJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	xv = 132
	UK = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[38])))
	fY = Fn1206(m, UL)
	a = m.M
	if fY == 0 {
		cl = xv
		cm = bL
		cn = hn
		co = aU
		cp = n
		cq = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xw
	xx = Fn1207(m, fY, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xx
	xy = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < xy {
		xA = xx
		goto iw
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = xz
	if xz != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ix:
	UM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	xA = UM
iw:
	if xA == 0 {
		fc = xv
		fd = bL
		fe = xw
		ff = n
		goto F
	}
	Fn1214(m, n, bL)
	a = m.M
	xB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < xB {
		goto de
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = xC
	if xC != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
de:
	xD = 0
	xE = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[1])))
	UO = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[92])))
	UP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	UQ = m.Env.PyDict_SetItem(m, UN, UO, UP)
	a = m.M
	if !(xD <= UQ) {
		B = 133
		C = bL
		D = xD
		E = aU
		F = u
		goto e
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	xF = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < xF {
		goto df
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = xG
	if xG != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	xH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < xH {
		goto dg
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = xI
	if xI != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dg:
	xJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < xJ {
		goto dh
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = xK
	if xK != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
dh:
	xL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < xL {
		goto di
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = xM
	if xM != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
di:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xN = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < xN {
		goto dj
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = xO
	if xO != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
dj:
	xP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xP
	UR = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[92])))
	kG = Fn1206(m, US)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kG
	if kG == 0 {
		a0 = 1
		K = b
		a1 = 189
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kG
	kH = 1
	a6 = m.Env.PyTuple_FromArray(m, b+64, kH)
	a = m.M
	if a6 == 0 {
		d = kH
		e = 189
		f = xP
		g = 0
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xQ = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < xQ {
		goto dk
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = xR
	if xR != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	xS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < xS {
		xT = a6
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = xS + 1
	UT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xT = UT
iy:
	hp = 189
	o = Fn1208(m, xT)
	a = m.M
	if o == 0 {
		dH = hp
		dI = a6
		goto B
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xU = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < xU {
		goto dl
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = xV
	if xV != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
dl:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hq
	kK = Fn1209(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kK
	if kK == hq {
		fg = hp
		fh = hq
		fi = a6
		fj = o
		goto E
	}
	kL = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[111])))
	UU = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[46])))
	UV = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[112])))
	c = Fn1210(m, kK, o, xW, xW, UU, UV)
	a = m.M
	if c == 0 {
		fg = hp
		fh = hq
		fi = a6
		fj = o
		goto E
	}
	if o == a6 {
		goto iz
	}
	xX = 0
	UW = m.G1
	UX = m.Env.PyDict_SetItemString(m, c, UW+104743, a6)
	a = m.M
	if UX < xX {
		br = hp
		bs = c
		bt = xX
		bu = a6
		bv = o
		goto q
	}
iz:
	xY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < xY {
		goto dm
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = xZ
	if xZ != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dm:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		i = 189
		j = c
		k = 0
		l = o
		goto b
	}
	x0 = 0
	fZ = 189
	x1 = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[80])))
	UZ = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[113])))
	U0 = m.Env.PyDict_SetItem(m, aV, UY, UZ)
	a = m.M
	if U0 < x0 {
		br = fZ
		bs = c
		bt = x0
		bu = aV
		bv = o
		goto q
	}
	x2 = 0
	x3 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[85])))
	U2 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[114])))
	U3 = m.Env.PyDict_SetItem(m, aV, U1, U2)
	a = m.M
	if U3 < x2 {
		br = fZ
		bs = c
		bt = x2
		bu = aV
		bv = o
		goto q
	}
	x4 = 0
	x5 = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[88])))
	U5 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[115])))
	U6 = m.Env.PyDict_SetItem(m, aV, U4, U5)
	a = m.M
	if U6 < x4 {
		br = fZ
		bs = c
		bt = x4
		bu = aV
		bv = o
		goto q
	}
	x6 = 0
	x7 = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[91])))
	U8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[116])))
	U9 = m.Env.PyDict_SetItem(m, aV, U7, U8)
	a = m.M
	if U9 < x6 {
		br = fZ
		bs = c
		bt = x6
		bu = aV
		bv = o
		goto q
	}
	Va = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vb = m.G9
	Vc = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[81])))
	if Va != Vb {
		goto iA
	}
	Vd = m.Env.PyDict_SetItem(m, c, x8, aV)
	a = m.M
	x9 = Vd
iB:
	ya = 0
	if x9 < ya {
		br = fZ
		bs = c
		bt = ya
		bu = aV
		bv = o
		goto q
	}
	yb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < yb {
		goto dn
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = yc
	if yc != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dn:
	Vf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vg = m.G9
	Vh = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[80])))
	if Vf != Vg {
		goto iC
	}
	Vi = m.G5
	Vj = m.Env.PyDict_SetItem(m, c, yd, Vi)
	a = m.M
	ye = Vj
iD:
	yf = 0
	if yf <= ye {
		goto iE
	}
	i = 196
	j = c
	k = yf
	l = o
	goto b
iA:
	Ve = m.Env.PyObject_SetItem(m, c, x8, aV)
	a = m.M
	x9 = Ve
	goto iB
iC:
	Vk = m.G5
	Vl = m.Env.PyObject_SetItem(m, c, yd, Vk)
	a = m.M
	ye = Vl
	goto iD
iE:
	Vm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vn = m.G9
	Vo = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[85])))
	if Vm != Vn {
		goto iF
	}
	Vp = m.G5
	Vq = m.Env.PyDict_SetItem(m, c, yg, Vp)
	a = m.M
	yh = Vq
iG:
	yi = 0
	if yi <= yh {
		goto iH
	}
	i = 197
	j = c
	k = yi
	l = o
	goto b
iF:
	Vr = m.G5
	Vs = m.Env.PyObject_SetItem(m, c, yg, Vr)
	a = m.M
	yh = Vs
	goto iG
iH:
	Vt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Vu = m.G9
	Vv = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[88])))
	if Vt != Vu {
		goto iI
	}
	Vw = m.G5
	Vx = m.Env.PyDict_SetItem(m, c, yj, Vw)
	a = m.M
	yk = Vx
iJ:
	yl = 0
	if yl <= yk {
		goto iK
	}
	i = 198
	j = c
	k = yl
	l = o
	goto b
iI:
	Vy = m.G5
	Vz = m.Env.PyObject_SetItem(m, c, yj, Vy)
	a = m.M
	yk = Vz
	goto iJ
iK:
	VA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VB = m.G9
	VC = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[91])))
	if VA != VB {
		goto iL
	}
	VD = m.G5
	VE = m.Env.PyDict_SetItem(m, c, ym, VD)
	a = m.M
	yn = VE
iM:
	kM = 0
	if kM <= yn {
		goto iN
	}
	i = 199
	j = c
	k = kM
	l = o
	goto b
iL:
	VF = m.G5
	VG = m.Env.PyObject_SetItem(m, c, ym, VF)
	a = m.M
	yn = VG
	goto iM
iN:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		Lb = kM
		goto a8
	}
	yo = 0
	yp = 201
	yq = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[49])))
	VI = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[117])))
	VJ = m.Env.PyDict_SetItem(m, b9, VH, VI)
	a = m.M
	if VJ < yo {
		br = yp
		bs = c
		bt = yo
		bu = b9
		bv = o
		goto q
	}
	kN = 0
	f0 = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[118])))
	VL = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[46])))
	VM = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	VN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[119])))
	kO = Fn1211(m, f0+658208, kN, VK, VL, VM, VN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kO
	if kO == kN {
		br = yp
		bs = c
		bt = kN
		bu = b9
		bv = o
		goto q
	}
	VO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kO)
	a = m.M
	VP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(VP)+76)) = b9
	f1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < f1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = f1 + 1
	if f1 == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = f1
	if f1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
au:
	VQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	VR = m.G9
	VS = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[102])))
	ys = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if VQ != VR {
		goto iO
	}
	VT = m.Env.PyDict_SetItem(m, c, yr, ys)
	a = m.M
	yt = VT
iP:
	yu = 0
	if yt < yu {
		Lb = yu
		goto a8
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	yv = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < yv {
		goto do
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = yw
	if yw != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
do:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kQ
	VV = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VX = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[111])))
	kR = Fn1212(m, VW, VX, o, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kR
	if kR != 0 {
		goto iQ
	}
	i = 189
	j = c
	k = kQ
	l = o
	goto b
iO:
	VU = m.Env.PyObject_SetItem(m, c, yr, ys)
	a = m.M
	yt = VU
	goto iP
iQ:
	VY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kR)
	a = m.M
	VZ = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[26])))
	ei = Fn1206(m, V0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ei
	hr = 188
	if ei == 0 {
		i = hr
		j = c
		k = kQ
		l = o
		goto b
	}
	kS = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kS
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hs
	V1 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[120])))
	if dm == hs {
		i = hr
		j = c
		k = hs
		l = o
		goto b
	}
	yx = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < yx {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = yx + 1
iR:
	f2 = m.Env.PyObject_Vectorcall(m, ei, b+64|4, int32(-2147483648), dm)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < yy {
		goto dp
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = yz
	if yz != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
dp:
	yA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < yA {
		goto dq
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = yB
	if yB != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
dq:
	yC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yC
	if f2 == yC {
		i = hr
		j = c
		k = hs
		l = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	V2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V2
	ej = Fn1207(m, f2, b+68, -2147483647)
	a = m.M
	yD = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < yD {
		goto dr
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = yE
	if yE != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
dr:
	if ej == 0 {
		gw = hr
		gx = c
		gy = o
		goto J
	}
	yF = 0
	yG = m.G1
	V3 = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[1])))
	V4 = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[111])))
	V5 = m.Env.PyDict_SetItem(m, V3, V4, ej)
	a = m.M
	if !(yF <= V5) {
		B = 189
		C = c
		D = yF
		E = ej
		F = o
		goto e
	}
	yH = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < yH {
		goto ds
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = yI
	if yI != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
ds:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	yJ = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < yJ {
		goto dt
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = yK
	if yK != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	yL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < yL {
		goto du
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = yM
	if yM != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
du:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yN = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < yN {
		goto dv
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = yO
	if yO != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
dv:
	yP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yP
	yQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < yQ {
		goto dw
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = yR
	if yR != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
dw:
	V6 = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[75])))
	ek = Fn1206(m, V7)
	a = m.M
	if ek == 0 {
		d = kH
		e = 214
		f = yP
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ek
	yS = 1
	yT = m.Env.PyTuple_FromArray(m, b+64, yS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yT
	if yT == 0 {
		ie = yS
		ig = 214
		ih = 0
		ii = ek
		goto Q
	}
	yU = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < yU {
		goto dx
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = yV
	if yV != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
dx:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yW = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < yW {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = yW + 1
iS:
	yX = 1
	V = Fn1208(m, dn)
	a = m.M
	if V == 0 {
		bU = yX
		bV = 214
		bW = 0
		bX = dn
		goto r
	}
	yY = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < yY {
		goto dy
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = yZ
	if yZ != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
dy:
	kV = 0
	do = 214
	aA = Fn1209(m, V)
	a = m.M
	if aA == kV {
		H = do
		I = V
		J = kV
		goto f
	}
	kW = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[121])))
	V8 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[46])))
	V9 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[122])))
	kX = Fn1210(m, aA, V, y0, y0, V8, V9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kX
	if kX == 0 {
		i = do
		j = V
		k = kV
		l = aA
		goto b
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == kY {
		ht = kY
		goto iT
	}
	y1 = 0
	Wa = m.G1
	Wb = m.Env.PyDict_SetItemString(m, kX, Wa+104743, kY)
	a = m.M
	if Wb < y1 {
		i = do
		j = V
		k = y1
		l = aA
		goto b
	}
	Wc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ht = Wc
iT:
	y2 = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < y2 {
		goto dz
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = y3
	if y3 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
dz:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kZ
	k0 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k0
	if k0 == kZ {
		i = do
		j = V
		k = kZ
		l = aA
		goto b
	}
	y4 = 0
	y5 = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[123])))
	We = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[124])))
	Wf = m.Env.PyDict_SetItem(m, k0, Wd, We)
	a = m.M
	if Wf < y4 {
		i = do
		j = V
		k = y4
		l = aA
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Wg = *(*int32)(unsafe.Add(a, uint32(k1)+4))
	Wh = m.G9
	Wi = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[81])))
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Wg != Wh {
		goto iU
	}
	Wj = m.Env.PyDict_SetItem(m, k1, y6, y7)
	a = m.M
	y8 = Wj
iV:
	y9 = 0
	if y8 < y9 {
		i = do
		j = V
		k = y9
		l = aA
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	za = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < za {
		goto dA
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = zb
	if zb != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
dA:
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k3
	Wl = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[121])))
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k4 = Fn1212(m, aA, Wm, V, Wn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k4
	if k4 == k3 {
		i = do
		j = V
		k = k3
		l = aA
		goto b
	}
	Wo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k4)
	a = m.M
	zc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zc
	k5 = 213
	Wp = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[26])))
	el = Fn1206(m, Wq)
	a = m.M
	if el == zc {
		gw = k5
		gx = V
		gy = aA
		goto J
	}
	zd = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zd
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k6
	Wr = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[82])))
	if dp == k6 {
		zl = el
		goto iW
	}
	ze = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ze {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = ze + 1
iX:
	f3 = m.Env.PyObject_Vectorcall(m, el, b+68, int32(-2147483648), dp)
	a = m.M
	zf = 0
	Fn1195(m, zf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zf
	zg = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < zg {
		goto dB
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = zh
	if zh != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
dB:
	zi = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < zi {
		goto dC
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = zj
	if zj != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
dC:
	zk = 0
	if f3 != 0 {
		goto iY
	}
	zl = zk
iW:
	fm = b
	fn = k5
	c3 = V
	fo = zl
	fp = 0
	fq = aA
	fr = k6
	goto G
iU:
	Wk = m.Env.PyObject_SetItem(m, k1, y6, y7)
	a = m.M
	y8 = Wk
	goto iV
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Ws = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ws
	em = Fn1207(m, f3, b+68, -2147483647)
	a = m.M
	zm = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < zm {
		goto dD
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = zn
	if zn != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
dD:
	if em == 0 {
		i = k5
		j = V
		k = zk
		l = aA
		goto b
	}
	zo = 0
	zp = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[1])))
	Wu = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[121])))
	Wv = m.Env.PyDict_SetItem(m, Wt, Wu, em)
	a = m.M
	if !(zo <= Wv) {
		B = 214
		C = V
		D = zo
		E = em
		F = aA
		goto e
	}
	zq = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < zq {
		goto dE
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = zr
	if zr != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
dE:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zs = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < zs {
		goto dF
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = zt
	if zt != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zu = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < zu {
		goto dG
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = zv
	if zv != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	zw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < zw {
		goto dH
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = zx
	if zx != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
dH:
	zy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < zy {
		goto dI
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = zz
	if zz != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
dI:
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[75])))
	en = Fn1206(m, Wx)
	a = m.M
	if en == 0 {
		zA = 0
		d = yX
		e = 228
		f = zA
		g = zA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = en
	zB = 0
	zC = 228
	aB = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if aB == 0 {
		H = zC
		I = en
		J = zB
		goto f
	}
	zD = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < zD {
		goto dJ
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = zE
	if zE != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
dJ:
	zF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < zF {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = zF + 1
iZ:
	zG = Fn1208(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zG
	if zG == 0 {
		Ll = zC
		Lm = zB
		nM = aB
		goto a1
	}
	zH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < zH {
		goto dK
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = zI
	if zI != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dK:
	zJ = 1
	Wy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aC = Fn1209(m, Wy)
	a = m.M
	if aC == 0 {
		bU = zJ
		bV = 228
		bW = 0
		bX = aB
		goto r
	}
	k9 = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zK = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[125])))
	WA = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[46])))
	WB = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[126])))
	la = Fn1210(m, aC, Wz, zK, zK, WA, WB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = la
	eo = 228
	if la == 0 {
		gw = eo
		gx = aC
		gy = aB
		goto J
	}
	WC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if WC == aB {
		goto i0
	}
	zL = 0
	WD = m.G1
	WE = m.Env.PyDict_SetItemString(m, la, WD+104743, aB)
	a = m.M
	if WE < zL {
		i = eo
		j = aC
		k = zL
		l = aB
		goto b
	}
i0:
	zM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < zM {
		goto dL
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = zN
	if zN != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dL:
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		nN = eo
		nO = aC
		goto ae
	}
	zO = 0
	zP = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[127])))
	WG = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[128])))
	WH = m.Env.PyDict_SetItem(m, ca, WF, WG)
	a = m.M
	if WH < zO {
		i = eo
		j = aC
		k = zO
		l = ca
		goto b
	}
	lb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WI = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	WJ = m.G9
	WK = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[81])))
	if WI != WJ {
		goto i1
	}
	WL = m.Env.PyDict_SetItem(m, lb, zQ, ca)
	a = m.M
	zR = WL
i2:
	zS = 0
	if zR < zS {
		i = eo
		j = aC
		k = zS
		l = ca
		goto b
	}
	zT = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < zT {
		goto dM
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = zU
	if zU != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dM:
	lc = 0
	WN = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[125])))
	WP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	WQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bM = Fn1212(m, aC, WO, WP, WQ)
	a = m.M
	if bM == lc {
		H = eo
		I = aC
		J = lc
		goto f
	}
	WR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	ld = 227
	WS = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[26])))
	ep = Fn1206(m, WT)
	a = m.M
	if ep == 0 {
		i = ld
		j = aC
		k = lc
		l = bM
		goto b
	}
	zV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zV
	zW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zW
	WU = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	if cE != 0 {
		goto i3
	}
	z3 = ep
i4:
	fm = b
	fn = ld
	c3 = aC
	fo = zW
	fp = z3
	fq = bM
	fr = 0
	goto G
i1:
	WM = m.Env.PyObject_SetItem(m, lb, zQ, ca)
	a = m.M
	zR = WM
	goto i2
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	z4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z4
	eq = Fn1207(m, f4, b+68, -2147483647)
	a = m.M
	z5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < z5 {
		goto dN
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = z6
	if z6 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
dN:
	if eq == 0 {
		i = ld
		j = aC
		k = z4
		l = bM
		goto b
	}
	z7 = 0
	z8 = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[1])))
	WW = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[125])))
	WX = m.Env.PyDict_SetItem(m, WV, WW, eq)
	a = m.M
	if z7 <= WX {
		goto i6
	}
	B = 228
	C = aC
	D = z7
	E = eq
	F = bM
	goto e
i3:
	zX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < zX {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = zX + 1
i7:
	f4 = m.Env.PyObject_Vectorcall(m, ep, b+68, int32(-2147483648), cE)
	a = m.M
	zY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < zY {
		goto dO
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = zZ
	if zZ != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dO:
	z0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z0
	z1 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < z1 {
		goto dP
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = z2
	if z2 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
dP:
	if f4 != 0 {
		goto i5
	}
	z3 = z0
	goto i4
i6:
	z9 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < z9 {
		goto dQ
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Aa
	if Aa != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dQ:
	Ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Ab {
		goto dR
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Ac
	if Ac != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dR:
	le = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ad = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < Ad {
		goto dS
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = Ae
	if Ae != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Af = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Af {
		goto dT
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Ag
	if Ag != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
dT:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ah = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < Ah {
		goto dU
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = Ai
	if Ai != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
dU:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hu
	WY = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[75])))
	lg = Fn1206(m, WZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lg
	Aj = 238
	if lg == hu {
		c0 = zJ
		c1 = Aj
		c2 = hu
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lg
	lh = 1
	a7 = m.Env.PyTuple_FromArray(m, b+64, lh)
	a = m.M
	if a7 == 0 {
		c0 = lh
		c1 = Aj
		c2 = hu
		goto x
	}
	li = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ak = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Ak {
		goto dV
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = Al
	if Al != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	Am = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Am {
		An = a7
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = Am + 1
	W0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	An = W0
i8:
	Ao = Fn1208(m, An)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ao
	hv = 238
	if Ao == 0 {
		nN = hv
		nO = a7
		goto ae
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ap = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < Ap {
		goto dW
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = Aq
	if Aq != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
dW:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hw
	W1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lk = Fn1209(m, W1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lk
	if lk == hw {
		H = hv
		I = a7
		J = hw
		goto f
	}
	ll = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ar = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[129])))
	W3 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[46])))
	W4 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[130])))
	ap = Fn1210(m, lk, W2, Ar, Ar, W3, W4)
	a = m.M
	if ap == 0 {
		H = hv
		I = a7
		J = hw
		goto f
	}
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W5 == a7 {
		goto i9
	}
	As = 0
	W6 = m.G1
	W7 = m.Env.PyDict_SetItemString(m, ap, W6+104743, a7)
	a = m.M
	if W7 < As {
		i = hv
		j = a7
		k = As
		l = ap
		goto b
	}
i9:
	At = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < At {
		goto dX
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Au
	if Au != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dX:
	cF = m.Env.PyDict_New(m)
	a = m.M
	if cF == 0 {
		goto a9
	}
	Av = 0
	Aw = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[131])))
	W9 = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[128])))
	Xa = m.Env.PyDict_SetItem(m, cF, W8, W9)
	a = m.M
	if Xa < Av {
		La = Av
		goto ba
	}
	Xb = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Xc = m.G9
	Xd = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[81])))
	if Xb != Xc {
		goto ja
	}
	Xe = m.Env.PyDict_SetItem(m, ap, Ax, cF)
	a = m.M
	Ay = Xe
jb:
	Az = 0
	if Ay < Az {
		La = Az
		goto ba
	}
	AA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < AA {
		goto dY
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = AB
	if AB != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dY:
	Xg = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Xi = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[129])))
	Xj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bE = Fn1212(m, Xh, Xi, Xj, ap)
	a = m.M
	if bE == 0 {
		goto a9
	}
	Xk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	Xl = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[26])))
	er = Fn1206(m, Xm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	hx = 237
	if er == 0 {
		gw = hx
		gx = bE
		gy = ap
		goto J
	}
	AC = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = AC
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hy
	Xn = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[82])))
	if dq == hy {
		i = hx
		j = bE
		k = hy
		l = ap
		goto b
	}
	AD = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < AD {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = AD + 1
jc:
	f5 = m.Env.PyObject_Vectorcall(m, er, b+68, int32(-2147483648), dq)
	a = m.M
	AE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < AE {
		goto dZ
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = AF
	if AF != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
dZ:
	AG = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < AG {
		goto d0
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = AH
	if AH != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
d0:
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AI
	if f5 == AI {
		i = hx
		j = bE
		k = hy
		l = ap
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	es = Fn1207(m, f5, b+68, -2147483647)
	a = m.M
	AJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < AJ {
		goto d1
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = AK
	if AK != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
d1:
	if es == 0 {
		gw = hx
		gx = bE
		gy = ap
		goto J
	}
	AL = 0
	AM = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[1])))
	Xp = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[129])))
	Xq = m.Env.PyDict_SetItem(m, Xo, Xp, es)
	a = m.M
	if AL <= Xq {
		goto jd
	}
	B = 238
	C = bE
	D = AL
	E = es
	F = ap
	goto e
ja:
	Xf = m.Env.PyObject_SetItem(m, ap, Ax, cF)
	a = m.M
	Ay = Xf
	goto jb
jd:
	AN = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < AN {
		goto d2
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = AO
	if AO != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
d2:
	AP = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < AP {
		goto d3
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = AQ
	if AQ != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
d3:
	AR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < AR {
		goto d4
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = AS
	if AS != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
d4:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	AT = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < AT {
		goto d5
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = AU
	if AU != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ln = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AV = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < AV {
		goto d6
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = AW
	if AW != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Xr = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[92])))
	lo = Fn1206(m, Xs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lo
	if lo == 0 {
		a0 = 1
		K = b
		a1 = 248
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lo
	lp = 1
	AX = m.Env.PyTuple_FromArray(m, b+64, lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AX
	lq = 0
	AY = 248
	if AX == lq {
		gA = lp
		gB = AY
		gC = lq
		goto H
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AZ = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < AZ {
		goto d7
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = A0
	if A0 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
d7:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hz
	A1 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < A1 {
		A2 = hz
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = A1 + 1
	Xt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A2 = Xt
je:
	hA = 0
	A = Fn1208(m, A2)
	a = m.M
	if A == hA {
		bj = lp
		bd = b
		bk = AY
		bl = lq
		bm = hA
		bn = hA
		bo = hA
		goto o
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A3 = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < A3 {
		goto d8
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = A4
	if A4 != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
d8:
	A5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A5
	lt = Fn1209(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lt
	if lt == 0 {
		A6 = 0
		gJ = 1
		gK = b
		gL = 248
		gM = A5
		gN = A6
		gO = A
		gP = A6
		goto Z
	}
	A7 = 1
	lu = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[132])))
	Xu = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[46])))
	Xv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[133])))
	h = Fn1210(m, lt, A, A8, A8, Xu, Xv)
	a = m.M
	if h == 0 {
		KY = A7
		KZ = 248
		K0 = 0
		K1 = A
		goto bd
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == lv {
		hB = lv
		goto d9
	}
	A9 = 0
	Xw = m.G1
	Xx = m.Env.PyDict_SetItemString(m, h, Xw+104743, lv)
	a = m.M
	if A9 <= Xx {
		goto jf
	}
	a9 = 248
	ba = h
	bb = A9
	bc = A
	goto n
d9:
	Ba = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Ba {
		goto ea
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = Bb
	if Bb != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
ea:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lw
	lx = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lx
	f6 = 248
	if lx == lw {
		a9 = f6
		ba = h
		bb = lw
		bc = A
		goto n
	}
	Bc = 0
	Bd = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[127])))
	XA = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[128])))
	XB = m.Env.PyDict_SetItem(m, lx, Xz, XA)
	a = m.M
	if XB < Bc {
		a9 = f6
		ba = h
		bb = Bc
		bc = A
		goto n
	}
	Be = m.G1
	Bf = 0
	XC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	XD = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[131])))
	XE = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[134])))
	XF = m.Env.PyDict_SetItem(m, XC, XD, XE)
	a = m.M
	if XF < Bf {
		a9 = f6
		ba = h
		bb = Bf
		bc = A
		goto n
	}
	XG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	XH = m.G9
	XI = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[81])))
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if XG != XH {
		goto jg
	}
	XJ = m.Env.PyDict_SetItem(m, h, Bg, Bh)
	a = m.M
	Bi = XJ
jh:
	Bj = 0
	if Bi < Bj {
		a9 = f6
		ba = h
		bb = Bj
		bc = A
		goto n
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bk = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < Bk {
		goto eb
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = Bl
	if Bl != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	XL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	XM = m.G9
	Bm = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[15])))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[127])))
	if XL != XM {
		goto ji
	}
	XN = m.Env.PyDict_SetItem(m, h, Bo, Bn)
	a = m.M
	Bp = XN
jj:
	Bq = 0
	if Bq <= Bp {
		goto jk
	}
	a9 = 255
	ba = h
	bb = Bq
	bc = A
	goto n
jf:
	Xy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hB = Xy
	goto d9
jg:
	XK = m.Env.PyObject_SetItem(m, h, Bg, Bh)
	a = m.M
	Bi = XK
	goto jh
ji:
	XO = m.Env.PyObject_SetItem(m, h, Bo, Bn)
	a = m.M
	Bp = XO
	goto jj
jk:
	XP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	XQ = m.G9
	XR = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[131])))
	if XP != XQ {
		goto jl
	}
	XS = m.G5
	XT = m.Env.PyDict_SetItem(m, h, Br, XS)
	a = m.M
	Bs = XT
jm:
	lz = 0
	if lz <= Bs {
		goto jn
	}
	a9 = 256
	ba = h
	bb = lz
	bc = A
	goto n
jl:
	XU = m.G5
	XV = m.Env.PyObject_SetItem(m, h, Br, XU)
	a = m.M
	Bs = XV
	goto jm
jn:
	lA = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lA
	if lA == 0 {
		nC = lz
		goto ai
	}
	Bt = 0
	Bu = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[49])))
	XX = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[117])))
	XY = m.Env.PyDict_SetItem(m, lA, XW, XX)
	a = m.M
	if XY < Bt {
		nC = Bt
		goto ai
	}
	lB = 0
	f7 = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[135])))
	X0 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[46])))
	X1 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[1])))
	X2 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[136])))
	cb = Fn1211(m, f7+658224, lB, XZ, X0, X1, X2)
	a = m.M
	if cb == lB {
		nC = lB
		goto ai
	}
	X3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = lC
	Bv = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < Bv {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(lC))) = Bv + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bw = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < Bw {
		goto av
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = Bx
	if Bx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	X4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X5 = m.G9
	X6 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[102])))
	if X4 != X5 {
		goto jo
	}
	X7 = m.Env.PyDict_SetItem(m, h, By, cb)
	a = m.M
	Bz = X7
jp:
	BA = 0
	if BA <= Bz {
		goto jq
	}
	B = 258
	C = h
	D = BA
	E = cb
	F = A
	goto e
jo:
	X8 = m.Env.PyObject_SetItem(m, h, By, cb)
	a = m.M
	Bz = X8
	goto jp
jq:
	BB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < BB {
		goto ec
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = BC
	if BC != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ec:
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yb = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[132])))
	bN = Fn1212(m, Ya, Yb, A, h)
	a = m.M
	if bN == 0 {
		a9 = f6
		ba = h
		bb = 0
		bc = A
		goto n
	}
	Yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lE
	lF = 247
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[26])))
	et = Fn1206(m, Ye)
	a = m.M
	if et == lE {
		B = lF
		C = h
		D = lE
		E = bN
		F = A
		goto e
	}
	BD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BD
	lG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lG
	Yf = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[82])))
	if dr == lG {
		BK = et
		goto jr
	}
	BE = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < BE {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = BE + 1
js:
	f8 = m.Env.PyObject_Vectorcall(m, et, b+68, int32(-2147483648), dr)
	a = m.M
	BF = 0
	Fn1195(m, BF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BF
	BG = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < BG {
		goto ed
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = BH
	if BH != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ed:
	BI = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < BI {
		goto ee
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = BJ
	if BJ != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ee:
	if f8 != 0 {
		goto jt
	}
	BK = 0
jr:
	N = lF
	O = h
	P = BK
	Q = lG
	R = bN
	S = 0
	T = A
	goto i
jt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	BL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = BL
	BM = Fn1207(m, f8, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BM
	BN = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < BN {
		lH = BM
		goto ju
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = BO
	if BO != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
jv:
	Yg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lH = Yg
ju:
	if lH == 0 {
		B = lF
		C = h
		D = BL
		E = bN
		F = A
		goto e
	}
	BP = 0
	BQ = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[1])))
	Yi = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[132])))
	Yj = m.Env.PyDict_SetItem(m, Yh, Yi, lH)
	a = m.M
	if !(BP <= Yj) {
		B = 248
		C = h
		D = BP
		E = bN
		F = A
		goto e
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	BR = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < BR {
		goto ef
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = BS
	if BS != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	BT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < BT {
		goto eg
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = BU
	if BU != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
eg:
	BV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < BV {
		goto eh
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = BW
	if BW != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
eh:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BX = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < BX {
		goto ei
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = BY
	if BY != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
ei:
	BZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BZ
	B0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B0 {
		goto ej
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B1
	if B1 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ej:
	Yk = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[75])))
	eu = Fn1206(m, Yl)
	a = m.M
	if eu == 0 {
		d = A7
		e = 267
		f = BZ
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eu
	B2 = 1
	B3 = m.Env.PyTuple_FromArray(m, b+64, B2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B3
	if B3 == 0 {
		ie = B2
		ig = 267
		ih = 0
		ii = eu
		goto Q
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < B4 {
		goto ek
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = B5
	if B5 != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
ek:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < B6 {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = B6 + 1
jw:
	B7 = 1
	aD = Fn1208(m, ds)
	a = m.M
	if aD == 0 {
		bU = B7
		bV = 267
		bW = 0
		bX = ds
		goto r
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < B8 {
		goto el
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = B9
	if B9 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
el:
	lK = 0
	Ca = 267
	bh = Fn1209(m, aD)
	a = m.M
	if bh == lK {
		H = Ca
		I = aD
		J = lK
		goto f
	}
	lL = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[137])))
	Ym = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[46])))
	Yn = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[138])))
	aW = Fn1210(m, bh, aD, Cb, Cb, Ym, Yn)
	a = m.M
	if aW == 0 {
		a9 = Ca
		ba = aD
		bb = lK
		bc = bh
		goto n
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == lM {
		hC = lM
		goto em
	}
	Cc = 0
	Yo = m.G1
	Yp = m.Env.PyDict_SetItemString(m, aW, Yo+104743, lM)
	a = m.M
	if Cc <= Yp {
		goto jx
	}
	B = 267
	C = aD
	D = Cc
	E = aW
	F = bh
	goto e
em:
	Cd = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < Cd {
		goto en
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = Ce
	if Ce != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
en:
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lN
	lO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lO
	if lO == lN {
		gv = lN
		goto K
	}
	Cf = 0
	Cg = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[139])))
	Ys = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[140])))
	Yt = m.Env.PyDict_SetItem(m, lO, Yr, Ys)
	a = m.M
	if Yt < Cf {
		gv = Cf
		goto K
	}
	Yu = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	Yv = m.G9
	Yw = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[81])))
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Yu != Yv {
		goto jy
	}
	Yx = m.Env.PyDict_SetItem(m, aW, Ch, Ci)
	a = m.M
	Cj = Yx
jz:
	Ck = 0
	if Cj < Ck {
		gv = Ck
		goto K
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Cl = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < Cl {
		goto eo
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = Cm
	if Cm != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
eo:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	Yz = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[137])))
	lQ = Fn1212(m, bh, YA, aD, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lQ
	if lQ == hD {
		gv = hD
		goto K
	}
	YB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lQ)
	a = m.M
	hE = 266
	YC = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[26])))
	ev = Fn1206(m, YD)
	a = m.M
	if ev == 0 {
		B = hE
		C = aD
		D = hD
		E = aW
		F = bh
		goto e
	}
	Cn = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Cn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cn
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lR
	YE = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG
	if cG != 0 {
		goto jA
	}
	N = hE
	O = aD
	P = 0
	Q = ev
	R = aW
	S = lR
	T = bh
	goto i
jx:
	Yq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hC = Yq
	goto em
jy:
	Yy = m.Env.PyObject_SetItem(m, aW, Ch, Ci)
	a = m.M
	Cj = Yy
	goto jz
jA:
	Co = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < Co {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = Co + 1
jB:
	f9 = m.Env.PyObject_Vectorcall(m, ev, b+68, int32(-2147483648), cG)
	a = m.M
	Cp = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < Cp {
		goto ep
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = Cq
	if Cq != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ep:
	Cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cr
	Cs = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < Cs {
		goto eq
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = Ct
	if Ct != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
eq:
	if f9 == 0 {
		N = hE
		O = aD
		P = 0
		Q = Cr
		R = aW
		S = lR
		T = bh
		goto i
	}
	Cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Cu
	YF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = YF
	Cv = Fn1207(m, f9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Cv
	Cw = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < Cw {
		lS = Cv
		goto jC
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = Cx
	if Cx != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
jD:
	YG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lS = YG
jC:
	if lS == 0 {
		B = hE
		C = aD
		D = Cu
		E = aW
		F = bh
		goto e
	}
	Cy = 0
	Cz = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[1])))
	YI = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[137])))
	YJ = m.Env.PyDict_SetItem(m, YH, YI, lS)
	a = m.M
	if YJ < Cy {
		gv = Cy
		goto K
	}
	lT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CA = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < CA {
		goto er
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = CB
	if CB != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
er:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	lU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CC = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < CC {
		goto es
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = CD
	if CD != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
es:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	CE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < CE {
		goto et
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = CF
	if CF != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
et:
	CG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < CG {
		goto eu
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = CH
	if CH != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
eu:
	CI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < CI {
		goto ev
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = CJ
	if CJ != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ev:
	YK = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[75])))
	ew = Fn1206(m, YL)
	a = m.M
	if ew == 0 {
		CK = 0
		d = B7
		e = 284
		f = CK
		g = CK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ew
	CL = 0
	CM = 284
	aq = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if aq == 0 {
		H = CM
		I = ew
		J = CL
		goto f
	}
	CN = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < CN {
		goto ew
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = CO
	if CO != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
ew:
	CP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < CP {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = CP + 1
jE:
	a8 = Fn1208(m, aq)
	a = m.M
	if a8 == 0 {
		a9 = CM
		ba = aq
		bb = CL
		bc = aq
		goto n
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < CQ {
		goto ex
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = CR
	if CR != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ex:
	CS = 0
	bF = Fn1209(m, a8)
	a = m.M
	if bF == 0 {
		lV = 0
		N = 284
		O = lV
		P = lV
		Q = CS
		R = a8
		S = lV
		T = aq
		goto i
	}
	lW = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[141])))
	YM = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[46])))
	YN = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[142])))
	lX = Fn1210(m, bF, a8, CT, CT, YM, YN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lX
	if lX == 0 {
		dF = CS
		dG = aq
		goto C
	}
	if a8 == aq {
		goto jF
	}
	CU = 0
	YO = m.G1
	YP = m.Env.PyDict_SetItemString(m, lX, YO+104743, aq)
	a = m.M
	if YP < CU {
		dF = CU
		dG = aq
		goto C
	}
jF:
	CV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < CV {
		goto ey
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = CW
	if CW != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ey:
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		CX = 0
		dF = CX
		dG = CX
		goto C
	}
	CY = 0
	CZ = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[143])))
	YR = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[144])))
	YS = m.Env.PyDict_SetItem(m, cc, YQ, YR)
	a = m.M
	if YS < CY {
		dF = CY
		dG = cc
		goto C
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YT = *(*int32)(unsafe.Add(a, uint32(lY)+4))
	YU = m.G9
	YV = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[81])))
	if YT != YU {
		goto jG
	}
	YW = m.Env.PyDict_SetItem(m, lY, C0, cc)
	a = m.M
	C1 = YW
jH:
	C2 = 0
	if C1 < C2 {
		dF = C2
		dG = cc
		goto C
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < C3 {
		goto ez
	}
	C4 = C3 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = C4
	if C4 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ez:
	C5 = 0
	YY = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(YY)+uint32(_consts[141])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bG = Fn1212(m, bF, YZ, a8, Y0)
	a = m.M
	if bG != 0 {
		goto jI
	}
	dF = C5
	dG = 0
	goto C
jG:
	YX = m.Env.PyObject_SetItem(m, lY, C0, cc)
	a = m.M
	C1 = YX
	goto jH
jI:
	Y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	Y2 = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[26])))
	ex = Fn1206(m, Y3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	hF = 283
	if ex == 0 {
		B = hF
		C = bF
		D = C5
		E = a8
		F = bG
		goto e
	}
	C6 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C6
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hG
	Y4 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(Y4)+uint32(_consts[82])))
	if dt == hG {
		B = hF
		C = bF
		D = hG
		E = a8
		F = bG
		goto e
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < C7 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = C7 + 1
jJ:
	ga = m.Env.PyObject_Vectorcall(m, ex, b+68, int32(-2147483648), dt)
	a = m.M
	C8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < C8 {
		goto eA
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = C9
	if C9 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
eA:
	Da = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < Da {
		goto eB
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = Db
	if Db != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
eB:
	Dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dc
	if ga == Dc {
		B = hF
		C = bF
		D = hG
		E = a8
		F = bG
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Dd = Fn1207(m, ga, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Dd
	De = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < De {
		lZ = Dd
		goto jK
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = Df
	if Df != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
jL:
	Y5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lZ = Y5
jK:
	if lZ == 0 {
		B = hF
		C = bF
		D = 0
		E = a8
		F = bG
		goto e
	}
	Dg = 0
	Dh = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[1])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[141])))
	Y8 = m.Env.PyDict_SetItem(m, Y6, Y7, lZ)
	a = m.M
	if Y8 < Dg {
		dF = Dg
		dG = bG
		goto C
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Di = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Di {
		goto eC
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Dj
	if Dj != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Dk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Dk {
		goto eD
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Dl
	if Dl != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eD:
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Dm {
		goto eE
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = Dn
	if Dn != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Do = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Do {
		goto eF
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Dp
	if Dp != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
eF:
	Dq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Dq {
		goto eG
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Dr
	if Dr != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
eG:
	Y9 = m.G1
	Za = *(*int32)(unsafe.Add(a, uint32(Y9)+uint32(_consts[75])))
	ey = Fn1206(m, Za)
	a = m.M
	if ey == 0 {
		ip = 307
		iq = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ey
	Ds = 307
	l3 = 0
	aE = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if aE == l3 {
		ag = Ds
		ah = ey
		ai = l3
		goto h
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < Dt {
		goto eH
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = Du
	if Du != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
eH:
	Dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Dv {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = Dv + 1
jM:
	Dw = Fn1208(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Dw
	if Dw == 0 {
		l4 = 0
		N = Ds
		O = aE
		P = l4
		Q = l4
		R = aE
		S = l4
		T = l3
		goto i
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Dx {
		goto eI
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Dy
	if Dy != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
eI:
	Zb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = Fn1209(m, Zb)
	a = m.M
	if aF == 0 {
		H = 307
		I = aE
		J = 0
		goto f
	}
	l5 = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dz = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[145])))
	Zd = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[46])))
	Ze = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[146])))
	G = Fn1210(m, aF, Zc, Dz, Dz, Zd, Ze)
	a = m.M
	if G != 0 {
		goto jN
	}
	DA = 0
	DC = DA
	DD = DA
jO:
	DE = 0
	N = 307
	O = aE
	P = DE
	Q = DC
	R = aF
	S = DE
	T = DD
	goto i
eJ:
	DF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < DF {
		goto eK
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = DG
	if DG != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
eK:
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH != 0 {
		goto jP
	}
	DX = 0
jQ:
	mb = 0
	N = 307
	O = mb
	P = mb
	Q = DX
	R = aF
	S = mb
	T = G
	goto i
jN:
	Zf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Zf == aE {
		goto eJ
	}
	DB = 0
	Zg = m.G1
	Zh = m.Env.PyDict_SetItemString(m, G, Zg+104743, aE)
	a = m.M
	if DB <= Zh {
		goto eJ
	}
	DC = DB
	DD = G
	goto jO
jR:
	ZH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ma)
	a = m.M
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mc
	md = 306
	ZI = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[26])))
	ez = Fn1206(m, ZJ)
	a = m.M
	if ez == mc {
		aJ = md
		aK = mc
		aL = aF
		aM = G
		goto j
	}
	DY = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = DY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = DY
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = me
	ZK = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[82])))
	if du == me {
		D5 = ez
		goto jS
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < DZ {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = DZ + 1
jT:
	gd = m.Env.PyObject_Vectorcall(m, ez, b+68, int32(-2147483648), du)
	a = m.M
	D0 = 0
	Fn1195(m, D0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D0
	D1 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < D1 {
		goto eL
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = D2
	if D2 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
eL:
	D3 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < D3 {
		goto eM
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = D4
	if D4 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
eM:
	if gd != 0 {
		goto jU
	}
	D5 = 0
jS:
	dJ = md
	dK = D5
	dL = me
	dM = aF
	dN = 0
	dO = G
	goto A
jP:
	DH = 0
	DI = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[147])))
	Zj = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[148])))
	Zk = m.Env.PyDict_SetItem(m, cH, Zi, Zj)
	a = m.M
	if Zk < DH {
		K5 = DH
		goto bb
	}
	Zl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Zm = m.G9
	Zn = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(Zn)+uint32(_consts[81])))
	if Zl != Zm {
		goto jV
	}
	Zo = m.Env.PyDict_SetItem(m, G, DJ, cH)
	a = m.M
	DK = Zo
jW:
	DL = 0
	if DK < DL {
		K5 = DL
		goto bb
	}
	DM = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < DM {
		goto eN
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = DN
	if DN != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
eN:
	l6 = 330
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		ag = l6
		ah = aF
		ai = G
		goto h
	}
	DO = 0
	DP = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[49])))
	Zr = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[144])))
	Zs = m.Env.PyDict_SetItem(m, cI, Zq, Zr)
	a = m.M
	if Zs < DO {
		K3 = DO
		goto bc
	}
	l7 = 0
	gb = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[149])))
	Zu = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[46])))
	Zv = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[1])))
	Zw = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[150])))
	l8 = Fn1211(m, gb+658240, l7, Zt, Zu, Zv, Zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	if l8 == l7 {
		K3 = l7
		goto bc
	}
	Zx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l8)
	a = m.M
	Zy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(Zy)+76)) = cI
	gc = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gc {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gc + 1
	if gc == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gc
	if gc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aw:
	Zz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ZA = m.G9
	ZB = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[151])))
	DR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Zz != ZA {
		goto jX
	}
	ZC = m.Env.PyDict_SetItem(m, G, DQ, DR)
	a = m.M
	DS = ZC
jY:
	DT = 0
	if DS < DT {
		aJ = l6
		aK = DT
		aL = aF
		aM = G
		goto j
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DU = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < DU {
		goto eO
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = DV
	if DV != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
eO:
	DW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DW
	ZE = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(ZE)+uint32(_consts[145])))
	ZG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ma = Fn1212(m, aF, ZF, ZG, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ma
	if ma != 0 {
		goto jR
	}
	DX = DW
	goto jQ
jV:
	Zp = m.Env.PyObject_SetItem(m, G, DJ, cH)
	a = m.M
	DK = Zp
	goto jW
jX:
	ZD = m.Env.PyObject_SetItem(m, G, DQ, DR)
	a = m.M
	DS = ZD
	goto jY
jU:
	D6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D6
	ZL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZL
	eA = Fn1207(m, gd, b+68, -2147483647)
	a = m.M
	D7 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < D7 {
		goto eP
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = D8
	if D8 != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
eP:
	if eA == 0 {
		aJ = md
		aK = D6
		aL = aF
		aM = G
		goto j
	}
	D9 = 0
	Ea = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[1])))
	ZN = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[145])))
	ZO = m.Env.PyDict_SetItem(m, ZM, ZN, eA)
	a = m.M
	if !(D9 <= ZO) {
		Eb = 0
		N = 307
		O = eA
		P = Eb
		Q = D9
		R = aF
		S = Eb
		T = G
		goto i
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < Ec {
		goto eQ
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = Ed
	if Ed != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
eQ:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ee = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < Ee {
		goto eR
	}
	Ef = Ee + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = Ef
	if Ef != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Eg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Eg {
		goto eS
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = Eh
	if Eh != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
eS:
	Ei = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Ei {
		goto eT
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = Ej
	if Ej != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
eT:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ek = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < Ek {
		goto eU
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = El
	if El != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
eU:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hH
	mh = m.G1
	ZP = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[4])))
	Em = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[152])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[46])))
	En = Fn1210(m, hH, ZP, Em, Em, ZQ, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = En
	cJ = 1
	if En == 0 {
		a0 = cJ
		K = b
		a1 = 344
		goto l
	}
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		d = cJ
		e = 344
		f = hH
		g = 0
		goto a
	}
	Eo = 0
	Ep = 344
	Eq = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[147])))
	ZS = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[148])))
	ZT = m.Env.PyDict_SetItem(m, cd, ZR, ZS)
	a = m.M
	if ZT < Eo {
		ag = Ep
		ah = cd
		ai = Eo
		goto h
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZU = *(*int32)(unsafe.Add(a, uint32(mi)+4))
	ZV = m.G9
	ZW = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[81])))
	if ZU != ZV {
		goto jZ
	}
	ZX = m.Env.PyDict_SetItem(m, mi, Er, cd)
	a = m.M
	Es = ZX
j0:
	Et = 0
	if Es < Et {
		ag = Ep
		ah = cd
		ai = Et
		goto h
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Eu {
		goto eV
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Ev
	if Ev != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eV:
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH != 0 {
		goto j1
	}
	Ew = 0
	d = cJ
	e = 347
	f = Ew
	g = Ew
	goto a
jZ:
	ZY = m.Env.PyObject_SetItem(m, mi, Er, cd)
	a = m.M
	Es = ZY
	goto j0
j1:
	Ex = 0
	mj = 347
	Ey = m.G1
	ZZ = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[153])))
	Z0 = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[104])))
	Z1 = m.Env.PyDict_SetItem(m, bH, ZZ, Z0)
	a = m.M
	if Z1 < Ex {
		ag = mj
		ah = bH
		ai = Ex
		goto h
	}
	Ez = 0
	EA = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[49])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[50])))
	Z4 = m.Env.PyDict_SetItem(m, bH, Z2, Z3)
	a = m.M
	if Z4 < Ez {
		ag = mj
		ah = bH
		ai = Ez
		goto h
	}
	mk = 0
	ge = m.G1
	Z5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[154])))
	Z6 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[46])))
	Z7 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[1])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[155])))
	ce = Fn1211(m, ge+658256, mk, Z5, Z6, Z7, Z8)
	a = m.M
	if ce == mk {
		ag = mj
		ah = bH
		ai = mk
		goto h
	}
	Z9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+76)) = bH
	gf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gf + 1
	if gf == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gf
	if gf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ax:
	ml = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaa = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	aab = m.G9
	aac = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[156])))
	if aaa != aab {
		goto j2
	}
	aad = m.Env.PyDict_SetItem(m, ml, EB, ce)
	a = m.M
	EC = aad
j3:
	ED = 0
	if ED <= EC {
		goto j4
	}
	bU = cJ
	bV = 347
	bW = ED
	bX = ce
	goto r
j2:
	aae = m.Env.PyObject_SetItem(m, ml, EB, ce)
	a = m.M
	EC = aae
	goto j3
j4:
	EE = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < EE {
		goto eW
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = EF
	if EF != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eW:
	EG = m.G1
	aaf = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[4])))
	aag = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[152])))
	aah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aai = m.G8
	cK = Fn1212(m, aai, aag, aaf, aah)
	a = m.M
	if cK == 0 {
		aG = cJ
		aH = 344
		aI = 0
		goto k
	}
	aaj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	EH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = EH
	aak = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[26])))
	gg = Fn1206(m, aal)
	a = m.M
	if gg == EH {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	aam = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aam
	eB = Fn1207(m, gg, b+68, -2147483647)
	a = m.M
	aan = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1195(m, aan)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	EI = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < EI {
		goto eX
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = EJ
	if EJ != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
eX:
	if eB == 0 {
		goto be
	}
	EK = 0
	EL = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[1])))
	aap = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[152])))
	aaq = m.Env.PyDict_SetItem(m, aao, aap, eB)
	a = m.M
	if !(EK <= aaq) {
		aJ = 344
		aK = EK
		aL = eB
		aM = cK
		goto j
	}
	EM = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < EM {
		goto eY
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = EN
	if EN != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
eY:
	EO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < EO {
		goto eZ
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = EP
	if EP != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
eZ:
	mm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EQ = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < EQ {
		goto e0
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = ER
	if ER != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
e0:
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mn
	ES = 351
	aar = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(aar)+uint32(_consts[37])))
	eC = Fn1206(m, aas)
	a = m.M
	if eC == mn {
		c0 = cJ
		c1 = ES
		c2 = mn
		goto x
	}
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mo
	aat = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aat
	ET = m.G1
	aau = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aau
	dv = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[158])))
	if dv == mo {
		E0 = eC
		goto j5
	}
	EU = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < EU {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = EU + 1
j6:
	aav = m.Env.PyObject_Vectorcall(m, eC, b+68, int32(-2147483647), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aav
	EV = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < EV {
		goto e1
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = EW
	if EW != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
e1:
	EX = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < EX {
		goto e2
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = EY
	if EY != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
e2:
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if EZ != 0 {
		goto j7
	}
	E0 = 0
j5:
	mp = 0
	ir = 351
	is = mo
	it = mp
	iu = E0
	iv = mp
	iw = mp
	goto aI
j7:
	gh = 0
	E1 = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[1])))
	aax = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[157])))
	aay = m.Env.PyDict_SetItem(m, aaw, aax, EZ)
	a = m.M
	if aay < gh {
		bj = cJ
		bd = b
		bk = ES
		bl = gh
		bm = gh
		bn = gh
		bo = gh
		goto o
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E2 = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < E2 {
		goto e3
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = E3
	if E3 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
e3:
	E4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E4
	aaz = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[32])))
	E5 = Fn1206(m, aaA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E5
	if E5 == 0 {
		a0 = 1
		K = b
		a1 = 353
		goto l
	}
	mr = 1
	aaB = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[157])))
	cf = Fn1206(m, aaC)
	a = m.M
	if cf == 0 {
		KX = E4
		goto bf
	}
	aaD = m.G1
	aaE = *(*int32)(unsafe.Add(a, uint32(aaD)+uint32(_consts[145])))
	E6 = Fn1206(m, aaE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E6
	hI = 353
	ms = 0
	if E6 == ms {
		ag = hI
		ah = cf
		ai = ms
		goto h
	}
	aaF = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[159])))
	aaG = m.G17
	aaH = *(*int32)(unsafe.Add(a, uint32(aaG)+4))
	E8 = *(*int32)(unsafe.Add(a, uint32(aaH)+72))
	if E8 == 0 {
		goto j8
	}
	aaI = m.G17
	aaJ = m.T0[E8].(func(*base.Module, int32, int32) int32)(m, aaI, E7)
	a = m.M
	eD = aaJ
j9:
	if eD == 0 {
		ag = hI
		ah = cf
		ai = ms
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD
	aaM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eE = Fn1207(m, aaM, b+68, -2147483647)
	a = m.M
	E9 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < E9 {
		goto e4
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Fa
	if Fa != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
e4:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fb = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < Fb {
		goto e5
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = Fc
	if Fc != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
e5:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hJ
	if eE == hJ {
		ag = hI
		ah = cf
		ai = hJ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	Fd = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Fd
	if Fd != 0 {
		goto ka
	}
	mu = 0
	N = hI
	O = eE
	P = mu
	Q = mu
	R = cf
	S = mu
	T = hJ
	goto i
j8:
	aaK = m.G17
	aaL = m.Env.PyObject_GetAttr(m, aaK, E7)
	a = m.M
	eD = aaL
	goto j9
ka:
	Fe = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < Fe {
		goto e6
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = Ff
	if Ff != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
e6:
	Fg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Fg {
		goto e7
	}
	Fh = Fg + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Fh
	if Fh != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
e7:
	aaN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eF = Fn1215(m, aaN, aaO)
	a = m.M
	if eF == 0 {
		KX = 0
		goto bf
	}
	mv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fi = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < Fi {
		goto e8
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = Fj
	if Fj != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
e8:
	Fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Fk
	mw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fl = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < Fl {
		goto e9
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = Fm
	if Fm != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
e9:
	Fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Fn
	Fo = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[1])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[160])))
	aaR = m.Env.PyDict_SetItem(m, aaP, aaQ, eF)
	a = m.M
	if !(Fn <= aaR) {
		H = 353
		I = eF
		J = Fk
		goto f
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < Fp {
		goto fa
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = Fq
	if Fq != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
fa:
	aaS = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[32])))
	bO = Fn1206(m, aaT)
	a = m.M
	if bO == 0 {
		aG = mr
		aH = 359
		aI = 0
		goto k
	}
	aaU = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[157])))
	Fr = Fn1206(m, aaV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Fr
	mx = 0
	Fs = 359
	if Fr == mx {
		H = Fs
		I = bO
		J = mx
		goto f
	}
	aaW = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[145])))
	eG = Fn1206(m, aaX)
	a = m.M
	if eG == 0 {
		H = Fs
		I = bO
		J = mx
		goto f
	}
	aaY = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[161])))
	aaZ = m.G17
	aa0 = *(*int32)(unsafe.Add(a, uint32(aaZ)+4))
	Fu = *(*int32)(unsafe.Add(a, uint32(aa0)+72))
	if Fu == 0 {
		goto kb
	}
	aa1 = m.G17
	aa2 = m.T0[Fu].(func(*base.Module, int32, int32) int32)(m, aa1, Ft)
	a = m.M
	eH = aa2
kc:
	if eH != 0 {
		goto kd
	}
	FH = 0
	FI = eG
ke:
	v = 359
	w = bO
	x = 0
	y = FH
	z = FI
	goto d
kb:
	aa3 = m.G17
	aa4 = m.Env.PyObject_GetAttr(m, aa3, Ft)
	a = m.M
	eH = aa4
	goto kc
kf:
	FJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < FJ {
		goto fb
	}
	FK = FJ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = FK
	if FK != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
fb:
	FL = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < FL {
		goto fc
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = FM
	if FM != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
fc:
	FN = 0
	FO = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[1])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[162])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aba = m.Env.PyDict_SetItem(m, aa7, aa8, aa9)
	a = m.M
	if FN <= aba {
		goto kg
	}
	aG = mr
	aH = 359
	aI = FN
	goto k
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eH
	aa5 = Fn1207(m, eG, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa5
	Fv = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < Fv {
		goto fd
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = Fw
	if Fw != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
fd:
	Fx = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Fx {
		goto fe
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = Fy
	if Fy != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
fe:
	my = 0
	Fz = 359
	FA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if FA == my {
		H = Fz
		I = bO
		J = my
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = FA
	aa6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa6
	eI = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if eI == 0 {
		H = Fz
		I = bO
		J = my
		goto f
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FB = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < FB {
		goto ff
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = FC
	if FC != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
ff:
	FD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FD
	mA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FE = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < FE {
		goto fg
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = FF
	if FF != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	FG = Fn1215(m, bO, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FG
	if FG != 0 {
		goto kf
	}
	FH = FD
	FI = eI
	goto ke
kg:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FP = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < FP {
		goto fh
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = FQ
	if FQ != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
fh:
	FR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FR
	abb = m.G1
	abc = *(*int32)(unsafe.Add(a, uint32(abb)+uint32(_consts[32])))
	FS = Fn1206(m, abc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FS
	if FS == 0 {
		a0 = 1
		K = b
		a1 = 365
		goto l
	}
	eJ = 1
	abd = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[157])))
	cg = Fn1206(m, abe)
	a = m.M
	if cg == 0 {
		aG = eJ
		aH = 365
		aI = FR
		goto k
	}
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	hL = 365
	abf = m.G1
	abg = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[145])))
	eK = Fn1206(m, abg)
	a = m.M
	if eK == hK {
		bR = hL
		bS = hK
		bT = cg
		goto t
	}
	abh = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[163])))
	abi = m.G17
	abj = *(*int32)(unsafe.Add(a, uint32(abi)+4))
	FU = *(*int32)(unsafe.Add(a, uint32(abj)+72))
	if FU == 0 {
		goto kh
	}
	abk = m.G17
	abl = m.T0[FU].(func(*base.Module, int32, int32) int32)(m, abk, FT)
	a = m.M
	eL = abl
ki:
	if eL == 0 {
		nF = hL
		nG = hK
		nH = eK
		nI = cg
		goto ag
	}
	abo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = abo
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eL
	eM = Fn1207(m, eK, b+68, -2147483647)
	a = m.M
	abp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1195(m, abp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	FV = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < FV {
		goto fi
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = FW
	if FW != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
fi:
	FX = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < FX {
		goto fj
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = FY
	if FY != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
fj:
	mC = 0
	if eM == mC {
		bR = hL
		bS = mC
		bT = cg
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	eN = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if eN != 0 {
		goto kj
	}
	v = hL
	w = eM
	x = 0
	y = mC
	z = cg
	goto d
kh:
	abm = m.G17
	abn = m.Env.PyObject_GetAttr(m, abm, FT)
	a = m.M
	eL = abn
	goto ki
kj:
	FZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < FZ {
		goto fk
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = F0
	if F0 != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
fk:
	F1 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < F1 {
		goto fl
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = F2
	if F2 != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
fl:
	abq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eO = Fn1215(m, abq, eN)
	a = m.M
	if eO == 0 {
		h4 = eJ
		h5 = 365
		h6 = eN
		h7 = 0
		goto T
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F3 = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < F3 {
		goto fm
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = F4
	if F4 != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
fm:
	F5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F5
	F6 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < F6 {
		goto fn
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = F7
	if F7 != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
fn:
	F8 = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[1])))
	abs = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[164])))
	abt = m.Env.PyDict_SetItem(m, abr, abs, eO)
	a = m.M
	if !(0 <= abt) {
		H = 365
		I = eO
		J = F5
		goto f
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < F9 {
		goto fo
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = Ga
	if Ga != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
fo:
	abu = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[164])))
	eP = Fn1206(m, abv)
	a = m.M
	if eP == 0 {
		aG = eJ
		aH = 366
		aI = 0
		goto k
	}
	Gb = 0
	Gc = m.G1
	abw = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[1])))
	abx = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[165])))
	aby = m.Env.PyDict_SetItem(m, abw, abx, eP)
	a = m.M
	if !(Gb <= aby) {
		H = 366
		I = eP
		J = Gb
		goto f
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < Gd {
		goto fp
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = Ge
	if Ge != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
fp:
	abz = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[32])))
	bP = Fn1206(m, abA)
	a = m.M
	if bP == 0 {
		aG = eJ
		aH = 372
		aI = 0
		goto k
	}
	mE = 0
	Gf = 372
	abB = m.G1
	abC = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[157])))
	ch = Fn1206(m, abC)
	a = m.M
	if ch == mE {
		H = Gf
		I = bP
		J = mE
		goto f
	}
	abD = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[145])))
	eQ = Fn1206(m, abE)
	a = m.M
	if eQ == 0 {
		a9 = Gf
		ba = bP
		bb = mE
		bc = ch
		goto n
	}
	abF = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[166])))
	abG = m.G17
	abH = *(*int32)(unsafe.Add(a, uint32(abG)+4))
	Gh = *(*int32)(unsafe.Add(a, uint32(abH)+72))
	if Gh == 0 {
		goto kk
	}
	abI = m.G17
	abJ = m.T0[Gh].(func(*base.Module, int32, int32) int32)(m, abI, Gg)
	a = m.M
	hM = abJ
kl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hM
	if hM == 0 {
		KV = eQ
		KW = ch
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	abM = Fn1207(m, eQ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abM
	mF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gi = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < Gi {
		goto fq
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = Gj
	if Gj != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Gk = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < Gk {
		goto fr
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = Gl
	if Gl != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
fr:
	mG = 0
	Gm = 372
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Gn == mG {
		a9 = Gm
		ba = bP
		bb = mG
		bc = ch
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Gn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ch
	eR = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if eR == 0 {
		a9 = Gm
		ba = bP
		bb = mG
		bc = ch
		goto n
	}
	Go = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < Go {
		goto fs
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Gp
	if Gp != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
fs:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Gq = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < Gq {
		goto ft
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = Gr
	if Gr != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
ft:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mI
	Gs = Fn1215(m, bP, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Gs
	if Gs == mI {
		KV = eR
		KW = mI
		goto bg
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Gt {
		goto fu
	}
	Gu = Gt + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Gu
	if Gu != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
fu:
	Gv = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < Gv {
		goto fv
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = Gw
	if Gw != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
fv:
	Gx = 0
	Gy = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[1])))
	abO = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[167])))
	abP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abQ = m.Env.PyDict_SetItem(m, abN, abO, abP)
	a = m.M
	if Gx <= abQ {
		goto km
	}
	aG = eJ
	aH = 372
	aI = Gx
	goto k
kk:
	abK = m.G17
	abL = m.Env.PyObject_GetAttr(m, abK, Gg)
	a = m.M
	hM = abL
	goto kl
km:
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Gz = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < Gz {
		goto fw
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = GA
	if GA != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
fw:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mK
	abR = m.G1
	abS = *(*int32)(unsafe.Add(a, uint32(abR)+uint32(_consts[37])))
	cL = Fn1206(m, abS)
	a = m.M
	if cL == mK {
		KU = mK
		goto bh
	}
	GB = 0
	GC = 379
	abT = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(abT)+uint32(_consts[35])))
	eS = Fn1206(m, abU)
	a = m.M
	if eS == 0 {
		H = GC
		I = cL
		J = GB
		goto f
	}
	abV = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(abV)+uint32(_consts[36])))
	mL = Fn1206(m, abW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mL
	if mL == 0 {
		goto bi
	}
	eT = Fn1216(m, eS, mL)
	a = m.M
	if eT == 0 {
		goto bi
	}
	GD = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < GD {
		goto fx
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = GE
	if GE != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
fx:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GF = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < GF {
		goto fy
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = GG
	if GG != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
fy:
	GH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = GH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	GI = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abX
	gi = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi
	if gi != 0 {
		goto kn
	}
	GT = cL
	GU = eT
ko:
	nv = 379
	nw = GT
	nx = GH
	ny = 0
	nz = GU
	goto bp
kp:
	GV = 0
	GW = m.G1
	ab0 = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[1])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[168])))
	ab2 = m.Env.PyDict_SetItem(m, ab0, ab1, GS)
	a = m.M
	if ab2 < GV {
		KU = GV
		goto bh
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	GX = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < GX {
		goto fz
	}
	GY = GX + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = GY
	if GY != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
fz:
	GZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GZ
	ab3 = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(ab3)+uint32(_consts[32])))
	G2 = Fn1206(m, ab4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G2
	if G2 != 0 {
		goto kq
	}
	a0 = 1
	K = b
	a1 = 380
	goto l
kn:
	GJ = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < GJ {
		GK = gi
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = GJ + 1
	abY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GK = abY
kr:
	abZ = m.Env.PyObject_Vectorcall(m, cL, b+68, int32(-2147483647), GK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abZ
	GL = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < GL {
		goto fA
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = GM
	if GM != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
fA:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GN = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < GN {
		goto fB
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = GO
	if GO != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
fB:
	GP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GP
	GQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < GQ {
		goto fC
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = GR
	if GR != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
fC:
	GS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if GS != 0 {
		goto kp
	}
	GT = GP
	GU = 0
	goto ko
kq:
	mP = 1
	ab5 = m.G1
	ab6 = *(*int32)(unsafe.Add(a, uint32(ab5)+uint32(_consts[168])))
	bQ = Fn1206(m, ab6)
	a = m.M
	if bQ == 0 {
		KT = GZ
		goto bj
	}
	ab7 = m.G1
	ab8 = *(*int32)(unsafe.Add(a, uint32(ab7)+uint32(_consts[145])))
	dw = Fn1206(m, ab8)
	a = m.M
	if dw == 0 {
		H = 380
		I = bQ
		J = 0
		goto f
	}
	G4 = 380
	Ha = 0
	ab9 = m.G1
	aca = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[21])))
	cM = Fn1206(m, aca)
	a = m.M
	if cM == 0 {
		B = G4
		C = bQ
		D = Ha
		E = dw
		F = 0
		goto e
	}
	acb = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[169])))
	acc = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	Hc = *(*int32)(unsafe.Add(a, uint32(acc)+72))
	if Hc == 0 {
		goto ks
	}
	acd = m.T0[Hc].(func(*base.Module, int32, int32) int32)(m, cM, Hb)
	a = m.M
	eU = acd
kt:
	if eU == 0 {
		B = G4
		C = bQ
		D = Ha
		E = dw
		F = cM
		goto e
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < Hd {
		goto fD
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = He
	if He != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	acf = Fn1207(m, dw, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = acf
	Hf = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < Hf {
		goto fE
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = Hg
	if Hg != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
fE:
	Hh = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Hh {
		goto fF
	}
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = Hi
	if Hi != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
fF:
	mQ = 0
	Hj = 380
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Hk == mQ {
		H = Hj
		I = bQ
		J = mQ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	eV = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if eV == 0 {
		H = Hj
		I = bQ
		J = mQ
		goto f
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Hl {
		goto fG
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Hm
	if Hm != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
fG:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hn = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < Hn {
		goto fH
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = Ho
	if Ho != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
fH:
	Hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hp
	acg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Hq = Fn1215(m, acg, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hq
	if Hq != 0 {
		goto ku
	}
	aJ = 380
	aK = 0
	aL = eV
	aM = Hp
	goto j
ks:
	ace = m.Env.PyObject_GetAttr(m, cM, Hb)
	a = m.M
	eU = ace
	goto kt
ku:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Hr = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < Hr {
		goto fI
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = Hs
	if Hs != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
fI:
	Ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Hu {
		goto fJ
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Hv
	if Hv != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
fJ:
	Hw = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[1])))
	aci = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[170])))
	acj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ack = m.Env.PyDict_SetItem(m, ach, aci, acj)
	a = m.M
	if ack < 0 {
		KT = Ht
		goto bj
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hx = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < Hx {
		goto fK
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = Hy
	if Hy != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
fK:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hN
	acl = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(acl)+uint32(_consts[32])))
	Hz = Fn1206(m, acm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hz
	HA = 382
	if Hz == hN {
		gA = mP
		gB = HA
		gC = hN
		goto H
	}
	hO = 0
	acn = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[168])))
	bI = Fn1206(m, aco)
	a = m.M
	if bI == hO {
		bj = mP
		bd = b
		bk = HA
		bl = hN
		bm = hO
		bn = hO
		bo = hO
		goto o
	}
	eW = 382
	gj = 0
	acp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[145])))
	cN = Fn1206(m, acq)
	a = m.M
	if cN == gj {
		ag = eW
		ah = bI
		ai = gj
		goto h
	}
	acr = m.G1
	acs = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[152])))
	dx = Fn1206(m, acs)
	a = m.M
	if dx == 0 {
		KR = gj
		goto bk
	}
	act = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[21])))
	cO = Fn1206(m, acu)
	a = m.M
	if cO == 0 {
		dJ = eW
		dK = dx
		dL = 0
		dM = bI
		dN = cN
		dO = gj
		goto A
	}
	acv = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(acv)+uint32(_consts[169])))
	acw = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	HC = *(*int32)(unsafe.Add(a, uint32(acw)+72))
	if HC == 0 {
		goto kv
	}
	acx = m.T0[HC].(func(*base.Module, int32, int32) int32)(m, cO, HB)
	a = m.M
	dy = acx
kw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dy
	if dy != 0 {
		goto kx
	}
	dJ = eW
	dK = dx
	dL = cO
	dM = bI
	dN = cN
	dO = gj
	goto A
kv:
	acy = m.Env.PyObject_GetAttr(m, cO, HB)
	a = m.M
	dy = acy
	goto kw
kx:
	HD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < HD {
		goto fL
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = HE
	if HE != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	gk = Fn1207(m, dx, b+68, -2147483647)
	a = m.M
	HF = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < HF {
		goto fM
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = HG
	if HG != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	HH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < HH {
		goto fN
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = HI
	if HI != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
fN:
	if gk == 0 {
		KR = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gk
	acz = Fn1207(m, cN, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acz
	HJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < HJ {
		goto fO
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = HK
	if HK != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
fO:
	HL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < HL {
		goto fP
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = HM
	if HM != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fP:
	mU = 0
	HN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if HN == mU {
		ag = eW
		ah = bI
		ai = mU
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = HN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	eX = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if eX == 0 {
		ag = eW
		ah = bI
		ai = mU
		goto h
	}
	HO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < HO {
		goto fQ
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = HP
	if HP != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
fQ:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HQ = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < HQ {
		goto fR
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(mV))) = HR
	if HR != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, mV)
	a = m.M
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	acA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HS = Fn1215(m, acA, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HS
	if HS == 0 {
		iz = 1
		iA = b
		iB = 382
		iC = 0
		iD = eX
		goto aB
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HT = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < HT {
		goto fS
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = HU
	if HU != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
fS:
	HV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HV
	HW = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < HW {
		goto fT
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = HX
	if HX != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
fT:
	HY = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[1])))
	acC = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[171])))
	acD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acE = m.Env.PyDict_SetItem(m, acB, acC, acD)
	a = m.M
	if !(0 <= acE) {
		mX = 0
		bj = 1
		bd = b
		bk = 382
		bl = mX
		bm = HV
		bn = mX
		bo = mX
		goto o
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < HZ {
		goto fU
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(mY))) = H0
	if H0 != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
fU:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mZ
	acF = m.G1
	acG = *(*int32)(unsafe.Add(a, uint32(acF)+uint32(_consts[32])))
	H1 = Fn1206(m, acG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H1
	if H1 == 0 {
		a0 = 1
		K = b
		a1 = 384
		goto l
	}
	H2 = 384
	dz = 1
	acH = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(acH)+uint32(_consts[168])))
	ci = Fn1206(m, acI)
	a = m.M
	if ci == 0 {
		c0 = dz
		c1 = H2
		c2 = mZ
		goto x
	}
	acJ = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(acJ)+uint32(_consts[145])))
	eY = Fn1206(m, acK)
	a = m.M
	if eY == 0 {
		h4 = dz
		h5 = H2
		h6 = mZ
		h7 = ci
		goto T
	}
	acL = m.G1
	acM = *(*int32)(unsafe.Add(a, uint32(acL)+uint32(_consts[21])))
	cP = Fn1206(m, acM)
	a = m.M
	if cP == 0 {
		KO = 0
		goto bl
	}
	acN = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[172])))
	acO = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	H4 = *(*int32)(unsafe.Add(a, uint32(acO)+72))
	if H4 == 0 {
		goto ky
	}
	acP = m.T0[H4].(func(*base.Module, int32, int32) int32)(m, cP, H3)
	a = m.M
	eZ = acP
kz:
	if eZ != 0 {
		goto kA
	}
	KO = cP
	goto bl
ky:
	acQ = m.Env.PyObject_GetAttr(m, cP, H3)
	a = m.M
	eZ = acQ
	goto kz
kA:
	H5 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < H5 {
		goto fV
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = H6
	if H6 != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	acR = Fn1207(m, eY, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = acR
	H7 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < H7 {
		goto fW
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = H8
	if H8 != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
fW:
	H9 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < H9 {
		goto fX
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Ia
	if Ia != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
fX:
	m0 = 0
	Ib = 384
	Ic = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Ic == m0 {
		h4 = dz
		h5 = Ib
		h6 = m0
		h7 = ci
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ic
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	e0 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if e0 == 0 {
		h4 = dz
		h5 = Ib
		h6 = m0
		h7 = ci
		goto T
	}
	Id = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Id {
		goto fY
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Ie
	if Ie != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
fY:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	If = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < If {
		goto fZ
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = Ig
	if Ig != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
fZ:
	Ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ih
	acS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ii = Fn1215(m, acS, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ii
	if Ii == 0 {
		bR = 384
		bS = Ih
		bT = e0
		goto t
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ij = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < Ij {
		goto f0
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = Ik
	if Ik != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
f0:
	Il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Il
	Im = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < Im {
		goto f1
	}
	In = Im + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = In
	if In != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
f1:
	Io = m.G1
	acT = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[1])))
	acU = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[173])))
	acV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	acW = m.Env.PyDict_SetItem(m, acT, acU, acV)
	a = m.M
	if !(0 <= acW) {
		aG = dz
		aH = 384
		aI = Il
		goto k
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ip = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < Ip {
		goto f2
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = Iq
	if Iq != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
f2:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hP
	acX = m.G1
	acY = *(*int32)(unsafe.Add(a, uint32(acX)+uint32(_consts[32])))
	Ir = Fn1206(m, acY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ir
	Is = 386
	if Ir == hP {
		gA = dz
		gB = Is
		gC = hP
		goto H
	}
	hQ = 0
	acZ = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[168])))
	cj = Fn1206(m, ac0)
	a = m.M
	if cj == hQ {
		bj = dz
		bd = b
		bk = Is
		bl = hP
		bm = hQ
		bn = hQ
		bo = hQ
		goto o
	}
	gl = 0
	hR = 386
	ac1 = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[145])))
	cQ = Fn1206(m, ac2)
	a = m.M
	if cQ == gl {
		bR = hR
		bS = gl
		bT = cj
		goto t
	}
	ac3 = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[152])))
	e1 = Fn1206(m, ac4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e1
	if e1 == 0 {
		v = hR
		w = 0
		x = cQ
		y = gl
		z = cj
		goto d
	}
	ac5 = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[21])))
	cR = Fn1206(m, ac6)
	a = m.M
	if cR == 0 {
		KJ = gl
		goto bn
	}
	ac7 = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[172])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	Iu = *(*int32)(unsafe.Add(a, uint32(ac8)+72))
	if Iu == 0 {
		goto kB
	}
	ac9 = m.T0[Iu].(func(*base.Module, int32, int32) int32)(m, cR, It)
	a = m.M
	e2 = ac9
kC:
	if e2 != 0 {
		goto kD
	}
	Iv = 0
	W = hR
	X = Iv
	Y = cQ
	Z = gl
	aa = cR
	ab = Iv
	L = cj
	goto g
kB:
	ada = m.Env.PyObject_GetAttr(m, cR, It)
	a = m.M
	e2 = ada
	goto kC
kD:
	Iw = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Iw {
		goto f3
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Ix
	if Ix != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2
	gm = Fn1207(m, e1, b+68, -2147483647)
	a = m.M
	Iy = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < Iy {
		goto f4
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = Iz
	if Iz != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
f4:
	IA = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < IA {
		goto f5
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = IB
	if IB != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
f5:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m4
	if gm == m4 {
		KJ = m4
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	adb = Fn1207(m, cQ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adb
	IC = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < IC {
		goto f6
	}
	ID = IC + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = ID
	if ID != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
f6:
	IE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < IE {
		goto f7
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = IF
	if IF != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
f7:
	IG = 0
	IH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if IH == IG {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = IH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	e3 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if e3 == 0 {
		goto bo
	}
	II = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < II {
		goto f8
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = IJ
	if IJ != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
f8:
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IK = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < IK {
		goto f9
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = IL
	if IL != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	adc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IM = Fn1215(m, adc, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IM
	if IM == 0 {
		iE = 1
		iF = b
		iG = 386
		iH = e3
		goto aA
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IN = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < IN {
		goto ga
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = IO
	if IO != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
ga:
	IP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IP
	IQ = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < IQ {
		goto gb
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = IR
	if IR != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
gb:
	IS = m.G1
	add = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[1])))
	ade = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[174])))
	adf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adg = m.Env.PyDict_SetItem(m, add, ade, adf)
	a = m.M
	if !(0 <= adg) {
		aG = 1
		aH = 386
		aI = IP
		goto k
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IT = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < IT {
		goto gc
	}
	IU = IT + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = IU
	if IU != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
gc:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m8
	adh = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[32])))
	IV = Fn1206(m, adi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = IV
	if IV == 0 {
		a0 = 1
		K = b
		a1 = 388
		goto l
	}
	IW = 388
	gn = 1
	adj = m.G1
	adk = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[168])))
	cS = Fn1206(m, adk)
	a = m.M
	if cS == 0 {
		c0 = gn
		c1 = IW
		c2 = m8
		goto x
	}
	adl = m.G1
	adm = *(*int32)(unsafe.Add(a, uint32(adl)+uint32(_consts[145])))
	dA = Fn1206(m, adm)
	a = m.M
	if dA == 0 {
		nA = IW
		nB = m8
		goto aj
	}
	IX = 388
	IY = 0
	adn = m.G1
	ado = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[21])))
	cT = Fn1206(m, ado)
	a = m.M
	if cT == 0 {
		IZ = 0
		dJ = IX
		dK = cS
		dL = IZ
		dM = dA
		dN = IZ
		dO = IY
		goto A
	}
	adp = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[175])))
	adq = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	I1 = *(*int32)(unsafe.Add(a, uint32(adq)+72))
	if I1 == 0 {
		goto kE
	}
	adr = m.T0[I1].(func(*base.Module, int32, int32) int32)(m, cT, I0)
	a = m.M
	dB = adr
kF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	if dB != 0 {
		goto kG
	}
	dJ = IX
	dK = cS
	dL = 0
	dM = dA
	dN = cT
	dO = IY
	goto A
kE:
	ads = m.Env.PyObject_GetAttr(m, cT, I0)
	a = m.M
	dB = ads
	goto kF
kG:
	I2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < I2 {
		goto gd
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = I3
	if I3 != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	adt = Fn1207(m, dA, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = adt
	I4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < I4 {
		goto ge
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = I5
	if I5 != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	I6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < I6 {
		goto gf
	}
	I7 = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = I7
	if I7 != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
gf:
	m9 = 0
	I8 = 388
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I9 == m9 {
		nA = I8
		nB = m9
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	e4 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if e4 == 0 {
		nA = I8
		nB = m9
		goto aj
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Ja {
		goto gg
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Jb
	if Jb != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
gg:
	na = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jc = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < Jc {
		goto gh
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = Jd
	if Jd != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
gh:
	Je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Je
	adu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Jf = Fn1215(m, adu, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jf
	if Jf == 0 {
		aJ = 388
		aK = 0
		aL = e4
		aM = Je
		goto j
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Jg = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < Jg {
		goto gi
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = Jh
	if Jh != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
gi:
	Ji = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ji
	Jj = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < Jj {
		goto gj
	}
	Jk = Jj + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = Jk
	if Jk != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
gj:
	Jl = m.G1
	adv = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[1])))
	adw = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[176])))
	adx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ady = m.Env.PyDict_SetItem(m, adv, adw, adx)
	a = m.M
	if !(0 <= ady) {
		aG = gn
		aH = 388
		aI = Ji
		goto k
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jm = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < Jm {
		goto gk
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = Jn
	if Jn != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
gk:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hS
	adz = m.G1
	adA = *(*int32)(unsafe.Add(a, uint32(adz)+uint32(_consts[32])))
	Jo = Fn1206(m, adA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jo
	Jp = 390
	if Jo == hS {
		gA = gn
		gB = Jp
		gC = hS
		goto H
	}
	hT = 0
	adB = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[168])))
	bq = Fn1206(m, adC)
	a = m.M
	if bq == hT {
		bj = gn
		bd = b
		bk = Jp
		bl = hS
		bm = hT
		bn = hT
		bo = hT
		goto o
	}
	adD = m.G1
	adE = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[145])))
	e5 = Fn1206(m, adE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e5
	dC = 390
	gp = 0
	if e5 == gp {
		ag = dC
		ah = bq
		ai = gp
		goto h
	}
	adF = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[152])))
	dD = Fn1206(m, adG)
	a = m.M
	if dD == 0 {
		ag = dC
		ah = bq
		ai = gp
		goto h
	}
	adH = m.G1
	adI = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[21])))
	cU = Fn1206(m, adI)
	a = m.M
	if cU == 0 {
		aJ = dC
		aK = dD
		aL = bq
		aM = gp
		goto j
	}
	adJ = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(adJ)+uint32(_consts[175])))
	adK = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	Jr = *(*int32)(unsafe.Add(a, uint32(adK)+72))
	if Jr == 0 {
		goto kH
	}
	adL = m.T0[Jr].(func(*base.Module, int32, int32) int32)(m, cU, Jq)
	a = m.M
	e6 = adL
kI:
	if e6 != 0 {
		goto kJ
	}
	Js = 0
	N = dC
	O = cU
	P = Js
	Q = dD
	R = bq
	S = Js
	T = gp
	goto i
kH:
	adM = m.Env.PyObject_GetAttr(m, cU, Jq)
	a = m.M
	e6 = adM
	goto kI
kJ:
	Jt = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < Jt {
		goto gl
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = Ju
	if Ju != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	gq = Fn1207(m, dD, b+68, -2147483647)
	a = m.M
	Jv = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < Jv {
		goto gm
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = Jw
	if Jw != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
gm:
	Jx = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Jx {
		goto gn
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Jy
	if Jy != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
gn:
	if gq == 0 {
		dH = dC
		dI = bq
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gq
	adN = Fn1207(m, e5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adN
	Jz = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < Jz {
		goto gp
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = JA
	if JA != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
gp:
	JB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < JB {
		goto gq
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = JC
	if JC != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
gq:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hU
	JD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if JD == hU {
		ag = dC
		ah = bq
		ai = hU
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = JD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	e7 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	if e7 == 0 {
		ag = dC
		ah = bq
		ai = hU
		goto h
	}
	JE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < JE {
		goto gr
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = JF
	if JF != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
gr:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JG = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < JG {
		goto gs
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = JH
	if JH != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	adO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JI = Fn1215(m, adO, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = JI
	if JI == 0 {
		a0 = 1
		K = b
		a1 = 390
		goto l
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JJ = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < JJ {
		goto gt
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = JK
	if JK != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
gt:
	JL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JL
	JM = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < JM {
		goto gu
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = JN
	if JN != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
gu:
	JO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JO
	JP = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[1])))
	adQ = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[177])))
	adR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adS = m.Env.PyDict_SetItem(m, adP, adQ, adR)
	a = m.M
	if !(JO <= adS) {
		aG = 1
		aH = 390
		aI = JL
		goto k
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JQ = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < JQ {
		goto gv
	}
	JR = JQ + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = JR
	if JR != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
gv:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	gr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1217(m, gr, b+60, b+44, b+40)
	a = m.M
	JS = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = adT
	adU = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[179])))
	ng = Fn1204(m, adU, b+64, 1)
	a = m.M
	if ng == hV {
		nh = hV
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ng
	JT = 0
	adV = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(adV)+uint32(_consts[178])))
	e8 = Fn1205(m, ng, JU)
	a = m.M
	if e8 == JT {
		nh = JT
		goto gw
	}
	adW = m.G1
	adX = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[1])))
	adY = m.Env.PyDict_SetItem(m, adX, JU, e8)
	a = m.M
	if 0 <= adY {
		goto kK
	}
	nh = e8
gw:
	adZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1195(m, adZ)
	a = m.M
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ni
	Fn1195(m, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ni
	ad0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1195(m, ad0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ni
	ad1 = m.G3
	ad2 = *(*int32)(unsafe.Add(a, uint32(ad1)))
	ad3 = Fn1218(m, gr, ad2)
	a = m.M
	if ad3 != 0 {
		goto kL
	}
	JV = 0
	h0 = 395
	h1 = JV
	h2 = hV
	h3 = JV
	goto U
gx:
	aey = m.G1
	aez = *(*int32)(unsafe.Add(a, uint32(aey)+uint32(_consts[178])))
	nn = Fn1206(m, aez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nn
	Ks = 409
	hZ = 1
	if nn != 0 {
		goto kM
	}
	aG = hZ
	aH = Ks
	aI = 0
	goto k
kL:
	e9 = m.G1
	Fn1219(m, e9+27882, 395, e9+2913)
	a = m.M
	Fn1220(m, gr, b+56, b+48, b+52)
	a = m.M
	nk = 399
	nl = 0
	ad7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[4])))
	J0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[178])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[46])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[180])))
	ar = Fn1210(m, nl, ad7, J0, J0, ad8, ad9)
	a = m.M
	if ar != 0 {
		goto kN
	}
	J1 = 0
	h0 = 399
	h1 = J1
	h2 = nl
	h3 = J1
	goto U
kK:
	JW = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < JW {
		goto gy
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = JX
	if JX != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JY = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < JY {
		goto gz
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = JZ
	if JZ != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
gz:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hW
	ad4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1195(m, ad4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hW
	ad5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1195(m, ad5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hW
	ad6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1195(m, ad6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hW
	goto gx
kN:
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		h0 = nk
		h1 = 0
		h2 = nl
		h3 = ar
		goto U
	}
	J2 = 0
	J3 = m.G1
	aea = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[181])))
	aeb = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[144])))
	aec = m.Env.PyDict_SetItem(m, ck, aea, aeb)
	a = m.M
	if !(J2 <= aec) {
		cV = nk
		cW = 0
		cX = J2
		cY = ar
		cZ = ck
		goto y
	}
	aed = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aee = m.G9
	aef = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[81])))
	if aed != aee {
		goto kO
	}
	aeg = m.Env.PyDict_SetItem(m, ar, J4, ck)
	a = m.M
	J5 = aeg
kP:
	J6 = 0
	if J6 <= J5 {
		goto kQ
	}
	cV = nk
	cW = 0
	cX = J6
	cY = ar
	cZ = ck
	goto y
kO:
	aeh = m.Env.PyObject_SetItem(m, ar, J4, ck)
	a = m.M
	J5 = aeh
	goto kP
kQ:
	J7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < J7 {
		goto gA
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = J8
	if J8 != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
gA:
	J9 = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[4])))
	aej = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[178])))
	Ka = 0
	aek = m.G8
	bJ = Fn1212(m, aek, aej, aei, ar)
	a = m.M
	if bJ == 0 {
		h0 = 399
		h1 = 0
		h2 = Ka
		h3 = ar
		goto U
	}
	ael = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	hX = 398
	aem = m.G1
	aen = *(*int32)(unsafe.Add(a, uint32(aem)+uint32(_consts[26])))
	fa = Fn1206(m, aen)
	a = m.M
	if fa == 0 {
		cV = hX
		cW = 0
		cX = Ka
		cY = ar
		cZ = bJ
		goto y
	}
	Kb = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Kb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Kb
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hY
	aeo = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aeo)+uint32(_consts[82])))
	if dE == hY {
		cV = hX
		cW = fa
		cX = hY
		cY = ar
		cZ = bJ
		goto y
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Kc {
		goto kR
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = Kc + 1
kR:
	gs = m.Env.PyObject_Vectorcall(m, fa, b+68, int32(-2147483648), dE)
	a = m.M
	Kd = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Kd {
		goto gB
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Ke
	if Ke != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
gB:
	Kf = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < Kf {
		goto gC
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = Kg
	if Kg != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
gC:
	if gs == 0 {
		cV = hX
		cW = 0
		cX = hY
		cY = ar
		cZ = bJ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	Kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kh
	fb = Fn1207(m, gs, b+68, -2147483647)
	a = m.M
	Ki = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Ki {
		goto gD
	}
	Kj = Ki + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Kj
	if Kj != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
gD:
	if fb == 0 {
		cV = hX
		cW = Kh
		cX = 0
		cY = ar
		cZ = bJ
		goto y
	}
	Kk = 0
	Kl = m.G1
	aep = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[1])))
	aeq = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[178])))
	aer = m.Env.PyDict_SetItem(m, aep, aeq, fb)
	a = m.M
	if !(Kk <= aer) {
		cV = 399
		cW = Kk
		cX = fb
		cY = ar
		cZ = bJ
		goto y
	}
	Km = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < Km {
		goto gE
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = Kn
	if Kn != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
gE:
	Ko = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Ko {
		goto gF
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Kp
	if Kp != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
gF:
	Kq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Kq {
		goto gG
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Kr
	if Kr != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
gG:
	aes = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1195(m, aes)
	a = m.M
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nm
	aet = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1195(m, aet)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nm
	aeu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1195(m, aeu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nm
	aev = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aew = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aex = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1221(m, gr, aev, aew, aex)
	a = m.M
	goto gx
kM:
	Kt = 0
	Ku = m.G1
	aeA = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[1])))
	aeB = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[182])))
	aeC = m.Env.PyDict_SetItem(m, aeA, aeB, nn)
	a = m.M
	if aeC < Kt {
		c0 = hZ
		c1 = Ks
		c2 = Kt
		goto x
	}
	no = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kv = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < Kv {
		goto gH
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = Kw
	if Kw != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
gH:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = np
	aeD = m.G1
	aeE = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[178])))
	nq = Fn1206(m, aeE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nq
	Kx = 410
	if nq == np {
		c0 = hZ
		c1 = Kx
		c2 = np
		goto x
	}
	gt = 0
	Ky = m.G1
	aeF = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[1])))
	aeG = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[183])))
	aeH = m.Env.PyDict_SetItem(m, aeF, aeG, nq)
	a = m.M
	if aeH < gt {
		bj = hZ
		bd = b
		bk = Kx
		bl = gt
		bm = gt
		bn = gt
		bo = gt
		goto o
	}
	nr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kz = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < Kz {
		goto gI
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = KA
	if KA != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
gI:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ns
	nt = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nt
	if nt == ns {
		KG = ns
		goto bq
	}
	KB = 0
	KC = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[1])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[184])))
	aeK = m.Env.PyDict_SetItem(m, aeI, aeJ, nt)
	a = m.M
	if aeK < KB {
		KG = KB
		goto bq
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KD = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < KD {
		cr = b
		goto s
	}
	KE = KD + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = KE
	if KE != 0 {
		cr = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
	cr = b
	goto s
hd:
	LD = 1
	LE = b
	LF = gD
	LG = gF
	LH = gG
	LI = gH
	LJ = gI
	goto aK
gU:
	aeV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aeV != 0 {
		cr = K
		goto s
	}
	aeW = m.G1
	aeX = m.G3
	aeY = *(*int32)(unsafe.Add(a, uint32(aeX)))
	m.Env.PyErr_SetString(m, aeY, aeW+27877)
	a = m.M
	cr = K
	goto s
gS:
	Mn = 0
	goto gT
}
func Fn1592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var hK, ry, c, hL, hM, rz, rA, rB, hN, rC, hO, hP, hQ, hR, rD, fx int32
	var rE, cU, hS, hT, rF, rG, rH, hU, aD, rI, hV, rJ, hW, rK, rL, h int32
	var hX, hY, cV, rM, hZ, rN, rO, fy, h0, rP, fz, h1, fA, aE, rQ, rR int32
	var rS, rT, rU, ee, h2, h3, rV, h4, rW, ef, fB, h5, h6, h7, h8, h9 int32
	var cW, ia, fC, fD, fE, rX, rY, fF, ib, rZ, fG, ic, r0, fH, id, fI int32
	var aF, r1, r2, r3, r4, r5, eg, ie, ig, r6, r7, r8, r9, sa, ih, sb int32
	var sc, sd, se, sf, ii, sg, sh, si, sj, aG, sk, sl, sm, sn, so, eh int32
	var ij, ik, fJ, fK, a4, il, sp, sq, fL, r, im, in, fM, sr, ss, io int32
	var st, su, cX, cY, ip, iq, fN, ir, is, it, iu, sv, fO, sw, cZ, iv int32
	var iw, sx, sy, sz, ix, aH, sA, iy, sB, iz, sC, sD, bn, iA, iB, fP int32
	var iC, iD, iE, sE, iF, sF, fQ, sG, c0, iG, iH, sH, sI, sJ, iI, fR int32
	var sK, fS, sL, c1, iJ, iK, sM, sN, sO, iL, aI, sP, iM, sQ, iN, sR int32
	var sS, bo, iO, iP, iQ, iR, iS, fT, a5, sT, fU, bp, sU, iT, fV, iU int32
	var fW, iV, sV, a6, H, Q, iW, sW, fX, sX, c2, iX, iY, sY, sZ, s0 int32
	var fY, ei, s1, s2, fZ, c3, iZ, i0, f0, f1, i1, i2, a7, ej, ek, s3 int32
	var a8, i3, i4, f2, i5, i6, i7, s4, f3, s5, c4, el, i8, i9, ja, jb int32
	var jc, em, jd, je, jf, jg, c5, jh, ji, jj, jk, jl, jm, s6, f4, jn int32
	var s7, jo, jp, f5, bT, f6, s8, en, bq, a9, s9, jq, ta, tb, tc, td int32
	var te, f7, jr, f8, js, tf, jt, f9, ju, tg, th, ga, jv, jw, eo, jx int32
	var jy, jz, ep, jA, jB, jC, jD, gb, jE, jF, jG, jH, jI, jJ, jK, ao int32
	var br, jL, jM, ti, gc, tj, c6, jN, jO, tk, tl, tm, jP, aJ, tn, to int32
	var gd, c7, jQ, jR, ge, jS, jT, bs, eq, er, tp, gf, es, jU, jV, gg int32
	var jW, jX, jY, jZ, tq, tr, ts, c8, j0, tt, tu, tv, gh, c9, j1, j2 int32
	var gi, gj, j3, j4, da, et, eu, tw, ev, gk, j5, j6, j7, tx, ty, j8 int32
	var tz, j9, ka, tA, gl, tB, db, kb, kc, tC, tD, tE, kd, aK, tF, ke int32
	var tG, kf, tH, tI, gm, kg, kh, ki, ew, kj, kk, kl, ex, km, tJ, gn int32
	var tK, dc, kn, ko, tL, tM, tN, kp, aL, tO, tP, gp, gq, kq, kr, ks int32
	var kt, dd, bU, ku, kv, tQ, kw, kx, ky, kz, bt, gr, tR, tS, de, ey int32
	var kA, kB, kC, tT, gs, tU, df, kD, kE, tV, tW, tX, tY, tZ, kF, aM int32
	var t0, t1, gt, gu, kG, kH, kI, kJ, bV, dg, kK, kL, t2, kM, kN, kO int32
	var kP, dh, t3, t4, kQ, t5, kR, t6, kS, kT, t7, t8, ba, t9, ua, gv int32
	var gw, kU, kV, kW, kX, kY, gx, di, kZ, ub, k0, k1, k2, k3, k4, k5 int32
	var uc, ud, bb, gy, ue, k6, uf, k7, ug, uh, bu, k8, k9, gz, la, lb int32
	var lc, dj, gA, ui, uj, uk, ul, dk, um, ez, dl, ld, le, un, lf, eA int32
	var uo, up, uq, lg, bW, ur, us, lh, li, lj, ut, uu, uv, uw, dm, ux int32
	var lk, gB, ll, lm, ln, eB, dn, lo, lp, az, aA, aN, lq, aO, lr, bv int32
	var bw, bx, aP, bc, bd, ls, eC, lt, lu, lv, lw, do, lx, ly, eD, uy int32
	var uz, gC, dp, lz, lA, gD, gE, lB, lC, be, eE, eF, uA, gF, lD, lE int32
	var gG, lF, lG, lH, uB, lI, lJ, uC, gH, uD, dq, lK, lL, uE, uF, uG int32
	var uH, uI, lM, aQ, uJ, uK, gI, gJ, lN, lO, lP, lQ, lR, dr, lS, uL int32
	var eG, eH, lT, lU, lV, lW, lX, uM, aR, uN, lY, uO, lZ, l5, uP, l int32
	var e, f, b, d, l6, l7, uQ, ds, l8, uR, uS, l9, ma, aS, uT, eI int32
	var mb, uU, uV, uW, uX, mc, uY, uZ, u0, u1, md, me, mf, mg, mh, u2 int32
	var mi, mj, mk, dt, u3, ml, eJ, mm, mn, mo, mp, mq, aT, u4, u5, by int32
	var u6, u7, u8, mr, u9, va, vb, vc, vd, ms, ve, vf, bf, vg, mt, gK int32
	var vh, vi, mu, mv, vj, eK, mw, aB, vk, gL, vl, vm, vn, bg, vo, mx int32
	var vp, my, vq, vr, gM, vs, bz, mz, mA, eL, mB, vt, mC, vu, eM, vv int32
	var vw, ap, vx, gN, mD, mE, vy, vz, vA, vB, vC, mF, mG, vD, vE, vF int32
	var bh, vG, mH, vH, mI, vI, vJ, gO, mJ, mK, vK, mL, gP, mM, mN, eN int32
	var vL, vM, gQ, mO, mP, mQ, eO, mR, mS, vN, vO, vP, vQ, vR, eP, mT int32
	var gR, vS, mU, vT, mV, mW, mX, mY, bX, mZ, m0, m1, bY, eQ, eR, eS int32
	var m2, vU, vV, vW, m3, m4, vX, m5, vY, m6, vZ, bZ, b0, m7, v0, v1 int32
	var m8, gS, m9, na, v2, v3, gT, v4, nb, gU, nc, nd, ne, nf, ng, nh int32
	var ni, nj, nk, nl, nm, nn, o, j, p, q, no, gV, np, v5, v6, nq int32
	var nr, ns, i, nt, v7, v8, eT, gW, nu, nv, gX, eU, g, I, s, bi int32
	var v9, wa, wb, wc, nw, wd, nx, we, wf, R, ny, nz, gY, wg, wh, bA int32
	var eV, nA, nB, nC, nD, nE, nF, nG, nH, gZ, wi, wj, b1, eW, nI, nJ int32
	var nK, wk, nL, nM, nN, nO, nP, nQ, wl, g0, wm, du, nR, nS, wn, wo int32
	var wp, nT, g1, nU, eX, wq, nV, wr, nW, ws, wt, aU, nX, g2, nY, nZ int32
	var n0, wu, n1, n2, wv, ww, n3, k, eY, n4, n5, n6, n7, n8, n9, oa int32
	var wx, wy, wz, wA, ob, oc, od, oe, of, wB, og, wC, oh, wD, wE, bB int32
	var oi, oj, ok, ol, wF, om, wG, on, wH, wI, S, oo, op, wJ, wK, bC int32
	var oq, or, os, ot, ou, ov, ow, wL, wM, b2, wN, ox, oy, oz, oA, oB int32
	var g3, oC, oD, oE, oF, b3, b4, wO, wP, wQ, wR, oG, wS, oH, wT, wU int32
	var g4, oI, oJ, b5, b6, aq, b7, b8, b9, aV, ca, wV, oK, wW, oL, wX int32
	var oM, wY, dv, wZ, oN, w0, oO, w1, oP, w2, T, bD, ar, as, at, au int32
	var av, aw, ax, ay, oQ, eZ, w3, w4, oR, oS, n, g5, oT, oU, w5, w6 int32
	var w7, w8, oV, oW, w9, g6, oX, oY, xa, xb, oZ, xc, o0, xd, o1, xe int32
	var bE, g7, bj, o2, xf, xg, o3, o4, e0, xh, o5, U, g8, aC, xi, xj int32
	var o6, e1, xk, g9, o7, ha, o8, o9, hb, e2, xl, hc, pa, xm, xn, xo int32
	var pb, pc, pd, pe, pf, pg, ph, pi, pj, bk, pk, pl, pm, xp, pn, xq int32
	var po, xr, xs, e3, xt, hd, pp, pq, cb, bl, pr, xu, xv, ps, xw, xx int32
	var pt, pu, bF, pv, xy, xz, he, pw, px, xA, cc, py, pz, pA, cd, pB int32
	var pC, hf, pD, bG, bH, xB, hg, pE, pF, pG, bm, pH, pI, xC, xD, pJ int32
	var pK, xE, hh, xF, dw, pL, pM, xG, xH, xI, pN, aW, xJ, xK, hi, hj int32
	var pO, pP, pQ, pR, dx, ce, pS, pT, dy, pU, pV, pW, pX, pY, pZ, e4 int32
	var hk, xL, xM, xN, p0, p1, xO, xP, hl, p2, p3, xQ, e5, p4, xR, hm int32
	var p5, p6, p7, p8, p9, e6, dz, dA, qa, qb, qc, qd, qe, dB, dC, qf int32
	var qg, qh, xS, xT, qi, dD, xU, hn, qj, qk, ho, xV, xW, xX, dE, hp int32
	var ql, qm, xY, qn, dF, qo, xZ, qp, x0, x1, J, K, L, N, O, P int32
	var qq, cf, cg, ch, ci, cj, ck, cl, cm, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, qB, qC, qD, qE, qF, qG, qH, qI, qJ int32
	var qK, qL, qM, qN, qO, e7, e8, e9, qP, qQ, qR, qS, qT, qU, qV, aX int32
	var V, W, X, fa, fb, fc, fd, aY, dG, bI, dH, qW, qX, aZ, a0, a1 int32
	var a2, a3, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, qY, qZ, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, q0, q1, u, v, w, t, x, y, z, A, B, C, D, E int32
	var F, G, fe, q2, q3, ff, q4, q5, q6, q7, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, q8, q9, fv, cS, cT, bJ, fw, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, ra, rb, rc, rd, re, rf, rg, rh int32
	var ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx int32
	var x2, x3, ec, ed float64
	hK = 0
	ry = m.G0
	c = ry - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hK
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hL {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hL + 1
cJ:
	hM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hM {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hM + 1
cK:
	rz = m.G5
	rA = m.G30
	rB = m.G31
	hN = base.B2i32(l3 == rB) | (base.B2i32(l3 == rA) | base.B2i32(l3 == rz))
	if hN != 1 {
		goto cL
	}
	rC = m.G31
	hQ = base.B2i32(l3 == rC)
cM:
	if hQ == 0 {
		goto aO
	}
	hR = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[185])))
	fx = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[186])))
	rE = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, rD, fx, rE)
	a = m.M
	if cU == 0 {
		goto cN
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hS {
		aD = cU
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hS + 1
	aD = cU
aP:
	rI = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[187])))
	rJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if hW == 0 {
		goto cO
	}
	rK = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, aD, hV)
	a = m.M
	h = rK
cP:
	if h != 0 {
		goto cQ
	}
	dG = 0
	bI = aD
	dH = 996
r:
	qW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qW {
		goto aQ
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qX
	if qX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aQ:
	aZ = dG
	a0 = 0
	a1 = dH
	a2 = 0
g:
	a3 = 0
	cn = l1
	co = l2
	cp = a3
	cq = c
	cr = a3
	cs = a3
	ct = a0
	cu = a1
	cv = a2
	cw = aZ
	cx = a3
	cy = a3
	cz = a3
	cA = a3
	cB = a3
	cC = a3
s:
	if cw == 0 {
		dI = cn
		dJ = co
		dK = cp
		dL = cq
		dM = cr
		dN = cs
		dO = ct
		dP = cu
		dQ = cv
		dR = cx
		dS = cy
		dT = cz
		dU = cA
		dV = cB
		dW = cC
		goto A
	}
	Y = cn
	Z = co
	aa = cp
	ab = cq
	ac = cr
	ad = cs
	ae = ct
	af = cu
	ag = cv
	ah = cw
	ai = cx
	aj = cy
	ak = cz
	al = cA
	am = cB
	an = cC
f:
	qY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < qY {
		dI = Y
		dJ = Z
		dK = aa
		dL = ab
		dM = ac
		dN = ad
		dO = ae
		dP = af
		dQ = ag
		dR = ai
		dS = aj
		dT = ak
		dU = al
		dV = am
		dW = an
		goto A
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qZ
	if qZ != 0 {
		dI = Y
		dJ = Z
		dK = aa
		dL = ab
		dM = ac
		dN = ad
		dO = ae
		dP = af
		dQ = ag
		dR = ai
		dS = aj
		dT = ak
		dU = al
		dV = am
		dW = an
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	dI = Y
	dJ = Z
	dK = aa
	dL = ab
	dM = ac
	dN = ad
	dO = ae
	dP = af
	dQ = ag
	dR = ai
	dS = aj
	dT = ak
	dU = al
	dV = am
	dW = an
A:
	if dM == 0 {
		u = dI
		v = dJ
		w = dK
		t = dL
		x = dN
		y = dO
		z = dP
		A = dQ
		B = dR
		C = dS
		D = dT
		E = dU
		F = dV
		G = dW
		goto b
	}
	dX = dI
	dY = dJ
	dZ = dK
	d0 = dL
	d1 = dM
	d2 = dN
	d3 = dO
	d4 = dP
	d5 = dQ
	d6 = dR
	d7 = dS
	d8 = dT
	d9 = dU
	ea = dV
	eb = dW
aR:
	q0 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < q0 {
		u = dX
		v = dY
		w = dZ
		t = d0
		x = d2
		y = d3
		z = d4
		A = d5
		B = d6
		C = d7
		D = d8
		E = d9
		F = ea
		G = eb
		goto b
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = q1
	if q1 != 0 {
		u = dX
		v = dY
		w = dZ
		t = d0
		x = d2
		y = d3
		z = d4
		A = d5
		B = d6
		C = d7
		D = d8
		E = d9
		F = ea
		G = eb
		goto b
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	u = dX
	v = dY
	w = dZ
	t = d0
	x = d2
	y = d3
	z = d4
	A = d5
	B = d6
	C = d7
	D = d8
	E = d9
	F = ea
	G = eb
b:
	fe = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if fe == 0 {
		goto B
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < q2 {
		goto B
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = q3
	if q3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
B:
	ff = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ff == 0 {
		goto C
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < q4 {
		goto C
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = q5
	if q5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
C:
	q6 = m.G1
	Fn1370(m, q6+24448, z, q6+2819)
	a = m.M
	q7 = 0
	cD = q7
	cE = u
	cF = v
	cG = w
	cH = t
	cI = q7
	cJ = x
	cK = y
	cL = A
	cM = B
	cN = C
	cO = D
	cP = E
	cQ = F
	cR = G
t:
	if cK == 0 {
		fv = cD
		cS = cE
		cT = cF
		bJ = cG
		fw = cH
		bK = cI
		bL = cJ
		bM = cL
		bN = cM
		bO = cN
		bP = cO
		bQ = cP
		bR = cQ
		bS = cR
		goto D
	}
	fg = cD
	fh = cE
	fi = cF
	fj = cG
	fk = cH
	fl = cI
	fm = cJ
	fn = cK
	fo = cL
	fp = cM
	fq = cN
	fr = cO
	fs = cP
	ft = cQ
	fu = cR
cR:
	q8 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < q8 {
		fv = fg
		cS = fh
		cT = fi
		bJ = fj
		fw = fk
		bK = fl
		bL = fm
		bM = fo
		bN = fp
		bO = fq
		bP = fr
		bQ = fs
		bR = ft
		bS = fu
		goto D
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = q9
	if q9 != 0 {
		fv = fg
		cS = fh
		cT = fi
		bJ = fj
		fw = fk
		bK = fl
		bL = fm
		bM = fo
		bN = fp
		bO = fq
		bP = fr
		bQ = fs
		bR = ft
		bS = fu
		goto D
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
	fv = fg
	cS = fh
	cT = fi
	bJ = fj
	fw = fk
	bK = fl
	bL = fm
	bM = fo
	bN = fp
	bO = fq
	bP = fr
	bQ = fs
	bR = ft
	bS = fu
D:
	if bM == 0 {
		goto E
	}
	ra = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ra {
		goto E
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = rb
	if rb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
E:
	if bJ == 0 {
		goto F
	}
	rc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < rc {
		goto F
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rd
	if rd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	if bS == 0 {
		goto G
	}
	re = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < re {
		goto G
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rf
	if rf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
G:
	if bR == 0 {
		goto H
	}
	rg = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < rg {
		goto H
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = rh
	if rh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
H:
	if bL == 0 {
		goto I
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ri {
		goto I
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = rj
	if rj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	if bP == 0 {
		goto J
	}
	rk = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < rk {
		goto J
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rl
	if rl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
J:
	if bQ == 0 {
		goto K
	}
	rm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < rm {
		goto K
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = rn
	if rn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
K:
	if bK == 0 {
		goto L
	}
	ro = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ro {
		goto L
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rp
	if rp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
L:
	if bO == 0 {
		goto M
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rq {
		goto M
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = rr
	if rr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
M:
	if bN == 0 {
		goto N
	}
	rs = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < rs {
		goto N
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = rt
	if rt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
N:
	ru = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ru {
		goto aS
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = rv
	if rv != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aS:
	rw = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < rw {
		goto aT
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = rx
	if rx != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aT:
	m.G0 = fw + 32
	return fv
u:
	aY = 0
	Y = l1
	Z = l2
	aa = aY
	ab = c
	ac = fa
	ad = aY
	ae = aY
	af = fb
	ag = aY
	ah = fc
	ai = fd
	aj = aY
	ak = aY
	al = aY
	am = aY
	an = aY
	goto f
d:
	fa = V
	fb = W
	fc = X
	fd = 0
	goto u
aU:
	V = 0
	W = 1000
	X = l4
	goto d
aV:
	aX = 0
	Y = qP
	Z = qQ
	aa = aX
	ab = qR
	ac = qS
	ad = aX
	ae = qT
	af = qU
	ag = aX
	ah = qV
	ai = aX
	aj = aX
	ak = aX
	al = aX
	am = aX
	an = aX
	goto f
v:
	qP = l1
	qQ = l2
	qR = c
	qS = e7
	qT = e8
	qU = e9
	qV = l4
	goto aV
aW:
	e7 = 0
	e8 = qO
	e9 = 1006
	goto v
aX:
	qN = 0
	u = qB
	v = qC
	w = qD
	t = qE
	x = qF
	y = qG
	z = qH
	A = qI
	B = qN
	C = qN
	D = qJ
	E = qK
	F = qL
	G = qM
	goto b
O:
	qB = hz
	qC = hA
	qD = hB
	qE = hC
	qF = hD
	qG = hE
	qH = hF
	qI = hG
	qJ = hH
	qK = 0
	qL = hI
	qM = hJ
	goto aX
aY:
	hz = qr
	hA = qs
	hB = qt
	hC = qu
	hD = qv
	hE = qw
	hF = qx
	hG = qy
	hH = 0
	hI = qz
	hJ = qA
	goto O
P:
	qr = hq
	qs = hr
	qt = hs
	qu = ht
	qv = 0
	qw = hu
	qx = hv
	qy = hw
	qz = hx
	qA = hy
	goto aY
m:
	hq = cf
	hr = cg
	hs = ch
	ht = ci
	hu = cj
	hv = ck
	hw = cl
	hx = 0
	hy = cm
	goto P
c:
	qq = 0
	cf = J
	cg = K
	ch = qq
	ci = L
	cj = N
	ck = O
	cl = P
	cm = qq
	goto m
cL:
	hO = 0
	hP = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if hO <= hP {
		hQ = hP
		goto cM
	}
	J = l1
	K = l2
	L = c
	N = hO
	O = 996
	P = 0
	goto c
aO:
	it = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < it {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = it + 1
cS:
	iu = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[185])))
	fO = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[186])))
	sw = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, sv, fO, sw)
	a = m.M
	if cZ == 0 {
		goto cT
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iv {
		aH = cZ
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iv + 1
	aH = cZ
aZ:
	sA = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[187])))
	sB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(sB)+72))
	if iz == 0 {
		goto cU
	}
	sC = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, aH, iy)
	a = m.M
	bn = sC
cV:
	if bn != 0 {
		goto cW
	}
	dG = l4
	bI = aH
	dH = 1000
	goto r
a0:
	is = 0
	J = l1
	K = l2
	L = c
	N = is
	O = 996
	P = is
	goto c
cN:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto cX
	}
	rF = m.G11
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_GivenExceptionMatches(m, hT, rG)
	a = m.M
	if rH == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	hU = Fn1373(m, fx)
	a = m.M
	if hU == 0 {
		goto a0
	}
	aD = hU
	goto aP
cO:
	rL = m.Env.PyObject_GetAttr(m, aD, hV)
	a = m.M
	h = rL
	goto cP
cQ:
	hX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hX {
		goto a1
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hY
	if hY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	cV = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	rM = m.G35
	if cV != rM {
		goto cY
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rN = m.G35
	if hZ != rN {
		goto cZ
	}
	x2 = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	x3 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_eq(x2, x3) != 0 {
		goto i
	}
	r = 1
a:
	im = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < im {
		goto a2
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = in
	if in != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a2:
	if r == 0 {
		goto aO
	}
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ss
	io = 997
	st = m.G25
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	cX = Fn1362(m, su, c+4, -2147483647)
	a = m.M
	if cX == fM {
		fN = fM
		goto Q
	}
	cY = 0
	Fn1403(m, cX, cY, cY)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ip {
		fN = cY
		goto Q
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iq
	if iq != 0 {
		fN = cY
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	J = l1
	K = l2
	L = c
	N = cY
	O = io
	P = 0
	goto c
a3:
	V = ir
	W = 996
	X = h
	goto d
R:
	ir = 0
	goto a3
S:
	r = base.B2i32(fL != 0)
	goto a
i:
	r = 0
	goto a
c0:
	sp = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	sq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fL = sp - sq
	goto S
j:
	il = 0
	if il <= a4 {
		r = a4
		goto a
	}
	ir = il
	goto a3
T:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	a4 = fK
	goto j
n:
	aG = m.Env.PyObject_RichCompare(m, l4, h, int32(3))
	a = m.M
	if aG == 0 {
		goto R
	}
	sk = m.G31
	if aG == sk {
		goto a4
	}
	sl = m.G30
	if aG == sl {
		goto a4
	}
	sm = m.G5
	if aG != sm {
		goto c1
	}
a4:
	sn = m.G31
	eh = base.B2i32(aG == sn)
c2:
	ij = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ij {
		a4 = eh
		goto j
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ik
	if ik != 0 {
		a4 = eh
		goto j
	}
	fJ = aG
	fK = eh
	goto T
cY:
	rV = m.G36
	if cV != rV {
		goto c3
	}
	if l4 == h {
		goto i
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rW = m.G36
	if h4 != rW {
		goto c4
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ef != fB {
		goto c5
	}
	cW = int32(uint32(ef) >> 3)
c6:
	if cW != 0 {
		goto c7
	}
	r = 0
	goto a
cZ:
	rO = m.G36
	if hZ != rO {
		goto n
	}
	ec = *(*float64)(unsafe.Add(a, uint32(l4)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(fy) {
		goto c8
	}
	h0 = 1
	rP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_eq(ec, base.F64_convert_i32_s(rP*(h0-fy&3))) != 0 {
		goto i
	}
	r = h0
	goto a
c8:
	fz = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ec)<<1) {
		r = fz
		goto a
	}
	h1 = fy & 3
	if base.F64_ge(ec, float64(0)) == 0 {
		goto c9
	}
	fA = 1
	if uint32(fA) < uint32(h1) {
		r = fA
		goto a
	}
	if base.F64_lt(ec, float64(1.073741824e+09)) != 0 {
		r = fA
		goto a
	}
da:
	aE = m.Env.PyObject_RichCompare(m, l4, h, int32(3))
	a = m.M
	if aE == 0 {
		goto R
	}
	rQ = m.G31
	if aE == rQ {
		goto a5
	}
	rR = m.G30
	if aE == rR {
		goto a5
	}
	rS = m.G5
	if aE != rS {
		goto db
	}
a5:
	rT = m.G31
	ee = base.B2i32(aE == rT)
dc:
	h2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h2 {
		a4 = ee
		goto j
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h3
	if h3 == 0 {
		fJ = aE
		fK = ee
		goto T
	}
	a4 = ee
	goto j
c9:
	if h1 == 0 {
		r = fz
		goto a
	}
	if base.F64_gt(ec, float64(-1.073741824e+09)) != 0 {
		r = fz
		goto a
	}
	goto da
db:
	rU = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	ee = rU
	goto dc
c3:
	r6 = m.G17
	if cV != r6 {
		goto dd
	}
	if l4 == h {
		goto i
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r8 = m.G17
	if r7 != r8 {
		goto n
	}
	r9 = m.Env.PyUnicode_Equal(m, l4, h)
	a = m.M
	r = base.B2i32(r9 == 0)
	goto a
c4:
	rZ = m.G35
	if h4 != rZ {
		goto n
	}
	ed = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 15 < uint32(fG) {
		goto de
	}
	ic = 1
	r0 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if base.F64_ne(ed, base.F64_convert_i32_s(r0*(ic-fG&3))) != 0 {
		r = ic
		goto a
	}
	goto i
c5:
	h5 = 3
	h6 = ef & h5
	if h6 != fB&h5 {
		r = 1
		goto a
	}
	h7 = 1
	h8 = 3
	h9 = int32(uint32(ef) >> (uint(h8) % 32))
	if base.B2i32(h9-int32(uint32(fB)>>(uint(h8)%32)) != 0)&base.B2i32(h6 != h7) != 0 {
		r = h7
		goto a
	}
	cW = h9
	goto c6
c7:
	if cW == 1 {
		goto c0
	}
	ia = cW<<2 + 8
	fC = cW
	fD = l4 + ia
	fE = h + ia
df:
	rX = *(*int32)(unsafe.Add(a, uint32(fD)))
	rY = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = rX - rY
	if uint32(fC) < 2 {
		fL = fF
		goto S
	}
	ib = -4
	if fF == 0 {
		fC = fC + -1
		fD = fD + ib
		fE = fE + ib
		goto df
	}
	fL = fF
	goto S
de:
	fH = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ed)<<1) {
		r = fH
		goto a
	}
	id = fG & 3
	if base.F64_ge(ed, float64(0)) == 0 {
		goto dg
	}
	fI = 1
	if uint32(fI) < uint32(id) {
		r = fI
		goto a
	}
	if base.F64_lt(ed, float64(1.073741824e+09)) != 0 {
		r = fI
		goto a
	}
dh:
	aF = m.Env.PyObject_RichCompare(m, l4, h, int32(3))
	a = m.M
	if aF == 0 {
		goto R
	}
	r1 = m.G31
	if aF == r1 {
		goto a6
	}
	r2 = m.G30
	if aF == r2 {
		goto a6
	}
	r3 = m.G5
	if aF != r3 {
		goto di
	}
a6:
	r4 = m.G31
	eg = base.B2i32(aF == r4)
dj:
	ie = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ie {
		a4 = eg
		goto j
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ig
	if ig == 0 {
		fJ = aF
		fK = eg
		goto T
	}
	a4 = eg
	goto j
dg:
	if id == 0 {
		r = fH
		goto a
	}
	if base.F64_gt(ed, float64(-1.073741824e+09)) != 0 {
		r = fH
		goto a
	}
	goto dh
di:
	r5 = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	eg = r5
	goto dj
dd:
	sa = m.G37
	if cV != sa {
		goto dk
	}
	if l4 == h {
		goto i
	}
	ih = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sb = m.G37
	if ih != sb {
		goto dl
	}
	sc = Fn1593(m, l4, h)
	a = m.M
	r = sc
	goto a
dk:
	sf = m.G38
	if cV != sf {
		goto n
	}
	if l4 == h {
		goto i
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h)+4))
	sg = m.G38
	if ii != sg {
		goto dm
	}
	sh = Fn1595(m, l4, h)
	a = m.M
	r = sh
	goto a
dl:
	sd = m.G38
	if ih != sd {
		goto n
	}
	se = Fn1594(m, l4, h)
	a = m.M
	r = se
	goto a
dm:
	si = m.G37
	if ii != si {
		goto n
	}
	sj = Fn1596(m, l4, h)
	a = m.M
	r = sj
	goto a
c1:
	so = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	eh = so
	goto c2
Q:
	J = l1
	K = l2
	L = c
	N = fN
	O = io
	P = 0
	goto c
cT:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto dn
	}
	sx = m.G11
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_GivenExceptionMatches(m, iw, sy)
	a = m.M
	if sz == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	ix = Fn1373(m, fO)
	a = m.M
	if ix == 0 {
		goto aU
	}
	aH = ix
	goto aZ
cU:
	sD = m.Env.PyObject_GetAttr(m, aH, iy)
	a = m.M
	bn = sD
	goto cV
cW:
	iA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iA {
		goto a7
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iB
	if iB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a7:
	fP = 0
	iC = Fn1505(m, l4, bn)
	a = m.M
	if !(fP <= iC) {
		fa = bn
		fb = 1000
		fc = l4
		fd = fP
		goto u
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iD {
		goto a8
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iE
	if iE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a8:
	sE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[185])))
	if iC == 0 {
		goto do
	}
	sF = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[189])))
	sG = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, iF, fQ, sG)
	a = m.M
	if c0 == 0 {
		goto dp
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iG {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = iG + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c0
	eD = c0
dr:
	uy = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	uz = m.G43
	if uy == uz {
		goto ds
	}
	be = 0
	eE = c + 4
	eF = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	uA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gF = Fn1362(m, uA, eE, eF)
	a = m.M
	if be == 0 {
		goto V
	}
	lD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lD {
		goto V
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lE
	if lE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
V:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < lF {
		goto a9
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = lG
	if lG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
a9:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = lH
	if gF != 0 {
		goto dt
	}
	V = lH
	W = 1002
	X = l4
	goto d
h:
	l6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < l6 {
		goto ba
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = l7
	if l7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
ba:
	uQ = m.G5
	if d != uQ {
		goto du
	}
	ds = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	uR = *(*int32)(unsafe.Add(a, uint32(l8)+84))
	if uR < ds {
		goto dv
	}
	uS = *(*int32)(unsafe.Add(a, uint32(l8)+64))
	if uS == 0 {
		goto dw
	}
dv:
	l9 = m.G5
	ma = m.Env.PyDict_New(m)
	a = m.M
	if ma == 0 {
		goto dx
	}
	aS = 0
	fg = ma
	fh = e
	fi = f
	fj = aS
	fk = b
	fl = aS
	fm = aS
	fn = l9
	fo = ds
	fp = aS
	fq = aS
	fr = aS
	fs = aS
	ft = aS
	fu = aS
	goto cR
bb:
	uP = m.G5
	m.Env.X_Py_Dealloc(m, uP)
	a = m.M
	l = l0
	e = l1
	f = l2
	b = c
	d = l5
	goto h
do:
	sK = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[186])))
	sL = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	c1 = m.Env.X_PyDict_GetItem_KnownHash(m, iF, fS, sL)
	a = m.M
	if c1 == 0 {
		goto dy
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iJ {
		aI = c1
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = iJ + 1
	aI = c1
bc:
	sP = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[190])))
	sQ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(sQ)+72))
	if iN == 0 {
		goto dz
	}
	sR = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, aI, iM)
	a = m.M
	bo = sR
dA:
	if bo != 0 {
		goto dB
	}
	fa = aI
	fb = 1007
	fc = l4
	fd = fP
	goto u
dp:
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto bd
	}
	sH = m.G11
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.Env.PyErr_GivenExceptionMatches(m, iH, sI)
	a = m.M
	if sJ != 0 {
		goto dC
	}
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iI
	V = iI
	W = 1002
	X = l4
	goto d
bd:
	fR = Fn1373(m, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fR
	if fR != 0 {
		eD = fR
		goto dr
	}
	V = 0
	W = 1002
	X = l4
	goto d
dC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
be:
	V = 0
	W = 1007
	X = l4
	goto d
dy:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto dD
	}
	sM = m.G11
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = m.Env.PyErr_GivenExceptionMatches(m, iK, sN)
	a = m.M
	if sO == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	iL = Fn1373(m, fS)
	a = m.M
	if iL == 0 {
		goto be
	}
	aI = iL
	goto bc
dz:
	sS = m.Env.PyObject_GetAttr(m, aI, iM)
	a = m.M
	bo = sS
	goto dA
dB:
	iO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iO {
		goto bf
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iP
	if iP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bf:
	iQ = Fn1505(m, l4, bo)
	a = m.M
	if !(0 <= iQ) {
		dG = l4
		bI = bo
		dH = 1007
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iR {
		goto bg
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iS
	if iS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bg:
	if iQ == 0 {
		goto dE
	}
	fT = c + 4
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	fU = sT
dF:
	bp = *(*int32)(unsafe.Add(a, uint32(fU)))
	if bp == 0 {
		goto dG
	}
	sU = m.G5
	if bp != sU {
		goto dH
	}
dG:
	iT = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	if iT != 0 {
		fU = iT
		goto dF
	}
	fV = 0
	a6 = fV
	H = fV
	Q = fV
dI:
	iW = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[185])))
	fX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[189])))
	sX = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	c2 = m.Env.X_PyDict_GetItem_KnownHash(m, sW, fX, sX)
	a = m.M
	if c2 == 0 {
		goto dJ
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iX {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = iX + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c2
	ei = c2
dL:
	s1 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	s2 = m.G43
	if s1 == s2 {
		goto dM
	}
	a7 = 0
	ej = -2147483647
	ek = fT
W:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = Fn1362(m, s3, ek, ej)
	a = m.M
	if a7 == 0 {
		goto X
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < i3 {
		goto X
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = i4
	if i4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
X:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i5 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < i5 {
		goto bh
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = i6
	if i6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bh:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i7
	if a8 == i7 {
		goto Y
	}
	s4 = m.G5
	if a8 == s4 {
		goto dN
	}
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	s5 = m.G9
	c4 = Fn1362(m, s5, c+4, -2147483647)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if el == f3 {
		goto Z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < i8 {
		goto Z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = i9
	if i9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if c4 != 0 {
		goto dO
	}
	bc = a8
	bd = 1015
w:
	ls = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	eC = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = a6
	if eC == 0 {
		goto aa
	}
	lt = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < lt {
		goto aa
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = lu
	if lu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aa:
	if H == 0 {
		goto ab
	}
	lv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lv {
		goto ab
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lw
	if lw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	do = 0
	if Q == do {
		aZ = l4
		a0 = bc
		a1 = bd
		a2 = do
		goto g
	}
	lx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lx {
		aZ = l4
		a0 = bc
		a1 = bd
		a2 = do
		goto g
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ly
	if ly != 0 {
		aZ = l4
		a0 = bc
		a1 = bd
		a2 = do
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aZ = l4
	a0 = bc
	a1 = bd
	a2 = do
	goto g
k:
	aP = 0
	cD = bv
	cE = l1
	cF = l2
	cG = aP
	cH = c
	cI = aP
	cJ = aP
	cK = bw
	cL = aP
	cM = bx
	cN = aP
	cO = aP
	cP = aP
	cQ = aP
	cR = aP
	goto t
bi:
	aZ = l4
	a0 = ao
	a1 = 1018
	a2 = 0
	goto g
dE:
	ka = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[185])))
	gl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[186])))
	tB = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, tA, gl, tB)
	a = m.M
	if db == 0 {
		goto dP
	}
	kb = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kb {
		aK = db
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = kb + 1
	aK = db
bj:
	tF = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[191])))
	tG = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(tG)+72))
	if kf == 0 {
		goto dQ
	}
	tH = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, aK, ke)
	a = m.M
	gm = tH
dR:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gm
	if gm != 0 {
		goto dS
	}
	dG = l4
	bI = aK
	dH = 1024
	goto r
dH:
	iU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iU {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = iU + 1
dT:
	fW = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < iV {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = iV + 1
dU:
	sV = m.Env.PyException_GetTraceback(m, bp)
	a = m.M
	a6 = bp
	H = fW
	Q = sV
	goto dI
l:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jL
	jM = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[185])))
	gc = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[192])))
	tj = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	c6 = m.Env.X_PyDict_GetItem_KnownHash(m, ti, gc, tj)
	a = m.M
	if c6 == jL {
		goto dV
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jN {
		aJ = c6
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = jN + 1
	aJ = c6
bk:
	tn = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	to = m.G43
	if tn == to {
		goto dW
	}
	bs = aJ
	eq = -2147483646
	er = fT
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	tp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = tp
	gf = Fn1362(m, bs, er, eq)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if es == 0 {
		goto ad
	}
	jU = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jU {
		goto ad
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = jV
	if jV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
ad:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gg
	jW = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jW {
		goto bl
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jX
	if jX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bl:
	if gf != 0 {
		goto dX
	}
	aZ = l4
	a0 = ao
	a1 = 1018
	a2 = gg
	goto g
bm:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ao = jJ
	br = jK
	goto l
Y:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bT
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	s8 = m.G11
	en = 1010
	if f6 == bT {
		bc = bT
		bd = en
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	if bq != a9 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+88)) = 0
	eo = f6
dZ:
	jx = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jx {
		goto ae
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jy
	if jy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
ae:
	jz = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	ep = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = a6
	if ep == 0 {
		goto af
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jA {
		goto af
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jB
	if jB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
af:
	if H == 0 {
		goto ag
	}
	jC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jC {
		goto ag
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jD
	if jD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	gb = 0
	jE = 1
	if Q == gb {
		ao = gb
		br = jE
		goto l
	}
	jF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jF {
		ao = gb
		br = jE
		goto l
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jG
	jH = 0
	jI = 1
	if jG != 0 {
		ao = jH
		br = jI
		goto l
	}
	jJ = jH
	jK = jI
	goto bm
dJ:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto d0
	}
	sY = m.G11
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_GivenExceptionMatches(m, iY, sZ)
	a = m.M
	if s0 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	fY = Fn1373(m, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fY
	if fY == 0 {
		goto Y
	}
	ei = fY
	goto dL
dM:
	fZ = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < iZ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = iZ + 1
d1:
	i0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < i0 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = i0 + 1
d2:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fZ
	f1 = 2
	i1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < i1 {
		a7 = c3
		ej = f1
		ek = c
		goto W
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = i2
	if i2 != 0 {
		a7 = c3
		ej = f1
		ek = c
		goto W
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	a7 = c3
	ej = f1
	ek = c
	goto W
dN:
	if H == 0 {
		goto ah
	}
	jj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jj {
		goto ah
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jk
	if jk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	if a6 == 0 {
		goto ai
	}
	jl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jl {
		goto ai
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jm
	if jm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	s6 = m.G5
	f4 = 0
	if Q == f4 {
		ao = s6
		br = f4
		goto l
	}
	jn = *(*int32)(unsafe.Add(a, uint32(Q)))
	s7 = m.G5
	if 1073741823 < jn {
		ao = s7
		br = f4
		goto l
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jo
	jp = m.G5
	f5 = 0
	if jo == f5 {
		jJ = jp
		jK = f5
		goto bm
	}
	ao = jp
	br = f5
	goto l
dO:
	ja = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ja {
		goto bn
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = jb
	if jb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
bn:
	jc = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	em = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = a6
	if em == 0 {
		goto aj
	}
	jd = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jd {
		goto aj
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = je
	if je != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
aj:
	if H == 0 {
		goto ak
	}
	jf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jf {
		goto ak
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jg
	if jg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	c5 = 0
	if Q == c5 {
		bv = c4
		bw = a8
		bx = c5
		goto k
	}
	jh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jh {
		bv = c4
		bw = a8
		bx = c5
		goto k
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ji
	if ji != 0 {
		bv = c4
		bw = a8
		bx = c5
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bv = c4
	bw = a8
	bx = c5
	goto k
dY:
	s9 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(s9)+84))
	if jq&67108864 == 0 {
		goto d3
	}
	ta = Fn1518(m, bq, a9)
	a = m.M
	ga = ta
bo:
	if ga == 0 {
		bc = bT
		bd = en
		goto w
	}
bp:
	jv = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+88)) = jw
	if jv == jw {
		goto ae
	}
	eo = jv
	goto dZ
d3:
	tb = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+84))
	if -1 < tc {
		goto x
	}
	if -1 < jq {
		goto x
	}
	td = *(*int32)(unsafe.Add(a, uint32(bq)+84))
	if td&1073741824 == 0 {
		goto x
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if te&64 == 0 {
		goto x
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)+172))
	if f7 == 0 {
		goto d4
	}
	jr = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	if jr < 1 {
		bc = bT
		bd = en
		goto w
	}
	f8 = f7 + 16
	js = jr
d5:
	tf = *(*int32)(unsafe.Add(a, uint32(f8)))
	if tf == a9 {
		goto bp
	}
	jt = js + -1
	if jt == 0 {
		bc = bT
		bd = en
		goto w
	}
	f8 = f8 + 4
	js = jt
	goto d5
x:
	th = m.Env.PyErr_GivenExceptionMatches(m, bq, a9)
	a = m.M
	ga = th
	goto bo
d4:
	f9 = bq
d6:
	if f9 == 0 {
		goto d7
	}
	ju = *(*int32)(unsafe.Add(a, uint32(f9)+128))
	if ju != a9 {
		f9 = ju
		goto d6
	}
	goto bp
d7:
	tg = m.G14
	ga = base.B2i32(a9 == tg)
	goto bo
dV:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO == 0 {
		goto d8
	}
	tk = m.G11
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	tm = m.Env.PyErr_GivenExceptionMatches(m, jO, tl)
	a = m.M
	if tm == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	jP = Fn1373(m, gc)
	a = m.M
	if jP == 0 {
		goto bi
	}
	aJ = jP
	goto bk
dW:
	gd = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gd
	c7 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < jQ {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = jQ + 1
d9:
	jR = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jR {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = jR + 1
ea:
	ge = 3
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jS {
		bs = c7
		eq = ge
		er = c
		goto ac
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jT
	if jT != 0 {
		bs = c7
		eq = ge
		er = c
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	bs = c7
	eq = ge
	er = c
	goto ac
dX:
	if br != 0 {
		goto al
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jY {
		goto al
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jZ
	if jZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	tq = m.G5
	if gf != tq {
		l = l0
		e = l1
		f = l2
		b = c
		d = gf
		goto h
	}
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[189])))
	c8 = Fn1357(m, ts)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c8
	j0 = 1023
	tt = m.G5
	if c8 == 0 {
		aZ = l4
		a0 = tt
		a1 = j0
		a2 = gg
		goto g
	}
	tu = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	tv = m.G43
	if tu == tv {
		goto eb
	}
	da = 0
	et = -2147483647
	eu = fT
am:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = da
	tw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = Fn1362(m, tw, eu, et)
	a = m.M
	Fn1339(m, da)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j5 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < j5 {
		goto bq
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = j6
	if j6 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bq:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j7
	tx = m.G5
	if ev != 0 {
		goto ec
	}
	aZ = l4
	a0 = tx
	a1 = j0
	a2 = j7
	goto g
eb:
	gh = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < j1 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = j1 + 1
ed:
	j2 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < j2 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = j2 + 1
ee:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gh
	gj = 2
	j3 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < j3 {
		da = c9
		et = gj
		eu = c
		goto am
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = j4
	if j4 != 0 {
		da = c9
		et = gj
		eu = c
		goto am
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	da = c9
	et = gj
	eu = c
	goto am
ec:
	ty = m.G5
	j8 = *(*int32)(unsafe.Add(a, uint32(ty)))
	if 1073741823 < j8 {
		l = l0
		e = l1
		f = l2
		b = c
		d = ev
		goto h
	}
	tz = m.G5
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(tz))) = j9
	if j9 == 0 {
		l5 = ev
		goto bb
	}
	l = l0
	e = l1
	f = l2
	b = c
	d = ev
	goto h
br:
	V = 0
	W = 1024
	X = l4
	goto d
dP:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto ef
	}
	tC = m.G11
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	tE = m.Env.PyErr_GivenExceptionMatches(m, kc, tD)
	a = m.M
	if tE == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	kd = Fn1373(m, gl)
	a = m.M
	if kd == 0 {
		goto br
	}
	aK = kd
	goto bj
dQ:
	tI = m.Env.PyObject_GetAttr(m, aK, ke)
	a = m.M
	gm = tI
	goto dR
dS:
	kg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kg {
		goto bs
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kh
	if kh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bs:
	ki = 0
	ew = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kj = Fn1505(m, l4, ew)
	a = m.M
	if !(ki <= kj) {
		V = ki
		W = 1024
		X = l4
		goto d
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kk {
		goto bt
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = kl
	if kl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bt:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ex
	if kj == ex {
		goto eg
	}
	km = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[185])))
	gn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[192])))
	tK = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	dc = m.Env.X_PyDict_GetItem_KnownHash(m, tJ, gn, tK)
	a = m.M
	if dc == 0 {
		goto eh
	}
	kn = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < kn {
		aL = dc
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = kn + 1
	aL = dc
bu:
	tO = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	tP = m.G43
	if tO == tP {
		goto ei
	}
	dd = aL
	bU = 0
	ku = c + 4
	kv = -2147483646
ej:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	tQ = Fn1362(m, dd, ku, kv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = tQ
	if bU == 0 {
		goto an
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kw {
		goto an
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kx
	if kx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
an:
	ky = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ky {
		goto bv
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = kz
	if kz != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bv:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bt == 0 {
		goto ao
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gr
	tR = m.G5
	if bt == tR {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	tS = m.G9
	de = Fn1362(m, tS, c+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = de
	if de != 0 {
		goto el
	}
	e7 = gr
	e8 = bt
	e9 = 1028
	goto v
ao:
	V = 0
	W = 1026
	X = l4
	goto d
bw:
	e7 = gr
	e8 = lr
	e9 = 1030
	goto v
bx:
	aO = 0
	Y = l1
	Z = l2
	aa = aO
	ab = c
	ac = lq
	ad = aO
	ae = dh
	af = 1032
	ag = aO
	ah = l4
	ai = aO
	aj = aO
	ak = aO
	al = aO
	am = aO
	an = aO
	goto f
ap:
	aN = 0
	cD = k2
	cE = l1
	cF = l2
	cG = aN
	cH = c
	cI = aN
	cJ = aN
	cK = dh
	cL = aN
	cM = k3
	cN = aN
	cO = aN
	cP = aN
	cQ = aN
	cR = aN
	goto t
eg:
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[186])))
	bb = Fn1357(m, ud)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bb
	gy = 1033
	if bb == 0 {
		az = ex
		aA = gy
		goto e
	}
	ue = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[193])))
	uf = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(uf)+72))
	if k7 == 0 {
		goto em
	}
	ug = m.T0[k7].(func(*base.Module, int32, int32) int32)(m, bb, k6)
	a = m.M
	bu = ug
en:
	if bu == 0 {
		az = ex
		aA = gy
		goto e
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k8 {
		goto by
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k9
	if k9 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
by:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gz
	la = Fn1505(m, l4, bu)
	a = m.M
	if gz <= la {
		goto eo
	}
	fa = bu
	fb = gy
	fc = l4
	fd = gz
	goto u
eh:
	ko = m.Env.PyErr_Occurred(m)
	a = m.M
	if ko == 0 {
		goto ep
	}
	tL = m.G11
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_GivenExceptionMatches(m, ko, tM)
	a = m.M
	if tN == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	kp = Fn1373(m, gn)
	a = m.M
	if kp == 0 {
		goto ao
	}
	aL = kp
	goto bu
ei:
	gp = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < kq {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = kq + 1
eq:
	kr = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < kr {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = kr + 1
er:
	ks = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ks {
		goto bz
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kt
	if kt != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bz:
	dd = gp
	bU = gq
	ku = c
	kv = 3
	goto ej
ek:
	kC = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[185])))
	gs = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[189])))
	tU = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	df = m.Env.X_PyDict_GetItem_KnownHash(m, tT, gs, tU)
	a = m.M
	if df == 0 {
		goto es
	}
	kD = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kD {
		aM = df
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = kD + 1
	aM = df
bA:
	t0 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	t1 = m.G43
	if t0 == t1 {
		goto et
	}
	bV = 0
	dg = aM
	kK = c + 4
	kL = -2147483647
eu:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	t2 = Fn1362(m, dg, kK, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t2
	if bV == 0 {
		goto aq
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kM {
		goto aq
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kN
	if kN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aq:
	kO = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < kO {
		goto bB
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = kP
	if kP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bB:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t3 = m.G5
	if dh != 0 {
		goto ev
	}
	e7 = 0
	e8 = t3
	e9 = 1030
	goto v
el:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ey
	kA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < kA {
		bv = de
		bw = bt
		bx = ey
		goto k
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = kB
	if kB != 0 {
		bv = de
		bw = bt
		bx = ey
		goto k
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	bv = de
	bw = bt
	bx = ey
	goto k
es:
	kE = m.Env.PyErr_Occurred(m)
	a = m.M
	if kE == 0 {
		goto ew
	}
	tV = m.G11
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.G5
	tY = m.Env.PyErr_GivenExceptionMatches(m, kE, tW)
	a = m.M
	if tY == 0 {
		lr = tX
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ew:
	tZ = m.G5
	kF = Fn1373(m, gs)
	a = m.M
	if kF == 0 {
		lr = tZ
		goto bw
	}
	aM = kF
	goto bA
et:
	gt = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < kG {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = kG + 1
ex:
	kH = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < kH {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = kH + 1
ey:
	kI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kI {
		goto bC
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kJ
	if kJ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bC:
	bV = gu
	dg = gt
	kK = c
	kL = 2
	goto eu
ev:
	t4 = m.G5
	kQ = *(*int32)(unsafe.Add(a, uint32(t4)))
	if 1073741823 < kQ {
		goto bD
	}
	t5 = m.G5
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(t5))) = kR
	if kR != 0 {
		goto bD
	}
	t6 = m.G5
	m.Env.X_Py_Dealloc(m, t6)
	a = m.M
bD:
	kS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = kS
	kT = m.G5
	if dh == kT {
		l = l0
		e = l1
		f = l2
		b = c
		d = kT
		goto h
	}
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[194])))
	ba = Fn1357(m, t8)
	a = m.M
	if ba == 0 {
		lq = kS
		goto bx
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ua = m.G43
	if t9 == ua {
		goto ez
	}
	kY = -2147483647
	gx = 0
	di = ba
	kZ = c + 4
eA:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(c))) = gx
	ub = Fn1362(m, di, kZ, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ub
	Fn1339(m, gx)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < k0 {
		goto bE
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = k1
	if k1 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bE:
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if k2 != 0 {
		goto eB
	}
	lq = 0
	goto bx
ez:
	gv = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < kU {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = kU + 1
eC:
	kV = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < kV {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = kV + 1
eD:
	kW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kW {
		goto bF
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kX
	if kX != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bF:
	kY = 2
	gx = gw
	di = gv
	kZ = c
	goto eA
eB:
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < k4 {
		goto ap
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = k5
	if k5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	goto ap
e:
	V = az
	W = aA
	X = l4
	goto d
em:
	uh = m.Env.PyObject_GetAttr(m, bb, k6)
	a = m.M
	bu = uh
	goto en
eo:
	lb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lb {
		goto bG
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lc
	if lc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bG:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dj
	if la == dj {
		goto eE
	}
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = gA
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = uj
	uk = m.G25
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	dk = Fn1362(m, ul, c+4, -2147483647)
	a = m.M
	um = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn1339(m, um)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gA
	ez = 1034
	if dk == gA {
		az = dj
		aA = ez
		goto e
	}
	dl = 0
	Fn1403(m, dk, dl, dl)
	a = m.M
	ld = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ld {
		az = dl
		aA = ez
		goto e
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = le
	if le != 0 {
		az = dl
		aA = ez
		goto e
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	V = dl
	W = ez
	X = l4
	goto d
eE:
	un = m.G1
	lf = 1036
	eA = m.Env.PyObject_Repr(m, l4)
	a = m.M
	if eA == 0 {
		az = dj
		aA = lf
		goto e
	}
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[196])))
	up = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	uq = m.G17
	if up == uq {
		bW = eA
		goto eF
	}
	lg = Fn1496(m, eA, uo)
	a = m.M
	if lg == 0 {
		az = dj
		aA = lf
		goto e
	}
	bW = lg
eF:
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[197])))
	lh = m.Env.PyUnicode_Concat(m, us, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = lh
	if lh == 0 {
		dG = l4
		bI = bW
		dH = 1036
		goto r
	}
	li = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < li {
		goto bH
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lj
	if lj != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bH:
	ut = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = uu
	uv = m.G25
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	dm = Fn1362(m, uw, c+4, -2147483647)
	a = m.M
	ux = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn1339(m, ux)
	a = m.M
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = lk
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ll = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < ll {
		goto bI
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = lm
	if lm != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
bI:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ln
	eB = 1036
	if dm == ln {
		az = lk
		aA = eB
		goto e
	}
	dn = 0
	Fn1403(m, dm, dn, dn)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lo {
		az = dn
		aA = eB
		goto e
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lp
	if lp != 0 {
		az = dn
		aA = eB
		goto e
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	V = dn
	W = eB
	X = l4
	goto d
ds:
	gC = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lz {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = lz + 1
eG:
	lA = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < lA {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = lA + 1
eH:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gC
	gE = 2
	lB = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < lB {
		be = dp
		eE = c
		eF = gE
		goto U
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = lC
	if lC != 0 {
		be = dp
		eE = c
		eF = gE
		goto U
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
	be = dp
	eE = c
	eF = gE
	goto U
dt:
	uB = m.G5
	if gF != uB {
		l = l0
		e = l1
		f = l2
		b = c
		d = gF
		goto h
	}
	lI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = lI
	lJ = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[185])))
	gH = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[192])))
	uD = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	dq = m.Env.X_PyDict_GetItem_KnownHash(m, uC, gH, uD)
	a = m.M
	if dq == lI {
		goto eI
	}
	lK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lK {
		aQ = dq
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = lK + 1
	aQ = dq
bJ:
	uJ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	uK = m.G43
	if uJ == uK {
		goto eJ
	}
	lR = c + 4
	dr = aQ
	lS = -2147483646
eK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	uL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = uL
	eG = Fn1362(m, dr, lR, lS)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eH == 0 {
		goto ar
	}
	lT = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < lT {
		goto ar
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = lU
	if lU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ar:
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lW {
		goto bK
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lX
	if lX != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bK:
	uM = m.G5
	if eG != 0 {
		goto eL
	}
	aR = 0
	Y = l1
	Z = l2
	aa = aR
	ab = c
	ac = lV
	ad = aR
	ae = uM
	af = 1006
	ag = aR
	ah = l4
	ai = aR
	aj = aR
	ak = aR
	al = aR
	am = aR
	an = aR
	goto f
eI:
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL == 0 {
		goto eM
	}
	uE = m.G11
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	uG = m.G5
	uH = m.Env.PyErr_GivenExceptionMatches(m, lL, uF)
	a = m.M
	if uH == 0 {
		qO = uG
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eM:
	uI = m.G5
	lM = Fn1373(m, gH)
	a = m.M
	if lM == 0 {
		qO = uI
		goto aW
	}
	aQ = lM
	goto bJ
eJ:
	gI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < lN {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = lN + 1
eN:
	lO = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < lO {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = lO + 1
eO:
	lP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lP {
		goto bL
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lQ
	if lQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bL:
	lR = c
	dr = gJ
	lS = 3
	goto eK
eL:
	uN = m.G5
	lY = *(*int32)(unsafe.Add(a, uint32(uN)))
	if 1073741823 < lY {
		l = l0
		e = l1
		f = l2
		b = c
		d = eG
		goto h
	}
	uO = m.G5
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(uO))) = lZ
	if lZ != 0 {
		l = l0
		e = l1
		f = l2
		b = c
		d = eG
		goto h
	}
	l5 = eG
	goto bb
bM:
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[198])))
	qi = Fn1598(m, b+24, xT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = qi
	dD = 1041
	xU = m.G5
	if qi == 0 {
		J = e
		K = f
		L = b
		N = xU
		O = dD
		P = ds
		goto c
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	qj = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < qj {
		goto bN
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = qk
	if qk != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bN:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ho
	*(*int32)(unsafe.Add(a, uint32(b))) = ho
	xV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = xV
	xW = m.G10
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	dE = Fn1362(m, xX, b+4, -2147483647)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ql = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < ql {
		goto bO
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = qm
	if qm != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	xY = m.G5
	if dE != 0 {
		goto eP
	}
	qn = 0
	cf = e
	cg = f
	ch = ho
	ci = b
	cj = xY
	ck = dD
	cl = qn
	cm = qn
	goto m
du:
	uZ = m.G31
	if d == uZ {
		goto eQ
	}
	u0 = m.G30
	if d != u0 {
		goto eR
	}
eQ:
	u1 = m.G31
	mf = base.B2i32(d == u1)
eS:
	if mf != 0 {
		goto eT
	}
	mg = 0
	mh = m.Env.PyDict_New(m)
	a = m.M
	if mh != 0 {
		mp = mh
		mq = mg
		goto bP
	}
	J = e
	K = f
	L = b
	N = d
	O = 1044
	P = mg
	goto c
dw:
	uT = m.G1
	eI = m.Env.PyObject_Repr(m, l)
	a = m.M
	if eI != 0 {
		goto eU
	}
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mb
	uU = m.G5
	J = e
	K = f
	L = b
	N = uU
	O = 1041
	P = mb
	goto c
dx:
	J = e
	K = f
	L = b
	N = l9
	O = 1040
	P = ds
	goto c
eU:
	uV = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[196])))
	uW = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	uX = m.G17
	if uW == uX {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = eI
		goto bM
	}
	mc = Fn1496(m, eI, uV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mc
	uY = m.G5
	if mc != 0 {
		goto bM
	}
	J = e
	K = f
	L = b
	N = uY
	O = 1041
	P = ds
	goto c
eR:
	md = 0
	me = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if md <= me {
		mf = me
		goto eS
	}
	J = e
	K = f
	L = b
	N = d
	O = 1043
	P = md
	goto c
eV:
	u4 = m.G5
	if e == u4 {
		goto bQ
	}
	u5 = m.G5
	if f == u5 {
		goto bQ
	}
	by = 0
	T = e
	bD = f
	ar = by
	as = by
	at = by
	au = 0
	av = by
	aw = by
	ax = by
	ay = by
bR:
	oQ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[199])))
	w3 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[200])))
	w4 = m.Env.PyObject_GetOptionalAttr(m, l, w3, b)
	a = m.M
	if w4 != 0 {
		goto eW
	}
	oR = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < oR {
		n = eZ
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = oR + 1
	n = eZ
bS:
	g5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g5 {
		oU = g5
		goto eX
	}
	oT = g5 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = oT
	oU = oT
eX:
	w5 = m.G31
	if n == w5 {
		goto bT
	}
	w6 = m.G30
	if n == w6 {
		goto bT
	}
	w7 = m.G5
	if n != w7 {
		goto eY
	}
bT:
	w8 = m.G31
	g6 = oU
	oX = base.B2i32(n != w8)
eZ:
	if 1073741823 < g6 {
		goto bU
	}
	oY = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oY
	if oY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bU:
	if oX != 0 {
		cb = bD
		goto bV
	}
	xa = m.G5
	if bD != xa {
		bE = bD
		goto bW
	}
	xb = m.G5
	oZ = m.Env.PyDict_New(m)
	a = m.M
	if oZ != 0 {
		goto e0
	}
	u = T
	v = xb
	w = ar
	t = b
	x = as
	y = d
	z = 1111
	A = at
	B = n
	C = au
	D = av
	E = aw
	F = ax
	G = ay
	goto b
e1:
	J = e
	K = f
	L = b
	N = d
	O = 1047
	P = dt
	goto c
bP:
	aT = 0
	cD = mp
	cE = e
	cF = f
	cG = aT
	cH = b
	cI = aT
	cJ = aT
	cK = d
	cL = mq
	cM = aT
	cN = aT
	cO = aT
	cP = aT
	cQ = aT
	cR = aT
	goto t
eT:
	if hN == 0 {
		goto e2
	}
	u2 = m.G31
	mk = base.B2i32(l3 == u2)
e3:
	if mk != 0 {
		goto eV
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	u3 = m.G9
	ml = Fn1362(m, u3, b+4, -2147483647)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eJ == dt {
		goto as
	}
	mm = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < mm {
		goto as
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = mn
	if mn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
as:
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mo
	if ml == mo {
		goto e1
	}
	mp = ml
	mq = dt
	goto bP
e2:
	mi = 0
	mj = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if mi <= mj {
		mk = mj
		goto e3
	}
	J = e
	K = f
	L = b
	N = d
	O = 1046
	P = mi
	goto c
bX:
	Y = e
	Z = f
	aa = o
	ab = b
	ac = qf
	ad = g
	ae = d
	af = qg
	ag = j
	ah = qh
	ai = 0
	aj = I
	ak = i
	al = R
	am = p
	an = q
	goto f
bQ:
	u6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+84))
	if -1 < u7 {
		goto e4
	}
	u8 = m.G5
	mr = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < mr {
		goto e5
	}
	u9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(u9))) = mr + 1
e5:
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[201])))
	vc = m.Env.PyObject_GetOptionalAttr(m, l, vb, b)
	a = m.M
	if vc != 0 {
		goto e6
	}
	vd = m.G5
	ms = *(*int32)(unsafe.Add(a, uint32(vd)))
	if 1073741823 < ms {
		goto e7
	}
	ve = m.G5
	*(*int32)(unsafe.Add(a, uint32(ve))) = ms + 1
e7:
	vf = m.G5
	mw = 0
	aB = vf
e8:
	vk = m.G5
	gL = 0
	if mw == gL {
		bZ = vk
		b0 = gL
		goto at
	}
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[202])))
	vn = m.G5
	bg = Fn1357(m, vm)
	a = m.M
	if bg != 0 {
		goto e9
	}
	cf = e
	cg = f
	ch = aB
	ci = b
	cj = d
	ck = 1055
	cl = vn
	cm = 0
	goto m
o:
	wV = m.G5
	if e != wV {
		dv = e
		goto au
	}
	oK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < oK {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = oK + 1
fa:
	wW = m.G5
	oL = *(*int32)(unsafe.Add(a, uint32(wW)))
	if 1073741823 < oL {
		dv = aq
		goto au
	}
	wX = m.G5
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(wX))) = oM
	if oM != 0 {
		dv = aq
		goto au
	}
	wY = m.G5
	m.Env.X_Py_Dealloc(m, wY)
	a = m.M
	dv = aq
au:
	wZ = m.G5
	if f != wZ {
		T = dv
		bD = f
		ar = b5
		as = b6
		at = aq
		au = b7
		av = b8
		aw = b9
		ax = aV
		ay = ca
		goto bR
	}
	oN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oN {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = oN + 1
fb:
	w0 = m.G5
	oO = *(*int32)(unsafe.Add(a, uint32(w0)))
	if 1073741823 < oO {
		goto bY
	}
	w1 = m.G5
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(w1))) = oP
	if oP != 0 {
		goto bY
	}
	w2 = m.G5
	m.Env.X_Py_Dealloc(m, w2)
	a = m.M
bY:
	T = dv
	bD = aV
	ar = b5
	as = b6
	at = aq
	au = b7
	av = b8
	aw = b9
	ax = aV
	ay = ca
	goto bR
av:
	no = m.G5
	if l != no {
		goto fc
	}
	gV = 0
	b5 = o
	b6 = no
	aq = j
	b7 = gV
	b8 = gV
	b9 = gV
	aV = p
	ca = q
	goto o
bZ:
	*(*int32)(unsafe.Add(a, uint32(l))) = nj + 1
	o = nk
	j = nl
	p = nm
	q = nn
	goto av
fd:
	ni = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= ni {
		o = aB
		j = bZ
		p = gT
		q = b0
		goto av
	}
	nj = ni
	nk = aB
	nl = bZ
	nm = gT
	nn = b0
	goto bZ
b0:
	qr = e
	qs = f
	qt = aB
	qu = b
	qv = ne
	qw = d
	qx = nf
	qy = ng
	qz = 0
	qA = nh
	goto aY
at:
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = m7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = m7
	v0 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[203])))
	m8 = b + 4
	gS = Fn1362(m, v1, m8, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gS
	m9 = 1058
	if gS != 0 {
		goto fe
	}
	na = 0
	hz = e
	hA = f
	hB = aB
	hC = b
	hD = na
	hE = d
	hF = m9
	hG = bZ
	hH = gL
	hI = na
	hJ = b0
	goto O
b1:
	vU = m.G5
	if m2 == 0 {
		bZ = vU
		b0 = ap
		goto at
	}
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[204])))
	m3 = m.G5
	m4 = Fn1508(m, ap, vW, m3)
	a = m.M
	if m4 != 0 {
		goto ff
	}
	hq = e
	hr = f
	hs = aB
	ht = b
	hu = d
	hv = 1057
	hw = m3
	hx = eM
	hy = ap
	goto P
e4:
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[205])))
	bh = Fn1357(m, vF)
	a = m.M
	if bh == 0 {
		goto b2
	}
	vG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[206])))
	vH = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(vH)+72))
	if mI == 0 {
		goto fg
	}
	vI = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, bh, mH)
	a = m.M
	gO = vI
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gO
	if gO != 0 {
		goto fi
	}
	qP = e
	qQ = f
	qR = b
	qS = 0
	qT = d
	qU = 1060
	qV = bh
	goto aV
e9:
	vo = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[207])))
	vp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	my = *(*int32)(unsafe.Add(a, uint32(vp)+72))
	if my == 0 {
		goto fj
	}
	vq = m.T0[my].(func(*base.Module, int32, int32) int32)(m, bg, mx)
	a = m.M
	gM = vq
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gM
	vs = m.G5
	if gM != 0 {
		goto fl
	}
	bz = 0
	dX = e
	dY = f
	dZ = aB
	d0 = b
	d1 = bg
	d2 = bz
	d3 = d
	d4 = 1055
	d5 = vs
	d6 = bz
	d7 = bz
	d8 = bz
	d9 = bz
	ea = bz
	eb = bz
	goto aR
fm:
	cf = e
	cg = f
	ch = bf
	ci = b
	cj = d
	ck = 1054
	cl = vj
	cm = mu
	goto m
e6:
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	vg = m.G5
	if bf == 0 {
		J = e
		K = f
		L = b
		N = d
		O = 1053
		P = vg
		goto c
	}
	mt = m.G31
	gK = base.B2i32(bf == mt)
	if bf == mt {
		eK = gK
		goto aw
	}
	vh = m.G30
	if bf == vh {
		eK = gK
		goto aw
	}
	vi = m.G5
	if bf == vi {
		eK = gK
		goto aw
	}
	mu = 0
	mv = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	vj = m.G5
	if mv < mu {
		goto fm
	}
	eK = mv
aw:
	mw = eK
	aB = bf
	goto e8
fj:
	vr = m.Env.PyObject_GetAttr(m, bg, mx)
	a = m.M
	gM = vr
	goto fk
fl:
	mz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mz {
		goto b3
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mA
	if mA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b3:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eL
	mB = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < mB {
		mC = eL
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = mB + 1
	vt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mC = vt
fn:
	vu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = vu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = mC
	eM = 0
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[208])))
	ap = m.Env.PyObject_VectorcallMethod(m, vw, b, int32(-2147483645), eM)
	a = m.M
	vx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1339(m, vx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eM
	gN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mD = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < mD {
		goto b4
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = mE
	if mE != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	vy = m.G5
	if ap == 0 {
		hq = e
		hr = f
		hs = aB
		ht = b
		hu = d
		hv = 1055
		hw = vy
		hx = eM
		hy = 0
		goto P
	}
	vz = m.G31
	if ap == vz {
		goto b5
	}
	vA = m.G30
	if ap == vA {
		goto b5
	}
	vB = m.G5
	if ap != vB {
		goto fo
	}
b5:
	vC = m.G31
	m2 = base.B2i32(ap == vC)
	goto b1
fo:
	mF = 0
	mG = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	vD = m.G5
	if mF <= mG {
		m2 = mG
		goto b1
	}
	ne = mF
	nf = 1056
	ng = vD
	nh = ap
	goto b0
b2:
	J = e
	K = f
	L = b
	N = d
	O = 1060
	P = 0
	goto c
fg:
	vJ = m.Env.PyObject_GetAttr(m, bh, mH)
	a = m.M
	gO = vJ
	goto fh
fi:
	mJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mJ {
		goto b6
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mK
	if mK != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
b6:
	vK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mL = m.Env.PyObject_IsInstance(m, l, vK)
	a = m.M
	if mL == -1 {
		goto b2
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mM = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < mM {
		goto b7
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = mN
	if mN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
b7:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eN
	if mL == eN {
		goto fp
	}
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[204])))
	gQ = Fn1511(m, l, vM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gQ
	if gQ != 0 {
		goto fq
	}
	mO = 0
	cf = e
	cg = f
	ch = eN
	ci = b
	cj = d
	ck = 1062
	cl = mO
	cm = mO
	goto m
ax:
	eS = 0
	b5 = mP
	b6 = eR
	aq = gQ
	b7 = eS
	b8 = eS
	b9 = eS
	aV = eR
	ca = eS
	goto o
fp:
	vN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+64))
	if vO == 0 {
		goto fr
	}
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[209])))
	vR = m.G5
	eP = Fn1508(m, l, vQ, vR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eP
	if eP != 0 {
		goto fs
	}
	mT = 0
	cf = e
	cg = f
	ch = eN
	ci = b
	cj = d
	ck = 1069
	cl = mT
	cm = mT
	goto m
fq:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mP
	mQ = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < eO {
		eR = mQ
		goto ax
	}
	mR = m.G5
	*(*int32)(unsafe.Add(a, uint32(mR))) = eO + 1
	if eO == 1073741823 {
		eR = mR
		goto ax
	}
	mS = m.G5
	*(*int32)(unsafe.Add(a, uint32(mS))) = eO + 2
	eR = mS
	goto ax
fr:
	mY = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < bX {
		bY = mY
		goto ay
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(mZ))) = bX + 1
	if bX == 1073741823 {
		bY = mZ
		goto ay
	}
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m0))) = bX + 2
	if 1073741821 < bX {
		bY = m0
		goto ay
	}
	m1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m1))) = bX + 3
	bY = m1
ay:
	eQ = 0
	b5 = 0
	b6 = bY
	aq = bY
	b7 = eQ
	b8 = eQ
	b9 = eQ
	aV = bY
	ca = eQ
	goto o
fs:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gR
	vS = m.G5
	mU = *(*int32)(unsafe.Add(a, uint32(vS)))
	if 1073741823 < mU {
		goto ft
	}
	vT = m.G5
	*(*int32)(unsafe.Add(a, uint32(vT))) = mU + 1
ft:
	mV = *(*int32)(unsafe.Add(a, uint32(l)))
	mW = m.G5
	mX = 0
	if mV < 1073741824 {
		nj = mV
		nk = mX
		nl = eP
		nm = mW
		nn = gR
		goto bZ
	}
	o = mX
	j = eP
	p = mW
	q = gR
	goto av
ff:
	vX = m.G5
	m5 = *(*int32)(unsafe.Add(a, uint32(vX)))
	if 1073741823 < m5 {
		goto b8
	}
	vY = m.G5
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(vY))) = m6
	if m6 != 0 {
		goto b8
	}
	vZ = m.G5
	m.Env.X_Py_Dealloc(m, vZ)
	a = m.M
b8:
	bZ = m4
	b0 = ap
	goto at
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gS
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = v2
	v3 = m.G9
	gT = Fn1362(m, v3, m8, -2147483647)
	a = m.M
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1339(m, v4)
	a = m.M
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nb
	gU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nc = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < nc {
		goto b9
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = nd
	if nd != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if gT != 0 {
		goto fd
	}
	ne = nb
	nf = m9
	ng = bZ
	nh = b0
	goto b0
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = np
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[210])))
	nq = Fn1362(m, v6, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nq
	nr = 1080
	if nq == 0 {
		hz = e
		hA = f
		hB = o
		hC = b
		hD = l
		hE = d
		hF = nr
		hG = j
		hH = np
		hI = p
		hJ = q
		goto O
	}
	ns = 0
	i = m.Env.PySet_New(m, ns)
	a = m.M
	if i == 0 {
		qB = e
		qC = f
		qD = o
		qE = b
		qF = l
		qG = d
		qH = nr
		qI = j
		qJ = 0
		qK = ns
		qL = p
		qM = q
		goto aX
	}
	nt = 0
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v8 = m.Env.PySet_Add(m, i, v7)
	a = m.M
	if !(nt <= v8) {
		eT = 0
		Y = e
		Z = f
		aa = o
		ab = b
		ac = nt
		ad = l
		ae = d
		af = 1080
		ag = j
		ah = i
		ai = eT
		aj = eT
		ak = eT
		al = eT
		am = p
		an = q
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nu = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < nu {
		goto ca
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = nv
	if nv != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
ca:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gX
	eU = b + 4
	g = l
	I = gX
	s = gX
p:
	bi = 0
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[211])))
	wb = m.Env.PyObject_HasAttrWithError(m, g, wa)
	a = m.M
	switch wb + 1 {
	case 0:
		u = e
		v = f
		w = o
		t = b
		x = g
		y = d
		z = 1082
		A = j
		B = bi
		C = I
		D = i
		E = s
		F = p
		G = q
		goto b
	case 1:
		goto fu
	default:
	}
	wc = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[211])))
	wd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(wd)+72))
	if nx == 0 {
		goto fv
	}
	we = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, g, nw)
	a = m.M
	R = we
fw:
	if R != 0 {
		goto fx
	}
	u = e
	v = f
	w = o
	t = b
	x = g
	y = d
	z = 1083
	A = j
	B = bi
	C = I
	D = i
	E = s
	F = p
	G = q
	goto b
az:
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[209])))
	wQ = m.Env.PyObject_HasAttrWithError(m, g, wP)
	a = m.M
	switch wQ + 1 {
	case 0:
		u = e
		v = f
		w = o
		t = b
		x = g
		y = d
		z = 1098
		A = j
		B = bi
		C = b3
		D = i
		E = b4
		F = p
		G = q
		goto b
	case 1:
		b5 = o
		b6 = g
		aq = j
		b7 = b3
		b8 = i
		b9 = b4
		aV = p
		ca = q
		goto o
	default:
	}
	wR = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[209])))
	wS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if oH == 0 {
		goto fy
	}
	wT = m.T0[oH].(func(*base.Module, int32, int32) int32)(m, g, oG)
	a = m.M
	g4 = wT
fz:
	if g4 != 0 {
		goto fA
	}
	u = e
	v = f
	w = o
	t = b
	x = g
	y = d
	z = 1099
	A = j
	B = bi
	C = b3
	D = i
	E = b4
	F = p
	G = q
	goto b
cb:
	b3 = k
	b4 = s
	goto az
cc:
	Y = e
	Z = f
	aa = o
	ab = b
	ac = oD
	ad = g
	ae = d
	af = oE
	ag = j
	ah = oF
	ai = 0
	aj = k
	ak = i
	al = S
	am = p
	an = q
	goto f
cd:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	g = g3
	I = oC
	s = g3
	goto p
fu:
	nQ = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[185])))
	g0 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[202])))
	wm = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	du = m.Env.X_PyDict_GetItem_KnownHash(m, wl, g0, wm)
	a = m.M
	if du == 0 {
		goto fB
	}
	nR = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nR {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = nR + 1
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	eX = du
fD:
	wq = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[207])))
	wr = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if nW == 0 {
		goto fE
	}
	ws = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, eX, nV)
	a = m.M
	aU = ws
fF:
	nX = 1089
	if aU == 0 {
		u = e
		v = f
		w = o
		t = b
		x = g
		y = d
		z = nX
		A = j
		B = bi
		C = I
		D = i
		E = s
		F = p
		G = q
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nY = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < nY {
		goto ce
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = nZ
	if nZ != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	n0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < n0 {
		n1 = aU
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = n0 + 1
	wu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n1 = wu
fG:
	*(*int32)(unsafe.Add(a, uint32(b))) = n1
	n2 = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[208])))
	n3 = 0
	k = m.Env.PyObject_VectorcallMethod(m, ww, b, int32(-2147483646), n3)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eY == n3 {
		goto aA
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < n4 {
		goto aA
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = n5
	if n5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < n6 {
		goto cf
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = n7
	if n7 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cf:
	if k == 0 {
		u = e
		v = f
		w = o
		t = b
		x = g
		y = d
		z = nX
		A = j
		B = bi
		C = I
		D = i
		E = s
		F = p
		G = q
		goto b
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n8 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n8 + 1
fH:
	if I == 0 {
		goto aB
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < n9 {
		goto aB
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = oa
	if oa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	wx = m.G31
	if k == wx {
		goto cg
	}
	wy = m.G30
	if k == wy {
		goto cg
	}
	wz = m.G5
	if k != wz {
		goto fI
	}
cg:
	wA = m.G31
	od = base.B2i32(k == wA)
fJ:
	oe = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oe {
		goto ch
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = of
	if of != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ch:
	if od == 0 {
		goto cb
	}
	wB = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[213])))
	wC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(wC)+72))
	if oh == 0 {
		goto fK
	}
	wD = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, k, og)
	a = m.M
	bB = wD
fL:
	if bB != 0 {
		goto fM
	}
	u = e
	v = f
	w = o
	t = b
	x = g
	y = d
	z = 1090
	A = j
	B = bi
	C = k
	D = i
	E = s
	F = p
	G = q
	goto b
fv:
	wf = m.Env.PyObject_GetAttr(m, g, nw)
	a = m.M
	R = wf
	goto fw
fx:
	if s == 0 {
		goto aC
	}
	ny = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ny {
		goto aC
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nz
	if nz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[210])))
	bA = Fn1362(m, wh, eU, -2147483647)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eV == gY {
		goto aD
	}
	nA = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < nA {
		goto aD
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = nB
	if nB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if bA == 0 {
		u = e
		v = f
		w = o
		t = b
		x = g
		y = d
		z = 1084
		A = j
		B = 0
		C = I
		D = i
		E = R
		F = p
		G = q
		goto b
	}
	nC = m.Env.PySet_Contains(m, i, bA)
	a = m.M
	if -1 < nC {
		nF = nC
		goto ci
	}
	nD = 0
	nE = Fn1597(m, i, bA)
	a = m.M
	if nD <= nE {
		nF = nE
		goto ci
	}
	qf = nD
	qg = 1084
	qh = bA
	goto bX
ci:
	nG = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < nG {
		goto cj
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = nH
	if nH != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cj:
	if nF == 1 {
		b3 = I
		b4 = R
		goto az
	}
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = gZ
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[210])))
	b1 = Fn1362(m, wj, eU, -2147483647)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eW == gZ {
		goto aE
	}
	nI = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < nI {
		goto aE
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = nJ
	if nJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
aE:
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nK
	if b1 == 0 {
		u = e
		v = f
		w = o
		t = b
		x = g
		y = d
		z = 1086
		A = j
		B = nK
		C = I
		D = i
		E = R
		F = p
		G = q
		goto b
	}
	wk = m.Env.PySet_Add(m, i, b1)
	a = m.M
	if wk == -1 {
		qf = 0
		qg = 1086
		qh = b1
		goto bX
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < nL {
		goto ck
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = nM
	if nM != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ck:
	nN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nN {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = nN + 1
fN:
	nO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nO {
		g = R
		s = R
		goto p
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nP
	if nP != 0 {
		g = R
		s = R
		goto p
	}
	g3 = R
	oC = I
	goto cd
fB:
	nS = m.Env.PyErr_Occurred(m)
	a = m.M
	if nS == 0 {
		goto cl
	}
	wn = m.G11
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	wp = m.Env.PyErr_GivenExceptionMatches(m, nS, wo)
	a = m.M
	if wp != 0 {
		goto fO
	}
	nT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nT
	nU = nT
fP:
	u = e
	v = f
	w = o
	t = b
	x = g
	y = d
	z = 1089
	A = j
	B = nU
	C = I
	D = i
	E = s
	F = p
	G = q
	goto b
cl:
	g1 = Fn1373(m, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	if g1 != 0 {
		eX = g1
		goto fD
	}
	nU = bi
	goto fP
fO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cl
fE:
	wt = m.Env.PyObject_GetAttr(m, eX, nV)
	a = m.M
	aU = wt
	goto fF
fI:
	ob = 0
	oc = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if ob <= oc {
		od = oc
		goto fJ
	}
	cn = e
	co = f
	cp = o
	cq = b
	cr = ob
	cs = g
	ct = d
	cu = 1089
	cv = j
	cw = k
	cx = 0
	cy = k
	cz = i
	cA = s
	cB = p
	cC = q
	goto s
fK:
	wE = m.Env.PyObject_GetAttr(m, k, og)
	a = m.M
	bB = wE
	goto fL
fM:
	oi = m.Env.PyObject_IsInstance(m, g, bB)
	a = m.M
	if oi == -1 {
		oj = 0
		Y = e
		Z = f
		aa = o
		ab = b
		ac = oj
		ad = g
		ae = d
		af = 1090
		ag = j
		ah = bB
		ai = oj
		aj = k
		ak = i
		al = s
		am = p
		an = q
		goto f
	}
	ok = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ok {
		goto cm
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ol
	if ol != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cm:
	if oi == 0 {
		goto cb
	}
	wF = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[214])))
	wG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	on = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if on == 0 {
		goto fQ
	}
	wH = m.T0[on].(func(*base.Module, int32, int32) int32)(m, g, om)
	a = m.M
	S = wH
fR:
	if S != 0 {
		goto fS
	}
	u = e
	v = f
	w = o
	t = b
	x = g
	y = d
	z = 1091
	A = j
	B = 0
	C = k
	D = i
	E = s
	F = p
	G = q
	goto b
fQ:
	wI = m.Env.PyObject_GetAttr(m, g, om)
	a = m.M
	S = wI
	goto fR
fS:
	if s == 0 {
		goto aF
	}
	oo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < oo {
		goto aF
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = op
	if op != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[210])))
	bC = Fn1362(m, wK, eU, -2147483647)
	a = m.M
	if bC == 0 {
		u = e
		v = f
		w = o
		t = b
		x = g
		y = d
		z = 1092
		A = j
		B = 0
		C = k
		D = i
		E = S
		F = p
		G = q
		goto b
	}
	oq = m.Env.PySet_Contains(m, i, bC)
	a = m.M
	if -1 < oq {
		ot = oq
		goto cn
	}
	or = 0
	os = Fn1597(m, i, bC)
	a = m.M
	if or <= os {
		ot = os
		goto cn
	}
	oD = or
	oE = 1092
	oF = bC
	goto cc
cn:
	ou = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ou {
		goto co
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ov
	if ov != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
co:
	if ot == 1 {
		b3 = k
		b4 = S
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	ow = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ow
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[210])))
	b2 = Fn1362(m, wM, eU, -2147483647)
	a = m.M
	if b2 == 0 {
		u = e
		v = f
		w = o
		t = b
		x = g
		y = d
		z = 1094
		A = j
		B = ow
		C = k
		D = i
		E = S
		F = p
		G = q
		goto b
	}
	wN = m.Env.PySet_Add(m, i, b2)
	a = m.M
	if wN == -1 {
		oD = 0
		oE = 1094
		oF = b2
		goto cc
	}
	ox = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ox {
		goto cp
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = oy
	if oy != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cp:
	oz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < oz {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = oz + 1
fT:
	oA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oA {
		g = S
		I = k
		s = S
		goto p
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = oB
	if oB != 0 {
		g = S
		I = k
		s = S
		goto p
	}
	g3 = S
	oC = k
	goto cd
fy:
	wU = m.Env.PyObject_GetAttr(m, g, oG)
	a = m.M
	g4 = wU
	goto fz
fA:
	oI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < oI {
		goto cq
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = oJ
	if oJ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cq:
	b5 = o
	b6 = g
	aq = g4
	b7 = b3
	b8 = i
	b9 = b4
	aV = p
	ca = q
	goto o
eW:
	oS = *(*int32)(unsafe.Add(a, uint32(b)))
	if oS != 0 {
		n = oS
		goto bS
	}
	u = T
	v = bD
	w = ar
	t = b
	x = as
	y = d
	z = 1109
	A = at
	B = 0
	C = au
	D = av
	E = aw
	F = ax
	G = ay
	goto b
eY:
	oV = 0
	oW = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if !(oV <= oW) {
		cn = T
		co = bD
		cp = ar
		cq = b
		cr = oV
		cs = as
		ct = d
		cu = 1109
		cv = at
		cw = n
		cx = n
		cy = au
		cz = av
		cA = aw
		cB = ax
		cC = ay
		goto s
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(n)))
	g6 = w9
	oX = base.B2i32(oW == 0)
	goto eZ
q:
	Fn1339(m, dB)
	a = m.M
	cn = T
	co = bE
	cp = ar
	cq = b
	cr = dC
	cs = as
	ct = d
	cu = 1112
	cv = at
	cw = bj
	cx = n
	cy = au
	cz = av
	cA = aw
	cB = ax
	cC = ay
	goto s
cr:
	dB = g7
	dC = 0
	goto q
bV:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl != 0 {
		goto fU
	}
	u = T
	v = cb
	w = ar
	t = b
	x = as
	y = d
	z = 1114
	A = at
	B = n
	C = au
	D = av
	E = aw
	F = ax
	G = ay
	goto b
bW:
	g7 = 0
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == g7 {
		goto cr
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	xf = m.G20
	if o2 == xf {
		goto fV
	}
	xg = m.G21
	if o2 != xg {
		goto fW
	}
fV:
	o3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o3 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o3 + 1
fX:
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o4
	U = n
	g8 = o4
fY:
	aC = 0
fZ:
	if g8 != 0 {
		goto f0
	}
	xi = *(*int32)(unsafe.Add(a, uint32(U)+4))
	xj = m.G20
	o6 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if xi != xj {
		goto f1
	}
	if o6 <= e1 {
		goto y
	}
	xk = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(xk+e1<<2)))
	o7 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if o7 < 1073741824 {
		o9 = o7
		hb = g9
		goto cs
	}
	e2 = g9
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e2
	xl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = xl + 1
	bk = e2
f2:
	if aC == 0 {
		goto aG
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < pk {
		goto aG
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = pl
	if pl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aG:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = pm
	xp = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[215])))
	xq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	po = *(*int32)(unsafe.Add(a, uint32(xq)+72))
	if po == pm {
		goto f3
	}
	xr = m.T0[po].(func(*base.Module, int32, int32) int32)(m, bk, pn)
	a = m.M
	e3 = xr
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e3
	if e3 != 0 {
		goto f5
	}
	dB = bk
	dC = U
	goto q
e0:
	xc = m.G5
	o0 = *(*int32)(unsafe.Add(a, uint32(xc)))
	if 1073741823 < o0 {
		goto cu
	}
	xd = m.G5
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(xd))) = o1
	if o1 != 0 {
		goto cu
	}
	xe = m.G5
	m.Env.X_Py_Dealloc(m, xe)
	a = m.M
cu:
	bE = oZ
	goto bW
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	e0 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if e0 == 0 {
		goto cr
	}
	xh = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(xh)+112))
	if o5 == 0 {
		dB = g7
		dC = e0
		goto q
	}
	U = e0
	g8 = o5
	goto fY
y:
	pb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < pb {
		goto cv
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = pc
	if pc != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cv:
	if aC == 0 {
		goto aH
	}
	pd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < pd {
		goto aH
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = pe
	if pe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	pf = m.Env.PyNumber_Or(m, bj, bE)
	a = m.M
	if pf != 0 {
		goto f6
	}
	Y = T
	Z = bE
	aa = ar
	ab = b
	ac = 0
	ad = as
	ae = d
	af = 1112
	ag = at
	ah = bj
	ai = n
	aj = au
	ak = av
	al = aw
	am = ax
	an = ay
	goto f
f0:
	hc = m.T0[g8].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hc
	if hc != 0 {
		bk = hc
		goto f2
	}
	pa = m.Env.PyErr_Occurred(m)
	a = m.M
	if pa == 0 {
		goto y
	}
	xm = m.G22
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = Fn1392(m, pa, xn)
	a = m.M
	if xo == 0 {
		dB = aC
		dC = U
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
cs:
	*(*int32)(unsafe.Add(a, uint32(hb))) = o9 + 1
	e2 = hb
	goto ct
f1:
	if o6 <= e1 {
		goto y
	}
	ha = *(*int32)(unsafe.Add(a, uint32(U+16+e1<<2)))
	o8 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < o8 {
		e2 = ha
		goto ct
	}
	o9 = o8
	hb = ha
	goto cs
f6:
	pg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pg {
		goto cw
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ph
	if ph != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cw:
	pi = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pi {
		goto cx
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pj
	if pj != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cx:
	cb = pf
	goto bV
f3:
	xs = m.Env.PyObject_GetAttr(m, bk, pn)
	a = m.M
	e3 = xs
	goto f4
f5:
	xt = m.Env.PyDict_SetItem(m, bj, e3, bk)
	a = m.M
	if xt != 0 {
		dB = bk
		dC = U
		goto q
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	pp = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < pp {
		goto cy
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = pq
	if pq != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aC = bk
	goto fZ
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	pr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xu = m.G9
	xv = m.G1
	if pr == xu {
		goto f7
	}
	ps = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[216])))
	xw = m.G28
	if pr != xw {
		goto f8
	}
f7:
	xx = m.Env.PyDict_Size(m, d)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pt {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = pt + 1
f9:
	pA = xx
	cd = d
	pB = 1
ga:
	pC = 4
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hf
	pD = b | pC
	bG = hf
	bH = hf
gb:
	xB = Fn1509(m, cd, pA, b+20, b+28, b+24, pB)
	a = m.M
	switch xB + 1 {
	case 0:
		dz = bG
		dA = bH
		qa = 1117
		goto gc
	case 1:
		goto gd
	default:
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bH == 0 {
		goto aI
	}
	pE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pE {
		goto aI
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pF
	if pF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aI:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = pG
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bG == pG {
		goto aJ
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < pH {
		goto aJ
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = pI
	if pI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	xC = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(xC)+87)))
	if xD&16 != 0 {
		goto ge
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pJ {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = pJ + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	p4 = bm
gg:
	xR = m.Env.PyDict_SetItem(m, bl, hg, p4)
	a = m.M
	if xR == 0 {
		goto gh
	}
	e6 = 1115
aK:
	dz = bm
	dA = hg
	qa = e6
gc:
	if dA == 0 {
		goto aL
	}
	qb = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qb {
		goto aL
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = qc
	if qc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aL:
	if dz == 0 {
		goto aM
	}
	qd = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qd {
		goto aM
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = qe
	if qe != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aM:
	cn = T
	co = cb
	cp = ar
	cq = b
	cr = bl
	cs = as
	ct = d
	cu = qa
	cv = at
	cw = cd
	cx = n
	cy = au
	cz = av
	cA = aw
	cB = ax
	cC = ay
	goto s
cz:
	dX = T
	dY = cb
	dZ = ar
	d0 = b
	d1 = bl
	d2 = as
	d3 = d
	d4 = 1117
	d5 = at
	d6 = n
	d7 = au
	d8 = av
	d9 = aw
	ea = ax
	eb = ay
	goto aR
f8:
	if ps == 0 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	pu = 0
	bF = m.Env.PyObject_VectorcallMethod(m, ps, b, int32(-2147483647), pu)
	a = m.M
	if bF != 0 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto cz
cA:
	pA = py
	cd = pz
	pB = 0
	goto ga
cB:
	py = pu
	pz = bF
	goto cA
z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	if cc == 0 {
		goto cz
	}
	py = 0
	pz = cc
	goto cA
gi:
	xA = m.Env.PyObject_GetIter(m, d)
	a = m.M
	cc = xA
	goto z
gj:
	pv = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	xy = m.G21
	if pv == xy {
		goto cB
	}
	xz = m.G20
	if pv == xz {
		goto cB
	}
	he = m.Env.PyObject_GetIter(m, bF)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < pw {
		cc = he
		goto z
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = px
	if px != 0 {
		cc = he
		goto z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	cc = he
	goto z
cC:
	e6 = 1116
	goto aK
gd:
	p7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < p7 {
		goto cD
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = p8
	if p8 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cD:
	Fn1339(m, bH)
	a = m.M
	Fn1339(m, bG)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < p9 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = p9 + 1
gk:
	Fn1339(m, 0)
	a = m.M
	cD = bl
	cE = T
	cF = cb
	cG = ar
	cH = b
	cI = bl
	cJ = as
	cK = d
	cL = at
	cM = n
	cN = au
	cO = av
	cP = aw
	cQ = ax
	cR = ay
	goto t
ge:
	pK = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[185])))
	hh = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[217])))
	xF = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	dw = m.Env.X_PyDict_GetItem_KnownHash(m, xE, hh, xF)
	a = m.M
	if dw == 0 {
		goto gl
	}
	pL = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pL {
		aW = dw
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = pL + 1
	aW = dw
cE:
	xJ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	xK = m.G43
	if xJ == xK {
		goto gm
	}
	dx = aW
	ce = 0
	pS = -2147483647
	pT = b + pC
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	dy = Fn1362(m, dx, pT, pS)
	a = m.M
	if ce == 0 {
		goto aN
	}
	pU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < pU {
		goto aN
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = pV
	if pV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aN:
	pW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < pW {
		goto cF
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = pX
	if pX != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cF:
	pY = 1116
	if dy == 0 {
		e6 = pY
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	pZ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[218])))
	hk = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	xL = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[219])))
	if hk != xL {
		goto gp
	}
	p0 = 24
gq:
	p1 = *(*int32)(unsafe.Add(a, uint32(e4+p0)))
	if p1 == 0 {
		goto cG
	}
	xO = m.T0[p1].(func(*base.Module, int32, int32, int32, int32) int32)(m, e4, pD, -2147483645, 0)
	a = m.M
	hl = xO
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hl
	p2 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < p2 {
		e5 = hl
		goto gs
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = p3
	if p3 != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
gt:
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e5 = xQ
gs:
	if e5 == 0 {
		e6 = pY
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e5
	p4 = e5
	goto gg
gl:
	pM = m.Env.PyErr_Occurred(m)
	a = m.M
	if pM == 0 {
		goto gu
	}
	xG = m.G11
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = m.Env.PyErr_GivenExceptionMatches(m, pM, xH)
	a = m.M
	if xI == 0 {
		goto cC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gu:
	pN = Fn1373(m, hh)
	a = m.M
	if pN == 0 {
		goto cC
	}
	aW = pN
	goto cE
gm:
	hi = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	pO = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < pO {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = pO + 1
gv:
	pP = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pP {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = pP + 1
gw:
	pQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pQ {
		goto cH
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pR
	if pR != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cH:
	dx = hi
	ce = hj
	pS = 2
	pT = b
	goto gn
cG:
	xP = m.Env.PyObject_VectorcallDict(m, e4, pD, int32(-2147483645), int32(0))
	a = m.M
	hl = xP
	goto gr
gp:
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+85)))
	if xM&8 == 0 {
		goto cG
	}
	xN = *(*int32)(unsafe.Add(a, uint32(hk)+28))
	p0 = xN
	goto gq
gh:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p5 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < p5 {
		goto cI
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = p6
	if p6 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bG = bm
	bH = hg
	goto gb
eP:
	dF = 0
	Fn1403(m, dE, dF, dF)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(dE)))
	xZ = m.G5
	if 1073741823 < qo {
		J = e
		K = f
		L = b
		N = xZ
		O = dD
		P = dF
		goto c
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = qp
	x0 = m.G5
	if qp != 0 {
		J = e
		K = f
		L = b
		N = x0
		O = dD
		P = dF
		goto c
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	x1 = m.G5
	J = e
	K = f
	L = b
	N = x1
	O = dD
	P = dF
	goto c
}
