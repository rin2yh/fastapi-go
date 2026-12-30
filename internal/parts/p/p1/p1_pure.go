//go:build !arm64 && !amd64

package p1

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p0"
	"unsafe"
)

func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, IO, b, e9, c, IP, IQ, IR, IS, IT, bW, IU, fa, d6, bX, lQ int32
	var IV, lR, lS, IW, bY, lT, IX, lU, IY, lV, lW, lX, IZ, I0, I1, I2 int32
	var bZ, I3, d7, ii, b0, lY, I4, lZ, l4, I5, b1, l5, I6, l6, I7, l7 int32
	var l8, l9, I8, I9, Ja, Jb, ma, mb, Jc, Jd, Je, Jf, Jg, b2, Jh, Ji int32
	var Jj, mc, md, me, Jk, Jl, Jm, Jn, mf, Jo, Jp, Jq, Jr, Js, Jt, mg int32
	var Ju, Jv, mh, ay, b3, mi, Jw, mj, mk, Jx, ml, mm, mn, mo, mp, Jy int32
	var Jz, ij, fb, JA, mq, b4, mr, JB, ms, JC, mt, mu, mv, JD, JE, JF int32
	var mw, JG, JH, mx, b5, my, JI, mz, JJ, mA, mB, mC, mD, az, b6, mE int32
	var JK, mF, JL, mG, mH, mI, mJ, mK, JM, JN, JO, mL, b7, mM, JP, mN int32
	var JQ, mO, mP, mQ, JR, JS, JT, fc, mR, JU, JV, mS, b8, mT, JW, mU int32
	var JX, mV, mW, mX, fd, aA, b9, mY, JY, mZ, JZ, m0, m1, m2, m3, m4 int32
	var J0, J1, J2, ca, m5, J3, m6, J4, m7, m8, m9, J5, J6, J7, na, cb int32
	var nb, J8, nc, J9, nd, ne, nf, ng, ik, cc, nh, Ka, Kb, ni, nj, nk int32
	var Kc, nl, cd, nm, Kd, nn, Ke, no, np, nq, nr, il, ce, ns, Kf, Kg int32
	var nt, nu, nv, Kh, nw, cf, nx, Ki, ny, Kj, nz, nA, nB, nC, G, cg int32
	var nD, Kk, nE, Kl, nF, nG, nH, nI, nJ, Km, nK, Kn, Ko, nL, ch, nM int32
	var Kp, nN, Kq, nO, nP, nQ, aB, Kr, Ks, Kt, nR, Ku, Kv, Kw, Kx, nS int32
	var Ky, nT, Kz, KA, KB, KC, KD, KE, nU, KF, KG, nV, nW, ci, nX, KH int32
	var nY, KI, nZ, n0, n1, KJ, cj, KK, KL, r, KM, im, KN, aC, n2, KO int32
	var KP, n3, n4, KQ, KR, KS, n5, n6, ck, n7, KT, n8, KU, n9, oa, ob int32
	var KV, cl, KW, KX, KY, oc, cm, od, KZ, oe, K0, of, og, oh, in, cn int32
	var K1, K2, K3, K4, K5, oi, oj, ok, ol, om, on, oo, op, oq, K6, K7 int32
	var K8, or, K9, La, co, io, os, Lb, Lc, Ld, Le, Lf, Lg, ot, ou, ip int32
	var ov, ow, cp, ox, Lh, oy, Li, oz, oA, oB, Lj, Lk, cq, Ll, Lm, s int32
	var Ln, iq, Lo, aD, oC, Lp, Lq, oD, oE, Lr, Ls, Lt, oF, oG, cr, oH int32
	var Lu, oI, Lv, oJ, oK, oL, l, Lw, Lx, Ly, oM, Lz, LA, LB, LC, LD int32
	var oN, LE, oO, LF, fe, ff, LG, oP, LH, oQ, oR, ir, oS, fg, fh, oT int32
	var oU, cs, oV, LI, oW, LJ, oX, oY, oZ, LK, o0, fi, fj, LL, LM, o1 int32
	var o2, is, o3, fk, fl, o4, LN, LO, o5, o6, ct, o7, LP, o8, LQ, o9 int32
	var pa, pb, a9, pc, LR, LS, LT, LU, pd, LV, LW, LX, LY, LZ, pe, L0 int32
	var pf, Ma, it, fm, Mb, pg, ph, iu, pi, pj, ba, bb, fn, pk, Mc, iv int32
	var Md, W, pl, pm, Me, aE, Mf, pn, cu, po, Mg, pp, Mh, pq, pr, ps int32
	var Mi, pt, pu, pv, pw, px, py, Mj, Mk, Ml, iw, Mm, cv, ix, pz, Mn int32
	var Mo, pA, pB, pC, pD, iy, Mp, fo, Mq, pE, pF, pG, Mr, Ms, Mt, fp int32
	var Mu, bc, iz, pH, Mv, pI, iA, pJ, Mw, Mx, My, Mz, MA, iB, pK, pL int32
	var pM, pN, cw, pO, MB, pP, MC, pQ, pR, pS, MD, d8, pT, ME, MF, MG int32
	var MH, pU, MI, MJ, MK, ML, MM, pV, MN, pW, MO, iC, fq, MP, iD, pX int32
	var pY, iE, pZ, bd, be, fr, p0, MQ, iF, MR, X, p1, p2, MS, aF, MT int32
	var p3, cx, p4, MU, p5, MV, p6, p7, p8, MW, p9, qa, qb, qc, qd, qe int32
	var MX, MY, MZ, iG, M0, cy, iH, qf, M1, M2, qg, qh, qi, qj, iI, M3 int32
	var fs, M4, qk, ql, qm, M5, M6, M7, ft, M8, bf, iJ, qn, M9, qo, iK int32
	var qp, Na, Nb, Nc, Nd, Ne, iL, qq, qr, qs, qt, cz, qu, Nf, qv, Ng int32
	var qw, qx, qy, Nh, n, Ni, iM, Nj, Nk, Nl, Nm, Nn, qz, aG, qA, No int32
	var Np, Nq, qB, qC, Nr, Ns, Nt, iN, fu, qD, iO, qE, Nu, qF, Nv, qG int32
	var iP, qH, qI, qJ, qK, Nw, Nx, qL, cA, fv, Ny, Nz, NA, qM, NB, NC int32
	var ND, iQ, qN, qO, qP, iR, qQ, bg, NE, cB, iS, qR, NF, NG, NH, qS int32
	var qT, aH, fw, fx, qU, qV, cC, qW, NI, qX, NJ, qY, qZ, q0, aI, NK int32
	var NL, NM, q1, NN, NO, NP, NQ, NR, q2, NS, q3, NT, NU, d9, q4, q5 int32
	var q6, NV, q7, q8, NW, iT, NX, NY, Y, q9, Z, ra, NZ, N0, N1, iU int32
	var rb, rc, N2, ea, eb, rd, re, N3, N4, N5, rf, cD, rg, N6, rh, N7 int32
	var ri, rj, rk, N8, N9, rl, Oa, iV, rm, Ob, aJ, Oc, Od, Oe, bh, fy int32
	var fz, rn, ro, rp, rq, iW, iX, Of, rr, cE, rs, Og, rt, Oh, ru, rv int32
	var rw, Oi, fA, fB, rx, ry, rz, rA, Oj, Ok, rB, rC, Ol, fC, fD, rD int32
	var rE, rF, rG, fE, fF, rH, rI, rJ, rK, rL, rM, rN, rO, Om, rP, On int32
	var rQ, Oo, aK, Op, Oq, iY, Or, aa, rR, rS, Os, rT, rU, rV, rW, Ot int32
	var cF, Ou, rX, Ov, Ow, iZ, rY, Ox, g, fG, fH, rZ, Oy, Oz, r0, cG int32
	var r1, i0, aj, OA, OB, r2, cH, r3, OC, r4, OD, r5, r6, r7, r8, OE int32
	var OF, r9, sa, OG, OH, sb, fI, fJ, sc, sd, i1, se, OI, i2, i3, fK int32
	var O, fL, cI, ec, ed, aL, cJ, OJ, i4, OK, fM, OL, bi, i5, sf, OM int32
	var sg, i6, ON, OO, OP, OQ, OR, ee, OS, z, sh, OT, i7, i8, si, sj int32
	var OU, OV, sk, OW, sl, OX, sm, OY, sn, cK, so, OZ, sp, O0, sq, sr int32
	var ss, st, O1, O2, O3, O4, fN, O5, bj, i9, su, O6, sv, ja, sw, O7 int32
	var O8, O9, Pa, Pb, jb, sx, ak, ef, al, am, sy, sz, fO, fP, sA, sB int32
	var sC, sD, sE, sF, sG, sH, sI, sJ, fQ, fR, sK, sL, sM, sN, sO, sP int32
	var sQ, sR, sS, cL, cM, cN, cO, sT, sU, jc, fS, eg, aM, cP, Pc, jd int32
	var Pd, fT, Pe, bk, je, sV, Pf, sW, jf, Pg, Ph, Pi, Pj, Pk, eh, Pl int32
	var sX, sY, Pm, Pn, Po, Pp, Pq, Pr, sZ, s0, aN, aO, aP, s1, s2, ei int32
	var fU, fV, s3, jg, s4, Ps, fW, Pt, s5, s6, s7, Pu, s8, s9, jh, ta int32
	var Pv, fX, tb, tc, bl, td, Pw, Px, Py, Pz, te, PA, PB, PC, PD, tf int32
	var PE, tg, PF, PG, th, PH, ti, tj, cQ, tk, PI, tl, PJ, tm, tn, to int32
	var PK, tp, PL, tq, PM, e, PN, PO, PP, tr, PQ, PR, PS, PT, PU, ts int32
	var PV, tt, PW, fY, fZ, tu, PX, tv, H, f0, tw, f1, f2, tx, ty, cR int32
	var tz, PY, tA, PZ, tB, tC, tD, tE, P0, tF, P1, tG, P2, tH, tI, t int32
	var P3, an, f3, P4, f4, P5, d, P6, P7, P8, P9, Qa, Qb, Qc, Qd, tJ int32
	var ji, tK, tL, tM, jj, tN, jk, jl, cS, I, ej, ek, el, em, bm, cT int32
	var cU, f5, jm, cV, tO, cW, en, tP, tQ, bn, bo, bp, jn, bq, tR, tS int32
	var A, tT, Qe, jo, jp, tU, tV, tW, eo, Qf, Qg, tX, Qh, tY, Qi, tZ int32
	var Qj, t0, cX, t1, Qk, t2, Ql, t3, t4, t5, t6, Qm, Qn, Qo, Qp, f6 int32
	var Qq, br, jq, t7, Qr, t8, jr, t9, Qs, Qt, Qu, Qv, Qw, js, ua, ao int32
	var ep, ap, aq, ub, uc, f7, f8, ud, ue, uf, ug, uh, ui, f9, ga, uj int32
	var uk, ul, um, un, uo, up, uq, ur, Qx, Qy, us, ut, uu, Qz, QA, QB int32
	var QC, uv, aQ, QD, QE, eq, uw, QF, jt, ux, gb, J, ju, jv, uy, cY int32
	var cZ, c0, B, uz, QG, jw, jx, uA, uB, QH, QI, QJ, QK, QL, uC, QM int32
	var uD, c1, uE, QN, uF, QO, uG, uH, uI, uJ, QP, QQ, QR, QS, gc, QT int32
	var bs, jy, uK, QU, uL, jz, uM, QV, QW, QX, QY, QZ, jA, uN, c2, er int32
	var c3, c4, uO, uP, uQ, uR, gd, ge, uS, uT, uU, uV, aR, bt, aS, aT int32
	var uW, uX, uY, es, jB, jC, jD, aU, c5, Q0, Q1, jE, Q2, gf, Q3, bu int32
	var jF, uZ, Q4, u0, jG, Q5, Q6, Q7, Q8, Q9, et, Ra, jH, gg, u1, P int32
	var jI, jJ, u2, eu, ev, C, u3, bv, ew, Rb, jK, Rc, Rd, bw, jL, u4 int32
	var Re, u5, jM, Rf, Rg, Rh, Ri, Rj, ex, Rk, Rl, jN, jO, u6, u7, Rm int32
	var Rn, Ro, Rp, Rq, Rr, Rs, u8, c6, u9, Rt, va, Ru, vb, vc, vd, ve int32
	var Rv, Rw, Rx, Ry, gh, Rz, bx, jP, vf, RA, vg, jQ, vh, RB, RC, RD int32
	var RE, RF, vi, c7, c8, c9, vj, vk, gi, gj, gk, vl, vm, vn, vo, gl int32
	var gm, vp, vq, vr, vs, by, bz, bA, vt, vu, vv, vw, RG, RH, RI, RJ int32
	var RK, RL, u, v, w, vx, vy, ey, gn, gp, vz, jR, vA, RM, gq, RN int32
	var vB, vC, vD, RO, ar, RP, da, gr, vE, RQ, vF, vG, vH, vI, vJ, RR int32
	var RS, vK, vL, jS, jT, RT, jU, RU, vM, jV, vN, vO, RV, RW, vP, RX int32
	var vQ, RY, RZ, R0, R1, R2, bB, ez, eA, R3, R4, vR, db, vS, R5, vT int32
	var R6, vU, vV, vW, R7, vX, jW, R8, R9, Sa, vY, Sb, bC, vZ, Sc, v0 int32
	var dc, v1, Sd, v2, Se, v3, v4, v5, v6, dd, v7, Sf, v8, Sg, v9, wa int32
	var wb, wc, wd, Sh, Si, de, gs, Sj, we, Sk, wf, Sl, Sm, jX, Sn, So int32
	var Sp, Sq, Sr, jY, wg, gt, wh, Ss, wi, St, wj, wk, df, wl, Su, wm int32
	var Sv, wn, wo, wp, dg, gu, Sw, wq, ab, Sx, eB, wr, ws, dh, wt, Sy int32
	var wu, Sz, wv, ww, wx, SA, wy, SB, wz, wA, wB, SC, SD, SE, wC, di int32
	var wD, SF, wE, SG, wF, wG, wH, SH, SI, gv, Q, SJ, SK, SL, wI, wJ int32
	var wK, jZ, wL, SM, wM, wN, wO, SN, eC, wP, wQ, SO, SP, SQ, j0, j1 int32
	var SR, SS, j2, ST, SU, SV, SW, wR, wS, wT, SX, gw, j3, wU, wV, j4 int32
	var wW, SY, aV, wX, j5, SZ, S0, wY, dj, wZ, S1, w0, S2, w1, w2, w3 int32
	var S3, gx, w4, S4, w5, S5, gy, S6, S7, S8, w6, w7, j6, gz, S9, w8 int32
	var Ta, gA, Tb, w9, Tc, xa, Td, Te, j7, j8, Tf, Tg, xb, Th, xc, Ti int32
	var j9, xd, Tj, Tk, xe, dk, xf, Tl, xg, Tm, xh, xi, xj, Tn, To, xk int32
	var Tp, gB, Tq, xl, Tr, xm, Ts, xn, Tt, xo, xp, gC, Tu, Tv, Tw, Tx int32
	var xq, ka, Ty, Tz, TA, xr, dl, gD, TB, TC, TD, xs, xt, xu, TE, xv int32
	var TF, TG, xw, dm, gE, TH, TI, TJ, xx, gF, eD, TK, TL, xy, xz, xA int32
	var TM, kb, TN, gG, TO, bD, kc, xB, TP, xC, kd, TQ, TR, TS, TT, TU int32
	var eE, TV, dn, do, xD, bE, TW, ke, TX, TY, eF, TZ, xE, xF, T1, T2 int32
	var kf, T3, ac, xG, xH, T4, T5, T6, T7, xI, aW, T8, T9, Ua, dp, kg int32
	var xJ, Ub, Uc, Ud, xK, xL, xM, eG, xN, xO, kh, ki, kj, kk, aX, kl int32
	var xP, Ue, Uf, Ug, gH, xQ, Uh, km, Ui, gI, Uj, Uk, xR, xS, kn, gJ int32
	var Ul, xT, ko, kp, Um, Un, xU, Uo, kq, xV, Up, Uq, Ur, xW, Us, gK int32
	var Ut, xX, Uu, xY, xZ, Uv, gL, Uw, x0, Ux, x1, Uy, Uz, UA, UB, x2 int32
	var UC, dq, x3, UD, x4, UE, x5, x6, x7, UF, kr, UG, x8, eH, x, o int32
	var x9, ks, y, gM, gN, gO, ya, UH, UI, kt, UJ, UK, ku, yb, yc, UL int32
	var gP, kv, yd, UM, kw, UN, kx, UO, ky, eI, gQ, UP, ye, eJ, UQ, gR int32
	var yf, yg, UR, US, UT, UU, UV, UW, UX, yh, UY, yi, dr, UZ, U0, U1 int32
	var bF, eK, yj, yk, ds, U2, U3, U4, U5, U6, U7, gS, U8, yl, ym, U9 int32
	var Va, yn, yo, Vb, dt, yp, Vc, yq, Vd, yr, ys, yt, yu, du, dv, yv int32
	var Ve, Vf, yw, yx, yy, Vg, Vh, Vi, yz, Vj, Vk, yA, dw, yB, Vl, yC int32
	var Vm, yD, yE, yF, yG, bG, Vn, Vo, yH, dx, gT, Vp, Vq, Vr, yI, yJ int32
	var yK, Vs, yL, Vt, Vu, yM, dy, gU, Vv, Vw, Vx, yN, aY, yO, Vy, Vz int32
	var yP, yQ, VA, yR, VB, VC, VD, yS, yT, dz, yU, VE, yV, VF, yW, yX int32
	var yY, VG, VH, yZ, y0, y1, D, VI, VJ, y2, dA, gV, VK, y3, VL, VM int32
	var y4, y5, y6, VN, y7, VO, VP, y8, dB, gW, VQ, y9, VR, VS, za, aZ int32
	var zb, VT, VU, zc, zd, VV, ad, kz, kA, VW, ze, VX, VY, eL, kB, bH int32
	var VZ, V0, zf, gX, gY, dC, bI, V1, V2, zg, zh, V3, V4, V5, V6, zi int32
	var V7, zj, V8, eM, eN, V9, Wa, Wb, zk, zl, dD, zm, Wc, zn, Wd, zo int32
	var zp, zq, We, Wf, zr, zs, Wg, a0, Wh, Wi, Wj, Wk, Wl, zt, dE, zu int32
	var Wm, zv, Wn, zw, zx, zy, zz, zA, p, Wo, Wp, zB, as, kC, Wq, Wr int32
	var Ws, Wt, Wu, gZ, Wv, Ww, zC, zD, zE, Wx, Wy, kD, zF, a1, zG, zH int32
	var kE, at, zI, bJ, h, K, zJ, Wz, WA, WB, eO, g0, zK, WC, zL, WD int32
	var WE, zM, WF, WG, WH, WI, zN, WJ, WK, zO, WL, L, kF, kG, zP, g1 int32
	var zQ, WM, q, zR, zS, dF, zT, WN, WO, WP, WQ, WR, WS, WT, WU, WV int32
	var i, WW, WX, WY, kH, zU, WZ, W0, zV, W1, zW, W2, zX, zY, zZ, W3 int32
	var g2, z0, z1, bK, bL, z2, W4, W5, z3, z4, z5, z6, W6, W7, W8, W9 int32
	var Xa, Xb, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Xc, Xd, g3, g4, Ag int32
	var Ah, Ai, Aj, g5, Ak, Al, Xe, Xf, Am, a2, Xg, Xh, N, R, S, Xi int32
	var Xj, An, Ao, Ap, Aq, Ar, As, At, Au, eP, dG, Av, Xk, Xl, Xm, g6 int32
	var Aw, Ax, g7, Ay, Az, bM, Xn, Xo, AA, AB, AC, AD, AE, AF, kI, Xp int32
	var AG, Xq, Xr, Xs, Xt, AH, AI, g8, AJ, AK, Xu, AL, Xv, kJ, Xw, Xx int32
	var kK, Xy, Xz, XA, XB, XC, AM, dH, AN, XD, AO, XE, AP, AQ, AR, kL int32
	var XF, XG, XH, g9, ha, XI, eQ, XJ, AS, XK, XL, AT, XM, XN, kM, XO int32
	var XP, XQ, AU, hb, XR, AV, XS, XT, XU, AW, dI, AX, XV, AY, XW, AZ int32
	var A0, A1, kN, XX, XY, XZ, A2, A3, X0, A4, a3, X1, dJ, A5, X2, X3 int32
	var X4, X5, A6, X6, dK, A7, A8, X7, A9, Ba, Bb, Bc, eR, Bd, X8, X9 int32
	var Ya, hc, Be, Yb, Yc, hd, Bf, Bg, Bh, Bi, dL, kO, Yd, Ye, Yf, Bj int32
	var dM, Bk, Yg, Bl, Yh, Bm, Bn, Bo, Bp, Yi, Yj, Yk, Bq, Br, kP, kQ int32
	var Bs, Yl, Bt, Ym, Bu, Yn, Yo, he, Bv, Bw, hf, Bx, By, Bz, BA, Yp int32
	var kR, Yq, au, kS, BB, Yr, eS, kT, Ys, BC, Yt, BD, BE, Yu, BF, Yv int32
	var a4, Yw, kU, Yx, Yy, ae, BG, af, BH, Yz, YA, YB, kV, BI, BJ, YC int32
	var kW, YD, YE, YF, YG, YH, BK, YI, kX, YJ, YK, eT, eU, BL, BM, YL int32
	var YM, YN, BN, YO, BO, YP, BP, dN, BQ, YQ, BR, YR, BS, BT, BU, YS int32
	var hg, hh, BV, BW, BX, BY, BZ, B0, B1, B2, YT, bN, hi, hj, B3, B4 int32
	var B5, B6, kY, kZ, YU, B7, dO, B8, YV, B9, YW, Ca, Cb, Cc, YX, hk int32
	var hl, Cd, Ce, Cf, Cg, YY, YZ, Ch, Ci, Y0, hm, hn, Cj, Ck, Cl, Cm int32
	var Cn, Co, Cp, Cq, k0, Cr, Cs, ho, hp, Ct, Cu, Cv, Cw, Cx, Cy, Cz int32
	var CA, Y1, CB, Y2, CC, Y3, a5, Y4, CD, CE, CF, CG, Y5, Y6, CH, CI int32
	var dP, CJ, Y7, CK, Y8, CL, CM, CN, Y9, a6, CO, av, j, Za, Zb, CP int32
	var CQ, dQ, CR, Zc, CS, Zd, CT, CU, CV, k1, CW, CX, k2, hq, CY, Ze int32
	var CZ, C0, k3, k4, C1, Zf, E, C2, Zg, Zh, Zi, C3, Zj, Zk, C4, ag int32
	var C5, T, C6, Zl, Zm, Zn, Zo, Zp, Zq, eV, eW, C7, C8, Zr, Zs, Zt int32
	var C9, Zu, Da, Zv, Db, dR, Dc, Zw, Dd, Zx, De, Df, Dg, Zy, hr, hs int32
	var Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Zz, ht, hu, hv, Dp, Dq, Dr, Ds int32
	var ZA, ZB, Dt, dS, Du, ZC, Dv, ZD, Dw, Dx, Dy, ZE, ZF, hw, hx, Dz int32
	var DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN, DO, DP int32
	var DQ, DR, DS, k5, ZG, k6, DT, ZH, k7, k8, ZI, k9, DU, ZJ, DV, la int32
	var ZK, ZL, ZM, ZN, ZO, DW, ZP, lb, ZQ, DX, DY, DZ, D0, D1, D2, D3 int32
	var D4, D5, hy, D6, ZR, ZS, ZT, ZU, eX, ZV, ZW, ZX, ZY, ZZ, D7, aw int32
	var k, D8, dT, D9, Z0, Ea, Z1, Eb, Ec, Ed, lc, Ee, Ef, ld, hz, Eg int32
	var Z2, Eh, Ei, le, lf, Ej, Z3, F, Ek, Z4, Z5, Z6, El, Z7, Z8, Em int32
	var ah, En, U, Eo, Z9, aaa, aab, aac, aad, aae, eY, eZ, Ep, Eq, aaf, aag int32
	var aah, Er, aai, Es, aaj, Et, dU, Eu, aak, Ev, aal, Ew, Ex, Ey, aam, hA int32
	var hB, Ez, EA, EB, EC, ED, EE, EF, EG, aan, bO, hC, hD, EH, EI, EJ int32
	var EK, lg, lh, aao, EL, dV, EM, aap, EN, aaq, EO, EP, EQ, aar, hE, hF int32
	var ER, ES, ET, EU, aas, aat, EV, EW, aau, hG, hH, EX, EY, EZ, E0, E1 int32
	var E2, E3, E4, hI, hJ, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff int32
	var Fg, Fh, Fi, Fj, Fk, li, aav, lj, Fl, aaw, lk, ll, aax, lm, Fm, aay int32
	var aaz, Fn, Fo, aaA, Fp, Fq, Fr, dW, Fs, aaB, Ft, aaC, Fu, Fv, Fw, hK int32
	var hL, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, FG, FH, FI, ln, FJ, FK int32
	var FL, FM, aaD, FN, aaE, FO, aaF, FP, FQ, FR, lo, FS, hM, bP, lp, lq int32
	var FT, a7, FU, FV, aaG, FW, aaH, aaI, FX, aaJ, aaK, aaL, FY, aaM, FZ, aaN int32
	var F0, dX, F1, aaO, F2, aaP, F3, F4, F5, aaQ, hN, hO, F6, F7, F8, F9 int32
	var Ga, Gb, Gc, Gd, Ge, Gf, lr, aaR, hP, aaS, Gg, Gh, Gi, aaT, aaU, aaV int32
	var hQ, aaW, bQ, ls, Gj, aaX, Gk, lt, Gl, aaY, aaZ, aa0, aa1, aa2, dY, hR int32
	var hS, e0, Gm, Gn, Go, Gp, e1, e2, Gq, Gr, aa3, Gs, aa4, Gt, aa5, Gu int32
	var Gv, lu, aa6, hT, aa7, Gw, Gx, Gy, aa8, aa9, Gz, aba, GA, abb, GB, GC int32
	var lv, abc, hU, abd, GD, GE, GF, abe, GG, GH, GI, abf, abg, abh, bR, hV int32
	var bS, lw, lx, GJ, a8, GK, GL, abi, abj, GM, abk, abl, abm, abn, abo, abp int32
	var abq, GN, dZ, GO, abr, GP, abs, GQ, GR, GS, abt, GT, GU, GV, GW, ly int32
	var GX, lz, abu, hW, abv, GY, GZ, G3, abw, abx, hX, aby, bT, lA, G7, abz int32
	var G9, lB, Ha, abA, abB, abC, abD, abE, d0, hY, hZ, e3, Hb, Hc, Hd, He int32
	var e4, e5, Hf, Hg, lC, abF, abG, Hh, abH, Hi, abI, Hj, lD, Hk, Hl, lE int32
	var lF, lG, bU, lH, lI, abJ, ai, Hm, abK, abL, abM, Hn, abN, Ho, abO, Hp int32
	var d1, Hq, abP, Hr, abQ, Hs, Ht, Hu, abR, h0, h1, Hv, Hw, Hx, Hy, Hz int32
	var HA, HB, HC, HD, lJ, HE, abS, h2, abT, HF, HG, HH, abU, abV, abW, h3 int32
	var abX, bV, lK, HI, abY, HJ, lL, HK, abZ, ab0, ab1, ab2, ab3, d2, h4, h5 int32
	var e6, HL, HM, HN, HO, e7, e8, HP, HQ, HR, HS, HT, ab4, lM, HU, ab5 int32
	var HV, ab6, ab7, HW, HX, HY, ab8, d3, lN, HZ, ab9, aca, acb, H0, H1, H2 int32
	var H3, acc, H4, acd, H5, ace, acf, acg, ach, H6, aci, acj, ack, acl, acm, acn int32
	var aco, acp, acq, H7, h6, h7, h8, acr, acs, act, H8, d4, H9, acu, Ia, acv int32
	var Ib, Ic, Id, h9, ia, Ie, If, Ig, Ih, acw, acx, Ii, Ij, Ik, ib, ic int32
	var id, acy, acz, acA, Il, d5, Im, acB, In, acC, Io, Ip, Iq, ie, ig, Ir int32
	var Is, It, Iu, acD, acE, Iv, Iw int32
	var acF, acG, acH, acI, acJ, acK, acL, acM, acN, acO, acP, acQ, acR, acS, acT, acU int64
	var acV, acW, acX, acY, acZ, ac0, ac1, ac2, ac3, ac4, ac5, ac6, lO, ac7, ac8, ac9 int64
	var ada, adb, adc, add, ade, adf, adg, adh, adi, adj, adk, adl, adm, adn, ado, adp int64
	var adq, adr, ads, adt, adu, adv, adw, adx, ady, adz, adA, adB, adC, adD, adE, adF int64
	var adG, adH, adI, adJ, adK, adL, adM, adN, adO, adP, adQ, adR, adS, adT, adU, adV int64
	var adW, adX, adY, adZ, ad0, ad1, ad2, ad3, ad4, ad5, ad6, ad7, ad8, ad9, aea, aeb int64
	var aec, aed, aee, aef, aeg, aeh, aei, aej, aek, ael, aem, aen, aeo, aep, aeq, aer int64
	var aes, aet, aeu, aev, aew, aex, aey, aez, aeA, aeB, Ix, aeC, aeD, aeE, aeF, aeG int64
	var aeH, aeI, aeJ, aeK, aeL, aeM, aeN, aeO, aeP, aeQ, aeR, aeS, aeT, aeU, aeV, aeW int64
	var aeX, aeY, aeZ, ae0, Iy, ae1, ae2, ae3, ae4, ae5, ae6, ae7, ae8, ae9, afa, afb int64
	var afc, afd, afe, aff, afg, afh, afi, afj, afk, afl, afm, afn, afo, afp, afq, afr int64
	var afs, aft, afu, afv, afw, afx, afy, afz, afA, afB, afC, afD, afE, afF, afG, afH int64
	var afI, afJ, afK, afL, afM, afN, afO, afP, afQ, afR, afS, Iz, afT, afU, afV, afW int64
	var afX, afY, afZ, af0, af1, IA, af2, af3, af4, af5, af6, af7, af8, af9, aga, agb int64
	var agc, agd, age, agf, agg, agh, agi, agj, agk, agl, agm, agn, ago, agp, agq, agr int64
	var ags, agt, agu, agv, agw, agx, agy, agz, agA, agB, agC, agD, agE, agF, agG, agH int64
	var agI, agJ, agK, agL, agM, agN, ih, IB, IC, agO, agP, agQ, agR, agS, agT, agU int64
	var agV, agW, ID, agX, agY, agZ, IE, ag0, ag1, ag2, ag3, ag4, ag5, ag6, ag7, ag8 int64
	var ag9, aha, ahb, ahc, ahd, ahe, ahf, ahg, ahh, ahi, ahj, ahk, ahl, ahm, ahn, aho int64
	var ahp, ahq, ahr, ahs, aht, ahu, ahv, ahw, ahx, ahy, ahz, ahA, ahB, ahC, ahD, ahE int64
	var ahF, ahG, ahH, ahI, ahJ, ahK, ahL, ahM, ahN, ahO, ahP, ahQ, ahR, ahS, ahT, ahU int64
	var ahV, ahW, ahX, ahY, ahZ, ah0, ah1, ah2, ah3, ah4, ah5, ah6, ah7, ah8, IF, ah9 int64
	var aia, aib, aic, IG, aid, aie, aif, aig, aih, aii, aij, aik, ail, aim, ain, aio int64
	var aip, aiq, air, ais, ait, aiu, aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC, aiD, aiE int64
	var aiF, aiG, aiH, aiI, aiJ, aiK, aiL, aiM, aiN, aiO, aiP, aiQ, IH, II, aiR, aiS int64
	var aiT, aiU, aiV, aiW, aiX, aiY, aiZ, ai0, ai1, ai2, ai3, ai4, ai5, ai6, V, f int64
	var lP, ai7, ai8, ai9, aja, ajb, ajc, ajd, aje, ajf, ajg, ajh, aji, ajj, ajk, ajl int64
	var ajm, ajn, ajo, ajp, ajq, ajr, ajs, ajt, aju, ajv, ajw, ajx, ajy, ajz, ajA, ajB int64
	var ajC, ajD, ajE, ajF, ajG, ajH, ajI, ajJ, ajK, ajL, ajM, ajN, ajO, ajP, ajQ, ajR int64
	var ajS, ajT, IJ, IK, IL, ajU, ajV, ajW, ajX, ajY, ajZ, aj0, aj1, aj2, aj3, aj4 int64
	var aj5, aj6, aj7, aj8, aj9, aka, akb, akc, akd, ake, akf, akg, akh, aki, akj, akk int64
	var akl, akm, IM, akn, ako, akp, akq, akr, aks, akt, aku, akv, akw, akx, aky, akz int64
	var akA, akB, akC, akD, akE, akF, akG, akH, akI, akJ, akK, akL, akM, akN, akO, akP int64
	var akQ, akR, akS, akT, akU, akV, akW, akX, akY, akZ, ak0, ak1, ak2, ak3, ak4, ak5 int64
	var ak6, ak7, ak8, ak9, ala, alb, alc, ald, ale, alf, alg, alh, ali, alj, alk, all int64
	var alm, aln, alo, alp, alq, alr, als, alt, alu, alv, alw, alx, aly, alz, alA, alB int64
	var alC, alD, alE, alF, alG, alH, alI, alJ, alK, alL, alM, alN, alO, alP, alQ, alR int64
	var alS, alT, alU, alV, alW, alX, alY, alZ, al0, al1, al2, al3, al4, al5, al6, al7 int64
	var al8, al9, ama, amb, amc, amd, ame, amf, amg, amh, ami, amj, amk, aml, amm, amn int64
	var amo, amp, amq, amr, ams, amt, amu, amv, amw, amx, amy, amz, amA, amB, amC, amD int64
	var amE, amF, amG, amH, amI, amJ, amK, amL, amM, amN, amO, amP, amQ, amR, amS, amT int64
	var amU, amV, amW, amX, amY, amZ, am0, am1, am2, am3, am4, am5, am6, am7, am8, am9 int64
	var ana, anb, anc, and, ane, anf, ang, anh, ani, anj, ank, anl, anm, ann, ano, anp int64
	var anq, anr, ans, ant, anu, anv, anw, anx, anz, anA, anB, anC, anD, anE, anF, anG int64
	var anH, anI, anJ, anK, anL, anM, anN, anO, anP, anQ, anR, anS, anT, anU, anV, anW int64
	var anX, anY, anZ, an0, an1, an2, an3, an4, an5, an6, an7, an8, an9, aoa, aob, aoc int64
	var aod, aoe, aof, aog, aoh, aoi, aoj, aok, aol, aom, aon, aoo, aop, aoq, aor, aos int64
	var aot, aou, aov, aow, aox, aoy, aoz, aoA, aoB, aoC, aoD, aoE, aoF, aoG, aoH, aoI int64
	var aoJ, aoK, aoL, aoM, aoN, aoO, aoP, aoQ, aoR, aoS, aoT, aoU, aoV, aoW, aoX, aoY int64
	var aoZ, ao0, ao1, ao2, ao3, ao4, ao5, ao6, ao7 int64
	var IN float64
	_, _, _, _, _ = Tb, Tq, Ut, Uw, V8
	ax = 0
	IO = m.G0
	b = IO - 672
	m.G0 = b
	e9 = b + 528
	c = l1
e3:
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch IP {
	default:
	case 1:
		goto e4
	case 2:
		goto e5
	case 3:
		goto e6
	case 4:
		goto e7
	case 5:
		goto e8
	case 6:
		goto e9
	case 7:
		goto fa
	case 8:
		goto fb
	case 9:
		goto fc
	case 10:
		goto fd
	case 11:
		goto fe
	case 12:
		goto ff
	case 13:
		goto fg
	case 14:
		goto fh
	case 15:
		goto fi
	case 16:
		goto fj
	case 17:
		goto fk
	case 18:
		goto fl
	case 19:
		goto fm
	case 20:
		goto fn
	case 21:
		goto fo
	case 22:
		goto fp
	case 23:
		goto fq
	case 24:
		goto fr
	case 25:
		goto fs
	case 26:
		goto ft
	case 27:
		goto fu
	case 28:
		goto fv
	case 29:
		goto fw
	case 30:
		goto fx
	case 31:
		goto fy
	case 32:
		goto fz
	case 33:
		goto fA
	case 34:
		goto fB
	case 35:
		goto fC
	case 36:
		goto fD
	case 37:
		goto fE
	case 38:
		goto fF
	case 39:
		goto fG
	case 40:
		goto fH
	case 41:
		goto fI
	case 42:
		goto fJ
	case 43:
		goto fK
	case 44:
		goto fL
	case 45:
		goto fM
	case 46:
		goto fN
	case 47:
		goto fO
	case 48:
		goto fP
	}
	Fn529(m, b+600, c+4, l2, l3)
	a = m.M
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if IQ != 1 {
		goto fQ
	}
	acF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = acF
	acG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = acH
	acI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = acI
	IR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	IS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn530(m, b+80, b+560, IR, IS, l3)
	a = m.M
	IT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if IT == 0 {
		goto fR
	}
	acJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = acJ
	acK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = acK
	acL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = acL
	acM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 672
	return
C:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bW
	acy = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ib
	acz = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = ic
	acA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if acA != 0 {
		goto fS
	}
	Fn452(m, l0, id+8, b+560, l3)
	a = m.M
fT:
	ie = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = acy
	ig = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = acz
	if ig == 0 {
		goto ab
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < Ir {
		goto ab
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = Is
	if Is != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
ab:
	if ie == 0 {
		goto ac
	}
	It = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < It {
		goto ac
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = Iu
	if Iu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
ac:
	acD = m.G1
	acE = *(*int32)(unsafe.Add(a, uint32(acD)+uint32(_consts[0])))
	if 0 < acE {
		goto fU
	}
	Fn224(m, bW)
	a = m.M
	goto a
ad:
	if d6 != 0 {
		goto fV
	}
	ib = 0
	ic = bX
	id = fa
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bZ
	acr = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = h7
	acs = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = h6
	act = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if act != 0 {
		goto fW
	}
	Fn452(m, l0, h8+8, b+560, l3)
	a = m.M
fX:
	h9 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = acr
	ia = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = acs
	if ia == 0 {
		goto ae
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Ie {
		goto ae
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = If
	if If != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
ae:
	if h9 == 0 {
		goto af
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Ig {
		goto af
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Ih
	if Ih != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
af:
	acw = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[0])))
	if 0 < acx {
		goto fY
	}
	Fn224(m, bZ)
	a = m.M
	goto a
ag:
	if d7 != 0 {
		goto fZ
	}
	h6 = b0
	h7 = 0
	h8 = ii
	goto D
E:
	acq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn452(m, l0, acq+8, l2, l3)
	a = m.M
	goto a
f0:
	ao4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao4
	ao5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao5
	ao6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao6
	ao7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
f1:
	ao0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao0
	ao1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao1
	ao2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao2
	ao3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
f2:
	aoW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aoW
	aoX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aoX
	aoY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aoY
	aoZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
f3:
	acf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	acg = int32(*(*uint8)(unsafe.Add(a, uint32(acf)+87)))
	if acg&16 != 0 {
		goto f4
	}
	ach = m.G6
	H6 = *(*int32)(unsafe.Add(a, uint32(ach)))
	if 1073741823 < H6 {
		goto f5
	}
	aci = m.G6
	*(*int32)(unsafe.Add(a, uint32(aci))) = H6 + 1
f5:
	acj = m.G6
	Fn274(m, l0+8, G, acj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
f6:
	aoP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aoP
	aoQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aoQ
	aoR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aoR
	aoS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ah:
	Fn320(m, l0, nZ, l2, l3)
	a = m.M
	acc = m.G25
	H4 = *(*int32)(unsafe.Add(a, uint32(acc)))
	if 1073741823 < H4 {
		goto a
	}
	acd = m.G25
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(acd))) = H5
	if H5 != 0 {
		goto a
	}
	ace = m.G25
	m.Env.X_Py_Dealloc(m, ace)
	a = m.M
	goto a
ai:
	Fn320(m, l0, n9, l2, l3)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < H2 {
		goto a
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = H3
	if H3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto a
bT:
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto a
aj:
	Fn320(m, l0, oz, l2, l3)
	a = m.M
	ab8 = *(*int32)(unsafe.Add(a, uint32(b)+624))
	if ab8 == 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+628))
	if lN == 0 {
		goto f7
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if HZ == 0 {
		goto f8
	}
	m.T0[HZ].(func(*base.Module, int32))(m, lN)
	a = m.M
f8:
	ab9 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if ab9 == 0 {
		goto a
	}
	m.Env.Free(m, lN)
	a = m.M
	goto a
ak:
	Fn320(m, l0, oJ, l2, l3)
	a = m.M
	HX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < HX {
		goto a
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = HY
	if HY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto a
al:
	if fg == 0 {
		goto bU
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Hj {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = Hj + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = oR
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 1
	lD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lD {
		Hl = lD
		goto f9
	}
	Hk = lD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = Hk
	Hl = Hk
f9:
	lE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lE == 0 {
		lM = Hl
		goto bV
	}
	lF = 0
	lG = lF
	bU = lF
	lH = lF
	lI = ir
ga:
	abJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(abJ+lG)))
	Hm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Hm {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = Hm + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn520(m, b+80, b+600, lH)
	a = m.M
	abK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if abK == 0 {
		goto gc
	}
	aoD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aoD
	aoE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aoE
	aoF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aoF
	aoG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoG
F:
	Hz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Hz {
		goto bW
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = HA
	if HA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bW:
	HB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < HB {
		goto bX
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = HC
	if HC != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bX:
	Fn411(m, b+600)
	a = m.M
	HD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bU == 0 {
		goto gd
	}
	lJ = HD
	HE = bU
ge:
	abS = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	abT = *(*int32)(unsafe.Add(a, uint32(abS)+uint32(_consts[0])))
	if 0 < abT {
		goto gf
	}
	Fn224(m, h2)
	a = m.M
am:
	HH = HE + -1
	if HH != 0 {
		lJ = lJ + 4
		HE = HH
		goto ge
	}
gd:
	abU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if abU == 0 {
		goto a
	}
	m.Env.Free(m, HD)
	a = m.M
	goto a
an:
	Fn320(m, l0, oX, l2, l3)
	a = m.M
	abG = m.G5
	Hh = *(*int32)(unsafe.Add(a, uint32(abG)))
	if 1073741823 < Hh {
		goto a
	}
	abH = m.G5
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(abH))) = Hi
	if Hi != 0 {
		goto a
	}
	abI = m.G5
	m.Env.X_Py_Dealloc(m, abI)
	a = m.M
	goto a
ao:
	if fk == 0 {
		goto bY
	}
	GG = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < GG {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = GG + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = c + 20
	GH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = GH
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fi
	GI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = GI
	abf = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn410(m, b+80, abf)
	a = m.M
	abg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if abg != GI {
		goto gg
	}
	aod = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aod
	aoe = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aoe
	aof = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aof
	aog = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aog
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn411(m, b+560)
	a = m.M
	abh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lC = abh
bZ:
	abF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if abF == 0 {
		goto a
	}
	m.Env.Free(m, lC)
	a = m.M
	goto a
G:
	GB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bb == 0 {
		goto gh
	}
	GC = bb
	lv = GB
gi:
	abc = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(lv)))
	abd = *(*int32)(unsafe.Add(a, uint32(abc)+uint32(_consts[0])))
	if 0 < abd {
		goto gj
	}
	Fn224(m, hU)
	a = m.M
ap:
	GF = GC + -1
	if GF != 0 {
		GC = GF
		lv = lv + 4
		goto gi
	}
gh:
	abe = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if abe == 0 {
		goto a
	}
	m.Env.Free(m, GB)
	a = m.M
	goto a
H:
	an9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an9
	aoa = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aoa
	aob = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aob
	aoc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto G
aq:
	Fn320(m, l0, pQ, l2, l3)
	a = m.M
	aa9 = m.G22
	Gz = *(*int32)(unsafe.Add(a, uint32(aa9)))
	if 1073741823 < Gz {
		goto a
	}
	aba = m.G22
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(aba))) = GA
	if GA != 0 {
		goto a
	}
	abb = m.G22
	m.Env.X_Py_Dealloc(m, abb)
	a = m.M
	goto a
I:
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if be == 0 {
		goto gk
	}
	Gv = be
	lu = Gu
gl:
	aa6 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(lu)))
	aa7 = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[0])))
	if 0 < aa7 {
		goto gm
	}
	Fn224(m, hT)
	a = m.M
ar:
	Gy = Gv + -1
	if Gy != 0 {
		Gv = Gy
		lu = lu + 4
		goto gl
	}
gk:
	aa8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa8 == 0 {
		goto a
	}
	m.Env.Free(m, Gu)
	a = m.M
	goto a
J:
	an5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an5
	an6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an6
	an7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an7
	an8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto I
as:
	Fn320(m, l0, qw, l2, l3)
	a = m.M
	aa3 = m.G23
	Gs = *(*int32)(unsafe.Add(a, uint32(aa3)))
	if 1073741823 < Gs {
		goto a
	}
	aa4 = m.G23
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(aa4))) = Gt
	if Gt != 0 {
		goto a
	}
	aa5 = m.G23
	m.Env.X_Py_Dealloc(m, aa5)
	a = m.M
	goto a
at:
	if fw == 0 {
		goto b0
	}
	FR = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < FR {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = FR + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = c + 8
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = lo
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = lo
	FS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < FS {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = FS + 1
gn:
	hM = b + 88
	bP = lo
	lp = 0
	lq = aH
gp:
	Fn297(m, b+80, n)
	a = m.M
	FT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if FT == 2 {
		goto gq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	anL = *(*int64)(unsafe.Add(a, uint32(hM)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = anL
	anM = *(*int64)(unsafe.Add(a, uint32(hM)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = anM
	anN = *(*int64)(unsafe.Add(a, uint32(hM)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = anN
	anO = *(*int64)(unsafe.Add(a, uint32(hM)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = anO
	if FT&1 == 0 {
		goto gr
	}
	anP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = anP
	anQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anQ
	anR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = anR
	anS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = anS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
au:
	Gc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Gc {
		goto b1
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Gd
	if Gd != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b1:
	Fn411(m, b+560)
	a = m.M
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bP == 0 {
		goto gs
	}
	Gf = bP
	lr = Ge
gt:
	aaR = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(lr)))
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[0])))
	if 0 < aaS {
		goto gu
	}
	Fn224(m, hP)
	a = m.M
av:
	Gi = Gf + -1
	if Gi != 0 {
		Gf = Gi
		lr = lr + 4
		goto gt
	}
gs:
	aaT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aaT == 0 {
		goto a
	}
	m.Env.Free(m, Ge)
	a = m.M
	goto a
aw:
	Fn320(m, l0, qY, l2, l3)
	a = m.M
	FP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < FP {
		goto a
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = FQ
	if FQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto a
ax:
	Fn320(m, l0, Fu, l2, l3)
	a = m.M
	aaD = m.G14
	FN = *(*int32)(unsafe.Add(a, uint32(aaD)))
	if 1073741823 < FN {
		goto a
	}
	aaE = m.G14
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(aaE))) = FO
	if FO != 0 {
		goto a
	}
	aaF = m.G14
	m.Env.X_Py_Dealloc(m, aaF)
	a = m.M
	goto a
d:
	FF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < FF {
		goto b2
	}
	FG = FF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = FG
	if FG != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b2:
	FH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < FH {
		goto b3
	}
	FI = FH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = FI
	if FI != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b3:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+600))
	FJ = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < FJ {
		goto b4
	}
	FK = FJ + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = FK
	if FK != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
b4:
	FL = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < FL {
		goto a
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = FM
	if FM != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	goto a
b5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hK = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = re
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = rd
	if hK == 0 {
		goto ay
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Fx {
		goto ay
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = Fy
	if Fy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
ay:
	if hL == 0 {
		goto az
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Fz {
		goto az
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = FA
	if FA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
az:
	if eb == 0 {
		goto aA
	}
	FB = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < FB {
		goto aA
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = FC
	if FC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
aA:
	if ea == 0 {
		goto d
	}
	FD = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < FD {
		goto d
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = FE
	if FE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	goto d
gv:
	Fr = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dW = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Fs = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Fs {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = Fs + 1
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dW
	aaB = Fn318(m, Fr, l2, b+80)
	a = m.M
	Ft = aaB & 255
	if Ft != 39 {
		Fu = Ft
		goto gx
	}
	aaC = Fn319(m, Fr, l2)
	a = m.M
	Fu = aaC & 255
gx:
	Fv = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Fv {
		goto ax
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Fw
	if Fw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto ax
fr:
	hy = *(*int32)(unsafe.Add(a, uint32(l2)))
	D6 = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	ZR = m.G27
	if D6 == ZR {
		goto b6
	}
	ZS = m.G27
	ZT = m.Env.PyType_IsSubtype(m, D6, ZS)
	a = m.M
	if ZT != 0 {
		goto b6
	}
	ZU = m.G27
	eX = *(*int32)(unsafe.Add(a, uint32(ZU)))
	if 1073741823 < eX {
		goto aB
	}
	ZV = m.G27
	*(*int32)(unsafe.Add(a, uint32(ZV))) = eX + 1
	if eX == 1073741823 {
		goto aB
	}
	ZW = m.G27
	*(*int32)(unsafe.Add(a, uint32(ZW))) = eX
	if eX != 0 {
		goto aB
	}
	ZX = m.G27
	m.Env.X_Py_Dealloc(m, ZX)
	a = m.M
aB:
	ZY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ZZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn534(m, b+80, l3, ZY, ZZ, hy)
	a = m.M
	am4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if am4 != 1 {
		goto gy
	}
	am5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am5
	am6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am6
	am7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am7
	am8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fs:
	Fn588(m, b+80, l2)
	a = m.M
	Y9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y9 != 1 {
		goto gz
	}
	ama = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ama
	amb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = amb
	amc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = amc
	amd = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ft:
	Fn587(m, b+80, l2)
	a = m.M
	Yp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Yp != 1 {
		goto gA
	}
	alu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = alu
	alv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = alv
	alw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = alw
	alx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fu:
	Xu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Xu != 0 {
		goto gB
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if AL == 0 {
		goto gC
	}
	Xv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn583(m, b+560, Xv, kJ, AL)
	a = m.M
	Xw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if Xw == 0 {
		goto gD
	}
	akv = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = akv
	akw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = akw
	akx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = akx
	aky = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aky
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fv:
	Wg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Wh = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	Fn571(m, b+600, Wg, a0, Wh)
	a = m.M
	Wi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+600)))
	if Wi != 1 {
		goto gE
	}
	ajz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ajz
	ajA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajA
	ajB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajB
	ajC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ajC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fw:
	y1 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(y1)+uint32(_consts[1]))))
	if VI != 3 {
		goto gF
	}
	y4 = y1 + 511776
gG:
	y5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	y6 = *(*int32)(unsafe.Add(a, uint32(y4)))
	if y5 == y6 {
		goto b7
	}
	VN = m.Env.PyType_IsSubtype(m, y5, y6)
	a = m.M
	if VN != 0 {
		goto b7
	}
	y7 = m.G1
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(y7)+uint32(_consts[1]))))
	if VO != 3 {
		goto gH
	}
	za = y7 + 511776
gI:
	aZ = *(*int32)(unsafe.Add(a, uint32(za)))
	zb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < zb {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = zb + 1
gJ:
	VT = m.G1
	Fn534(m, b+80, l3, VT+42339, 3, D)
	a = m.M
	VU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if VU == 0 {
		goto gK
	}
	ajv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ajv
	ajw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajw
	ajx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajx
	ajy = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ajy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	zc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < zc {
		goto a
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = zd
	if zd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto a
fx:
	yG = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	Vn = int32(*(*uint8)(unsafe.Add(a, uint32(yG)+uint32(_consts[2]))))
	if Vn != 3 {
		goto gL
	}
	yI = yG + 513256
gM:
	yJ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	yK = *(*int32)(unsafe.Add(a, uint32(yI)))
	if yJ == yK {
		goto b8
	}
	Vs = m.Env.PyType_IsSubtype(m, yJ, yK)
	a = m.M
	if Vs != 0 {
		goto b8
	}
	yL = m.G1
	Vt = int32(*(*uint8)(unsafe.Add(a, uint32(yL)+uint32(_consts[2]))))
	if Vt != 3 {
		goto gN
	}
	yN = yL + 513256
gO:
	aY = *(*int32)(unsafe.Add(a, uint32(yN)))
	yO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yO {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = yO + 1
gP:
	Vy = m.G1
	Fn534(m, b+80, l3, Vy+43233, 14, bG)
	a = m.M
	Vz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Vz == 0 {
		goto gQ
	}
	ajr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ajr
	ajs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajs
	ajt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajt
	aju = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aju
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	yP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yP {
		goto a
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = yQ
	if yQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto a
fy:
	yu = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	du = *(*int32)(unsafe.Add(a, uint32(l2)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	yv = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < yv {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = yv + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dv
	Ve = Fn535(m, yu, l2, b+80, 33)
	a = m.M
	if Ve&255 != 2 {
		yw = 0
		goto gS
	}
	Vf = Fn319(m, yu, l2)
	a = m.M
	yw = base.B2i32(Vf&255 != 33)
gS:
	yx = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < yx {
		goto b9
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = yy
	if yy != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
b9:
	if yw != 0 {
		goto gT
	}
	Vg = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Vg != -2147483647 {
		goto gU
	}
	Fn392(m, b+480, l2)
	a = m.M
	Vh = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if Vh == 0 {
		goto gV
	}
	ajj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ajj
	ajk = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajk
	ajl = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajl
	ajm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ajm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fz:
	yo = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	Vb = *(*int32)(unsafe.Add(a, uint32(l2)))
	dt = *(*int32)(unsafe.Add(a, uint32(Vb)+4))
	yp = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < yp {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = yp + 1
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dt
	Vc = Fn318(m, yo, l2, b+80)
	a = m.M
	yq = Vc & 255
	if yq != 39 {
		yr = yq
		goto gX
	}
	Vd = Fn319(m, yo, l2)
	a = m.M
	yr = Vd & 255
gX:
	ys = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ys {
		goto ca
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = yt
	if yt != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
ca:
	Fn320(m, l0, yr, l2, l3)
	a = m.M
	goto a
fA:
	yk = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	U2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch U2 {
	default:
	case 1:
		goto gY
	case 2:
		goto gZ
	case 3:
		goto g0
	}
aC:
	U5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn567(m, b+80, U5, U6, ds)
	a = m.M
	U7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U7 == -1 {
		goto g1
	}
	gS = m.Env.Malloc(m, int32(12))
	a = m.M
	if gS == 0 {
		goto g2
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(gS)+8)) = U8
	aji = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(gS))) = aji
	yl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(yl)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = gS
	ym = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ym
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(yl)
	U9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U9 + 493424
	*(*int32)(unsafe.Add(a, uint32(l0))) = ym
	goto a
fB:
	yi = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	dr = *(*int32)(unsafe.Add(a, uint32(l2)))
	UZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch UZ {
	default:
	case 1:
		goto g3
	case 2:
		goto g4
	case 3:
		goto g5
	}
aD:
	bF = m.Env.PyObject_Str(m, dr)
	a = m.M
	if bF != 0 {
		goto g6
	}
	Fn239(m, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aje = *(*int64)(unsafe.Add(a, uint32(e9)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aje
	ajf = *(*int64)(unsafe.Add(a, uint32(e9)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajf
	ajg = *(*int64)(unsafe.Add(a, uint32(e9)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajg
	ajh = *(*int64)(unsafe.Add(a, uint32(e9)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ajh
	goto a
fC:
	UY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn522(m, l0, UY+8, l2, l3)
	a = m.M
	goto a
fD:
	Uz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+196)))
	if Uz != 0 {
		goto g7
	}
	UA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if UA != 0 {
		goto g8
	}
	UB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn452(m, l0, UB+8, l2, l3)
	a = m.M
	goto a
fE:
	Uy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn522(m, l0, Uy+8, l2, l3)
	a = m.M
	goto a
fF:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	xN = 1
	if uint32(xN) < uint32(eG) {
		goto g9
	}
	xO = xN
ha:
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(xO)
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kh
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kj = ki << 2
	kk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ki == kh {
		goto cb
	}
	aX = b + 568
	kl = kk
	xP = kj
hb:
	Ue = *(*int32)(unsafe.Add(a, uint32(kl)))
	Fn522(m, b+560, Ue+8, l2, l3)
	a = m.M
	Uf = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if Uf != 0 {
		goto hc
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(eG)
	Ug = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Ug
cc:
	Fn560(m, b+80)
	a = m.M
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if xZ == 0 {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = xZ
	goto a
fG:
	SI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	gv = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = Fn554(m, SI, gv)
	a = m.M
	if Q == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = Q
	SJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	SK = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn555(m, b+80, SJ, SK, b+600)
	a = m.M
	SL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if SL == 0 {
		goto he
	}
	aik = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aik
	ail = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ail
	aim = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aim
	ain = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ain
	wI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wI {
		goto L
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wJ
	if wJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	aiE = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aiE
	aiF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aiF
	aiG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aiG
	aiH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aiH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fH:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	Fn553(m, b+80, c+4, ab, Sx)
	a = m.M
	IG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aid = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if aid != 1 {
		goto hf
	}
	aie = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aie
	aif = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aif
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = IG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 13
	jX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jX + 55250
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jX + 55263
	Sn = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = b + 560
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b + 671
	if Sn != 2 {
		goto hg
	}
	So = m.G1
	jY = So + 604600
hh:
	wg = *(*int32)(unsafe.Add(a, uint32(l2)))
	gt = *(*int32)(unsafe.Add(a, uint32(jY)))
	if wg == gt {
		goto hi
	}
	wh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if wh == 0 {
		goto hj
	}
	Ss = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if Ss != 0 {
		goto hk
	}
	Fn452(m, l0, wh+8, l2, l3)
	a = m.M
	goto a
fJ:
	Sh = *(*int32)(unsafe.Add(a, uint32(l2)))
	Si = m.G28
	if Sh == Si {
		goto hl
	}
	de = m.Env.Malloc(m, int32(26))
	a = m.M
	if de == 0 {
		goto hm
	}
	gs = m.G1
	Sj = int32(*(*uint16)(unsafe.Add(a, uint32(gs)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(de)+24)) = uint16(Sj)
	ah3 = *(*int64)(unsafe.Add(a, uint32(gs)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(de)+16)) = ah3
	ah4 = *(*int64)(unsafe.Add(a, uint32(gs)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = ah4
	ah5 = *(*int64)(unsafe.Add(a, uint32(gs)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(de))) = ah5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 111669149696
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = -4294967270
	we = b + 80
	Fn548(m, l0+8, we)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, we)
	a = m.M
	goto a
fK:
	R2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	ez = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < eA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA + 1
	if eA == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aE:
	if ez == R2 {
		goto hn
	}
	R3 = m.G1
	Fn534(m, b+80, l3, R3+43846, 4, bB)
	a = m.M
	R4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R4 == 0 {
		goto ho
	}
	ahP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ahP
	ahQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ahQ
	ahR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ahR
	ahS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ahS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fL:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar == -1 {
		goto aF
	}
	RP = *(*int32)(unsafe.Add(a, uint32(ar)))
	da = RP
hp:
	if da == 0 {
		goto aF
	}
	if da <= -1 {
		goto hq
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if gr == da {
		goto hr
	}
	vE = gr
hs:
	*(*int32)(unsafe.Add(a, uint32(ar))) = vE
	if gr != da {
		da = gr
		goto hp
	}
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+12)))
	if RQ != 3 {
		goto aF
	}
	vF = *(*int32)(unsafe.Add(a, uint32(l2)))
	vG = 8
	vH = *(*int32)(unsafe.Add(a, uint32(c+vG)))
	if vH == -1 {
		goto ht
	}
	vI = vG
hu:
	vJ = vH + vI
	RR = Fn344(m, l3, vF, vJ)
	a = m.M
	if RR == 0 {
		goto hv
	}
	RS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	vK = RS + 1
	vL = 255
	if uint32(vK) < uint32(vL) {
		goto hw
	}
	jS = vL
hx:
	*(*uint8)(unsafe.Add(a, uint32(l3)+136)) = uint8(jS)
	if uint32(jS) < 50 {
		goto hy
	}
	jT = m.Env.Malloc(m, int32(8))
	a = m.M
	if jT == 0 {
		goto hz
	}
	RT = m.G1
	*(*int32)(unsafe.Add(a, uint32(jT))) = RT + 54767
	vM = 36
	jV = jT
hA:
	vN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(vN)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = jV
	vO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = vO
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(jV)+4)) = vM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vN
	*(*int32)(unsafe.Add(a, uint32(l0))) = vO
	RV = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = RV + 493680
hB:
	vQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = vQ + -1
	if vQ != 1 {
		goto a
	}
	Fn551(m, ar)
	a = m.M
	goto a
aG:
	if f1 == 0 {
		goto cd
	}
	tH = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < tH {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = tH + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = H
	tI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = tI
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P3 != tI {
		goto hC
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(an) <= uint32(t) {
		goto hD
	}
	f3 = 0
	P4 = m.G1
	f4 = P4 + 492992
	P5 = m.G0
	d = P5 - 32
	m.G0 = d
	if uint32(t) < uint32(f3) {
		goto hE
	}
	if uint32(t) < uint32(an) {
		goto hF
	}
	P6 = m.G2
	ih = base.I64_extend_i32_u(P6+32) << 32
	if uint32(f3) <= uint32(an) {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ih | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ih | base.I64_extend_i32_u(d+8)
	P7 = m.G1
	Fn217(m, P7+1206, d+16, f4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn320(m, l0, tB, l2, l3)
	a = m.M
	P0 = m.G16
	tF = *(*int32)(unsafe.Add(a, uint32(P0)))
	if 1073741823 < tF {
		goto a
	}
	P1 = m.G16
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(P1))) = tG
	if tG != 0 {
		goto a
	}
	P2 = m.G16
	m.Env.X_Py_Dealloc(m, P2)
	a = m.M
	goto a
hH:
	*(*int32)(unsafe.Add(a, uint32(f2))) = tx + 1
	goto aG
hI:
	Fn194(m, 4, fZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	tE = m.G1
	Fn217(m, tE+202154, 35, tE+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	PN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(PN)+87)))
	if PO&4 != 0 {
		goto hJ
	}
	PP = m.G16
	tr = *(*int32)(unsafe.Add(a, uint32(PP)))
	if 1073741823 < tr {
		goto hK
	}
	PQ = m.G16
	*(*int32)(unsafe.Add(a, uint32(PQ))) = tr + 1
hK:
	PR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	PS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn534(m, b+80, l3, PR, PS, e)
	a = m.M
	PT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if PT == 0 {
		goto hL
	}
	agK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = agK
	agL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = agL
	agM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = agM
	agN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = agN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	PU = m.G16
	ts = *(*int32)(unsafe.Add(a, uint32(PU)))
	if 1073741823 < ts {
		goto a
	}
	PV = m.G16
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(PV))) = tt
	if tt != 0 {
		goto a
	}
	PW = m.G16
	m.Env.X_Py_Dealloc(m, PW)
	a = m.M
	goto a
fN:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	td = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Pw = m.G24
	if td == Pw {
		goto ce
	}
	Px = m.G24
	Py = m.Env.PyType_IsSubtype(m, td, Px)
	a = m.M
	if Py != 0 {
		goto ce
	}
	Pz = m.G24
	te = *(*int32)(unsafe.Add(a, uint32(Pz)))
	if 1073741823 < te {
		goto hM
	}
	PA = m.G24
	*(*int32)(unsafe.Add(a, uint32(PA))) = te + 1
hM:
	PB = m.G1
	Fn534(m, b+80, l3, PB+53006, 7, bl)
	a = m.M
	PC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if PC == 0 {
		goto hN
	}
	agG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = agG
	agH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = agH
	agI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = agI
	agJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = agJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	PD = m.G24
	tf = *(*int32)(unsafe.Add(a, uint32(PD)))
	if 1073741823 < tf {
		goto a
	}
	PE = m.G24
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(PE))) = tg
	if tg != 0 {
		goto a
	}
	PF = m.G24
	m.Env.X_Py_Dealloc(m, PF)
	a = m.M
	goto a
fO:
	jh = *(*int32)(unsafe.Add(a, uint32(l2)))
	ta = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < ta {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = ta + 1
hO:
	Pv = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	*(*int32)(unsafe.Add(a, uint32(l3)+208)) = jh
	Fn532(m, l0, c+8, l2, l3)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	*(*int32)(unsafe.Add(a, uint32(l3)+208)) = Pv
	if fX == 0 {
		goto a
	}
	tb = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < tb {
		goto a
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = tc
	if tc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	goto a
fP:
	Ow = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	Fn549(m, b+80, Ow, iZ, rY)
	a = m.M
	Ox = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Ox != 1 {
		goto hP
	}
	afT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afT
	afU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afU
	afV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = afV
	afW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = afW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
hQ:
	rW = m.G1
	Ot = m.G0
	cF = Ot - 16
	m.G0 = cF
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(cF))) = rW + 51197
	Ou = m.G2
	rX = 8
	*(*int64)(unsafe.Add(a, uint32(cF)+8)) = base.I64_extend_i32_u(Ou+rX)<<32 | base.I64_extend_i32_u(cF)
	Ov = m.G1
	Fn217(m, Ov+3861, cF+rX, rW+495700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hR:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967294
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	rV = b + 80
	Fn548(m, l0+8, rV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, rV)
	a = m.M
	goto a
hS:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = -4294967294
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = -1
	rU = b + 600
	Fn548(m, l0+8, rU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, rU)
	a = m.M
	goto a
hT:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967294
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	rT = b + 80
	Fn548(m, l0+8, rT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, rT)
	a = m.M
	goto a
hU:
	Fn194(m, 4, ff)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hV:
	*(*int32)(unsafe.Add(a, uint32(fh))) = oT + 1
	goto al
hW:
	Fn194(m, 4, fj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hX:
	Fn194(m, 4, fm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	Fn194(m, 4, fq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hZ:
	base.Wasm_trap_unreachable()
	for {
	}
h0:
	afP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = afP
	afQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = afQ
	afR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = afR
	afS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = afS
	iY = m.G1
	Or = m.G0
	aa = Or - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(aa))) = iY + 475994
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = iY + 492800
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = b + 600
	rR = m.G2
	Iz = 32
	rS = 8
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = base.I64_extend_i32_u(rR+28)<<(uint(Iz)%64) | base.I64_extend_i32_u(aa+rS)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = base.I64_extend_i32_u(rR+rS)<<(uint(Iz)%64) | base.I64_extend_i32_u(aa)
	Os = m.G1
	Fn217(m, Os+3518, aa+16, iY+494848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h1:
	Oq = m.G1
	Fn225(m, b+608, Oq+42071, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h2:
	Fn194(m, 4, fu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h3:
	*(*int32)(unsafe.Add(a, uint32(fx))) = qU + 1
	goto at
fq:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	NK = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(NK)+87)))
	if NL&32 != 0 {
		goto h4
	}
	NM = m.G14
	q1 = *(*int32)(unsafe.Add(a, uint32(NM)))
	if 1073741823 < q1 {
		goto h5
	}
	NN = m.G14
	*(*int32)(unsafe.Add(a, uint32(NN))) = q1 + 1
h5:
	NO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn534(m, b+80, l3, NO, NP, aI)
	a = m.M
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if NQ == 0 {
		goto gv
	}
	afq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afq
	afr = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afr
	afs = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = afs
	aft = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	NR = m.G14
	q2 = *(*int32)(unsafe.Add(a, uint32(NR)))
	if 1073741823 < q2 {
		goto a
	}
	NS = m.G14
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(NS))) = q3
	if q3 != 0 {
		goto a
	}
	NT = m.G14
	m.Env.X_Py_Dealloc(m, NT)
	a = m.M
	goto a
fp:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ni = m.Env.PyIter_Check(m, n)
	a = m.M
	if 0 < Ni {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 15
	iM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iM + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iM + 43446
	Nj = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = b + 560
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b + 671
	if Nj != 2 {
		goto h7
	}
	Nk = m.G1
	qz = Nk + 604884
h8:
	aG = *(*int32)(unsafe.Add(a, uint32(qz)))
	qA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qA {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = qA + 1
h9:
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn534(m, b+80, l3, No+52888, 9, Np)
	a = m.M
	Nq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Nq == 0 {
		goto ia
	}
	afi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afi
	afj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afj
	afk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = afk
	afl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = afl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qB {
		goto a
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = qC
	if qC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto a
fo:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	pT = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	ME = m.G23
	if pT == ME {
		goto cf
	}
	MF = m.G23
	MG = m.Env.PyType_IsSubtype(m, pT, MF)
	a = m.M
	if MG != 0 {
		goto cf
	}
	MH = m.G23
	pU = *(*int32)(unsafe.Add(a, uint32(MH)))
	if 1073741823 < pU {
		goto ib
	}
	MI = m.G23
	*(*int32)(unsafe.Add(a, uint32(MI))) = pU + 1
ib:
	MJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	MK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn534(m, b+80, l3, MJ, MK, d8)
	a = m.M
	ML = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ML == 0 {
		goto ic
	}
	aeT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aeT
	aeU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aeU
	aeV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aeV
	aeW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aeW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	MM = m.G23
	pV = *(*int32)(unsafe.Add(a, uint32(MM)))
	if 1073741823 < pV {
		goto a
	}
	MN = m.G23
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(MN))) = pW
	if pW != 0 {
		goto a
	}
	MO = m.G23
	m.Env.X_Py_Dealloc(m, MO)
	a = m.M
	goto a
fn:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	pc = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	LR = m.G22
	if pc == LR {
		goto cg
	}
	LS = m.G22
	LT = m.Env.PyType_IsSubtype(m, pc, LS)
	a = m.M
	if LT != 0 {
		goto cg
	}
	LU = m.G22
	pd = *(*int32)(unsafe.Add(a, uint32(LU)))
	if 1073741823 < pd {
		goto id
	}
	LV = m.G22
	*(*int32)(unsafe.Add(a, uint32(LV))) = pd + 1
id:
	LW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	LX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn534(m, b+80, l3, LW, LX, a9)
	a = m.M
	LY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if LY == 0 {
		goto ie
	}
	aeu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aev
	aew = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aew
	aex = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aex
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	LZ = m.G22
	pe = *(*int32)(unsafe.Add(a, uint32(LZ)))
	if 1073741823 < pe {
		goto a
	}
	L0 = m.G22
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(L0))) = pf
	if pf != 0 {
		goto a
	}
	Ma = m.G22
	m.Env.X_Py_Dealloc(m, Ma)
	a = m.M
	goto a
fm:
	Fn540(m, b+80, l2)
	a = m.M
	LK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if LK != 1 {
		goto ig
	}
	ael = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ael
	aem = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aem
	aen = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aeo
	goto a
fl:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	Lw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(Lw)+87)))
	if Lx&2 != 0 {
		goto ih
	}
	Ly = m.G5
	oM = *(*int32)(unsafe.Add(a, uint32(Ly)))
	if 1073741823 < oM {
		goto ii
	}
	Lz = m.G5
	*(*int32)(unsafe.Add(a, uint32(Lz))) = oM + 1
ii:
	LA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	LB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn534(m, b+80, l3, LA, LB, l)
	a = m.M
	LC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if LC == 0 {
		goto ij
	}
	aeh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aeh
	aei = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aei
	aej = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aej
	aek = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aek
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	LD = m.G5
	oN = *(*int32)(unsafe.Add(a, uint32(LD)))
	if 1073741823 < oN {
		goto a
	}
	LE = m.G5
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(LE))) = oO
	if oO != 0 {
		goto a
	}
	LF = m.G5
	m.Env.X_Py_Dealloc(m, LF)
	a = m.M
	goto a
fk:
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ll = Fn340(m, cq)
	a = m.M
	if Ll != 0 {
		goto ik
	}
	Lm = m.G0
	s = Lm - 80
	m.G0 = s
	Fn450(m, s+8)
	a = m.M
	Ln = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if Ln != 1 {
		goto il
	}
	ad5 = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+72)) = ad5
	ad6 = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+64)) = ad6
	ad7 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = ad7
	ad8 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = ad8
	iq = m.G1
	Fn223(m, iq+206064, 33, s+48, iq+525636, iq+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn539(m, b+600, l2)
	a = m.M
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if K7 != 1 {
		goto im
	}
	K8 = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn534(m, b+80, l3, K8+52871, 4, or)
	a = m.M
	K9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K9 == 0 {
		goto in
	}
	adX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adX
	adY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adY
	adZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adZ
	ad0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	La = *(*int32)(unsafe.Add(a, uint32(b)+624))
	if La == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+632))
	io = *(*int32)(unsafe.Add(a, uint32(b)+628))
	if io == 0 {
		goto io
	}
	os = *(*int32)(unsafe.Add(a, uint32(co)))
	if os == 0 {
		goto ip
	}
	m.T0[os].(func(*base.Module, int32))(m, io)
	a = m.M
ip:
	Lb = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if Lb == 0 {
		goto a
	}
	m.Env.Free(m, io)
	a = m.M
	goto a
fi:
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn385(m, b+600, cl)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if KW != 1 {
		goto iq
	}
	KX = m.G1
	Fn534(m, b+80, l3, KX+52862, 9, cl)
	a = m.M
	KY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if KY != 0 {
		goto ir
	}
	oc = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	od = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < od {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = od + 1
is:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm
	KZ = Fn318(m, oc, l2, b+80)
	a = m.M
	oe = KZ & 255
	if oe != 39 {
		of = oe
		goto it
	}
	K0 = Fn319(m, oc, l2)
	a = m.M
	of = K0 & 255
it:
	og = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < og {
		goto ch
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = oh
	if oh != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ch:
	Fn320(m, l0, of, l2, l3)
	a = m.M
	Fn538(m, b+600)
	a = m.M
	goto a
fh:
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	KK = Fn338(m, cj)
	a = m.M
	if KK != 0 {
		goto iu
	}
	KL = m.G0
	r = KL - 80
	m.G0 = r
	Fn450(m, r+8)
	a = m.M
	KM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if KM != 1 {
		goto iv
	}
	adC = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+72)) = adC
	adD = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+64)) = adD
	adE = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = adE
	adF = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = adF
	im = m.G1
	Fn223(m, im+206064, 33, r+48, im+525636, im+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	Kr = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	Ks = int32(*(*uint8)(unsafe.Add(a, uint32(Kr)+87)))
	if Ks&8 != 0 {
		goto iw
	}
	Kt = m.G25
	nR = *(*int32)(unsafe.Add(a, uint32(Kt)))
	if 1073741823 < nR {
		goto ix
	}
	Ku = m.G25
	*(*int32)(unsafe.Add(a, uint32(Ku))) = nR + 1
ix:
	Kv = m.G1
	Fn534(m, b+80, l3, Kv+461677, 5, aB)
	a = m.M
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Kw == 0 {
		goto iy
	}
	adu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adu
	adv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adv
	adw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adw
	adx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Kx = m.G25
	nS = *(*int32)(unsafe.Add(a, uint32(Kx)))
	if 1073741823 < nS {
		goto a
	}
	Ky = m.G25
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(Ky))) = nT
	if nT != 0 {
		goto a
	}
	Kz = m.G25
	m.Env.X_Py_Dealloc(m, Kz)
	a = m.M
	goto a
ff:
	nC = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nD {
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = nD + 1
iz:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cg
	Kk = Fn535(m, nC, l2, b+80, 8)
	a = m.M
	nE = Kk & 255
	if nE != 2 {
		nG = nE
		goto iA
	}
	Kl = Fn319(m, nC, l2)
	a = m.M
	if Kl&254 == 8 {
		goto iB
	}
	nF = 2
iC:
	nG = nF
iA:
	nH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nH {
		goto ci
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = nI
	if nI != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ci:
	switch nG {
	default:
	case 1:
		goto iD
	case 2:
		goto iE
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= nJ {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = nJ + 1
iF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	goto a
fe:
	nr = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	ce = *(*int32)(unsafe.Add(a, uint32(il)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ns {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ns + 1
iG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ce
	Kf = Fn535(m, nr, l2, b+80, 7)
	a = m.M
	if Kf&255 != 2 {
		nt = 0
		goto iH
	}
	Kg = Fn319(m, nr, l2)
	a = m.M
	nt = base.B2i32(Kg&255 != 7)
iH:
	nu = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < nu {
		goto cj
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = nv
	if nv != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cj:
	if nt != 0 {
		goto iI
	}
	Fn320(m, l0, 7, l2, l3)
	a = m.M
	goto a
fd:
	ng = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ik = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nh {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = nh + 1
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	Ka = Fn535(m, ng, l2, b+80, 6)
	a = m.M
	if Ka&255 != 2 {
		ni = 0
		goto iK
	}
	Kb = Fn319(m, ng, l2)
	a = m.M
	ni = base.B2i32(Kb&255 != 6)
iK:
	nj = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nj {
		goto ck
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nk
	if nk != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ck:
	if ni != 0 {
		goto iL
	}
	Fn320(m, l0, 6, l2, l3)
	a = m.M
	goto a
fc:
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mY {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = mY + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	JY = Fn535(m, fd, l2, b+80, 4)
	a = m.M
	mZ = JY & 255
	if mZ != 2 {
		m1 = mZ
		goto iN
	}
	JZ = Fn319(m, fd, l2)
	a = m.M
	if JZ&254 == 4 {
		goto iO
	}
	m0 = 2
iP:
	m1 = m0
iN:
	m2 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < m2 {
		goto cl
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = m3
	if m3 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cl:
	switch m1 {
	default:
	case 1:
		goto iQ
	case 2:
		goto iR
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= m4 {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = m4 + 1
iS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA
	goto a
fb:
	mD = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mE {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = mE + 1
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b6
	JK = Fn535(m, mD, l2, b+600, 3)
	a = m.M
	mF = JK & 255
	if mF != 2 {
		mH = mF
		goto iU
	}
	JL = Fn319(m, mD, l2)
	a = m.M
	if JL&255 == 3 {
		goto iV
	}
	mG = 2
iW:
	mH = mG
iU:
	mI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mI {
		goto cm
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mJ
	if mJ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cm:
	switch mH {
	default:
	case 1:
		goto iX
	case 2:
		goto iY
	}
	mK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= mK {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = mK + 1
iZ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	goto a
fa:
	mh = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < mi {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = mi + 1
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	Jw = Fn535(m, mh, l2, b+80, 1)
	a = m.M
	mj = Jw & 255
	if mj != 2 {
		mm = mj
		goto i1
	}
	mk = 2
	Jx = Fn319(m, mh, l2)
	a = m.M
	if Jx&255 == mk {
		goto i2
	}
	ml = mk
i3:
	mm = ml
i1:
	mn = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < mn {
		goto cn
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = mo
	if mo != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cn:
	switch mm {
	default:
	case 1:
		goto i4
	case 2:
		goto i5
	}
	mp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741824 <= mp {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = mp + 1
i6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	goto a
e9:
	Jq = *(*int32)(unsafe.Add(a, uint32(l2)))
	Jr = m.G15
	if Jq == Jr {
		goto i7
	}
	Js = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn522(m, l0, Js+8, l2, l3)
	a = m.M
	goto a
e8:
	me = *(*int32)(unsafe.Add(a, uint32(l2)))
	Jk = m.G15
	if me == Jk {
		goto i8
	}
	Jl = m.G1
	Fn534(m, b+80, l3, Jl+203212, 4, me)
	a = m.M
	Jm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Jm == 0 {
		goto i9
	}
	ac3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac3
	ac4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac4
	ac5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac5
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e7:
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if Ja == 1 {
		goto E
	}
	Jb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+200)))
	if ma == 2 {
		goto ja
	}
	mb = ma
jb:
	if mb&1 == 0 {
		goto E
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Jd = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn533(m, b+80, Jc, Jd)
	a = m.M
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if Je != 1 {
		goto jc
	}
	acV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = acV
	acW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = acW
	acX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = acX
	acY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e6:
	I8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+64))
	c = I9 + 8
	goto e3
e5:
	Fn532(m, l0, c+8, l2, l3)
	a = m.M
	goto a
e4:
	Fn531(m, b+600, c+4, l2, l3)
	a = m.M
	IZ = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if IZ != 1 {
		goto jd
	}
	acN = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = acN
	acO = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = acP
	acQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = acQ
	I0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn530(m, b+80, b+560, I0, I1, l3)
	a = m.M
	I2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I2 == 0 {
		goto je
	}
	acR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = acR
	acS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = acS
	acT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = acT
	acU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
fR:
	lS = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	IW = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = *(*int32)(unsafe.Add(a, uint32(IW)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lT {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = lT + 1
jf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	IX = Fn318(m, lS, l2, b+80)
	a = m.M
	lU = IX & 255
	if lU != 39 {
		lV = lU
		goto jg
	}
	IY = Fn319(m, lS, l2)
	a = m.M
	lV = IY & 255
jg:
	lW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lW {
		goto co
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lX
	if lX != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
co:
	Fn320(m, l0, lV, l2, l3)
	a = m.M
	goto a
fQ:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+608))
	IU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	if IU != 0 {
		goto jh
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fa == 0 {
		goto hQ
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if bX == 0 {
		goto ad
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741824 <= lQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = lQ + 1
	goto ad
jh:
	IV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lR = 0
	ib = lR
	ic = lR
	id = IV
	goto C
je:
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	I5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(I5)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < l5 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = l5 + 1
ji:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	I6 = Fn318(m, l4, l2, b+80)
	a = m.M
	l6 = I6 & 255
	if l6 != 39 {
		l7 = l6
		goto jj
	}
	I7 = Fn319(m, l4, l2)
	a = m.M
	l7 = I7 & 255
jj:
	l8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < l8 {
		goto cp
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = l9
	if l9 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cp:
	Fn320(m, l0, l7, l2, l3)
	a = m.M
	goto a
jd:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+608))
	I3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	if I3 != 0 {
		goto jk
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if b0 == 0 {
		goto ag
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= lY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = lY + 1
	goto ag
jk:
	I4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lZ = 0
	h6 = lZ
	h7 = lZ
	h8 = I4
	goto D
ja:
	mb = Jb
	goto jb
jc:
	Jf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if Jf != 1 {
		goto E
	}
	Fn451(m, b+600, l2)
	a = m.M
	Jg = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if Jg == 1 {
		acZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = acZ
		ac0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac0
		ac1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac1
		ac2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac2
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if b2 == 0 {
		goto E
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	Ji = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = Ji
	Jj = *(*int32)(unsafe.Add(a, uint32(b2)+64))
	Fn452(m, l0, Jj+8, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = Jh
	mc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mc {
		goto a
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = md
	if md != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto a
i8:
	Jn = m.G15
	mf = *(*int32)(unsafe.Add(a, uint32(Jn)))
	if 1073741824 <= mf {
		goto jl
	}
	Jo = m.G15
	*(*int32)(unsafe.Add(a, uint32(Jo))) = mf + 1
jl:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Jp = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Jp
	goto a
i9:
	Fn333(m, l0, l2, l3)
	a = m.M
	goto a
i7:
	Jt = m.G15
	mg = *(*int32)(unsafe.Add(a, uint32(Jt)))
	if 1073741823 < mg {
		goto jm
	}
	Ju = m.G15
	*(*int32)(unsafe.Add(a, uint32(Ju))) = mg + 1
jm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Jv = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Jv
	goto a
i2:
	ml = 1
	goto i3
i5:
	JG = m.G1
	Fn534(m, b+80, l3, JG+203457, 3, ay)
	a = m.M
	JH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if JH != 0 {
		goto f0
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	my = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < my {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = my + 1
jn:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	JI = Fn318(m, mx, l2, b+80)
	a = m.M
	mz = JI & 255
	if mz != 39 {
		mA = mz
		goto jo
	}
	JJ = Fn319(m, mx, l2)
	a = m.M
	mA = JJ & 255
jo:
	mB = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < mB {
		goto cq
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = mC
	if mC != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cq:
	Fn320(m, l0, mA, l2, l3)
	a = m.M
	goto a
i4:
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if Jy == 1 {
		goto hR
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Jz != -2147483647 {
		goto jp
	}
	Fn346(m, b+80, ay)
	a = m.M
	lO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	JA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if JA != 0 {
		ac7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac7
		ac8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac8
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lO
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ij
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fb
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	if fb == -1 {
		goto jq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = fb
	Fn459(m, b+80, b+600)
	a = m.M
	if fb == 0 {
		goto jr
	}
	m.Env.Free(m, ij)
	a = m.M
jr:
	JD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if JD != 0 {
		goto js
	}
	JE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mw = JE
jt:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
jp:
	mq = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < mr {
		goto ju
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = mr + 1
ju:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	JB = Fn318(m, mq, l2, b+80)
	a = m.M
	ms = JB & 255
	if ms != 39 {
		mt = ms
		goto jv
	}
	JC = Fn319(m, mq, l2)
	a = m.M
	mt = JC & 255
jv:
	mu = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < mu {
		goto cr
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = mv
	if mv != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cr:
	Fn320(m, l0, mt, l2, l3)
	a = m.M
	goto a
jq:
	JF = Fn536(m, lO)
	a = m.M
	mw = JF
	goto jt
js:
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac9
	ada = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ada
	adb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adb
	adc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
iV:
	mG = 1
	goto iW
iY:
	JU = m.G1
	Fn534(m, b+600, l3, JU+205062, 4, az)
	a = m.M
	JV = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if JV != 0 {
		goto f1
	}
	mS = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mT {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = mT + 1
jw:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b8
	JW = Fn318(m, mS, l2, b+600)
	a = m.M
	mU = JW & 255
	if mU != 39 {
		mV = mU
		goto jx
	}
	JX = Fn319(m, mS, l2)
	a = m.M
	mV = JX & 255
jx:
	mW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mW {
		goto cs
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mX
	if mX != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cs:
	Fn320(m, l0, mV, l2, l3)
	a = m.M
	goto a
iX:
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if JM == 1 {
		goto hS
	}
	JN = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if JN != -2147483647 {
		goto jy
	}
	Fn314(m, b+80, az)
	a = m.M
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if JO != 0 {
		add = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = add
		ade = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ade
		adf = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adf
		adg = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adg
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	JS = m.G31
	JT = m.G19
	if JR != 0 {
		goto jz
	}
	fc = JS
jA:
	mR = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mR {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = mR + 1
jB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fc
	goto a
jy:
	mL = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	b7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mM {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = mM + 1
jC:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b7
	JP = Fn318(m, mL, l2, b+600)
	a = m.M
	mN = JP & 255
	if mN != 39 {
		mO = mN
		goto jD
	}
	JQ = Fn319(m, mL, l2)
	a = m.M
	mO = JQ & 255
jD:
	mP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mP {
		goto ct
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mQ
	if mQ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ct:
	Fn320(m, l0, mO, l2, l3)
	a = m.M
	goto a
jz:
	fc = JT
	goto jA
iO:
	m0 = 1
	goto iP
iR:
	J6 = m.G1
	Fn534(m, b+80, l3, J6+203292, 5, aA)
	a = m.M
	J7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J7 != 0 {
		goto f2
	}
	na = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nb {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = nb + 1
jE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	J8 = Fn318(m, na, l2, b+80)
	a = m.M
	nc = J8 & 255
	if nc != 39 {
		nd = nc
		goto jF
	}
	J9 = Fn319(m, na, l2)
	a = m.M
	nd = J9 & 255
jF:
	ne = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ne {
		goto cu
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nf
	if nf != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cu:
	Fn320(m, l0, nd, l2, l3)
	a = m.M
	goto a
iQ:
	J0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if J0 == 1 {
		goto hT
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if J1 != -2147483647 {
		goto jG
	}
	Fn353(m, b+80, aA)
	a = m.M
	IN = *(*float64)(unsafe.Add(a, uint32(b)+88))
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J2 != 0 {
		adh = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adh
		adi = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adi
		adj = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adj
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = IN
		goto a
	}
	J5 = Fn409(m, IN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J5
	goto a
jG:
	ca = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < m5 {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = m5 + 1
jH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	J3 = Fn318(m, fd, l2, b+80)
	a = m.M
	m6 = J3 & 255
	if m6 != 39 {
		m7 = m6
		goto jI
	}
	J4 = Fn319(m, fd, l2)
	a = m.M
	m7 = J4 & 255
jI:
	m8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < m8 {
		goto cv
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = m9
	if m9 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cv:
	Fn320(m, l0, m7, l2, l3)
	a = m.M
	goto a
iL:
	Kc = m.G1
	Fn534(m, b+80, l3, Kc+203044, 7, ik)
	a = m.M
	adk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if adk == 1 {
		adl = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adl
		adm = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adm
		adn = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adn
		ado = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ado
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cd = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nm {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = nm + 1
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	Kd = Fn318(m, nl, l2, b+80)
	a = m.M
	nn = Kd & 255
	if nn != 39 {
		no = nn
		goto jK
	}
	Ke = Fn319(m, nl, l2)
	a = m.M
	no = Ke & 255
jK:
	np = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < np {
		goto cw
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nq
	if nq != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cw:
	Fn320(m, l0, no, l2, l3)
	a = m.M
	goto a
iI:
	Kh = m.G1
	Fn534(m, b+80, l3, Kh+52843, 8, il)
	a = m.M
	adp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if adp == 1 {
		adq = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adq
		adr = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adr
		ads = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ads
		adt = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adt
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cf = *(*int32)(unsafe.Add(a, uint32(il)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < nx {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = nx + 1
jL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cf
	Ki = Fn318(m, nw, l2, b+80)
	a = m.M
	ny = Ki & 255
	if ny != 39 {
		nz = ny
		goto jM
	}
	Kj = Fn319(m, nw, l2)
	a = m.M
	nz = Kj & 255
jM:
	nA = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < nA {
		goto cx
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = nB
	if nB != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cx:
	Fn320(m, l0, nz, l2, l3)
	a = m.M
	goto a
iB:
	nF = 1
	goto iC
iE:
	Kn = m.G1
	Fn534(m, b+80, l3, Kn+52851, 3, G)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Ko != 0 {
		goto f6
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ch = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < nM {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = nM + 1
jN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	Kp = Fn318(m, nL, l2, b+80)
	a = m.M
	nN = Kp & 255
	if nN != 39 {
		nO = nN
		goto jO
	}
	Kq = Fn319(m, nL, l2)
	a = m.M
	nO = Kq & 255
jO:
	nP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < nP {
		goto cy
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = nQ
	if nQ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cy:
	Fn320(m, l0, nO, l2, l3)
	a = m.M
	goto a
iD:
	Km = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Km == -2147483647 {
		goto f3
	}
	nK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= nK {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = nK + 1
jP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	goto a
iy:
	nW = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ci = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < nX {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = nX + 1
jQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	KH = Fn318(m, nW, l2, b+80)
	a = m.M
	nY = KH & 255
	if nY != 39 {
		nZ = nY
		goto jR
	}
	KI = Fn319(m, nW, l2)
	a = m.M
	nZ = KI & 255
jR:
	n0 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < n0 {
		goto ah
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = n1
	if n1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	goto ah
iw:
	KA = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if KA != -2147483647 {
		goto jS
	}
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	KC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	Fn358(m, b+80, KB, aB+16, KC)
	a = m.M
	KD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if KD == 0 {
		goto jT
	}
	ady = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ady
	adz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adz
	adA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adA
	adB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adB
	goto a
jS:
	nV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= nV {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = nV + 1
jU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	goto a
jT:
	KE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	KF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	KG = Fn357(m, nU, KF)
	a = m.M
	if KE < 1 {
		goto jV
	}
	m.Env.Free(m, nU)
	a = m.M
jV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = KG
	goto a
jW:
	n6 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < n7 {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = n7 + 1
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	KT = Fn318(m, n6, l2, b+80)
	a = m.M
	n8 = KT & 255
	if n8 != 39 {
		n9 = n8
		goto jY
	}
	KU = Fn319(m, n6, l2)
	a = m.M
	n9 = KU & 255
jY:
	oa = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < oa {
		goto ai
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ob
	if ob != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto ai
iu:
	KQ = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if KQ != -2147483647 {
		goto jZ
	}
	Fn380(m, b+80, KJ, l2)
	a = m.M
	KR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if KR == 0 {
		goto j0
	}
	adK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adK
	adL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adL
	adM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adM
	adN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cz:
	KO = m.G1
	Fn534(m, b+80, l3, KO+52854, 8, cj)
	a = m.M
	KP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if KP == 0 {
		goto jW
	}
	adG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adG
	adH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adH
	adI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adI
	adJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < n3 {
		goto a
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = n4
	if n4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto a
j1:
	aC = *(*int32)(unsafe.Add(a, uint32(KN)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < n2 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = n2 + 1
	goto cz
iv:
	KN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.G0 = r + 80
	goto j1
jZ:
	n5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= n5 {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = n5 + 1
j2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cj
	goto a
j0:
	KS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = KS
	goto a
ir:
	adT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adT
	adU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adU
	adV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adV
	adW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn538(m, b+600)
	a = m.M
	goto a
iq:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+616)))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+604))
	K1 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if K1 != -2147483647 {
		goto j3
	}
	adO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(b)+572)) = uint8(in)
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = adO
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cn
	K2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+617)))
	*(*uint16)(unsafe.Add(a, uint32(b)+573)) = uint16(K2)
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+619)))
	*(*uint8)(unsafe.Add(a, uint32(b)+575)) = uint8(K3)
	Fn386(m, b+80, KV, b+560)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K4 != 0 {
		goto j4
	}
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K5
	goto a
j3:
	oi = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= oi {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = oi + 1
j5:
	oj = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = oj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cl
	ok = 255
	ol = 1
	if uint32(ol) < uint32(in&ok) {
		goto j6
	}
	om = oj
j7:
	switch om {
	case 0:
		goto a
	case 1:
		goto j8
	default:
	}
	on = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < on {
		goto a
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = oo
	if oo != 0 {
		goto a
	}
	goto bT
j4:
	adP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = adP
	adQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = adQ
	adR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = adR
	adS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = adS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j8:
	op = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < op {
		goto a
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = oq
	if oq == 0 {
		goto bT
	}
	goto a
j6:
	om = (in+-2)&ok + ol
	goto j7
j9:
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Lj
	goto a
in:
	ow = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cp = *(*int32)(unsafe.Add(a, uint32(or)+4))
	ox = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ox {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ox + 1
ka:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	Lh = Fn318(m, ow, l2, b+80)
	a = m.M
	oy = Lh & 255
	if oy != 39 {
		oz = oy
		goto kb
	}
	Li = Fn319(m, ow, l2)
	a = m.M
	oz = Li & 255
kb:
	oA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < oA {
		goto aj
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = oB
	if oB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto aj
kc:
	ip = *(*int32)(unsafe.Add(a, uint32(l2)))
	ov = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741824 <= ov {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = ov + 1
kd:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ip
	goto a
io:
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[0])))
	if 0 < Lg {
		goto ke
	}
	Fn224(m, co)
	a = m.M
	goto a
im:
	Lc = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Lc != -2147483647 {
		goto kc
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(b)+604))
	Fn382(m, b+80, K6, Ld)
	a = m.M
	Le = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Le == 0 {
		goto j9
	}
	ad1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad1
	ad2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad2
	ad3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad3
	ad4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ke:
	ot = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ot {
		goto a
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ou
	if ou != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto a
kf:
	oG = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < oH {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = oH + 1
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	Lu = Fn318(m, oG, l2, b+80)
	a = m.M
	oI = Lu & 255
	if oI != 39 {
		oJ = oI
		goto kh
	}
	Lv = Fn319(m, oG, l2)
	a = m.M
	oJ = Lv & 255
kh:
	oK = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < oK {
		goto ak
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = oL
	if oL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto ak
ik:
	Lr = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Lr != -2147483647 {
		goto ki
	}
	Fn384(m, b+80, Lk, l2)
	a = m.M
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Ls == 0 {
		goto kj
	}
	aed = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aed
	aee = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aee
	aef = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aef
	aeg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aeg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cA:
	Lp = m.G1
	Fn534(m, b+80, l3, Lp+51170, 4, cq)
	a = m.M
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Lq == 0 {
		goto kf
	}
	ad9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aea
	aeb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aeb
	aec = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aec
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < oD {
		goto a
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = oE
	if oE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto a
kk:
	aD = *(*int32)(unsafe.Add(a, uint32(Lo)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < oC {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = oC + 1
	goto cA
il:
	Lo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.G0 = s + 80
	goto kk
ki:
	oF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741824 <= oF {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = oF + 1
kl:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq
	goto a
kj:
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Lt
	goto a
ij:
	oU = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < oV {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = oV + 1
km:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	LI = Fn318(m, oU, l2, b+80)
	a = m.M
	oW = LI & 255
	if oW != 39 {
		oX = oW
		goto kn
	}
	LJ = Fn319(m, oU, l2)
	a = m.M
	oX = LJ & 255
kn:
	oY = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < oY {
		goto an
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = oZ
	if oZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	goto an
ih:
	fe = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1073741823 < uint32(fe) {
		goto c
	}
	ff = fe << 2
	if 2147483645 <= uint32(ff) {
		goto c
	}
	LG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ff != 0 {
		goto ko
	}
	oQ = 0
	oR = fe
	ir = 4
kp:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ir
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oQ
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if fh == oS {
		goto al
	}
	oT = *(*int32)(unsafe.Add(a, uint32(fh)))
	if oT < 1073741824 {
		goto hV
	}
	goto al
ko:
	oP = Fn252(m, ff, 4)
	a = m.M
	if oP == 0 {
		goto hU
	}
	LH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	oQ = fe
	oR = LH
	ir = oP
	goto kp
ig:
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o0 == 2 {
		goto kq
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 1073741823 < uint32(fi) {
		goto c
	}
	fj = fi << 2
	if 2147483645 <= uint32(fj) {
		goto c
	}
	LL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	LM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fj != 0 {
		goto kr
	}
	o2 = 0
	is = 4
ks:
	o3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o2
	fk = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if fl == o3 {
		goto ao
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(fl)))
	if !(o4 < 1073741824) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = o4 + 1
	goto ao
kq:
	LN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	LO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn534(m, b+80, l3, LN, LO, o5)
	a = m.M
	aep = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if aep != 1 {
		goto kt
	}
	aeq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aeq
	aer = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aer
	aes = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aes
	aet = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aet
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
kr:
	o1 = Fn252(m, fj, 4)
	a = m.M
	if o1 == 0 {
		goto hW
	}
	o2 = fi
	is = o1
	goto ks
kt:
	o6 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	ct = *(*int32)(unsafe.Add(a, uint32(o5)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < o7 {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = o7 + 1
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	LP = Fn318(m, o6, l2, b+80)
	a = m.M
	o8 = LP & 255
	if o8 != 39 {
		o9 = o8
		goto kv
	}
	LQ = Fn319(m, o6, l2)
	a = m.M
	o9 = LQ & 255
kv:
	pa = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < pa {
		goto cB
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = pb
	if pb != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cB:
	Fn320(m, l0, o9, l2, l3)
	a = m.M
	goto a
kw:
	MD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = MD
	goto a
ie:
	pN = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cw = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pO {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = pO + 1
kx:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	MB = Fn318(m, pN, l2, b+80)
	a = m.M
	pP = MB & 255
	if pP != 39 {
		pQ = pP
		goto ky
	}
	MC = Fn319(m, pN, l2)
	a = m.M
	pQ = MC & 255
ky:
	pR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pR {
		goto aq
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = pS
	if pS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	goto aq
cg:
	it = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if 1073741823 < uint32(it) {
		goto c
	}
	fm = it << 2
	if 2147483645 <= uint32(fm) {
		goto c
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fm != 0 {
		goto kz
	}
	ph = 0
	iu = 4
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iu
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pi {
		goto kB
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = pi + 1
kB:
	pj = 0
	ba = Fn365(m, a9)
	a = m.M
	bb = pj
	fn = pj
	pk = iu
kC:
	Fn297(m, b+80, ba)
	a = m.M
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch Mc {
	case 0:
		goto kD
	default:
	case 2:
		goto kE
	}
	aey = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aey
	aez = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aez
	aeA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aeA
	aeB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aeB
	iv = m.G1
	Md = m.G0
	W = Md - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(W))) = iv + 206343
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = iv + 525636
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = b + 600
	pl = m.G2
	Ix = 32
	pm = 8
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = base.I64_extend_i32_u(pl+28)<<(uint(Ix)%64) | base.I64_extend_i32_u(W+pm)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = base.I64_extend_i32_u(pl+pm)<<(uint(Ix)%64) | base.I64_extend_i32_u(W)
	Me = m.G1
	Fn217(m, Me+3518, W+16, iv+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kz:
	pg = Fn252(m, fm, 4)
	a = m.M
	if pg == 0 {
		goto hX
	}
	ph = it
	iu = pg
	goto kA
kF:
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Mt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb != Mt {
		iB = pk
		goto cC
	}
	fp = b + 44
	Mu = m.G0
	bc = Mu - 16
	m.G0 = bc
	iz = 4
	pH = *(*int32)(unsafe.Add(a, uint32(fp)))
	Mv = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	pI = pH << 1
	if uint32(iz) < uint32(pI) {
		goto kG
	}
	iA = iz
kH:
	pJ = 4
	Fn3040(m, bc+iz, pH, Mv, iA, pJ, pJ)
	a = m.M
	Mw = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if Mw != 1 {
		goto kI
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	My = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Fn257(m, Mx, My)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kE:
	px = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < px {
		goto cD
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = py
	if py != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cD:
	Mj = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Mj != -2147483647 {
		goto kJ
	}
	Mk = m.G1
	Fn368(m, b+80, b+44, Mk+518268)
	a = m.M
	Ml = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Ml == 0 {
		goto kw
	}
	aeG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aeG
	aeH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aeH
	aeI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aeI
	aeJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aeJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
kD:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = aE
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if Mf != 0 {
		goto kK
	}
	Fn452(m, b+80, Mb+8, b+560, l3)
	a = m.M
kL:
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Mi == 0 {
		goto kF
	}
	aeC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aeC
	aeD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aeD
	aeE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aeE
	aeF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aeF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pt {
		goto cE
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pu
	if pu != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cE:
	pv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pv {
		goto G
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pw
	if pw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto G
kK:
	pn = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cu = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	po = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < po {
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = po + 1
kM:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cu
	Mg = Fn318(m, pn, b+560, b+600)
	a = m.M
	pp = Mg & 255
	if pp != 39 {
		pq = pp
		goto kN
	}
	Mh = Fn319(m, pn, b+560)
	a = m.M
	pq = Mh & 255
kN:
	pr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pr {
		goto cF
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ps
	if ps != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cF:
	Fn320(m, b+80, pq, b+560, l3)
	a = m.M
	goto kL
kJ:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn541(m, b+80)
	a = m.M
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Mm == 1 {
		aeK = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = aeK
		aeL = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = aeL
		aeM = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = aeM
		aeN = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = aeN
		goto H
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bb == 0 {
		goto kO
	}
	ix = iw
	pz = fn
kP:
	Mn = *(*int32)(unsafe.Add(a, uint32(ix)))
	Mo = m.Env.PySet_Add(m, cv, Mn)
	a = m.M
	if -1 < Mo {
		goto kQ
	}
	Fn286(m, b+80)
	a = m.M
	aeO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if aeO != 1 {
		goto kR
	}
	aeP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aeP
	aeQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aeQ
	aeR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aeR
	aeS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aeS
kS:
	pA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pA {
		goto H
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = pB
	if pB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto H
cG:
	Mr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Mr == 0 {
		goto a
	}
	m.Env.Free(m, iw)
	a = m.M
	goto a
kO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cv
	goto cG
kT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cv
	pD = bb
	iy = iw
kU:
	Mp = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(iy)))
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[0])))
	if 0 < Mq {
		goto kV
	}
	Fn224(m, fo)
	a = m.M
aI:
	pG = pD + -1
	if pG != 0 {
		pD = pG
		iy = iy + 4
		goto kU
	}
	goto cG
kQ:
	pC = pz + -4
	if pC != 0 {
		ix = ix + 4
		pz = pC
		goto kP
	}
	goto kT
kR:
	Fn189(m, b+600)
	a = m.M
	goto kS
kV:
	pE = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < pE {
		goto aI
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = pF
	if pF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	goto aI
cC:
	*(*int32)(unsafe.Add(a, uint32(iB+fn))) = Ms
	pK = bb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pL {
		goto cH
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pM
	if pM != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cH:
	bb = pK
	fn = fn + 4
	pk = iB
	goto kC
kW:
	MA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iB = MA
	goto cC
kG:
	iA = pI
	goto kH
kI:
	Mz = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(fp))) = iA
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = Mz
	m.G0 = bc + 16
	goto kW
kX:
	Nh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Nh
	goto a
ic:
	qt = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cz = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	qu = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qu {
		goto kY
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = qu + 1
kY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cz
	Nf = Fn318(m, qt, l2, b+80)
	a = m.M
	qv = Nf & 255
	if qv != 39 {
		qw = qv
		goto kZ
	}
	Ng = Fn319(m, qt, l2)
	a = m.M
	qw = Ng & 255
kZ:
	qx = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < qx {
		goto as
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qy
	if qy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto as
cf:
	iC = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	if 1073741823 < uint32(iC) {
		goto c
	}
	fq = iC << 2
	if 2147483645 <= uint32(fq) {
		goto c
	}
	MP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iD = 0
	if fq == iD {
		pY = iD
		iE = 4
		goto k0
	}
	pX = Fn252(m, fq, 4)
	a = m.M
	if pX == 0 {
		goto hY
	}
	pY = iC
	iE = pX
k0:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pZ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pY
	bd = Fn370(m, d8)
	a = m.M
	be = pZ
	fr = iD
	p0 = iE
k1:
	Fn297(m, b+80, bd)
	a = m.M
	MQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch MQ {
	case 0:
		goto k2
	default:
	case 2:
		goto k3
	}
	aeX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aeX
	aeY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aeY
	aeZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aeZ
	ae0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae0
	iF = m.G1
	MR = m.G0
	X = MR - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(X))) = iF + 206377
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = iF + 525636
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b + 600
	p1 = m.G2
	Iy = 32
	p2 = 8
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = base.I64_extend_i32_u(p1+28)<<(uint(Iy)%64) | base.I64_extend_i32_u(X+p2)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = base.I64_extend_i32_u(p1+p2)<<(uint(Iy)%64) | base.I64_extend_i32_u(X)
	MS = m.G1
	Fn217(m, MS+3518, X+16, iF+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k4:
	M6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	M7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be != M7 {
		iL = p0
		goto cI
	}
	ft = b + 56
	M8 = m.G0
	bf = M8 - 16
	m.G0 = bf
	iJ = 4
	qn = *(*int32)(unsafe.Add(a, uint32(ft)))
	M9 = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	qo = qn << 1
	if uint32(iJ) < uint32(qo) {
		goto k5
	}
	iK = iJ
k6:
	qp = 4
	Fn3040(m, bf+iJ, qn, M9, iK, qp, qp)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if Na != 1 {
		goto k7
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	Nc = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn257(m, Nb, Nc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k3:
	qd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qd {
		goto cJ
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qe
	if qe != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cJ:
	MX = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if MX != -2147483647 {
		goto k8
	}
	MY = m.G1
	Fn368(m, b+80, b+56, MY+516220)
	a = m.M
	MZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if MZ == 0 {
		goto kX
	}
	ae5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae5
	ae6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae6
	ae7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae7
	ae8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k2:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = aF
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if MT != 0 {
		goto k9
	}
	Fn452(m, b+80, MP+8, b+560, l3)
	a = m.M
la:
	MW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if MW == 0 {
		goto k4
	}
	ae1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae1
	ae2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae2
	ae3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae3
	ae4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < p9 {
		goto cK
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qa
	if qa != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cK:
	qb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qb {
		goto I
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qc
	if qc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto I
k9:
	p3 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cx = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < p4 {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = p4 + 1
lb:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cx
	MU = Fn318(m, p3, b+560, b+600)
	a = m.M
	p5 = MU & 255
	if p5 != 39 {
		p6 = p5
		goto lc
	}
	MV = Fn319(m, p3, b+560)
	a = m.M
	p6 = MV & 255
lc:
	p7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < p7 {
		goto cL
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = p8
	if p8 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cL:
	Fn320(m, b+80, p6, b+560, l3)
	a = m.M
	goto la
k8:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn542(m, b+80)
	a = m.M
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if M0 == 1 {
		ae9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae9
		afa = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = afa
		afb = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = afb
		afc = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = afc
		goto J
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if be == 0 {
		goto ld
	}
	iH = iG
	qf = fr
le:
	M1 = *(*int32)(unsafe.Add(a, uint32(iH)))
	M2 = m.Env.PySet_Add(m, cy, M1)
	a = m.M
	if -1 < M2 {
		goto lf
	}
	Fn286(m, b+80)
	a = m.M
	afd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if afd != 1 {
		goto lg
	}
	afe = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = afe
	aff = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aff
	afg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = afg
	afh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = afh
lh:
	qg = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qg {
		goto J
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qh
	if qh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	goto J
cM:
	M5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if M5 == 0 {
		goto a
	}
	m.Env.Free(m, iG)
	a = m.M
	goto a
ld:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	goto cM
li:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	qj = be
	iI = iG
lj:
	M3 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(iI)))
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[0])))
	if 0 < M4 {
		goto lk
	}
	Fn224(m, fs)
	a = m.M
aJ:
	qm = qj + -1
	if qm != 0 {
		qj = qm
		iI = iI + 4
		goto lj
	}
	goto cM
lf:
	qi = qf + -4
	if qi != 0 {
		iH = iH + 4
		qf = qi
		goto le
	}
	goto li
lg:
	Fn189(m, b+600)
	a = m.M
	goto lh
lk:
	qk = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < qk {
		goto aJ
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ql
	if ql != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	goto aJ
cI:
	*(*int32)(unsafe.Add(a, uint32(iL+fr))) = M6
	qq = be + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qr {
		goto cN
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qs
	if qs != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cN:
	be = qq
	fr = fr + 4
	p0 = iL
	goto k1
ll:
	Ne = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iL = Ne
	goto cI
k5:
	iK = qo
	goto k6
k7:
	Nd = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(ft))) = iK
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = Nd
	m.G0 = bf + 16
	goto ll
ia:
	qV = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < qW {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = qW + 1
lm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	NI = Fn318(m, qV, l2, b+80)
	a = m.M
	qX = NI & 255
	if qX != 39 {
		qY = qX
		goto ln
	}
	NJ = Fn319(m, qV, l2)
	a = m.M
	qY = NJ & 255
ln:
	qZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < qZ {
		goto aw
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = q0
	if q0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	goto aw
h6:
	Nr = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Nr != -2147483647 {
		goto lo
	}
	Ns = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn372(m, b+80, n)
	a = m.M
	Nt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Nt != 0 {
		goto lp
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 1073741823 < uint32(iN) {
		goto c
	}
	fu = iN << 2
	if 2147483645 <= uint32(fu) {
		goto c
	}
	if fu != 0 {
		goto lq
	}
	qP = 0
	iR = 4
lr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qP
	aH = iR
k:
	fw = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	fx = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if fx == 0 {
		goto at
	}
	qU = *(*int32)(unsafe.Add(a, uint32(fx)))
	if qU < 1073741824 {
		goto h3
	}
	goto at
h7:
	Nl = m.G1
	Fn449(m, b+80, Nl+604880, b+600)
	a = m.M
	Nm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Nm != 0 {
		goto h0
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	qz = Nn
	goto h8
lp:
	qQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 17179869184
	bg = 4
	NE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if NE == qQ {
		aH = bg
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if iS == 0 {
		goto ls
	}
	qR = *(*int32)(unsafe.Add(a, uint32(cB)))
	if qR == 0 {
		goto lt
	}
	m.T0[qR].(func(*base.Module, int32))(m, iS)
	a = m.M
lt:
	NF = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if NF == 0 {
		aH = bg
		goto k
	}
	m.Env.Free(m, iS)
	a = m.M
	aH = bg
	goto k
lq:
	qO = Fn252(m, fu, 4)
	a = m.M
	if qO == 0 {
		goto h2
	}
	qP = iN
	iR = qO
	goto lr
lo:
	qD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iO = 0
	qE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qE == iO {
		qF = iO
		goto lu
	}
	Nu = Fn543(m, qE)
	a = m.M
	qF = Nu
lu:
	if qD == 0 {
		qG = iO
		goto lv
	}
	Nv = Fn543(m, qD)
	a = m.M
	qG = Nv
lv:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qH {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = qH + 1
lw:
	qI = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = qI + 1
	if qI <= -1 {
		goto hZ
	}
	Fn485(m, b+80, l3)
	a = m.M
	qJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = qJ
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = qG
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qF
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(qJ)
	qK = m.G1
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(qK)+uint32(_consts[9]))))
	if Nw != 3 {
		goto lx
	}
	qM = qK + 509860
ly:
	NB = *(*int32)(unsafe.Add(a, uint32(qM)))
	NC = m.G8
	Fn222(m, b+600, NC, NB)
	a = m.M
	ND = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ND != 1 {
		goto lz
	}
	afm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afm
	afn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afn
	afo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = afo
	afp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = afp
	Fn487(m, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
lx:
	Nx = m.G0
	qL = 16
	cA = Nx - qL
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = 0
	fv = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = fv + 511840
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = fv + 509804
	Ny = m.G2
	Fn196(m, b+600, fv+509820, Ny+55, fv+42071, 21, cA+4)
	a = m.M
	m.G0 = cA + qL
	Nz = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if Nz != 0 {
		goto h1
	}
	NA = *(*int32)(unsafe.Add(a, uint32(b)+604))
	qM = NA
	goto ly
lz:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+604))
	base.MemoryCopy(m, iQ+8, b+80, int32(248))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iQ
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(iQ)+256)) = qN
	*(*int32)(unsafe.Add(a, uint32(l0))) = qN
	goto a
ls:
	NG = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[0])))
	if !(0 < NH) {
		Fn224(m, cB)
		a = m.M
		aH = bg
		goto k
	}
	qS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qS {
		aH = bg
		goto k
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qT
	if qT != 0 {
		aH = bg
		goto k
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	aH = bg
	goto k
h4:
	NU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d9 = Fn544(m)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < q4 {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = q4 + 1
lA:
	q5 = 8
	q6 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = q6
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = q6
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aI
	NV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q7 = NV + q5
	q8 = aI
lB:
	NW = *(*int32)(unsafe.Add(a, uint32(b)+612))
	if NW == -1 {
		goto lC
	}
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iT
	NX = m.Env.PyDict_Next(m, q8, b+604, b+560, b+80)
	a = m.M
	if NX == iT {
		goto lD
	}
	NY = *(*int32)(unsafe.Add(a, uint32(b)+612))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = NY + -1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+560))
	q9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < q9 {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = q9 + 1
lE:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ra = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ra {
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ra + 1
lF:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
	NZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn545(m, b+80, NZ, N0, b+432, l3)
	a = m.M
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N1 == 0 {
		goto lG
	}
	afu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = afu
	afv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afv
	afw = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afw
	afx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = afx
	goto d
lH:
	rQ = m.G1
	Oo = m.G0
	aK = Oo - 32
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = rQ + 50908
	Op = 1
	*(*uint16)(unsafe.Add(a, uint32(aK)+28)) = uint16(Op)
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = rQ + 495620
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = aK + 12
	Fn2772(m, aK+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	rL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rL {
		goto cO
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = rM
	if rM != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cO:
	rN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rN {
		goto cP
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rO
	if rO != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cP:
	Om = *(*int32)(unsafe.Add(a, uint32(b)+608))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+600))
	On = *(*int32)(unsafe.Add(a, uint32(rP)+8))
	if Om == On {
		q8 = rP
		goto lB
	}
	goto lH
aK:
	fy = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = rd
	fz = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = re
	if fz == 0 {
		goto aL
	}
	rn = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < rn {
		goto aL
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = ro
	if ro != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
aL:
	if fy == 0 {
		goto aM
	}
	rp = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < rp {
		goto aM
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = rq
	if rq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
aM:
	iW = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ea
	iX = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = eb
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if Of != 0 {
		goto lI
	}
	Fn452(m, b+80, NU+q5, b+328, l3)
	a = m.M
lJ:
	Oi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Oi == 0 {
		goto lK
	}
	afG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afG
	afH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afH
	afI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = afI
	afJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = afJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fA = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = iX
	fB = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = iW
	if fA == 0 {
		goto aN
	}
	rx = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < rx {
		goto aN
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = ry
	if ry != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
aN:
	if fB == 0 {
		goto aO
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < rz {
		goto aO
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = rA
	if rA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
aO:
	Oj = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[0])))
	if 0 < Ok {
		goto lL
	}
	Fn224(m, bh)
	a = m.M
	goto d
lM:
	Oe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = Oe
	goto aK
lN:
	Od = m.G1
	Fn167(m, Od+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lC:
	rm = m.G1
	Ob = m.G0
	aJ = Ob - 32
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = rm + 50868
	Oc = 1
	*(*uint16)(unsafe.Add(a, uint32(aJ)+28)) = uint16(Oc)
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = rm + 495604
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = aJ + 12
	Fn2772(m, aJ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lG:
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N2 != 1 {
		goto r
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	rd = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	re = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	N3 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if N3 != -2147483647 {
		goto lO
	}
	Fn546(m, b+80, q7, b+432, l3)
	a = m.M
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N4 == 0 {
		goto lP
	}
	afy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = afy
	afz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afz
	afA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afA
	afB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = afB
	goto b5
lD:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+600))
	rb = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < rb {
		goto cQ
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = rc
	if rc != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d9
	goto a
lP:
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	rl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iV = m.Env.PyUnicode_FromStringAndSize(m, rl, Oa)
	a = m.M
	if iV == 0 {
		goto lN
	}
	if N9 < 1 {
		bh = iV
		goto aK
	}
	m.Env.Free(m, rl)
	a = m.M
	bh = iV
	goto aK
lO:
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if N5 != 0 {
		goto lQ
	}
	Fn452(m, b+80, q7, b+432, l3)
	a = m.M
lR:
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N8 == 0 {
		goto lM
	}
	afC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afC
	afD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afD
	afE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = afE
	afF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = afF
	goto b5
lQ:
	rf = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rg {
		goto lS
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = rg + 1
lS:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cD
	N6 = Fn318(m, rf, b+432, b+560)
	a = m.M
	rh = N6 & 255
	if rh != 39 {
		ri = rh
		goto lT
	}
	N7 = Fn319(m, rf, b+432)
	a = m.M
	ri = N7 & 255
lT:
	rj = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rj {
		goto cR
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rk
	if rk != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cR:
	Fn320(m, b+80, ri, b+432, l3)
	a = m.M
	goto lR
lI:
	rr = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	rs = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rs {
		goto lU
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = rs + 1
lU:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cE
	Og = Fn318(m, rr, b+328, b+560)
	a = m.M
	rt = Og & 255
	if rt != 39 {
		ru = rt
		goto lV
	}
	Oh = Fn319(m, rr, b+328)
	a = m.M
	ru = Oh & 255
lV:
	rv = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rv {
		goto cS
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rw
	if rw != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cS:
	Fn320(m, b+80, ru, b+328, l3)
	a = m.M
	goto lJ
lK:
	Ol = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn547(m, b+80, d9, bh, Ol)
	a = m.M
	afK = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if afK != 1 {
		goto lW
	}
	afL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afL
	afM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afM
	afN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = afN
	afO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = afO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fC = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = iX
	fD = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = iW
	if fC == 0 {
		goto aP
	}
	rD = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < rD {
		goto aP
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = rE
	if rE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
aP:
	if fD == 0 {
		goto d
	}
	rF = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < rF {
		goto d
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = rG
	if rG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
	goto d
lL:
	rB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rB {
		goto d
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = rC
	if rC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto d
lW:
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = iW
	fF = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = iX
	if fF == 0 {
		goto aQ
	}
	rH = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < rH {
		goto aQ
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = rI
	if rI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
aQ:
	if fE == 0 {
		goto r
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < rJ {
		goto r
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = rK
	if rK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	goto r
hP:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto lX
	}
	fG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1073741823 < uint32(fG) {
		goto c
	}
	fH = fG << 2
	if 2147483645 <= uint32(fH) {
		goto c
	}
	if fH != 0 {
		goto lY
	}
	r0 = 0
	cG = fG
	r1 = rY
	i0 = 4
lZ:
	aj = b + 568
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = i0
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = r0
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cG
	if r1&255 != 0 {
		goto l0
	}
l1:
	sb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= sb {
		goto l2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = sb + 1
l2:
	fI = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if fJ == 0 {
		goto cT
	}
	sc = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741824 <= sc {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = sc + 1
cT:
	if fI == 0 {
		goto cU
	}
	sd = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < sd {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = sd + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = c + 32
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 1
	se = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if se == i1 {
		jc = i1
		goto cV
	}
	OI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i2 = b + 96
	i3 = 0
	fK = i3
	O = i3
	fL = i3
	cI = i0
	ec = ax
	ed = ax
l3:
	if cG != fK {
		goto l4
	}
	aL = m.Env.Malloc(m, int32(47))
	a = m.M
	if aL == 0 {
		goto l5
	}
	cJ = m.G1
	af2 = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(aL)+39)) = af2
	af3 = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(aL)+32)) = af3
	af4 = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = af4
	af5 = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = af5
	af6 = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = af6
	af7 = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(aL))) = af7
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 201863462912
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = -4294967249
	OJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if OJ != 0 {
		goto l6
	}
	Fn422(m, b+80)
	a = m.M
M:
	Fn411(m, b+600)
	a = m.M
	sX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < sX {
		goto cW
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = sY
	if sY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cW:
	Pm = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Pm != -2147483647 {
		goto l7
	}
	Pn = m.G1
	Fn368(m, b+80, b+656, Pn+518236)
	a = m.M
	Po = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Po == 0 {
		goto cX
	}
	agv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = agv
	agw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = agw
	agx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = agx
	agy = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = agy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
aR:
	s8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s8 {
		goto a
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s9
	if s9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fU
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	agD = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = agD
	agE = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = agE
	agF = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = agF
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	if ei == 0 {
		goto l8
	}
	jg = s3
	s4 = ei
l9:
	Ps = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(jg)))
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[0])))
	if 0 < Pt {
		goto ma
	}
	Fn224(m, fW)
	a = m.M
aS:
	s7 = s4 + -1
	if s7 != 0 {
		jg = jg + 4
		s4 = s7
		goto l9
	}
l8:
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if Pu == 0 {
		goto aR
	}
	m.Env.Free(m, s3)
	a = m.M
	goto aR
mb:
	Fn194(m, 4, fH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l0:
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cG == r8 {
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r8
	OE = m.G2
	IA = base.I64_extend_i32_u(OE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = IA | base.I64_extend_i32_u(b+368)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = IA | base.I64_extend_i32_u(b+328)
	OF = m.G1
	Fn214(m, b+84, OF+718, b+600)
	a = m.M
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	sa = b + 80
	Fn548(m, b+560, sa)
	a = m.M
	OG = *(*int32)(unsafe.Add(a, uint32(b)+564))
	OH = *(*int32)(unsafe.Add(a, uint32(b)+560))
	Fn422(m, sa)
	a = m.M
	ei = r9
	fU = OG
	fV = OH
	goto N
lX:
	OA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	OB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn534(m, b+80, l3, OA, OB, iZ)
	a = m.M
	afX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if afX != 1 {
		goto mc
	}
	afY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = afY
	afZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = afZ
	af0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af0
	af1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
lY:
	rZ = Fn252(m, fH, 4)
	a = m.M
	if rZ == 0 {
		goto mb
	}
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	Oz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r0 = fG
	cG = Oz
	r1 = Oy
	i0 = rZ
	goto lZ
mc:
	r2 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cH = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < r3 {
		goto md
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = r3 + 1
md:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
	OC = Fn318(m, r2, l2, b+80)
	a = m.M
	r4 = OC & 255
	if r4 != 39 {
		r5 = r4
		goto me
	}
	OD = Fn319(m, r2, l2)
	a = m.M
	r5 = OD & 255
me:
	r6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < r6 {
		goto cY
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = r7
	if r7 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cY:
	Fn320(m, l0, r5, l2, l3)
	a = m.M
	goto a
o:
	Fn411(m, b+600)
	a = m.M
	s1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s1 {
		ei = aN
		fU = aO
		fV = aP
		goto N
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s2
	if s2 != 0 {
		ei = aN
		fU = aO
		fV = aP
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ei = aN
	fU = aO
	fV = aP
	goto N
cX:
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Pr
	sZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < sZ {
		goto a
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s0
	if s0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
mf:
	Fn194(m, 1, 45)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l5:
	Fn194(m, 1, 47)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	if uint32(cG) <= uint32(jc) {
		goto M
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g+jc<<2+16)))
	eg = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < eg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = eg + 1
	if eg == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = eg
	if eg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
aT:
	aM = m.Env.Malloc(m, int32(45))
	a = m.M
	if aM == 0 {
		goto mf
	}
	cP = m.G1
	agl = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(aM)+37)) = agl
	agm = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(aM)+32)) = agm
	agn = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = agn
	ago = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = ago
	agp = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = agp
	agq = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(aM))) = agq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 193273528320
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = -4294967251
	Pc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if Pc != 0 {
		goto mg
	}
	Fn422(m, b+80)
	a = m.M
	goto M
mh:
	jc = sT
	goto cV
l4:
	z = *(*int32)(unsafe.Add(a, uint32(g+fL+16)))
	sh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < sh {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = sh + 1
mi:
	Fn520(m, b+80, b+600, fK)
	a = m.M
	OT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if OT == 0 {
		goto mj
	}
	agc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(aj))) = agc
	agd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = agd
	age = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = age
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	si = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < si {
		aN = O
		aO = i7
		aP = i8
		goto o
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = sj
	if sj == 0 {
		sE = z
		sF = O
		sG = i7
		sH = i8
		goto cZ
	}
	aN = O
	aO = i7
	aP = i8
	goto o
l6:
	i4 = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	OK = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if i4 != OK {
		goto c0
	}
	fM = l3 + 144
	OL = m.G0
	bi = OL - 16
	m.G0 = bi
	i5 = 4
	sf = *(*int32)(unsafe.Add(a, uint32(fM)))
	OM = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	sg = sf << 1
	if uint32(i5) < uint32(sg) {
		goto mk
	}
	i6 = i5
ml:
	Fn259(m, bi+i5, sf, OM, i6, 4, 36)
	a = m.M
	ON = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if ON != 1 {
		goto mm
	}
	OO = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	OP = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn257(m, OO, OP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = i4 + 1
	OR = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ee = OR + i4*36
	af8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(ee))) = af8
	af9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(ee)+8)) = af9
	aga = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(ee)+16)) = aga
	agb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(ee)+24)) = agb
	OS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(ee)+32)) = OS
	goto M
mk:
	i6 = sg
	goto ml
mm:
	OQ = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(fM))) = i6
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = OQ
	m.G0 = bi + 16
	goto c0
p:
	sT = fK + 1
	sU = fL + 4
	if se<<2 != sU {
		fK = sT
		O = cL
		fL = sU
		cI = cM
		ec = cN
		ed = cO
		goto l3
	}
	goto mh
c1:
	m.Env.X_Py_Dealloc(m, sO)
	a = m.M
	cL = sP
	cM = sQ
	cN = sR
	cO = sS
	goto p
mn:
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = sk
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = sl
	if fR == 0 {
		goto aU
	}
	sK = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < sK {
		goto aU
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = sL
	if sL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
aU:
	if fQ == 0 {
		cL = ak
		cM = ef
		cN = al
		cO = am
		goto p
	}
	sM = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < sM {
		cL = ak
		cM = ef
		cN = al
		cO = am
		goto p
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = sN
	if sN != 0 {
		cL = ak
		cM = ef
		cN = al
		cO = am
		goto p
	}
	sO = fQ
	sP = ak
	sQ = ef
	sR = al
	sS = am
	goto c1
mo:
	sI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < sI {
		cL = O
		cM = cI
		cN = ec
		cO = ed
		goto p
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = sJ
	if sJ == 0 {
		sO = z
		sP = O
		sQ = cI
		sR = ec
		sS = ed
		goto c1
	}
	cL = O
	cM = cI
	cN = ec
	cO = ed
	goto p
cZ:
	m.Env.X_Py_Dealloc(m, sE)
	a = m.M
	aN = sF
	aO = sG
	aP = sH
	goto o
mj:
	OU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if OU != 1 {
		goto mo
	}
	OV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	sk = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	OW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = OW
	sl = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = OV
	OX = *(*int32)(unsafe.Add(a, uint32(OI+fL)))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = z
	sm = OX + 8
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = sm
	OY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if OY != 0 {
		goto mp
	}
	Fn452(m, b+80, sm, b+432, l3)
	a = m.M
mq:
	st = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if st != 1 {
		goto mr
	}
	agf = *(*int64)(unsafe.Add(a, uint32(i2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = agf
	agg = *(*int64)(unsafe.Add(a, uint32(i2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = agg
	agh = *(*int64)(unsafe.Add(a, uint32(i2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = agh
	O1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ak = O
	ef = cI
	al = O1
	am = O2
ms:
	sy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < sy {
		goto c2
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = sz
	if sz != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
c2:
	if st == 0 {
		goto mn
	}
	agi = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = agi
	agj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = agj
	agk = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(aj))) = agk
	fO = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = sk
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = sl
	if fP == 0 {
		goto aV
	}
	sA = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < sA {
		goto aV
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = sB
	if sB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
aV:
	if fO == 0 {
		aN = ak
		aO = al
		aP = am
		goto o
	}
	sC = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < sC {
		aN = ak
		aO = al
		aP = am
		goto o
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = sD
	if sD != 0 {
		aN = ak
		aO = al
		aP = am
		goto o
	}
	sE = fO
	sF = ak
	sG = al
	sH = am
	goto cZ
mp:
	sn = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	so = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < so {
		goto mt
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = so + 1
mt:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cK
	OZ = Fn318(m, sn, b+432, b+400)
	a = m.M
	sp = OZ & 255
	if sp != 39 {
		sq = sp
		goto mu
	}
	O0 = Fn319(m, sn, b+432)
	a = m.M
	sq = O0 & 255
mu:
	sr = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < sr {
		goto c3
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ss
	if ss != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
c3:
	Fn320(m, b+80, sq, b+432, l3)
	a = m.M
	goto mq
mr:
	O3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O4 = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if O != O4 {
		jb = cI
		goto c4
	}
	fN = b + 656
	O5 = m.G0
	bj = O5 - 16
	m.G0 = bj
	i9 = 4
	su = *(*int32)(unsafe.Add(a, uint32(fN)))
	O6 = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	sv = su << 1
	if uint32(i9) < uint32(sv) {
		goto mv
	}
	ja = i9
mw:
	sw = 4
	Fn3040(m, bj+i9, su, O6, ja, sw, sw)
	a = m.M
	O7 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if O7 != 1 {
		goto mx
	}
	O8 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	O9 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Fn257(m, O8, O9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(jb+O<<2))) = O3
	sx = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sx
	ak = sx
	ef = jb
	al = ec
	am = ed
	goto ms
my:
	Pb = *(*int32)(unsafe.Add(a, uint32(b)+660))
	jb = Pb
	goto c4
mv:
	ja = sv
	goto mw
mx:
	Pa = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(fN))) = ja
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = Pa
	m.G0 = bj + 16
	goto my
mg:
	jd = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	Pd = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if jd != Pd {
		goto c5
	}
	fT = l3 + 144
	Pe = m.G0
	bk = Pe - 16
	m.G0 = bk
	je = 4
	sV = *(*int32)(unsafe.Add(a, uint32(fT)))
	Pf = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	sW = sV << 1
	if uint32(je) < uint32(sW) {
		goto mz
	}
	jf = je
mA:
	Fn259(m, bk+je, sV, Pf, jf, 4, 36)
	a = m.M
	Pg = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if Pg != 1 {
		goto mB
	}
	Ph = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	Pi = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	Fn257(m, Ph, Pi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = jd + 1
	Pk = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	eh = Pk + jd*36
	agr = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(eh))) = agr
	ags = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(eh)+8)) = ags
	agt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(eh)+16)) = agt
	agu = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(eh)+24)) = agu
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(eh)+32)) = Pl
	goto M
mz:
	jf = sW
	goto mA
mB:
	Pj = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(fT))) = jf
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = Pj
	m.G0 = bk + 16
	goto c5
l7:
	Pp = m.G1
	Fn416(m, b+80, b+656, Pp+518252)
	a = m.M
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Pq == 0 {
		goto cX
	}
	agz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = agz
	agA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = agA
	agB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = agB
	agC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = agC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto aR
ma:
	s5 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < s5 {
		goto aS
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = s6
	if s6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	goto aS
hN:
	tj = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cQ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < tk {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = tk + 1
mC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	PI = Fn318(m, tj, l2, b+80)
	a = m.M
	tl = PI & 255
	if tl != 39 {
		tm = tl
		goto mD
	}
	PJ = Fn319(m, tj, l2)
	a = m.M
	tm = PJ & 255
mD:
	tn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < tn {
		goto c6
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = to
	if to != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
c6:
	Fn320(m, l0, tm, l2, l3)
	a = m.M
	PK = m.G24
	tp = *(*int32)(unsafe.Add(a, uint32(PK)))
	if 1073741823 < tp {
		goto a
	}
	PL = m.G24
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(PL))) = tq
	if tq != 0 {
		goto a
	}
	PM = m.G24
	m.Env.X_Py_Dealloc(m, PM)
	a = m.M
	goto a
ce:
	PG = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if PG == -2147483647 {
		th = b + 80
		Fn394(m, th, bl)
		a = m.M
		PH = Fn355(m, th)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = PH
		goto a
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ti {
		goto mE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ti + 1
mE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	goto a
hL:
	ty = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < tz {
		goto mF
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = tz + 1
mF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	PY = Fn318(m, ty, l2, b+80)
	a = m.M
	tA = PY & 255
	if tA != 39 {
		tB = tA
		goto mG
	}
	PZ = Fn319(m, ty, l2)
	a = m.M
	tB = PZ & 255
mG:
	tC = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < tC {
		goto aH
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = tD
	if tD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto aH
hJ:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1073741823 < uint32(fY) {
		goto c
	}
	fZ = fY << 2
	if 2147483645 <= uint32(fZ) {
		goto c
	}
	if fZ != 0 {
		goto mH
	}
	tv = 0
	H = fY
	f0 = 4
mI:
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = tv
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = H
	tw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < tw {
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = tw + 1
mJ:
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	f2 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if f2 == 0 {
		goto aG
	}
	tx = *(*int32)(unsafe.Add(a, uint32(f2)))
	if tx < 1073741824 {
		goto hH
	}
	goto aG
mH:
	tu = Fn252(m, fZ, 4)
	a = m.M
	if tu == 0 {
		goto hI
	}
	PX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	tv = fY
	H = PX
	f0 = tu
	goto mI
O:
	ahM = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ahM
	ahN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ahN
	ahO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ahO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	vz = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if ey == 0 {
		goto mK
	}
	jR = vz
	vA = ey
mL:
	RM = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(jR)))
	RN = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[0])))
	if 0 < RN {
		goto mM
	}
	Fn224(m, gq)
	a = m.M
aW:
	vD = vA + -1
	if vD != 0 {
		jR = jR + 4
		vA = vD
		goto mL
	}
mK:
	RO = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if RO == 0 {
		goto a
	}
	m.Env.Free(m, vz)
	a = m.M
	goto a
f:
	Fn411(m, b+560)
	a = m.M
	vx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < vx {
		ey = u
		gn = v
		gp = w
		goto O
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = vy
	if vy != 0 {
		ey = u
		gn = v
		gp = w
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ey = u
	gn = v
	gp = w
	goto O
P:
	RG = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if RG != -2147483647 {
		goto mN
	}
	RH = m.G1
	Fn368(m, b+80, b+644, RH+518300)
	a = m.M
	RI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if RI == 0 {
		goto c7
	}
	ahE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ahE
	ahF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ahF
	ahG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ahG
	ahH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ahH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
c8:
	if eq != 0 {
		goto mO
	}
	uw = 0
	es = uw
	jB = uw
	jC = ax
	jD = ax
c9:
	if uint32(eq) <= uint32(H) {
		goto da
	}
	aU = m.Env.Malloc(m, int32(41))
	a = m.M
	if aU == 0 {
		goto mP
	}
	c5 = m.G1
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(aU)+40)) = uint8(Q0)
	ahb = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(aU)+32)) = ahb
	ahc = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = ahc
	ahd = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = ahd
	ahe = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = ahe
	ahf = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(aU))) = ahf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = -4294967255
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if Q1 != 0 {
		goto mQ
	}
	Fn422(m, b+80)
	a = m.M
da:
	if uint32(H) <= uint32(es) {
		goto db
	}
	jH = b + 96
	gg = l3 + 144
	u1 = 0
	P = jB
	jI = eq
	jJ = es<<2 + e + 16
	u2 = H - es
	eu = jC
	ev = jD
mR:
	C = *(*int32)(unsafe.Add(a, uint32(jJ)))
	u3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < u3 {
		goto mS
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = u3 + 1
mS:
	if u1&1 != 0 {
		goto dc
	}
	bv = m.Env.Malloc(m, int32(39))
	a = m.M
	if bv == 0 {
		goto mT
	}
	ew = m.G1
	ahk = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(bv)+31)) = ahk
	ahl = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = ahl
	ahm = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = ahm
	ahn = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = ahn
	aho = *(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(bv))) = aho
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = -4294967257
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if Rb != 0 {
		goto mU
	}
	Fn422(m, b+80)
	a = m.M
dc:
	Fn520(m, b+80, b+560, jI)
	a = m.M
	Rl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Rl != 1 {
		goto mV
	}
	aht = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aht
	ahu = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ahu
	ahv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ahv
	jN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	u6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < u6 {
		gi = P
		gj = jN
		gk = jO
		goto aX
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = u7
	if u7 != 0 {
		gi = P
		gj = jN
		gk = jO
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	gi = P
	gj = jN
	gk = jO
aX:
	vl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < vl {
		goto dd
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = vm
	if vm != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dd:
	Fn411(m, b+560)
	a = m.M
	ey = gi
	gn = gj
	gp = gk
	goto O
mW:
	QB = m.G1
	QC = m.G0
	uv = 32
	aQ = QC - uv
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = an
	QD = m.G2
	IE = base.I64_extend_i32_u(QD+uv) << 32
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = IE | base.I64_extend_i32_u(aQ+8)
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = IE | base.I64_extend_i32_u(aQ+12)
	QE = m.G1
	Fn217(m, QE+1375, aQ+16, QB+492976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mX:
	if H == t {
		eq = H
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = t
	Qx = m.G2
	ID = base.I64_extend_i32_u(Qx+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ID | base.I64_extend_i32_u(b+368)
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ID | base.I64_extend_i32_u(b+328)
	Qy = m.G1
	us = b + 600
	Fn214(m, b+84, Qy+718, us)
	a = m.M
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ut
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	uu = b + 80
	Fn548(m, us, uu)
	a = m.M
	agX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = agX
	agY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = agY
	agZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = agZ
	Qz = *(*int32)(unsafe.Add(a, uint32(b)+604))
	QA = *(*int32)(unsafe.Add(a, uint32(b)+600))
	Fn422(m, uu)
	a = m.M
	u = ut
	v = Qz
	w = QA
	goto f
hD:
	if uint32(t) <= uint32(an) {
		goto mW
	}
	tJ = 0
	ji = H + 1
	tK = ji - t
	if uint32(ji) < uint32(tK) {
		goto mY
	}
	tL = tK
mZ:
	if uint32(t) < uint32(ji) {
		goto m0
	}
	tM = 0
m1:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tN = 2
	jk = jj + an<<(uint(tN)%32)
	jl = b + 96
	cS = 0
	I = tJ
	ej = jk + 4
	ek = 1
	el = jj
	em = tM
	bm = f0
	cT = ax
	cU = ax
Q:
	f5 = cS
	jm = e + 16 + cS<<2
	cV = ej
	tO = ek
	cW = el
	en = em
m2:
	if tO == 2 {
		tQ = cW
		goto de
	}
	tP = 1
	if cW == 0 {
		goto df
	}
	if cW == jk {
		goto df
	}
	bn = cV
	bo = tP
	bp = cW + 4
	jn = cW
	bq = en
dg:
	if H != f5 {
		goto m3
	}
m4:
	Fn411(m, b+560)
	a = m.M
	tR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < tR {
		goto P
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = tS
	if tS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto P
hC:
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if Qd == 1 {
		goto mX
	}
	eq = t
	goto c8
hG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ih | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ih | base.I64_extend_i32_u(d+8)
	Qc = m.G1
	Fn217(m, Qc+1881, d+16, f4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	Qa = m.G2
	IC = base.I64_extend_i32_u(Qa+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = IC | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = IC | base.I64_extend_i32_u(d+8)
	Qb = m.G1
	Fn217(m, Qb+1881, d+16, f4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	P8 = m.G2
	IB = base.I64_extend_i32_u(P8+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = IB | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = IB | base.I64_extend_i32_u(d+8)
	P9 = m.G1
	Fn217(m, P9+1824, d+16, f4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mY:
	tL = tJ
	goto mZ
m0:
	tM = tL
	goto m1
dh:
	m.Env.X_Py_Dealloc(m, un)
	a = m.M
	cS = eo
	I = uo
	ej = bn
	ek = bo
	el = bp
	em = bq
	bm = up
	cT = uq
	cU = ur
	goto Q
m5:
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = tX
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = tY
	if ga == 0 {
		goto aY
	}
	uj = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < uj {
		goto aY
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = uk
	if uk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
aY:
	if f9 == 0 {
		cS = eo
		I = ao
		ej = bn
		ek = bo
		el = bp
		em = bq
		bm = ep
		cT = ap
		cU = aq
		goto Q
	}
	ul = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < ul {
		cS = eo
		I = ao
		ej = bn
		ek = bo
		el = bp
		em = bq
		bm = ep
		cT = ap
		cU = aq
		goto Q
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = um
	if um != 0 {
		cS = eo
		I = ao
		ej = bn
		ek = bo
		el = bp
		em = bq
		bm = ep
		cT = ap
		cU = aq
		goto Q
	}
	un = f9
	uo = ao
	up = ep
	uq = ap
	ur = aq
	goto dh
m3:
	A = *(*int32)(unsafe.Add(a, uint32(jm)))
	tT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < tT {
		goto m6
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = tT + 1
m6:
	Fn520(m, b+80, b+560, f5)
	a = m.M
	Qe = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Qe != 1 {
		goto m7
	}
	agO = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = agO
	agP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = agP
	agQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = agQ
	jo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	tU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < tU {
		u = I
		v = jo
		w = jp
		goto f
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = tV
	if tV != 0 {
		u = I
		v = jo
		w = jp
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = I
	v = jo
	w = jp
	goto f
m8:
	bn = cV
	bo = tP
	bp = 0
	jn = jk
	bq = en + -1
	goto dg
de:
	if cV == jj+t<<(uint(tN)%32) {
		goto m4
	}
	bn = cV + 4
	bo = 2
	bp = tQ
	jn = cV
	bq = en
	goto dg
df:
	if en != 0 {
		goto m8
	}
	tQ = 0
	goto de
m7:
	tW = 1
	eo = f5 + tW
	Qf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Qf != tW {
		goto m9
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	tX = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Qh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = Qh
	tY = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = Qg
	Qi = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = A
	tZ = Qi + 8
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = tZ
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if Qj != 0 {
		goto na
	}
	Fn452(m, b+80, tZ, b+328, l3)
	a = m.M
nb:
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t6 != 1 {
		goto nc
	}
	agR = *(*int64)(unsafe.Add(a, uint32(jl)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = agR
	agS = *(*int64)(unsafe.Add(a, uint32(jl)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = agS
	agT = *(*int64)(unsafe.Add(a, uint32(jl)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = agT
	Qm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Qn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ao = I
	ep = bm
	ap = Qm
	aq = Qn
nd:
	ub = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ub {
		goto di
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = uc
	if uc != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
di:
	if t6 == 0 {
		goto m5
	}
	agU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = agU
	agV = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = agV
	agW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = agW
	f7 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = tX
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = tY
	if f8 == 0 {
		goto aZ
	}
	ud = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < ud {
		goto aZ
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = ue
	if ue != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
aZ:
	if f7 == 0 {
		u = ao
		v = ap
		w = aq
		goto f
	}
	uf = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < uf {
		u = ao
		v = ap
		w = aq
		goto f
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = ug
	if ug != 0 {
		u = ao
		v = ap
		w = aq
		goto f
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
	u = ao
	v = ap
	w = aq
	goto f
m9:
	uh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < uh {
		goto ne
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ui
	if ui == 0 {
		un = A
		uo = I
		up = bm
		uq = cT
		ur = cU
		goto dh
	}
ne:
	f5 = eo
	jm = jm + 4
	cV = bn
	tO = bo
	cW = bp
	en = bq
	goto m2
na:
	t0 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	t1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < t1 {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = t1 + 1
nf:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cX
	Qk = Fn318(m, t0, b+328, b+432)
	a = m.M
	t2 = Qk & 255
	if t2 != 39 {
		t3 = t2
		goto ng
	}
	Ql = Fn319(m, t0, b+328)
	a = m.M
	t3 = Ql & 255
ng:
	t4 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < t4 {
		goto dj
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = t5
	if t5 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dj:
	Fn320(m, b+80, t3, b+328, l3)
	a = m.M
	goto nb
nc:
	Qo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Qp = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if I != Qp {
		js = bm
		goto dk
	}
	f6 = b + 644
	Qq = m.G0
	br = Qq - 16
	m.G0 = br
	jq = 4
	t7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	Qr = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	t8 = t7 << 1
	if uint32(jq) < uint32(t8) {
		goto nh
	}
	jr = jq
ni:
	t9 = 4
	Fn3040(m, br+jq, t7, Qr, jr, t9, t9)
	a = m.M
	Qs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if Qs != 1 {
		goto nj
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(br)+8))
	Qu = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn257(m, Qt, Qu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(js+I<<2))) = Qo
	ua = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ua
	ao = ua
	ep = js
	ap = cT
	aq = cU
	goto nd
nk:
	Qw = *(*int32)(unsafe.Add(a, uint32(b)+648))
	js = Qw
	goto dk
nh:
	jr = t8
	goto ni
nj:
	Qv = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(f6))) = jr
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = Qv
	m.G0 = br + 16
	goto nk
mO:
	QF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jt = b + 96
	ux = 0
	gb = ux
	J = ux
	ju = e + 16
	jv = QF
	uy = eq << 2
	cY = f0
	cZ = ax
	c0 = ax
nl:
	if H != gb {
		goto nm
	}
	es = H
	jB = J
	jC = cZ
	jD = c0
	goto c9
nn:
	es = uX
	jB = aR
	jC = aS
	jD = aT
	goto c9
nm:
	B = *(*int32)(unsafe.Add(a, uint32(ju)))
	uz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < uz {
		goto no
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = uz + 1
no:
	Fn520(m, b+80, b+560, gb)
	a = m.M
	QG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if QG == 0 {
		goto np
	}
	ag0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag0
	ag1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag1
	ag2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag2
	jw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	uA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < uA {
		u = J
		v = jw
		w = jx
		goto f
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = uB
	if uB != 0 {
		u = J
		v = jw
		w = jx
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = J
	v = jw
	w = jx
	goto f
np:
	QH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if QH != 1 {
		goto nq
	}
	QI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag3 = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = QJ
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = QI
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ag3
	QK = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = QK + 44
	QL = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = B
	uC = QL + 8
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = uC
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if QM != 0 {
		goto nr
	}
	Fn452(m, b+80, uC, b+328, l3)
	a = m.M
ns:
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uJ != 1 {
		goto nt
	}
	ag4 = *(*int64)(unsafe.Add(a, uint32(jt)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag4
	ag5 = *(*int64)(unsafe.Add(a, uint32(jt)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag5
	ag6 = *(*int64)(unsafe.Add(a, uint32(jt)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag6
	QP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	QQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c2 = J
	er = cY
	c3 = QP
	c4 = QQ
nu:
	uO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < uO {
		goto dl
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = uP
	if uP != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
dl:
	if uJ == 0 {
		goto nv
	}
	ag7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag7
	ag8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag8
	ag9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag9
	Fn367(m, b+432)
	a = m.M
	u = c2
	v = c3
	w = c4
	goto f
l:
	uW = 4
	uX = gb + 1
	uY = uy + -4
	if uY != 0 {
		gb = uX
		J = aR
		ju = ju + uW
		jv = jv + uW
		uy = uY
		cY = bt
		cZ = aS
		c0 = aT
		goto nl
	}
	goto nn
nv:
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	aha = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = aha
	if ge == 0 {
		goto a0
	}
	uS = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < uS {
		goto a0
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = uT
	if uT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
a0:
	if gd == 0 {
		aR = c2
		bt = er
		aS = c3
		aT = c4
		goto l
	}
	uU = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < uU {
		aR = c2
		bt = er
		aS = c3
		aT = c4
		goto l
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = uV
	if uV != 0 {
		aR = c2
		bt = er
		aS = c3
		aT = c4
		goto l
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	aR = c2
	bt = er
	aS = c3
	aT = c4
	goto l
nq:
	uQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < uQ {
		aR = J
		bt = cY
		aS = cZ
		aT = c0
		goto l
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = uR
	if uR != 0 {
		aR = J
		bt = cY
		aS = cZ
		aT = c0
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aR = J
	bt = cY
	aS = cZ
	aT = c0
	goto l
nr:
	uD = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < uE {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = uE + 1
nw:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c1
	QN = Fn318(m, uD, b+328, b+400)
	a = m.M
	uF = QN & 255
	if uF != 39 {
		uG = uF
		goto nx
	}
	QO = Fn319(m, uD, b+328)
	a = m.M
	uG = QO & 255
nx:
	uH = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < uH {
		goto dm
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = uI
	if uI != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
dm:
	Fn320(m, b+80, uG, b+328, l3)
	a = m.M
	goto ns
nt:
	QR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	QS = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if J != QS {
		jA = cY
		goto dn
	}
	gc = b + 644
	QT = m.G0
	bs = QT - 16
	m.G0 = bs
	jy = 4
	uK = *(*int32)(unsafe.Add(a, uint32(gc)))
	QU = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	uL = uK << 1
	if uint32(jy) < uint32(uL) {
		goto ny
	}
	jz = jy
nz:
	uM = 4
	Fn3040(m, bs+jy, uK, QU, jz, uM, uM)
	a = m.M
	QV = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if QV != 1 {
		goto nA
	}
	QW = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	QX = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn257(m, QW, QX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(jA+J<<2))) = QR
	uN = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = uN
	c2 = uN
	er = jA
	c3 = cZ
	c4 = c0
	goto nu
nB:
	QZ = *(*int32)(unsafe.Add(a, uint32(b)+648))
	jA = QZ
	goto dn
ny:
	jz = uL
	goto nz
nA:
	QY = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(gc))) = jz
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = QY
	m.G0 = bs + 16
	goto nB
db:
	vv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < vv {
		goto do
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = vw
	if vw != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
do:
	Fn411(m, b+560)
	a = m.M
	goto P
mT:
	Fn194(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mP:
	Fn194(m, 1, 41)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mQ:
	jE = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	Q2 = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if jE != Q2 {
		goto dp
	}
	gf = l3 + 144
	Q3 = m.G0
	bu = Q3 - 16
	m.G0 = bu
	jF = 4
	uZ = *(*int32)(unsafe.Add(a, uint32(gf)))
	Q4 = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	u0 = uZ << 1
	if uint32(jF) < uint32(u0) {
		goto nC
	}
	jG = jF
nD:
	Fn259(m, bu+jF, uZ, Q4, jG, 4, 36)
	a = m.M
	Q5 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if Q5 != 1 {
		goto nE
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	Q7 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Fn257(m, Q6, Q7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = jE + 1
	Q9 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	et = Q9 + jE*36
	ahg = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(et))) = ahg
	ahh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(et)+8)) = ahh
	ahi = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(et)+16)) = ahi
	ahj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(et)+24)) = ahj
	Ra = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(et)+32)) = Ra
	goto da
nC:
	jG = u0
	goto nD
nE:
	Q8 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(gf))) = jG
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = Q8
	m.G0 = bu + 16
	goto dp
mU:
	jK = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	Rc = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if jK != Rc {
		goto dq
	}
	Rd = m.G0
	bw = Rd - 16
	m.G0 = bw
	jL = 4
	u4 = *(*int32)(unsafe.Add(a, uint32(gg)))
	Re = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	u5 = u4 << 1
	if uint32(jL) < uint32(u5) {
		goto nF
	}
	jM = jL
nG:
	Fn259(m, bw+jL, u4, Re, jM, 4, 36)
	a = m.M
	Rf = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if Rf != 1 {
		goto nH
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	Rh = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	Fn257(m, Rg, Rh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = jK + 1
	Rj = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	ex = Rj + jK*36
	ahp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(ex))) = ahp
	ahq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = ahq
	ahr = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(ex)+16)) = ahr
	ahs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(ex)+24)) = ahs
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(ex)+32)) = Rk
	goto dc
nF:
	jM = u5
	goto nG
nH:
	Ri = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(gg))) = jM
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = Ri
	m.G0 = bw + 16
	goto dq
m:
	vt = 1
	vu = u2 + -1
	if vu != 0 {
		u1 = vt
		P = by
		jI = jI + vt
		jJ = jJ + 4
		u2 = vu
		eu = bz
		ev = bA
		goto mR
	}
	goto db
nI:
	gl = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	gm = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	ahD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = ahD
	if gm == 0 {
		goto a1
	}
	vp = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < vp {
		goto a1
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = vq
	if vq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
a1:
	if gl == 0 {
		by = c7
		bz = c8
		bA = c9
		goto m
	}
	vr = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < vr {
		by = c7
		bz = c8
		bA = c9
		goto m
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = vs
	if vs != 0 {
		by = c7
		bz = c8
		bA = c9
		goto m
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	by = c7
	bz = c8
	bA = c9
	goto m
nJ:
	vn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < vn {
		by = P
		bz = eu
		bA = ev
		goto m
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = vo
	if vo != 0 {
		by = P
		bz = eu
		bA = ev
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	by = P
	bz = eu
	bA = ev
	goto m
mV:
	Rm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Rm != 1 {
		goto nJ
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ahw = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	Ro = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = Ro
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = Rn
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ahw
	Rp = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = Rp + 44
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l3
	Rq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Rq + 39392
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = C
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if Rr != 0 {
		goto nK
	}
	Rs = m.G1
	Fn452(m, b+80, Rs+39392, b+328, l3)
	a = m.M
nL:
	ve = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ve != 1 {
		goto nM
	}
	ahx = *(*int64)(unsafe.Add(a, uint32(jH)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ahx
	ahy = *(*int64)(unsafe.Add(a, uint32(jH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ahy
	ahz = *(*int64)(unsafe.Add(a, uint32(jH)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ahz
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c7 = P
	c8 = Rv
	c9 = Rw
nN:
	vj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < vj {
		goto dr
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = vk
	if vk != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
dr:
	if ve == 0 {
		goto nI
	}
	ahA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ahA
	ahB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ahB
	ahC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ahC
	Fn367(m, b+432)
	a = m.M
	gi = c7
	gj = c8
	gk = c9
	goto aX
nK:
	u8 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	u9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < u9 {
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = u9 + 1
nO:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c6
	Rt = Fn318(m, u8, b+328, b+400)
	a = m.M
	va = Rt & 255
	if va != 39 {
		vb = va
		goto nP
	}
	Ru = Fn319(m, u8, b+328)
	a = m.M
	vb = Ru & 255
nP:
	vc = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < vc {
		goto ds
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = vd
	if vd != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ds:
	Fn320(m, b+80, vb, b+328, l3)
	a = m.M
	goto nL
nM:
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if P != Ry {
		goto dt
	}
	gh = b + 644
	Rz = m.G0
	bx = Rz - 16
	m.G0 = bx
	jP = 4
	vf = *(*int32)(unsafe.Add(a, uint32(gh)))
	RA = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	vg = vf << 1
	if uint32(jP) < uint32(vg) {
		goto nQ
	}
	jQ = jP
nR:
	vh = 4
	Fn3040(m, bx+jP, vf, RA, jQ, vh, vh)
	a = m.M
	RB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if RB != 1 {
		goto nS
	}
	RC = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	RD = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Fn257(m, RC, RD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	RF = *(*int32)(unsafe.Add(a, uint32(b)+648))
	*(*int32)(unsafe.Add(a, uint32(RF+P<<2))) = Rx
	vi = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = vi
	c7 = vi
	c8 = eu
	c9 = ev
	goto nN
nQ:
	jQ = vg
	goto nR
nS:
	RE = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(gh))) = jQ
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = RE
	m.G0 = bx + 16
	goto dt
c7:
	RL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = RL
	goto a
mN:
	RJ = m.G1
	Fn416(m, b+80, b+644, RJ+518316)
	a = m.M
	RK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if RK == 0 {
		goto c7
	}
	ahI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ahI
	ahJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ahJ
	ahK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ahK
	ahL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ahL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
mM:
	vB = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < vB {
		goto aW
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = vC
	if vC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
	goto aW
aF:
	R0 = m.G1
	R1 = m.G1
	Fn296(m, R1+76355, 43, R0+494832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nT:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hz:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	RY = m.G1
	RZ = m.G1
	Fn217(m, RZ+69374, 41, RY+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hr:
	vE = da + 1
	goto hs
hy:
	RW = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	Fn452(m, l0, RW+8, l2, l3)
	a = m.M
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	RX = vP - base.B2i32(vP != 0)
	*(*uint8)(unsafe.Add(a, uint32(l3)+136)) = uint8(RX)
	Fn417(m, l3, vF, vJ)
	a = m.M
	goto hB
hv:
	jU = m.Env.Malloc(m, int32(8))
	a = m.M
	if jU == 0 {
		goto nT
	}
	RU = m.G1
	*(*int32)(unsafe.Add(a, uint32(jU))) = RU + 43110
	vM = 41
	jV = jU
	goto hA
ht:
	vI = 0
	goto hu
hw:
	jS = vK
	goto hx
hn:
	R7 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if R7 == -2147483647 {
		goto nU
	}
	vX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= vX {
		goto nV
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = vX + 1
nV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB
	goto a
ho:
	vR = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	db = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	vS = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < vS {
		goto nW
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = vS + 1
nW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	R5 = Fn318(m, vR, l2, b+80)
	a = m.M
	vT = R5 & 255
	if vT != 39 {
		vU = vT
		goto nX
	}
	R6 = Fn319(m, vR, l2)
	a = m.M
	vU = R6 & 255
nX:
	vV = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < vV {
		goto du
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = vW
	if vW != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
du:
	Fn320(m, l0, vU, l2, l3)
	a = m.M
	goto a
nU:
	jW = m.G1
	ahT = *(*int64)(unsafe.Add(a, uint32(jW)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ahT
	R8 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 671
	if R8 != 2 {
		goto nY
	}
	vY = jW + 511212
nZ:
	Sb = *(*int32)(unsafe.Add(a, uint32(vY)))
	bC = m.Env.PyObject_GetAttr(m, bB, Sb)
	a = m.M
	if bC != 0 {
		goto n0
	}
	Fn286(m, b+80)
	a = m.M
	ahU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if ahU != 1 {
		goto n1
	}
	ahV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ahV
	ahW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ahW
	ahX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ahX
	ahY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ahY
n2:
	ahZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ahZ
	ah0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah0
	ah1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah1
	ah2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
nY:
	R9 = m.G1
	Sa = Fn272(m, R9+511208, b+80)
	a = m.M
	vY = Sa
	goto nZ
n0:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bC
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if vZ == 0 {
		goto n3
	}
	Sc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if Sc != 0 {
		goto n4
	}
	Fn452(m, l0, vZ+8, b+560, l3)
	a = m.M
dv:
	wc = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < wc {
		goto a
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = wd
	if wd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto a
n1:
	Fn189(m, b+600)
	a = m.M
	goto n2
n3:
	v6 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dd = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < v7 {
		goto n5
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = v7 + 1
n5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dd
	Sf = Fn318(m, v6, b+560, b+80)
	a = m.M
	v8 = Sf & 255
	if v8 != 39 {
		v9 = v8
		goto n6
	}
	Sg = Fn319(m, v6, b+560)
	a = m.M
	v9 = Sg & 255
n6:
	wa = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < wa {
		goto dw
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = wb
	if wb != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
dw:
	Fn320(m, l0, v9, b+560, l3)
	a = m.M
	goto dv
n4:
	v0 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dc = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	v1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < v1 {
		goto n7
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = v1 + 1
n7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	Sd = Fn318(m, v0, b+560, b+80)
	a = m.M
	v2 = Sd & 255
	if v2 != 39 {
		v3 = v2
		goto n8
	}
	Se = Fn319(m, v0, b+560)
	a = m.M
	v3 = Se & 255
n8:
	v4 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < v4 {
		goto dx
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = v5
	if v5 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
dx:
	Fn320(m, l0, v3, b+560, l3)
	a = m.M
	goto dv
hm:
	Fn194(m, 1, 26)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	Sk = m.G28
	wf = *(*int32)(unsafe.Add(a, uint32(Sk)))
	if 1073741823 < wf {
		goto n9
	}
	Sl = m.G28
	*(*int32)(unsafe.Add(a, uint32(Sl))) = wf + 1
n9:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Sm = m.G28
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Sm
	goto a
oa:
	Fn194(m, 1, 27)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ob:
	ah9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah9
	aia = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aia
	aib = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aib
	aic = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aic
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
hg:
	Sp = m.G1
	Fn453(m, b+80, Sp+604596, b+600)
	a = m.M
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Sq != 0 {
		goto ob
	}
	Sr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jY = Sr
	goto hh
hj:
	dg = m.Env.Malloc(m, int32(27))
	a = m.M
	if dg == 0 {
		goto oa
	}
	gu = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(dg)+23)) = Sw
	ah6 = *(*int64)(unsafe.Add(a, uint32(gu)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(dg)+16)) = ah6
	ah7 = *(*int64)(unsafe.Add(a, uint32(gu)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = ah7
	ah8 = *(*int64)(unsafe.Add(a, uint32(gu)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(dg))) = ah8
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	IF = 115964116992
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = IF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(dg) | IF
	wq = b + 80
	Fn548(m, l0+8, wq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn422(m, wq)
	a = m.M
	goto a
hk:
	wk = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	df = *(*int32)(unsafe.Add(a, uint32(wg)+4))
	wl = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < wl {
		goto oc
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = wl + 1
oc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df
	Su = Fn318(m, wk, l2, b+80)
	a = m.M
	wm = Su & 255
	if wm != 39 {
		wn = wm
		goto od
	}
	Sv = Fn319(m, wk, l2)
	a = m.M
	wn = Sv & 255
od:
	wo = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < wo {
		goto dy
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = wp
	if wp != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
dy:
	Fn320(m, l0, wn, l2, l3)
	a = m.M
	goto a
hi:
	wi = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741824 <= wi {
		wj = gt
		goto oe
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = wi + 1
	St = *(*int32)(unsafe.Add(a, uint32(jY)))
	wj = St
oe:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = wj
	goto a
hf:
	switch wr {
	default:
	case 1:
		goto of
	case 2:
		goto og
	case 3:
		goto oh
	}
	SA = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if SA == -2147483647 {
		goto oi
	}
	wy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < wy {
		goto oj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = wy + 1
oj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	goto a
oi:
	SH = Fn536(m, IG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = SH
	goto a
ok:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eB
	goto a
oh:
	SC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	SD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn534(m, b+80, l3, SC, SD, ab)
	a = m.M
	SE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if SE != 0 {
		goto ol
	}
	wC = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	di = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	wD = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < wD {
		goto om
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = wD + 1
om:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	SF = Fn318(m, wC, l2, b+80)
	a = m.M
	wE = SF & 255
	if wE != 39 {
		wF = wE
		goto on
	}
	SG = Fn319(m, wC, l2)
	a = m.M
	wF = SG & 255
on:
	wG = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < wG {
		goto dz
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = wH
	if wH != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
dz:
	Fn320(m, l0, wF, l2, l3)
	a = m.M
	goto a
of:
	SB = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if SB == -2147483647 {
		goto ok
	}
	wz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < wz {
		goto oo
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = wz + 1
oo:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	wA = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < wA {
		goto a
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = wB
	if wB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	goto a
og:
	ws = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dh = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	wt = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < wt {
		goto op
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = wt + 1
op:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	Sy = Fn318(m, ws, l2, b+80)
	a = m.M
	wu = Sy & 255
	if wu != 39 {
		wv = wu
		goto oq
	}
	Sz = Fn319(m, ws, l2)
	a = m.M
	wv = Sz & 255
oq:
	ww = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ww {
		goto dA
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = wx
	if wx != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
dA:
	Fn320(m, l0, wv, l2, l3)
	a = m.M
	goto a
ol:
	aig = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aig
	aih = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aih
	aii = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aii
	aij = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aij
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	xM = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if xM == 0 {
		goto or
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = xM
	goto a
dB:
	Ua = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if Ua == 0 {
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+624))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+620))
	if kg == 0 {
		goto os
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if xJ == 0 {
		goto ot
	}
	m.T0[xJ].(func(*base.Module, int32))(m, kg)
	a = m.M
ot:
	Ub = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if Ub == 0 {
		goto h
	}
	m.Env.Free(m, kg)
	a = m.M
	goto h
ou:
	T6 = m.G1
	T7 = m.G0
	xI = 32
	aW = T7 - xI
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = wL
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = jZ
	T8 = m.G2
	II = base.I64_extend_i32_u(T8+xI) << 32
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = II | base.I64_extend_i32_u(aW+8)
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = II | base.I64_extend_i32_u(aW+12)
	T9 = m.G1
	Fn217(m, T9+1375, aW+16, T6+493392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ov:
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(eC)
	T5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = T5
	goto h
ow:
	xp = m.G1
	gC = b + 600
	Tu = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+28)))
	if Tu == 3 {
		goto ox
	}
	Tv = Fn615(m, gC)
	a = m.M
	ka = Tv
oy:
	Ty = *(*int32)(unsafe.Add(a, uint32(ka)))
	Tz = int32(*(*uint8)(unsafe.Add(a, uint32(xp)+uint32(_consts[39]))))
	if Tz != 3 {
		goto oz
	}
	xs = xp + 514284
oA:
	xt = *(*int32)(unsafe.Add(a, uint32(Ty)+4))
	xu = *(*int32)(unsafe.Add(a, uint32(xs)))
	if xt == xu {
		goto dC
	}
	TE = m.Env.PyType_IsSubtype(m, xt, xu)
	a = m.M
	if TE != 0 {
		goto dC
	}
	xv = m.G1
	TF = int32(*(*uint8)(unsafe.Add(a, uint32(xv)+uint32(_consts[39]))))
	if TF != 3 {
		goto oB
	}
	xx = xv + 514284
oC:
	gF = *(*int32)(unsafe.Add(a, uint32(xx)))
	eD = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < eD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = eD + 1
	if eD == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = eD
	if eD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4294967296
	TK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = TK + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 400
	TL = Fn438(m, b+600, b+432)
	a = m.M
	if TL != 0 {
		goto oD
	}
	aiI = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aiI
	xy = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = xy
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	xz = -1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = xz
	if xy == xz {
		goto oE
	}
	xA = 0
oF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xA
	TM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if TM != 0 {
		goto oG
	}
	Fn422(m, b+80)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	goto dB
dD:
	aiA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aiA
	aiB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aiB
	aiC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aiC
	aiD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aiD
	goto L
dE:
	if xo&255 == 0 {
		goto ow
	}
	goto dD
oH:
	Tt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	xo = Tt
	goto dE
oI:
	Fn561(m, b+80)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(j2)
	xo = j2
	goto dE
K:
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if wT != 0 {
		gw = wT
		goto oJ
	}
	Fn557(m, gv, l3)
	a = m.M
	SX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	gw = SX
oJ:
	j3 = gw & 255
	wU = 1
	if uint32(wU) < uint32(j3) {
		goto oK
	}
	wV = wU
oL:
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(wV)
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j4
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = j4
	wW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if wW == j4 {
		goto oM
	}
	SY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = b + 568
	wX = wW << 2
	j5 = SY
oN:
	SZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if SZ != 0 {
		goto oO
	}
	S0 = *(*int32)(unsafe.Add(a, uint32(j5)))
	Fn452(m, b+560, S0+8, l2, l3)
	a = m.M
oP:
	S3 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if S3 == 0 {
		goto oQ
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint32(gx) < 5 {
		goto oR
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w4 != gx {
		w5 = w4
		goto oS
	}
	Fn558(m, b+80)
	a = m.M
	S4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w5 = S4
oS:
	S5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gy = S5 + w5<<5
	ais = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(gy)+24)) = ais
	ait = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(gy)+16)) = ait
	aiu = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(gy)+8)) = aiu
	aiv = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(gy))) = aiv
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S6 + 1
oT:
	w8 = wX + -4
	if w8 != 0 {
		wX = w8
		j5 = j5 + 4
		goto oN
	}
oM:
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(gw)
	if j3 == 0 {
		goto oU
	}
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Tb = base.B2i32(4 < uint32(gA))
	if 4 < uint32(gA) {
		goto oV
	}
	w9 = b + 88
oW:
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 4 < uint32(gA) {
		goto oX
	}
	xa = gA
oY:
	Fn559(m, b+336, w9, xa)
	a = m.M
	Fn560(m, b+80)
	a = m.M
	goto L
he:
	wK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if wK == 0 {
		goto oZ
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(wK)))
	wL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(wL) <= uint32(jZ) {
		goto ou
	}
	SM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	wM = SM + jZ<<2
	wN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wN {
		goto dF
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wO
	if wO != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dF:
	SN = *(*int32)(unsafe.Add(a, uint32(wM)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	wP = 1
	if uint32(wP) < uint32(eC) {
		goto o0
	}
	wQ = wP
o1:
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(wQ)
	Fn522(m, b+80, SN+8, l2, l3)
	a = m.M
	SO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if SO == 0 {
		goto ov
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(eC)
	aio = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aio
	aip = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aip
	aiq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aiq
	air = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = air
	if eC != 0 {
		goto dD
	}
	SP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	SQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j0 = SQ
	j1 = SP << 2
o2:
	if j1 == 0 {
		goto oH
	}
	SR = *(*int32)(unsafe.Add(a, uint32(j0)))
	SS = Fn556(m, SR+8)
	a = m.M
	if SS == 0 {
		j0 = j0 + 4
		j1 = j1 + -4
		goto o2
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	ST = *(*int32)(unsafe.Add(a, uint32(wM)))
	SU = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(SU)
	Fn522(m, b+80, ST+8, l2, l3)
	a = m.M
	SV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if SV != 0 {
		goto oI
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(j2)
	SW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = SW
	goto dB
oZ:
	wR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wR {
		goto K
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wS
	if wS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto K
o0:
	wQ = eC
	goto o1
oK:
	wV = j3
	goto oL
dG:
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(xn)
	Fn560(m, b+80)
	a = m.M
	goto h
oQ:
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Ts
	xn = gw
	goto dG
oO:
	wY = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dj = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < wZ {
		goto o3
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = wZ + 1
o3:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = dj
	S1 = Fn318(m, wY, l2, b+600)
	a = m.M
	w0 = S1 & 255
	if w0 != 39 {
		w1 = w0
		goto o4
	}
	S2 = Fn319(m, wY, l2)
	a = m.M
	w1 = S2 & 255
o4:
	w2 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < w2 {
		goto dH
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = w3
	if w3 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
dH:
	Fn320(m, b+560, w1, l2, l3)
	a = m.M
	goto oP
oR:
	if gx != 4 {
		w6 = gx
		w7 = b + 88
		j6 = b + 216
		goto o5
	}
	Fn558(m, b+80)
	a = m.M
	S7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	S8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w6 = S7
	w7 = S8
	j6 = b + 80 | 4
o5:
	gz = w7 + w6<<5
	aiw = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(gz)+24)) = aiw
	aix = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(gz)+16)) = aix
	aiy = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(gz)+8)) = aiy
	aiz = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(gz))) = aiz
	S9 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = S9 + 1
	goto oT
oU:
	Td = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Te = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j7 = Td << 2
	j8 = Te
o6:
	if j7 == 0 {
		goto dI
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(j8)))
	Tg = Fn556(m, Tf+8)
	a = m.M
	if Tg == 0 {
		j7 = j7 + -4
		j8 = j8 + 4
		goto o6
	}
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	Th = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(Th)
	xc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if xc == 0 {
		goto dJ
	}
	Ti = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j9 = Ti
	xd = xc << 2
o7:
	Tj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if Tj != 0 {
		goto o8
	}
	Tk = *(*int32)(unsafe.Add(a, uint32(j9)))
	Fn452(m, b+600, Tk+8, l2, l3)
	a = m.M
o9:
	Tn = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if Tn != 0 {
		goto pa
	}
	To = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = To
	xn = xb
	goto dG
oV:
	w9 = Ta
	goto oW
oX:
	xa = Tc
	goto oY
dI:
	Tp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Tq = base.B2i32(4 < uint32(gB))
	if 4 < uint32(gB) {
		goto pb
	}
	xl = b + 88
pc:
	Tr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 4 < uint32(gB) {
		goto pd
	}
	xm = gB
pe:
	Fn562(m, l3, xl, xm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	Fn560(m, b+80)
	a = m.M
	goto h
dJ:
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(xb)
	goto dI
o8:
	xe = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dk = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < xf {
		goto pf
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = xf + 1
pf:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dk
	Tl = Fn318(m, xe, l2, b+432)
	a = m.M
	xg = Tl & 255
	if xg != 39 {
		xh = xg
		goto pg
	}
	Tm = Fn319(m, xe, l2)
	a = m.M
	xh = Tm & 255
pg:
	xi = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < xi {
		goto dK
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = xj
	if xj != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
dK:
	Fn320(m, b+600, xh, l2, l3)
	a = m.M
	goto o9
pa:
	Fn561(m, b+600)
	a = m.M
	xk = xd + -4
	if xk != 0 {
		j9 = j9 + 4
		xd = xk
		goto o7
	}
	goto dJ
pb:
	xl = Tp
	goto pc
pd:
	xm = Tr
	goto pe
ox:
	Tw = *(*int32)(unsafe.Add(a, uint32(gC)+16))
	if Tw != 1 {
		goto ph
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(gC)+20))
	if Tx == 0 {
		ka = b + 624
		goto oy
	}
ph:
	xq = m.G1
	Fn296(m, xq+211340, 40, xq+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oD:
	kf = m.G1
	T3 = m.G0
	ac = T3 - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(ac))) = kf + 461977
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = kf + 495508
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b + 671
	xG = m.G2
	IH = 32
	xH = 8
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = base.I64_extend_i32_u(xG+28)<<(uint(IH)%64) | base.I64_extend_i32_u(ac+xH)
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = base.I64_extend_i32_u(xG+xH)<<(uint(IH)%64) | base.I64_extend_i32_u(ac)
	T4 = m.G1
	Fn217(m, T4+3518, ac+16, kf+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pi:
	T2 = m.G1
	Fn225(m, b+88, T2+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
pj:
	T1 = m.G1
	Fn225(m, b+88, T1+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
oz:
	TA = m.G0
	xr = 16
	dl = TA - xr
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = 0
	gD = m.G1
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = gD + 514988
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = gD + 68004
	TB = m.G2
	Fn196(m, b+80, gD+514244, TB+20, gD+41898, 36, dl+4)
	a = m.M
	m.G0 = dl + xr
	TC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if TC != 0 {
		goto pj
	}
	TD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xs = TD
	goto oA
dC:
	dn = l3 + 144
	do = *(*int32)(unsafe.Add(a, uint32(ka)))
	xD = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < xD {
		goto pk
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = xD + 1
pk:
	bE = b + 80
	Fn526(m, bE, do+36)
	a = m.M
	TW = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+12)))
	if TW != 0 {
		goto pl
	}
	Fn422(m, bE)
	a = m.M
pm:
	xE = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < xE {
		goto R
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = xF
	if xF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto R
oB:
	TG = m.G0
	xw = 16
	dm = TG - xw
	m.G0 = dm
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = 0
	gE = m.G1
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = gE + 514988
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = gE + 68004
	TH = m.G2
	Fn196(m, b+80, gE+514244, TH+20, gE+41898, 36, dm+4)
	a = m.M
	m.G0 = dm + xw
	TI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if TI != 0 {
		goto pi
	}
	TJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xx = TJ
	goto oC
oE:
	xA = 2
	goto oF
oG:
	kb = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	TN = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if kb != TN {
		goto dL
	}
	gG = l3 + 144
	TO = m.G0
	bD = TO - 16
	m.G0 = bD
	kc = 4
	xB = *(*int32)(unsafe.Add(a, uint32(gG)))
	TP = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	xC = xB << 1
	if uint32(kc) < uint32(xC) {
		goto pn
	}
	kd = kc
po:
	Fn259(m, bD+kc, xB, TP, kd, 4, 36)
	a = m.M
	TQ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if TQ != 1 {
		goto pp
	}
	TR = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	TS = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Fn257(m, TR, TS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = kb + 1
	TU = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	eE = TU + kb*36
	aiJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(eE))) = aiJ
	aiK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(eE)+8)) = aiK
	aiL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(eE)+16)) = aiL
	aiM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(eE)+24)) = aiM
	TV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(eE)+32)) = TV
	goto R
pn:
	kd = xC
	goto po
pp:
	TT = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(gG))) = kd
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = TT
	m.G0 = bD + 16
	goto dL
pl:
	ke = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	TX = *(*int32)(unsafe.Add(a, uint32(dn)))
	if ke != TX {
		goto pq
	}
	Fn550(m, dn)
	a = m.M
pq:
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = ke + 1
	TY = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	eF = TY + ke*36
	aiN = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(eF))) = aiN
	aiO = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = aiO
	aiP = *(*int64)(unsafe.Add(a, uint32(bE)+16))
	*(*int64)(unsafe.Add(a, uint32(eF)+16)) = aiP
	aiQ = *(*int64)(unsafe.Add(a, uint32(bE)+24))
	*(*int64)(unsafe.Add(a, uint32(eF)+24)) = aiQ
	TZ = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	*(*int32)(unsafe.Add(a, uint32(eF)+32)) = TZ
	goto pm
os:
	Uc = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[0])))
	if !(0 < Ud) {
		Fn224(m, dp)
		a = m.M
		goto h
	}
	xK = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < xK {
		goto h
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = xL
	if xL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto h
or:
	Fn565(m, l0, l2, l3)
	a = m.M
	goto a
g9:
	xO = eG
	goto ha
pr:
	Uv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Uw = base.B2i32(4 < uint32(gL))
	if 4 < uint32(gL) {
		goto ps
	}
	x0 = b + 88
pt:
	Ux = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 4 < uint32(gL) {
		goto pu
	}
	x1 = gL
pv:
	Fn559(m, b+336, x0, x1)
	a = m.M
	Fn560(m, b+80)
	a = m.M
	aiZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aiZ
	ai0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai0
	ai1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai1
	ai2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cb:
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(eG)
	if eG != 0 {
		goto pr
	}
	ko = kj
	kp = kk
pw:
	if ko == 0 {
		goto dM
	}
	Um = *(*int32)(unsafe.Add(a, uint32(kp)))
	Un = Fn556(m, Um+8)
	a = m.M
	if Un == 0 {
		ko = ko + -4
		kp = kp + 4
		goto pw
	}
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	Uo = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(Uo)
	if ki == 0 {
		goto dN
	}
	kq = kk
	xV = kj
px:
	Up = *(*int32)(unsafe.Add(a, uint32(kq)))
	Fn522(m, b+600, Up+8, l2, l3)
	a = m.M
	Uq = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if Uq != 0 {
		goto py
	}
	Ur = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Ur
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(xU)
	goto cc
hc:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if uint32(gH) < 5 {
		goto pz
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if xQ != gH {
		km = xQ
		goto pA
	}
	Fn558(m, b+80)
	a = m.M
	Uh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	km = Uh
pA:
	Ui = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gI = Ui + km<<5
	aiR = *(*int64)(unsafe.Add(a, uint32(aX)+24))
	*(*int64)(unsafe.Add(a, uint32(gI)+24)) = aiR
	aiS = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(gI)+16)) = aiS
	aiT = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(gI)+8)) = aiT
	aiU = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(gI))) = aiU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = km + 1
pB:
	xT = xP + -4
	if xT != 0 {
		kl = kl + 4
		xP = xT
		goto hb
	}
	goto cb
pz:
	if gH != 4 {
		xR = gH
		xS = b + 88
		kn = b + 216
		goto pC
	}
	Fn558(m, b+80)
	a = m.M
	Uj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Uk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	xR = Uj
	xS = Uk
	kn = b + 80 | 4
pC:
	gJ = xS + xR<<5
	aiV = *(*int64)(unsafe.Add(a, uint32(aX)+24))
	*(*int64)(unsafe.Add(a, uint32(gJ)+24)) = aiV
	aiW = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(gJ)+16)) = aiW
	aiX = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(gJ)+8)) = aiX
	aiY = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(gJ))) = aiY
	Ul = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = Ul + 1
	goto pB
dM:
	Us = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Ut = base.B2i32(4 < uint32(gK))
	if 4 < uint32(gK) {
		goto pD
	}
	xX = b + 88
pE:
	Uu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 4 < uint32(gK) {
		goto pF
	}
	xY = gK
pG:
	Fn562(m, l3, xX, xY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	goto cc
dN:
	*(*uint8)(unsafe.Add(a, uint32(l3)+216)) = uint8(xU)
	goto dM
py:
	Fn561(m, b+600)
	a = m.M
	xW = xV + -4
	if xW != 0 {
		kq = kq + 4
		xV = xW
		goto px
	}
	goto dN
pD:
	xX = Us
	goto pE
pF:
	xY = Uu
	goto pG
hd:
	Fn565(m, l0, l2, l3)
	a = m.M
	goto a
ps:
	x0 = Uv
	goto pt
pu:
	x1 = Ux
	goto pv
g7:
	UF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = 0
	Fn566(m, b+80, l2, UF+8, l3, kr, b, kr, kr)
	a = m.M
	UG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if UG != 1 {
		goto pH
	}
	ai3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai3
	ai4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai4
	ai5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai5
	ai6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai6
	goto a
g8:
	x2 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	UC = *(*int32)(unsafe.Add(a, uint32(l2)))
	dq = *(*int32)(unsafe.Add(a, uint32(UC)+4))
	x3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < x3 {
		goto pI
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = x3 + 1
pI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dq
	UD = Fn318(m, x2, l2, b+80)
	a = m.M
	x4 = UD & 255
	if x4 != 39 {
		x5 = x4
		goto pJ
	}
	UE = Fn319(m, x2, l2)
	a = m.M
	x5 = UE & 255
pJ:
	x6 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < x6 {
		goto dO
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = x7
	if x7 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
dO:
	Fn320(m, l0, x5, l2, l3)
	a = m.M
	goto a
pH:
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eH = b + 560
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if o == 0 {
		goto dP
	}
	x9 = o + -7
	if uint32(o) < uint32(x9) {
		goto pK
	}
	ks = x9
pL:
	y = 0
pM:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	gN = base.I32_extend8_s(gM)
	if gN < 0 {
		goto pN
	}
	if ((x+3)&-4-x-y)&3 != 0 {
		goto pO
	}
	if uint32(ks) <= uint32(y) {
		eI = y
		goto dQ
	}
	gO = y
pP:
	ya = x + gO
	UH = *(*int32)(unsafe.Add(a, uint32(ya+4)))
	UI = *(*int32)(unsafe.Add(a, uint32(ya)))
	if (UH|UI)&-2139062144 != 0 {
		eI = gO
		goto dQ
	}
	kt = gO + 8
	if uint32(kt) < uint32(ks) {
		gO = kt
		goto pP
	}
	eI = kt
dQ:
	if uint32(o) <= uint32(eI) {
		eJ = eI
		goto S
	}
	gQ = eI
pQ:
	UP = int32(*(*int8)(unsafe.Add(a, uint32(x+gQ))))
	if UP < 0 {
		eJ = gQ
		goto S
	}
	ye = gQ + 1
	if o != ye {
		gQ = ye
		goto pQ
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
pR:
	UQ = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if UQ != 1 {
		goto pS
	}
	gR = b + 600 | 4
	lP = *(*int64)(unsafe.Add(a, uint32(b)+564))
	yf = base.I32_wrap_i64(lP)
	if lP&4294967296 == 0 {
		goto pT
	}
	yg = yf + base.I32_wrap_i64(int64(uint64(lP)>>40))&255
pU:
	Fn463(m, b+80, x, o, yf, yg)
	a = m.M
	UR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if UR != 1 {
		goto pV
	}
	ai7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ai7
	ai8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ai8
	ai9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ai9
	aja = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aja
pW:
	UT = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = UT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ajb = *(*int64)(unsafe.Add(a, uint32(gR)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ajb
	ajc = *(*int64)(unsafe.Add(a, uint32(gR)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ajc
	ajd = *(*int64)(unsafe.Add(a, uint32(gR)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ajd
	UU = *(*int32)(unsafe.Add(a, uint32(gR)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = UU
	if x8 != 0 {
		goto dR
	}
	goto a
pK:
	ks = 0
	goto pL
S:
	if uint32(eJ) < uint32(o) {
		y = eJ
		goto pM
	}
	goto dP
pO:
	eJ = y + 1
	goto S
pN:
	V = 1103806595072
	UJ = m.G1
	UK = int32(*(*uint8)(unsafe.Add(a, uint32(UJ+76402+gM))))
	switch UK + -2 {
	case 0:
		goto pX
	case 1:
		goto pY
	case 2:
		goto pZ
	default:
		f = V
	}
b:
	*(*int64)(unsafe.Add(a, uint32(eH)+4)) = f | base.I64_extend_i32_u(y)
	*(*int32)(unsafe.Add(a, uint32(eH))) = 1
	goto pR
a3:
	eJ = ky + 1
	goto S
T:
	kx = y + 2
	if uint32(o) <= uint32(kx) {
		f = 0
		goto b
	}
	UO = int32(*(*int8)(unsafe.Add(a, uint32(x+kx))))
	if UO <= -65 {
		ky = kx
		goto a3
	}
	f = 2203318222848
	goto b
p0:
	kv = int32(*(*int8)(unsafe.Add(a, uint32(x+yc))))
	switch gM + -240 {
	case 0:
		goto p1
	default:
	case 4:
		goto p2
	}
	if 2 < uint32((gN+15)&255) {
		f = V
		goto b
	}
	if kv < -64 {
		goto a4
	}
	f = V
	goto b
p3:
	gP = int32(*(*int8)(unsafe.Add(a, uint32(x+yb))))
	switch gM + -224 {
	case 0:
		goto p4
	default:
	case 13:
		goto p5
	}
	if uint32((gN+31)&255) < 12 {
		goto p6
	}
	if gN&-2 != -18 {
		f = V
		goto b
	}
	if gP < -64 {
		goto T
	}
	f = V
	goto b
p7:
	UL = int32(*(*int8)(unsafe.Add(a, uint32(x+ku))))
	if -65 < UL {
		f = V
		goto b
	}
	ky = ku
	goto a3
pZ:
	yc = y + 1
	if uint32(yc) < uint32(o) {
		goto p0
	}
	f = 0
	goto b
pY:
	yb = y + 1
	if uint32(yb) < uint32(o) {
		goto p3
	}
	f = 0
	goto b
pX:
	ku = y + 1
	if uint32(ku) < uint32(o) {
		goto p7
	}
	f = 0
	goto b
p5:
	if -97 < gP {
		f = V
		goto b
	}
	goto T
p4:
	if gP&-32 == -96 {
		goto T
	}
	f = V
	goto b
p6:
	if gP < -64 {
		goto T
	}
	f = V
	goto b
a4:
	yd = y + 2
	if uint32(yd) < uint32(o) {
		goto p8
	}
	f = 0
	goto b
p2:
	if -113 < kv {
		f = V
		goto b
	}
	goto a4
p1:
	if uint32((kv+112)&255) < 48 {
		goto a4
	}
	f = V
	goto b
p8:
	UM = int32(*(*int8)(unsafe.Add(a, uint32(x+yd))))
	if !(UM <= -65) {
		f = 2203318222848
		goto b
	}
	kw = y + 3
	if uint32(o) <= uint32(kw) {
		f = 0
		goto b
	}
	UN = int32(*(*int8)(unsafe.Add(a, uint32(x+kw))))
	if UN < -64 {
		ky = kw
		goto a3
	}
	f = 3302829850624
	goto b
dR:
	m.Env.Free(m, x)
	a = m.M
	goto a
pS:
	UV = *(*int32)(unsafe.Add(a, uint32(b)+564))
	UW = *(*int32)(unsafe.Add(a, uint32(b)+568))
	UX = Fn357(m, UV, UW)
	a = m.M
	yh = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = yh
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = UX
	if x8 == yh {
		goto a
	}
	goto dR
pT:
	yg = o
	goto pU
pV:
	US = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn437(m, b+600, US)
	a = m.M
	goto pW
U:
	yj = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741824 <= yj {
		goto p9
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = yj + 1
p9:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dr
	goto a
g4:
	if yi != -2147483647 {
		goto U
	}
	goto aD
g3:
	U1 = m.G15
	if dr != U1 {
		goto aD
	}
	goto U
g5:
	if yi != -2147483647 {
		goto U
	}
	U0 = m.G15
	if dr == U0 {
		goto U
	}
	goto aD
g6:
	eK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if !(eK < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(bF))) = eK + 1
	if eK == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eK
	if eK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto a
V:
	yn = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741824 <= yn {
		goto qa
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = yn + 1
qa:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
gZ:
	if yk != -2147483647 {
		goto V
	}
	goto aC
gY:
	U4 = m.G15
	if ds != U4 {
		goto aC
	}
	goto V
g0:
	if yk != -2147483647 {
		goto V
	}
	U3 = m.G15
	if ds == U3 {
		goto V
	}
	goto aC
g2:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g1:
	Va = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Va
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
gT:
	Vj = m.G1
	Fn534(m, b+80, l3, Vj+43161, 4, du)
	a = m.M
	Vk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Vk != 0 {
		goto qb
	}
	yA = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dw = *(*int32)(unsafe.Add(a, uint32(du)+4))
	yB = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < yB {
		goto qc
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = yB + 1
qc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dw
	Vl = Fn318(m, yA, l2, b+80)
	a = m.M
	yC = Vl & 255
	if yC != 39 {
		yD = yC
		goto qd
	}
	Vm = Fn319(m, yA, l2)
	a = m.M
	yD = Vm & 255
qd:
	yE = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < yE {
		goto dS
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = yF
	if yF != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
dS:
	Fn320(m, l0, yD, l2, l3)
	a = m.M
	goto a
gU:
	yz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741824 <= yz {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = yz + 1
qe:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = du
	goto a
gV:
	Vi = Fn355(m, b+480|4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Vi
	goto a
qb:
	ajn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ajn
	ajo = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajo
	ajp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajp
	ajq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ajq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
a5:
	Fn320(m, l0, yW, l2, l3)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yZ {
		goto a
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = y0
	if y0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto a
qf:
	VH = m.G1
	Fn225(m, b+88, VH+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qg:
	VG = m.G1
	Fn225(m, b+88, VG+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	Vo = m.G0
	yH = 16
	dx = Vo - yH
	m.G0 = dx
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = 0
	gT = m.G1
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = gT + 514228
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = gT + 68004
	Vp = m.G2
	Fn196(m, b+80, gT+513216, Vp+2, gT+41782, 12, dx+4)
	a = m.M
	m.G0 = dx + yH
	Vq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Vq != 0 {
		goto qg
	}
	Vr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	yI = Vr
	goto gM
gQ:
	yT = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	yU = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < yU {
		goto qh
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = yU + 1
qh:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz
	VE = Fn318(m, yT, l2, b+80)
	a = m.M
	yV = VE & 255
	if yV != 39 {
		yW = yV
		goto qi
	}
	VF = Fn319(m, yT, l2)
	a = m.M
	yW = VF & 255
qi:
	yX = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < yX {
		goto a5
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = yY
	if yY != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto a5
b8:
	VA = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if VA != -2147483647 {
		goto qj
	}
	Fn568(m, b+80, bG+8)
	a = m.M
	yR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	VB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	VC = Fn357(m, yR, VB)
	a = m.M
	VD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if VD < 1 {
		goto qk
	}
	m.Env.Free(m, yR)
	a = m.M
qk:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = VC
	goto a
gN:
	Vu = m.G0
	yM = 16
	dy = Vu - yM
	m.G0 = dy
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = 0
	gU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = gU + 514228
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = gU + 68004
	Vv = m.G2
	Fn196(m, b+80, gU+513216, Vv+2, gU+41782, 12, dy+4)
	a = m.M
	m.G0 = dy + yM
	Vw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Vw != 0 {
		goto qf
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	yN = Vx
	goto gO
qj:
	yS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741824 <= yS {
		goto ql
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = yS + 1
ql:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bG
	goto a
a6:
	Fn320(m, l0, zo, l2, l3)
	a = m.M
	zr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < zr {
		goto a
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = zs
	if zs != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto a
qm:
	Wf = m.G1
	Fn225(m, b+88, Wf+41794, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qn:
	We = m.G1
	Fn225(m, b+88, We+41794, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	VJ = m.G0
	y2 = 16
	dA = VJ - y2
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = 0
	gV = m.G1
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = gV + 512628
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = gV + 68004
	VK = m.G2
	y3 = 4
	Fn196(m, b+80, gV+511736, VK+y3, gV+41794, 3, dA+y3)
	a = m.M
	m.G0 = dA + y2
	VL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if VL != 0 {
		goto qn
	}
	VM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	y4 = VM
	goto gG
gK:
	zl = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	zm = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < zm {
		goto qo
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = zm + 1
qo:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	Wc = Fn318(m, zl, l2, b+80)
	a = m.M
	zn = Wc & 255
	if zn != 39 {
		zo = zn
		goto qp
	}
	Wd = Fn319(m, zl, l2)
	a = m.M
	zo = Wd & 255
qp:
	zp = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < zp {
		goto a6
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = zq
	if zq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	goto a6
b7:
	VV = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if VV != -2147483647 {
		goto qq
	}
	ad = D + 8
	kz = 24
	kA = 20
	VW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+96)))
	if VW != 1 {
		eM = kA
		eN = kz
		goto W
	}
	ze = b + 8
	VX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if VX != 1 {
		goto qr
	}
	zf = D + 12
qs:
	gX = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	gY = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(zf)))
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if uint32(dC) < uint32(bI) {
		goto X
	}
	if uint32(gX) < uint32(dC) {
		goto X
	}
	if bI == gX {
		goto dT
	}
	if bI == 0 {
		goto qt
	}
	V1 = int32(*(*int8)(unsafe.Add(a, uint32(gY+bI))))
	if V1 <= -65 {
		goto X
	}
qt:
	if dC == gX {
		goto dT
	}
	V2 = int32(*(*int8)(unsafe.Add(a, uint32(gY+dC))))
	if V2 <= -65 {
		goto X
	}
dT:
	zg = dC - bI
	zh = gY + bI
qu:
	*(*int32)(unsafe.Add(a, uint32(ze)+4)) = zg
	*(*int32)(unsafe.Add(a, uint32(ze))) = zh
	V4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V4 != 1 {
		eM = kA
		eN = kz
		goto W
	}
	V5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(V5))))
	if V6 != 47 {
		eM = kA
		eN = kz
		goto W
	}
	zi = 76
	V7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+92)))
	if V7 == 3 {
		eM = zi
		eN = 80
		goto W
	}
	zj = 80
	V8 = Fn570(m, D+zj, D+8)
	a = m.M
	eM = zi
	eN = zj
W:
	V9 = *(*int32)(unsafe.Add(a, uint32(ad+eM)))
	Wa = *(*int32)(unsafe.Add(a, uint32(ad+eN)))
	Wb = Fn357(m, V9, Wa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Wb
	goto a
gH:
	VP = m.G0
	y8 = 16
	dB = VP - y8
	m.G0 = dB
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = 0
	gW = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = gW + 512628
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = gW + 68004
	VQ = m.G2
	y9 = 4
	Fn196(m, b+80, gW+511736, VQ+y9, gW+41794, 3, dB+y9)
	a = m.M
	m.G0 = dB + y8
	VR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if VR != 0 {
		goto qm
	}
	VS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	za = VS
	goto gI
qq:
	zk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= zk {
		goto qv
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = zk + 1
qv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	goto a
X:
	V3 = m.G1
	Fn258(m, gY, gX, bI, dC, V3+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qr:
	VY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if VY != 0 {
		zf = D + 20
		goto qs
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	kB = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if bH == 0 {
		goto a7
	}
	if uint32(bH) < uint32(eL) {
		goto qw
	}
	if eL == bH {
		goto a7
	}
qx:
	V0 = m.G1
	Fn258(m, kB, eL, bH, eL, V0+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	zg = eL - bH
	zh = kB + bH
	goto qu
qw:
	VZ = int32(*(*int8)(unsafe.Add(a, uint32(kB+bH))))
	if VZ < -64 {
		goto qx
	}
	goto a7
gE:
	Wj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+601)))
	if Wj != 0 {
		goto qy
	}
	Wk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Wl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn534(m, b+80, l3, Wk, Wl, a0)
	a = m.M
	ajD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if ajD != 1 {
		goto qz
	}
	ajE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ajE
	ajF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajF
	ajG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajG
	ajH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ajH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
qy:
	zz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < zz {
		goto qA
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = zz + 1
qA:
	zA = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	*(*int32)(unsafe.Add(a, uint32(l3)+208)) = a0
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Wo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if Wo != 2 {
		goto qB
	}
	Wp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = Fn544(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 7
	kC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = kC + 55263
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kC + 55250
	Wq = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b + 432
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b + 671
	if Wq != 2 {
		goto qC
	}
	Wr = m.G1
	gZ = Wr + 604600
qD:
	Wv = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if Wv == 0 {
		goto dU
	}
	Ww = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if Ww&1 != 0 {
		goto dU
	}
	kD = p + 88
dV:
	zF = p + 16
	if zB != 0 {
		goto qE
	}
	kI = 0
qF:
	Xp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if Xp == 0 {
		goto dW
	}
	AG = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if uint32(AG) <= uint32(kI) {
		goto dW
	}
	Xq = *(*int32)(unsafe.Add(a, uint32(l2)))
	Xr = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	Fn581(m, l0+8, AG, kI, Xq, Xr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
s:
	AH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < AH {
		goto i
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = AI
	if AI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	g8 = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	*(*int32)(unsafe.Add(a, uint32(l3)+208)) = zA
	if g8 == 0 {
		goto a
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < AJ {
		goto a
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = AK
	if AK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	goto a
qz:
	zt = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dE = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	zu = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < zu {
		goto qG
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = zu + 1
qG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
	Wm = Fn318(m, zt, l2, b+80)
	a = m.M
	zv = Wm & 255
	if zv != 39 {
		zw = zv
		goto qH
	}
	Wn = Fn319(m, zt, l2)
	a = m.M
	zw = Wn & 255
qH:
	zx = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < zx {
		goto dX
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = zy
	if zy != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dX:
	Fn320(m, l0, zw, l2, l3)
	a = m.M
	goto a
dY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as
	goto i
t:
	AC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < AC {
		goto dZ
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = AD
	if AD != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
dZ:
	AE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < AE {
		goto s
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = AF
	if AF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto s
Y:
	Xn = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[0])))
	if 0 < Xo {
		goto qI
	}
	Fn224(m, bM)
	a = m.M
	goto t
qB:
	Xk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Xl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn580(m, b+80, Xk, Xl, a0)
	a = m.M
	Xm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Xm != 0 {
		goto qJ
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g6
	Fn452(m, l0, p+8, b+560, l3)
	a = m.M
	Aw = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < Aw {
		goto i
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = Ax
	if Ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
	goto i
dU:
	zE = m.G1
	Wx = int32(*(*uint8)(unsafe.Add(a, uint32(zE)+uint32(_consts[40]))))
	if Wx == 3 {
		kD = zE + 604704
		goto dV
	}
	Wy = m.G1
	Fn406(m)
	a = m.M
	kD = Wy + 604704
	goto dV
qK:
	ajI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ajI
	ajJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajJ
	ajK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajK
	ajL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ajL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	zC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < zC {
		goto i
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = zD
	if zD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto i
qC:
	Ws = m.G1
	Fn453(m, b+80, Ws+604596, b+560)
	a = m.M
	Wt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Wt != 0 {
		goto qK
	}
	Wu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gZ = Wu
	goto qD
qE:
	a1 = b + 560 | 4
	zG = p + 76
	zH = 0
	kE = Wp
	at = zH
	zI = zB << 2
	bJ = zH
qL:
	h = *(*int32)(unsafe.Add(a, uint32(kE)))
	K = m.Env.PyObject_GetAttr(m, a0, h)
	a = m.M
	if K != 0 {
		goto qM
	}
	Fn286(m, b+80)
	a = m.M
	ajM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if ajM != 1 {
		goto qN
	}
	ajN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ajN
	ajO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ajO
	ajP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ajP
	ajQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ajQ
qO:
	IJ = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = IK
	IL = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = IL
	zM = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = zM
	WF = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = zM
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = IL
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = IK
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = IJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = WF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto s
u:
	Av = zI + -4
	if Av == 0 {
		kI = dG
		goto qF
	}
	kE = kE + 4
	at = eP
	zI = Av
	bJ = dG
	goto qL
d0:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	eP = At
	dG = Au
	goto u
j:
	Xi = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[0])))
	if 0 < Xj {
		goto qP
	}
	Fn224(m, N)
	a = m.M
a8:
	Ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Ap {
		goto d1
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Aq
	if Aq != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
d1:
	Ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Ar {
		eP = R
		dG = S
		goto u
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = As
	if As != 0 {
		eP = R
		dG = S
		goto u
	}
	At = R
	Au = S
	goto d0
qQ:
	Xe = m.G1
	Xf = m.G0
	Am = 32
	a2 = Xf - Am
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = zQ
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = g1
	Xg = m.G2
	IM = base.I64_extend_i32_u(Xg+Am) << 32
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = IM | base.I64_extend_i32_u(a2+8)
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = IM | base.I64_extend_i32_u(a2+12)
	Xh = m.G1
	Fn217(m, Xh+1375, a2+16, Xe+494544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
qR:
	bK = zR + 1
	bL = bJ + WN
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z2 == 0 {
		goto qS
	}
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	z3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= z3 {
		goto qT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z3 + 1
qT:
	z4 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = z4
	z5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = z5 + 54
	aj8 = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = W4
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = W5
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = z5 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj8
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+199)))
	W6 = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+32)))
	W7 = *(*int32)(unsafe.Add(a, uint32(dF)))
	W8 = *(*int32)(unsafe.Add(a, uint32(z2)))
	Fn452(m, b+80, W8+8, b+476, l3)
	a = m.M
	W9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W9 != 1 {
		goto qU
	}
	aj9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj9
	aka = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aka
	akb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = akb
	akc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = akc
qV:
	aki = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aki
	akj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = akj
	akk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = akk
	akl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = akl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+432)
	a = m.M
	Fn578(m, b+400)
	a = m.M
	bM = q
	goto Y
qW:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = kG
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = L
	WS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+108)))
	if WS == 2 {
		goto qX
	}
	WT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if WT != 1 {
		N = L
		R = at
		S = bJ
		goto j
	}
	WU = *(*int32)(unsafe.Add(a, uint32(l2)))
	WV = m.G0
	i = WV - 64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + 368
	WW = m.G2
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(WW+46)<<32 | base.I64_extend_i32_u(i+12)
	WX = m.G1
	Fn214(m, i+52, WX+30066, i+16)
	a = m.M
	WY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(WY)))
	zU = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < zU {
		zV = kH
		goto qY
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = zU + 1
	WZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W0 = *(*int32)(unsafe.Add(a, uint32(WZ)))
	zV = W0
qY:
	W1 = *(*int32)(unsafe.Add(a, uint32(WU+4)))
	Fn775(m, i+32, W1)
	a = m.M
	zW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = zW
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = zW
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = zV
	aj2 = *(*int64)(unsafe.Add(a, uint32(i)+52))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = aj2
	W2 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = W2
	zX = i + 16
	Fn548(m, l0+8, zX)
	a = m.M
	Fn422(m, zX)
	a = m.M
	m.G0 = i + 64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bM = L
	goto Y
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = zS
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = zT
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = q
	WN = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+33)))
	WO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	WP = *(*int32)(unsafe.Add(a, uint32(p+20)))
	WQ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	Fn574(m, b+80, WO, WP, b+472, K, dF, l3, WQ)
	a = m.M
	WR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if WR == 0 {
		goto qR
	}
	ajY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajY
	ajZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajZ
	aj0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj0
	aj1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj1
	bM = q
	goto Y
d3:
	WG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	WH = int32(*(*uint8)(unsafe.Add(a, uint32(WG)+87)))
	if WH&16 != 0 {
		goto qZ
	}
	WI = m.G6
	zN = *(*int32)(unsafe.Add(a, uint32(WI)))
	if 1073741823 < zN {
		goto q0
	}
	WJ = m.G6
	*(*int32)(unsafe.Add(a, uint32(WJ))) = zN + 1
q0:
	WK = m.G6
	Fn274(m, b+88, h, WK)
	a = m.M
q1:
	ajU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ajU
	ajV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ajV
	ajW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ajW
	ajX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ajX
	goto t
qN:
	Fn189(m, b+560)
	a = m.M
	goto qO
qM:
	zJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < zJ {
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = zJ + 1
q2:
	Wz = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Wz
	ajR = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ajR
	ajS = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ajS
	ajT = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ajT
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = K
	WA = *(*int32)(unsafe.Add(a, uint32(p)+80))
	if uint32(WA) <= uint32(at) {
		goto d3
	}
	WB = *(*int32)(unsafe.Add(a, uint32(zG)))
	eO = WB + at*36
	g0 = *(*int32)(unsafe.Add(a, uint32(eO)+20))
	if g0 != h {
		goto d3
	}
	zK = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741824 <= zK {
		zL = g0
		goto q3
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = zK + 1
	WC = *(*int32)(unsafe.Add(a, uint32(eO)+20))
	zL = WC
q3:
	WD = *(*int32)(unsafe.Add(a, uint32(eO)+28))
	WE = *(*int32)(unsafe.Add(a, uint32(eO)+24))
	q = zL
	zR = at
	zS = WD
	dF = eO
	zT = WE
	goto d2
q4:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	zP = Fn573(m, p+24, kF, kG)
	a = m.M
	if zP == 0 {
		goto qW
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(zP)))
	zQ = *(*int32)(unsafe.Add(a, uint32(p)+80))
	if uint32(zQ) <= uint32(g1) {
		goto qQ
	}
	WM = *(*int32)(unsafe.Add(a, uint32(zG)))
	q = L
	zR = g1
	zS = kG
	dF = WM + g1*36
	zT = kF
	goto d2
qZ:
	zO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < zO {
		goto q5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = zO + 1
q5:
	Fn572(m, b+80, h)
	a = m.M
	WL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if WL == 0 {
		goto q4
	}
	goto q1
qX:
	zY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= zY {
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = zY + 1
q6:
	zZ = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = zZ
	W3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = W3 + 54
	Fn577(m, b+80, zF, b+368, b+476, l3, gZ, kD, b+468)
	a = m.M
	aj3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if aj3 == 1 {
		aj4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj4
		aj5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj5
		aj6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj6
		aj7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj7
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		Fn578(m, b+560)
		a = m.M
		bM = L
		goto Y
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = zZ
	if g2 == 0 {
		N = L
		R = at
		S = bJ
		goto j
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < z0 {
		N = L
		R = at
		S = bJ
		goto j
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = z1
	if z1 != 0 {
		N = L
		R = at
		S = bJ
		goto j
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	N = L
	R = at
	S = bJ
	goto j
q7:
	g3 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	g4 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	akm = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = akm
	if g4 == 0 {
		goto a9
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < Ag {
		goto a9
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = Ah
	if Ah != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
a9:
	if g3 == 0 {
		goto ba
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < Ai {
		goto ba
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = Aj
	if Aj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
ba:
	g5 = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = z4
	if g5 == 0 {
		N = q
		R = bK
		S = bL
		goto j
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < Ak {
		N = q
		R = bK
		S = bL
		goto j
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = Al
	if Al != 0 {
		N = q
		R = bK
		S = bL
		goto j
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	N = q
	R = bK
	S = bL
	goto j
qU:
	if W7 != 0 {
		goto q8
	}
	Ad = 20
q9:
	if z6&255 == 2 {
		goto ra
	}
	Ae = z6
rb:
	if Ae&1 != 0 {
		goto rc
	}
	Af = 20
rd:
	Xc = *(*int32)(unsafe.Add(a, uint32(dF+Af)))
	Xd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn579(m, b+80, as, Xc, Xd)
	a = m.M
	akd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if akd != 1 {
		goto q7
	}
	ake = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ake
	akf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = akf
	akg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = akg
	akh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = akh
	goto qV
qS:
	Xa = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[0])))
	if 0 < Xb {
		goto re
	}
	Fn224(m, q)
	a = m.M
bb:
	z9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < z9 {
		goto d4
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Aa
	if Aa != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
d4:
	Ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Ab {
		eP = bK
		dG = bL
		goto u
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Ac
	if Ac == 0 {
		At = bK
		Au = bL
		goto d0
	}
	eP = bK
	dG = bL
	goto u
re:
	z7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z7 {
		goto bb
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = z8
	if z8 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto bb
q8:
	Ad = 0
	goto q9
ra:
	Ae = W6
	goto rb
rc:
	Af = Ad
	goto rd
qP:
	An = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < An {
		goto a8
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Ao
	if Ao != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto a8
qJ:
	akn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = akn
	ako = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ako
	akp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = akp
	akq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = akq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	*(*int32)(unsafe.Add(a, uint32(l3)+208)) = zA
	if g7 == 0 {
		goto a
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Ay {
		goto a
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Az
	if Az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
	goto a
qI:
	AA = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < AA {
		goto t
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = AB
	if AB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto t
dW:
	Xs = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if Xs == -1 {
		goto dY
	}
	Fn582(m, b+80, p+96, l2, b+468, zF, l3, gZ)
	a = m.M
	Xt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Xt == 0 {
		goto dY
	}
	akr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = akr
	aks = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aks
	akt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = akt
	aku = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aku
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto s
bc:
	kQ = *(*int32)(unsafe.Add(a, uint32(g9)))
	Bs = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < Bs {
		Bt = kQ
		goto rf
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = Bs + 1
	Yl = *(*int32)(unsafe.Add(a, uint32(g9)))
	Bt = Yl
rf:
	Ym = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = Bt
	Bu = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < Bu {
		goto rg
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = Bu + 1
rg:
	Yn = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	*(*int32)(unsafe.Add(a, uint32(l3)+208)) = ha
	Yo = *(*int32)(unsafe.Add(a, uint32(kP)))
	Fn452(m, l0, Yo+8, b+328, l3)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	*(*int32)(unsafe.Add(a, uint32(l3)+208)) = Yn
	if he == 0 {
		goto bd
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < Bv {
		goto bd
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = Bw
	if Bw != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
bd:
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+212))
	*(*int32)(unsafe.Add(a, uint32(l3)+212)) = Ym
	if hf == 0 {
		goto be
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Bx {
		goto be
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = By
	if By != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
be:
	Bz = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < Bz {
		goto a
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = BA
	if BA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	goto a
d5:
	kP = c + 20
	goto bc
rh:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+360))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Ye = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Yf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn534(m, b+80, l3, Ye, Yf, hb)
	a = m.M
	alp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if alp != 1 {
		goto ri
	}
	alq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = alq
	alr = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = alr
	als = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = als
	alt = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
rj:
	if Yd == 0 {
		goto a
	}
	if kO == 0 {
		goto rk
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(dL)))
	if Bp == 0 {
		goto rl
	}
	m.T0[Bp].(func(*base.Module, int32))(m, kO)
	a = m.M
rl:
	Yi = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if Yi == 0 {
		goto a
	}
	m.Env.Free(m, kO)
	a = m.M
	goto a
d6:
	X8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	X9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+192)))
	Fn586(m, b+80, X8, eR, Bd, X9)
	a = m.M
	Ya = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Ya == 0 {
		goto rm
	}
	all = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = all
	alm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = alm
	aln = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aln
	alo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
d7:
	ald = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ald
	ale = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ale
	alf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = alf
	alg = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = alg
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1
	a3 = b + 336
	X1 = m.G4
	dJ = *(*int32)(unsafe.Add(a, uint32(X1)))
	A5 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < A5 {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = A5 + 1
rn:
	X2 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+28)))
	if X2 == 3 {
		goto ro
	}
	X3 = Fn615(m, a3)
	a = m.M
	A6 = X3
rp:
	X6 = *(*int32)(unsafe.Add(a, uint32(A6)))
	dK = *(*int32)(unsafe.Add(a, uint32(X6)+4))
	A7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < A7 {
		goto rq
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = A7 + 1
rq:
	X7 = m.Env.PyErr_GivenExceptionMatches(m, dK, dJ)
	a = m.M
	A9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < A9 {
		goto d8
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Ba
	if Ba != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
d8:
	Bb = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Bb {
		goto d9
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Bc
	if Bc != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
d9:
	if X7 != 0 {
		goto rh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	alh = *(*int64)(unsafe.Add(a, uint32(a3)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = alh
	ali = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ali
	alj = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = alj
	alk = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alk
	goto a
rr:
	Fn189(m, b+368)
	a = m.M
	goto d7
gD:
	XS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	if XS != 0 {
		goto rs
	}
	XT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	XU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn534(m, b+80, l3, XT, XU, kJ)
	a = m.M
	akY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if akY != 1 {
		goto rt
	}
	akZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = akZ
	ak0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak0
	ak1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak1
	ak2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
gC:
	kM = m.G1
	akS = *(*int64)(unsafe.Add(a, uint32(kM)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = akS
	XO = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 671
	if XO != 2 {
		goto ru
	}
	AU = kM + 501596
rv:
	hb = *(*int32)(unsafe.Add(a, uint32(l2)))
	XR = *(*int32)(unsafe.Add(a, uint32(AU)))
	AV = m.Env.PyObject_GetAttr(m, hb, XR)
	a = m.M
	if AV != 0 {
		eR = hb
		Bd = AV
		goto d6
	}
	Fn286(m, b+80)
	a = m.M
	akT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if akT != 1 {
		goto rr
	}
	akU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = akU
	akV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = akV
	akW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = akW
	akX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = akX
	goto d7
gB:
	Xx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kK = *(*int32)(unsafe.Add(a, uint32(l2)))
	Xy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	Fn584(m, b+600, Xx, kK, Xy)
	a = m.M
	Xz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+600)))
	if Xz == 1 {
		akz = *(*int64)(unsafe.Add(a, uint32(b)+632))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = akz
		akA = *(*int64)(unsafe.Add(a, uint32(b)+624))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = akA
		akB = *(*int64)(unsafe.Add(a, uint32(b)+616))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = akB
		akC = *(*int64)(unsafe.Add(a, uint32(b)+608))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = akC
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	XA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+601)))
	if XA != 0 {
		goto rw
	}
	XB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	XC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn534(m, b+80, l3, XB, XC, kK)
	a = m.M
	akD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if akD != 1 {
		goto rx
	}
	akE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = akE
	akF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = akF
	akG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = akG
	akH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = akH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
rw:
	kL = m.G1
	akI = *(*int64)(unsafe.Add(a, uint32(kL)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = akI
	XF = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 671
	if XF != 2 {
		goto ry
	}
	g9 = kL + 503260
rz:
	ha = *(*int32)(unsafe.Add(a, uint32(l2)))
	XI = *(*int32)(unsafe.Add(a, uint32(g9)))
	eQ = m.Env.PyObject_GetAttr(m, ha, XI)
	a = m.M
	if eQ != 0 {
		goto rA
	}
	Fn286(m, b+80)
	a = m.M
	akJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if akJ != 1 {
		goto rB
	}
	akK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = akK
	akL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = akL
	akM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = akM
	akN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = akN
rC:
	akO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = akO
	akP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = akP
	akQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = akQ
	akR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = akR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
rx:
	AM = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dH = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < AN {
		goto rD
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = AN + 1
rD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dH
	XD = Fn318(m, AM, l2, b+80)
	a = m.M
	AO = XD & 255
	if AO != 39 {
		AP = AO
		goto rE
	}
	XE = Fn319(m, AM, l2)
	a = m.M
	AP = XE & 255
rE:
	AQ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < AQ {
		goto ea
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = AR
	if AR != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
ea:
	Fn320(m, l0, AP, l2, l3)
	a = m.M
	goto a
ry:
	XG = m.G1
	XH = Fn272(m, XG+503256, b+80)
	a = m.M
	g9 = XH
	goto rz
rA:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eQ
	XJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if XJ == 0 {
		goto d5
	}
	AS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(AS)+8)))
	if 1 < uint32(XK) {
		goto rF
	}
	XL = int32(*(*uint8)(unsafe.Add(a, uint32(AS)+48)))
	if XL != 0 {
		goto d5
	}
rF:
	AT = m.G1
	XM = int32(*(*uint8)(unsafe.Add(a, uint32(AT)+uint32(_consts[40]))))
	if XM == 3 {
		kP = AT + 604704
		goto bc
	}
	XN = m.G1
	Fn406(m)
	a = m.M
	kP = XN + 604704
	goto bc
rB:
	Fn189(m, b+432)
	a = m.M
	goto rC
ru:
	XP = m.G1
	XQ = Fn272(m, XP+501592, b+80)
	a = m.M
	AU = XQ
	goto rv
rs:
	kN = m.G1
	ak3 = *(*int64)(unsafe.Add(a, uint32(kN)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ak3
	XX = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 671
	if XX != 2 {
		goto rG
	}
	A2 = kN + 501612
rH:
	A3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	X0 = *(*int32)(unsafe.Add(a, uint32(A2)))
	A4 = m.Env.PyObject_GetAttr(m, A3, X0)
	a = m.M
	if A4 != 0 {
		eR = A3
		Bd = A4
		goto d6
	}
	Fn286(m, b+80)
	a = m.M
	ak4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if ak4 != 1 {
		goto rI
	}
	ak5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak5
	ak6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak6
	ak7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak7
	ak8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak8
rJ:
	ak9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak9
	ala = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ala
	alb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = alb
	alc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
rt:
	AW = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dI = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	AX = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < AX {
		goto rK
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = AX + 1
rK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	XV = Fn318(m, AW, l2, b+80)
	a = m.M
	AY = XV & 255
	if AY != 39 {
		AZ = AY
		goto rL
	}
	XW = Fn319(m, AW, l2)
	a = m.M
	AZ = XW & 255
rL:
	A0 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < A0 {
		goto eb
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = A1
	if A1 != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
eb:
	Fn320(m, l0, AZ, l2, l3)
	a = m.M
	goto a
rG:
	XY = m.G1
	XZ = Fn272(m, XY+501608, b+80)
	a = m.M
	A2 = XZ
	goto rH
rI:
	Fn189(m, b+400)
	a = m.M
	goto rJ
ec:
	A8 = m.G1
	Fn296(m, A8+211340, 40, A8+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ro:
	X4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if X4 != 1 {
		goto ec
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if X5 != 0 {
		goto ec
	}
	A6 = b + 360
	goto rp
rm:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hc
	Be = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < Be {
		goto rM
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = Be + 1
rM:
	Yb = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	*(*int32)(unsafe.Add(a, uint32(l3)+208)) = eR
	Yc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn452(m, l0, Yc+8, b+328, l3)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	*(*int32)(unsafe.Add(a, uint32(l3)+208)) = Yb
	if hd == 0 {
		goto bf
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < Bf {
		goto bf
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = Bg
	if Bg != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
bf:
	Bh = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < Bh {
		goto a
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = Bi
	if Bi != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
	goto a
ri:
	Bj = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dM = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	Bk = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < Bk {
		goto rN
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = Bk + 1
rN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dM
	Yg = Fn318(m, Bj, l2, b+80)
	a = m.M
	Bl = Yg & 255
	if Bl != 39 {
		Bm = Bl
		goto rO
	}
	Yh = Fn319(m, Bj, l2)
	a = m.M
	Bm = Yh & 255
rO:
	Bn = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < Bn {
		goto ed
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Bo
	if Bo != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ed:
	Fn320(m, l0, Bm, l2, l3)
	a = m.M
	goto rj
rk:
	Yj = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[0])))
	if !(0 < Yk) {
		Fn224(m, dL)
		a = m.M
		goto a
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < Bq {
		goto a
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Br
	if Br != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	goto a
gA:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if kR == 0 {
		goto rP
	}
	Yq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = Fn544(m)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	BB = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741824 <= BB {
		eS = kS
		goto rQ
	}
	*(*int32)(unsafe.Add(a, uint32(kS))) = BB + 1
	Yr = *(*int32)(unsafe.Add(a, uint32(kR)))
	eS = Yr
rQ:
	kT = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = eS
	Ys = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	if kT != Ys {
		goto ee
	}
	BC = 8
	Yt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	BD = Yt + BC
	BE = eS
rR:
	Yu = *(*int32)(unsafe.Add(a, uint32(b)+612))
	if Yu != -1 {
		goto rS
	}
	BF = m.G1
	Yv = m.G0
	a4 = Yv - 32
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = BF + 50868
	Yw = 1
	*(*uint16)(unsafe.Add(a, uint32(a4)+28)) = uint16(Yw)
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = BF + 495604
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = a4 + 12
	Fn2772(m, a4+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rP:
	Y5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	CH = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn534(m, b+80, l3, Y5, Y6, CH)
	a = m.M
	al5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if al5 != 1 {
		goto rT
	}
	al6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al6
	al7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al7
	al8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al8
	al9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bg:
	CF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < CF {
		goto ef
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = CG
	if CG != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ef:
	if kX != 0 {
		goto rU
	}
	al1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al1
	al2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al2
	al3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al3
	al4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
Z:
	CD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < CD {
		goto a
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = CE
	if CE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto a
ee:
	CC = m.G1
	Y3 = m.G0
	a5 = Y3 - 32
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = CC + 50908
	Y4 = 1
	*(*uint16)(unsafe.Add(a, uint32(a5)+28)) = uint16(Y4)
	*(*int32)(unsafe.Add(a, uint32(a5)+24)) = CC + 495620
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = a5 + 12
	Fn2772(m, a5+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
rV:
	goto ee
rS:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kU
	Yx = m.Env.PyDict_Next(m, BE, b+604, b+560, b+80)
	a = m.M
	if Yx == kU {
		goto rW
	}
	Yy = *(*int32)(unsafe.Add(a, uint32(b)+612))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = Yy + -1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+560))
	BG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < BG {
		goto rX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = BG + 1
rX:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	BH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < BH {
		goto rY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = BH + 1
rY:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = af
	Yz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	YA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn545(m, b+80, Yz, YA, b+432, l3)
	a = m.M
	YB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if YB == 0 {
		goto rZ
	}
	aly = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aly
	alz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = alz
	alA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = alA
	alB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alB
g:
	Cn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Cn {
		goto eg
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Co
	if Co != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
eg:
	Cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Cp {
		goto eh
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Cq
	if Cq != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
eh:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	Cr = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < Cr {
		goto Z
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = Cs
	if Cs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
	goto Z
v:
	Cx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Cx {
		goto ei
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Cy
	if Cy != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ei:
	Cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Cz {
		goto ej
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = CA
	if CA != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ej:
	Y1 = *(*int32)(unsafe.Add(a, uint32(b)+608))
	CB = *(*int32)(unsafe.Add(a, uint32(b)+600))
	Y2 = *(*int32)(unsafe.Add(a, uint32(CB)+8))
	if Y1 == Y2 {
		BE = CB
		goto rR
	}
	goto rV
r0:
	ho = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = kY
	hp = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = kZ
	if hp == 0 {
		goto bh
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Ct {
		goto bh
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Cu
	if Cu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
bh:
	if ho == 0 {
		goto v
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Cv {
		goto v
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Cw
	if Cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
	goto v
bi:
	hi = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = BL
	hj = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = BM
	if hj == 0 {
		goto bj
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < B3 {
		goto bj
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = B4
	if B4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
bj:
	if hi == 0 {
		goto bk
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < B5 {
		goto bk
	}
	B6 = B5 + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = B6
	if B6 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bk:
	kY = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = eT
	kZ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = eU
	YU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if YU != 0 {
		goto r1
	}
	Fn452(m, b+80, Yq+BC, b+328, l3)
	a = m.M
r2:
	YX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if YX == 0 {
		goto r3
	}
	alS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = alS
	alT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = alT
	alU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = alU
	alV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hk = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = kZ
	hl = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = kY
	if hk == 0 {
		goto bl
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Cd {
		goto bl
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = Ce
	if Ce != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
bl:
	if hl == 0 {
		goto bm
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < Cf {
		goto bm
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = Cg
	if Cg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bm:
	YY = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(YY)+uint32(_consts[0])))
	if 0 < YZ {
		goto r4
	}
	Fn224(m, bN)
	a = m.M
	goto g
r5:
	Fn189(m, b+600)
	a = m.M
	goto bg
r6:
	alO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = alO
	alP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = alP
	alQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = alQ
	alR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto Z
rZ:
	YK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if YK != 1 {
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	BL = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	BM = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	YL = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if YL != -2147483647 {
		goto r7
	}
	Fn546(m, b+80, BD, b+432, l3)
	a = m.M
	YM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if YM != 0 {
		goto r8
	}
	YN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	BN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	YO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	BO = Fn357(m, BN, YO)
	a = m.M
	if YN < 1 {
		bN = BO
		goto bi
	}
	m.Env.Free(m, BN)
	a = m.M
	bN = BO
	goto bi
rW:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+600))
	BI = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < BI {
		goto ek
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = BJ
	if BJ != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
ek:
	YC = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if YC == -2147483647 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 11
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = kW + 43813
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = kW + 42229
	YD = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = b + 560
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b + 671
	if YD != 2 {
		goto r9
	}
	YE = m.G1
	BK = YE + 604616
sa:
	YI = *(*int32)(unsafe.Add(a, uint32(BK)))
	kX = m.Env.PyObject_CallOneArg(m, YI, au)
	a = m.M
	if kX != 0 {
		goto bg
	}
	Fn286(m, b+80)
	a = m.M
	YJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if YJ == 0 {
		goto r5
	}
	alC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = alC
	alD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = alD
	alE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = alE
	alF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = alF
	goto bg
r9:
	YF = m.G1
	Fn449(m, b+80, YF+604612, b+600)
	a = m.M
	YG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if YG != 0 {
		goto r6
	}
	YH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	BK = YH
	goto sa
sb:
	YT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bN = YT
	goto bi
el:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hg = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = BM
	hh = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = BL
	if hg == 0 {
		goto bn
	}
	BV = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < BV {
		goto bn
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = BW
	if BW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
bn:
	if hh == 0 {
		goto bo
	}
	BX = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < BX {
		goto bo
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = BY
	if BY != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bo:
	if eU == 0 {
		goto bp
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < BZ {
		goto bp
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = B0
	if B0 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bp:
	if eT == 0 {
		goto g
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < B1 {
		goto g
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = B2
	if B2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	goto g
r8:
	alK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = alK
	alL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = alL
	alM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = alM
	alN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alN
	goto el
r7:
	YP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if YP != 0 {
		goto sc
	}
	Fn452(m, b+80, BD, b+432, l3)
	a = m.M
sd:
	YS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if YS == 0 {
		goto sb
	}
	alG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = alG
	alH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = alH
	alI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = alI
	alJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = alJ
	goto el
sc:
	BP = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dN = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	BQ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < BQ {
		goto se
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = BQ + 1
se:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dN
	YQ = Fn318(m, BP, b+432, b+560)
	a = m.M
	BR = YQ & 255
	if BR != 39 {
		BS = BR
		goto sf
	}
	YR = Fn319(m, BP, b+432)
	a = m.M
	BS = YR & 255
sf:
	BT = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < BT {
		goto em
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = BU
	if BU != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
em:
	Fn320(m, b+80, BS, b+432, l3)
	a = m.M
	goto sd
r1:
	B7 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dO = *(*int32)(unsafe.Add(a, uint32(af)+4))
	B8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < B8 {
		goto sg
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = B8 + 1
sg:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dO
	YV = Fn318(m, B7, b+328, b+560)
	a = m.M
	B9 = YV & 255
	if B9 != 39 {
		Ca = B9
		goto sh
	}
	YW = Fn319(m, B7, b+328)
	a = m.M
	Ca = YW & 255
sh:
	Cb = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Cb {
		goto en
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Cc
	if Cc != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
en:
	Fn320(m, b+80, Ca, b+328, l3)
	a = m.M
	goto r2
r3:
	Y0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn547(m, b+80, au, bN, Y0)
	a = m.M
	alW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if alW != 1 {
		goto r0
	}
	alX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = alX
	alY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = alY
	alZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = alZ
	al0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hm = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = kZ
	hn = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = kY
	if hm == 0 {
		goto bq
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < Cj {
		goto bq
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = Ck
	if Ck != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
bq:
	if hn == 0 {
		goto g
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < Cl {
		goto g
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = Cm
	if Cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
	goto g
r4:
	Ch = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Ch {
		goto g
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Ci
	if Ci != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto g
rU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kX
	goto a
rT:
	CI = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dP = *(*int32)(unsafe.Add(a, uint32(CH)+4))
	CJ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < CJ {
		goto si
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = CJ + 1
si:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dP
	Y7 = Fn318(m, CI, l2, b+80)
	a = m.M
	CK = Y7 & 255
	if CK != 39 {
		CL = CK
		goto sj
	}
	Y8 = Fn319(m, CI, l2)
	a = m.M
	CL = Y8 & 255
sj:
	CM = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < CM {
		goto eo
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = CN
	if CN != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
eo:
	Fn320(m, l0, CL, l2, l3)
	a = m.M
	goto a
gz:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto sk
	}
	CO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = Fn544(m)
	a = m.M
	j = m.Env.PyMapping_Items(m, a6)
	a = m.M
	if j != 0 {
		goto sl
	}
	Fn286(m, b+80)
	a = m.M
	ame = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if ame != 1 {
		goto sm
	}
	amf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = amf
	amg = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = amg
	amh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = amh
	ami = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ami
sn:
	amo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = amo
	amp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = amp
	amq = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = amq
	amr = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
w:
	DX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < DX {
		goto br
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = DY
	if DY != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
br:
	D1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < D1 {
		goto a
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = D2
	if D2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto a
ep:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D3
	D4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < D4 {
		goto a
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = D5
	if D5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto a
bs:
	DZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < DZ {
		goto eq
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = D0
	if D0 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
eq:
	if lb != 0 {
		D3 = lb
		goto ep
	}
	am0 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am0
	am1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am1
	am2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am2
	am3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto br
sl:
	k1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k1 {
		CX = k1
		goto so
	}
	CW = k1 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = CW
	CX = CW
so:
	k2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k2 == 0 {
		k7 = CX
		goto er
	}
	hq = b + 612
	CY = 8
	Ze = *(*int32)(unsafe.Add(a, uint32(c)+16))
	CZ = Ze + CY
	C0 = 0
	k3 = CO
	k4 = C0
	C1 = C0
sp:
	Zf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = *(*int32)(unsafe.Add(a, uint32(Zf+k4)))
	C2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < C2 {
		goto sq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = C2 + 1
sq:
	Zg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Zh = int32(*(*uint8)(unsafe.Add(a, uint32(Zg)+87)))
	if Zh&4 != 0 {
		goto sr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = k3
	Zi = m.G16
	C3 = *(*int32)(unsafe.Add(a, uint32(Zi)))
	if 1073741823 < C3 {
		goto ss
	}
	Zj = m.G16
	*(*int32)(unsafe.Add(a, uint32(Zj))) = C3 + 1
ss:
	Zk = m.G16
	Fn274(m, b+608, E, Zk)
	a = m.M
st:
	Zo = *(*int32)(unsafe.Add(a, uint32(b)+608))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Zo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	amw = *(*int64)(unsafe.Add(a, uint32(hq)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = amw
	amx = *(*int64)(unsafe.Add(a, uint32(hq)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = amx
	amy = *(*int64)(unsafe.Add(a, uint32(hq)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = amy
	Zp = *(*int32)(unsafe.Add(a, uint32(hq)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Zp
bt:
	DQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < DQ {
		goto es
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = DR
	if DR != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
es:
	DS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < DS {
		goto w
	}
	k5 = DS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k5
	if k5 != 0 {
		k6 = k5
		goto su
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ZG = *(*int32)(unsafe.Add(a, uint32(j)))
	k6 = ZG
su:
	if 1073741823 < k6 {
		goto w
	}
	DT = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = DT
	if DT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto w
sm:
	Fn189(m, b+560)
	a = m.M
	goto sn
sk:
	Za = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Zb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	CP = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn534(m, b+80, l3, Za, Zb, CP)
	a = m.M
	amj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if amj == 1 {
		amk = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = amk
		aml = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aml
		amm = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = amm
		amn = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amn
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dQ = *(*int32)(unsafe.Add(a, uint32(CP)+4))
	CR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < CR {
		goto sv
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = CR + 1
sv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	Zc = Fn318(m, CQ, l2, b+80)
	a = m.M
	CS = Zc & 255
	if CS != 39 {
		CT = CS
		goto sw
	}
	Zd = Fn319(m, CQ, l2)
	a = m.M
	CT = Zd & 255
sw:
	CU = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < CU {
		goto et
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = CV
	if CV != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
et:
	Fn320(m, l0, CT, l2, l3)
	a = m.M
	goto a
er:
	if 1073741823 < k7 {
		goto bu
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k8
	if k8 != 0 {
		k9 = k8
		goto sx
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ZI = *(*int32)(unsafe.Add(a, uint32(j)))
	k9 = ZI
sx:
	if 1073741823 < k9 {
		goto bu
	}
	DU = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = DU
	if DU != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bu:
	ZJ = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if ZJ != -2147483647 {
		goto sy
	}
	D3 = av
	goto ep
sz:
	ZH = *(*int32)(unsafe.Add(a, uint32(j)))
	k7 = ZH
	goto er
sA:
	DM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < DM {
		goto eu
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = DN
	if DN != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
eu:
	DO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < DO {
		goto bt
	}
	DP = DO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = DP
	if DP != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto bt
n:
	goto sA
sB:
	Zq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Zq != 1 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C7 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	C8 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	Zr = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Zr != -2147483647 {
		goto sC
	}
	Fn546(m, b+80, CZ, b+368, l3)
	a = m.M
	Zs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Zs != 0 {
		goto sD
	}
	Zt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Zu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Da = Fn357(m, C9, Zu)
	a = m.M
	if Zt < 1 {
		ht = Da
		goto ev
	}
	m.Env.Free(m, C9)
	a = m.M
	ht = Da
ev:
	hu = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = C8
	hv = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = C7
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ht
	if hu == 0 {
		goto bv
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < Dp {
		goto bv
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = Dq
	if Dq != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bv:
	if hv == 0 {
		goto bw
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Dr {
		goto bw
	}
	Ds = Dr + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = Ds
	if Ds != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
bw:
	amH = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = eV
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = amH
	ZA = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ZA + 44
	ZB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if ZB != 0 {
		goto sE
	}
	Fn452(m, b+80, CO+CY, b+400, l3)
	a = m.M
sF:
	ZE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ZE == 0 {
		goto sG
	}
	amI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = amI
	amJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = amJ
	amK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = amK
	amL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+560)
	a = m.M
	Fn402(m, b+432)
	a = m.M
	goto n
sr:
	C4 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if C4 != 2 {
		goto sH
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+16))
	C5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < C5 {
		goto sI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = C5 + 1
sI:
	T = *(*int32)(unsafe.Add(a, uint32(E)+20))
	C6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < C6 {
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = C6 + 1
sJ:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = T
	Zl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Zm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn545(m, b+80, Zl, Zm, b+368, l3)
	a = m.M
	Zn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Zn != 1 {
		goto sB
	}
	ams = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ams
	amt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = amt
	amu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = amu
	amv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amv
	goto n
sH:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = k3
	Fn589(m, b+608, C4, 2)
	a = m.M
	goto st
x:
	DD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < DD {
		goto ew
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = DE
	if DE != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ew:
	DF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < DF {
		goto ex
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = DG
	if DG != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ex:
	DH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < DH {
		goto ey
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = DI
	if DI != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ey:
	DJ = C1 + 1
	DK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(k2) < uint32(DK) {
		goto sK
	}
	DL = DK
sL:
	if uint32(DL) <= uint32(DJ) {
		goto sz
	}
	k3 = T
	k4 = k4 + 4
	C1 = DJ
	goto sp
sM:
	Zz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ht = Zz
	goto ev
ez:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hr = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = C8
	hs = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = C7
	if hr == 0 {
		goto bx
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < Dh {
		goto bx
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = Di
	if Di != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
bx:
	if hs == 0 {
		goto by
	}
	Dj = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < Dj {
		goto by
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = Dk
	if Dk != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
by:
	if eW == 0 {
		goto bz
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Dl {
		goto bz
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Dm
	if Dm != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bz:
	if eV == 0 {
		goto n
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Dn {
		goto n
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Do
	if Do != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	goto n
sD:
	amD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = amD
	amE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = amE
	amF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = amF
	amG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amG
	goto ez
sC:
	Zv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if Zv != 0 {
		goto sN
	}
	Fn452(m, b+80, CZ, b+368, l3)
	a = m.M
sO:
	Zy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Zy == 0 {
		goto sM
	}
	amz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = amz
	amA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = amA
	amB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = amB
	amC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amC
	goto ez
sN:
	Db = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Dc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Dc {
		goto sP
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = Dc + 1
sP:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dR
	Zw = Fn318(m, Db, b+368, b+560)
	a = m.M
	Dd = Zw & 255
	if Dd != 39 {
		De = Dd
		goto sQ
	}
	Zx = Fn319(m, Db, b+368)
	a = m.M
	De = Zx & 255
sQ:
	Df = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Df {
		goto eA
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Dg
	if Dg != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
eA:
	Fn320(m, b+80, De, b+368, l3)
	a = m.M
	goto sO
sE:
	Dt = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Du = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Du {
		goto sR
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = Du + 1
sR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dS
	ZC = Fn318(m, Dt, b+400, b+328)
	a = m.M
	Dv = ZC & 255
	if Dv != 39 {
		Dw = Dv
		goto sS
	}
	ZD = Fn319(m, Dt, b+400)
	a = m.M
	Dw = ZD & 255
sS:
	Dx = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Dx {
		goto eB
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Dy
	if Dy != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
eB:
	Fn320(m, b+80, Dw, b+400, l3)
	a = m.M
	goto sF
sG:
	ZF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn547(m, b+80, av, ht, ZF)
	a = m.M
	amM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if amM == 1 {
		amN = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = amN
		amO = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = amO
		amP = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = amP
		amQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amQ
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		Fn367(m, b+560)
		a = m.M
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	hx = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	amR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = amR
	if hx == 0 {
		goto bA
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < Dz {
		goto bA
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = DA
	if DA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
bA:
	if hw == 0 {
		goto x
	}
	DB = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < DB {
		goto x
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = DC
	if DC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
	goto x
sK:
	DL = k2
	goto sL
sy:
	DV = 11
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = DV
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = DV
	la = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = la + 43813
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = la + 42205
	ZK = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b + 432
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b + 671
	if ZK != 2 {
		goto sT
	}
	ZL = m.G1
	DW = ZL + 604592
sU:
	ZP = *(*int32)(unsafe.Add(a, uint32(DW)))
	lb = m.Env.PyObject_CallOneArg(m, ZP, av)
	a = m.M
	if lb != 0 {
		goto bs
	}
	Fn286(m, b+80)
	a = m.M
	ZQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ZQ != 0 {
		amS = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = amS
		amT = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = amT
		amU = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = amU
		amV = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = amV
		goto bs
	}
	Fn189(m, b+560)
	a = m.M
	goto bs
sV:
	amW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = amW
	amX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = amX
	amY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = amY
	amZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = amZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto w
sT:
	ZM = m.G1
	Fn449(m, b+80, ZM+604588, b+560)
	a = m.M
	ZN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ZN != 0 {
		goto sV
	}
	ZO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	DW = ZO
	goto sU
sW:
	aaA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aaA
	Fp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Fp {
		goto a
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Fq
	if Fq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
q:
	Fn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Fn {
		goto a
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Fo
	if Fo != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
sX:
	lc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lc {
		Ef = lc
		goto sY
	}
	Ee = lc + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Ee
	Ef = Ee
sY:
	ld = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ld == 0 {
		lk = Ef
		goto eC
	}
	hz = b + 612
	Eg = 8
	Z2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Eh = Z2 + Eg
	Ei = 0
	le = D7
	lf = Ei
	Ej = Ei
sZ:
	Z3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = *(*int32)(unsafe.Add(a, uint32(Z3+lf)))
	Ek = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Ek {
		goto s0
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Ek + 1
s0:
	Z4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Z5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z4)+87)))
	if Z5&4 != 0 {
		goto s1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = le
	Z6 = m.G16
	El = *(*int32)(unsafe.Add(a, uint32(Z6)))
	if 1073741823 < El {
		goto s2
	}
	Z7 = m.G16
	*(*int32)(unsafe.Add(a, uint32(Z7))) = El + 1
s2:
	Z8 = m.G16
	Fn274(m, b+608, F, Z8)
	a = m.M
s3:
	aac = *(*int32)(unsafe.Add(a, uint32(b)+608))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	anm = *(*int64)(unsafe.Add(a, uint32(hz)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = anm
	ann = *(*int64)(unsafe.Add(a, uint32(hz)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ann
	ano = *(*int64)(unsafe.Add(a, uint32(hz)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ano
	aad = *(*int32)(unsafe.Add(a, uint32(hz)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aad
bB:
	Fi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Fi {
		goto eD
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = Fj
	if Fj != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
eD:
	Fk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Fk {
		goto q
	}
	li = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = li
	if li != 0 {
		lj = li
		goto s4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aav = *(*int32)(unsafe.Add(a, uint32(k)))
	lj = aav
s4:
	if 1073741823 < lj {
		goto q
	}
	Fl = lj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Fl
	if Fl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto q
eE:
	ane = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ane
	anf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anf
	ang = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ang
	anh = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = anh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto q
s5:
	Fn189(m, b+560)
	a = m.M
	goto eE
gy:
	D8 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dT = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	D9 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < D9 {
		goto s6
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = D9 + 1
s6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dT
	Z0 = Fn318(m, D8, l2, b+80)
	a = m.M
	Ea = Z0 & 255
	if Ea != 39 {
		Eb = Ea
		goto s7
	}
	Z1 = Fn319(m, D8, l2)
	a = m.M
	Eb = Z1 & 255
s7:
	Ec = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Ec {
		goto eF
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Ed
	if Ed != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
eF:
	Fn320(m, l0, Eb, l2, l3)
	a = m.M
	goto a
b6:
	D7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = Fn544(m)
	a = m.M
	k = m.Env.PyMapping_Items(m, hy)
	a = m.M
	if k != 0 {
		goto sX
	}
	Fn286(m, b+80)
	a = m.M
	am9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if am9 != 1 {
		goto s5
	}
	ana = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ana
	anb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = anb
	anc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = anc
	and = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = and
	goto eE
eC:
	if 1073741823 < lk {
		goto bC
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ll
	if ll != 0 {
		lm = ll
		goto s8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aax = *(*int32)(unsafe.Add(a, uint32(k)))
	lm = aax
s8:
	if 1073741823 < lm {
		goto bC
	}
	Fm = lm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Fm
	if Fm != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bC:
	aay = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if aay != -2147483647 {
		goto s9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	goto a
ta:
	aaw = *(*int32)(unsafe.Add(a, uint32(k)))
	lk = aaw
	goto eC
y:
	E9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < E9 {
		goto eG
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Fa
	if Fa != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
eG:
	Fb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Fb {
		goto eH
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Fc
	if Fc != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
eH:
	Fd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Fd {
		goto eI
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = Fe
	if Fe != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
eI:
	Ff = Ej + 1
	Fg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ld) < uint32(Fg) {
		goto tb
	}
	Fh = Fg
tc:
	if uint32(Fh) <= uint32(Ff) {
		goto ta
	}
	le = U
	lf = lf + 4
	Ej = Ff
	goto sZ
td:
	hI = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = lg
	hJ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = lh
	if hJ == 0 {
		goto bD
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < E5 {
		goto bD
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = E6
	if E6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
bD:
	if hI == 0 {
		goto y
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < E7 {
		goto y
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = E8
	if E8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	goto y
e:
	E1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < E1 {
		goto eJ
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = E2
	if E2 != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
eJ:
	E3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < E3 {
		goto bB
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = E4
	if E4 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto bB
te:
	aae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aae != 1 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Ep = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Eq = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	aaf = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if aaf != -2147483647 {
		goto tf
	}
	Fn546(m, b+80, Eh, b+432, l3)
	a = m.M
	aag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aag != 0 {
		goto tg
	}
	aah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Er = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Es = Fn357(m, Er, aai)
	a = m.M
	if aah < 1 {
		bO = Es
		goto eK
	}
	m.Env.Free(m, Er)
	a = m.M
	bO = Es
eK:
	hC = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = Ep
	hD = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = Eq
	if hD == 0 {
		goto bE
	}
	EH = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < EH {
		goto bE
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = EI
	if EI != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
bE:
	if hC == 0 {
		goto bF
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < EJ {
		goto bF
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = EK
	if EK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
bF:
	lg = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = eY
	lh = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = eZ
	aao = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if aao != 0 {
		goto th
	}
	Fn452(m, b+80, D7+Eg, b+328, l3)
	a = m.M
ti:
	aar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aar == 0 {
		goto tj
	}
	anx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = anx
	anz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anz
	anA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = anA
	anB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = anB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hE = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = lh
	hF = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = lg
	if hE == 0 {
		goto bG
	}
	ER = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < ER {
		goto bG
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = ES
	if ES != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bG:
	if hF == 0 {
		goto bH
	}
	ET = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < ET {
		goto bH
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = EU
	if EU != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
bH:
	aas = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(aas)+uint32(_consts[0])))
	if 0 < aat {
		goto tk
	}
	Fn224(m, bO)
	a = m.M
	goto e
s1:
	Em = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if Em != 2 {
		goto tl
	}
	ah = *(*int32)(unsafe.Add(a, uint32(F)+16))
	En = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < En {
		goto tm
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = En + 1
tm:
	U = *(*int32)(unsafe.Add(a, uint32(F)+20))
	Eo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Eo {
		goto tn
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = Eo + 1
tn:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = U
	Z9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aaa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn545(m, b+80, Z9, aaa, b+432, l3)
	a = m.M
	aab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aab != 1 {
		goto te
	}
	ani = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ani
	anj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anj
	ank = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ank
	anl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = anl
	goto e
tl:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = le
	Fn589(m, b+608, Em, 2)
	a = m.M
	goto s3
to:
	aan = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bO = aan
	goto eK
eL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hA = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = Eq
	hB = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = Ep
	if hA == 0 {
		goto bI
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < Ez {
		goto bI
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = EA
	if EA != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
bI:
	if hB == 0 {
		goto bJ
	}
	EB = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < EB {
		goto bJ
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = EC
	if EC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bJ:
	if eZ == 0 {
		goto bK
	}
	ED = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ED {
		goto bK
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = EE
	if EE != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bK:
	if eY == 0 {
		goto e
	}
	EF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < EF {
		goto e
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = EG
	if EG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	goto e
tg:
	ant = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ant
	anu = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anu
	anv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = anv
	anw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = anw
	goto eL
tf:
	aaj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if aaj != 0 {
		goto tp
	}
	Fn452(m, b+80, Eh, b+432, l3)
	a = m.M
tq:
	aam = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aam == 0 {
		goto to
	}
	anp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = anp
	anq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anq
	anr = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = anr
	ans = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ans
	goto eL
tp:
	Et = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Eu = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Eu {
		goto tr
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = Eu + 1
tr:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dU
	aak = Fn318(m, Et, b+432, b+560)
	a = m.M
	Ev = aak & 255
	if Ev != 39 {
		Ew = Ev
		goto ts
	}
	aal = Fn319(m, Et, b+432)
	a = m.M
	Ew = aal & 255
ts:
	Ex = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Ex {
		goto eM
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Ey
	if Ey != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
eM:
	Fn320(m, b+80, Ew, b+432, l3)
	a = m.M
	goto tq
th:
	EL = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	EM = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < EM {
		goto tt
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = EM + 1
tt:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dV
	aap = Fn318(m, EL, b+328, b+560)
	a = m.M
	EN = aap & 255
	if EN != 39 {
		EO = EN
		goto tu
	}
	aaq = Fn319(m, EL, b+328)
	a = m.M
	EO = aaq & 255
tu:
	EP = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < EP {
		goto eN
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = EQ
	if EQ != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
eN:
	Fn320(m, b+80, EO, b+328, l3)
	a = m.M
	goto ti
tj:
	aau = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn547(m, b+80, aw, bO, aau)
	a = m.M
	anC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if anC != 1 {
		goto td
	}
	anD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = anD
	anE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anE
	anF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = anF
	anG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = anG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hG = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = lh
	hH = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = lg
	if hG == 0 {
		goto bL
	}
	EX = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < EX {
		goto bL
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = EY
	if EY != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
bL:
	if hH == 0 {
		goto e
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < EZ {
		goto e
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = E0
	if E0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	goto e
tk:
	EV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < EV {
		goto e
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = EW
	if EW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto e
tb:
	Fh = ld
	goto tc
s9:
	Fn401(m, b+80, aw)
	a = m.M
	aaz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aaz != 1 {
		goto sW
	}
	anH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = anH
	anI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anI
	anJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = anJ
	anK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = anK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto q
z:
	Gq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Gq {
		goto eO
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Gr
	if Gr != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
eO:
	bP = e1
	lp = lp + 1
	lq = e2
	goto gp
tv:
	aaU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aaV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bP != aaV {
		dY = lq
		goto eP
	}
	hQ = b + 68
	aaW = m.G0
	bQ = aaW - 16
	m.G0 = bQ
	ls = 4
	Gj = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aaX = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	Gk = Gj << 1
	if uint32(ls) < uint32(Gk) {
		goto tw
	}
	lt = ls
tx:
	Gl = 4
	Fn3040(m, bQ+ls, Gj, aaX, lt, Gl, Gl)
	a = m.M
	aaY = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if aaY != 1 {
		goto ty
	}
	aaZ = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	aa0 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	Fn257(m, aaZ, aa0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = a7
	Fn520(m, b+80, b+560, lp)
	a = m.M
	aaJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aaJ != 1 {
		goto tz
	}
	anX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = anX
	anY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anY
	anZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = anZ
	an0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an0
aa:
	Ga = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Ga {
		goto au
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Gb
	if Gb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto au
gq:
	FU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < FU {
		goto eQ
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = FV
	if FV != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
eQ:
	aaG = m.G1
	Fn368(m, b+80, b+68, aaG+494512)
	a = m.M
	FW = 1
	aaH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aaH != FW {
		goto tA
	}
	anT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = anT
	anU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = anU
	anV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = anV
	anW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = anW
	FX = FW
tB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = FX
	Fn411(m, b+560)
	a = m.M
	goto a
tA:
	aaI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aaI
	FX = 0
	goto tB
tz:
	aaK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aaK != 1 {
		e1 = bP
		e2 = lq
		goto z
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	FY = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	aaM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = aaM
	FZ = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = aaL
	aaN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if aaN != 0 {
		goto tC
	}
	Fn452(m, b+80, Ns+8, b+432, l3)
	a = m.M
tD:
	aaQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aaQ != 1 {
		goto tv
	}
	an1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an1
	an2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an2
	an3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an3
	an4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hN = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = FZ
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = FY
	if hN == 0 {
		goto bM
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < F6 {
		goto bM
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = F7
	if F7 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
bM:
	if hO == 0 {
		goto aa
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < F8 {
		goto aa
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = F9
	if F9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
	goto aa
tC:
	F0 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dX = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	F1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < F1 {
		goto tE
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = F1 + 1
tE:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dX
	aaO = Fn318(m, F0, b+432, b+328)
	a = m.M
	F2 = aaO & 255
	if F2 != 39 {
		F3 = F2
		goto tF
	}
	aaP = Fn319(m, F0, b+432)
	a = m.M
	F3 = aaP & 255
tF:
	F4 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < F4 {
		goto eR
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = F5
	if F5 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
eR:
	Fn320(m, b+80, F3, b+432, l3)
	a = m.M
	goto tD
gu:
	Gg = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < Gg {
		goto av
	}
	Gh = Gg + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = Gh
	if Gh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
	goto av
eP:
	*(*int32)(unsafe.Add(a, uint32(dY+bP<<2))) = aaU
	hR = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = FZ
	hS = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = FY
	e0 = bP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e0
	if hR == 0 {
		goto bN
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < Gm {
		goto bN
	}
	Gn = Gm + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = Gn
	if Gn != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
bN:
	if hS == 0 {
		e1 = e0
		e2 = dY
		goto z
	}
	Go = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < Go {
		e1 = e0
		e2 = dY
		goto z
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = Gp
	if Gp != 0 {
		e1 = e0
		e2 = dY
		goto z
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
	e1 = e0
	e2 = dY
	goto z
tG:
	aa2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dY = aa2
	goto eP
tw:
	lt = Gk
	goto tx
ty:
	aa1 = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = lt
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = aa1
	m.G0 = bQ + 16
	goto tG
gm:
	Gw = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < Gw {
		goto ar
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = Gx
	if Gx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
	goto ar
gj:
	GD = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < GD {
		goto ap
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = GE
	if GE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	goto ap
gg:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hV = b + 88
	bS = GH
	lw = 0
	lx = is
tH:
	Fn297(m, b+80, bR)
	a = m.M
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if GJ == 2 {
		goto tI
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aoh = *(*int64)(unsafe.Add(a, uint32(hV)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aoh
	aoi = *(*int64)(unsafe.Add(a, uint32(hV)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aoi
	aoj = *(*int64)(unsafe.Add(a, uint32(hV)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aoj
	aok = *(*int64)(unsafe.Add(a, uint32(hV)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aok
	if GJ&1 == 0 {
		goto tJ
	}
	aol = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aol
	aom = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aom
	aon = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aon
	aoo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
bO:
	GV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < GV {
		goto eS
	}
	GW = GV + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = GW
	if GW != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
eS:
	Fn411(m, b+560)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bS == 0 {
		lC = ly
		goto bZ
	}
	GX = bS
	lz = ly
tK:
	abu = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(lz)))
	abv = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[0])))
	if 0 < abv {
		goto tL
	}
	Fn224(m, hW)
	a = m.M
bP:
	G3 = GX + -1
	if G3 != 0 {
		GX = G3
		lz = lz + 4
		goto tK
	}
	lC = ly
	goto bZ
A:
	Hf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Hf {
		goto eT
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Hg
	if Hg != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
eT:
	bS = e4
	lw = lw + 1
	lx = e5
	goto tH
tM:
	abw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bS != abx {
		d0 = lx
		goto eU
	}
	hX = b + 32
	aby = m.G0
	bT = aby - 16
	m.G0 = bT
	lA = 4
	G7 = *(*int32)(unsafe.Add(a, uint32(hX)))
	abz = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	G9 = G7 << 1
	if uint32(lA) < uint32(G9) {
		goto tN
	}
	lB = lA
tO:
	Ha = 4
	Fn3040(m, bT+lA, G7, abz, lB, Ha, Ha)
	a = m.M
	abA = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if abA != 1 {
		goto tP
	}
	abB = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	abC = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	Fn257(m, abB, abC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
tJ:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a8
	Fn520(m, b+80, b+560, lw)
	a = m.M
	abl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if abl != 1 {
		goto tQ
	}
	aot = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aot
	aou = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aou
	aov = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aov
	aow = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aow
tR:
	GT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < GT {
		goto bO
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = GU
	if GU != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto bO
tI:
	GK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < GK {
		goto eV
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = GL
	if GL != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
eV:
	abi = m.G1
	Fn368(m, b+80, b+32, abi+518284)
	a = m.M
	abj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if abj == 1 {
		aop = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aop
		aoq = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aoq
		aor = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aor
		aos = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aos
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		Fn411(m, b+560)
		a = m.M
		goto a
	}
	GM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abk = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if abk != -2147483647 {
		goto tS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = GM
tT:
	Fn411(m, b+560)
	a = m.M
	goto a
tS:
	Fn413(m, l0, GM, o0, LL)
	a = m.M
	goto tT
tQ:
	abm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if abm != 1 {
		e4 = bS
		e5 = lx
		goto A
	}
	abn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aox = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	abo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = abo
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = abn
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aox
	abp = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = abp + 44
	abq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if abq != 0 {
		goto tU
	}
	Fn452(m, b+80, LM+8, b+400, l3)
	a = m.M
tV:
	abt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if abt == 0 {
		goto tM
	}
	aoy = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aoy
	aoz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aoz
	aoA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aoA
	aoB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+328)
	a = m.M
	goto tR
tU:
	GN = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	dZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	GO = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < GO {
		goto tW
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = GO + 1
tW:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dZ
	abr = Fn318(m, GN, b+400, b+432)
	a = m.M
	GP = abr & 255
	if GP != 39 {
		GQ = GP
		goto tX
	}
	abs = Fn319(m, GN, b+400)
	a = m.M
	GQ = abs & 255
tX:
	GR = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < GR {
		goto eW
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = GS
	if GS != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
eW:
	Fn320(m, b+80, GQ, b+400, l3)
	a = m.M
	goto tV
tL:
	GY = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < GY {
		goto bP
	}
	GZ = GY + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = GZ
	if GZ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	goto bP
eU:
	*(*int32)(unsafe.Add(a, uint32(d0+bS<<2))) = abw
	hY = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	hZ = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	aoC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = aoC
	e3 = bS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e3
	if hY == 0 {
		goto bQ
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < Hb {
		goto bQ
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = Hc
	if Hc != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
bQ:
	if hZ == 0 {
		e4 = e3
		e5 = d0
		goto A
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < Hd {
		e4 = e3
		e5 = d0
		goto A
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = He
	if He != 0 {
		e4 = e3
		e5 = d0
		goto A
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
	e4 = e3
	e5 = d0
	goto A
tY:
	abE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d0 = abE
	goto eU
tN:
	lB = G9
	goto tO
tP:
	abD = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(hX))) = lB
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = abD
	m.G0 = bT + 16
	goto tY
bV:
	if 1073741823 < lM {
		goto eX
	}
	HU = lM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = HU
	if HU != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
eX:
	ab5 = m.G1
	Fn368(m, b+80, b+20, ab5+494512)
	a = m.M
	HV = 1
	ab6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab6 != HV {
		goto tZ
	}
	aoL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aoL
	aoM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aoM
	aoN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aoN
	aoO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoO
	HW = HV
t0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = HW
	Fn411(m, b+600)
	a = m.M
	goto a
t1:
	ab4 = *(*int32)(unsafe.Add(a, uint32(l)))
	lM = ab4
	goto bV
B:
	HP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < HP {
		goto eY
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = HQ
	if HQ != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
eY:
	HR = lH + 1
	HS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(lE) < uint32(HS) {
		goto t2
	}
	HT = HS
t3:
	if uint32(HR) < uint32(HT) {
		lG = lG + 4
		bU = e7
		lH = HR
		lI = e8
		goto ga
	}
	goto t1
t4:
	abV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	abW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bU != abW {
		d2 = lI
		goto eZ
	}
	h3 = b + 20
	abX = m.G0
	bV = abX - 16
	m.G0 = bV
	lK = 4
	HI = *(*int32)(unsafe.Add(a, uint32(h3)))
	abY = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	HJ = HI << 1
	if uint32(lK) < uint32(HJ) {
		goto t5
	}
	lL = lK
t6:
	HK = 4
	Fn3040(m, bV+lK, HI, abY, lL, HK, HK)
	a = m.M
	abZ = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if abZ != 1 {
		goto t7
	}
	ab0 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	ab1 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	Fn257(m, ab0, ab1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	abL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if abL != 1 {
		e7 = bU
		e8 = lI
		goto B
	}
	abM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Hn = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	abN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = abN
	Ho = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = abM
	abO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if abO != 0 {
		goto t8
	}
	Fn452(m, b+80, LG+8, b+328, l3)
	a = m.M
t9:
	abR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if abR == 0 {
		goto t4
	}
	aoH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aoH
	aoI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aoI
	aoJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aoJ
	aoK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aoK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h0 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = Ho
	h1 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = Hn
	if h0 == 0 {
		goto bR
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < Hv {
		goto bR
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = Hw
	if Hw != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
bR:
	if h1 == 0 {
		goto F
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < Hx {
		goto F
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = Hy
	if Hy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	goto F
t8:
	Hp = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Hq = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Hq {
		goto ua
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = Hq + 1
ua:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = d1
	abP = Fn318(m, Hp, b+328, b+560)
	a = m.M
	Hr = abP & 255
	if Hr != 39 {
		Hs = Hr
		goto ub
	}
	abQ = Fn319(m, Hp, b+328)
	a = m.M
	Hs = abQ & 255
ub:
	Ht = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Ht {
		goto e0
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Hu
	if Hu != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
e0:
	Fn320(m, b+80, Hs, b+328, l3)
	a = m.M
	goto t9
gf:
	HF = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < HF {
		goto am
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = HG
	if HG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
	goto am
eZ:
	*(*int32)(unsafe.Add(a, uint32(d2+bU<<2))) = abV
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = Ho
	h5 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = Hn
	e6 = bU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e6
	if h4 == 0 {
		goto bS
	}
	HL = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < HL {
		goto bS
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = HM
	if HM != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
bS:
	if h5 == 0 {
		e7 = e6
		e8 = d2
		goto B
	}
	HN = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < HN {
		e7 = e6
		e8 = d2
		goto B
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = HO
	if HO != 0 {
		e7 = e6
		e8 = d2
		goto B
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
	e7 = e6
	e8 = d2
	goto B
uc:
	ab3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d2 = ab3
	goto eZ
t5:
	lL = HJ
	goto t6
t7:
	ab2 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(h3))) = lL
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = ab2
	m.G0 = bV + 16
	goto uc
t2:
	HT = lE
	goto t3
tZ:
	ab7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab7
	HW = 0
	goto t0
f7:
	aca = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[0])))
	if !(0 < acb) {
		Fn224(m, d3)
		a = m.M
		goto a
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < H0 {
		goto a
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = H1
	if H1 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	goto a
f4:
	Fn356(m, b+80, G)
	a = m.M
	ack = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ack == 1 {
		aoT = *(*int64)(unsafe.Add(a, uint32(b)+92))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aoT
		aoU = *(*int64)(unsafe.Add(a, uint32(b)+100))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aoU
		aoV = *(*int64)(unsafe.Add(a, uint32(b)+108))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aoV
		acl = *(*int32)(unsafe.Add(a, uint32(b)+116))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = acl
		acm = *(*int32)(unsafe.Add(a, uint32(b)+88))
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = acm
		goto a
	}
	acn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aco = *(*int32)(unsafe.Add(a, uint32(b)+88))
	acp = Fn357(m, acn, aco)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = acp
	goto a
fZ:
	H7 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < H7 {
		h6 = b0
		h7 = d7
		h8 = ii
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = H7 + 1
	h6 = b0
	h7 = d7
	h8 = ii
	goto D
fW:
	H8 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	H9 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < H9 {
		goto ud
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = H9 + 1
ud:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	acu = Fn318(m, H8, b+560, b+80)
	a = m.M
	Ia = acu & 255
	if Ia != 39 {
		Ib = Ia
		goto ue
	}
	acv = Fn319(m, H8, b+560)
	a = m.M
	Ib = acv & 255
ue:
	Ic = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Ic {
		goto e1
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Id
	if Id != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
e1:
	Fn320(m, l0, Ib, b+560, l3)
	a = m.M
	goto fX
fY:
	Ii = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Ii {
		goto a
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Ij
	if Ij != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	goto a
fV:
	Ik = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Ik {
		ib = d6
		ic = bX
		id = fa
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = Ik + 1
	ib = d6
	ic = bX
	id = fa
	goto C
fS:
	Il = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	d5 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	Im = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Im {
		goto uf
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = Im + 1
uf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	acB = Fn318(m, Il, b+560, b+80)
	a = m.M
	In = acB & 255
	if In != 39 {
		Io = In
		goto ug
	}
	acC = Fn319(m, Il, b+560)
	a = m.M
	Io = acC & 255
ug:
	Ip = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Ip {
		goto e2
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Iq
	if Iq != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
e2:
	Fn320(m, l0, Io, b+560, l3)
	a = m.M
	goto fT
fU:
	Iv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Iv {
		goto a
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Iw
	if Iw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto a
}
func Fn607(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn608(m, l0)
	return a
}
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gm, q, v, aT, bo, cT, gn, C, gp, gq, cU, w, gr, r, gs, gt int32
	var E, cV, gu, bp, F, b7, gv, gw, cW, G, gx, gy, cX, b8, gz, gA int32
	var cY, H, gB, gC, gD, bq, gE, d, gF, gG, gH, gI, gJ, gK, gL, cZ int32
	var a2, c0, c1, c2, c3, s, br, I, c4, gM, bs, J, b9, gN, gO, c5 int32
	var K, gP, gQ, c6, ca, gR, gS, c7, L, gT, gU, gV, bt, gW, e, gX int32
	var gY, gZ, g0, g1, g2, g3, c8, c9, da, db, g4, dc, dd, de, g5, g6 int32
	var D, g7, g8, x, g9, t, ha, hb, N, df, hc, bu, O, cb, hd, he int32
	var dg, P, hf, hg, dh, cc, hh, hi, di, Q, hj, hk, hl, bv, hm, f int32
	var hn, ho, hp, hq, hr, hs, ht, dj, a3, dk, dl, dm, dn, u, bw, R int32
	var do, hu, bx, S, cd, hv, hw, dp, T, hx, hy, dq, ce, hz, hA, dr int32
	var U, hB, hC, hD, by, hE, g, hF, hG, hH, hI, hJ, hK, hL, ds, dt int32
	var du, dv, hM, dw, dx, dy, hN, dz, hO, hP, dA, V, hQ, hR, dB, dC int32
	var hS, hT, dD, W, hU, hV, dE, dF, hW, hX, dG, X, hY, hZ, dH, dI int32
	var h0, h1, dJ, Y, h2, h3, dK, a4, dL, cf, h4, h5, h6, dM, Z, h7 int32
	var h8, a5, dN, cg, h9, dO, ia, ib, dP, aa, ic, id, dQ, ch, ie, a6 int32
	var ig, dR, ih, ii, dS, ab, ij, ik, dT, il, ac, im, a7, dU, ci, in int32
	var io, ip, dV, ad, iq, ir, a8, dW, is, dX, it, iu, dY, ae, iv, iw int32
	var dZ, cj, ix, a9, iy, d0, iz, iA, d1, af, iB, iC, d2, iD, ag, iE int32
	var d3, bz, bA, d4, ck, ah, bB, b, aU, iF, aV, aW, bC, cl, d5, iG int32
	var iH, d6, ai, iI, iJ, cm, iK, iL, d7, aj, iM, iN, y, z, aX, d8 int32
	var d9, cn, co, ba, bD, cp, iO, iP, ea, ak, iQ, iR, cq, iS, iT, eb int32
	var al, iU, iV, cr, iW, iX, ec, am, iY, iZ, ed, cs, i0, i1, ee, an int32
	var i2, i3, bb, i4, p, i5, i6, bE, ct, bF, i7, i8, bG, i9, h, ja int32
	var jb, jc, jd, je, jf, jg, ef, jh, ji, jj, eg, jk, bH, jl, i, jm int32
	var jn, jo, jp, jq, jr, js, bI, jt, bJ, ju, j, jv, jw, jx, jy, jz int32
	var jA, jB, eh, jC, jD, ei, ao, jE, jF, ej, bK, bc, ek, cu, jG, jH int32
	var jI, el, ap, jJ, jK, bd, em, cv, jL, en, jM, jN, eo, aq, jO, jP int32
	var jQ, jR, ep, ar, jS, jT, eq, jU, as, jV, cw, cx, er, jW, jX, es int32
	var at, jY, jZ, j0, j1, et, au, j2, j3, j4, j5, eu, av, j6, j7, ev int32
	var be, ew, cy, j8, j9, ka, ex, aw, kb, kc, bf, ey, cz, kd, ez, ke int32
	var kf, eA, ax, kg, kh, eB, cA, ki, bg, kj, eC, kk, kl, eD, ay, km int32
	var kn, eE, ko, az, kp, bh, eF, cB, kq, kr, ks, eG, aA, kt, ku, bi int32
	var eH, kv, eI, kw, kx, eJ, aB, ky, kz, eK, cC, kA, bj, kB, eL, kC int32
	var kD, eM, aC, kE, kF, eN, kG, aD, kH, eO, aY, bL, cD, cE, kI, bk int32
	var bM, c, aS, kJ, aZ, a0, bN, cF, bO, kK, eP, kL, kM, eQ, aE, kN int32
	var kO, cG, kP, kQ, kR, eR, aF, kS, kT, A, B, a1, eS, eT, cH, cI int32
	var bl, bP, cJ, kU, kV, eU, aG, kW, kX, cK, kY, kZ, eV, aH, k0, k1 int32
	var cL, k2, k3, eW, aI, k4, k5, eX, cM, bQ, k6, k7, k8, eY, aJ, k9 int32
	var la, lb, bR, lc, k, ld, le, lf, lg, lh, li, lj, bS, lk, bT, ll int32
	var l, lm, ln, lo, lp, lq, lr, ls, o, lt, lu, cN, bU, cO, bV, lv int32
	var lw, bW, lx, n, ly, lz, lA, lB, lC, lD, lE, eZ, lF, lG, e0, aK int32
	var lH, lI, e1, bm, e2, cP, lJ, lK, lL, e3, aL, lM, lN, bn, e4, cQ int32
	var lO, e5, lP, lQ, e6, aM, lR, lS, lT, lU, e7, aN, lV, lW, e8, lX int32
	var aO, lY, cR, cS, e9, lZ, l3, fa, aP, l4, l5, l6, l7, fb, aQ, l8 int32
	var l9, ma, mb, fc, aR, mc, md, fd int32
	var fe, ff, bX, fg, fh, fi, fj, bY, fk, fl, fm, fn, bZ, fo, fp, fq int64
	var fr, b0, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, b1, fK, fL, b2, fM, fN, b3, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var b4, f9, ga, b5, gb, gc, b6, gd, ge, gf, gg, gh, gi, gj, gk, gl int64
	_ = kK
	gm = m.G0
	q = gm - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aT) < uint32(v) {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cT == 0 {
		goto A
	}
	if bo&1 == 0 {
		goto B
	}
A:
	gn = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if gn != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if gp != 0 {
		goto D
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aY = gq
	bL = C
g:
	if uint32(aT) <= uint32(aY) {
		fd = bL
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(cD) < uint32(aY) {
		goto E
	}
	cE = cD
F:
	kI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = aY
	bM = bL
G:
	if bk == cE {
		goto H
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) <= uint32(bM) {
		e9 = bM
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI+bk))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+44+kJ))))
	a0 = bM
I:
	bN = *(*int32)(unsafe.Add(a, uint32(aS+a0<<2)))
	switch bN&255 + -254 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	A = a0 + 2
	if uint32(c) < uint32(A) {
		goto L
	}
	B = int32(uint32(bN)>>2)&63 + base.B2i32(bN&3 != 0)
	a1 = c - A
	if uint32(a1) < uint32(B) {
		goto M
	}
	eS = 2
	eT = -1
	cH = B << (uint(eS) % 32)
	cI = aS + A<<(uint(eS)%32)
N:
	if cH == 0 {
		goto j
	}
	bl = eT + 1
	bP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if aZ == bP&255 {
		goto O
	}
	if aZ == int32(uint32(bP)>>8)&255 {
		goto P
	}
	if aZ == int32(uint32(bP)>>16)&255 {
		goto Q
	}
	if aZ != int32(uint32(bP)>>24) {
		eT = bl
		cH = cH + -4
		cI = cI + 4
		goto N
	}
	cJ = B + A + bl<<2 + 3
	if uint32(cJ) < uint32(c) {
		bQ = cJ
		goto c
	}
	kU = m.G1
	kV = m.G0
	eU = 32
	aG = kV - eU
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cJ
	kW = m.G2
	f5 = base.I64_extend_i32_u(kW+eU) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = f5 | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = f5 | base.I64_extend_i32_u(aG+12)
	kX = m.G1
	Fn217(m, kX+1375, aG+16, kU+533140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = q + 16
	return
k:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = eO
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(l2))) = eO
	aY = v
	bL = w
	goto g
l:
	if uint32(E) <= uint32(bh) {
		goto R
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bp+bh<<2)))
	if eF <= -1 {
		goto S
	}
	cB = c3 + bh
	if uint32(E) <= uint32(cB) {
		goto T
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bp+cB<<2)))
	bi = kq
U:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(eH) <= uint32(bi) {
		goto V
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(kv+bi<<2)))
	if uint32(v) < uint32(eI) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = v - eI
	goto a
m:
	if uint32(I) <= uint32(be) {
		goto X
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bs+be<<2)))
	if ew <= -1 {
		goto Y
	}
	cy = de + be
	if uint32(I) <= uint32(cy) {
		goto Z
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bs+cy<<2)))
	bf = j8
aa:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ey) <= uint32(bf) {
		goto ab
	}
	cz = g5 + 1
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(kd+bf<<2)))
	if uint32(cz) < uint32(ez) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cz - ez
	goto a
d:
	if uint32(aT) <= uint32(bz) {
		ev = bA
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = bz
	bB = bA
ad:
	if uint32(ck) <= uint32(ah) {
		goto ae
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bB) < uint32(b) {
		goto af
	}
	er = bB
ag:
	jW = m.G1
	jX = m.G0
	es = 32
	at = jX - es
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = er
	jY = m.G2
	fU = base.I64_extend_i32_u(jY+es) << 32
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = fU | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = fU | base.I64_extend_i32_u(at+12)
	jZ = m.G1
	Fn217(m, jZ+1375, at+16, jW+533092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d3
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(l2))) = d3
	bz = v
	bA = x
	goto d
p:
	if uint32(N) <= uint32(a7) {
		goto ah
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bu+a7<<2)))
	if dU <= -1 {
		goto ai
	}
	ci = dn + a7
	if uint32(N) <= uint32(ci) {
		goto aj
	}
	in = *(*int32)(unsafe.Add(a, uint32(bu+ci<<2)))
	a8 = in
ak:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dW) <= uint32(a8) {
		goto al
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(is+a8<<2)))
	if uint32(v) < uint32(dX) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = v - dX
	goto a
q:
	if uint32(R) <= uint32(a4) {
		goto an
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bx+a4<<2)))
	if dL <= -1 {
		goto ao
	}
	cf = dy + a4
	if uint32(R) <= uint32(cf) {
		goto ap
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bx+cf<<2)))
	a5 = h4
aq:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dN) <= uint32(a5) {
		goto ar
	}
	cg = hN + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(h9+a5<<2)))
	if uint32(cg) < uint32(dO) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cg - dO
	goto a
at:
	dK = 2
	a4 = S + int32(uint32(S)>>(uint(dK)%32)) + base.B2i32(S&3 != 0) + dK
	goto q
au:
	dI = 0
	h0 = m.G1
	h1 = m.G0
	dJ = 32
	Y = h1 - dJ
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dI
	h2 = m.G2
	fx = base.I64_extend_i32_u(h2+dJ) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = fx | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = fx | base.I64_extend_i32_u(Y+12)
	h3 = m.G1
	Fn217(m, h3+1375, Y+16, h0+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dH = 2
	a7 = O + int32(uint32(O)>>(uint(dH)%32)) + base.B2i32(O&3 != 0) + dH
	goto p
aw:
	dF = 0
	hW = m.G1
	hX = m.G0
	dG = 32
	X = hX - dG
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dF
	hY = m.G2
	fw = base.I64_extend_i32_u(hY+dG) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = fw | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = fw | base.I64_extend_i32_u(X+12)
	hZ = m.G1
	Fn217(m, hZ+1375, X+16, hW+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dE = 2
	be = J + int32(uint32(J)>>(uint(dE)%32)) + base.B2i32(J&3 != 0) + dE
	goto m
ay:
	dC = 0
	hS = m.G1
	hT = m.G0
	dD = 32
	W = hT - dD
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dC
	hU = m.G2
	fv = base.I64_extend_i32_u(hU+dD) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = fv | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = fv | base.I64_extend_i32_u(W+12)
	hV = m.G1
	Fn217(m, hV+1375, W+16, hS+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dB = 2
	bh = F + int32(uint32(F)>>(uint(dB)%32)) + base.B2i32(F&3 != 0) + dB
	goto l
aA:
	dz = 0
	hO = m.G1
	hP = m.G0
	dA = 32
	V = hP - dA
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = dz
	hQ = m.G2
	fu = base.I64_extend_i32_u(hQ+dA) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = fu | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = fu | base.I64_extend_i32_u(V+12)
	hR = m.G1
	Fn217(m, hR+1375, V+16, hO+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if g6 != 1 {
		goto aB
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if g7 != 0 {
		goto aC
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bz = g8
	bA = D
	goto d
D:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(s) < uint32(C) {
		goto aD
	}
	if s == C {
		goto ay
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	I = s - C
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = gM + C<<2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if J != 255 {
		goto aE
	}
	b9 = c4 + 2
	if uint32(b9) < uint32(I) {
		c8 = b9
		goto r
	}
	gN = m.G1
	gO = m.G0
	c5 = 32
	K = gO - c5
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b9
	gP = m.G2
	fi = base.I64_extend_i32_u(gP+c5) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = fi | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = fi | base.I64_extend_i32_u(K+12)
	gQ = m.G1
	Fn217(m, gQ+1375, K+16, gN+529432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if bo&1 != 0 {
		goto aF
	}
	cU = 316
aG:
	w = *(*int32)(unsafe.Add(a, uint32(l0+cU)))
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(gr) <= uint32(w+-1) {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) < uint32(w) {
		goto aH
	}
	if r == w {
		goto aA
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	gt = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	E = r - w
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bp = gu + w<<2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if F != 255 {
		goto aI
	}
	b7 = cV + 2
	if uint32(b7) < uint32(E) {
		cZ = b7
		goto s
	}
	gv = m.G1
	gw = m.G0
	cW = 32
	G = gw - cW
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b7
	gx = m.G2
	fe = base.I64_extend_i32_u(gx+cW) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fe | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fe | base.I64_extend_i32_u(G+12)
	gy = m.G1
	Fn217(m, gy+1375, G+16, gv+529432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cU = 320
	goto aG
s:
	if gs != 0 {
		goto aJ
	}
	a2 = 0
aK:
	c0 = *(*int32)(unsafe.Add(a, uint32(bp+cZ<<2)))
	if -1 < c0 {
		goto aL
	}
	c1 = 1
aM:
	if uint32(c1) <= uint32(a2) {
		goto k
	}
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c2
	c3 = a2 + c2
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = c3
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if F != 255 {
		goto az
	}
	bh = cV + 2
	goto l
aH:
	gD = m.G1
	bq = gD + 533284
	gE = m.G0
	d = gE - 32
	m.G0 = d
	if uint32(r) < uint32(w) {
		goto aN
	}
	if uint32(r) < uint32(r) {
		goto aO
	}
	gF = m.G2
	bX = base.I64_extend_i32_u(gF+32) << 32
	if uint32(w) <= uint32(r) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX | base.I64_extend_i32_u(d+8)
	gG = m.G1
	Fn217(m, gG+1206, d+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cX = 2
	b8 = F + int32(uint32(F)>>(uint(cX)%32)) + base.B2i32(F&3 != 0) + cX
	if uint32(b8) < uint32(E) {
		cZ = b8
		goto s
	}
	gz = m.G1
	gA = m.G0
	cY = 32
	H = gA - cY
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b8
	gB = m.G2
	ff = base.I64_extend_i32_u(gB+cY) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ff | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = ff | base.I64_extend_i32_u(H+12)
	gC = m.G1
	Fn217(m, gC+1375, H+16, gz+529448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX | base.I64_extend_i32_u(d+8)
	gL = m.G1
	Fn217(m, gL+1881, d+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	gJ = m.G2
	fh = base.I64_extend_i32_u(gJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fh | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fh | base.I64_extend_i32_u(d+8)
	gK = m.G1
	Fn217(m, gK+1881, d+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	gH = m.G2
	fg = base.I64_extend_i32_u(gH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fg | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fg | base.I64_extend_i32_u(d+8)
	gI = m.G1
	Fn217(m, gI+1824, d+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	a2 = gt
	goto aK
aL:
	c1 = c0
	goto aM
r:
	c9 = *(*int32)(unsafe.Add(a, uint32(bs+c8<<2)))
	if -1 < c9 {
		goto aQ
	}
	da = 1
aR:
	if uint32(br) < uint32(da) {
		goto aS
	}
	db = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = db
	*(*int32)(unsafe.Add(a, uint32(l2))) = db
	g4 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dc = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = dc
	aY = dc
	bL = C
	goto g
aD:
	gV = m.G1
	bt = gV + 533284
	gW = m.G0
	e = gW - 32
	m.G0 = e
	if uint32(s) < uint32(C) {
		goto aT
	}
	if uint32(s) < uint32(s) {
		goto aU
	}
	gX = m.G2
	bY = base.I64_extend_i32_u(gX+32) << 32
	if uint32(C) <= uint32(s) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bY | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bY | base.I64_extend_i32_u(e+8)
	gY = m.G1
	Fn217(m, gY+1206, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	c6 = 2
	ca = J + int32(uint32(J)>>(uint(c6)%32)) + base.B2i32(J&3 != 0) + c6
	if uint32(ca) < uint32(I) {
		c8 = ca
		goto r
	}
	gR = m.G1
	gS = m.G0
	c7 = 32
	L = gS - c7
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ca
	gT = m.G2
	fj = base.I64_extend_i32_u(gT+c7) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = fj | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = fj | base.I64_extend_i32_u(L+12)
	gU = m.G1
	Fn217(m, gU+1375, L+16, gR+529448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bY | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bY | base.I64_extend_i32_u(e+8)
	g3 = m.G1
	Fn217(m, g3+1881, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	g1 = m.G2
	fl = base.I64_extend_i32_u(g1+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fl | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fl | base.I64_extend_i32_u(e+8)
	g2 = m.G1
	Fn217(m, g2+1881, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	gZ = m.G2
	fk = base.I64_extend_i32_u(gZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fk | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fk | base.I64_extend_i32_u(e+8)
	g0 = m.G1
	Fn217(m, g0+1824, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dd
	de = br + dd
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = de
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if J != 255 {
		goto ax
	}
	be = c4 + 2
	goto m
aQ:
	da = c9
	goto aR
aC:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) < uint32(D) {
		goto aW
	}
	if u == D {
		goto au
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	R = u - D
	do = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = hu + D<<2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if S != 255 {
		goto aX
	}
	cd = do + 2
	if uint32(cd) < uint32(R) {
		ds = cd
		goto t
	}
	hv = m.G1
	hw = m.G0
	dp = 32
	T = hw - dp
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cd
	hx = m.G2
	fq = base.I64_extend_i32_u(hx+dp) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = fq | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = fq | base.I64_extend_i32_u(T+12)
	hy = m.G1
	Fn217(m, hy+1375, T+16, hv+529432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(g9) <= uint32(x+-1) {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(x) {
		goto aY
	}
	if t == x {
		goto aw
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	N = t - x
	df = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = hc + x<<2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if O != 255 {
		goto aZ
	}
	cb = df + 2
	if uint32(cb) < uint32(N) {
		dj = cb
		goto u
	}
	hd = m.G1
	he = m.G0
	dg = 32
	P = he - dg
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cb
	hf = m.G2
	fm = base.I64_extend_i32_u(hf+dg) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = fm | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = fm | base.I64_extend_i32_u(P+12)
	hg = m.G1
	Fn217(m, hg+1375, P+16, hd+529432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if ha != 0 {
		goto a0
	}
	a3 = 0
a1:
	dk = *(*int32)(unsafe.Add(a, uint32(bu+dj<<2)))
	if -1 < dk {
		goto a2
	}
	dl = 1
a3:
	if uint32(dl) <= uint32(a3) {
		goto o
	}
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dm
	dn = a3 + dm
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = dn
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if O != 255 {
		goto av
	}
	a7 = df + 2
	goto p
aY:
	hl = m.G1
	bv = hl + 533284
	hm = m.G0
	f = hm - 32
	m.G0 = f
	if uint32(t) < uint32(x) {
		goto a4
	}
	if uint32(t) < uint32(t) {
		goto a5
	}
	hn = m.G2
	bZ = base.I64_extend_i32_u(hn+32) << 32
	if uint32(x) <= uint32(t) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bZ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bZ | base.I64_extend_i32_u(f+8)
	ho = m.G1
	Fn217(m, ho+1206, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dh = 2
	cc = O + int32(uint32(O)>>(uint(dh)%32)) + base.B2i32(O&3 != 0) + dh
	if uint32(cc) < uint32(N) {
		dj = cc
		goto u
	}
	hh = m.G1
	hi = m.G0
	di = 32
	Q = hi - di
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cc
	hj = m.G2
	fn = base.I64_extend_i32_u(hj+di) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = fn | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = fn | base.I64_extend_i32_u(Q+12)
	hk = m.G1
	Fn217(m, hk+1375, Q+16, hh+529448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bZ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bZ | base.I64_extend_i32_u(f+8)
	ht = m.G1
	Fn217(m, ht+1881, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	hr = m.G2
	fp = base.I64_extend_i32_u(hr+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fp | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fp | base.I64_extend_i32_u(f+8)
	hs = m.G1
	Fn217(m, hs+1881, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	hp = m.G2
	fo = base.I64_extend_i32_u(hp+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fo | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fo | base.I64_extend_i32_u(f+8)
	hq = m.G1
	Fn217(m, hq+1824, f+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	a3 = hb
	goto a1
a2:
	dl = dk
	goto a3
t:
	dt = *(*int32)(unsafe.Add(a, uint32(bx+ds<<2)))
	if -1 < dt {
		goto a7
	}
	du = 1
a8:
	if uint32(bw) < uint32(du) {
		goto a9
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dv
	*(*int32)(unsafe.Add(a, uint32(l2))) = dv
	hM = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dw = hM + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = dw
	bz = dw
	bA = D
	goto d
aW:
	hD = m.G1
	by = hD + 533284
	hE = m.G0
	g = hE - 32
	m.G0 = g
	if uint32(u) < uint32(D) {
		goto ba
	}
	if uint32(u) < uint32(u) {
		goto bb
	}
	hF = m.G2
	b0 = base.I64_extend_i32_u(hF+32) << 32
	if uint32(D) <= uint32(u) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b0 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b0 | base.I64_extend_i32_u(g+8)
	hG = m.G1
	Fn217(m, hG+1206, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	dq = 2
	ce = S + int32(uint32(S)>>(uint(dq)%32)) + base.B2i32(S&3 != 0) + dq
	if uint32(ce) < uint32(R) {
		ds = ce
		goto t
	}
	hz = m.G1
	hA = m.G0
	dr = 32
	U = hA - dr
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ce
	hB = m.G2
	fr = base.I64_extend_i32_u(hB+dr) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = fr | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = fr | base.I64_extend_i32_u(U+12)
	hC = m.G1
	Fn217(m, hC+1375, U+16, hz+529448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b0 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b0 | base.I64_extend_i32_u(g+8)
	hL = m.G1
	Fn217(m, hL+1881, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	hJ = m.G2
	ft = base.I64_extend_i32_u(hJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ft | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ft | base.I64_extend_i32_u(g+8)
	hK = m.G1
	Fn217(m, hK+1881, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	hH = m.G2
	fs = base.I64_extend_i32_u(hH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fs | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fs | base.I64_extend_i32_u(g+8)
	hI = m.G1
	Fn217(m, hI+1824, g+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = dx
	dy = bw + dx
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = dy
	hN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if S != 255 {
		goto at
	}
	a4 = do + 2
	goto q
a7:
	du = dt
	goto a8
as:
	dT = m.G1
	il = m.G0
	ac = il - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dT + 206688
	im = 1
	*(*uint16)(unsafe.Add(a, uint32(ac)+28)) = uint16(im)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = dT + 527568
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ac + 12
	Fn2772(m, ac+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ih = m.G1
	ii = m.G0
	dS = 32
	ab = ii - dS
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = a5
	ij = m.G2
	fA = base.I64_extend_i32_u(ij+dS) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = fA | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = fA | base.I64_extend_i32_u(ab+12)
	ik = m.G1
	Fn217(m, ik+1375, ab+16, ih+533252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	dQ = 0
	ch = m.G1
	ie = m.G0
	a6 = ie - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ch + 212140
	ig = m.G1
	dR = ig + 521820
	Fn784(m, dQ, a6+8, dR, a6+12, dR, dQ, ch, ch+529416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ia = m.G1
	ib = m.G0
	dP = 32
	aa = ib - dP
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = a4
	ic = m.G2
	fz = base.I64_extend_i32_u(ic+dP) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = fz | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = fz | base.I64_extend_i32_u(aa+12)
	id = m.G1
	Fn217(m, id+1375, aa+16, ia+529384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if bw != 0 {
		goto bd
	}
	a5 = dL & 2147483647
	goto aq
ap:
	h5 = m.G1
	h6 = m.G0
	dM = 32
	Z = h6 - dM
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cf
	h7 = m.G2
	fy = base.I64_extend_i32_u(h7+dM) << 32
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = fy | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = fy | base.I64_extend_i32_u(Z+12)
	h8 = m.G1
	Fn217(m, h8+1375, Z+16, h5+529400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	d2 = m.G1
	iD = m.G0
	ag = iD - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = d2 + 206688
	iE = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+28)) = uint16(iE)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = d2 + 527568
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ag + 12
	Fn2772(m, ag+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	iz = m.G1
	iA = m.G0
	d1 = 32
	af = iA - d1
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a8
	iB = m.G2
	fD = base.I64_extend_i32_u(iB+d1) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = fD | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = fD | base.I64_extend_i32_u(af+12)
	iC = m.G1
	Fn217(m, iC+1375, af+16, iz+533252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	dZ = 0
	cj = m.G1
	ix = m.G0
	a9 = ix - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cj + 212140
	iy = m.G1
	d0 = iy + 521820
	Fn784(m, dZ, a9+8, d0, a9+12, d0, dZ, cj, cj+529416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	it = m.G1
	iu = m.G0
	dY = 32
	ae = iu - dY
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a7
	iv = m.G2
	fC = base.I64_extend_i32_u(iv+dY) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = fC | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = fC | base.I64_extend_i32_u(ae+12)
	iw = m.G1
	Fn217(m, iw+1375, ae+16, it+529384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if a3 != 0 {
		goto be
	}
	a8 = dU & 2147483647
	goto ak
aj:
	io = m.G1
	ip = m.G0
	dV = 32
	ad = ip - dV
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ci
	iq = m.G2
	fB = base.I64_extend_i32_u(iq+dV) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = fB | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = fB | base.I64_extend_i32_u(ad+12)
	ir = m.G1
	Fn217(m, ir+1375, ad+16, io+529400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ev
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	goto a
ae:
	j4 = m.G1
	j5 = m.G0
	eu = 32
	av = j5 - eu
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ah
	j6 = m.G2
	fW = base.I64_extend_i32_u(j6+eu) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = fW | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = fW | base.I64_extend_i32_u(av+12)
	j7 = m.G1
	Fn217(m, j7+1375, av+16, j4+518932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	j0 = m.G1
	j1 = m.G0
	et = 32
	au = j1 - et
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cw
	j2 = m.G2
	fV = base.I64_extend_i32_u(j2+et) << 32
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = fV | base.I64_extend_i32_u(au+8)
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = fV | base.I64_extend_i32_u(au+12)
	j3 = m.G1
	Fn217(m, j3+1375, au+16, j0+533204)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(d4+ah))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+44+iF))))
	aW = bB
bg:
	bC = *(*int32)(unsafe.Add(a, uint32(aU+aW<<2)))
	switch bC&255 + -254 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	y = aW + 2
	if uint32(b) < uint32(y) {
		goto bj
	}
	z = int32(uint32(bC)>>2)&63 + base.B2i32(bC&3 != 0)
	aX = b - y
	if uint32(aX) < uint32(z) {
		goto bk
	}
	d8 = 2
	d9 = -1
	cn = z << (uint(d8) % 32)
	co = aU + y<<(uint(d8)%32)
bl:
	if cn == 0 {
		goto e
	}
	ba = d9 + 1
	bD = *(*int32)(unsafe.Add(a, uint32(co)))
	if aV == bD&255 {
		goto bm
	}
	if aV == int32(uint32(bD)>>8)&255 {
		goto bn
	}
	if aV == int32(uint32(bD)>>16)&255 {
		goto bo
	}
	if aV != int32(uint32(bD)>>24) {
		d9 = ba
		cn = cn + -4
		co = co + 4
		goto bl
	}
	cp = z + y + ba<<2 + 3
	if uint32(cp) < uint32(b) {
		bb = cp
		goto b
	}
	iO = m.G1
	iP = m.G0
	ea = 32
	ak = iP - ea
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cp
	iQ = m.G2
	fG = base.I64_extend_i32_u(iQ+ea) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = fG | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = fG | base.I64_extend_i32_u(ak+12)
	iR = m.G1
	Fn217(m, iR+1375, ak+16, iO+533140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	er = cx
	goto ag
e:
	cw = aW + 1
	if uint32(b) <= uint32(cw) {
		goto bf
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aU+cw<<2)))
	if uint32(cx) < uint32(b) {
		aW = cx
		goto bg
	}
	goto bp
v:
	if uint32(bE) <= uint32(bc) {
		goto bq
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ct+bc<<2)))
	if ek <= -1 {
		goto br
	}
	cu = bc + 1
	if uint32(bE) <= uint32(cu) {
		goto bs
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ct+cu<<2)))
	bd = jG
bt:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(em) <= uint32(bd) {
		goto bu
	}
	cv = ah + 1
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	en = *(*int32)(unsafe.Add(a, uint32(jL+bd<<2)))
	if uint32(cv) < uint32(en) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cv - en
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bK
	if uint32(bK) < uint32(aT) {
		ah = bK
		bB = p
		goto ad
	}
	ev = p
	goto n
x:
	bK = ah + 1
	goto w
bw:
	ej = 2
	bc = bF + int32(uint32(bF)>>(uint(ej)%32)) + base.B2i32(bF&3 != 0) + ej
	goto v
bx:
	eh = 0
	jC = m.G1
	jD = m.G0
	ei = 32
	ao = jD - ei
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = eh
	jE = m.G2
	fQ = base.I64_extend_i32_u(jE+ei) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = fQ | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = fQ | base.I64_extend_i32_u(ao+12)
	jF = m.G1
	Fn217(m, jF+1375, ao+16, jC+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bI = 0
	jt = m.G1
	bJ = jt + 533220
	ju = m.G0
	j = ju - 32
	m.G0 = j
	if uint32(aX) < uint32(bI) {
		goto by
	}
	if uint32(aX) < uint32(z) {
		goto bz
	}
	jv = m.G2
	b3 = base.I64_extend_i32_u(jv+32) << 32
	if uint32(bI) <= uint32(z) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b3 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b3 | base.I64_extend_i32_u(j+8)
	jw = m.G1
	Fn217(m, jw+1206, j+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	jk = m.G1
	bH = jk + 533236
	jl = m.G0
	i = jl - 32
	m.G0 = i
	if uint32(b) < uint32(y) {
		goto bB
	}
	if uint32(b) < uint32(b) {
		goto bC
	}
	jm = m.G2
	b2 = base.I64_extend_i32_u(jm+32) << 32
	if uint32(y) <= uint32(b) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = b2 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b2 | base.I64_extend_i32_u(i+8)
	jn = m.G1
	Fn217(m, jn+1206, i+16, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if uint32(i5) < uint32(p) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	if p == 0 {
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(i6) < uint32(p) {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = 4294967297
	if uint32(b) < uint32(p) {
		goto bF
	}
	if b == p {
		goto bx
	}
	bE = b - p
	ct = aU + p<<2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if bF != 255 {
		goto bw
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bc = i7 + 2
	goto v
b:
	i4 = *(*int32)(unsafe.Add(a, uint32(aU+bb<<2)))
	p = i4
	goto y
bh:
	if aV != int32(uint32(bC)>>8)&255 {
		goto e
	}
	cm = aW + 2
	if uint32(cm) < uint32(b) {
		bb = cm
		goto b
	}
	iK = m.G1
	iL = m.G0
	d7 = 32
	aj = iL - d7
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cm
	iM = m.G2
	fF = base.I64_extend_i32_u(iM+d7) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = fF | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = fF | base.I64_extend_i32_u(aj+12)
	iN = m.G1
	Fn217(m, iN+1375, aj+16, iK+533124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	cl = aV + 2 + aW
	if uint32(b) <= uint32(cl) {
		goto bG
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aU+cl<<2)))
	if d5 != 1 {
		p = d5
		goto y
	}
	goto e
bG:
	iG = m.G1
	iH = m.G0
	d6 = 32
	ai = iH - d6
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cl
	iI = m.G2
	fE = base.I64_extend_i32_u(iI+d6) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = fE | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = fE | base.I64_extend_i32_u(ai+12)
	iJ = m.G1
	Fn217(m, iJ+1375, ai+16, iG+533108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	ed = 2
	cs = z + y + ba<<(uint(ed)%32) + ed
	if uint32(cs) < uint32(b) {
		bb = cs
		goto b
	}
	i0 = m.G1
	i1 = m.G0
	ee = 32
	an = i1 - ee
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cs
	i2 = m.G2
	fJ = base.I64_extend_i32_u(i2+ee) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = fJ | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = fJ | base.I64_extend_i32_u(an+12)
	i3 = m.G1
	Fn217(m, i3+1375, an+16, i0+533156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	cr = z + y + ba<<2 + 1
	if uint32(cr) < uint32(b) {
		bb = cr
		goto b
	}
	iW = m.G1
	iX = m.G0
	ec = 32
	am = iX - ec
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cr
	iY = m.G2
	fI = base.I64_extend_i32_u(iY+ec) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = fI | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = fI | base.I64_extend_i32_u(am+12)
	iZ = m.G1
	Fn217(m, iZ+1375, am+16, iW+533172)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	cq = ba<<2 + (z + y)
	if uint32(cq) < uint32(b) {
		bb = cq
		goto b
	}
	iS = m.G1
	iT = m.G0
	eb = 32
	al = iT - eb
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cq
	iU = m.G2
	fH = base.I64_extend_i32_u(iU+eb) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = fH | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = fH | base.I64_extend_i32_u(al+12)
	iV = m.G1
	Fn217(m, iV+1375, al+16, iS+533188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	jh = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	m.T0[ji].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, q, cT+(jh+-1)&-8+8, d4, ck, ah, aT)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(q)))
	if jj == 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(eg) <= uint32(ah) {
		goto x
	}
	bK = eg
	goto w
bF:
	i8 = m.G1
	bG = i8 + 533268
	i9 = m.G0
	h = i9 - 32
	m.G0 = h
	if uint32(b) < uint32(p) {
		goto bH
	}
	if uint32(b) < uint32(b) {
		goto bI
	}
	ja = m.G2
	b1 = base.I64_extend_i32_u(ja+32) << 32
	if uint32(p) <= uint32(b) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b1 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b1 | base.I64_extend_i32_u(h+8)
	jb = m.G1
	Fn217(m, jb+1206, h+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b1 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b1 | base.I64_extend_i32_u(h+8)
	jg = m.G1
	Fn217(m, jg+1881, h+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	je = m.G2
	fL = base.I64_extend_i32_u(je+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fL | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fL | base.I64_extend_i32_u(h+8)
	jf = m.G1
	Fn217(m, jf+1881, h+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	jc = m.G2
	fK = base.I64_extend_i32_u(jc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fK | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fK | base.I64_extend_i32_u(h+8)
	jd = m.G1
	Fn217(m, jd+1824, h+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = b2 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b2 | base.I64_extend_i32_u(i+8)
	js = m.G1
	Fn217(m, js+1881, i+16, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	jq = m.G2
	fN = base.I64_extend_i32_u(jq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fN | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fN | base.I64_extend_i32_u(i+8)
	jr = m.G1
	Fn217(m, jr+1881, i+16, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	jo = m.G2
	fM = base.I64_extend_i32_u(jo+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fM | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fM | base.I64_extend_i32_u(i+8)
	jp = m.G1
	Fn217(m, jp+1824, i+16, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aX
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b3 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b3 | base.I64_extend_i32_u(j+8)
	jB = m.G1
	Fn217(m, jB+1881, j+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aX
	jz = m.G2
	fP = base.I64_extend_i32_u(jz+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fP | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fP | base.I64_extend_i32_u(j+8)
	jA = m.G1
	Fn217(m, jA+1881, j+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aX
	jx = m.G2
	fO = base.I64_extend_i32_u(jx+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fO | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fO | base.I64_extend_i32_u(j+8)
	jy = m.G1
	Fn217(m, jy+1824, j+16, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	eq = m.G1
	jU = m.G0
	as = jU - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = eq + 206688
	jV = 1
	*(*uint16)(unsafe.Add(a, uint32(as)+28)) = uint16(jV)
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = eq + 527568
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = as + 12
	Fn2772(m, as+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	jQ = m.G1
	jR = m.G0
	ep = 32
	ar = jR - ep
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = em
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bd
	jS = m.G2
	fT = base.I64_extend_i32_u(jS+ep) << 32
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = fT | base.I64_extend_i32_u(ar+8)
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = fT | base.I64_extend_i32_u(ar+12)
	jT = m.G1
	Fn217(m, jT+1375, ar+16, jQ+533252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	jM = m.G1
	jN = m.G0
	eo = 32
	aq = jN - eo
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bc
	jO = m.G2
	fS = base.I64_extend_i32_u(jO+eo) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = fS | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = fS | base.I64_extend_i32_u(aq+12)
	jP = m.G1
	Fn217(m, jP+1375, aq+16, jM+529384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	bd = ek & 2147483647
	goto bt
bs:
	jH = m.G1
	jI = m.G0
	el = 32
	ap = jI - el
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = cu
	jJ = m.G2
	fR = base.I64_extend_i32_u(jJ+el) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = fR | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = fR | base.I64_extend_i32_u(ap+12)
	jK = m.G1
	Fn217(m, jK+1375, ap+16, jH+529400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eE = m.G1
	ko = m.G0
	az = ko - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = eE + 206688
	kp = 1
	*(*uint16)(unsafe.Add(a, uint32(az)+28)) = uint16(kp)
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = eE + 527568
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = az + 12
	Fn2772(m, az+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	kk = m.G1
	kl = m.G0
	eD = 32
	ay = kl - eD
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bf
	km = m.G2
	fZ = base.I64_extend_i32_u(km+eD) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = fZ | base.I64_extend_i32_u(ay+8)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = fZ | base.I64_extend_i32_u(ay+12)
	kn = m.G1
	Fn217(m, kn+1375, ay+16, kk+533252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	eB = 0
	cA = m.G1
	ki = m.G0
	bg = ki - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = cA + 212140
	kj = m.G1
	eC = kj + 521820
	Fn784(m, eB, bg+8, eC, bg+12, eC, eB, cA, cA+529416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ke = m.G1
	kf = m.G0
	eA = 32
	ax = kf - eA
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = be
	kg = m.G2
	fY = base.I64_extend_i32_u(kg+eA) << 32
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = fY | base.I64_extend_i32_u(ax+8)
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = fY | base.I64_extend_i32_u(ax+12)
	kh = m.G1
	Fn217(m, kh+1375, ax+16, ke+529384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if br != 0 {
		goto bK
	}
	bf = ew & 2147483647
	goto aa
Z:
	j9 = m.G1
	ka = m.G0
	ex = 32
	aw = ka - ex
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cy
	kb = m.G2
	fX = base.I64_extend_i32_u(kb+ex) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = fX | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = fX | base.I64_extend_i32_u(aw+12)
	kc = m.G1
	Fn217(m, kc+1375, aw+16, j9+529400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eN = m.G1
	kG = m.G0
	aD = kG - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = eN + 206688
	kH = 1
	*(*uint16)(unsafe.Add(a, uint32(aD)+28)) = uint16(kH)
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = eN + 527568
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = aD + 12
	Fn2772(m, aD+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	kC = m.G1
	kD = m.G0
	eM = 32
	aC = kD - eM
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bi
	kE = m.G2
	f2 = base.I64_extend_i32_u(kE+eM) << 32
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = f2 | base.I64_extend_i32_u(aC+8)
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = f2 | base.I64_extend_i32_u(aC+12)
	kF = m.G1
	Fn217(m, kF+1375, aC+16, kC+533252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	eK = 0
	cC = m.G1
	kA = m.G0
	bj = kA - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = cC + 212140
	kB = m.G1
	eL = kB + 521820
	Fn784(m, eK, bj+8, eL, bj+12, eL, eK, cC, cC+529416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	kw = m.G1
	kx = m.G0
	eJ = 32
	aB = kx - eJ
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bh
	ky = m.G2
	f1 = base.I64_extend_i32_u(ky+eJ) << 32
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = f1 | base.I64_extend_i32_u(aB+8)
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = f1 | base.I64_extend_i32_u(aB+12)
	kz = m.G1
	Fn217(m, kz+1375, aB+16, kw+529384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if a2 != 0 {
		goto bL
	}
	bi = eF & 2147483647
	goto U
T:
	kr = m.G1
	ks = m.G0
	eG = 32
	aA = ks - eG
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cB
	kt = m.G2
	f0 = base.I64_extend_i32_u(kt+eG) << 32
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = f0 | base.I64_extend_i32_u(aA+8)
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = f0 | base.I64_extend_i32_u(aA+12)
	ku = m.G1
	Fn217(m, ku+1375, aA+16, kr+529400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = fd
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	goto a
E:
	cE = aY
	goto F
H:
	ma = m.G1
	mb = m.G0
	fc = 32
	aR = mb - fc
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = cE
	mc = m.G2
	gl = base.I64_extend_i32_u(mc+fc) << 32
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = gl | base.I64_extend_i32_u(aR+8)
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = gl | base.I64_extend_i32_u(aR+12)
	md = m.G1
	Fn217(m, md+1375, aR+16, ma+518932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	l6 = m.G1
	l7 = m.G0
	fb = 32
	aQ = l7 - fb
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cR
	l8 = m.G2
	gk = base.I64_extend_i32_u(l8+fb) << 32
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = gk | base.I64_extend_i32_u(aQ+8)
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = gk | base.I64_extend_i32_u(aQ+12)
	l9 = m.G1
	Fn217(m, l9+1375, aQ+16, l6+533204)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	lZ = m.G1
	l3 = m.G0
	fa = 32
	aP = l3 - fa
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = e9
	l4 = m.G2
	gj = base.I64_extend_i32_u(l4+fa) << 32
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = gj | base.I64_extend_i32_u(aP+8)
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = gj | base.I64_extend_i32_u(aP+12)
	l5 = m.G1
	Fn217(m, l5+1375, aP+16, lZ+533092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto bN
bO:
	e9 = cS
	goto i
z:
	cR = a0 + 1
	if uint32(c) <= uint32(cR) {
		goto bM
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aS+cR<<2)))
	if uint32(cS) < uint32(c) {
		a0 = cS
		goto I
	}
	goto bO
j:
	if bo&1 == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 1
	goto a
f:
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if uint32(lt) < uint32(o) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	if o == 0 {
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if uint32(o) <= uint32(lu) {
		goto bQ
	}
bP:
	cN = bk + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = cN
	if cN != aT {
		bk = cN
		bM = o
		goto G
	}
	fd = o
	goto h
J:
	if aZ != int32(uint32(bN)>>8)&255 {
		goto j
	}
	cG = a0 + 2
	if uint32(c) <= uint32(cG) {
		goto bR
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aS+cG<<2)))
	o = kP
	goto f
K:
	cF = aZ + 2 + a0
	if uint32(c) <= uint32(cF) {
		goto bS
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aS+cF<<2)))
	kK = base.B2i32(bO != 1)
	if bO != 1 {
		goto bT
	}
	if bo&1 == 0 {
		goto z
	}
bT:
	if bO != 1 {
		goto bU
	}
	eP = 0
bV:
	o = eP
	goto f
bS:
	kL = m.G1
	kM = m.G0
	eQ = 32
	aE = kM - eQ
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cF
	kN = m.G2
	f3 = base.I64_extend_i32_u(kN+eQ) << 32
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = f3 | base.I64_extend_i32_u(aE+8)
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = f3 | base.I64_extend_i32_u(aE+12)
	kO = m.G1
	Fn217(m, kO+1375, aE+16, kL+533108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	eP = bO
	goto bV
bR:
	kQ = m.G1
	kR = m.G0
	eR = 32
	aF = kR - eR
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cG
	kS = m.G2
	f4 = base.I64_extend_i32_u(kS+eR) << 32
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = f4 | base.I64_extend_i32_u(aF+8)
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = f4 | base.I64_extend_i32_u(aF+12)
	kT = m.G1
	Fn217(m, kT+1375, aF+16, kQ+533124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bS = 0
	lk = m.G1
	bT = lk + 533220
	ll = m.G0
	l = ll - 32
	m.G0 = l
	if uint32(a1) < uint32(bS) {
		goto bW
	}
	if uint32(a1) < uint32(B) {
		goto bX
	}
	lm = m.G2
	b5 = base.I64_extend_i32_u(lm+32) << 32
	if uint32(bS) <= uint32(B) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b5 | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = b5 | base.I64_extend_i32_u(l+8)
	ln = m.G1
	Fn217(m, ln+1206, l+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	lb = m.G1
	bR = lb + 533236
	lc = m.G0
	k = lc - 32
	m.G0 = k
	if uint32(c) < uint32(A) {
		goto bZ
	}
	if uint32(c) < uint32(c) {
		goto b0
	}
	ld = m.G2
	b4 = base.I64_extend_i32_u(ld+32) << 32
	if uint32(A) <= uint32(c) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = b4 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = b4 | base.I64_extend_i32_u(k+8)
	le = m.G1
	Fn217(m, le+1206, k+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	k7 = m.G1
	k8 = m.G0
	eY = 32
	aJ = k8 - eY
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = cM
	k9 = m.G2
	f8 = base.I64_extend_i32_u(k9+eY) << 32
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = f8 | base.I64_extend_i32_u(aJ+8)
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = f8 | base.I64_extend_i32_u(aJ+12)
	la = m.G1
	Fn217(m, la+1375, aJ+16, k7+533156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k6 = *(*int32)(unsafe.Add(a, uint32(aS+bQ<<2)))
	o = k6
	goto f
Q:
	eX = 2
	cM = B + A + bl<<(uint(eX)%32) + eX
	if uint32(c) <= uint32(cM) {
		goto b2
	}
	bQ = cM
	goto c
P:
	cL = B + A + bl<<2 + 1
	if uint32(cL) < uint32(c) {
		bQ = cL
		goto c
	}
	k2 = m.G1
	k3 = m.G0
	eW = 32
	aI = k3 - eW
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = cL
	k4 = m.G2
	f7 = base.I64_extend_i32_u(k4+eW) << 32
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = f7 | base.I64_extend_i32_u(aI+8)
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = f7 | base.I64_extend_i32_u(aI+12)
	k5 = m.G1
	Fn217(m, k5+1375, aI+16, k2+533172)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cK = bl<<2 + (B + A)
	if uint32(cK) < uint32(c) {
		bQ = cK
		goto c
	}
	kY = m.G1
	kZ = m.G0
	eV = 32
	aH = kZ - eV
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = cK
	k0 = m.G2
	f6 = base.I64_extend_i32_u(k0+eV) << 32
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = f6 | base.I64_extend_i32_u(aH+8)
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = f6 | base.I64_extend_i32_u(aH+12)
	k1 = m.G1
	Fn217(m, k1+1375, aH+16, kY+533188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = b4 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = b4 | base.I64_extend_i32_u(k+8)
	lj = m.G1
	Fn217(m, lj+1881, k+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	lh = m.G2
	ga = base.I64_extend_i32_u(lh+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ga | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ga | base.I64_extend_i32_u(k+8)
	li = m.G1
	Fn217(m, li+1881, k+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	lf = m.G2
	f9 = base.I64_extend_i32_u(lf+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = f9 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = f9 | base.I64_extend_i32_u(k+8)
	lg = m.G1
	Fn217(m, lg+1824, k+16, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a1
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b5 | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = b5 | base.I64_extend_i32_u(l+8)
	ls = m.G1
	Fn217(m, ls+1881, l+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a1
	lq = m.G2
	gc = base.I64_extend_i32_u(lq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gc | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gc | base.I64_extend_i32_u(l+8)
	lr = m.G1
	Fn217(m, lr+1881, l+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a1
	lo = m.G2
	gb = base.I64_extend_i32_u(lo+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gb | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gb | base.I64_extend_i32_u(l+8)
	lp = m.G1
	Fn217(m, lp+1824, l+16, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = 4294967297
	if uint32(c) < uint32(o) {
		goto b3
	}
	if c == o {
		goto b4
	}
	bU = c - o
	cO = aS + o<<2
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if bV != 255 {
		goto b5
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bm = lv + 2
b6:
	if uint32(bU) <= uint32(bm) {
		goto b7
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(cO+bm<<2)))
	if e2 <= -1 {
		goto b8
	}
	cP = bm + 1
	if uint32(bU) <= uint32(cP) {
		goto b9
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cO+cP<<2)))
	bn = lJ
ca:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e4) <= uint32(bn) {
		goto cb
	}
	cQ = bk + 1
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(lO+bn<<2)))
	if uint32(cQ) < uint32(e5) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cQ - e5
	goto a
b5:
	e1 = 2
	bm = bV + int32(uint32(bV)>>(uint(e1)%32)) + base.B2i32(bV&3 != 0) + e1
	goto b6
b4:
	eZ = 0
	lF = m.G1
	lG = m.G0
	e0 = 32
	aK = lG - e0
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = eZ
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = eZ
	lH = m.G2
	gf = base.I64_extend_i32_u(lH+e0) << 32
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = gf | base.I64_extend_i32_u(aK+8)
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = gf | base.I64_extend_i32_u(aK+12)
	lI = m.G1
	Fn217(m, lI+1375, aK+16, lF+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	lw = m.G1
	bW = lw + 533268
	lx = m.G0
	n = lx - 32
	m.G0 = n
	if uint32(c) < uint32(o) {
		goto cd
	}
	if uint32(c) < uint32(c) {
		goto ce
	}
	ly = m.G2
	b6 = base.I64_extend_i32_u(ly+32) << 32
	if uint32(o) <= uint32(c) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b6 | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = b6 | base.I64_extend_i32_u(n+8)
	lz = m.G1
	Fn217(m, lz+1206, n+16, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b6 | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = b6 | base.I64_extend_i32_u(n+8)
	lE = m.G1
	Fn217(m, lE+1881, n+16, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	lC = m.G2
	ge = base.I64_extend_i32_u(lC+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ge | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ge | base.I64_extend_i32_u(n+8)
	lD = m.G1
	Fn217(m, lD+1881, n+16, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	lA = m.G2
	gd = base.I64_extend_i32_u(lA+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gd | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gd | base.I64_extend_i32_u(n+8)
	lB = m.G1
	Fn217(m, lB+1824, n+16, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	e8 = m.G1
	lX = m.G0
	aO = lX - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = e8 + 206688
	lY = 1
	*(*uint16)(unsafe.Add(a, uint32(aO)+28)) = uint16(lY)
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = e8 + 527568
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = aO + 12
	Fn2772(m, aO+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	lT = m.G1
	lU = m.G0
	e7 = 32
	aN = lU - e7
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bn
	lV = m.G2
	gi = base.I64_extend_i32_u(lV+e7) << 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = gi | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = gi | base.I64_extend_i32_u(aN+12)
	lW = m.G1
	Fn217(m, lW+1375, aN+16, lT+533252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	lP = m.G1
	lQ = m.G0
	e6 = 32
	aM = lQ - e6
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bm
	lR = m.G2
	gh = base.I64_extend_i32_u(lR+e6) << 32
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = gh | base.I64_extend_i32_u(aM+8)
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = gh | base.I64_extend_i32_u(aM+12)
	lS = m.G1
	Fn217(m, lS+1375, aM+16, lP+529384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	bn = e2 & 2147483647
	goto ca
b9:
	lK = m.G1
	lL = m.G0
	e3 = 32
	aL = lL - e3
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cP
	lM = m.G2
	gg = base.I64_extend_i32_u(lM+e3) << 32
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = gg | base.I64_extend_i32_u(aL+8)
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = gg | base.I64_extend_i32_u(aL+12)
	lN = m.G1
	Fn217(m, lN+1375, aL+16, lK+529400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
