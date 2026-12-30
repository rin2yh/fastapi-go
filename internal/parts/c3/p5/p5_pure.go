//go:build !arm64 && !amd64

package p5

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p4"
	"unsafe"
)

func Fn3050(m *base.Module, l0 int32) int32 {
	a := m.M
	var LL, b, LM, na, LN, LO, LP, nb, nc, ja, ka, nd, ne, nf, ng, nh int32
	var ni, kb, LQ, LR, LS, LT, kc, nj, kd, nk, LU, nl, ke, LV, nm, LW int32
	var nn, no, np, nq, nr, ns, nt, kf, bj, gt, nu, nv, kg, LX, LY, fn int32
	var jb, el, LZ, L0, nw, nx, L3, ny, nz, kh, gu, L5, L7, ki, jc, kj int32
	var kk, jd, je, kl, km, jf, kn, Ma, Mb, nA, nB, jg, Mc, jh, nC, nD int32
	var Md, nE, nF, ko, ji, nG, Me, nH, nI, kp, kq, nJ, nK, nL, nM, nN int32
	var kr, Mf, Mg, Mh, nO, nP, gv, ks, kt, Mi, Mj, Mk, ku, nQ, nR, nS int32
	var Ml, gw, gx, nT, nU, nV, nW, nX, Mm, nY, Mn, Mo, Mp, Mq, nZ, gy int32
	var n0, n1, n2, n3, Mr, Ms, n4, Mt, Mu, kv, Mv, n5, Mw, Mx, My, kw int32
	var Mz, MA, MB, MC, kx, MD, ME, n6, MF, MG, MH, MI, MJ, MK, ML, MM int32
	var MN, MO, bk, MP, MQ, MR, jj, fo, n7, n8, MS, MT, MU, n9, oa, gz int32
	var MV, MW, fp, ob, MX, MY, MZ, oc, od, gA, M0, M1, fq, oe, M2, M3 int32
	var M4, of, og, gB, M5, M6, fr, oh, M7, M8, M9, oi, oj, gC, Na, Nb int32
	var fs, ok, Nc, Nd, Ne, ol, om, gD, Nf, Ng, ft, on, Nh, Ni, Nj, oo int32
	var op, ky, Nk, Nl, kz, Nm, bR, oq, or, jk, os, fu, ot, Nn, No, Np int32
	var ou, ov, fv, ow, Nq, Nr, Ns, ox, oy, oz, oA, oB, kA, Nt, bS, oC int32
	var oD, jl, oE, fw, oF, Nu, Nv, Nw, oG, oH, fx, oI, Nx, Ny, Nz, oJ int32
	var oK, oL, oM, oN, NA, kB, NB, em, oO, NC, oP, fy, oQ, ND, NE, NF int32
	var oR, oS, oT, oU, kC, NG, NH, kD, NI, bT, oV, oW, jm, oX, fz, oY int32
	var NJ, NK, NL, oZ, o0, fA, o1, NM, NN, NO, o2, o3, o4, o5, jn, NP int32
	var NQ, NR, NS, bU, o6, o7, jo, o8, fB, o9, NT, NU, NV, pa, pb, fC int32
	var pc, NW, NX, NY, pd, pe, pf, pg, fD, NZ, N0, N1, N2, N3, N4, aT int32
	var jp, ph, pi, pj, dj, pk, fE, pl, N5, N6, N7, pm, pn, fF, po, N8 int32
	var N9, Oa, pp, pq, fG, pr, Ob, Oc, Od, ps, pt, fH, pu, Oe, Of, Og int32
	var pv, pw, px, py, Oh, Oi, bV, Oj, Ok, Ol, Om, pz, pA, pB, pC, pD int32
	var pE, On, kE, Oo, en, pF, Op, pG, fI, pH, Oq, Or, Os, pI, pJ, pK int32
	var pL, gE, Ot, Ou, Ov, kF, Ow, ap, gF, pM, pN, pO, pP, bW, pQ, fJ int32
	var pR, Ox, Oy, Oz, pS, pT, fK, pU, OA, OB, OC, pV, pW, fL, pX, OD int32
	var OE, OF, pY, pZ, fM, p0, OG, OH, OI, p1, p2, fN, p3, OJ, OK, OL int32
	var p4, p5, p6, p7, OM, ON, fO, kG, p8, aU, p9, qa, qb, aG, qc, qd int32
	var qe, a5, qf, qg, qh, OO, aV, OP, OQ, qi, qj, gG, bE, qk, OR, OS int32
	var OT, ql, OU, OV, OW, gH, kH, OX, OY, OZ, O0, cb, O1, gI, O2, O3 int32
	var O4, qm, O5, O6, qn, qo, qp, qq, kI, O7, O8, eo, O9, qr, qs, Pa int32
	var Pb, Pc, qt, qu, qv, qw, qx, qy, qz, qA, Pd, Pe, fP, aq, qB, qC int32
	var qD, fQ, af, jq, qE, qF, ai, kJ, Pf, Pg, Ph, Pi, aH, qG, qH, Pj int32
	var ar, qI, Pk, Pl, qJ, qK, aI, fR, qL, Pm, Pn, Po, qM, Pp, Pq, Pr int32
	var qN, Ps, Pt, Pu, qO, Pv, Pw, Px, qP, Py, Pz, PA, PB, PC, PD, qQ int32
	var PE, PF, qR, qS, qT, PG, PH, qU, ep, PI, qV, qW, PJ, PK, PL, qX int32
	var qY, qZ, q0, q1, q2, q3, q4, q5, q6, PM, PN, fS, ax, q7, q8, q9 int32
	var jr, aJ, ra, rb, aW, rc, kK, PO, PP, PQ, PR, bv, rd, re, rf, PS int32
	var a6, rg, PT, PU, rh, ri, js, bX, rj, PV, PW, PX, rk, PY, PZ, P0 int32
	var rl, P1, P2, P3, P4, P5, P6, rm, P7, P8, rn, ro, rp, P9, Qa, rq int32
	var eq, Qb, rr, Qc, Qd, Qe, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB int32
	var Qf, Qg, fT, ay, rC, rD, rE, X, rF, rG, kL, Z, kM, Qh, Qi, Qj int32
	var Qk, aj, a2, rH, rI, Ql, rJ, ac, Qm, Qn, rK, rL, aa, rM, Qo, Qp int32
	var Qq, rN, Qr, Qs, Qt, rO, Qu, Qv, Qw, rP, Qx, Qy, Qz, rQ, QA, QB int32
	var QC, rR, QD, QE, QF, rS, QG, QH, QI, rT, QJ, QK, QL, rU, QM, QN int32
	var QO, QP, QQ, QR, rV, QS, QT, rW, rX, rY, QU, QV, er, QW, rZ, QX int32
	var QY, QZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, Q0, Q1, fU, sa int32
	var kN, as, sb, sc, sd, aK, se, sf, sg, cc, aX, kO, Q2, Q3, Q4, Q5 int32
	var bw, sh, si, Q6, sj, a7, Q7, Q8, sk, sl, bx, sm, Q9, Ra, Rb, sn int32
	var Rc, Rd, Re, so, Rf, Rg, Rh, sp, Ri, Rj, Rk, sq, Rl, Rm, Rn, Ro int32
	var Rp, Rq, sr, Rr, Rs, ss, st, su, Rt, Ru, sv, es, Rv, sw, Rw, Rx int32
	var Ry, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, Rz, RA, fV, kP, sH int32
	var aY, sI, sJ, sK, ak, sL, sM, sN, az, by, sO, sP, sQ, RB, an, sR int32
	var sS, sT, sU, kQ, RC, RD, sV, sW, at, sX, RE, RF, RG, sY, RH, RI int32
	var RJ, sZ, RK, RL, RM, s0, RN, RO, RP, s1, RQ, RR, RS, s2, RT, RU int32
	var RV, RW, RX, RY, s3, RZ, R0, s4, s5, s6, kR, R1, R2, et, R3, s7 int32
	var R4, R5, R6, s8, s9, ta, tb, tc, td, te, tf, tg, R7, R8, fW, R9 int32
	var Sa, fX, th, ti, tj, tk, Sb, Sc, Sd, tl, tm, tn, Se, Sf, fY, to int32
	var Sg, Sh, Si, tp, tq, cd, tr, ts, tt, Sj, Sk, Sl, kS, gJ, Sm, Sn int32
	var So, Sp, dk, tu, Sq, gK, tv, tw, Sr, Ss, St, tx, ty, bF, tz, Su int32
	var Sv, Sw, tA, Sx, Sy, Sz, tB, SA, SB, SC, tC, SD, SE, SF, gL, kT int32
	var SG, SH, SI, SJ, dl, SK, gM, jt, tD, SL, SM, SN, tE, tF, SO, SP int32
	var fZ, tG, aL, tH, tI, tJ, tK, aM, kU, tL, tM, tN, a8, ju, kV, tO int32
	var SQ, SR, ag, SS, ST, tP, tQ, SU, SV, tR, tS, tT, SW, SX, tU, tV int32
	var SY, SZ, tW, tX, tY, S0, S1, tZ, t0, S2, S3, t1, t2, t3, S4, S5 int32
	var t4, t5, S6, S7, t6, dm, S8, S9, Ta, gN, t7, f0, t8, t9, ua, Tb int32
	var Tc, Td, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, Te, Tf, f1, aN int32
	var ul, um, un, jv, U, uo, up, uq, W, kW, ur, us, Tg, Th, p, Ti int32
	var Tj, ut, uu, Tk, Tl, uv, uw, ux, Tm, Tn, uy, uz, To, Tp, uA, uB int32
	var uC, Tq, Tr, uD, uE, Ts, Tt, uF, uG, uH, Tu, Tv, uI, uJ, Tw, Tx int32
	var uK, uL, uM, Ty, Tz, uN, uO, TA, TB, uP, uQ, uR, TC, TD, uS, uT int32
	var TE, TF, uU, uV, uW, TG, TH, uX, uY, TI, TJ, uZ, u0, u1, TK, TL int32
	var u2, u3, TM, TN, u4, u5, u6, TO, TP, u7, u8, TQ, TR, u9, va, vb int32
	var TS, TT, vc, vd, TU, TV, ve, vf, vg, TW, TX, vh, vi, TY, TZ, vj int32
	var vk, vl, T1, T2, vm, vn, T3, T4, vo, vp, vq, T5, T6, vr, vs, T7 int32
	var T8, vt, vu, vv, T9, Ua, vw, vx, Ub, Uc, vy, vz, vA, Ud, Ue, vB int32
	var vC, Uf, Ug, vD, vE, vF, Uh, Ui, vG, vH, vI, Uj, Uk, ce, Ul, vJ int32
	var Um, Un, gO, vK, f2, vL, vM, vN, vO, Uo, Up, Uq, vP, vQ, vR, vS int32
	var vT, vU, vV, vW, vX, vY, Ur, Us, bY, Ut, Uu, Uv, Uw, vZ, v0, kX int32
	var v1, v2, v3, Ux, Uy, dn, Uz, v4, UA, v5, UB, UC, eu, v6, v7, kY int32
	var v8, UD, UE, UF, v9, wa, UG, UH, do, UI, wb, UJ, wc, UK, UL, ev int32
	var wd, we, kZ, wf, UM, UN, UO, wg, wh, UP, UQ, dp, UR, wi, US, wj int32
	var UT, UU, ew, wk, wl, k0, wm, UV, UW, UX, wn, wo, UY, UZ, dq, U0 int32
	var wp, U1, wq, U2, U3, ex, wr, ws, k1, wt, U4, U5, U6, wu, wv, U7 int32
	var U8, dr, U9, ww, Va, wx, Vb, Vc, ey, wy, wz, k2, wA, Vd, Ve, Vf int32
	var wB, wC, Vg, Vh, ds, Vi, wD, Vj, wE, Vk, Vl, ez, wF, wG, k3, wH int32
	var Vm, Vn, Vo, wI, wJ, Vp, Vq, dt, Vr, wK, Vs, wL, Vt, Vu, eA, wM int32
	var wN, k4, wO, Vv, Vw, Vx, wP, wQ, Vy, Vz, du, VA, wR, VB, wS, VC int32
	var VD, eB, wT, wU, k5, wV, VE, VF, VG, wW, wX, VH, VI, dv, VJ, wY int32
	var VK, wZ, VL, VM, eC, w0, w1, k6, w2, VN, VO, VP, w3, w4, VQ, VR int32
	var dw, VS, w5, VT, w6, VU, VV, eD, w7, w8, k7, w9, VW, VX, VY, xa int32
	var xb, VZ, V0, dx, V1, xc, V2, xd, V3, V4, eE, xe, xf, k8, xg, V5 int32
	var V6, V7, xh, xi, V8, V9, dy, Wa, xj, Wb, xk, Wc, Wd, eF, xl, xm int32
	var k9, xn, We, Wf, Wg, xo, xp, Wh, Wi, dz, Wj, xq, Wk, xr, Wl, Wm int32
	var eG, xs, xt, la, xu, Wn, Wo, Wp, xv, xw, Wq, Wr, dA, Ws, xx, Wt int32
	var xy, Wu, Wv, eH, xz, xA, lb, xB, Ww, Wx, Wy, xC, xD, Wz, WA, dB int32
	var WB, xE, WC, xF, WD, WE, eI, xG, xH, lc, xI, WF, WG, WH, xJ, xK int32
	var WI, WJ, dC, WK, xL, WL, xM, WM, WN, eJ, xN, xO, ld, xP, WO, WP int32
	var WQ, xQ, xR, WR, WS, dD, WT, xS, WU, xT, WV, WW, eK, xU, xV, le int32
	var xW, WX, WY, WZ, xX, xY, W0, W1, dE, W2, xZ, W3, x0, W4, W5, eL int32
	var x1, x2, x3, x4, W6, W7, W8, x5, x6, lf, W9, Xa, Xb, Xc, lg, Xd int32
	var Xe, Xf, Xg, Xh, x7, Xi, Xj, Xk, Xl, Xm, f3, x8, x9, Xn, Xo, Xp int32
	var ya, yb, Xq, yc, Xr, Xs, Xt, Xu, Xv, f4, yd, ye, Xw, Xx, Xy, yf int32
	var yg, Xz, yh, XA, XB, XC, XD, XE, f5, yi, yj, XF, XG, XH, yk, yl int32
	var XI, ym, XJ, XK, XL, XM, XN, f6, yn, yo, XO, XP, XQ, yp, yq, XR int32
	var yr, XS, XT, XU, XV, XW, f7, ys, yt, XX, XY, XZ, yu, yv, X0, yw int32
	var X1, X2, X3, X4, X5, f8, yx, yy, X6, X7, X8, yz, yA, X9, yB, Ya int32
	var Yb, Yc, Yd, Ye, f9, yC, yD, Yf, Yg, Yh, yE, yF, Yi, yG, Yj, Yk int32
	var Yl, Ym, Yn, ga, yH, yI, Yo, Yp, Yq, yJ, yK, Yr, yL, Ys, Yt, Yu int32
	var Yv, Yw, gb, yM, yN, Yx, Yy, Yz, yO, yP, lh, YA, YB, YC, YD, YE int32
	var YF, bG, YG, YH, yQ, yR, yS, YI, li, jw, yT, dF, yU, yV, YJ, YK int32
	var YL, yW, yX, lj, YM, YN, YO, YP, lk, YQ, YR, YS, YT, ll, YU, YV int32
	var YW, YX, YY, YZ, dG, Y0, yY, Y1, yZ, Y2, Y3, gc, y0, y1, y2, Y4 int32
	var Y5, gd, y3, y4, y5, y6, Y6, Y7, Y8, y7, y8, Y9, Za, dH, Zb, y9 int32
	var Zc, za, Zd, Ze, ge, zb, zc, zd, Zf, Zg, gf, ze, zf, zg, zh, Zh int32
	var Zi, Zj, zi, zj, Zk, Zl, dI, Zm, zk, Zn, zl, Zo, Zp, gg, zm, zn int32
	var zo, Zq, Zr, gh, zp, zq, zr, zs, Zs, Zt, Zu, zt, zu, cf, zv, Zv int32
	var Zw, Zx, zw, Zy, Zz, ZA, gP, lm, ZB, ZC, ZD, ZE, dJ, ZF, gQ, zx int32
	var zy, ZG, ZH, ZI, zz, zA, bH, zB, ln, zC, ZJ, ZK, ZL, zD, zE, ZM int32
	var ZN, ZO, jx, gR, ZP, ZQ, ZR, ZS, dK, ZT, gS, zF, zG, ZU, ZV, ZW int32
	var zH, zI, lo, jy, ZX, zJ, ZY, ZZ, d, bI, lp, lq, Z0, Z1, Z2, Z3 int32
	var bJ, zK, zL, Z4, Z5, Z6, zM, zN, Z7, Z8, Z9, zO, zP, aaa, aab, aac int32
	var jz, gT, aad, aae, aaf, aag, bZ, aah, zQ, zR, zS, zT, zU, zV, aai, aaj int32
	var aak, zW, aal, aam, zX, zY, zZ, z0, bl, z1, jA, z2, aan, aao, aap, z3 int32
	var z4, aaq, aar, aas, z5, z6, aat, aau, aav, lr, gU, aaw, aax, aay, aaz, dL int32
	var aaA, gV, eM, z7, z8, z9, aaB, aaC, aaD, Aa, aaE, aaF, Ab, Ac, Ad, Ae int32
	var bK, Af, ls, Ag, aaG, aaH, aaI, Ah, Ai, aaJ, aaK, aaL, jB, gW, aaM, aaN int32
	var aaO, aaP, cg, aaQ, gX, aaR, aaS, aaT, Aj, aaU, aaV, Ak, Al, Am, An, ch int32
	var Ao, aaW, aaX, aaY, Ap, aaZ, aa0, aa1, gY, lt, aa2, aa3, aa4, aa5, ci, aa6 int32
	var gZ, aa7, aa8, aa9, Aq, aba, abb, Ar, As, At, Au, cj, Av, Aw, Ax, abc int32
	var abd, abe, jC, g0, abf, abg, abh, abi, ck, abj, g1, abk, abl, abm, Ay, abn int32
	var abo, Az, AA, AB, AC, dM, AD, abp, abq, abr, g2, lu, abs, abt, abu, abv int32
	var cl, abw, g3, abx, aby, abz, AE, abA, abB, AF, AG, AH, AI, cm, AJ, AK int32
	var AL, abC, abD, abE, jD, g4, abF, abG, abH, abI, cn, abJ, g5, abK, abL, abM int32
	var AM, abN, abO, AN, AO, AP, AQ, dN, AR, abP, abQ, abR, g6, lv, abS, abT int32
	var abU, abV, co, abW, g7, abX, abY, abZ, AS, ab0, ab1, AT, AU, AV, AW, cp int32
	var AX, AY, AZ, ab2, ab3, ab4, jE, g8, ab5, ab6, ab7, ab8, eN, ab9, g9, lw int32
	var aca, acb, eO, A0, A1, acc, acd, ace, A2, acf, acg, A3, A4, A5, A6, dO int32
	var A7, ach, aci, acj, ha, lx, ack, acl, acm, acn, eP, aco, hb, ly, acp, acq int32
	var eQ, A8, A9, acr, acs, act, Ba, acu, acv, Bb, Bc, Bd, Be, lz, dP, Bf int32
	var acw, acx, acy, hc, lA, acz, acA, acB, acC, eR, acD, hd, Bg, acE, acF, eS int32
	var Bh, Bi, acG, acH, acI, Bj, acJ, acK, Bk, Bl, Bm, Bn, bL, Bo, lB, Bp int32
	var acL, acM, acN, Bq, Br, acO, acP, acQ, jF, he, acR, acS, acT, acU, cq, acV int32
	var hf, acW, acX, acY, Bs, acZ, ac0, Bt, Bu, Bv, Bw, dQ, Bx, ac1, ac2, ac3 int32
	var hg, lC, ac4, ac5, ac6, ac7, cr, ac8, hh, ac9, ada, adb, By, adc, add, Bz int32
	var BA, BB, BC, BD, ade, adf, BE, adg, eT, adh, BF, BG, adi, adj, adk, BH int32
	var BI, BJ, BK, lD, jG, adl, BL, adm, adn, c, au, BM, eU, BN, ado, adp int32
	var adq, BO, BP, adr, ads, adt, BQ, BR, adu, adv, adw, BS, BT, adx, ady, adz int32
	var BU, BV, adA, adB, adC, jH, hi, adD, adE, adF, adG, a9, adH, lE, adI, adJ int32
	var BW, BX, BY, BZ, B0, B1, B2, B3, adK, adL, hj, adM, adN, adO, B4, adP int32
	var adQ, B5, B6, B7, B8, cs, B9, Ca, Cb, adR, adS, adT, jI, hk, adU, adV int32
	var adW, adX, eV, adY, hl, lF, adZ, ad0, eW, Cc, Cd, ad1, ad2, ad3, Ce, ad4 int32
	var ad5, Cf, Cg, Ch, Ci, ct, Cj, Ck, Cl, ad6, ad7, ad8, jJ, hm, ad9, aea int32
	var aeb, aec, eX, aed, hn, lG, aee, aef, eY, Cm, Cn, aeg, aeh, aei, Co, aej int32
	var aek, Cp, Cq, Cr, Cs, lH, dR, Ct, ael, aem, aen, ho, lI, aeo, aep, aeq int32
	var aer, eZ, aes, hp, Cu, aet, aeu, e0, Cv, Cw, aev, aew, aex, Cx, aey, aez int32
	var Cy, Cz, CA, CB, cu, CC, CD, CE, aeA, aeB, aeC, jK, hq, aeD, aeE, aeF int32
	var aeG, e1, aeH, hr, lJ, aeI, aeJ, e2, CF, CG, aeK, aeL, aeM, CH, aeN, aeO int32
	var CI, CJ, CK, CL, cv, CM, CN, CO, aeP, aeQ, aeR, jL, hs, aeS, aeT, aeU int32
	var aeV, e3, aeW, ht, lK, aeX, aeY, e4, CP, CQ, aeZ, ae0, ae1, CR, ae2, ae3 int32
	var CS, CT, CU, CV, lL, dS, CW, ae4, ae5, ae6, hu, lM, ae7, ae8, ae9, afa int32
	var e5, afb, hv, CX, afc, afd, e6, CY, CZ, afe, aff, afg, C0, afh, afi, C1 int32
	var C2, C3, C4, cw, C5, C6, C7, afj, afk, afl, jM, hw, afm, afn, afo, afp int32
	var e7, afq, hx, lN, afr, afs, e8, C8, C9, aft, afu, afv, Da, afw, afx, Db int32
	var Dc, Dd, De, dT, Df, afy, afz, afA, hy, lO, afB, afC, afD, afE, cx, afF int32
	var hz, afG, afH, afI, Dg, afJ, afK, Dh, Di, Dj, Dk, Dl, dU, Dm, afL, afM int32
	var afN, hA, lP, afO, afP, afQ, afR, cy, afS, hB, afT, afU, afV, Dn, afW, afX int32
	var Do, Dp, Dq, Dr, cz, Ds, afY, afZ, af0, Dt, af1, af2, af3, hC, lQ, af4 int32
	var af5, af6, af7, cA, af8, hD, af9, aga, agb, Du, agc, agd, Dv, Dw, Dx, Dy int32
	var Dz, cB, DA, age, agf, agg, DB, agh, agi, agj, hE, lR, agk, agl, agm, agn int32
	var cC, ago, hF, agp, agq, agr, DC, ags, agt, DD, DE, DF, DG, dV, DH, agu int32
	var agv, agw, hG, lS, agx, agy, agz, agA, cD, agB, hH, agC, agD, agE, DI, agF int32
	var agG, DJ, DK, DL, DM, DN, dW, DO, agH, agI, agJ, hI, lT, agK, agL, agM int32
	var agN, cE, agO, hJ, agP, agQ, agR, DP, agS, agT, DQ, DR, DS, DT, dX, DU int32
	var agU, agV, agW, hK, lU, agX, agY, agZ, ag0, cF, ag1, hL, ag2, ag3, ag4, DV int32
	var ag5, ag6, DW, DX, DY, DZ, D0, dY, D1, ag7, ag8, ag9, hM, lV, aha, ahb int32
	var ahc, ahd, cG, ahe, hN, ahf, ahg, ahh, D2, ahi, ahj, D3, D4, D5, D6, D7 int32
	var ahk, ahl, D8, ahm, e9, ahn, D9, Ea, aho, ahp, ahq, Eb, Ec, Ed, Ee, lW int32
	var jN, ahr, Ef, ahs, aht, z, dZ, Eg, ahu, ahv, ahw, hO, lX, ahx, ahy, ahz int32
	var ahA, cH, ahB, hP, ahC, ahD, ahE, Eh, ahF, ahG, Ei, Ej, Ek, El, Em, bz int32
	var En, ahH, ahI, ahJ, Eo, ahK, ahL, ahM, Ep, ahN, ahO, ahP, Eq, ahQ, ahR, ahS int32
	var Er, ahT, ahU, ahV, hQ, lY, ahW, ahX, ahY, ahZ, b0, ah0, ah1, lZ, Es, hR int32
	var ah2, ah3, ah4, Et, ah5, ah6, Eu, Ev, Ew, Ex, b1, Ey, ah7, ah8, ah9, Ez int32
	var aia, aib, aic, EA, aid, aie, aif, hS, l1, aig, aih, aii, aij, cI, aik, hT int32
	var ail, aim, ain, EB, aio, aip, EC, ED, EE, EF, EG, d0, EH, aiq, air, ais int32
	var hU, l2, ait, aiu, aiv, aiw, cJ, aix, hV, aiy, aiz, aiA, EI, aiB, aiC, EJ int32
	var EK, EL, EM, d1, EN, aiD, aiE, aiF, hW, l3, aiG, aiH, aiI, aiJ, cK, aiK int32
	var hX, aiL, aiM, aiN, EO, aiO, aiP, EP, EQ, ER, ES, ET, d2, EU, aiQ, aiR int32
	var aiS, hY, l4, aiT, aiU, aiV, aiW, cL, aiX, hZ, aiY, aiZ, ai0, EV, ai1, ai2 int32
	var EW, EX, EY, EZ, E0, ai3, ai4, E1, ai5, fa, ai6, E2, E3, ai7, ai8, ai9 int32
	var E4, E5, E6, E7, aja, ajb, gi, aZ, E8, E9, Fa, l5, al, Fb, Fc, aA int32
	var Fd, l6, Fe, ajc, ajd, V, Ff, aje, ajf, Fg, Fh, l7, a3, Fi, l8, cM int32
	var Fj, ajg, ajh, aji, Fk, ajj, ajk, ajl, h0, l9, ajm, ajn, ajo, ajp, ba, ajq int32
	var ajr, ajs, ajt, Fl, Fm, aju, ajv, ajw, Fn, ajx, ajy, h1, ajz, ajA, ajB, Fo int32
	var ajC, ajD, Fp, Fq, Fr, Fs, ma, cN, Ft, Fu, ajE, ajF, ajG, Fv, Fw, ajH int32
	var ajI, ajJ, jO, h2, ajK, ajL, ajM, ajN, cO, ajO, h3, ajP, ajQ, ajR, Fx, ajS int32
	var ajT, Fy, Fz, FA, jP, cP, FB, ajU, ajV, ajW, h4, mb, ajX, ajY, ajZ, aj0 int32
	var cQ, aj1, h5, aj2, aj3, aj4, FC, aj5, aj6, FD, FE, FF, FG, mc, d3, FH int32
	var FI, aj7, aj8, aj9, jQ, h6, aka, akb, akc, akd, cR, ake, h7, akf, akg, akh int32
	var FJ, aki, akj, FK, FL, FM, FN, akk, akl, d4, akm, FO, FP, FQ, akn, ako int32
	var akp, FR, FS, FT, FU, FV, FW, FX, FY, FZ, akq, akr, gj, a0, F0, F1 int32
	var F2, am, F3, F4, F5, aB, md, F6, aks, akt, F, aku, akv, F7, F8, ah int32
	var d5, F9, akw, akx, aky, akz, akA, akB, Ga, akC, akD, Gb, Gc, Gd, jR, bm int32
	var Ge, akE, akF, akG, Gf, akH, akI, akJ, Gg, akK, akL, akM, Gh, akN, akO, akP int32
	var h8, me, akQ, akR, akS, akT, a4, akU, akV, akW, akX, Gi, akY, akZ, ak0, Gj int32
	var ak1, ak2, h9, ak3, ak4, ak5, Gk, ak6, ak7, Gl, Gm, Gn, mf, cS, Go, ak8 int32
	var ak9, ala, Gp, alb, alc, ald, ia, mg, ale, alf, alg, alh, cT, ali, ib, alj int32
	var alk, all, Gq, alm, aln, Gr, Gs, Gt, mh, b2, Gu, alo, alp, alq, Gv, alr int32
	var als, alt, Gw, alu, alv, alw, ic, mi, alx, aly, alz, alA, cU, alB, id, alC int32
	var alD, alE, Gx, alF, alG, Gy, Gz, GA, mj, d6, GB, alH, alI, alJ, ie, mk int32
	var alK, alL, alM, alN, cV, alO, ig, alP, alQ, alR, GC, alS, alT, GD, GE, GF int32
	var ml, d7, GG, alU, alV, alW, ih, mm, alX, alY, alZ, al0, cW, al1, ii, al2 int32
	var al3, al4, GH, al5, al6, GI, GJ, GK, al7, al8, GL, d8, al9, GM, GN, GO int32
	var GP, ama, amb, amc, GQ, GR, GS, GT, GU, GV, GW, GX, amd, ame, gk, mn int32
	var GY, a1, GZ, G4, Ha, Y, mo, Hb, Hc, Hd, ad, He, Hf, mp, Hg, amf int32
	var amg, A, Hh, amh, ami, Hi, Hj, Hk, Hl, Hm, ao, b3, ae, Hn, amj, amk int32
	var aml, Ho, amm, amn, amo, Hp, amp, amq, amr, Hq, ams, amt, amu, Hr, amv, amw int32
	var amx, Hs, amy, amz, amA, ij, mq, amB, amC, amD, amE, av, amF, amG, amH, amI int32
	var Ht, amJ, amK, amL, Hu, amM, amN, amO, Hv, amP, amQ, amR, Hw, amS, amT, ik int32
	var amU, amV, amW, Hx, amX, amY, Hy, Hz, HA, HB, mr, cX, HC, HD, amZ, am0 int32
	var am1, HE, HF, am2, am3, am4, jS, il, am5, am6, am7, am8, cY, am9, im, ana int32
	var anb, anc, HG, and, ane, HH, HI, HJ, gl, bn, HK, anf, ang, anh, HL, ani int32
	var anj, ank, HM, anl, anm, ann, in, ms, ano, anp, anq, anr, cZ, ans, io, ant int32
	var anu, anv, HN, anw, anx, HO, HP, HQ, HR, mt, d9, HS, HT, anz, anA, anB int32
	var jT, ip, anC, anD, anE, anF, c0, anG, iq, anH, anI, anJ, HU, anK, anL, HV int32
	var HW, HX, jU, c1, HY, anM, anN, anO, ir, mu, anP, anQ, anR, anS, c2, anT int32
	var is, anU, anV, anW, HZ, anX, anY, H0, H1, H2, H3, H4, anZ, an0, ea, an1 int32
	var H5, H6, H7, H8, an2, an3, an4, H9, Ia, Ib, Ic, Id, Ie, If, Ig, mv int32
	var jV, an5, Ih, an6, an7, o, c3, Ii, Ij, Ik, an8, an9, aoa, aob, aoc, aod int32
	var Il, aoe, aof, Im, In, Io, Ip, G, aog, aoh, aoi, bA, gm, Iq, aoj, aok int32
	var aol, Ir, Is, aom, aon, aoo, gn, It, aop, aoq, aor, Iu, Iv, aos, aot, aou int32
	var gp, Iw, aov, aow, aox, Ix, Iy, aoy, aoz, gq, Iz, aoA, aoB, aoC, IA, IB int32
	var aoD, aoE, gr, IC, aoF, aoG, aoH, ID, IE, IF, IG, aoI, aoJ, aoK, IH, aoL int32
	var aoM, aoN, aoO, II, aoP, aoQ, aoR, aoS, IJ, aoT, aoU, aoV, aoW, IK, aoX, aoY int32
	var aoZ, ao0, IL, ao1, ao2, ao3, ao4, ao5, ao6, ao7, IM, ao8, ao9, IN, IO, IP int32
	var IQ, ab, IR, b4, IS, apa, apb, apc, IT, IU, apd, ape, apf, IV, IW, apg int32
	var aph, api, IX, IY, apj, apk, apl, IZ, I0, apm, apn, apo, I1, I2, app, apq int32
	var apr, I3, I4, aps, apt, apu, I5, I6, apv, apw, apx, jW, it, apy, apz, apA int32
	var apB, bb, apC, jX, apD, apE, I7, I8, apF, apG, iu, apH, apI, apJ, I9, apK int32
	var apL, Ja, Jb, Jc, Jd, Je, jY, bM, Jf, apM, apN, apO, Jg, apP, apQ, apR int32
	var iv, mw, apS, apT, apU, apV, c4, apW, iw, apX, apY, apZ, Jh, ap0, ap1, Ji int32
	var Jj, Jk, Jl, c5, Jm, Jn, Jo, ap2, ap3, ap4, jZ, ix, ap5, ap6, ap7, ap8 int32
	var c6, ap9, iy, aqa, aqb, aqc, Jp, aqd, aqe, Jq, Jr, Js, Jt, mx, c7, Ju int32
	var aqf, aqg, aqh, iz, my, aqi, aqj, aqk, aql, c8, aqm, iA, aqn, aqo, aqp, Jv int32
	var aqq, aqr, Jw, Jx, Jy, Jz, c9, JA, JB, JC, aqs, aqt, aqu, j0, iB, aqv int32
	var aqw, aqx, aqy, da, aqz, iC, aqA, aqB, aqC, JD, aqD, aqE, JE, JF, JG, JH int32
	var JI, aqF, aqG, JJ, mz, aqH, fb, aqI, JK, aqJ, aqK, aqL, mA, JL, JM, JN int32
	var JO, aw, JP, fc, JQ, aqM, aqN, aqO, JR, JS, aqP, aqQ, aqR, JT, JU, aqS int32
	var aqT, aqU, JV, JW, aqV, aqW, aqX, JX, JY, aqY, aqZ, aq0, iD, mB, aq1, aq2 int32
	var aq3, aq4, bo, aq5, j1, aq6, aq7, JZ, J0, aq8, aq9, iE, J1, ara, arb, arc int32
	var J2, J3, bp, J4, ard, are, arf, J5, arg, arh, ari, J6, arj, ark, arl, J7 int32
	var arm, arn, aro, J8, arp, arq, arr, J9, ars, art, aru, iF, mC, arv, arw, arx int32
	var ary, db, arz, arA, mD, Ka, iG, Kb, Kc, arB, arC, arD, Kd, Ke, gs, Kf int32
	var Kg, arE, arF, arG, Kh, Ki, b5, b6, Kj, Kk, mE, j2, Kl, bc, bd, iH int32
	var Km, mF, fd, fe, ff, Kn, mG, mH, Ko, j3, j4, Kp, Kq, Kr, Ks, Kt int32
	var Ku, fg, fh, Kv, Kw, Kx, Ky, Kz, KA, S, T, KB, KC, KD, KE, KF int32
	var j5, b7, b8, b9, ca, KG, bq, br, bs, iI, iJ, iK, iL, KH, KI, dc int32
	var dd, de, df, mI, mJ, mK, mL, mM, KJ, KK, B, C, D, E, eb, ec int32
	var ed, ee, ef, KL, mN, j6, j7, j8, KM, KN, KO, KP, KQ, fi, fj, fk int32
	var fl, fm, KR, mO, mP, mQ, mR, mS, KS, mT, mU, mV, KT, mW, iM, iN int32
	var iO, iP, iQ, KU, KV, mX, KW, dg, dh, di, KX, KY, KZ, K0, K1, K2 int32
	var K3, K4, K5, K6, K7, K8, be, bf, bg, bh, bi, K9, H, I, J, K int32
	var La, Lb, mY, Lc, mZ, aC, aD, aE, aF, bt, bu, bN, bO, bP, bQ, eg int32
	var eh, ei, ej, ek, Ld, bB, bC, bD, Le, Lf, Lg, Lh, aO, aP, aQ, aR int32
	var aS, Li, h, g, i, j, k, l, n, Lj, Lk, m0, m1, m2, m3, m4 int32
	var m5, L, N, O, P, Q, R, Ll, Lm, iR, iS, iT, iU, iV, u, v int32
	var w, x, y, Ln, Lo, iW, iX, iY, iZ, q, r, s, t, Lp, Lq, i0 int32
	var i1, i2, i3, i4, i5, Lr, Ls, i6, i7, i8, i9, Lt, Lu, Lv, arH, arI int32
	var arJ, m6, m7, Lw, Lx, Ly, Lz, e, f, arK, LA, arL, arM, m8, LB, j9 int32
	var arN, LC, LD, arO, arP, arQ, arR, arS, arT, LE, m9 int32
	var arU, arV int64
	var LF, LG, LH, LI, LJ, LK float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LU, O1, O9, PI, Qb, QW, Rv, R3, Sq, SK, S8, Ul, ZF, ZT, aah, aaA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaQ, aa6, abj, abw, abJ, abW, ab9, aco, acD, acV, ac8, adh, adH, adY, aed, aes
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aeH, aeW, afb, afq, afF, afS, af8, ago, agB, agO, ag1, ahe, ahn, ahB, ah0, aik
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aix, aiK, aiX, ai6, ajq, ajr, ajO, aj1, ake, akm, akU, akV, ali, alB, alO, al1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = al9, amF, amG, am9, ans, anG, anT, an1, apC, apW, ap9, aqm, aqz, aqI, aq5, arz
	LL = m.G0
	b = LL - 256
	m.G0 = b
	LM = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[0])))
	if na == 0 {
		goto gF
	}
	if na != l0 {
		goto gG
	}
	m9 = 0
bl:
	m.G0 = b + 256
	return m9
gF:
	nb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nb {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nb + 1
gH:
	nc = m.G1
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[0]))) = l0
	ja = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1]))) = ja
	ka = 0
	if ja != 0 {
		goto gI
	}
	e = ka
	f = 1
a:
	arK = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(arK)+uint32(_consts[0])))
	if LA == 0 {
		goto gJ
	}
	arL = m.G1
	arM = *(*int32)(unsafe.Add(a, uint32(arL)+uint32(_consts[1])))
	if e^1|base.B2i32(arM == 0) != 0 {
		j9 = LA
		goto gK
	}
	m8 = m.G1
	Fn3081(m, m8+6862, f, m8+843)
	a = m.M
	LB = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[0])))
	if LB == 0 {
		goto v
	}
	j9 = LB
gK:
	arN = m.G1
	*(*int32)(unsafe.Add(a, uint32(arN)+uint32(_consts[0]))) = 0
	LC = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < LC {
		goto v
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = LD
	if LD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
v:
	arS = m.G1
	arT = *(*int32)(unsafe.Add(a, uint32(arS)+uint32(_consts[0])))
	if arT != 0 {
		goto gL
	}
	LE = -1
gM:
	m9 = LE
	goto bl
gG:
	LN = m.G1
	LO = m.G6
	LP = *(*int32)(unsafe.Add(a, uint32(LO)))
	m.Env.PyErr_SetString(m, LP, LN+98863)
	a = m.M
	m9 = -1
	goto bl
gI:
	nd = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < nd {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = nd + 1
gN:
	ne = m.G1
	nf = m.Env.PyImport_AddModuleRef(m, ne+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[2]))) = nf
	if nf == 0 {
		e = ka
		f = 1
		goto a
	}
	ng = m.G1
	nh = m.Env.PyImport_AddModuleRef(m, ng+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[3]))) = nh
	if nh == 0 {
		e = ka
		f = 1
		goto a
	}
	ni = 0
	kb = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[0])))
	LR = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[2])))
	LS = m.Env.PyObject_SetAttrString(m, LQ, kb+84169, LR)
	a = m.M
	if !(ni <= LS) {
		e = ni
		f = 1
		goto a
	}
	LT = m.G7
	kc = *(*int32)(unsafe.Add(a, uint32(LT)))
	if kc&-65536 == 51314688 {
		goto gO
	}
	nj = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(kc) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(kc)>>(uint(nj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	kd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kd + 6867
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kd + 46433
	nk = b + 48
	LU = m.Env.PyOS_snprintf(m, nk, int32(200), kd+68343, b+nj)
	a = m.M
	nl = 1
	ke = 0
	LV = m.Env.PyErr_WarnEx(m, ke, nk, nl)
	a = m.M
	if LV < ke {
		e = ke
		f = nl
		goto a
	}
gO:
	nm = 0
	LW = m.G1
	nn = m.Env.PyTuple_New(m, nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[4]))) = nn
	if nn == 0 {
		e = nm
		f = 1
		goto a
	}
	no = 0
	np = m.G1
	nq = m.Env.PyBytes_FromStringAndSize(m, np+104833, no)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[5]))) = nq
	if nq == 0 {
		e = no
		f = 1
		goto a
	}
	nr = 0
	ns = m.G1
	nt = m.Env.PyUnicode_FromStringAndSize(m, ns+104833, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[6]))) = nt
	if nt == 0 {
		e = nr
		f = 1
		goto a
	}
	kf = 0
	bj = m.Env.PyBytes_FromStringAndSize(m, kf, int32(28018))
	a = m.M
	if bj == kf {
		e = kf
		f = 1
		goto a
	}
	gt = bj + 16
	nu = 0
	nv = nu
	kg = nu
gP:
	LX = m.G1
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(LX+297120+kg))))
	fn = nv
	jb = LY | 65280
	el = kg + 1
gQ:
	if jb&1 == 0 {
		goto gR
	}
	LZ = m.G1
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(LZ+297120+el))))
	*(*uint8)(unsafe.Add(a, uint32(gt+fn))) = uint8(L0)
	nw = 1
	jd = fn + nw
	je = el + nw
gS:
	if 28018 <= uint32(jd) {
		goto gT
	}
	if jb&512 == 0 {
		nv = jd
		kg = je
		goto gP
	}
	fn = jd
	jb = int32(uint32(jb) >> 1)
	el = je
	goto gQ
gT:
	if je != 15305 {
		goto gU
	}
	kl = 0
	km = kl
	jf = kl
	kn = kl
gV:
	Ma = m.G1
	Mb = int32(*(*uint16)(unsafe.Add(a, uint32(Ma+294384+jf))))
	nA = Mb & 4095
	nB = 0
	jg = m.Env.PyUnicode_DecodeUTF8(m, gt+km, nA, nB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jg
	if jg == nB {
		jh = jg
		goto bm
	}
	if uint32(kn) < 120 {
		jh = jg
		goto bm
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jh = Mc
bm:
	if jh != 0 {
		goto gW
	}
	nC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nC {
		goto J
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nD
	if nD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
J:
	e = 0
	f = 1
	goto a
gR:
	nx = el + 2
	L3 = m.G1
	ny = L3 + 297120 + el
	nz = int32(*(*int8)(unsafe.Add(a, uint32(ny))))
	kh = nz & 255
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(ny+1))))
	if nz <= -1 {
		goto gX
	}
	ki = nx
	jc = gu
	kj = kh
bn:
	kk = jc + 3
	if kk == 0 {
		goto gY
	}
	base.MemoryCopy(m, gt+fn, gt+(fn-(kj+jc))+-3, kk)
gY:
	jd = kk + fn
	je = ki
	goto gS
gX:
	if !(base.I32_extend8_s(gu) < 0) {
		ki = nx
		jc = gu & 31
		kj = gu<<2&384 + kh
		goto bn
	}
	L5 = m.G1
	L7 = int32(*(*uint8)(unsafe.Add(a, uint32(L5+297120+el+2))))
	ki = el + 3
	jc = L7
	kj = gu<<7&16256 + kh
	goto bn
bo:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	e = Ly
	f = Lz
	goto a
gU:
	arH = m.G1
	arI = m.G6
	arJ = *(*int32)(unsafe.Add(a, uint32(arI)))
	m.Env.PyErr_SetString(m, arJ, arH+67512)
	a = m.M
	m6 = 0
	m7 = 1
	Lw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Lw {
		e = m6
		f = m7
		goto a
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Lx
	if Lx != 0 {
		e = m6
		f = m7
		goto a
	}
	Ly = m6
	Lz = m7
	goto bo
gZ:
	ko = nE
	ji = -440
g0:
	nG = m.G1
	Me = int32(*(*uint16)(unsafe.Add(a, uint32(nG+296672+ji+440))))
	nH = Me & 4095
	nI = m.Env.PyBytes_FromStringAndSize(m, gt+ko, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nG+901412+ji+3296))) = nI
	if nI != 0 {
		goto g1
	}
	kp = 0
	kq = 1
	nJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nJ {
		e = kp
		f = kq
		goto a
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nK
	if nK == 0 {
		Ly = kp
		Lz = kq
		goto bo
	}
	e = kp
	f = kq
	goto a
gW:
	Md = m.G1
	*(*int32)(unsafe.Add(a, uint32(Md+901412+jf+576))) = jh
	nE = km + nA
	nF = kn + 1
	if nF != 570 {
		km = nE
		jf = jf + 4
		kn = nF
		goto gV
	}
	goto gZ
g2:
	nM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nM {
		goto bp
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nN
	if nN != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bp:
	kr = 576
g3:
	Mf = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf+901412+kr)))
	Mh = m.Env.PyObject_Hash(m, Mg)
	a = m.M
	if Mh == -1 {
		goto J
	}
	nO = kr + 4
	if nO != 3296 {
		kr = nO
		goto g3
	}
	nP = m.G1
	gv = 0
	ks = nP + 904708
	kt = nP + 312414
g4:
	if 17 < uint32(gv) {
		goto g5
	}
	Mi = m.G1
	Mj = int32(*(*int8)(unsafe.Add(a, uint32(Mi+312432+gv))))
	ku = Mj
bq:
	nQ = m.Env.PyLong_FromLong(m, ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks))) = nQ
	if nQ == 0 {
		goto J
	}
	nR = gv + 1
	if nR != 21 {
		gv = nR
		ks = ks + 4
		kt = kt + 2
		goto g4
	}
	nS = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if nS == 0 {
		goto K
	}
	Ml = m.G1
	gw = m.Env.PyUnicode_FromStringAndSize(m, Ml+94257, int32(9))
	a = m.M
	if gw == 0 {
		goto K
	}
	gx = m.Env.PyObject_GetItem(m, nS, gw)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < nT {
		goto br
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = nU
	if nU != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
br:
	if gx == 0 {
		goto K
	}
	nV = m.Env.PyObject_IsTrue(m, gx)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < nW {
		goto bs
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = nX
	if nX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
bs:
	if nV == -1 {
		goto K
	}
	Mm = m.G1
	*(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[7]))) = nV
g6:
	Mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mp != 0 {
		goto k
	}
	Mq = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Mq
	nZ = 1
	gy = m.Env.PyTuple_Pack(m, nZ, b)
	a = m.M
	if gy == 0 {
		goto g7
	}
	n0 = m.G1
	n1 = Fn3051(m, 0, n0+724880, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[8]))) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < n2 {
		n4 = n1
		goto g8
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = n3
	if n3 != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
g9:
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[8])))
	n4 = Ms
g8:
	if n4 != 0 {
		goto bt
	}
g7:
	Mt = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mt == 0 {
		goto bt
	}
	e = 1
	f = nZ
	goto a
g1:
	nL = ji + 4
	if nL != 0 {
		ko = ko + nH
		ji = nL
		goto g0
	}
	goto g2
g5:
	if gv == 20 {
		ku = 1048576
		goto bq
	}
	Mk = int32(*(*int16)(unsafe.Add(a, uint32(kt))))
	ku = Mk
	goto bq
K:
	nY = 1
	Mn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[7]))) = nY
	Mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mo == 0 {
		goto g6
	}
	e = 1
	f = nY
	goto a
k:
	Lv = 1
	e = Lv
	f = Lv
	goto a
bt:
	Mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mu != 0 {
		goto k
	}
	kv = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[8])))
	n5 = Fn3051(m, Mv, kv+724968, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[9]))) = n5
	if n5 != 0 {
		goto ha
	}
	Mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Mw != 0 {
		goto k
	}
ha:
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[10])))
	if My == 0 {
		goto hb
	}
	kw = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[0])))
	MA = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[11])))
	MB = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[12])))
	MC = m.Env.PyObject_SetAttr(m, Mz, MA, MB)
	a = m.M
	if MC < 0 {
		goto k
	}
hb:
	kx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if kx == 0 {
		goto k
	}
	MD = m.G1
	ME = m.Env.PyDict_GetItemString(m, kx, MD+6867)
	a = m.M
	if ME != 0 {
		goto hc
	}
	n6 = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[0])))
	MG = m.Env.PyDict_SetItemString(m, kx, n6+6867, MF)
	a = m.M
	if MG < 0 {
		goto k
	}
hc:
	MH = Fn3052(m)
	a = m.M
	if MH < 0 {
		goto k
	}
	MI = Fn3053(m)
	a = m.M
	if MI < 0 {
		goto k
	}
	MJ = Fn3054(m)
	a = m.M
	if MJ < 0 {
		goto k
	}
	MK = Fn3055(m)
	a = m.M
	if MK < 0 {
		goto k
	}
	ML = Fn3056(m)
	a = m.M
	if ML < 0 {
		goto k
	}
	MM = Fn3057(m)
	a = m.M
	if MM < 0 {
		goto k
	}
	MN = Fn3058(m)
	a = m.M
	if MN < 0 {
		goto k
	}
	MO = Fn3059(m)
	a = m.M
	if MO < 0 {
		goto k
	}
	bk = 1
	MP = Fn3060(m)
	a = m.M
	if !(0 <= MP) {
		e = bk
		f = 1
		goto a
	}
	MQ = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[13])))
	jj = 0
	fo = Fn3061(m, MR, jj, jj, jj, jj)
	a = m.M
	if fo == 0 {
		e = bk
		f = 3
		goto a
	}
	n7 = 0
	n8 = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[1])))
	MT = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[13])))
	MU = m.Env.PyDict_SetItem(m, MS, MT, fo)
	a = m.M
	if n7 <= MU {
		goto hd
	}
	bB = 3
	bC = fo
	bD = n7
p:
	Le = bB
	Lf = bC
	Lg = bD
	Lh = 0
he:
	aO = Le
	aP = Lf
	aQ = Lg
	aR = Lh
	aS = 0
j:
	Li = 0
	h = aO
	g = aP
	i = aQ
	j = aR
	k = Li
	l = aS
	n = Li
b:
	Lj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Lj {
		goto bu
	}
	Lk = Lj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Lk
	if Lk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bu:
	m0 = h
	m1 = i
	m2 = j
	m3 = k
	m4 = l
	m5 = n
hf:
	if m3 == 0 {
		iR = m0
		iS = m1
		iT = m2
		iU = m4
		iV = m5
		goto U
	}
	L = m0
	N = m1
	O = m2
	P = m3
	Q = m4
	R = m5
h:
	Ll = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Ll {
		iR = L
		iS = N
		iT = O
		iU = Q
		iV = R
		goto U
	}
	Lm = Ll + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Lm
	if Lm != 0 {
		iR = L
		iS = N
		iT = O
		iU = Q
		iV = R
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	iR = L
	iS = N
	iT = O
	iU = Q
	iV = R
U:
	if iV == 0 {
		iW = iR
		iX = iS
		iY = iT
		iZ = iU
		goto V
	}
	u = iR
	v = iS
	w = iT
	x = iU
	y = iV
d:
	Ln = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Ln {
		iW = u
		iX = v
		iY = w
		iZ = x
		goto V
	}
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Lo
	if Lo != 0 {
		iW = u
		iX = v
		iY = w
		iZ = x
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	iW = u
	iX = v
	iY = w
	iZ = x
V:
	if iZ == 0 {
		i0 = iW
		i1 = iX
		i2 = iY
		goto W
	}
	q = iW
	r = iX
	s = iY
	t = iZ
c:
	Lp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Lp {
		i0 = q
		i1 = r
		i2 = s
		goto W
	}
	Lq = Lp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Lq
	if Lq != 0 {
		i0 = q
		i1 = r
		i2 = s
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i0 = q
	i1 = r
	i2 = s
W:
	if i2 == 0 {
		i6 = i0
		i7 = i1
		goto X
	}
	i3 = i0
	i4 = i1
	i5 = i2
bv:
	Lr = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < Lr {
		i6 = i3
		i7 = i4
		goto X
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = Ls
	if Ls != 0 {
		i6 = i3
		i7 = i4
		goto X
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
	i6 = i3
	i7 = i4
X:
	if i7 == 0 {
		e = bk
		f = i6
		goto a
	}
	i8 = i6
	i9 = i7
bw:
	Lt = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < Lt {
		e = bk
		f = i8
		goto a
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = Lu
	if Lu != 0 {
		e = bk
		f = i8
		goto a
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
	e = bk
	f = i8
	goto a
hd:
	n9 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < n9 {
		goto bx
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = oa
	if oa != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bx:
	gz = 0
	MV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[14])))
	fp = Fn3061(m, MW, gz, gz, gz, gz)
	a = m.M
	if fp == 0 {
		e = bk
		f = 4
		goto a
	}
	ob = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
	MY = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[14])))
	MZ = m.Env.PyDict_SetItem(m, MX, MY, fp)
	a = m.M
	if !(0 <= MZ) {
		bB = 4
		bC = fp
		bD = gz
		goto p
	}
	oc = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < oc {
		goto by
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = od
	if od != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
by:
	gA = 0
	M0 = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[15])))
	fq = Fn3061(m, M1, gA, gA, gA, gA)
	a = m.M
	if fq == 0 {
		e = bk
		f = 5
		goto a
	}
	oe = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[1])))
	M3 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[15])))
	M4 = m.Env.PyDict_SetItem(m, M2, M3, fq)
	a = m.M
	if !(0 <= M4) {
		bB = 5
		bC = fq
		bD = gA
		goto p
	}
	of = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < of {
		goto bz
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = og
	if og != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bz:
	gB = 0
	M5 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[16])))
	fr = Fn3061(m, M6, gB, gB, gB, gB)
	a = m.M
	if fr == 0 {
		e = bk
		f = 6
		goto a
	}
	oh = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[1])))
	M8 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[16])))
	M9 = m.Env.PyDict_SetItem(m, M7, M8, fr)
	a = m.M
	if !(0 <= M9) {
		bB = 6
		bC = fr
		bD = gB
		goto p
	}
	oi = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < oi {
		goto bA
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = oj
	if oj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
bA:
	gC = 0
	Na = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[17])))
	fs = Fn3061(m, Nb, gC, gC, gC, gC)
	a = m.M
	if fs == 0 {
		e = bk
		f = 7
		goto a
	}
	ok = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	Nd = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[17])))
	Ne = m.Env.PyDict_SetItem(m, Nc, Nd, fs)
	a = m.M
	if !(0 <= Ne) {
		bB = 7
		bC = fs
		bD = gC
		goto p
	}
	ol = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ol {
		goto bB
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = om
	if om != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bB:
	gD = 0
	Nf = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[18])))
	ft = Fn3061(m, Ng, gD, gD, gD, gD)
	a = m.M
	if ft == 0 {
		e = bk
		f = 8
		goto a
	}
	on = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[1])))
	Ni = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[18])))
	Nj = m.Env.PyDict_SetItem(m, Nh, Ni, ft)
	a = m.M
	if !(0 <= Nj) {
		bB = 8
		bC = ft
		bD = gD
		goto p
	}
	oo = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < oo {
		goto bC
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = op
	if op != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bC:
	ky = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Nk
	Nl = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Nl
	kz = 0
	Nm = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[21])))
	bR = Fn3061(m, Nm, b+48, 2, kz, kz)
	a = m.M
	if bR == 0 {
		e = bk
		f = 9
		goto a
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[20])))
	jk = 9
	os = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[19])))
	fu = Fn3062(m, bR, os)
	a = m.M
	if fu == 0 {
		dg = jk
		dh = bR
		di = kz
		goto t
	}
	ot = 0
	Nn = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[1])))
	Np = m.Env.PyDict_SetItem(m, No, os, fu)
	a = m.M
	if Np < ot {
		bN = jk
		bO = bR
		bP = fu
		bQ = ot
		goto q
	}
	ou = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ou {
		goto bD
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ov
	if ov != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bD:
	fv = Fn3062(m, bR, or)
	a = m.M
	if fv == 0 {
		bt = jk
		bu = bR
		goto n
	}
	ow = 0
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[1])))
	Ns = m.Env.PyDict_SetItem(m, Nr, or, fv)
	a = m.M
	if Ns < ow {
		aC = jk
		aD = bR
		aE = fv
		aF = ow
		goto i
	}
	ox = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ox {
		goto bE
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = oy
	if oy != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bE:
	oz = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < oz {
		goto bF
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = oA
	if oA != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bF:
	oB = m.G1
	arU = *(*int64)(unsafe.Add(a, uint32(oB)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = arU
	kA = 0
	Nt = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[23])))
	bS = Fn3061(m, Nt, b+48, 2, kA, kA)
	a = m.M
	if bS != 0 {
		goto hg
	}
	e = bk
	f = 10
	goto a
w:
	Ld = 0
	h = eg
	g = eh
	i = ei
	j = Ld
	k = ej
	l = ek
	n = Ld
	goto b
q:
	eg = bN
	eh = bO
	ei = 0
	ej = bP
	ek = bQ
	goto w
n:
	bB = bt
	bC = bu
	bD = 0
	goto p
i:
	eg = aC
	eh = aD
	ei = 0
	ej = aE
	ek = aF
	goto w
bG:
	mZ = 0
	h = Lb
	g = mY
	i = mZ
	j = mZ
	k = mY
	l = Lc
	n = mZ
	goto b
f:
	La = 0
	L = H
	N = La
	O = La
	P = I
	Q = J
	R = K
	goto h
l:
	K9 = 0
	h = be
	g = bf
	i = K9
	j = K9
	k = bg
	l = bh
	n = bi
	goto b
bH:
	be = 21
	bf = a5
	bg = K8
	bh = aV
	bi = aG
	goto l
bI:
	K7 = 0
	h = K2
	g = K3
	i = K4
	j = K7
	k = K7
	l = K5
	n = K6
	goto b
bJ:
	K2 = KY
	K3 = KZ
	K4 = 0
	K5 = K0
	K6 = K1
	goto bI
t:
	KX = 0
	aO = dg
	aP = dh
	aQ = KX
	aR = KX
	aS = di
	goto j
hg:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[24])))
	jl = 10
	oE = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[22])))
	fw = Fn3062(m, bS, oE)
	a = m.M
	if fw == 0 {
		dg = jl
		dh = bS
		di = kA
		goto t
	}
	oF = 0
	Nu = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(Nu)+uint32(_consts[1])))
	Nw = m.Env.PyDict_SetItem(m, Nv, oE, fw)
	a = m.M
	if Nw < oF {
		bN = jl
		bO = bS
		bP = fw
		bQ = oF
		goto q
	}
	oG = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < oG {
		goto bK
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = oH
	if oH != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bK:
	fx = Fn3062(m, bS, oD)
	a = m.M
	if fx == 0 {
		bt = jl
		bu = bS
		goto n
	}
	oI = 0
	Nx = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[1])))
	Nz = m.Env.PyDict_SetItem(m, Ny, oD, fx)
	a = m.M
	if Nz < oI {
		aC = jl
		aD = bS
		aE = fx
		aF = oI
		goto i
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < oJ {
		goto bL
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = oK
	if oK != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bL:
	oL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < oL {
		goto bM
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = oM
	if oM != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bM:
	oN = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = NA
	kB = 0
	NB = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[26])))
	em = Fn3061(m, NB, b+48, 1, kB, kB)
	a = m.M
	if em == 0 {
		e = 1
		f = 11
		goto a
	}
	oO = 11
	NC = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(NC)+uint32(_consts[25])))
	fy = Fn3062(m, em, oP)
	a = m.M
	if fy == 0 {
		dg = oO
		dh = em
		di = kB
		goto t
	}
	oQ = 0
	ND = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[1])))
	NF = m.Env.PyDict_SetItem(m, NE, oP, fy)
	a = m.M
	if NF < oQ {
		aC = oO
		aD = em
		aE = fy
		aF = oQ
		goto i
	}
	oR = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < oR {
		goto bN
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = oS
	if oS != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bN:
	oT = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < oT {
		goto bO
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = oU
	if oU != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bO:
	kC = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = NG
	NH = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = NH
	kD = 0
	NI = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[29])))
	bT = Fn3061(m, NI, b+48, 2, kD, kD)
	a = m.M
	if bT == 0 {
		e = 1
		f = 12
		goto a
	}
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[28])))
	jm = 12
	oX = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[27])))
	fz = Fn3062(m, bT, oX)
	a = m.M
	if fz == 0 {
		dg = jm
		dh = bT
		di = kD
		goto t
	}
	oY = 0
	NJ = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(NJ)+uint32(_consts[1])))
	NL = m.Env.PyDict_SetItem(m, NK, oX, fz)
	a = m.M
	if NL < oY {
		bN = jm
		bO = bT
		bP = fz
		bQ = oY
		goto q
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < oZ {
		goto bP
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = o0
	if o0 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
bP:
	fA = Fn3062(m, bT, oW)
	a = m.M
	if fA == 0 {
		bt = jm
		bu = bT
		goto n
	}
	o1 = 0
	NM = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(NM)+uint32(_consts[1])))
	NO = m.Env.PyDict_SetItem(m, NN, oW, fA)
	a = m.M
	if NO < o1 {
		aC = jm
		aD = bT
		aE = fA
		aF = o1
		goto i
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < o2 {
		goto bQ
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = o3
	if o3 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bQ:
	o4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < o4 {
		goto bR
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = o5
	if o5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bR:
	jn = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = NP
	NQ = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = NQ
	NR = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[32])))
	NS = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[33])))
	bU = Fn3061(m, NR, b+48, 2, NS, 1)
	a = m.M
	if bU == 0 {
		e = 1
		f = 14
		goto a
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[31])))
	jo = 14
	o8 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[30])))
	fB = Fn3062(m, bU, o8)
	a = m.M
	if fB == 0 {
		bt = jo
		bu = bU
		goto n
	}
	o9 = 0
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[1])))
	NV = m.Env.PyDict_SetItem(m, NU, o8, fB)
	a = m.M
	if NV < o9 {
		bN = jo
		bO = bU
		bP = fB
		bQ = o9
		goto q
	}
	pa = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pa {
		goto bS
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pb
	if pb != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bS:
	fC = Fn3062(m, bU, o7)
	a = m.M
	if fC == 0 {
		bt = jo
		bu = bU
		goto n
	}
	pc = 0
	NW = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[1])))
	NY = m.Env.PyDict_SetItem(m, NX, o7, fC)
	a = m.M
	if NY < pc {
		aC = jo
		aD = bU
		aE = fC
		aF = pc
		goto i
	}
	pd = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < pd {
		goto bT
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = pe
	if pe != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bT:
	pf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < pf {
		goto bU
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = pg
	if pg != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bU:
	fD = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = NZ
	N0 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N1
	N2 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N2
	N3 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[38])))
	N4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[39])))
	aT = Fn3061(m, N3, b+48, 4, N4, 1)
	a = m.M
	if aT == 0 {
		e = 1
		f = 15
		goto a
	}
	jp = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[37])))
	pi = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[36])))
	pj = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[35])))
	dj = 15
	pk = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[34])))
	fE = Fn3062(m, aT, pk)
	a = m.M
	if fE == 0 {
		bt = dj
		bu = aT
		goto n
	}
	pl = 0
	N5 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[1])))
	N7 = m.Env.PyDict_SetItem(m, N6, pk, fE)
	a = m.M
	if N7 < pl {
		bN = dj
		bO = aT
		bP = fE
		bQ = pl
		goto q
	}
	pm = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < pm {
		goto bV
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = pn
	if pn != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bV:
	fF = Fn3062(m, aT, pj)
	a = m.M
	if fF == 0 {
		bt = dj
		bu = aT
		goto n
	}
	po = 0
	N8 = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[1])))
	Oa = m.Env.PyDict_SetItem(m, N9, pj, fF)
	a = m.M
	if Oa < po {
		bN = dj
		bO = aT
		bP = fF
		bQ = po
		goto q
	}
	pp = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < pp {
		goto bW
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = pq
	if pq != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bW:
	fG = Fn3062(m, aT, pi)
	a = m.M
	if fG == 0 {
		bt = dj
		bu = aT
		goto n
	}
	pr = 0
	Ob = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[1])))
	Od = m.Env.PyDict_SetItem(m, Oc, pi, fG)
	a = m.M
	if Od < pr {
		bN = dj
		bO = aT
		bP = fG
		bQ = pr
		goto q
	}
	ps = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < ps {
		goto bX
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = pt
	if pt != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bX:
	fH = Fn3062(m, aT, ph)
	a = m.M
	if fH == 0 {
		bt = dj
		bu = aT
		goto n
	}
	pu = 0
	Oe = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[1])))
	Og = m.Env.PyDict_SetItem(m, Of, ph, fH)
	a = m.M
	if Og < pu {
		aC = dj
		aD = aT
		aE = fH
		aF = pu
		goto i
	}
	pv = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < pv {
		goto bY
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = pw
	if pw != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bY:
	px = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < px {
		goto bZ
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = py
	if py != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bZ:
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[27])))
	bV = Fn3063(m, Oi)
	a = m.M
	if bV == 0 {
		e = 1
		f = 17
		goto a
	}
	Oj = m.G9
	if bV == Oj {
		goto b0
	}
	Ok = m.G10
	if bV == Ok {
		goto b0
	}
	Ol = m.G5
	if bV != Ol {
		goto hh
	}
b0:
	Om = m.G9
	pB = base.B2i32(bV == Om)
hi:
	pC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < pC {
		goto b1
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = pD
	if pD != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
b1:
	if pB == 0 {
		goto L
	}
	pE = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = On
	kE = 0
	Oo = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[41])))
	en = Fn3061(m, Oo, b+48, 1, kE, kE)
	a = m.M
	if en != 0 {
		goto hj
	}
	e = 1
	f = 18
	goto a
hh:
	pz = 0
	pA = m.Env.PyObject_IsTrue(m, bV)
	a = m.M
	if pz <= pA {
		pB = pA
		goto hi
	}
	bB = 17
	bC = bV
	bD = pz
	goto p
b2:
	KW = 0
	u = KV
	v = KW
	w = KW
	x = mX
	y = mX
	goto d
E:
	KU = 0
	h = iM
	g = iN
	i = KU
	j = iO
	k = iP
	l = iQ
	n = KU
	goto b
M:
	h = js
	g = a6
	i = 0
	j = aJ
	k = bv
	l = aW
	n = bX
	goto b
b3:
	q = KT
	r = 0
	s = mW
	t = mW
	goto c
Y:
	H = mT
	I = mU
	J = mV
	K = 0
	goto f
Z:
	KS = 0
	h = mO
	g = mP
	i = KS
	j = mQ
	k = mR
	l = KS
	n = mS
	goto b
C:
	h = cc
	g = aK
	i = 0
	j = bx
	k = aX
	l = a7
	n = bw
	goto b
y:
	KR = 0
	h = fi
	g = fj
	i = KR
	j = KR
	k = fk
	l = fl
	n = fm
	goto b
b4:
	KQ = 0
	aO = KN
	aP = KO
	aQ = KQ
	aR = KQ
	aS = KP
	goto j
N:
	KM = 0
	u = j6
	v = j7
	w = KM
	x = KM
	y = j8
	goto d
F:
	mN = 0
	u = 88
	v = mN
	w = mN
	x = mN
	y = bF
	goto d
x:
	KL = 0
	h = eb
	g = ec
	i = ed
	j = KL
	k = ee
	l = ef
	n = KL
	goto b
e:
	eb = B
	ec = C
	ed = 0
	ee = D
	ef = E
	goto x
b5:
	KK = 0
	h = 92
	g = a8
	i = KK
	j = KK
	k = ag
	l = aM
	n = dm
	goto b
aa:
	KJ = 0
	h = mI
	g = mJ
	i = mK
	j = mL
	k = mM
	l = KJ
	n = KJ
	goto b
u:
	mI = dc
	mJ = dd
	mK = de
	mL = 0
	mM = df
	goto aa
b6:
	e = 1
	f = 194
	goto a
b7:
	e = 1
	f = 195
	goto a
b8:
	e = 1
	f = 196
	goto a
ab:
	KI = 0
	q = 199
	r = KI
	s = KI
	t = cf
	goto c
G:
	KH = 0
	L = iI
	N = iJ
	O = KH
	P = iK
	Q = KH
	R = iL
	goto h
o:
	iI = bq
	iJ = br
	iK = bs
	iL = 0
	goto G
r:
	KG = 0
	L = b7
	N = b8
	O = KG
	P = b9
	Q = ca
	R = KG
	goto h
O:
	L = lq
	N = j5
	O = 0
	P = bI
	Q = d
	R = bJ
	goto h
ac:
	KF = 0
	u = 319
	v = KF
	w = KF
	x = d
	y = ch
	goto d
b9:
	KE = 0
	u = 338
	v = KE
	w = KE
	x = d
	y = dM
	goto d
ca:
	KD = 0
	u = 350
	v = KD
	w = KD
	x = d
	y = dN
	goto d
cb:
	KC = 0
	u = 364
	v = KC
	w = KC
	x = d
	y = dO
	goto d
g:
	KB = 0
	q = S
	r = KB
	s = KB
	t = T
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	tn = 0
	Se = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[42])))
	fY = Fn3071(m, Sf, b+52, -2147483648, tn)
	a = m.M
	if fY != 0 {
		goto hk
	}
	e = 1
	f = 81
	goto a
hj:
	pF = 18
	Op = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[40])))
	fI = Fn3062(m, en, pG)
	a = m.M
	if fI == 0 {
		dg = pF
		dh = en
		di = kE
		goto t
	}
	pH = 0
	Oq = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[1])))
	Os = m.Env.PyDict_SetItem(m, Or, pG, fI)
	a = m.M
	if Os < pH {
		aC = pF
		aD = en
		aE = fI
		aF = pH
		goto i
	}
	pI = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < pI {
		goto cc
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = pJ
	if pJ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
cc:
	pK = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < pK {
		goto cd
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = pL
	if pL != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cd:
	gE = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ot
	Ou = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ou
	Ov = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ov
	arV = *(*int64)(unsafe.Add(a, uint32(gE)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = arV
	kF = 0
	Ow = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[29])))
	ap = Fn3061(m, Ow, b+48, 5, kF, kF)
	a = m.M
	if ap == 0 {
		e = 1
		f = 19
		goto a
	}
	gF = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[47])))
	pN = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[46])))
	pO = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[45])))
	pP = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[44])))
	bW = 19
	pQ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[43])))
	fJ = Fn3062(m, ap, pQ)
	a = m.M
	if fJ == 0 {
		dg = bW
		dh = ap
		di = kF
		goto t
	}
	pR = 0
	Ox = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[1])))
	Oz = m.Env.PyDict_SetItem(m, Oy, pQ, fJ)
	a = m.M
	if Oz < pR {
		bN = bW
		bO = ap
		bP = fJ
		bQ = pR
		goto q
	}
	pS = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < pS {
		goto ce
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = pT
	if pT != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
ce:
	fK = Fn3062(m, ap, pP)
	a = m.M
	if fK == 0 {
		bt = bW
		bu = ap
		goto n
	}
	pU = 0
	OA = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[1])))
	OC = m.Env.PyDict_SetItem(m, OB, pP, fK)
	a = m.M
	if OC < pU {
		bN = bW
		bO = ap
		bP = fK
		bQ = pU
		goto q
	}
	pV = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < pV {
		goto cf
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = pW
	if pW != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
cf:
	fL = Fn3062(m, ap, pO)
	a = m.M
	if fL == 0 {
		bt = bW
		bu = ap
		goto n
	}
	pX = 0
	OD = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(OD)+uint32(_consts[1])))
	OF = m.Env.PyDict_SetItem(m, OE, pO, fL)
	a = m.M
	if OF < pX {
		bN = bW
		bO = ap
		bP = fL
		bQ = pX
		goto q
	}
	pY = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < pY {
		goto cg
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = pZ
	if pZ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cg:
	fM = Fn3062(m, ap, pN)
	a = m.M
	if fM == 0 {
		bt = bW
		bu = ap
		goto n
	}
	p0 = 0
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[1])))
	OI = m.Env.PyDict_SetItem(m, OH, pN, fM)
	a = m.M
	if OI < p0 {
		bN = bW
		bO = ap
		bP = fM
		bQ = p0
		goto q
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < p1 {
		goto ch
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = p2
	if p2 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
ch:
	fN = Fn3062(m, ap, pM)
	a = m.M
	if fN == 0 {
		bt = bW
		bu = ap
		goto n
	}
	p3 = 0
	OJ = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[1])))
	OL = m.Env.PyDict_SetItem(m, OK, pM, fN)
	a = m.M
	if OL < p3 {
		aC = bW
		aD = ap
		aE = fN
		aF = p3
		goto i
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < p4 {
		goto ci
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = p5
	if p5 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
ci:
	p6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < p6 {
		goto cj
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = p7
	if p7 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cj:
	OM = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[45])))
	fO = Fn3063(m, ON)
	a = m.M
	if fO == 0 {
		e = 1
		f = 21
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fO
	kG = 0
	p8 = 21
	aU = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aU == kG {
		dg = p8
		dh = fO
		di = kG
		goto t
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < p9 {
		goto ck
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = qa
	if qa != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
ck:
	qb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qb {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = qb + 1
hl:
	aG = Fn3064(m, aU)
	a = m.M
	if aG == 0 {
		Lb = p8
		mY = aU
		Lc = kG
		goto bG
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qc {
		goto cl
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qd
	if qd != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cl:
	qe = 0
	a5 = Fn3065(m, qe, aG)
	a = m.M
	if a5 == 0 {
		H = 21
		I = aU
		J = qe
		K = aG
		goto f
	}
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[48])))
	qh = 0
	OO = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[49])))
	aV = Fn3066(m, a5, aG, qg, qg, qh, OO, qh)
	a = m.M
	if aV != 0 {
		goto hm
	}
	sR = 21
	sS = a5
	sT = aU
	sU = aG
hn:
	kQ = 0
	h = sR
	g = sS
	i = kQ
	j = kQ
	k = sT
	l = kQ
	n = sU
	goto b
ho:
	if ak == aY {
		goto hp
	}
	RC = m.G1
	RD = m.Env.PyDict_SetItemString(m, an, RC+84701, aY)
	a = m.M
	if RD < 0 {
		be = by
		bf = az
		bg = aY
		bh = an
		bi = ak
		goto l
	}
hp:
	sV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sV {
		goto cm
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sW
	if sW != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cm:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		KY = by
		KZ = az
		K0 = an
		K1 = ak
		goto bJ
	}
	sX = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[50])))
	RF = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[51])))
	RG = m.Env.PyDict_SetItem(m, at, RE, RF)
	a = m.M
	if RG < 0 {
		be = by
		bf = az
		bg = at
		bh = an
		bi = ak
		goto l
	}
	sY = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[52])))
	RI = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[53])))
	RJ = m.Env.PyDict_SetItem(m, at, RH, RI)
	a = m.M
	if RJ < 0 {
		be = by
		bf = az
		bg = at
		bh = an
		bi = ak
		goto l
	}
	sZ = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[54])))
	RL = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[55])))
	RM = m.Env.PyDict_SetItem(m, at, RK, RL)
	a = m.M
	if RM < 0 {
		be = by
		bf = az
		bg = at
		bh = an
		bi = ak
		goto l
	}
	s0 = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[56])))
	RO = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[55])))
	RP = m.Env.PyDict_SetItem(m, at, RN, RO)
	a = m.M
	if RP < 0 {
		be = by
		bf = az
		bg = at
		bh = an
		bi = ak
		goto l
	}
	s1 = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[57])))
	RR = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[58])))
	RS = m.Env.PyDict_SetItem(m, at, RQ, RR)
	a = m.M
	if RS < 0 {
		fi = by
		fj = az
		fk = at
		fl = an
		fm = ak
		goto y
	}
	s2 = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[59])))
	RU = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[58])))
	RV = m.Env.PyDict_SetItem(m, at, RT, RU)
	a = m.M
	if RV < 0 {
		fi = by
		fj = az
		fk = at
		fl = an
		fm = ak
		goto y
	}
	RW = *(*int32)(unsafe.Add(a, uint32(an)+4))
	RX = m.G11
	RY = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[60])))
	if RW != RX {
		goto hq
	}
	RZ = m.Env.PyDict_SetItem(m, an, s3, at)
	a = m.M
	s4 = RZ
hr:
	if s4 < 0 {
		fi = by
		fj = az
		fk = at
		fl = an
		fm = ak
		goto y
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < s5 {
		goto cn
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = s6
	if s6 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cn:
	kR = 0
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[61])))
	et = Fn3068(m, az, R2, ak, an, kR)
	a = m.M
	if et == kR {
		fi = by
		fj = az
		fk = kR
		fl = an
		fm = ak
		goto y
	}
	R3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	s7 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[1])))
	R5 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[61])))
	R6 = m.Env.PyDict_SetItem(m, R4, R5, et)
	a = m.M
	if 0 <= R6 {
		goto hs
	}
	s8 = 0
	h = by
	g = az
	i = s8
	j = s8
	k = et
	l = an
	n = ak
	goto b
hm:
	if aG == aU {
		goto ht
	}
	OP = m.G1
	OQ = m.Env.PyDict_SetItemString(m, aV, OP+84701, aU)
	a = m.M
	if OQ < 0 {
		K8 = aU
		goto bH
	}
ht:
	qi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qi {
		goto co
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qj
	if qj != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
co:
	gG = 22
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		KY = gG
		KZ = a5
		K0 = aV
		K1 = aG
		goto bJ
	}
	qk = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[62])))
	OS = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[58])))
	OT = m.Env.PyDict_SetItem(m, bE, OR, OS)
	a = m.M
	if OT < 0 {
		be = gG
		bf = a5
		bg = bE
		bh = aV
		bi = aG
		goto l
	}
	ql = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[63])))
	OV = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[64])))
	OW = m.Env.PyDict_SetItem(m, bE, OU, OV)
	a = m.M
	if OW < 0 {
		be = gG
		bf = a5
		bg = bE
		bh = aV
		bi = aG
		goto l
	}
	gH = m.G1
	kH = 0
	OX = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[65])))
	OY = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[49])))
	OZ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[1])))
	O0 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[66])))
	cb = Fn3067(m, gH+723904, kH, OX, kH, OY, OZ, O0)
	a = m.M
	if cb == kH {
		be = gG
		bf = a5
		bg = bE
		bh = aV
		bi = aG
		goto l
	}
	O1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = bE
	gI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gI + 1
	if gI == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gI
	if gI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ad:
	O2 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	O3 = m.G11
	O4 = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[67])))
	if O2 != O3 {
		goto hu
	}
	O5 = m.Env.PyDict_SetItem(m, aV, qm, cb)
	a = m.M
	qn = O5
hv:
	qo = 0
	if qo <= qn {
		goto hw
	}
	h = gG
	g = a5
	i = 0
	j = cb
	k = qo
	l = aV
	n = aG
	goto b
hu:
	O6 = m.Env.PyObject_SetItem(m, aV, qm, cb)
	a = m.M
	qn = O6
	goto hv
hw:
	qp = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < qp {
		goto cp
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = qq
	if qq != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cp:
	kI = 0
	O7 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[48])))
	eo = Fn3068(m, a5, O8, aG, aV, kI)
	a = m.M
	if eo == kI {
		K8 = kI
		goto bH
	}
	O9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	qr = 0
	qs = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[1])))
	Pb = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[48])))
	Pc = m.Env.PyDict_SetItem(m, Pa, Pb, eo)
	a = m.M
	if !(qr <= Pc) {
		h = 21
		g = a5
		i = 0
		j = eo
		k = qr
		l = aV
		n = aG
		goto b
	}
	qt = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < qt {
		goto cq
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = qu
	if qu != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cq:
	qv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < qv {
		goto cr
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = qw
	if qw != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cr:
	qx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < qx {
		goto cs
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = qy
	if qy != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cs:
	qz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qz {
		goto ct
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = qA
	if qA != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ct:
	Pd = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[47])))
	fP = Fn3063(m, Pe)
	a = m.M
	if fP == 0 {
		e = 1
		f = 24
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fP
	aq = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aq == 0 {
		j6 = 24
		j7 = 0
		j8 = fP
		goto N
	}
	qB = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qB {
		goto cu
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = qC
	if qC != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cu:
	qD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qD {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = qD + 1
hx:
	fQ = 24
	af = Fn3064(m, aq)
	a = m.M
	if af == 0 {
		jq = 0
		h = fQ
		g = aq
		i = jq
		j = jq
		k = jq
		l = jq
		n = aq
		goto b
	}
	qE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qE {
		goto cv
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = qF
	if qF != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cv:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		dg = fQ
		dh = aq
		di = af
		goto t
	}
	kJ = 0
	Pf = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[68])))
	Ph = m.G10
	Pi = m.Env.PyDict_SetItem(m, ai, Pg, Ph)
	a = m.M
	if Pi < kJ {
		be = fQ
		bf = aq
		bg = kJ
		bh = af
		bi = ai
		goto l
	}
	aH = Fn3069(m, af, ai)
	a = m.M
	if aH == 0 {
		be = fQ
		bf = aq
		bg = kJ
		bh = af
		bi = ai
		goto l
	}
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[69])))
	Pj = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[49])))
	ar = Fn3066(m, aH, af, qH, qH, ai, Pj, 0)
	a = m.M
	if ar == 0 {
		qI = 0
		h = fQ
		g = aq
		i = qI
		j = aH
		k = qI
		l = af
		n = ai
		goto b
	}
	if af == aq {
		goto hy
	}
	Pk = m.G1
	Pl = m.Env.PyDict_SetItemString(m, ar, Pk+84701, aq)
	a = m.M
	if !(0 <= Pl) {
		h = fQ
		g = aq
		i = 0
		j = aH
		k = ar
		l = af
		n = ai
		goto b
	}
hy:
	qJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qJ {
		goto cw
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = qK
	if qK != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cw:
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		L = 24
		N = 0
		O = aH
		P = ar
		Q = af
		R = ai
		goto h
	}
	fR = 24
	qL = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[70])))
	Pn = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[71])))
	Po = m.Env.PyDict_SetItem(m, aI, Pm, Pn)
	a = m.M
	if !(0 <= Po) {
		h = fR
		g = aI
		i = 0
		j = aH
		k = ar
		l = af
		n = ai
		goto b
	}
	qM = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[72])))
	Pq = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[73])))
	Pr = m.Env.PyDict_SetItem(m, aI, Pp, Pq)
	a = m.M
	if !(0 <= Pr) {
		h = fR
		g = aI
		i = 0
		j = aH
		k = ar
		l = af
		n = ai
		goto b
	}
	qN = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[74])))
	Pt = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[73])))
	Pu = m.Env.PyDict_SetItem(m, aI, Ps, Pt)
	a = m.M
	if !(0 <= Pu) {
		h = fR
		g = aI
		i = 0
		j = aH
		k = ar
		l = af
		n = ai
		goto b
	}
	qO = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[75])))
	Pw = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[71])))
	Px = m.Env.PyDict_SetItem(m, aI, Pv, Pw)
	a = m.M
	if !(0 <= Px) {
		h = fR
		g = aI
		i = 0
		j = aH
		k = ar
		l = af
		n = ai
		goto b
	}
	qP = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[76])))
	Pz = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[71])))
	PA = m.Env.PyDict_SetItem(m, aI, Py, Pz)
	a = m.M
	if !(0 <= PA) {
		h = fR
		g = aI
		i = 0
		j = aH
		k = ar
		l = af
		n = ai
		goto b
	}
	PB = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	PC = m.G11
	PD = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[60])))
	if PB != PC {
		goto hz
	}
	PE = m.Env.PyDict_SetItem(m, ar, qQ, aI)
	a = m.M
	qR = PE
hA:
	if 0 <= qR {
		goto hB
	}
	h = fR
	g = aI
	i = 0
	j = aH
	k = ar
	l = af
	n = ai
	goto b
hz:
	PF = m.Env.PyObject_SetItem(m, ar, qQ, aI)
	a = m.M
	qR = PF
	goto hA
hB:
	qS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < qS {
		goto cx
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = qT
	if qT != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cx:
	PG = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PH
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qU
	ep = m.Env.PyObject_VectorcallDict(m, aH, b+48|4, int32(-2147483645), ai)
	a = m.M
	if ep == 0 {
		L = 24
		N = qU
		O = aH
		P = ar
		Q = af
		R = ai
		goto h
	}
	PI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ep)
	a = m.M
	qV = 0
	qW = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[1])))
	PK = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[69])))
	PL = m.Env.PyDict_SetItem(m, PJ, PK, ep)
	a = m.M
	if !(qV <= PL) {
		h = 24
		g = ep
		i = qV
		j = aH
		k = ar
		l = af
		n = ai
		goto b
	}
	qX = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < qX {
		goto cy
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = qY
	if qY != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cy:
	qZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qZ {
		goto cz
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = q0
	if q0 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cz:
	q1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < q1 {
		goto cA
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = q2
	if q2 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cA:
	q3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < q3 {
		goto cB
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = q4
	if q4 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cB:
	q5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < q5 {
		goto cC
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = q6
	if q6 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cC:
	PM = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[47])))
	fS = Fn3063(m, PN)
	a = m.M
	if fS == 0 {
		e = 1
		f = 31
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fS
	ax = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ax == 0 {
		S = 31
		T = fS
		goto g
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < q7 {
		goto cD
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = q8
	if q8 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cD:
	q9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < q9 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = q9 + 1
hC:
	jr = 31
	aJ = Fn3064(m, ax)
	a = m.M
	if aJ == 0 {
		KV = jr
		mX = ax
		goto b2
	}
	ra = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ra {
		goto cE
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = rb
	if rb != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cE:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		rc = 0
		u = jr
		v = rc
		w = aJ
		x = rc
		y = ax
		goto d
	}
	kK = 0
	PO = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[68])))
	PQ = m.G10
	PR = m.Env.PyDict_SetItem(m, aW, PP, PQ)
	a = m.M
	if PR < kK {
		u = jr
		v = kK
		w = aJ
		x = aW
		y = ax
		goto d
	}
	bv = Fn3069(m, aJ, aW)
	a = m.M
	if bv == 0 {
		u = jr
		v = kK
		w = aJ
		x = aW
		y = ax
		goto d
	}
	rd = 0
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[77])))
	PS = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[49])))
	a6 = Fn3066(m, bv, aJ, rf, rf, aW, PS, rd)
	a = m.M
	if a6 == 0 {
		L = 31
		N = rd
		O = aJ
		P = bv
		Q = aW
		R = ax
		goto h
	}
	if aJ == ax {
		goto hD
	}
	rg = 0
	PT = m.G1
	PU = m.Env.PyDict_SetItemString(m, a6, PT+84701, ax)
	a = m.M
	if !(rg <= PU) {
		h = 31
		g = a6
		i = rg
		j = aJ
		k = bv
		l = aW
		n = ax
		goto b
	}
hD:
	rh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < rh {
		goto cF
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ri
	if ri != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cF:
	js = 31
	bX = m.Env.PyDict_New(m)
	a = m.M
	if bX == 0 {
		iM = js
		iN = a6
		iO = aJ
		iP = bv
		iQ = aW
		goto E
	}
	rj = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[78])))
	PW = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[71])))
	PX = m.Env.PyDict_SetItem(m, bX, PV, PW)
	a = m.M
	if PX < 0 {
		goto M
	}
	rk = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[79])))
	PZ = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[73])))
	P0 = m.Env.PyDict_SetItem(m, bX, PY, PZ)
	a = m.M
	if P0 < 0 {
		goto M
	}
	rl = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[76])))
	P2 = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[71])))
	P3 = m.Env.PyDict_SetItem(m, bX, P1, P2)
	a = m.M
	if P3 < 0 {
		goto M
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	P5 = m.G11
	P6 = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[60])))
	if P4 != P5 {
		goto hE
	}
	P7 = m.Env.PyDict_SetItem(m, a6, rm, bX)
	a = m.M
	rn = P7
hF:
	if rn < 0 {
		goto M
	}
	ro = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ro {
		goto cG
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = rp
	if rp != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cG:
	P9 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Qa
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rq
	eq = m.Env.PyObject_VectorcallDict(m, bv, b+48|4, int32(-2147483645), aW)
	a = m.M
	if eq == rq {
		iM = js
		iN = a6
		iO = aJ
		iP = bv
		iQ = aW
		goto E
	}
	Qb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	rr = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[1])))
	Qd = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[77])))
	Qe = m.Env.PyDict_SetItem(m, Qc, Qd, eq)
	a = m.M
	if 0 <= Qe {
		goto hG
	}
	h = js
	g = a6
	i = 0
	j = aJ
	k = bv
	l = aW
	n = eq
	goto b
hE:
	P8 = m.Env.PyObject_SetItem(m, a6, rm, bX)
	a = m.M
	rn = P8
	goto hF
hG:
	rs = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < rs {
		goto cH
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = rt
	if rt != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cH:
	ru = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ru {
		goto cI
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = rv
	if rv != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cI:
	rw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rw {
		goto cJ
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rx
	if rx != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cJ:
	ry = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ry {
		goto cK
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rz
	if rz != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cK:
	rA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < rA {
		goto cL
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rB
	if rB != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cL:
	Qf = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[47])))
	fT = Fn3063(m, Qg)
	a = m.M
	if fT == 0 {
		e = 1
		f = 36
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fT
	ay = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ay == 0 {
		i3 = 36
		i4 = 0
		i5 = fT
		goto bv
	}
	rC = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < rC {
		goto cM
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = rD
	if rD != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
cM:
	rE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rE {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = rE + 1
hH:
	X = Fn3064(m, ay)
	a = m.M
	if X == 0 {
		KT = 36
		mW = ay
		goto b3
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rF {
		goto cN
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = rG
	if rG != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cN:
	kL = 36
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		mT = kL
		mU = X
		mV = ay
		goto Y
	}
	kM = 0
	Qh = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[68])))
	Qj = m.G10
	Qk = m.Env.PyDict_SetItem(m, Z, Qi, Qj)
	a = m.M
	if !(kM <= Qk) {
		L = kL
		N = kM
		O = Z
		P = X
		Q = ay
		R = 0
		goto h
	}
	aj = Fn3069(m, X, Z)
	a = m.M
	if aj == 0 {
		L = kL
		N = kM
		O = Z
		P = X
		Q = ay
		R = 0
		goto h
	}
	a2 = 36
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[80])))
	Ql = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[49])))
	rJ = 0
	ac = Fn3066(m, aj, X, rI, rI, Z, Ql, rJ)
	a = m.M
	if ac == rJ {
		iM = a2
		iN = aj
		iO = Z
		iP = X
		iQ = ay
		goto E
	}
	if X == ay {
		goto hI
	}
	Qm = m.G1
	Qn = m.Env.PyDict_SetItemString(m, ac, Qm+84701, ay)
	a = m.M
	if !(0 <= Qn) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = ay
		n = ac
		goto b
	}
hI:
	rK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rK {
		goto cO
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = rL
	if rL != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cO:
	aa = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if aa == 0 {
		mO = a2
		mP = aj
		mQ = Z
		mR = X
		mS = ac
		goto Z
	}
	rM = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[81])))
	Qp = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[71])))
	Qq = m.Env.PyDict_SetItem(m, aa, Qo, Qp)
	a = m.M
	if !(0 <= Qq) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = aa
		n = ac
		goto b
	}
	rN = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[82])))
	Qs = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[73])))
	Qt = m.Env.PyDict_SetItem(m, aa, Qr, Qs)
	a = m.M
	if !(0 <= Qt) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = aa
		n = ac
		goto b
	}
	rO = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[83])))
	Qv = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[71])))
	Qw = m.Env.PyDict_SetItem(m, aa, Qu, Qv)
	a = m.M
	if !(0 <= Qw) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = aa
		n = ac
		goto b
	}
	rP = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[84])))
	Qy = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[71])))
	Qz = m.Env.PyDict_SetItem(m, aa, Qx, Qy)
	a = m.M
	if !(0 <= Qz) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = aa
		n = ac
		goto b
	}
	rQ = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[85])))
	QB = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[73])))
	QC = m.Env.PyDict_SetItem(m, aa, QA, QB)
	a = m.M
	if !(0 <= QC) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = aa
		n = ac
		goto b
	}
	rR = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[86])))
	QE = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[73])))
	QF = m.Env.PyDict_SetItem(m, aa, QD, QE)
	a = m.M
	if !(0 <= QF) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = aa
		n = ac
		goto b
	}
	rS = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[87])))
	QH = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[71])))
	QI = m.Env.PyDict_SetItem(m, aa, QG, QH)
	a = m.M
	if !(0 <= QI) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = aa
		n = ac
		goto b
	}
	rT = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[88])))
	QK = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[71])))
	QL = m.Env.PyDict_SetItem(m, aa, QJ, QK)
	a = m.M
	if !(0 <= QL) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = aa
		n = ac
		goto b
	}
	rU = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[76])))
	QN = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[71])))
	QO = m.Env.PyDict_SetItem(m, aa, QM, QN)
	a = m.M
	if !(0 <= QO) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = aa
		n = ac
		goto b
	}
	QP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	QQ = m.G11
	QR = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[60])))
	if QP != QQ {
		goto hJ
	}
	QS = m.Env.PyDict_SetItem(m, ac, rV, aa)
	a = m.M
	rW = QS
hK:
	if 0 <= rW {
		goto hL
	}
	h = a2
	g = aj
	i = 0
	j = Z
	k = X
	l = aa
	n = ac
	goto b
hJ:
	QT = m.Env.PyObject_SetItem(m, ac, rV, aa)
	a = m.M
	rW = QT
	goto hK
hL:
	rX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rX {
		goto cP
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = rY
	if rY != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cP:
	QU = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[80])))
	er = Fn3068(m, aj, QV, X, ac, Z)
	a = m.M
	if er == 0 {
		mO = a2
		mP = aj
		mQ = Z
		mR = X
		mS = ac
		goto Z
	}
	QW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	rZ = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[1])))
	QY = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[80])))
	QZ = m.Env.PyDict_SetItem(m, QX, QY, er)
	a = m.M
	if !(0 <= QZ) {
		h = a2
		g = aj
		i = 0
		j = Z
		k = X
		l = er
		n = ac
		goto b
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < r0 {
		goto cQ
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = r1
	if r1 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cQ:
	r2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < r2 {
		goto cR
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = r3
	if r3 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cR:
	r4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < r4 {
		goto cS
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = r5
	if r5 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cS:
	r6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r6 {
		goto cT
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = r7
	if r7 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cT:
	r8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < r8 {
		goto cU
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = r9
	if r9 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cU:
	Q0 = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[47])))
	fU = Fn3063(m, Q1)
	a = m.M
	if fU == 0 {
		e = 1
		f = 47
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fU
	sa = 47
	kN = 0
	as = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if as == kN {
		mT = sa
		mU = fU
		mV = kN
		goto Y
	}
	sb = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < sb {
		goto cV
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = sc
	if sc != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
cV:
	sd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < sd {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = sd + 1
hM:
	aK = Fn3064(m, as)
	a = m.M
	if aK == 0 {
		se = 0
		L = sa
		N = se
		O = as
		P = as
		Q = kN
		R = se
		goto h
	}
	sf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < sf {
		goto cW
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = sg
	if sg != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cW:
	cc = 47
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		Le = cc
		Lf = aK
		Lg = 0
		Lh = as
		goto he
	}
	kO = 0
	Q2 = m.G1
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[68])))
	Q4 = m.G10
	Q5 = m.Env.PyDict_SetItem(m, aX, Q3, Q4)
	a = m.M
	if Q5 < kO {
		iM = cc
		iN = aK
		iO = as
		iP = aX
		iQ = kO
		goto E
	}
	bw = Fn3069(m, aK, aX)
	a = m.M
	if bw == 0 {
		iM = cc
		iN = aK
		iO = as
		iP = aX
		iQ = kO
		goto E
	}
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[89])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[49])))
	sj = 0
	a7 = Fn3066(m, bw, aK, si, si, aX, Q6, sj)
	a = m.M
	if a7 == sj {
		mO = cc
		mP = aK
		mQ = as
		mR = aX
		mS = bw
		goto Z
	}
	if aK == as {
		goto hN
	}
	Q7 = m.G1
	Q8 = m.Env.PyDict_SetItemString(m, a7, Q7+84701, as)
	a = m.M
	if !(0 <= Q8) {
		h = cc
		g = aK
		i = 0
		j = as
		k = aX
		l = a7
		n = bw
		goto b
	}
hN:
	sk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < sk {
		goto cX
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = sl
	if sl != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cX:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		be = cc
		bf = aK
		bg = aX
		bh = a7
		bi = bw
		goto l
	}
	sm = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[90])))
	Ra = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[91])))
	Rb = m.Env.PyDict_SetItem(m, bx, Q9, Ra)
	a = m.M
	if Rb < 0 {
		goto C
	}
	sn = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[92])))
	Rd = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[51])))
	Re = m.Env.PyDict_SetItem(m, bx, Rc, Rd)
	a = m.M
	if Re < 0 {
		goto C
	}
	so = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[93])))
	Rg = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[51])))
	Rh = m.Env.PyDict_SetItem(m, bx, Rf, Rg)
	a = m.M
	if Rh < 0 {
		goto C
	}
	sp = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[94])))
	Rj = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[51])))
	Rk = m.Env.PyDict_SetItem(m, bx, Ri, Rj)
	a = m.M
	if Rk < 0 {
		goto C
	}
	sq = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[95])))
	Rm = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[58])))
	Rn = m.Env.PyDict_SetItem(m, bx, Rl, Rm)
	a = m.M
	if Rn < 0 {
		goto C
	}
	Ro = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Rp = m.G11
	Rq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[60])))
	if Ro != Rp {
		goto hO
	}
	Rr = m.Env.PyDict_SetItem(m, a7, sr, bx)
	a = m.M
	ss = Rr
hP:
	if ss < 0 {
		goto C
	}
	st = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < st {
		goto cY
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = su
	if su != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cY:
	Rt = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ru
	sv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sv
	es = m.Env.PyObject_VectorcallDict(m, bw, b+48|4, int32(-2147483645), aX)
	a = m.M
	if es == sv {
		be = cc
		bf = aK
		bg = aX
		bh = a7
		bi = bw
		goto l
	}
	Rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
	a = m.M
	sw = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[1])))
	Rx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[89])))
	Ry = m.Env.PyDict_SetItem(m, Rw, Rx, es)
	a = m.M
	if 0 <= Ry {
		goto hQ
	}
	h = cc
	g = aK
	i = 0
	j = es
	k = aX
	l = a7
	n = bw
	goto b
hO:
	Rs = m.Env.PyObject_SetItem(m, a7, sr, bx)
	a = m.M
	ss = Rs
	goto hP
hQ:
	sx = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < sx {
		goto cZ
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = sy
	if sy != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
cZ:
	sz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < sz {
		goto c0
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = sA
	if sA != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
c0:
	sB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < sB {
		goto c1
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = sC
	if sC != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c1:
	sD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < sD {
		goto c2
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = sE
	if sE != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
c2:
	sF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < sF {
		goto c3
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = sG
	if sG != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
c3:
	Rz = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[89])))
	fV = Fn3063(m, RA)
	a = m.M
	if fV == 0 {
		e = 1
		f = 54
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fV
	kP = 0
	sH = 54
	aY = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aY == kP {
		dg = sH
		dh = fV
		di = kP
		goto t
	}
	sI = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < sI {
		goto c4
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = sJ
	if sJ != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
c4:
	sK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sK {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = sK + 1
hR:
	ak = Fn3064(m, aY)
	a = m.M
	if ak == 0 {
		Lb = sH
		mY = aY
		Lc = kP
		goto bG
	}
	sL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < sL {
		goto c5
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = sM
	if sM != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
c5:
	sN = 0
	az = Fn3065(m, sN, ak)
	a = m.M
	if az == 0 {
		H = 54
		I = aY
		J = sN
		K = ak
		goto f
	}
	by = 54
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[61])))
	sQ = 0
	RB = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[49])))
	an = Fn3066(m, az, ak, sP, sP, sQ, RB, sQ)
	a = m.M
	if an != 0 {
		goto ho
	}
	sR = by
	sS = az
	sT = aY
	sU = ak
	goto hn
hq:
	R0 = m.Env.PyObject_SetItem(m, an, s3, at)
	a = m.M
	s4 = R0
	goto hr
hs:
	s9 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < s9 {
		goto c6
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ta
	if ta != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
c6:
	tb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < tb {
		goto c7
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = tc
	if tc != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
c7:
	td = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < td {
		goto c8
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = te
	if te != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c8:
	tf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < tf {
		goto c9
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = tg
	if tg != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
c9:
	R7 = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[44])))
	fW = Fn3063(m, R8)
	a = m.M
	if fW == 0 {
		e = 1
		f = 62
		goto a
	}
	R9 = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[96])))
	fX = Fn3070(m, fW, Sa)
	a = m.M
	if fX == 0 {
		j6 = 62
		j7 = 0
		j8 = fW
		goto N
	}
	th = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < th {
		goto da
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ti
	if ti != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
da:
	tj = 0
	tk = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[1])))
	Sc = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[97])))
	Sd = m.Env.PyDict_SetItem(m, Sb, Sc, fX)
	a = m.M
	if !(tj <= Sd) {
		bB = 62
		bC = fX
		bD = tj
		goto p
	}
	tl = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < tl {
		goto L
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = tm
	if tm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	goto L
hk:
	to = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[1])))
	Sh = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[98])))
	Si = m.Env.PyDict_SetItem(m, Sg, Sh, fY)
	a = m.M
	if !(0 <= Si) {
		bB = 81
		bC = fY
		bD = tn
		goto p
	}
	tp = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < tp {
		goto db
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = tq
	if tq != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
db:
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		e = 1
		f = 84
		goto a
	}
	tr = 0
	ts = 84
	tt = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[63])))
	Sk = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[99])))
	Sl = m.Env.PyDict_SetItem(m, cd, Sj, Sk)
	a = m.M
	if Sl < tr {
		KN = ts
		KO = cd
		KP = tr
		goto b4
	}
	kS = 0
	gJ = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[100])))
	Sn = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[49])))
	So = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[1])))
	Sp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[101])))
	dk = Fn3067(m, gJ+723920, kS, Sm, kS, Sn, So, Sp)
	a = m.M
	if dk == 0 {
		tu = 0
		aO = ts
		aP = cd
		aQ = tu
		aR = tu
		aS = kS
		goto j
	}
	Sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+76)) = cd
	gK = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gK + 1
	if gK == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gK
	if gK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ae:
	tv = 0
	tw = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[1])))
	Ss = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[100])))
	St = m.Env.PyDict_SetItem(m, Sr, Ss, dk)
	a = m.M
	if !(tv <= St) {
		j6 = 84
		j7 = tv
		j8 = dk
		goto N
	}
	tx = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < tx {
		goto dc
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ty
	if ty != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
dc:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		e = 1
		f = 88
		goto a
	}
	tz = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[102])))
	Sv = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[64])))
	Sw = m.Env.PyDict_SetItem(m, bF, Su, Sv)
	a = m.M
	if Sw < 0 {
		goto F
	}
	tA = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[103])))
	Sy = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[58])))
	Sz = m.Env.PyDict_SetItem(m, bF, Sx, Sy)
	a = m.M
	if Sz < 0 {
		goto F
	}
	tB = m.G1
	SA = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[104])))
	SB = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[58])))
	SC = m.Env.PyDict_SetItem(m, bF, SA, SB)
	a = m.M
	if SC < 0 {
		goto F
	}
	tC = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[63])))
	SE = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[99])))
	SF = m.Env.PyDict_SetItem(m, bF, SD, SE)
	a = m.M
	if SF < 0 {
		goto F
	}
	gL = m.G1
	kT = 0
	SG = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[105])))
	SH = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[49])))
	SI = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[1])))
	SJ = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[106])))
	dl = Fn3067(m, gL+723936, kT, SG, kT, SH, SI, SJ)
	a = m.M
	if dl == kT {
		goto F
	}
	SK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+76)) = bF
	gM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gM + 1
	if gM == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gM
	if gM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
af:
	jt = 0
	tD = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[1])))
	SM = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[105])))
	SN = m.Env.PyDict_SetItem(m, SL, SM, dl)
	a = m.M
	if !(jt <= SN) {
		bB = 88
		bC = dl
		bD = jt
		goto p
	}
	tE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < tE {
		goto dd
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = tF
	if tF != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
dd:
	SO = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[19])))
	fZ = Fn3063(m, SP)
	a = m.M
	if fZ == 0 {
		e = 1
		f = 93
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fZ
	tG = 93
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aL == 0 {
		tH = 0
		aO = tG
		aP = fZ
		aQ = jt
		aR = tH
		aS = tH
		goto j
	}
	tI = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < tI {
		goto de
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = tJ
	if tJ != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
de:
	tK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < tK {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = tK + 1
hS:
	aM = Fn3064(m, aL)
	a = m.M
	if aM == 0 {
		kU = 0
		h = tG
		g = aL
		i = jt
		j = kU
		k = kU
		l = kU
		n = aL
		goto b
	}
	tL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < tL {
		goto df
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = tM
	if tM != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
df:
	tN = 0
	a8 = Fn3065(m, tN, aM)
	a = m.M
	if a8 == 0 {
		u = 93
		v = tN
		w = 0
		x = aM
		y = aL
		goto d
	}
	ju = 93
	kV = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[107])))
	SQ = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[49])))
	SR = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[108])))
	ag = Fn3066(m, a8, aM, tO, tO, 0, SQ, SR)
	a = m.M
	if ag != 0 {
		goto hT
	}
	BX = ju
	BY = a8
	BZ = 0
	B0 = aM
	B1 = aL
hU:
	B2 = 0
	h = BX
	g = BY
	i = BZ
	j = B2
	k = B2
	l = B0
	n = B1
	goto b
dg:
	q = lz
	r = 0
	s = dP
	t = d
	goto c
dh:
	KA = 0
	u = 384
	v = KA
	w = KA
	x = d
	y = dQ
	goto d
di:
	q = lH
	r = 0
	s = dR
	t = c
	goto c
dj:
	q = lL
	r = 0
	s = dS
	t = c
	goto c
dk:
	Kz = 0
	u = 505
	v = Kz
	w = Kz
	x = c
	y = dT
	goto d
dl:
	q = Dl
	r = 0
	s = dU
	t = c
	goto c
ag:
	Ky = 0
	u = 598
	v = Ky
	w = Ky
	x = c
	y = cz
	goto d
ah:
	q = Dz
	r = 0
	s = cB
	t = c
	goto c
dm:
	Kx = 0
	u = 634
	v = Kx
	w = Kx
	x = c
	y = dV
	goto d
dn:
	q = DN
	r = 0
	s = dW
	t = c
	goto c
do:
	Kw = 0
	u = 645
	v = Kw
	w = Kw
	x = c
	y = dX
	goto d
z:
	Kv = 0
	q = fg
	r = Kv
	s = Kv
	t = fh
	goto c
dp:
	q = D0
	r = 0
	s = dY
	t = c
	goto c
dq:
	Ku = 0
	u = 677
	v = Ku
	w = Ku
	x = z
	y = dZ
	goto d
D:
	q = Em
	r = 0
	s = bz
	t = z
	goto c
P:
	Kt = 0
	u = 707
	v = Kt
	w = Kt
	x = z
	y = b1
	goto d
dr:
	q = EG
	r = 0
	s = d0
	t = z
	goto c
ds:
	Ks = 0
	u = 725
	v = Ks
	w = Ks
	x = z
	y = d1
	goto d
dt:
	q = ET
	r = 0
	s = d2
	t = z
	goto c
du:
	h = Kp
	g = V
	i = Kq
	j = al
	k = 0
	l = aA
	n = Kr
	goto b
Q:
	h = j3
	g = V
	i = 0
	j = al
	k = j4
	l = aA
	n = a3
	goto b
dv:
	h = l8
	g = V
	i = Ko
	j = al
	k = cM
	l = aA
	n = a3
	goto b
ai:
	Ko = 0
	goto dv
aj:
	Ko = ba
	goto dv
ak:
	Kp = mH
	Kq = 0
	Kr = a3
	goto du
al:
	h = ma
	g = V
	i = cN
	j = al
	k = mG
	l = aA
	n = a3
	goto b
dw:
	h = mc
	g = V
	i = d3
	j = al
	k = Kn
	l = aA
	n = a3
	goto b
A:
	h = fd
	g = am
	i = fe
	j = aB
	k = F
	l = ff
	n = 0
	goto b
am:
	fd = 800
	fe = 0
	ff = mF
	goto A
dx:
	h = 800
	g = am
	i = 0
	j = aB
	k = F
	l = ah
	n = d5
	goto b
H:
	Km = 0
	h = iH
	g = am
	i = Km
	j = aB
	k = F
	l = ah
	n = Km
	goto b
I:
	h = jR
	g = am
	i = 0
	j = aB
	k = F
	l = ah
	n = bm
	goto b
dy:
	h = 828
	g = am
	i = a4
	j = aB
	k = F
	l = ah
	n = bm
	goto b
an:
	fd = mf
	fe = cS
	ff = ah
	goto A
R:
	h = mh
	g = am
	i = 0
	j = aB
	k = F
	l = ah
	n = b2
	goto b
dz:
	fd = mj
	fe = d6
	ff = ah
	goto A
dA:
	h = ml
	g = am
	i = 0
	j = aB
	k = F
	l = ah
	n = d7
	goto b
m:
	h = bc
	g = ad
	i = A
	j = ao
	k = Y
	l = bd
	n = 0
	goto b
dB:
	h = 1078
	g = ad
	i = A
	j = ao
	k = Y
	l = ae
	n = av
	goto b
S:
	Kl = 0
	h = j2
	g = ad
	i = A
	j = ao
	k = Y
	l = Kl
	n = Kl
	goto b
ao:
	h = mr
	g = ad
	i = A
	j = ao
	k = Y
	l = mE
	n = cX
	goto b
dC:
	h = mt
	g = ad
	i = A
	j = ao
	k = Y
	l = Kk
	n = d9
	goto b
dD:
	dc = 1837
	dd = G
	de = 0
	df = o
	goto u
dE:
	dc = 1838
	dd = G
	de = 0
	df = o
	goto u
s:
	Kj = 0
	H = b5
	I = b6
	J = Kj
	K = Kj
	goto f
hV:
	B3 = m.Env.PyDict_New(m)
	a = m.M
	if B3 != 0 {
		goto hW
	}
	K2 = 423
	K3 = au
	K4 = lE
	K5 = c
	K6 = a9
	goto bI
hT:
	if aM == aL {
		goto hX
	}
	SS = m.G1
	ST = m.Env.PyDict_SetItemString(m, ag, SS+84701, aL)
	a = m.M
	if ST < 0 {
		fi = ju
		fj = a8
		fk = ag
		fl = aM
		fm = aL
		goto y
	}
hX:
	tP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < tP {
		goto dF
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = tQ
	if tQ != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
dF:
	SU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	SV = m.G11
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[109])))
	tT = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[110])))
	if SU != SV {
		goto hY
	}
	SW = m.Env.PyDict_SetItem(m, ag, tT, tS)
	a = m.M
	tU = SW
hZ:
	tV = 0
	if tV <= tU {
		goto h0
	}
	eg = 100
	eh = a8
	ei = tV
	ej = ag
	ek = aM
	goto w
hY:
	SX = m.Env.PyObject_SetItem(m, ag, tT, tS)
	a = m.M
	tU = SX
	goto hZ
h0:
	SY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	SZ = m.G11
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[111])))
	tY = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[112])))
	if SY != SZ {
		goto h1
	}
	S0 = m.Env.PyDict_SetItem(m, ag, tY, tX)
	a = m.M
	tZ = S0
h2:
	t0 = 0
	if t0 <= tZ {
		goto h3
	}
	eg = 101
	eh = a8
	ei = t0
	ej = ag
	ek = aM
	goto w
h1:
	S1 = m.Env.PyObject_SetItem(m, ag, tY, tX)
	a = m.M
	tZ = S1
	goto h2
h3:
	S2 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	S3 = m.G11
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[113])))
	t3 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[114])))
	if S2 != S3 {
		goto h4
	}
	S4 = m.Env.PyDict_SetItem(m, ag, t3, t2)
	a = m.M
	t4 = S4
h5:
	t5 = 0
	if t5 <= t4 {
		goto h6
	}
	eg = 102
	eh = a8
	ei = t5
	ej = ag
	ek = aM
	goto w
h4:
	S5 = m.Env.PyObject_SetItem(m, ag, t3, t2)
	a = m.M
	t4 = S5
	goto h5
h6:
	S6 = m.G1
	S7 = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[107])))
	t6 = 0
	dm = Fn3068(m, a8, S7, aM, ag, t6)
	a = m.M
	if dm == t6 {
		B = ju
		C = a8
		D = ag
		E = aM
		goto e
	}
	S8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	S9 = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[20])))
	gN = Fn3063(m, Ta)
	a = m.M
	if gN == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dm
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t7
	f0 = Fn3071(m, gN, b+52, -2147483647, t7)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < t8 {
		goto dG
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = t9
	if t9 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
dG:
	if f0 == 0 {
		goto b5
	}
	ua = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[1])))
	Tc = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[107])))
	Td = m.Env.PyDict_SetItem(m, Tb, Tc, f0)
	a = m.M
	if !(0 <= Td) {
		h = ju
		g = a8
		i = 0
		j = f0
		k = ag
		l = aM
		n = dm
		goto b
	}
	ub = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < ub {
		goto dH
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = uc
	if uc != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
dH:
	ud = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ud {
		goto dI
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ue
	if ue != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
dI:
	uf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < uf {
		goto dJ
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ug
	if ug != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
dJ:
	uh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < uh {
		goto dK
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ui
	if ui != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dK:
	uj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < uj {
		goto dL
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = uk
	if uk != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
dL:
	Te = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[19])))
	f1 = Fn3063(m, Tf)
	a = m.M
	if f1 == 0 {
		e = 1
		f = 106
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	aN = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aN == 0 {
		S = 106
		T = f1
		goto g
	}
	ul = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ul {
		goto dM
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = um
	if um != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
dM:
	un = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < un {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = un + 1
h7:
	jv = 106
	U = Fn3064(m, aN)
	a = m.M
	if U == 0 {
		uo = 0
		aO = jv
		aP = aN
		aQ = uo
		aR = uo
		aS = aN
		goto j
	}
	up = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < up {
		goto dN
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = uq
	if uq != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
dN:
	W = Fn3065(m, 0, U)
	a = m.M
	if W == 0 {
		dc = jv
		dd = aN
		de = 0
		df = U
		goto u
	}
	kW = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[115])))
	us = 0
	Tg = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[49])))
	Th = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[116])))
	p = Fn3066(m, W, U, ur, ur, us, Tg, Th)
	a = m.M
	if p == us {
		B = jv
		C = aN
		D = U
		E = W
		goto e
	}
	if U == aN {
		goto h8
	}
	Ti = m.G1
	Tj = m.Env.PyDict_SetItemString(m, p, Ti+84701, aN)
	a = m.M
	if Tj < 0 {
		fi = jv
		fj = aN
		fk = U
		fl = W
		fm = p
		goto y
	}
h8:
	ut = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ut {
		goto dO
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = uu
	if uu != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
dO:
	Tk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Tl = m.G11
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[109])))
	ux = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[117])))
	if Tk != Tl {
		goto h9
	}
	Tm = m.Env.PyDict_SetItem(m, p, ux, uw)
	a = m.M
	uy = Tm
ia:
	uz = 0
	if uz <= uy {
		goto ib
	}
	L = 113
	N = 0
	O = uz
	P = U
	Q = W
	R = p
	goto h
h9:
	Tn = m.Env.PyObject_SetItem(m, p, ux, uw)
	a = m.M
	uy = Tn
	goto ia
ib:
	To = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Tp = m.G11
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[111])))
	uC = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[118])))
	if To != Tp {
		goto ic
	}
	Tq = m.Env.PyDict_SetItem(m, p, uC, uB)
	a = m.M
	uD = Tq
id:
	uE = 0
	if uE <= uD {
		goto ie
	}
	L = 114
	N = 0
	O = uE
	P = U
	Q = W
	R = p
	goto h
ic:
	Tr = m.Env.PyObject_SetItem(m, p, uC, uB)
	a = m.M
	uD = Tr
	goto id
ie:
	Ts = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Tt = m.G11
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[113])))
	uH = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[119])))
	if Ts != Tt {
		goto ig
	}
	Tu = m.Env.PyDict_SetItem(m, p, uH, uG)
	a = m.M
	uI = Tu
ih:
	uJ = 0
	if uJ <= uI {
		goto ii
	}
	L = 115
	N = 0
	O = uJ
	P = U
	Q = W
	R = p
	goto h
ig:
	Tv = m.Env.PyObject_SetItem(m, p, uH, uG)
	a = m.M
	uI = Tv
	goto ih
ii:
	Tw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Tx = m.G11
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[120])))
	uM = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[121])))
	if Tw != Tx {
		goto ij
	}
	Ty = m.Env.PyDict_SetItem(m, p, uM, uL)
	a = m.M
	uN = Ty
ik:
	uO = 0
	if uO <= uN {
		goto il
	}
	L = 116
	N = 0
	O = uO
	P = U
	Q = W
	R = p
	goto h
ij:
	Tz = m.Env.PyObject_SetItem(m, p, uM, uL)
	a = m.M
	uN = Tz
	goto ik
il:
	TA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	TB = m.G11
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[122])))
	uR = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[123])))
	if TA != TB {
		goto im
	}
	TC = m.Env.PyDict_SetItem(m, p, uR, uQ)
	a = m.M
	uS = TC
in:
	uT = 0
	if uT <= uS {
		goto io
	}
	L = 117
	N = 0
	O = uT
	P = U
	Q = W
	R = p
	goto h
im:
	TD = m.Env.PyObject_SetItem(m, p, uR, uQ)
	a = m.M
	uS = TD
	goto in
io:
	TE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	TF = m.G11
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[124])))
	uW = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[125])))
	if TE != TF {
		goto ip
	}
	TG = m.Env.PyDict_SetItem(m, p, uW, uV)
	a = m.M
	uX = TG
iq:
	uY = 0
	if uY <= uX {
		goto ir
	}
	L = 118
	N = 0
	O = uY
	P = U
	Q = W
	R = p
	goto h
ip:
	TH = m.Env.PyObject_SetItem(m, p, uW, uV)
	a = m.M
	uX = TH
	goto iq
ir:
	TI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	TJ = m.G11
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[126])))
	u1 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[127])))
	if TI != TJ {
		goto is
	}
	TK = m.Env.PyDict_SetItem(m, p, u1, u0)
	a = m.M
	u2 = TK
it:
	u3 = 0
	if u3 <= u2 {
		goto iu
	}
	L = 119
	N = 0
	O = u3
	P = U
	Q = W
	R = p
	goto h
is:
	TL = m.Env.PyObject_SetItem(m, p, u1, u0)
	a = m.M
	u2 = TL
	goto it
iu:
	TM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	TN = m.G11
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[128])))
	u6 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[129])))
	if TM != TN {
		goto iv
	}
	TO = m.Env.PyDict_SetItem(m, p, u6, u5)
	a = m.M
	u7 = TO
iw:
	u8 = 0
	if u8 <= u7 {
		goto ix
	}
	L = 120
	N = 0
	O = u8
	P = U
	Q = W
	R = p
	goto h
iv:
	TP = m.Env.PyObject_SetItem(m, p, u6, u5)
	a = m.M
	u7 = TP
	goto iw
ix:
	TQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	TR = m.G11
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[130])))
	vb = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[131])))
	if TQ != TR {
		goto iy
	}
	TS = m.Env.PyDict_SetItem(m, p, vb, va)
	a = m.M
	vc = TS
iz:
	vd = 0
	if vd <= vc {
		goto iA
	}
	L = 121
	N = 0
	O = vd
	P = U
	Q = W
	R = p
	goto h
iy:
	TT = m.Env.PyObject_SetItem(m, p, vb, va)
	a = m.M
	vc = TT
	goto iz
iA:
	TU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	TV = m.G11
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[132])))
	vg = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[133])))
	if TU != TV {
		goto iB
	}
	TW = m.Env.PyDict_SetItem(m, p, vg, vf)
	a = m.M
	vh = TW
iC:
	vi = 0
	if vi <= vh {
		goto iD
	}
	L = 122
	N = 0
	O = vi
	P = U
	Q = W
	R = p
	goto h
iB:
	TX = m.Env.PyObject_SetItem(m, p, vg, vf)
	a = m.M
	vh = TX
	goto iC
iD:
	TY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	TZ = m.G11
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[134])))
	vl = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[135])))
	if TY != TZ {
		goto iE
	}
	T1 = m.Env.PyDict_SetItem(m, p, vl, vk)
	a = m.M
	vm = T1
iF:
	vn = 0
	if vn <= vm {
		goto iG
	}
	L = 123
	N = 0
	O = vn
	P = U
	Q = W
	R = p
	goto h
iE:
	T2 = m.Env.PyObject_SetItem(m, p, vl, vk)
	a = m.M
	vm = T2
	goto iF
iG:
	T3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	T4 = m.G11
	vo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[136])))
	vq = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[137])))
	if T3 != T4 {
		goto iH
	}
	T5 = m.Env.PyDict_SetItem(m, p, vq, vp)
	a = m.M
	vr = T5
iI:
	vs = 0
	if vs <= vr {
		goto iJ
	}
	L = 124
	N = 0
	O = vs
	P = U
	Q = W
	R = p
	goto h
iH:
	T6 = m.Env.PyObject_SetItem(m, p, vq, vp)
	a = m.M
	vr = T6
	goto iI
iJ:
	T7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	T8 = m.G11
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[138])))
	vv = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[139])))
	if T7 != T8 {
		goto iK
	}
	T9 = m.Env.PyDict_SetItem(m, p, vv, vu)
	a = m.M
	vw = T9
iL:
	vx = 0
	if vx <= vw {
		goto iM
	}
	L = 125
	N = 0
	O = vx
	P = U
	Q = W
	R = p
	goto h
iK:
	Ua = m.Env.PyObject_SetItem(m, p, vv, vu)
	a = m.M
	vw = Ua
	goto iL
iM:
	Ub = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Uc = m.G11
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[140])))
	vA = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[141])))
	if Ub != Uc {
		goto iN
	}
	Ud = m.Env.PyDict_SetItem(m, p, vA, vz)
	a = m.M
	vB = Ud
iO:
	vC = 0
	if vC <= vB {
		goto iP
	}
	L = 126
	N = 0
	O = vC
	P = U
	Q = W
	R = p
	goto h
iN:
	Ue = m.Env.PyObject_SetItem(m, p, vA, vz)
	a = m.M
	vB = Ue
	goto iO
iP:
	Uf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Ug = m.G11
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[142])))
	vF = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[143])))
	if Uf != Ug {
		goto iQ
	}
	Uh = m.Env.PyDict_SetItem(m, p, vF, vE)
	a = m.M
	vG = Uh
iR:
	vH = 0
	if vH <= vG {
		goto iS
	}
	L = 127
	N = 0
	O = vH
	P = U
	Q = W
	R = p
	goto h
iQ:
	Ui = m.Env.PyObject_SetItem(m, p, vF, vE)
	a = m.M
	vG = Ui
	goto iR
iS:
	vI = 0
	Uj = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[115])))
	ce = Fn3068(m, W, Uk, U, p, vI)
	a = m.M
	if ce == 0 {
		L = 106
		N = 0
		O = vI
		P = U
		Q = W
		R = p
		goto h
	}
	Ul = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	vJ = 105
	Um = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[20])))
	gO = Fn3063(m, Un)
	a = m.M
	if gO == 0 {
		be = vJ
		bf = ce
		bg = U
		bh = W
		bi = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	vK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vK
	f2 = Fn3071(m, gO, b+52, -2147483647, vK)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < vL {
		goto dP
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = vM
	if vM != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
dP:
	if f2 == 0 {
		fi = vJ
		fj = ce
		fk = U
		fl = W
		fm = p
		goto y
	}
	vN = 0
	vO = m.G1
	Uo = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[1])))
	Up = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[115])))
	Uq = m.Env.PyDict_SetItem(m, Uo, Up, f2)
	a = m.M
	if !(vN <= Uq) {
		h = 106
		g = ce
		i = vN
		j = f2
		k = U
		l = W
		n = p
		goto b
	}
	vP = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < vP {
		goto dQ
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = vQ
	if vQ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
dQ:
	vR = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < vR {
		goto dR
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = vS
	if vS != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
dR:
	vT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < vT {
		goto dS
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = vU
	if vU != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
dS:
	vV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < vV {
		goto dT
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = vW
	if vW != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dT:
	vX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < vX {
		goto dU
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = vY
	if vY != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
dU:
	Ur = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[27])))
	bY = Fn3063(m, Us)
	a = m.M
	if bY == 0 {
		e = 1
		f = 130
		goto a
	}
	Ut = m.G9
	if bY == Ut {
		goto dV
	}
	Uu = m.G10
	if bY == Uu {
		goto dV
	}
	Uv = m.G5
	if bY != Uv {
		goto iT
	}
dV:
	Uw = m.G9
	v1 = base.B2i32(bY == Uw)
iU:
	v2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < v2 {
		goto dW
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = v3
	if v3 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dW:
	if v1 == 0 {
		goto T
	}
	Ux = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[107])))
	dn = Fn3063(m, Uy)
	a = m.M
	if dn != 0 {
		goto iV
	}
	e = 1
	f = 131
	goto a
iT:
	vZ = 0
	v0 = m.Env.PyObject_IsTrue(m, bY)
	a = m.M
	if vZ <= v0 {
		v1 = v0
		goto iU
	}
	kX = 0
	m0 = 130
	m1 = vZ
	m2 = kX
	m3 = bY
	m4 = kX
	m5 = kX
	goto hf
T:
	lf = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[1])))
	Xa = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[144])))
	Xb = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[111])))
	Xc = m.Env.PyDict_SetItem(m, W9, Xa, Xb)
	a = m.M
	if 0 <= Xc {
		goto iW
	}
	e = 1
	f = 152
	goto a
iV:
	Uz = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[110])))
	UA = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	v5 = *(*int32)(unsafe.Add(a, uint32(UA)+72))
	if v5 == 0 {
		goto iX
	}
	UB = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, dn, v4)
	a = m.M
	eu = UB
iY:
	if eu != 0 {
		goto iZ
	}
	b5 = 131
	b6 = dn
	goto s
iX:
	UC = m.Env.PyObject_GetAttr(m, dn, v4)
	a = m.M
	eu = UC
	goto iY
iZ:
	v6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < v6 {
		goto dX
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = v7
	if v7 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
dX:
	kY = 0
	v8 = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[1])))
	UE = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[110])))
	UF = m.Env.PyDict_SetItem(m, UD, UE, eu)
	a = m.M
	if !(kY <= UF) {
		q = 131
		r = 0
		s = kY
		t = eu
		goto c
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < v9 {
		goto dY
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = wa
	if wa != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dY:
	UG = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[107])))
	do = Fn3063(m, UH)
	a = m.M
	if do == 0 {
		e = 1
		f = 132
		goto a
	}
	UI = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[112])))
	UJ = *(*int32)(unsafe.Add(a, uint32(do)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(UJ)+72))
	if wc == 0 {
		goto i0
	}
	UK = m.T0[wc].(func(*base.Module, int32, int32) int32)(m, do, wb)
	a = m.M
	ev = UK
i1:
	if ev != 0 {
		goto i2
	}
	q = 132
	r = 0
	s = kY
	t = do
	goto c
i0:
	UL = m.Env.PyObject_GetAttr(m, do, wb)
	a = m.M
	ev = UL
	goto i1
i2:
	wd = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < wd {
		goto dZ
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = we
	if we != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
dZ:
	kZ = 0
	wf = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[1])))
	UN = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[112])))
	UO = m.Env.PyDict_SetItem(m, UM, UN, ev)
	a = m.M
	if !(kZ <= UO) {
		H = 132
		I = ev
		J = 0
		K = kZ
		goto f
	}
	wg = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < wg {
		goto d0
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = wh
	if wh != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
d0:
	UP = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[107])))
	dp = Fn3063(m, UQ)
	a = m.M
	if dp == 0 {
		e = 1
		f = 133
		goto a
	}
	UR = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[114])))
	US = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	wj = *(*int32)(unsafe.Add(a, uint32(US)+72))
	if wj == 0 {
		goto i3
	}
	UT = m.T0[wj].(func(*base.Module, int32, int32) int32)(m, dp, wi)
	a = m.M
	ew = UT
i4:
	if ew != 0 {
		goto i5
	}
	H = 133
	I = dp
	J = 0
	K = kZ
	goto f
i3:
	UU = m.Env.PyObject_GetAttr(m, dp, wi)
	a = m.M
	ew = UU
	goto i4
i5:
	wk = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < wk {
		goto d1
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = wl
	if wl != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
d1:
	k0 = 0
	wm = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[1])))
	UW = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[114])))
	UX = m.Env.PyDict_SetItem(m, UV, UW, ew)
	a = m.M
	if !(k0 <= UX) {
		q = 133
		r = 0
		s = k0
		t = ew
		goto c
	}
	wn = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < wn {
		goto d2
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = wo
	if wo != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
d2:
	UY = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[115])))
	dq = Fn3063(m, UZ)
	a = m.M
	if dq == 0 {
		e = 1
		f = 135
		goto a
	}
	U0 = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[117])))
	U1 = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	wq = *(*int32)(unsafe.Add(a, uint32(U1)+72))
	if wq == 0 {
		goto i6
	}
	U2 = m.T0[wq].(func(*base.Module, int32, int32) int32)(m, dq, wp)
	a = m.M
	ex = U2
i7:
	if ex != 0 {
		goto i8
	}
	q = 135
	r = 0
	s = k0
	t = dq
	goto c
i6:
	U3 = m.Env.PyObject_GetAttr(m, dq, wp)
	a = m.M
	ex = U3
	goto i7
i8:
	wr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < wr {
		goto d3
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ws
	if ws != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
d3:
	k1 = 0
	wt = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[1])))
	U5 = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[117])))
	U6 = m.Env.PyDict_SetItem(m, U4, U5, ex)
	a = m.M
	if !(k1 <= U6) {
		H = 135
		I = ex
		J = 0
		K = k1
		goto f
	}
	wu = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < wu {
		goto d4
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = wv
	if wv != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
d4:
	U7 = m.G1
	U8 = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[115])))
	dr = Fn3063(m, U8)
	a = m.M
	if dr == 0 {
		e = 1
		f = 136
		goto a
	}
	U9 = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[118])))
	Va = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	wx = *(*int32)(unsafe.Add(a, uint32(Va)+72))
	if wx == 0 {
		goto i9
	}
	Vb = m.T0[wx].(func(*base.Module, int32, int32) int32)(m, dr, ww)
	a = m.M
	ey = Vb
ja:
	if ey != 0 {
		goto jb
	}
	H = 136
	I = dr
	J = 0
	K = k1
	goto f
i9:
	Vc = m.Env.PyObject_GetAttr(m, dr, ww)
	a = m.M
	ey = Vc
	goto ja
jb:
	wy = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < wy {
		goto d5
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = wz
	if wz != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
d5:
	k2 = 0
	wA = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[1])))
	Ve = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[118])))
	Vf = m.Env.PyDict_SetItem(m, Vd, Ve, ey)
	a = m.M
	if !(k2 <= Vf) {
		q = 136
		r = 0
		s = k2
		t = ey
		goto c
	}
	wB = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < wB {
		goto d6
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = wC
	if wC != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
d6:
	Vg = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[115])))
	ds = Fn3063(m, Vh)
	a = m.M
	if ds == 0 {
		e = 1
		f = 137
		goto a
	}
	Vi = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[119])))
	Vj = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(Vj)+72))
	if wE == 0 {
		goto jc
	}
	Vk = m.T0[wE].(func(*base.Module, int32, int32) int32)(m, ds, wD)
	a = m.M
	ez = Vk
jd:
	if ez != 0 {
		goto je
	}
	q = 137
	r = 0
	s = k2
	t = ds
	goto c
jc:
	Vl = m.Env.PyObject_GetAttr(m, ds, wD)
	a = m.M
	ez = Vl
	goto jd
je:
	wF = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < wF {
		goto d7
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = wG
	if wG != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
d7:
	k3 = 0
	wH = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[1])))
	Vn = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[119])))
	Vo = m.Env.PyDict_SetItem(m, Vm, Vn, ez)
	a = m.M
	if !(k3 <= Vo) {
		H = 137
		I = ez
		J = 0
		K = k3
		goto f
	}
	wI = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < wI {
		goto d8
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = wJ
	if wJ != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
d8:
	Vp = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[115])))
	dt = Fn3063(m, Vq)
	a = m.M
	if dt == 0 {
		e = 1
		f = 138
		goto a
	}
	Vr = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[121])))
	Vs = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	wL = *(*int32)(unsafe.Add(a, uint32(Vs)+72))
	if wL == 0 {
		goto jf
	}
	Vt = m.T0[wL].(func(*base.Module, int32, int32) int32)(m, dt, wK)
	a = m.M
	eA = Vt
jg:
	if eA != 0 {
		goto jh
	}
	H = 138
	I = dt
	J = 0
	K = k3
	goto f
jf:
	Vu = m.Env.PyObject_GetAttr(m, dt, wK)
	a = m.M
	eA = Vu
	goto jg
jh:
	wM = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < wM {
		goto d9
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = wN
	if wN != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
d9:
	k4 = 0
	wO = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[1])))
	Vw = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[121])))
	Vx = m.Env.PyDict_SetItem(m, Vv, Vw, eA)
	a = m.M
	if !(k4 <= Vx) {
		q = 138
		r = 0
		s = k4
		t = eA
		goto c
	}
	wP = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < wP {
		goto ea
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = wQ
	if wQ != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
ea:
	Vy = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[115])))
	du = Fn3063(m, Vz)
	a = m.M
	if du == 0 {
		e = 1
		f = 139
		goto a
	}
	VA = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[123])))
	VB = *(*int32)(unsafe.Add(a, uint32(du)+4))
	wS = *(*int32)(unsafe.Add(a, uint32(VB)+72))
	if wS == 0 {
		goto ji
	}
	VC = m.T0[wS].(func(*base.Module, int32, int32) int32)(m, du, wR)
	a = m.M
	eB = VC
jj:
	if eB != 0 {
		goto jk
	}
	q = 139
	r = 0
	s = k4
	t = du
	goto c
ji:
	VD = m.Env.PyObject_GetAttr(m, du, wR)
	a = m.M
	eB = VD
	goto jj
jk:
	wT = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < wT {
		goto eb
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = wU
	if wU != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
eb:
	k5 = 0
	wV = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[1])))
	VF = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[123])))
	VG = m.Env.PyDict_SetItem(m, VE, VF, eB)
	a = m.M
	if !(k5 <= VG) {
		H = 139
		I = eB
		J = 0
		K = k5
		goto f
	}
	wW = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < wW {
		goto ec
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = wX
	if wX != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
ec:
	VH = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[115])))
	dv = Fn3063(m, VI)
	a = m.M
	if dv == 0 {
		e = 1
		f = 140
		goto a
	}
	VJ = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[125])))
	VK = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(VK)+72))
	if wZ == 0 {
		goto jl
	}
	VL = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, dv, wY)
	a = m.M
	eC = VL
jm:
	if eC != 0 {
		goto jn
	}
	H = 140
	I = dv
	J = 0
	K = k5
	goto f
jl:
	VM = m.Env.PyObject_GetAttr(m, dv, wY)
	a = m.M
	eC = VM
	goto jm
jn:
	w0 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < w0 {
		goto ed
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = w1
	if w1 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
ed:
	k6 = 0
	w2 = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[1])))
	VO = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[125])))
	VP = m.Env.PyDict_SetItem(m, VN, VO, eC)
	a = m.M
	if !(k6 <= VP) {
		q = 140
		r = 0
		s = k6
		t = eC
		goto c
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < w3 {
		goto ee
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = w4
	if w4 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
ee:
	VQ = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[115])))
	dw = Fn3063(m, VR)
	a = m.M
	if dw == 0 {
		e = 1
		f = 141
		goto a
	}
	VS = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[127])))
	VT = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	w6 = *(*int32)(unsafe.Add(a, uint32(VT)+72))
	if w6 == 0 {
		goto jo
	}
	VU = m.T0[w6].(func(*base.Module, int32, int32) int32)(m, dw, w5)
	a = m.M
	eD = VU
jp:
	if eD != 0 {
		goto jq
	}
	q = 141
	r = 0
	s = k6
	t = dw
	goto c
jo:
	VV = m.Env.PyObject_GetAttr(m, dw, w5)
	a = m.M
	eD = VV
	goto jp
jq:
	w7 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < w7 {
		goto ef
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = w8
	if w8 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
ef:
	k7 = 0
	w9 = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[1])))
	VX = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[127])))
	VY = m.Env.PyDict_SetItem(m, VW, VX, eD)
	a = m.M
	if !(k7 <= VY) {
		H = 141
		I = eD
		J = 0
		K = k7
		goto f
	}
	xa = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < xa {
		goto eg
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = xb
	if xb != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
eg:
	VZ = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[115])))
	dx = Fn3063(m, V0)
	a = m.M
	if dx == 0 {
		e = 1
		f = 142
		goto a
	}
	V1 = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[129])))
	V2 = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	xd = *(*int32)(unsafe.Add(a, uint32(V2)+72))
	if xd == 0 {
		goto jr
	}
	V3 = m.T0[xd].(func(*base.Module, int32, int32) int32)(m, dx, xc)
	a = m.M
	eE = V3
js:
	if eE != 0 {
		goto jt
	}
	H = 142
	I = dx
	J = 0
	K = k7
	goto f
jr:
	V4 = m.Env.PyObject_GetAttr(m, dx, xc)
	a = m.M
	eE = V4
	goto js
jt:
	xe = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < xe {
		goto eh
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = xf
	if xf != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
eh:
	k8 = 0
	xg = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[1])))
	V6 = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[129])))
	V7 = m.Env.PyDict_SetItem(m, V5, V6, eE)
	a = m.M
	if !(k8 <= V7) {
		q = 142
		r = 0
		s = k8
		t = eE
		goto c
	}
	xh = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < xh {
		goto ei
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = xi
	if xi != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
ei:
	V8 = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[115])))
	dy = Fn3063(m, V9)
	a = m.M
	if dy == 0 {
		e = 1
		f = 143
		goto a
	}
	Wa = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[131])))
	Wb = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	xk = *(*int32)(unsafe.Add(a, uint32(Wb)+72))
	if xk == 0 {
		goto ju
	}
	Wc = m.T0[xk].(func(*base.Module, int32, int32) int32)(m, dy, xj)
	a = m.M
	eF = Wc
jv:
	if eF != 0 {
		goto jw
	}
	q = 143
	r = 0
	s = k8
	t = dy
	goto c
ju:
	Wd = m.Env.PyObject_GetAttr(m, dy, xj)
	a = m.M
	eF = Wd
	goto jv
jw:
	xl = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < xl {
		goto ej
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = xm
	if xm != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
ej:
	k9 = 0
	xn = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[1])))
	Wf = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[131])))
	Wg = m.Env.PyDict_SetItem(m, We, Wf, eF)
	a = m.M
	if !(k9 <= Wg) {
		H = 143
		I = eF
		J = 0
		K = k9
		goto f
	}
	xo = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < xo {
		goto ek
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = xp
	if xp != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
ek:
	Wh = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[115])))
	dz = Fn3063(m, Wi)
	a = m.M
	if dz == 0 {
		e = 1
		f = 144
		goto a
	}
	Wj = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[133])))
	Wk = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	xr = *(*int32)(unsafe.Add(a, uint32(Wk)+72))
	if xr == 0 {
		goto jx
	}
	Wl = m.T0[xr].(func(*base.Module, int32, int32) int32)(m, dz, xq)
	a = m.M
	eG = Wl
jy:
	if eG != 0 {
		goto jz
	}
	H = 144
	I = dz
	J = 0
	K = k9
	goto f
jx:
	Wm = m.Env.PyObject_GetAttr(m, dz, xq)
	a = m.M
	eG = Wm
	goto jy
jz:
	xs = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < xs {
		goto el
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = xt
	if xt != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
el:
	la = 0
	xu = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[1])))
	Wo = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[133])))
	Wp = m.Env.PyDict_SetItem(m, Wn, Wo, eG)
	a = m.M
	if !(la <= Wp) {
		q = 144
		r = 0
		s = la
		t = eG
		goto c
	}
	xv = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < xv {
		goto em
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = xw
	if xw != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
em:
	Wq = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[115])))
	dA = Fn3063(m, Wr)
	a = m.M
	if dA == 0 {
		e = 1
		f = 145
		goto a
	}
	Ws = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[135])))
	Wt = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(Wt)+72))
	if xy == 0 {
		goto jA
	}
	Wu = m.T0[xy].(func(*base.Module, int32, int32) int32)(m, dA, xx)
	a = m.M
	eH = Wu
jB:
	if eH != 0 {
		goto jC
	}
	q = 145
	r = 0
	s = la
	t = dA
	goto c
jA:
	Wv = m.Env.PyObject_GetAttr(m, dA, xx)
	a = m.M
	eH = Wv
	goto jB
jC:
	xz = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < xz {
		goto en
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = xA
	if xA != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
en:
	lb = 0
	xB = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[1])))
	Wx = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[135])))
	Wy = m.Env.PyDict_SetItem(m, Ww, Wx, eH)
	a = m.M
	if !(lb <= Wy) {
		H = 145
		I = eH
		J = 0
		K = lb
		goto f
	}
	xC = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < xC {
		goto eo
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = xD
	if xD != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
eo:
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[115])))
	dB = Fn3063(m, WA)
	a = m.M
	if dB == 0 {
		e = 1
		f = 146
		goto a
	}
	WB = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[137])))
	WC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	xF = *(*int32)(unsafe.Add(a, uint32(WC)+72))
	if xF == 0 {
		goto jD
	}
	WD = m.T0[xF].(func(*base.Module, int32, int32) int32)(m, dB, xE)
	a = m.M
	eI = WD
jE:
	if eI != 0 {
		goto jF
	}
	H = 146
	I = dB
	J = 0
	K = lb
	goto f
jD:
	WE = m.Env.PyObject_GetAttr(m, dB, xE)
	a = m.M
	eI = WE
	goto jE
jF:
	xG = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < xG {
		goto ep
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = xH
	if xH != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ep:
	lc = 0
	xI = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[1])))
	WG = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[137])))
	WH = m.Env.PyDict_SetItem(m, WF, WG, eI)
	a = m.M
	if !(lc <= WH) {
		q = 146
		r = 0
		s = lc
		t = eI
		goto c
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < xJ {
		goto eq
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = xK
	if xK != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
eq:
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[115])))
	dC = Fn3063(m, WJ)
	a = m.M
	if dC == 0 {
		e = 1
		f = 147
		goto a
	}
	WK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[139])))
	WL = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	xM = *(*int32)(unsafe.Add(a, uint32(WL)+72))
	if xM == 0 {
		goto jG
	}
	WM = m.T0[xM].(func(*base.Module, int32, int32) int32)(m, dC, xL)
	a = m.M
	eJ = WM
jH:
	if eJ != 0 {
		goto jI
	}
	q = 147
	r = 0
	s = lc
	t = dC
	goto c
jG:
	WN = m.Env.PyObject_GetAttr(m, dC, xL)
	a = m.M
	eJ = WN
	goto jH
jI:
	xN = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < xN {
		goto er
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = xO
	if xO != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
er:
	ld = 0
	xP = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[1])))
	WP = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[139])))
	WQ = m.Env.PyDict_SetItem(m, WO, WP, eJ)
	a = m.M
	if !(ld <= WQ) {
		H = 147
		I = eJ
		J = 0
		K = ld
		goto f
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < xQ {
		goto es
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = xR
	if xR != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
es:
	WR = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[115])))
	dD = Fn3063(m, WS)
	a = m.M
	if dD == 0 {
		e = 1
		f = 148
		goto a
	}
	WT = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[141])))
	WU = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	xT = *(*int32)(unsafe.Add(a, uint32(WU)+72))
	if xT == 0 {
		goto jJ
	}
	WV = m.T0[xT].(func(*base.Module, int32, int32) int32)(m, dD, xS)
	a = m.M
	eK = WV
jK:
	if eK != 0 {
		goto jL
	}
	H = 148
	I = dD
	J = 0
	K = ld
	goto f
jJ:
	WW = m.Env.PyObject_GetAttr(m, dD, xS)
	a = m.M
	eK = WW
	goto jK
jL:
	xU = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < xU {
		goto et
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = xV
	if xV != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
et:
	le = 0
	xW = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[1])))
	WY = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[141])))
	WZ = m.Env.PyDict_SetItem(m, WX, WY, eK)
	a = m.M
	if !(le <= WZ) {
		q = 148
		r = 0
		s = le
		t = eK
		goto c
	}
	xX = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < xX {
		goto eu
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = xY
	if xY != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
eu:
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[115])))
	dE = Fn3063(m, W1)
	a = m.M
	if dE == 0 {
		e = 1
		f = 149
		goto a
	}
	W2 = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[143])))
	W3 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	x0 = *(*int32)(unsafe.Add(a, uint32(W3)+72))
	if x0 == 0 {
		goto jM
	}
	W4 = m.T0[x0].(func(*base.Module, int32, int32) int32)(m, dE, xZ)
	a = m.M
	eL = W4
jN:
	if eL != 0 {
		goto jO
	}
	q = 149
	r = 0
	s = le
	t = dE
	goto c
jM:
	W5 = m.Env.PyObject_GetAttr(m, dE, xZ)
	a = m.M
	eL = W5
	goto jN
jO:
	x1 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < x1 {
		goto ev
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = x2
	if x2 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
ev:
	x3 = 0
	x4 = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[1])))
	W7 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[143])))
	W8 = m.Env.PyDict_SetItem(m, W6, W7, eL)
	a = m.M
	if !(x3 <= W8) {
		H = 149
		I = eL
		J = 0
		K = x3
		goto f
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < x5 {
		goto T
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = x6
	if x6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	goto T
iW:
	lg = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[1])))
	Xe = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[145])))
	Xf = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[113])))
	Xg = m.Env.PyDict_SetItem(m, Xd, Xe, Xf)
	a = m.M
	if !(0 <= Xg) {
		e = 1
		f = 153
		goto a
	}
	Xh = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[146])))
	Xi = *(*int32)(unsafe.Add(a, uint32(x7)+8))
	if Xi != 0 {
		goto jP
	}
	Xj = m.G1
	Xk = m.G41
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)))
	m.Env.PyErr_SetString(m, Xl, Xj+62109)
	a = m.M
jQ:
	e = 1
	f = 158
	goto a
jR:
	x8 = 0
	x9 = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[1])))
	Xo = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[147])))
	Xp = m.Env.PyDict_SetItem(m, Xn, Xo, f3)
	a = m.M
	if x8 <= Xp {
		goto jS
	}
	H = 158
	I = f3
	J = 0
	K = x8
	goto f
jP:
	Xm = int32(*(*uint8)(unsafe.Add(a, uint32(x7)+16)))
	f3 = m.Env.PyLong_FromLong(m, Xm)
	a = m.M
	if f3 != 0 {
		goto jR
	}
	goto jQ
jS:
	ya = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < ya {
		goto ew
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = yb
	if yb != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
ew:
	Xq = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[148])))
	Xr = *(*int32)(unsafe.Add(a, uint32(yc)+8))
	if Xr != 0 {
		goto jT
	}
	Xs = m.G1
	Xt = m.G41
	Xu = *(*int32)(unsafe.Add(a, uint32(Xt)))
	m.Env.PyErr_SetString(m, Xu, Xs+62109)
	a = m.M
jU:
	e = 1
	f = 159
	goto a
jV:
	yd = 0
	ye = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[1])))
	Xx = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[149])))
	Xy = m.Env.PyDict_SetItem(m, Xw, Xx, f4)
	a = m.M
	if yd <= Xy {
		goto jW
	}
	H = 159
	I = f4
	J = 0
	K = yd
	goto f
jT:
	Xv = int32(*(*uint8)(unsafe.Add(a, uint32(yc)+16)))
	f4 = m.Env.PyLong_FromLong(m, Xv)
	a = m.M
	if f4 != 0 {
		goto jV
	}
	goto jU
jW:
	yf = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < yf {
		goto ex
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = yg
	if yg != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
ex:
	Xz = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(Xz)+uint32(_consts[150])))
	XA = *(*int32)(unsafe.Add(a, uint32(yh)+8))
	if XA != 0 {
		goto jX
	}
	XB = m.G1
	XC = m.G41
	XD = *(*int32)(unsafe.Add(a, uint32(XC)))
	m.Env.PyErr_SetString(m, XD, XB+62109)
	a = m.M
jY:
	e = 1
	f = 160
	goto a
jZ:
	yi = 0
	yj = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[1])))
	XG = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[151])))
	XH = m.Env.PyDict_SetItem(m, XF, XG, f5)
	a = m.M
	if yi <= XH {
		goto j0
	}
	H = 160
	I = f5
	J = 0
	K = yi
	goto f
jX:
	XE = int32(*(*uint8)(unsafe.Add(a, uint32(yh)+16)))
	f5 = m.Env.PyLong_FromLong(m, XE)
	a = m.M
	if f5 != 0 {
		goto jZ
	}
	goto jY
j0:
	yk = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < yk {
		goto ey
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = yl
	if yl != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
ey:
	XI = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[152])))
	XJ = *(*int32)(unsafe.Add(a, uint32(ym)+8))
	if XJ != 0 {
		goto j1
	}
	XK = m.G1
	XL = m.G41
	XM = *(*int32)(unsafe.Add(a, uint32(XL)))
	m.Env.PyErr_SetString(m, XM, XK+62109)
	a = m.M
j2:
	e = 1
	f = 161
	goto a
j3:
	yn = 0
	yo = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[1])))
	XP = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[153])))
	XQ = m.Env.PyDict_SetItem(m, XO, XP, f6)
	a = m.M
	if yn <= XQ {
		goto j4
	}
	H = 161
	I = f6
	J = 0
	K = yn
	goto f
j1:
	XN = int32(*(*uint8)(unsafe.Add(a, uint32(ym)+16)))
	f6 = m.Env.PyLong_FromLong(m, XN)
	a = m.M
	if f6 != 0 {
		goto j3
	}
	goto j2
j4:
	yp = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < yp {
		goto ez
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = yq
	if yq != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
ez:
	XR = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[154])))
	XS = *(*int32)(unsafe.Add(a, uint32(yr)+8))
	if XS != 0 {
		goto j5
	}
	XT = m.G1
	XU = m.G41
	XV = *(*int32)(unsafe.Add(a, uint32(XU)))
	m.Env.PyErr_SetString(m, XV, XT+62109)
	a = m.M
j6:
	e = 1
	f = 162
	goto a
j7:
	ys = 0
	yt = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[1])))
	XY = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[155])))
	XZ = m.Env.PyDict_SetItem(m, XX, XY, f7)
	a = m.M
	if ys <= XZ {
		goto j8
	}
	H = 162
	I = f7
	J = 0
	K = ys
	goto f
j5:
	XW = int32(*(*uint8)(unsafe.Add(a, uint32(yr)+16)))
	f7 = m.Env.PyLong_FromLong(m, XW)
	a = m.M
	if f7 != 0 {
		goto j7
	}
	goto j6
j8:
	yu = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < yu {
		goto eA
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = yv
	if yv != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
eA:
	X0 = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[156])))
	X1 = *(*int32)(unsafe.Add(a, uint32(yw)+8))
	if X1 != 0 {
		goto j9
	}
	X2 = m.G1
	X3 = m.G41
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)))
	m.Env.PyErr_SetString(m, X4, X2+62109)
	a = m.M
ka:
	e = 1
	f = 163
	goto a
kb:
	yx = 0
	yy = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[1])))
	X7 = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[157])))
	X8 = m.Env.PyDict_SetItem(m, X6, X7, f8)
	a = m.M
	if yx <= X8 {
		goto kc
	}
	H = 163
	I = f8
	J = 0
	K = yx
	goto f
j9:
	X5 = int32(*(*uint8)(unsafe.Add(a, uint32(yw)+16)))
	f8 = m.Env.PyLong_FromLong(m, X5)
	a = m.M
	if f8 != 0 {
		goto kb
	}
	goto ka
kc:
	yz = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < yz {
		goto eB
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = yA
	if yA != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
eB:
	X9 = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[158])))
	Ya = *(*int32)(unsafe.Add(a, uint32(yB)+8))
	if Ya != 0 {
		goto kd
	}
	Yb = m.G1
	Yc = m.G41
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)))
	m.Env.PyErr_SetString(m, Yd, Yb+62109)
	a = m.M
ke:
	e = 1
	f = 164
	goto a
kf:
	yC = 0
	yD = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[1])))
	Yg = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[159])))
	Yh = m.Env.PyDict_SetItem(m, Yf, Yg, f9)
	a = m.M
	if yC <= Yh {
		goto kg
	}
	H = 164
	I = f9
	J = 0
	K = yC
	goto f
kd:
	Ye = int32(*(*uint8)(unsafe.Add(a, uint32(yB)+16)))
	f9 = m.Env.PyLong_FromLong(m, Ye)
	a = m.M
	if f9 != 0 {
		goto kf
	}
	goto ke
kg:
	yE = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < yE {
		goto eC
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = yF
	if yF != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
eC:
	Yi = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[160])))
	Yj = *(*int32)(unsafe.Add(a, uint32(yG)+8))
	if Yj != 0 {
		goto kh
	}
	Yk = m.G1
	Yl = m.G41
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)))
	m.Env.PyErr_SetString(m, Ym, Yk+62109)
	a = m.M
ki:
	e = 1
	f = 165
	goto a
kj:
	yH = 0
	yI = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[1])))
	Yp = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[161])))
	Yq = m.Env.PyDict_SetItem(m, Yo, Yp, ga)
	a = m.M
	if yH <= Yq {
		goto kk
	}
	H = 165
	I = ga
	J = 0
	K = yH
	goto f
kh:
	Yn = int32(*(*uint8)(unsafe.Add(a, uint32(yG)+16)))
	ga = m.Env.PyLong_FromLong(m, Yn)
	a = m.M
	if ga != 0 {
		goto kj
	}
	goto ki
kk:
	yJ = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < yJ {
		goto eD
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = yK
	if yK != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
eD:
	Yr = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(Yr)+uint32(_consts[162])))
	Ys = *(*int32)(unsafe.Add(a, uint32(yL)+8))
	if Ys != 0 {
		goto kl
	}
	Yt = m.G1
	Yu = m.G41
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)))
	m.Env.PyErr_SetString(m, Yv, Yt+62109)
	a = m.M
km:
	e = 1
	f = 166
	goto a
kn:
	yM = 0
	yN = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[1])))
	Yy = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[163])))
	Yz = m.Env.PyDict_SetItem(m, Yx, Yy, gb)
	a = m.M
	if yM <= Yz {
		goto ko
	}
	H = 166
	I = gb
	J = 0
	K = yM
	goto f
kl:
	Yw = int32(*(*uint8)(unsafe.Add(a, uint32(yL)+16)))
	gb = m.Env.PyLong_FromLong(m, Yw)
	a = m.M
	if gb != 0 {
		goto kn
	}
	goto km
ko:
	yO = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < yO {
		goto eE
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = yP
	if yP != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
eE:
	lh = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[1])))
	YB = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[164])))
	YC = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[165])))
	YD = m.Env.PyDict_SetItem(m, YA, YB, YC)
	a = m.M
	if !(0 <= YD) {
		e = 1
		f = 172
		goto a
	}
	YE = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[164])))
	bG = Fn3063(m, YF)
	a = m.M
	if bG == 0 {
		e = 1
		f = 177
		goto a
	}
	YG = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	YH = m.G39
	if YG != YH {
		goto kp
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if yQ <= 1073741823 {
		goto kq
	}
	dF = bG
ap:
	yU = 0
	yV = m.G1
	YJ = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[1])))
	YK = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[166])))
	YL = m.Env.PyDict_SetItem(m, YJ, YK, dF)
	a = m.M
	if yU <= YL {
		goto kr
	}
	q = 177
	r = 0
	s = yU
	t = dF
	goto c
eF:
	if 1073741823 < li {
		dF = jw
		goto ap
	}
	yT = li + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yT
	if yT != 0 {
		dF = jw
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	dF = jw
	goto ap
kp:
	yS = m.Env.PyFrozenSet_New(m, bG)
	a = m.M
	if yS != 0 {
		goto ks
	}
	b5 = 177
	b6 = bG
	goto s
kq:
	yR = yQ + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = yR
	li = yR
	jw = bG
	goto eF
ks:
	YI = *(*int32)(unsafe.Add(a, uint32(bG)))
	li = YI
	jw = yS
	goto eF
kr:
	yW = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < yW {
		goto eG
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = yX
	if yX != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
eG:
	lj = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[1])))
	YN = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[167])))
	YO = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[130])))
	YP = m.Env.PyDict_SetItem(m, YM, YN, YO)
	a = m.M
	if !(0 <= YP) {
		e = 1
		f = 180
		goto a
	}
	lk = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[1])))
	YR = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[168])))
	YS = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[169])))
	YT = m.Env.PyDict_SetItem(m, YQ, YR, YS)
	a = m.M
	if !(0 <= YT) {
		e = 1
		f = 183
		goto a
	}
	ll = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[1])))
	YV = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[170])))
	YW = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[171])))
	YX = m.Env.PyDict_SetItem(m, YU, YV, YW)
	a = m.M
	if !(0 <= YX) {
		e = 1
		f = 186
		goto a
	}
	YY = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(YY)+uint32(_consts[15])))
	dG = Fn3063(m, YZ)
	a = m.M
	if dG == 0 {
		goto b6
	}
	Y0 = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[172])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	yZ = *(*int32)(unsafe.Add(a, uint32(Y1)+72))
	if yZ == 0 {
		goto kt
	}
	Y2 = m.T0[yZ].(func(*base.Module, int32, int32) int32)(m, dG, yY)
	a = m.M
	gc = Y2
ku:
	if gc != 0 {
		goto kv
	}
	j6 = 194
	j7 = 0
	j8 = dG
	goto N
kt:
	Y3 = m.Env.PyObject_GetAttr(m, dG, yY)
	a = m.M
	gc = Y3
	goto ku
kv:
	y0 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < y0 {
		goto eH
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = y1
	if y1 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
eH:
	y2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y2
	Y4 = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(Y4)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y5
	gd = Fn3071(m, gc, b+52, -2147483647, y2)
	a = m.M
	y3 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < y3 {
		goto eI
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = y4
	if y4 != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
eI:
	if gd == 0 {
		goto b6
	}
	y5 = 0
	y6 = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[1])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[174])))
	Y8 = m.Env.PyDict_SetItem(m, Y6, Y7, gd)
	a = m.M
	if !(y5 <= Y8) {
		q = 194
		r = 0
		s = y5
		t = gd
		goto c
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < y7 {
		goto eJ
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = y8
	if y8 != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
eJ:
	Y9 = m.G1
	Za = *(*int32)(unsafe.Add(a, uint32(Y9)+uint32(_consts[15])))
	dH = Fn3063(m, Za)
	a = m.M
	if dH == 0 {
		goto b7
	}
	Zb = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[172])))
	Zc = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	za = *(*int32)(unsafe.Add(a, uint32(Zc)+72))
	if za == 0 {
		goto kw
	}
	Zd = m.T0[za].(func(*base.Module, int32, int32) int32)(m, dH, y9)
	a = m.M
	ge = Zd
kx:
	if ge != 0 {
		goto ky
	}
	b5 = 195
	b6 = dH
	goto s
kw:
	Ze = m.Env.PyObject_GetAttr(m, dH, y9)
	a = m.M
	ge = Ze
	goto kx
ky:
	zb = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < zb {
		goto eK
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = zc
	if zc != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
eK:
	zd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zd
	Zf = m.G1
	Zg = *(*int32)(unsafe.Add(a, uint32(Zf)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Zg
	gf = Fn3071(m, ge, b+52, -2147483647, zd)
	a = m.M
	ze = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < ze {
		goto eL
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = zf
	if zf != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
eL:
	if gf == 0 {
		goto b7
	}
	zg = 0
	zh = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[1])))
	Zi = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[176])))
	Zj = m.Env.PyDict_SetItem(m, Zh, Zi, gf)
	a = m.M
	if !(zg <= Zj) {
		q = 195
		r = 0
		s = zg
		t = gf
		goto c
	}
	zi = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < zi {
		goto eM
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = zj
	if zj != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
eM:
	Zk = m.G1
	Zl = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[15])))
	dI = Fn3063(m, Zl)
	a = m.M
	if dI == 0 {
		goto b8
	}
	Zm = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[172])))
	Zn = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	zl = *(*int32)(unsafe.Add(a, uint32(Zn)+72))
	if zl == 0 {
		goto kz
	}
	Zo = m.T0[zl].(func(*base.Module, int32, int32) int32)(m, dI, zk)
	a = m.M
	gg = Zo
kA:
	if gg != 0 {
		goto kB
	}
	bB = 196
	bC = dI
	bD = 0
	goto p
kz:
	Zp = m.Env.PyObject_GetAttr(m, dI, zk)
	a = m.M
	gg = Zp
	goto kA
kB:
	zm = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < zm {
		goto eN
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = zn
	if zn != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
eN:
	zo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zo
	Zq = m.G1
	Zr = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Zr
	gh = Fn3071(m, gg, b+52, -2147483647, zo)
	a = m.M
	zp = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < zp {
		goto eO
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = zq
	if zq != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
eO:
	if gh == 0 {
		goto b8
	}
	zr = 0
	zs = m.G1
	Zs = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[1])))
	Zt = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[178])))
	Zu = m.Env.PyDict_SetItem(m, Zs, Zt, gh)
	a = m.M
	if !(zr <= Zu) {
		q = 196
		r = 0
		s = zr
		t = gh
		goto c
	}
	zt = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < zt {
		goto eP
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = zu
	if zu != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
eP:
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf == 0 {
		e = 1
		f = 199
		goto a
	}
	zv = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[179])))
	Zw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[180])))
	Zx = m.Env.PyDict_SetItem(m, cf, Zv, Zw)
	a = m.M
	if Zx < 0 {
		goto ab
	}
	zw = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[63])))
	Zz = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[181])))
	ZA = m.Env.PyDict_SetItem(m, cf, Zy, Zz)
	a = m.M
	if ZA < 0 {
		goto ab
	}
	gP = m.G1
	lm = 0
	ZB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[182])))
	ZC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[49])))
	ZD = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[1])))
	ZE = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[183])))
	dJ = Fn3067(m, gP+723952, lm, ZB, lm, ZC, ZD, ZE)
	a = m.M
	if dJ == lm {
		goto ab
	}
	ZF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+76)) = cf
	gQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gQ + 1
	if gQ == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gQ
	if gQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aq:
	zx = 0
	zy = m.G1
	ZG = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[1])))
	ZH = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[182])))
	ZI = m.Env.PyDict_SetItem(m, ZG, ZH, dJ)
	a = m.M
	if !(zx <= ZI) {
		H = 199
		I = dJ
		J = 0
		K = zx
		goto f
	}
	zz = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < zz {
		goto eQ
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = zA
	if zA != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
eQ:
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		e = 1
		f = 224
		goto a
	}
	zB = 0
	ln = 224
	zC = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[184])))
	ZK = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[91])))
	ZL = m.Env.PyDict_SetItem(m, bH, ZJ, ZK)
	a = m.M
	if ZL < zB {
		mT = ln
		mU = bH
		mV = zB
		goto Y
	}
	zD = 0
	zE = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[63])))
	ZN = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[185])))
	ZO = m.Env.PyDict_SetItem(m, bH, ZM, ZN)
	a = m.M
	if ZO < zD {
		bq = ln
		br = zD
		bs = bH
		goto o
	}
	jx = 0
	gR = m.G1
	ZP = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[186])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[49])))
	ZR = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[1])))
	ZS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[187])))
	dK = Fn3067(m, gR+723968, jx, ZP, jx, ZQ, ZR, ZS)
	a = m.M
	if dK == jx {
		bq = ln
		br = jx
		bs = bH
		goto o
	}
	ZT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = bH
	gS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gS + 1
	if gS == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gS
	if gS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ar:
	zF = 0
	zG = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[1])))
	ZV = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[186])))
	ZW = m.Env.PyDict_SetItem(m, ZU, ZV, dK)
	a = m.M
	if !(zF <= ZW) {
		q = 224
		r = 0
		s = zF
		t = dK
		goto c
	}
	zH = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < zH {
		goto eR
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = zI
	if zI != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
eR:
	lo = 0
	jy = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[4])))
	zJ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[188])))
	ZY = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[49])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[189])))
	d = Fn3066(m, lo, ZX, zJ, zJ, lo, ZY, ZZ)
	a = m.M
	if d == 0 {
		e = 1
		f = 260
		goto a
	}
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		q = 278
		r = 0
		s = lo
		t = d
		goto c
	}
	lp = 0
	lq = 278
	Z0 = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[190])))
	Z2 = m.G5
	Z3 = m.Env.PyDict_SetItem(m, bI, Z1, Z2)
	a = m.M
	if Z3 < lp {
		b7 = lq
		b8 = lp
		b9 = bI
		ca = d
		goto r
	}
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		b7 = lq
		b8 = lp
		b9 = bI
		ca = d
		goto r
	}
	zK = 0
	zL = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[191])))
	Z5 = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[192])))
	Z6 = m.Env.PyDict_SetItem(m, bJ, Z4, Z5)
	a = m.M
	if Z6 < zK {
		j5 = zK
		goto O
	}
	zM = 0
	zN = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[190])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[193])))
	Z9 = m.Env.PyDict_SetItem(m, bJ, Z7, Z8)
	a = m.M
	if Z9 < zM {
		j5 = zM
		goto O
	}
	zO = 0
	zP = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[63])))
	aab = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[99])))
	aac = m.Env.PyDict_SetItem(m, bJ, aaa, aab)
	a = m.M
	if aac < zO {
		j5 = zO
		goto O
	}
	jz = 0
	gT = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[194])))
	aae = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[49])))
	aaf = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[1])))
	aag = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[195])))
	bZ = Fn3067(m, gT+723984, jz, aad, jz, aae, aaf, aag)
	a = m.M
	if bZ == jz {
		j5 = jz
		goto O
	}
	aah = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+68)) = bI
	zQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zQ {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = zQ + 1
kC:
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = bJ
	zR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < zR {
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = zR + 1
kD:
	zS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zS {
		goto eS
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = zT
	if zT != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
eS:
	zU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < zU {
		goto eT
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = zV
	if zV != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
eT:
	aai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaj = m.G11
	aak = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[196])))
	if aai != aaj {
		goto kE
	}
	aal = m.Env.PyDict_SetItem(m, d, zW, bZ)
	a = m.M
	zX = aal
kF:
	zY = 0
	if zY <= zX {
		goto kG
	}
	aO = 278
	aP = bZ
	aQ = zY
	aR = 0
	aS = d
	goto j
kE:
	aam = m.Env.PyObject_SetItem(m, d, zW, bZ)
	a = m.M
	zX = aam
	goto kF
kG:
	zZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < zZ {
		goto eU
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = z0
	if z0 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
eU:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		S = 286
		T = d
		goto g
	}
	z1 = 0
	jA = 286
	z2 = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[191])))
	aao = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[64])))
	aap = m.Env.PyDict_SetItem(m, bl, aan, aao)
	a = m.M
	if aap < z1 {
		B = jA
		C = bl
		D = z1
		E = d
		goto e
	}
	z3 = 0
	z4 = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[184])))
	aar = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[192])))
	aas = m.Env.PyDict_SetItem(m, bl, aaq, aar)
	a = m.M
	if aas < z3 {
		B = jA
		C = bl
		D = z3
		E = d
		goto e
	}
	z5 = 0
	z6 = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[63])))
	aau = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[188])))
	aav = m.Env.PyDict_SetItem(m, bl, aat, aau)
	a = m.M
	if aav < z5 {
		B = jA
		C = bl
		D = z5
		E = d
		goto e
	}
	lr = 0
	gU = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[197])))
	aax = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[49])))
	aay = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1])))
	aaz = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[198])))
	dL = Fn3067(m, gU+724000, 2, aaw, lr, aax, aay, aaz)
	a = m.M
	if dL == lr {
		B = jA
		C = bl
		D = lr
		E = d
		goto e
	}
	aaA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = bl
	gV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gV + 1
	if gV == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gV
	if gV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
as:
	eM = Fn3072(m, dL)
	a = m.M
	if eM == 0 {
		z7 = 0
		u = 286
		v = z7
		w = z7
		x = d
		y = dL
		goto d
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < z8 {
		goto eV
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = z9
	if z9 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
eV:
	aaB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaC = m.G11
	aaD = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(aaD)+uint32(_consts[199])))
	if aaB != aaC {
		goto kH
	}
	aaE = m.Env.PyDict_SetItem(m, d, Aa, eM)
	a = m.M
	Ab = aaE
kI:
	Ac = 0
	if Ac <= Ab {
		goto kJ
	}
	aO = 286
	aP = eM
	aQ = Ac
	aR = 0
	aS = d
	goto j
kH:
	aaF = m.Env.PyObject_SetItem(m, d, Aa, eM)
	a = m.M
	Ab = aaF
	goto kI
kJ:
	Ad = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < Ad {
		goto eW
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = Ae
	if Ae != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
eW:
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		S = 308
		T = d
		goto g
	}
	Af = 0
	ls = 308
	Ag = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[200])))
	aaH = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[64])))
	aaI = m.Env.PyDict_SetItem(m, bK, aaG, aaH)
	a = m.M
	if aaI < Af {
		B = ls
		C = bK
		D = Af
		E = d
		goto e
	}
	Ah = 0
	Ai = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[63])))
	aaK = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[58])))
	aaL = m.Env.PyDict_SetItem(m, bK, aaJ, aaK)
	a = m.M
	if aaL < Ah {
		B = ls
		C = bK
		D = Ah
		E = d
		goto e
	}
	jB = 0
	gW = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[201])))
	aaN = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[49])))
	aaO = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[1])))
	aaP = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[202])))
	cg = Fn3067(m, gW+724016, jB, aaM, jB, aaN, aaO, aaP)
	a = m.M
	if cg == jB {
		aC = ls
		aD = bK
		aE = jB
		aF = d
		goto i
	}
	aaQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = bK
	gX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gX + 1
	if gX == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gX
	if gX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
at:
	aaR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaS = m.G11
	aaT = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[203])))
	if aaR != aaS {
		goto kK
	}
	aaU = m.Env.PyDict_SetItem(m, d, Aj, cg)
	a = m.M
	Ak = aaU
kL:
	Al = 0
	if Al <= Ak {
		goto kM
	}
	u = 308
	v = Al
	w = 0
	x = d
	y = cg
	goto d
kK:
	aaV = m.Env.PyObject_SetItem(m, d, Aj, cg)
	a = m.M
	Ak = aaV
	goto kL
kM:
	Am = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < Am {
		goto eX
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = An
	if An != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
eX:
	ch = m.Env.PyDict_New(m)
	a = m.M
	if ch == 0 {
		S = 319
		T = d
		goto g
	}
	Ao = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[200])))
	aaX = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[64])))
	aaY = m.Env.PyDict_SetItem(m, ch, aaW, aaX)
	a = m.M
	if aaY < 0 {
		goto ac
	}
	Ap = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[63])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[58])))
	aa1 = m.Env.PyDict_SetItem(m, ch, aaZ, aa0)
	a = m.M
	if aa1 < 0 {
		goto ac
	}
	gY = m.G1
	lt = 0
	aa2 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[204])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[49])))
	aa4 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[1])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[205])))
	ci = Fn3067(m, gY+724032, lt, aa2, lt, aa3, aa4, aa5)
	a = m.M
	if ci == lt {
		goto ac
	}
	aa6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = ch
	gZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gZ + 1
	if gZ == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gZ
	if gZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
au:
	aa7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa8 = m.G11
	aa9 = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(aa9)+uint32(_consts[79])))
	if aa7 != aa8 {
		goto kN
	}
	aba = m.Env.PyDict_SetItem(m, d, Aq, ci)
	a = m.M
	Ar = aba
kO:
	As = 0
	if As <= Ar {
		goto kP
	}
	aO = 319
	aP = ci
	aQ = As
	aR = 0
	aS = d
	goto j
kN:
	abb = m.Env.PyObject_SetItem(m, d, Aq, ci)
	a = m.M
	Ar = abb
	goto kO
kP:
	At = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < At {
		goto eY
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Au
	if Au != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
eY:
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		S = 333
		T = d
		goto g
	}
	Av = 0
	Aw = 333
	Ax = m.G1
	abc = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[63])))
	abd = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[99])))
	abe = m.Env.PyDict_SetItem(m, cj, abc, abd)
	a = m.M
	if abe < Av {
		B = Aw
		C = cj
		D = Av
		E = d
		goto e
	}
	jC = 0
	g0 = m.G1
	abf = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[206])))
	abg = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[49])))
	abh = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[1])))
	abi = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[207])))
	ck = Fn3067(m, g0+724048, jC, abf, jC, abg, abh, abi)
	a = m.M
	if ck == jC {
		aC = Aw
		aD = cj
		aE = jC
		aF = d
		goto i
	}
	abj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = cj
	g1 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < g1 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = g1 + 1
	if g1 == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = g1
	if g1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
av:
	abk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abl = m.G11
	abm = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[76])))
	if abk != abl {
		goto kQ
	}
	abn = m.Env.PyDict_SetItem(m, d, Ay, ck)
	a = m.M
	Az = abn
kR:
	AA = 0
	if AA <= Az {
		goto kS
	}
	u = 333
	v = AA
	w = 0
	x = d
	y = ck
	goto d
kQ:
	abo = m.Env.PyObject_SetItem(m, d, Ay, ck)
	a = m.M
	Az = abo
	goto kR
kS:
	AB = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < AB {
		goto eZ
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = AC
	if AC != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
eZ:
	dM = m.Env.PyDict_New(m)
	a = m.M
	if dM == 0 {
		S = 338
		T = d
		goto g
	}
	AD = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[63])))
	abq = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[99])))
	abr = m.Env.PyDict_SetItem(m, dM, abp, abq)
	a = m.M
	if abr < 0 {
		goto b9
	}
	g2 = m.G1
	lu = 0
	abs = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[208])))
	abt = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[49])))
	abu = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[1])))
	abv = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[209])))
	cl = Fn3067(m, g2+724064, lu, abs, lu, abt, abu, abv)
	a = m.M
	if cl == lu {
		goto b9
	}
	abw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = dM
	g3 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < g3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = g3 + 1
	if g3 == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = g3
	if g3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aw:
	abx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aby = m.G11
	abz = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[210])))
	if abx != aby {
		goto kT
	}
	abA = m.Env.PyDict_SetItem(m, d, AE, cl)
	a = m.M
	AF = abA
kU:
	AG = 0
	if AG <= AF {
		goto kV
	}
	aO = 338
	aP = cl
	aQ = AG
	aR = 0
	aS = d
	goto j
kT:
	abB = m.Env.PyObject_SetItem(m, d, AE, cl)
	a = m.M
	AF = abB
	goto kU
kV:
	AH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < AH {
		goto e0
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = AI
	if AI != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
e0:
	cm = m.Env.PyDict_New(m)
	a = m.M
	if cm == 0 {
		S = 342
		T = d
		goto g
	}
	AJ = 0
	AK = 342
	AL = m.G1
	abC = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[63])))
	abD = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[99])))
	abE = m.Env.PyDict_SetItem(m, cm, abC, abD)
	a = m.M
	if abE < AJ {
		B = AK
		C = cm
		D = AJ
		E = d
		goto e
	}
	jD = 0
	g4 = m.G1
	abF = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[211])))
	abG = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[49])))
	abH = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[1])))
	abI = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[212])))
	cn = Fn3067(m, g4+724080, jD, abF, jD, abG, abH, abI)
	a = m.M
	if cn == jD {
		aC = AK
		aD = cm
		aE = jD
		aF = d
		goto i
	}
	abJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = cm
	g5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < g5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = g5 + 1
	if g5 == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = g5
	if g5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ax:
	abK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abL = m.G11
	abM = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[213])))
	if abK != abL {
		goto kW
	}
	abN = m.Env.PyDict_SetItem(m, d, AM, cn)
	a = m.M
	AN = abN
kX:
	AO = 0
	if AO <= AN {
		goto kY
	}
	u = 342
	v = AO
	w = 0
	x = d
	y = cn
	goto d
kW:
	abO = m.Env.PyObject_SetItem(m, d, AM, cn)
	a = m.M
	AN = abO
	goto kX
kY:
	AP = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < AP {
		goto e1
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = AQ
	if AQ != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
e1:
	dN = m.Env.PyDict_New(m)
	a = m.M
	if dN == 0 {
		S = 350
		T = d
		goto g
	}
	AR = m.G1
	abP = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[63])))
	abQ = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[99])))
	abR = m.Env.PyDict_SetItem(m, dN, abP, abQ)
	a = m.M
	if abR < 0 {
		goto ca
	}
	g6 = m.G1
	lv = 0
	abS = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[214])))
	abT = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[49])))
	abU = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[1])))
	abV = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[215])))
	co = Fn3067(m, g6+724096, lv, abS, lv, abT, abU, abV)
	a = m.M
	if co == lv {
		goto ca
	}
	abW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = dN
	g7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < g7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = g7 + 1
	if g7 == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = g7
	if g7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
ay:
	abX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abY = m.G11
	abZ = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(abZ)+uint32(_consts[216])))
	if abX != abY {
		goto kZ
	}
	ab0 = m.Env.PyDict_SetItem(m, d, AS, co)
	a = m.M
	AT = ab0
k0:
	AU = 0
	if AU <= AT {
		goto k1
	}
	aO = 350
	aP = co
	aQ = AU
	aR = 0
	aS = d
	goto j
kZ:
	ab1 = m.Env.PyObject_SetItem(m, d, AS, co)
	a = m.M
	AT = ab1
	goto k0
k1:
	AV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < AV {
		goto e2
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = AW
	if AW != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
e2:
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		S = 359
		T = d
		goto g
	}
	AX = 0
	AY = 359
	AZ = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[63])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[192])))
	ab4 = m.Env.PyDict_SetItem(m, cp, ab2, ab3)
	a = m.M
	if ab4 < AX {
		b7 = AY
		b8 = AX
		b9 = cp
		ca = d
		goto r
	}
	jE = 0
	g8 = m.G1
	ab5 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[217])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[49])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[1])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[218])))
	eN = Fn3067(m, g8+724112, jE, ab5, jE, ab6, ab7, ab8)
	a = m.M
	if eN == jE {
		b7 = AY
		b8 = jE
		b9 = cp
		ca = d
		goto r
	}
	ab9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+76)) = cp
	g9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < g9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = g9 + 1
	if g9 == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = g9
	if g9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
az:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lw
	aca = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	eO = Fn3071(m, acb, b+52, -2147483647, lw)
	a = m.M
	A0 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < A0 {
		goto e3
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = A1
	if A1 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
e3:
	if eO == 0 {
		q = 359
		r = 0
		s = lw
		t = d
		goto c
	}
	acc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acd = m.G11
	ace = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[220])))
	if acc != acd {
		goto k2
	}
	acf = m.Env.PyDict_SetItem(m, d, A2, eO)
	a = m.M
	A3 = acf
k3:
	A4 = 0
	if A4 <= A3 {
		goto k4
	}
	aO = 359
	aP = eO
	aQ = A4
	aR = 0
	aS = d
	goto j
k2:
	acg = m.Env.PyObject_SetItem(m, d, A2, eO)
	a = m.M
	A3 = acg
	goto k3
k4:
	A5 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < A5 {
		goto e4
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = A6
	if A6 != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
e4:
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		S = 364
		T = d
		goto g
	}
	A7 = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[63])))
	aci = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[192])))
	acj = m.Env.PyDict_SetItem(m, dO, ach, aci)
	a = m.M
	if acj < 0 {
		goto cb
	}
	ha = m.G1
	lx = 0
	ack = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[221])))
	acl = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[49])))
	acm = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[1])))
	acn = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[222])))
	eP = Fn3067(m, ha+724128, lx, ack, lx, acl, acm, acn)
	a = m.M
	if eP == lx {
		goto cb
	}
	aco = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+76)) = dO
	hb = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hb + 1
	if hb == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hb
	if hb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aA:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ly
	acp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eP
	eQ = Fn3071(m, acq, b+52, -2147483647, ly)
	a = m.M
	A8 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < A8 {
		goto e5
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = A9
	if A9 != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
e5:
	if eQ == 0 {
		q = 364
		r = 0
		s = ly
		t = d
		goto c
	}
	acr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acs = m.G11
	act = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[184])))
	if acr != acs {
		goto k5
	}
	acu = m.Env.PyDict_SetItem(m, d, Ba, eQ)
	a = m.M
	Bb = acu
k6:
	Bc = 0
	if Bc <= Bb {
		goto k7
	}
	aO = 364
	aP = eQ
	aQ = Bc
	aR = 0
	aS = d
	goto j
k5:
	acv = m.Env.PyObject_SetItem(m, d, Ba, eQ)
	a = m.M
	Bb = acv
	goto k6
k7:
	Bd = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < Bd {
		goto e6
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = Be
	if Be != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
e6:
	lz = 373
	dP = m.Env.PyDict_New(m)
	a = m.M
	if dP == 0 {
		S = lz
		T = d
		goto g
	}
	Bf = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[63])))
	acx = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[193])))
	acy = m.Env.PyDict_SetItem(m, dP, acw, acx)
	a = m.M
	if acy < 0 {
		goto dg
	}
	hc = m.G1
	lA = 0
	acz = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[223])))
	acA = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[49])))
	acB = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[1])))
	acC = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[224])))
	eR = Fn3067(m, hc+724144, lA, acz, lA, acA, acB, acC)
	a = m.M
	if eR == lA {
		goto dg
	}
	acD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+76)) = dP
	hd = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hd + 1
	if hd == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hd
	if hd != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
aB:
	Bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bg
	acE = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(acE)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	eS = Fn3071(m, acF, b+52, -2147483647, Bg)
	a = m.M
	Bh = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < Bh {
		goto e7
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = Bi
	if Bi != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
e7:
	if eS == 0 {
		S = lz
		T = d
		goto g
	}
	acG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acH = m.G11
	acI = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(acI)+uint32(_consts[190])))
	if acG != acH {
		goto k8
	}
	acJ = m.Env.PyDict_SetItem(m, d, Bj, eS)
	a = m.M
	Bk = acJ
k9:
	Bl = 0
	if Bl <= Bk {
		goto la
	}
	aO = 373
	aP = eS
	aQ = Bl
	aR = 0
	aS = d
	goto j
k8:
	acK = m.Env.PyObject_SetItem(m, d, Bj, eS)
	a = m.M
	Bk = acK
	goto k9
la:
	Bm = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < Bm {
		goto e8
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = Bn
	if Bn != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
e8:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		S = 378
		T = d
		goto g
	}
	Bo = 0
	lB = 378
	Bp = m.G1
	acL = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[225])))
	acM = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[226])))
	acN = m.Env.PyDict_SetItem(m, bL, acL, acM)
	a = m.M
	if acN < Bo {
		B = lB
		C = bL
		D = Bo
		E = d
		goto e
	}
	Bq = 0
	Br = m.G1
	acO = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[63])))
	acP = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[51])))
	acQ = m.Env.PyDict_SetItem(m, bL, acO, acP)
	a = m.M
	if acQ < Bq {
		B = lB
		C = bL
		D = Bq
		E = d
		goto e
	}
	jF = 0
	he = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[227])))
	acS = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[49])))
	acT = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[1])))
	acU = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[228])))
	cq = Fn3067(m, he+724160, jF, acR, jF, acS, acT, acU)
	a = m.M
	if cq == jF {
		aC = lB
		aD = bL
		aE = jF
		aF = d
		goto i
	}
	acV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+76)) = bL
	hf = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hf + 1
	if hf == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hf
	if hf != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aC:
	acW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acX = m.G11
	acY = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[229])))
	if acW != acX {
		goto lb
	}
	acZ = m.Env.PyDict_SetItem(m, d, Bs, cq)
	a = m.M
	Bt = acZ
lc:
	Bu = 0
	if Bu <= Bt {
		goto ld
	}
	u = 378
	v = Bu
	w = 0
	x = d
	y = cq
	goto d
lb:
	ac0 = m.Env.PyObject_SetItem(m, d, Bs, cq)
	a = m.M
	Bt = ac0
	goto lc
ld:
	Bv = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < Bv {
		goto e9
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = Bw
	if Bw != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
e9:
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		S = 384
		T = d
		goto g
	}
	Bx = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[63])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[180])))
	ac3 = m.Env.PyDict_SetItem(m, dQ, ac1, ac2)
	a = m.M
	if ac3 < 0 {
		goto dh
	}
	hg = m.G1
	lC = 0
	ac4 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[230])))
	ac5 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[49])))
	ac6 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[1])))
	ac7 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[231])))
	cr = Fn3067(m, hg+724176, lC, ac4, lC, ac5, ac6, ac7)
	a = m.M
	if cr == lC {
		goto dh
	}
	ac8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+76)) = dQ
	hh = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hh + 1
	if hh == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hh
	if hh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aD:
	ac9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ada = m.G11
	adb = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[232])))
	if ac9 != ada {
		goto le
	}
	adc = m.Env.PyDict_SetItem(m, d, By, cr)
	a = m.M
	Bz = adc
lf:
	BA = 0
	if BA <= Bz {
		goto lg
	}
	aO = 384
	aP = cr
	aQ = BA
	aR = 0
	aS = d
	goto j
le:
	add = m.Env.PyObject_SetItem(m, d, By, cr)
	a = m.M
	Bz = add
	goto lf
lg:
	BB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < BB {
		goto fa
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = BC
	if BC != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
fa:
	BD = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[4])))
	adf = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[188])))
	BE = 0
	adg = m.G8
	eT = Fn3068(m, adg, adf, ade, d, BE)
	a = m.M
	if eT == 0 {
		q = 260
		r = 0
		s = BE
		t = d
		goto c
	}
	adh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	BF = 0
	BG = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[1])))
	adj = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[188])))
	adk = m.Env.PyDict_SetItem(m, adi, adj, eT)
	a = m.M
	if !(BF <= adk) {
		aO = 260
		aP = eT
		aQ = BF
		aR = 0
		aS = d
		goto j
	}
	BH = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < BH {
		goto fb
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = BI
	if BI != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
fb:
	BJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < BJ {
		goto fc
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = BK
	if BK != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
fc:
	lD = 0
	jG = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[4])))
	BL = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[233])))
	adm = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[49])))
	adn = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[234])))
	c = Fn3066(m, lD, adl, BL, BL, lD, adm, adn)
	a = m.M
	if c == 0 {
		e = 1
		f = 395
		goto a
	}
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		q = 419
		r = 0
		s = lD
		t = c
		goto c
	}
	BM = 0
	eU = 419
	BN = m.G1
	ado = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[235])))
	adp = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[192])))
	adq = m.Env.PyDict_SetItem(m, au, ado, adp)
	a = m.M
	if adq < BM {
		B = eU
		C = au
		D = BM
		E = c
		goto e
	}
	BO = 0
	BP = m.G1
	adr = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[220])))
	ads = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[192])))
	adt = m.Env.PyDict_SetItem(m, au, adr, ads)
	a = m.M
	if adt < BO {
		B = eU
		C = au
		D = BO
		E = c
		goto e
	}
	BQ = 0
	BR = m.G1
	adu = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[236])))
	adv = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[89])))
	adw = m.Env.PyDict_SetItem(m, au, adu, adv)
	a = m.M
	if adw < BQ {
		B = eU
		C = au
		D = BQ
		E = c
		goto e
	}
	BS = 0
	BT = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[190])))
	ady = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[193])))
	adz = m.Env.PyDict_SetItem(m, au, adx, ady)
	a = m.M
	if adz < BS {
		B = eU
		C = au
		D = BS
		E = c
		goto e
	}
	BU = 0
	BV = m.G1
	adA = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[63])))
	adB = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[99])))
	adC = m.Env.PyDict_SetItem(m, au, adA, adB)
	a = m.M
	if adC < BU {
		B = eU
		C = au
		D = BU
		E = c
		goto e
	}
	jH = 0
	hi = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[237])))
	adE = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[49])))
	adF = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[1])))
	adG = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[238])))
	a9 = Fn3067(m, hi+724192, jH, adD, jH, adE, adF, adG)
	a = m.M
	if a9 == jH {
		B = eU
		C = au
		D = jH
		E = c
		goto e
	}
	adH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	lE = 0
	adI = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[239])))
	BW = m.Env.PyObject_CallObject(m, adJ, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+56)) = BW
	if BW != 0 {
		goto hV
	}
	BX = eU
	BY = au
	BZ = lE
	B0 = c
	B1 = a9
	goto hU
hW:
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = au
	adK = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	*(*int32)(unsafe.Add(a, uint32(adK)+8)) = B3
	adL = m.G2
	*(*int32)(unsafe.Add(a, uint32(a9)+72)) = adL + 1677
	hj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hj + 1
	if hj == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hj
	if hj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aE:
	adM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	adN = m.G11
	adO = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(adO)+uint32(_consts[196])))
	if adM != adN {
		goto lh
	}
	adP = m.Env.PyDict_SetItem(m, c, B4, a9)
	a = m.M
	B5 = adP
li:
	B6 = 0
	if B6 <= B5 {
		goto lj
	}
	u = 419
	v = B6
	w = 0
	x = c
	y = a9
	goto d
lh:
	adQ = m.Env.PyObject_SetItem(m, c, B4, a9)
	a = m.M
	B5 = adQ
	goto li
lj:
	B7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < B7 {
		goto fd
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = B8
	if B8 != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
fd:
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		S = 459
		T = c
		goto g
	}
	B9 = 0
	Ca = 459
	Cb = m.G1
	adR = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[63])))
	adS = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[192])))
	adT = m.Env.PyDict_SetItem(m, cs, adR, adS)
	a = m.M
	if adT < B9 {
		b7 = Ca
		b8 = B9
		b9 = cs
		ca = c
		goto r
	}
	jI = 0
	hk = m.G1
	adU = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[240])))
	adV = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[49])))
	adW = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[1])))
	adX = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[241])))
	eV = Fn3067(m, hk+724208, jI, adU, jI, adV, adW, adX)
	a = m.M
	if eV == jI {
		b7 = Ca
		b8 = jI
		b9 = cs
		ca = c
		goto r
	}
	adY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+76)) = cs
	hl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hl {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hl + 1
	if hl == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hl
	if hl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aF:
	lF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lF
	adZ = m.G1
	ad0 = *(*int32)(unsafe.Add(a, uint32(adZ)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV
	eW = Fn3071(m, ad0, b+52, -2147483647, lF)
	a = m.M
	Cc = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Cc {
		goto fe
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Cd
	if Cd != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
fe:
	if eW == 0 {
		q = 459
		r = 0
		s = lF
		t = c
		goto c
	}
	ad1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad2 = m.G11
	ad3 = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[220])))
	if ad1 != ad2 {
		goto lk
	}
	ad4 = m.Env.PyDict_SetItem(m, c, Ce, eW)
	a = m.M
	Cf = ad4
ll:
	Cg = 0
	if Cg <= Cf {
		goto lm
	}
	u = 459
	v = Cg
	w = 0
	x = c
	y = eW
	goto d
lk:
	ad5 = m.Env.PyObject_SetItem(m, c, Ce, eW)
	a = m.M
	Cf = ad5
	goto ll
lm:
	Ch = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Ch {
		goto ff
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Ci
	if Ci != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
ff:
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct == 0 {
		S = 466
		T = c
		goto g
	}
	Cj = 0
	Ck = 466
	Cl = m.G1
	ad6 = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[63])))
	ad7 = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[192])))
	ad8 = m.Env.PyDict_SetItem(m, ct, ad6, ad7)
	a = m.M
	if ad8 < Cj {
		B = Ck
		C = ct
		D = Cj
		E = c
		goto e
	}
	jJ = 0
	hm = m.G1
	ad9 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[242])))
	aea = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[49])))
	aeb = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[1])))
	aec = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[243])))
	eX = Fn3067(m, hm+724224, jJ, ad9, jJ, aea, aeb, aec)
	a = m.M
	if eX == jJ {
		aC = Ck
		aD = ct
		aE = jJ
		aF = c
		goto i
	}
	aed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+76)) = ct
	hn = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hn {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = hn + 1
	if hn == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = hn
	if hn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aG:
	lG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lG
	aee = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	eY = Fn3071(m, aef, b+52, -2147483647, lG)
	a = m.M
	Cm = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Cm {
		goto fg
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Cn
	if Cn != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
fg:
	if eY == 0 {
		q = 466
		r = 0
		s = lG
		t = c
		goto c
	}
	aeg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aeh = m.G11
	aei = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[235])))
	if aeg != aeh {
		goto ln
	}
	aej = m.Env.PyDict_SetItem(m, c, Co, eY)
	a = m.M
	Cp = aej
lo:
	Cq = 0
	if Cq <= Cp {
		goto lp
	}
	u = 466
	v = Cq
	w = 0
	x = c
	y = eY
	goto d
ln:
	aek = m.Env.PyObject_SetItem(m, c, Co, eY)
	a = m.M
	Cp = aek
	goto lo
lp:
	Cr = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < Cr {
		goto fh
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Cs
	if Cs != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
fh:
	lH = 471
	dR = m.Env.PyDict_New(m)
	a = m.M
	if dR == 0 {
		S = lH
		T = c
		goto g
	}
	Ct = m.G1
	ael = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[63])))
	aem = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[192])))
	aen = m.Env.PyDict_SetItem(m, dR, ael, aem)
	a = m.M
	if aen < 0 {
		goto di
	}
	ho = m.G1
	lI = 0
	aeo = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[244])))
	aep = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[49])))
	aeq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[1])))
	aer = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[245])))
	eZ = Fn3067(m, ho+724240, lI, aeo, lI, aep, aeq, aer)
	a = m.M
	if eZ == lI {
		goto di
	}
	aes = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+76)) = dR
	hp = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < hp {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = hp + 1
	if hp == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = hp
	if hp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aH:
	Cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cu
	aet = m.G1
	aeu = *(*int32)(unsafe.Add(a, uint32(aet)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ
	e0 = Fn3071(m, aeu, b+52, -2147483647, Cu)
	a = m.M
	Cv = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Cv {
		goto fi
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Cw
	if Cw != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
fi:
	if e0 == 0 {
		S = lH
		T = c
		goto g
	}
	aev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aew = m.G11
	aex = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(aex)+uint32(_consts[246])))
	if aev != aew {
		goto lq
	}
	aey = m.Env.PyDict_SetItem(m, c, Cx, e0)
	a = m.M
	Cy = aey
lr:
	Cz = 0
	if Cz <= Cy {
		goto ls
	}
	u = 471
	v = Cz
	w = 0
	x = c
	y = e0
	goto d
lq:
	aez = m.Env.PyObject_SetItem(m, c, Cx, e0)
	a = m.M
	Cy = aez
	goto lr
ls:
	CA = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < CA {
		goto fj
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = CB
	if CB != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
fj:
	cu = m.Env.PyDict_New(m)
	a = m.M
	if cu == 0 {
		S = 478
		T = c
		goto g
	}
	CC = 0
	CD = 478
	CE = m.G1
	aeA = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[63])))
	aeB = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[247])))
	aeC = m.Env.PyDict_SetItem(m, cu, aeA, aeB)
	a = m.M
	if aeC < CC {
		b7 = CD
		b8 = CC
		b9 = cu
		ca = c
		goto r
	}
	jK = 0
	hq = m.G1
	aeD = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[248])))
	aeE = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[49])))
	aeF = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[1])))
	aeG = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[249])))
	e1 = Fn3067(m, hq+724256, jK, aeD, jK, aeE, aeF, aeG)
	a = m.M
	if e1 == jK {
		b7 = CD
		b8 = jK
		b9 = cu
		ca = c
		goto r
	}
	aeH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+76)) = cu
	hr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hr {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = hr + 1
	if hr == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = hr
	if hr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aI:
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lJ
	aeI = m.G1
	aeJ = *(*int32)(unsafe.Add(a, uint32(aeI)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	e2 = Fn3071(m, aeJ, b+52, -2147483647, lJ)
	a = m.M
	CF = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < CF {
		goto fk
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = CG
	if CG != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
fk:
	if e2 == 0 {
		q = 478
		r = 0
		s = lJ
		t = c
		goto c
	}
	aeK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aeL = m.G11
	aeM = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(aeM)+uint32(_consts[250])))
	if aeK != aeL {
		goto lt
	}
	aeN = m.Env.PyDict_SetItem(m, c, CH, e2)
	a = m.M
	CI = aeN
lu:
	CJ = 0
	if CJ <= CI {
		goto lv
	}
	u = 478
	v = CJ
	w = 0
	x = c
	y = e2
	goto d
lt:
	aeO = m.Env.PyObject_SetItem(m, c, CH, e2)
	a = m.M
	CI = aeO
	goto lu
lv:
	CK = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < CK {
		goto fl
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = CL
	if CL != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
fl:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		S = 486
		T = c
		goto g
	}
	CM = 0
	CN = 486
	CO = m.G1
	aeP = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[63])))
	aeQ = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[58])))
	aeR = m.Env.PyDict_SetItem(m, cv, aeP, aeQ)
	a = m.M
	if aeR < CM {
		B = CN
		C = cv
		D = CM
		E = c
		goto e
	}
	jL = 0
	hs = m.G1
	aeS = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[251])))
	aeT = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[49])))
	aeU = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[1])))
	aeV = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[252])))
	e3 = Fn3067(m, hs+724272, jL, aeS, jL, aeT, aeU, aeV)
	a = m.M
	if e3 == jL {
		aC = CN
		aD = cv
		aE = jL
		aF = c
		goto i
	}
	aeW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+76)) = cv
	ht = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ht {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ht + 1
	if ht == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ht
	if ht != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aJ:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lK
	aeX = m.G1
	aeY = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = Fn3071(m, aeY, b+52, -2147483647, lK)
	a = m.M
	CP = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < CP {
		goto fm
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = CQ
	if CQ != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
fm:
	if e4 == 0 {
		q = 486
		r = 0
		s = lK
		t = c
		goto c
	}
	aeZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae0 = m.G11
	ae1 = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(ae1)+uint32(_consts[253])))
	if aeZ != ae0 {
		goto lw
	}
	ae2 = m.Env.PyDict_SetItem(m, c, CR, e4)
	a = m.M
	CS = ae2
lx:
	CT = 0
	if CT <= CS {
		goto ly
	}
	u = 486
	v = CT
	w = 0
	x = c
	y = e4
	goto d
lw:
	ae3 = m.Env.PyObject_SetItem(m, c, CR, e4)
	a = m.M
	CS = ae3
	goto lx
ly:
	CU = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < CU {
		goto fn
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = CV
	if CV != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
fn:
	lL = 493
	dS = m.Env.PyDict_New(m)
	a = m.M
	if dS == 0 {
		S = lL
		T = c
		goto g
	}
	CW = m.G1
	ae4 = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[63])))
	ae5 = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[51])))
	ae6 = m.Env.PyDict_SetItem(m, dS, ae4, ae5)
	a = m.M
	if ae6 < 0 {
		goto dj
	}
	hu = m.G1
	lM = 0
	ae7 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[254])))
	ae8 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[49])))
	ae9 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[1])))
	afa = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[255])))
	e5 = Fn3067(m, hu+724288, lM, ae7, lM, ae8, ae9, afa)
	a = m.M
	if e5 == lM {
		goto dj
	}
	afb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+76)) = dS
	hv = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hv {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hv + 1
	if hv == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hv
	if hv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aK:
	CX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CX
	afc = m.G1
	afd = *(*int32)(unsafe.Add(a, uint32(afc)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e5
	e6 = Fn3071(m, afd, b+52, -2147483647, CX)
	a = m.M
	CY = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < CY {
		goto fo
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = CZ
	if CZ != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
fo:
	if e6 == 0 {
		S = lL
		T = c
		goto g
	}
	afe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aff = m.G11
	afg = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(afg)+uint32(_consts[256])))
	if afe != aff {
		goto lz
	}
	afh = m.Env.PyDict_SetItem(m, c, C0, e6)
	a = m.M
	C1 = afh
lA:
	C2 = 0
	if C2 <= C1 {
		goto lB
	}
	u = 493
	v = C2
	w = 0
	x = c
	y = e6
	goto d
lz:
	afi = m.Env.PyObject_SetItem(m, c, C0, e6)
	a = m.M
	C1 = afi
	goto lA
lB:
	C3 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < C3 {
		goto fp
	}
	C4 = C3 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = C4
	if C4 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
fp:
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		S = 500
		T = c
		goto g
	}
	C5 = 0
	C6 = 500
	C7 = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[63])))
	afk = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[193])))
	afl = m.Env.PyDict_SetItem(m, cw, afj, afk)
	a = m.M
	if afl < C5 {
		b7 = C6
		b8 = C5
		b9 = cw
		ca = c
		goto r
	}
	jM = 0
	hw = m.G1
	afm = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[257])))
	afn = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[49])))
	afo = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[1])))
	afp = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[258])))
	e7 = Fn3067(m, hw+724304, jM, afm, jM, afn, afo, afp)
	a = m.M
	if e7 == jM {
		b7 = C6
		b8 = jM
		b9 = cw
		ca = c
		goto r
	}
	afq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+76)) = cw
	hx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = hx + 1
	if hx == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = hx
	if hx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aL:
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lN
	afr = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	e8 = Fn3071(m, afs, b+52, -2147483647, lN)
	a = m.M
	C8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < C8 {
		goto fq
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = C9
	if C9 != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
fq:
	if e8 == 0 {
		q = 500
		r = 0
		s = lN
		t = c
		goto c
	}
	aft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afu = m.G11
	afv = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(afv)+uint32(_consts[190])))
	if aft != afu {
		goto lC
	}
	afw = m.Env.PyDict_SetItem(m, c, Da, e8)
	a = m.M
	Db = afw
lD:
	Dc = 0
	if Dc <= Db {
		goto lE
	}
	u = 500
	v = Dc
	w = 0
	x = c
	y = e8
	goto d
lC:
	afx = m.Env.PyObject_SetItem(m, c, Da, e8)
	a = m.M
	Db = afx
	goto lD
lE:
	Dd = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Dd {
		goto fr
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = De
	if De != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
fr:
	dT = m.Env.PyDict_New(m)
	a = m.M
	if dT == 0 {
		S = 505
		T = c
		goto g
	}
	Df = m.G1
	afy = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[63])))
	afz = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[99])))
	afA = m.Env.PyDict_SetItem(m, dT, afy, afz)
	a = m.M
	if afA < 0 {
		goto dk
	}
	hy = m.G1
	lO = 0
	afB = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[259])))
	afC = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[49])))
	afD = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[1])))
	afE = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[260])))
	cx = Fn3067(m, hy+724320, lO, afB, lO, afC, afD, afE)
	a = m.M
	if cx == lO {
		goto dk
	}
	afF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = dT
	hz = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < hz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = hz + 1
	if hz == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = hz
	if hz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aM:
	afG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afH = m.G11
	afI = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(afI)+uint32(_consts[261])))
	if afG != afH {
		goto lF
	}
	afJ = m.Env.PyDict_SetItem(m, c, Dg, cx)
	a = m.M
	Dh = afJ
lG:
	Di = 0
	if Di <= Dh {
		goto lH
	}
	q = 505
	r = Di
	s = cx
	t = c
	goto c
lF:
	afK = m.Env.PyObject_SetItem(m, c, Dg, cx)
	a = m.M
	Dh = afK
	goto lG
lH:
	Dj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Dj {
		goto fs
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Dk
	if Dk != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
fs:
	Dl = 539
	dU = m.Env.PyDict_New(m)
	a = m.M
	if dU == 0 {
		S = Dl
		T = c
		goto g
	}
	Dm = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[63])))
	afM = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[22])))
	afN = m.Env.PyDict_SetItem(m, dU, afL, afM)
	a = m.M
	if afN < 0 {
		goto dl
	}
	hA = m.G1
	lP = 0
	afO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[262])))
	afP = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[49])))
	afQ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	afR = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[263])))
	cy = Fn3067(m, hA+724336, lP, afO, lP, afP, afQ, afR)
	a = m.M
	if cy == lP {
		goto dl
	}
	afS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = dU
	hB = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hB + 1
	if hB == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hB
	if hB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
aN:
	afT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afU = m.G11
	afV = m.G1
	Dn = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[264])))
	if afT != afU {
		goto lI
	}
	afW = m.Env.PyDict_SetItem(m, c, Dn, cy)
	a = m.M
	Do = afW
lJ:
	Dp = 0
	if Dp <= Do {
		goto lK
	}
	u = 539
	v = Dp
	w = 0
	x = c
	y = cy
	goto d
lI:
	afX = m.Env.PyObject_SetItem(m, c, Dn, cy)
	a = m.M
	Do = afX
	goto lJ
lK:
	Dq = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < Dq {
		goto ft
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = Dr
	if Dr != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ft:
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		S = 598
		T = c
		goto g
	}
	Ds = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[200])))
	afZ = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[64])))
	af0 = m.Env.PyDict_SetItem(m, cz, afY, afZ)
	a = m.M
	if af0 < 0 {
		goto ag
	}
	Dt = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[63])))
	af2 = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[58])))
	af3 = m.Env.PyDict_SetItem(m, cz, af1, af2)
	a = m.M
	if af3 < 0 {
		goto ag
	}
	hC = m.G1
	lQ = 0
	af4 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[265])))
	af5 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[49])))
	af6 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[1])))
	af7 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[266])))
	cA = Fn3067(m, hC+724352, lQ, af4, lQ, af5, af6, af7)
	a = m.M
	if cA == lQ {
		goto ag
	}
	af8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = cz
	hD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = hD + 1
	if hD == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = hD
	if hD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aO:
	af9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aga = m.G11
	agb = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[203])))
	if af9 != aga {
		goto lL
	}
	agc = m.Env.PyDict_SetItem(m, c, Du, cA)
	a = m.M
	Dv = agc
lM:
	Dw = 0
	if Dw <= Dv {
		goto lN
	}
	q = 598
	r = Dw
	s = cA
	t = c
	goto c
lL:
	agd = m.Env.PyObject_SetItem(m, c, Du, cA)
	a = m.M
	Dv = agd
	goto lM
lN:
	Dx = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Dx {
		goto fu
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = Dy
	if Dy != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
fu:
	Dz = 605
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		S = Dz
		T = c
		goto g
	}
	DA = m.G1
	age = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[200])))
	agf = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[64])))
	agg = m.Env.PyDict_SetItem(m, cB, age, agf)
	a = m.M
	if agg < 0 {
		goto ah
	}
	DB = m.G1
	agh = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[63])))
	agi = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[58])))
	agj = m.Env.PyDict_SetItem(m, cB, agh, agi)
	a = m.M
	if agj < 0 {
		goto ah
	}
	hE = m.G1
	lR = 0
	agk = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[267])))
	agl = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[49])))
	agm = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[1])))
	agn = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[268])))
	cC = Fn3067(m, hE+724368, lR, agk, lR, agl, agm, agn)
	a = m.M
	if cC == lR {
		goto ah
	}
	ago = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = cB
	hF = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hF {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hF + 1
	if hF == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hF
	if hF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aP:
	agp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agq = m.G11
	agr = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(agr)+uint32(_consts[79])))
	if agp != agq {
		goto lO
	}
	ags = m.Env.PyDict_SetItem(m, c, DC, cC)
	a = m.M
	DD = ags
lP:
	DE = 0
	if DE <= DD {
		goto lQ
	}
	u = 605
	v = DE
	w = 0
	x = c
	y = cC
	goto d
lO:
	agt = m.Env.PyObject_SetItem(m, c, DC, cC)
	a = m.M
	DD = agt
	goto lP
lQ:
	DF = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < DF {
		goto fv
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = DG
	if DG != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
fv:
	dV = m.Env.PyDict_New(m)
	a = m.M
	if dV == 0 {
		S = 634
		T = c
		goto g
	}
	DH = m.G1
	agu = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[63])))
	agv = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[99])))
	agw = m.Env.PyDict_SetItem(m, dV, agu, agv)
	a = m.M
	if agw < 0 {
		goto dm
	}
	hG = m.G1
	lS = 0
	agx = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[269])))
	agy = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[49])))
	agz = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[1])))
	agA = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[270])))
	cD = Fn3067(m, hG+724384, lS, agx, lS, agy, agz, agA)
	a = m.M
	if cD == lS {
		goto dm
	}
	agB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+76)) = dV
	hH = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < hH {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = hH + 1
	if hH == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = hH
	if hH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
aQ:
	agC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agD = m.G11
	agE = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[76])))
	if agC != agD {
		goto lR
	}
	agF = m.Env.PyDict_SetItem(m, c, DI, cD)
	a = m.M
	DJ = agF
lS:
	DK = 0
	if DK <= DJ {
		goto lT
	}
	q = 634
	r = DK
	s = cD
	t = c
	goto c
lR:
	agG = m.Env.PyObject_SetItem(m, c, DI, cD)
	a = m.M
	DJ = agG
	goto lS
lT:
	DL = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < DL {
		goto fw
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = DM
	if DM != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
fw:
	DN = 639
	dW = m.Env.PyDict_New(m)
	a = m.M
	if dW == 0 {
		S = DN
		T = c
		goto g
	}
	DO = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[63])))
	agI = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[99])))
	agJ = m.Env.PyDict_SetItem(m, dW, agH, agI)
	a = m.M
	if agJ < 0 {
		goto dn
	}
	hI = m.G1
	lT = 0
	agK = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[271])))
	agL = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[49])))
	agM = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[1])))
	agN = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[272])))
	cE = Fn3067(m, hI+724400, lT, agK, lT, agL, agM, agN)
	a = m.M
	if cE == lT {
		goto dn
	}
	agO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+76)) = dW
	hJ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < hJ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = hJ + 1
	if hJ == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = hJ
	if hJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aR:
	agP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agQ = m.G11
	agR = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(agR)+uint32(_consts[210])))
	if agP != agQ {
		goto lU
	}
	agS = m.Env.PyDict_SetItem(m, c, DP, cE)
	a = m.M
	DQ = agS
lV:
	DR = 0
	if DR <= DQ {
		goto lW
	}
	u = 639
	v = DR
	w = 0
	x = c
	y = cE
	goto d
lU:
	agT = m.Env.PyObject_SetItem(m, c, DP, cE)
	a = m.M
	DQ = agT
	goto lV
lW:
	DS = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < DS {
		goto fx
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = DT
	if DT != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
fx:
	dX = m.Env.PyDict_New(m)
	a = m.M
	if dX == 0 {
		S = 645
		T = c
		goto g
	}
	DU = m.G1
	agU = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[63])))
	agV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[99])))
	agW = m.Env.PyDict_SetItem(m, dX, agU, agV)
	a = m.M
	if agW < 0 {
		goto do
	}
	hK = m.G1
	lU = 0
	agX = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[273])))
	agY = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[49])))
	agZ = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[1])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[274])))
	cF = Fn3067(m, hK+724416, lU, agX, lU, agY, agZ, ag0)
	a = m.M
	if cF == lU {
		goto do
	}
	ag1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+76)) = dX
	hL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < hL {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = hL + 1
	if hL == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = hL
	if hL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
aS:
	ag2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag3 = m.G11
	ag4 = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(ag4)+uint32(_consts[213])))
	if ag2 != ag3 {
		goto lX
	}
	ag5 = m.Env.PyDict_SetItem(m, c, DV, cF)
	a = m.M
	DW = ag5
lY:
	DX = 0
	if DX <= DW {
		goto lZ
	}
	q = 645
	r = DX
	s = cF
	t = c
	goto c
lX:
	ag6 = m.Env.PyObject_SetItem(m, c, DV, cF)
	a = m.M
	DW = ag6
	goto lY
lZ:
	DY = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < DY {
		goto fy
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = DZ
	if DZ != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
fy:
	D0 = 652
	dY = m.Env.PyDict_New(m)
	a = m.M
	if dY == 0 {
		fg = D0
		fh = c
		goto z
	}
	D1 = m.G1
	ag7 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[63])))
	ag8 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[180])))
	ag9 = m.Env.PyDict_SetItem(m, dY, ag7, ag8)
	a = m.M
	if ag9 < 0 {
		goto dp
	}
	hM = m.G1
	lV = 0
	aha = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[275])))
	ahb = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[49])))
	ahc = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[1])))
	ahd = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[276])))
	cG = Fn3067(m, hM+724432, lV, aha, lV, ahb, ahc, ahd)
	a = m.M
	if cG == lV {
		goto dp
	}
	ahe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+76)) = dY
	hN = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < hN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = hN + 1
	if hN == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = hN
	if hN != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aT:
	ahf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahg = m.G11
	ahh = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[232])))
	if ahf != ahg {
		goto l0
	}
	ahi = m.Env.PyDict_SetItem(m, c, D2, cG)
	a = m.M
	D3 = ahi
l1:
	D4 = 0
	if D4 <= D3 {
		goto l2
	}
	u = 652
	v = D4
	w = 0
	x = c
	y = cG
	goto d
l0:
	ahj = m.Env.PyObject_SetItem(m, c, D2, cG)
	a = m.M
	D3 = ahj
	goto l1
l2:
	D5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < D5 {
		goto fz
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = D6
	if D6 != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
fz:
	D7 = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[4])))
	ahl = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[233])))
	D8 = 0
	ahm = m.G8
	e9 = Fn3068(m, ahm, ahl, ahk, c, D8)
	a = m.M
	if e9 == 0 {
		q = 395
		r = D8
		s = 0
		t = c
		goto c
	}
	ahn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	D9 = 0
	Ea = m.G1
	aho = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[1])))
	ahp = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[233])))
	ahq = m.Env.PyDict_SetItem(m, aho, ahp, e9)
	a = m.M
	if !(D9 <= ahq) {
		u = 395
		v = D9
		w = 0
		x = c
		y = e9
		goto d
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Eb {
		goto fA
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Ec
	if Ec != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
fA:
	Ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Ed {
		goto fB
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Ee
	if Ee != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fB:
	lW = 0
	jN = m.G1
	ahr = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[4])))
	Ef = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[277])))
	ahs = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[49])))
	aht = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[278])))
	z = Fn3066(m, lW, ahr, Ef, Ef, lW, ahs, aht)
	a = m.M
	if z == 0 {
		e = 1
		f = 656
		goto a
	}
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ == 0 {
		q = 677
		r = lW
		s = 0
		t = z
		goto c
	}
	Eg = m.G1
	ahu = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[63])))
	ahv = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[99])))
	ahw = m.Env.PyDict_SetItem(m, dZ, ahu, ahv)
	a = m.M
	if ahw < 0 {
		goto dq
	}
	hO = m.G1
	lX = 0
	ahx = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[279])))
	ahy = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[49])))
	ahz = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	ahA = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[280])))
	cH = Fn3067(m, hO+724448, lX, ahx, lX, ahy, ahz, ahA)
	a = m.M
	if cH == lX {
		goto dq
	}
	ahB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = dZ
	hP = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hP + 1
	if hP == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hP
	if hP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aU:
	ahC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ahD = m.G11
	ahE = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(ahE)+uint32(_consts[196])))
	if ahC != ahD {
		goto l3
	}
	ahF = m.Env.PyDict_SetItem(m, z, Eh, cH)
	a = m.M
	Ei = ahF
l4:
	Ej = 0
	if Ej <= Ei {
		goto l5
	}
	q = 677
	r = Ej
	s = cH
	t = z
	goto c
l3:
	ahG = m.Env.PyObject_SetItem(m, z, Eh, cH)
	a = m.M
	Ei = ahG
	goto l4
l5:
	Ek = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Ek {
		goto fC
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = El
	if El != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
fC:
	Em = 681
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		fg = Em
		fh = z
		goto z
	}
	En = m.G1
	ahH = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[191])))
	ahI = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[97])))
	ahJ = m.Env.PyDict_SetItem(m, bz, ahH, ahI)
	a = m.M
	if ahJ < 0 {
		goto D
	}
	Eo = m.G1
	ahK = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[200])))
	ahL = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[192])))
	ahM = m.Env.PyDict_SetItem(m, bz, ahK, ahL)
	a = m.M
	if ahM < 0 {
		goto D
	}
	Ep = m.G1
	ahN = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[281])))
	ahO = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[282])))
	ahP = m.Env.PyDict_SetItem(m, bz, ahN, ahO)
	a = m.M
	if ahP < 0 {
		goto D
	}
	Eq = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[283])))
	ahR = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[282])))
	ahS = m.Env.PyDict_SetItem(m, bz, ahQ, ahR)
	a = m.M
	if ahS < 0 {
		goto D
	}
	Er = m.G1
	ahT = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[63])))
	ahU = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[99])))
	ahV = m.Env.PyDict_SetItem(m, bz, ahT, ahU)
	a = m.M
	if ahV < 0 {
		goto D
	}
	hQ = m.G1
	lY = 0
	ahW = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[284])))
	ahX = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[49])))
	ahY = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[1])))
	ahZ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[285])))
	b0 = Fn3067(m, hQ+724464, lY, ahW, lY, ahX, ahY, ahZ)
	a = m.M
	if b0 == lY {
		goto D
	}
	ah0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	ah1 = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(ah1)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b0)+64)) = lZ
	Es = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Es {
		goto l6
	}
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Es + 1
l6:
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = bz
	hR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hR {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hR + 1
	if hR == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hR
	if hR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aV:
	ah2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ah3 = m.G11
	ah4 = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(ah4)+uint32(_consts[287])))
	if ah2 != ah3 {
		goto l7
	}
	ah5 = m.Env.PyDict_SetItem(m, z, Et, b0)
	a = m.M
	Eu = ah5
l8:
	Ev = 0
	if Ev <= Eu {
		goto l9
	}
	u = 681
	v = Ev
	w = 0
	x = z
	y = b0
	goto d
l7:
	ah6 = m.Env.PyObject_SetItem(m, z, Et, b0)
	a = m.M
	Eu = ah6
	goto l8
l9:
	Ew = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < Ew {
		goto fD
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = Ex
	if Ex != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
fD:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		fg = 707
		fh = z
		goto z
	}
	Ey = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[191])))
	ah8 = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[97])))
	ah9 = m.Env.PyDict_SetItem(m, b1, ah7, ah8)
	a = m.M
	if ah9 < 0 {
		goto P
	}
	Ez = m.G1
	aia = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[288])))
	aib = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[289])))
	aic = m.Env.PyDict_SetItem(m, b1, aia, aib)
	a = m.M
	if aic < 0 {
		goto P
	}
	EA = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[63])))
	aie = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[99])))
	aif = m.Env.PyDict_SetItem(m, b1, aid, aie)
	a = m.M
	if aif < 0 {
		goto P
	}
	hS = m.G1
	l1 = 0
	aig = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[290])))
	aih = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[49])))
	aii = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	aij = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[291])))
	cI = Fn3067(m, hS+724480, l1, aig, l1, aih, aii, aij)
	a = m.M
	if cI == l1 {
		goto P
	}
	aik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+76)) = b1
	hT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hT + 1
	if hT == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hT
	if hT != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aW:
	ail = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aim = m.G11
	ain = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(ain)+uint32(_consts[292])))
	if ail != aim {
		goto ma
	}
	aio = m.Env.PyDict_SetItem(m, z, EB, cI)
	a = m.M
	EC = aio
mb:
	ED = 0
	if ED <= EC {
		goto mc
	}
	q = 707
	r = ED
	s = cI
	t = z
	goto c
ma:
	aip = m.Env.PyObject_SetItem(m, z, EB, cI)
	a = m.M
	EC = aip
	goto mb
mc:
	EE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < EE {
		goto fE
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = EF
	if EF != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
fE:
	EG = 722
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 == 0 {
		fg = EG
		fh = z
		goto z
	}
	EH = m.G1
	aiq = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[63])))
	air = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[99])))
	ais = m.Env.PyDict_SetItem(m, d0, aiq, air)
	a = m.M
	if ais < 0 {
		goto dr
	}
	hU = m.G1
	l2 = 0
	ait = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[293])))
	aiu = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[49])))
	aiv = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[1])))
	aiw = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[294])))
	cJ = Fn3067(m, hU+724496, l2, ait, l2, aiu, aiv, aiw)
	a = m.M
	if cJ == l2 {
		goto dr
	}
	aix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = d0
	hV = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < hV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = hV + 1
	if hV == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = hV
	if hV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aX:
	aiy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aiz = m.G11
	aiA = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[213])))
	if aiy != aiz {
		goto md
	}
	aiB = m.Env.PyDict_SetItem(m, z, EI, cJ)
	a = m.M
	EJ = aiB
me:
	EK = 0
	if EK <= EJ {
		goto mf
	}
	u = 722
	v = EK
	w = 0
	x = z
	y = cJ
	goto d
md:
	aiC = m.Env.PyObject_SetItem(m, z, EI, cJ)
	a = m.M
	EJ = aiC
	goto me
mf:
	EL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < EL {
		goto fF
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = EM
	if EM != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
fF:
	d1 = m.Env.PyDict_New(m)
	a = m.M
	if d1 == 0 {
		fg = 725
		fh = z
		goto z
	}
	EN = m.G1
	aiD = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[63])))
	aiE = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[99])))
	aiF = m.Env.PyDict_SetItem(m, d1, aiD, aiE)
	a = m.M
	if aiF < 0 {
		goto ds
	}
	hW = m.G1
	l3 = 0
	aiG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[295])))
	aiH = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[49])))
	aiI = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[1])))
	aiJ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[296])))
	cK = Fn3067(m, hW+724512, l3, aiG, l3, aiH, aiI, aiJ)
	a = m.M
	if cK == l3 {
		goto ds
	}
	aiK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+76)) = d1
	hX = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hX {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hX + 1
	if hX == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hX
	if hX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aY:
	aiL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aiM = m.G11
	aiN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[210])))
	if aiL != aiM {
		goto mg
	}
	aiO = m.Env.PyDict_SetItem(m, z, EO, cK)
	a = m.M
	EP = aiO
mh:
	EQ = 0
	if EQ <= EP {
		goto mi
	}
	q = 725
	r = EQ
	s = cK
	t = z
	goto c
mg:
	aiP = m.Env.PyObject_SetItem(m, z, EO, cK)
	a = m.M
	EP = aiP
	goto mh
mi:
	ER = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ER {
		goto fG
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ES
	if ES != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
fG:
	ET = 728
	d2 = m.Env.PyDict_New(m)
	a = m.M
	if d2 == 0 {
		fg = ET
		fh = z
		goto z
	}
	EU = m.G1
	aiQ = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[63])))
	aiR = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[180])))
	aiS = m.Env.PyDict_SetItem(m, d2, aiQ, aiR)
	a = m.M
	if aiS < 0 {
		goto dt
	}
	hY = m.G1
	l4 = 0
	aiT = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[297])))
	aiU = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[49])))
	aiV = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[1])))
	aiW = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[298])))
	cL = Fn3067(m, hY+724528, l4, aiT, l4, aiU, aiV, aiW)
	a = m.M
	if cL == l4 {
		goto dt
	}
	aiX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+76)) = d2
	hZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hZ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hZ + 1
	if hZ == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hZ
	if hZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aZ:
	aiY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aiZ = m.G11
	ai0 = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[232])))
	if aiY != aiZ {
		goto mj
	}
	ai1 = m.Env.PyDict_SetItem(m, z, EV, cL)
	a = m.M
	EW = ai1
mk:
	EX = 0
	if EX <= EW {
		goto ml
	}
	u = 728
	v = EX
	w = 0
	x = z
	y = cL
	goto d
mj:
	ai2 = m.Env.PyObject_SetItem(m, z, EV, cL)
	a = m.M
	EW = ai2
	goto mk
ml:
	EY = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < EY {
		goto fH
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = EZ
	if EZ != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
fH:
	E0 = m.G1
	ai3 = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[4])))
	ai4 = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[277])))
	E1 = 0
	ai5 = m.G8
	fa = Fn3068(m, ai5, ai4, ai3, z, E1)
	a = m.M
	if fa == 0 {
		q = 656
		r = E1
		s = 0
		t = z
		goto c
	}
	ai6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
	a = m.M
	E2 = 0
	E3 = m.G1
	ai7 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[1])))
	ai8 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[277])))
	ai9 = m.Env.PyDict_SetItem(m, ai7, ai8, fa)
	a = m.M
	if !(E2 <= ai9) {
		u = 656
		v = E2
		w = 0
		x = z
		y = fa
		goto d
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < E4 {
		goto fI
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = E5
	if E5 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
fI:
	E6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < E6 {
		goto fJ
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = E7
	if E7 != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
fJ:
	aja = m.G1
	ajb = *(*int32)(unsafe.Add(a, uint32(aja)+uint32(_consts[277])))
	gi = Fn3063(m, ajb)
	a = m.M
	if gi == 0 {
		e = 1
		f = 732
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gi
	aZ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aZ == 0 {
		fg = 732
		fh = gi
		goto z
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < E8 {
		goto fK
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = E9
	if E9 != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
fK:
	Fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Fa {
		goto mm
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Fa + 1
mm:
	l5 = 732
	al = Fn3064(m, aZ)
	a = m.M
	if al == 0 {
		KV = l5
		mX = aZ
		goto b2
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Fb {
		goto fL
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Fc
	if Fc != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
fL:
	aA = Fn3065(m, 0, al)
	a = m.M
	if aA == 0 {
		Fd = 0
		u = l5
		v = Fd
		w = al
		x = Fd
		y = aZ
		goto d
	}
	l6 = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[299])))
	ajc = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[49])))
	ajd = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[300])))
	V = Fn3066(m, aA, al, Fe, Fe, 0, ajc, ajd)
	a = m.M
	if V == 0 {
		u = l5
		v = 0
		w = al
		x = aA
		y = aZ
		goto d
	}
	if al == aZ {
		goto mn
	}
	Ff = 0
	aje = m.G1
	ajf = m.Env.PyDict_SetItemString(m, V, aje+84701, aZ)
	a = m.M
	if !(Ff <= ajf) {
		Kp = 732
		Kq = Ff
		Kr = aZ
		goto du
	}
mn:
	Fg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Fg {
		goto fM
	}
	Fh = Fg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Fh
	if Fh != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
fM:
	l7 = 0
	a3 = m.Env.PyList_New(m, l7)
	a = m.M
	if a3 == 0 {
		Fi = 0
		h = 732
		g = V
		i = Fi
		j = al
		k = l7
		l = aA
		n = Fi
		goto b
	}
	l8 = 747
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		j3 = l8
		j4 = l7
		goto Q
	}
	Fj = m.G1
	ajg = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[301])))
	ajh = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[302])))
	aji = m.Env.PyDict_SetItem(m, cM, ajg, ajh)
	a = m.M
	if aji < 0 {
		goto ai
	}
	Fk = m.G1
	ajj = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[303])))
	ajk = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[53])))
	ajl = m.Env.PyDict_SetItem(m, cM, ajj, ajk)
	a = m.M
	if ajl < 0 {
		goto ai
	}
	h0 = m.G1
	l9 = 0
	ajm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[304])))
	ajn = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[49])))
	ajo = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	ajp = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[305])))
	ba = Fn3067(m, h0+724544, l9, ajm, l9, ajn, ajo, ajp)
	a = m.M
	if ba == l9 {
		goto ai
	}
	ajq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	ajr = m.Env.PyList_Append(m, a3, ba)
	a = m.M
	ajs = m.G1
	ajt = *(*int32)(unsafe.Add(a, uint32(ajs)+uint32(_consts[239])))
	Fl = 0
	Fm = m.Env.PyObject_CallObject(m, ajt, Fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = Fm
	if Fm == Fl {
		goto aj
	}
	aju = m.G1
	ajv = *(*int32)(unsafe.Add(a, uint32(aju)+uint32(_consts[306])))
	LF = Fn3074(m, ajv)
	a = m.M
	if base.F64_ne(LF, float64(-1)) != 0 {
		goto mo
	}
	ajw = m.Env.PyErr_Occurred(m)
	a = m.M
	if ajw != 0 {
		goto aj
	}
mo:
	Fn = m.Env.PyFloat_FromDouble(m, LF)
	a = m.M
	if Fn == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = cM
	ajx = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	*(*int32)(unsafe.Add(a, uint32(ajx)+8)) = Fn
	ajy = m.G2
	*(*int32)(unsafe.Add(a, uint32(ba)+72)) = ajy + 1678
	h1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < h1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = h1 + 1
	if h1 == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = h1
	if h1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
a0:
	ajz = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ajA = m.G11
	ajB = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[196])))
	if ajz != ajA {
		goto mp
	}
	ajC = m.Env.PyDict_SetItem(m, V, Fo, ba)
	a = m.M
	Fp = ajC
mq:
	Fq = 0
	if Fq <= Fp {
		goto mr
	}
	h = l8
	g = V
	i = ba
	j = al
	k = Fq
	l = aA
	n = a3
	goto b
mp:
	ajD = m.Env.PyObject_SetItem(m, V, Fo, ba)
	a = m.M
	Fp = ajD
	goto mq
mr:
	Fr = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Fr {
		goto fN
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Fs
	if Fs != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
fN:
	ma = 757
	cN = m.Env.PyDict_New(m)
	a = m.M
	if cN == 0 {
		mH = ma
		goto ak
	}
	Ft = 0
	Fu = m.G1
	ajE = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[200])))
	ajF = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[64])))
	ajG = m.Env.PyDict_SetItem(m, cN, ajE, ajF)
	a = m.M
	if ajG < Ft {
		mG = Ft
		goto al
	}
	Fv = 0
	Fw = m.G1
	ajH = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[63])))
	ajI = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[58])))
	ajJ = m.Env.PyDict_SetItem(m, cN, ajH, ajI)
	a = m.M
	if ajJ < Fv {
		mG = Fv
		goto al
	}
	jO = 0
	h2 = m.G1
	ajK = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[307])))
	ajL = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[49])))
	ajM = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[1])))
	ajN = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[308])))
	cO = Fn3067(m, h2+724560, jO, ajK, jO, ajL, ajM, ajN)
	a = m.M
	if cO == jO {
		mG = jO
		goto al
	}
	ajO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+76)) = cN
	h3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < h3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = h3 + 1
	if h3 == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = h3
	if h3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a1:
	ajP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ajQ = m.G11
	ajR = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[203])))
	if ajP != ajQ {
		goto ms
	}
	ajS = m.Env.PyDict_SetItem(m, V, Fx, cO)
	a = m.M
	Fy = ajS
mt:
	if 0 <= Fy {
		goto mu
	}
	h = ma
	g = V
	i = 0
	j = al
	k = cO
	l = aA
	n = a3
	goto b
ms:
	ajT = m.Env.PyObject_SetItem(m, V, Fx, cO)
	a = m.M
	Fy = ajT
	goto mt
mu:
	Fz = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < Fz {
		goto fO
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = FA
	if FA != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
fO:
	jP = 790
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		mH = jP
		goto ak
	}
	FB = m.G1
	ajU = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[63])))
	ajV = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[99])))
	ajW = m.Env.PyDict_SetItem(m, cP, ajU, ajV)
	a = m.M
	if ajW < 0 {
		j3 = jP
		j4 = cP
		goto Q
	}
	h4 = m.G1
	mb = 0
	ajX = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[309])))
	ajY = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[49])))
	ajZ = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[1])))
	aj0 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[310])))
	cQ = Fn3067(m, h4+724576, mb, ajX, mb, ajY, ajZ, aj0)
	a = m.M
	if cQ == mb {
		j3 = jP
		j4 = cP
		goto Q
	}
	aj1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+76)) = cP
	h5 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < h5 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = h5 + 1
	if h5 == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = h5
	if h5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a2:
	aj2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aj3 = m.G11
	aj4 = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[210])))
	if aj2 != aj3 {
		goto mv
	}
	aj5 = m.Env.PyDict_SetItem(m, V, FC, cQ)
	a = m.M
	FD = aj5
mw:
	FE = 0
	if FE <= FD {
		goto mx
	}
	h = jP
	g = V
	i = cQ
	j = al
	k = FE
	l = aA
	n = a3
	goto b
mv:
	aj6 = m.Env.PyObject_SetItem(m, V, FC, cQ)
	a = m.M
	FD = aj6
	goto mw
mx:
	FF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < FF {
		goto fP
	}
	FG = FF + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = FG
	if FG != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
fP:
	mc = 796
	d3 = m.Env.PyDict_New(m)
	a = m.M
	if d3 == 0 {
		mH = mc
		goto ak
	}
	FH = 0
	FI = m.G1
	aj7 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[63])))
	aj8 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[180])))
	aj9 = m.Env.PyDict_SetItem(m, d3, aj7, aj8)
	a = m.M
	if aj9 < FH {
		Kn = FH
		goto dw
	}
	jQ = 0
	h6 = m.G1
	aka = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[311])))
	akb = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[49])))
	akc = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[1])))
	akd = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[312])))
	cR = Fn3067(m, h6+724592, jQ, aka, jQ, akb, akc, akd)
	a = m.M
	if cR == jQ {
		Kn = jQ
		goto dw
	}
	ake = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+76)) = d3
	h7 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < h7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = h7 + 1
	if h7 == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = h7
	if h7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
a3:
	akf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	akg = m.G11
	akh = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[232])))
	if akf != akg {
		goto my
	}
	aki = m.Env.PyDict_SetItem(m, V, FJ, cR)
	a = m.M
	FK = aki
mz:
	if 0 <= FK {
		goto mA
	}
	h = mc
	g = V
	i = 0
	j = al
	k = cR
	l = aA
	n = a3
	goto b
my:
	akj = m.Env.PyObject_SetItem(m, V, FJ, cR)
	a = m.M
	FK = akj
	goto mz
mA:
	FL = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < FL {
		goto fQ
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = FM
	if FM != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
fQ:
	FN = 0
	akk = m.G1
	akl = *(*int32)(unsafe.Add(a, uint32(akk)+uint32(_consts[299])))
	d4 = Fn3068(m, aA, akl, al, V, FN)
	a = m.M
	if d4 == 0 {
		j3 = 732
		j4 = FN
		goto Q
	}
	akm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	Fn3076(m, a3, d4)
	a = m.M
	FO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < FO {
		goto fR
	}
	FP = FO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = FP
	if FP != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
fR:
	FQ = m.G1
	akn = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[1])))
	ako = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[299])))
	akp = m.Env.PyDict_SetItem(m, akn, ako, d4)
	a = m.M
	if !(0 <= akp) {
		FR = 0
		h = 732
		g = V
		i = FR
		j = al
		k = d4
		l = aA
		n = FR
		goto b
	}
	FS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < FS {
		goto fS
	}
	FT = FS + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = FT
	if FT != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
fS:
	FU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < FU {
		goto fT
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = FV
	if FV != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
fT:
	FW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < FW {
		goto fU
	}
	FX = FW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = FX
	if FX != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
fU:
	FY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < FY {
		goto fV
	}
	FZ = FY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = FZ
	if FZ != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
fV:
	akq = m.G1
	akr = *(*int32)(unsafe.Add(a, uint32(akq)+uint32(_consts[277])))
	gj = Fn3063(m, akr)
	a = m.M
	if gj == 0 {
		e = 1
		f = 800
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gj
	a0 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a0 == 0 {
		i3 = 800
		i4 = 0
		i5 = gj
		goto bv
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < F0 {
		goto fW
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = F1
	if F1 != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
fW:
	F2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < F2 {
		goto mB
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = F2 + 1
mB:
	am = Fn3064(m, a0)
	a = m.M
	if am == 0 {
		KT = 800
		mW = a0
		goto b3
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < F3 {
		goto fX
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = F4
	if F4 != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
fX:
	F5 = 0
	aB = Fn3065(m, F5, am)
	a = m.M
	if aB == 0 {
		eb = 800
		ec = am
		ed = 0
		ee = F5
		ef = a0
		goto x
	}
	md = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[313])))
	aks = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[49])))
	akt = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[314])))
	F = Fn3066(m, aB, am, F6, F6, 0, aks, akt)
	a = m.M
	if F == 0 {
		aO = 800
		aP = am
		aQ = 0
		aR = aB
		aS = a0
		goto j
	}
	if am == a0 {
		goto mC
	}
	aku = m.G1
	akv = m.Env.PyDict_SetItemString(m, F, aku+84701, a0)
	a = m.M
	if akv < 0 {
		mF = a0
		goto am
	}
mC:
	F7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < F7 {
		goto fY
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = F8
	if F8 != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
fY:
	ah = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ah == 0 {
		mI = 800
		mJ = am
		mK = 0
		mL = aB
		mM = F
		goto aa
	}
	d5 = m.Env.PyDict_New(m)
	a = m.M
	if d5 == 0 {
		mF = ah
		goto am
	}
	F9 = m.G1
	akw = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[315])))
	akx = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[107])))
	aky = m.Env.PyDict_SetItem(m, d5, akw, akx)
	a = m.M
	if aky < 0 {
		goto dx
	}
	akz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	akA = m.G11
	akB = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(akB)+uint32(_consts[60])))
	if akz != akA {
		goto mD
	}
	akC = m.Env.PyDict_SetItem(m, F, Ga, d5)
	a = m.M
	Gb = akC
mE:
	if Gb < 0 {
		goto dx
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Gc {
		goto fZ
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = Gd
	if Gd != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
fZ:
	jR = 824
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		iH = jR
		goto H
	}
	Ge = m.G1
	akE = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[301])))
	akF = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[316])))
	akG = m.Env.PyDict_SetItem(m, bm, akE, akF)
	a = m.M
	if akG < 0 {
		goto I
	}
	Gf = m.G1
	akH = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[317])))
	akI = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[51])))
	akJ = m.Env.PyDict_SetItem(m, bm, akH, akI)
	a = m.M
	if akJ < 0 {
		goto I
	}
	Gg = m.G1
	akK = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[303])))
	akL = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[53])))
	akM = m.Env.PyDict_SetItem(m, bm, akK, akL)
	a = m.M
	if akM < 0 {
		goto I
	}
	Gh = m.G1
	akN = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[63])))
	akO = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[99])))
	akP = m.Env.PyDict_SetItem(m, bm, akN, akO)
	a = m.M
	if akP < 0 {
		goto I
	}
	h8 = m.G1
	me = 0
	akQ = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[318])))
	akR = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[49])))
	akS = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	akT = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[319])))
	a4 = Fn3067(m, h8+724608, me, akQ, me, akR, akS, akT)
	a = m.M
	if a4 == me {
		goto I
	}
	akU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	akV = m.Env.PyList_Append(m, ah, a4)
	a = m.M
	akW = m.G1
	akX = *(*int32)(unsafe.Add(a, uint32(akW)+uint32(_consts[239])))
	Gi = m.Env.PyObject_CallObject(m, akX, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+56)) = Gi
	if Gi != 0 {
		goto mF
	}
	h = jR
	g = am
	i = a4
	j = aB
	k = F
	l = ah
	n = bm
	goto b
mD:
	akD = m.Env.PyObject_SetItem(m, F, Ga, d5)
	a = m.M
	Gb = akD
	goto mE
mF:
	akY = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[306])))
	LG = Fn3074(m, akZ)
	a = m.M
	if base.F64_ne(LG, float64(-1)) != 0 {
		goto mG
	}
	ak0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak0 != 0 {
		goto dy
	}
mG:
	Gj = m.Env.PyFloat_FromDouble(m, LG)
	a = m.M
	if Gj == 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = bm
	ak1 = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	*(*int32)(unsafe.Add(a, uint32(ak1)+8)) = Gj
	ak2 = m.G2
	*(*int32)(unsafe.Add(a, uint32(a4)+72)) = ak2 + 1679
	h9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h9 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h9 + 1
	if h9 == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h9
	if h9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a4:
	ak3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak4 = m.G11
	ak5 = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(ak5)+uint32(_consts[196])))
	if ak3 != ak4 {
		goto mH
	}
	ak6 = m.Env.PyDict_SetItem(m, F, Gk, a4)
	a = m.M
	Gl = ak6
mI:
	if Gl < 0 {
		fd = jR
		fe = a4
		ff = ah
		goto A
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Gm {
		goto f0
	}
	Gn = Gm + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Gn
	if Gn != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
f0:
	mf = 845
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		iH = mf
		goto H
	}
	Go = m.G1
	ak8 = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[200])))
	ak9 = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[64])))
	ala = m.Env.PyDict_SetItem(m, cS, ak8, ak9)
	a = m.M
	if ala < 0 {
		goto an
	}
	Gp = m.G1
	alb = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[63])))
	alc = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[58])))
	ald = m.Env.PyDict_SetItem(m, cS, alb, alc)
	a = m.M
	if ald < 0 {
		goto an
	}
	ia = m.G1
	mg = 0
	ale = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[320])))
	alf = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[49])))
	alg = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[1])))
	alh = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[321])))
	cT = Fn3067(m, ia+724624, mg, ale, mg, alf, alg, alh)
	a = m.M
	if cT == mg {
		goto an
	}
	ali = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = cS
	ib = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ib {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ib + 1
	if ib == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ib
	if ib != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
a5:
	alj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	alk = m.G11
	all = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[203])))
	if alj != alk {
		goto mJ
	}
	alm = m.Env.PyDict_SetItem(m, F, Gq, cT)
	a = m.M
	Gr = alm
mK:
	if 0 <= Gr {
		goto mL
	}
	h = mf
	g = am
	i = 0
	j = aB
	k = F
	l = ah
	n = cT
	goto b
mH:
	ak7 = m.Env.PyObject_SetItem(m, F, Gk, a4)
	a = m.M
	Gl = ak7
	goto mI
mJ:
	aln = m.Env.PyObject_SetItem(m, F, Gq, cT)
	a = m.M
	Gr = aln
	goto mK
mL:
	Gs = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < Gs {
		goto f1
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = Gt
	if Gt != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
f1:
	mh = 881
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		iH = mh
		goto H
	}
	Gu = m.G1
	alo = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[200])))
	alp = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[64])))
	alq = m.Env.PyDict_SetItem(m, b2, alo, alp)
	a = m.M
	if alq < 0 {
		goto R
	}
	Gv = m.G1
	alr = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[322])))
	als = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[58])))
	alt = m.Env.PyDict_SetItem(m, b2, alr, als)
	a = m.M
	if alt < 0 {
		goto R
	}
	Gw = m.G1
	alu = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[63])))
	alv = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[58])))
	alw = m.Env.PyDict_SetItem(m, b2, alu, alv)
	a = m.M
	if alw < 0 {
		goto R
	}
	ic = m.G1
	mi = 0
	alx = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[323])))
	aly = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[49])))
	alz = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[1])))
	alA = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[324])))
	cU = Fn3067(m, ic+724640, mi, alx, mi, aly, alz, alA)
	a = m.M
	if cU == mi {
		goto R
	}
	alB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+76)) = b2
	id = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < id {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = id + 1
	if id == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = id
	if id != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
a6:
	alC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	alD = m.G11
	alE = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[325])))
	if alC != alD {
		goto mM
	}
	alF = m.Env.PyDict_SetItem(m, F, Gx, cU)
	a = m.M
	Gy = alF
mN:
	if 0 <= Gy {
		goto mO
	}
	fd = mh
	fe = cU
	ff = ah
	goto A
mM:
	alG = m.Env.PyObject_SetItem(m, F, Gx, cU)
	a = m.M
	Gy = alG
	goto mN
mO:
	Gz = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < Gz {
		goto f2
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = GA
	if GA != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
f2:
	mj = 1028
	d6 = m.Env.PyDict_New(m)
	a = m.M
	if d6 == 0 {
		iH = mj
		goto H
	}
	GB = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[63])))
	alI = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[99])))
	alJ = m.Env.PyDict_SetItem(m, d6, alH, alI)
	a = m.M
	if alJ < 0 {
		goto dz
	}
	ie = m.G1
	mk = 0
	alK = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[326])))
	alL = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[49])))
	alM = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[1])))
	alN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[327])))
	cV = Fn3067(m, ie+724656, mk, alK, mk, alL, alM, alN)
	a = m.M
	if cV == mk {
		goto dz
	}
	alO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+76)) = d6
	ig = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ig {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = ig + 1
	if ig == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = ig
	if ig != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
a7:
	alP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	alQ = m.G11
	alR = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[210])))
	if alP != alQ {
		goto mP
	}
	alS = m.Env.PyDict_SetItem(m, F, GC, cV)
	a = m.M
	GD = alS
mQ:
	if 0 <= GD {
		goto mR
	}
	h = mj
	g = am
	i = 0
	j = aB
	k = F
	l = ah
	n = cV
	goto b
mP:
	alT = m.Env.PyObject_SetItem(m, F, GC, cV)
	a = m.M
	GD = alT
	goto mQ
mR:
	GE = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < GE {
		goto f3
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = GF
	if GF != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
f3:
	ml = 1045
	d7 = m.Env.PyDict_New(m)
	a = m.M
	if d7 == 0 {
		iH = ml
		goto H
	}
	GG = m.G1
	alU = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[63])))
	alV = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[180])))
	alW = m.Env.PyDict_SetItem(m, d7, alU, alV)
	a = m.M
	if alW < 0 {
		goto dA
	}
	ih = m.G1
	mm = 0
	alX = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[328])))
	alY = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[49])))
	alZ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[1])))
	al0 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[329])))
	cW = Fn3067(m, ih+724672, mm, alX, mm, alY, alZ, al0)
	a = m.M
	if cW == mm {
		goto dA
	}
	al1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+76)) = d7
	ii = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ii {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ii + 1
	if ii == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ii
	if ii != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
a8:
	al2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	al3 = m.G11
	al4 = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(al4)+uint32(_consts[232])))
	if al2 != al3 {
		goto mS
	}
	al5 = m.Env.PyDict_SetItem(m, F, GH, cW)
	a = m.M
	GI = al5
mT:
	if 0 <= GI {
		goto mU
	}
	fd = ml
	fe = cW
	ff = ah
	goto A
mS:
	al6 = m.Env.PyObject_SetItem(m, F, GH, cW)
	a = m.M
	GI = al6
	goto mT
mU:
	GJ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < GJ {
		goto f4
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = GK
	if GK != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
f4:
	al7 = m.G1
	al8 = *(*int32)(unsafe.Add(a, uint32(al7)+uint32(_consts[313])))
	GL = 0
	d8 = Fn3068(m, aB, al8, am, F, GL)
	a = m.M
	if d8 == GL {
		mF = ah
		goto am
	}
	al9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d8)
	a = m.M
	Fn3076(m, ah, d8)
	a = m.M
	GM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < GM {
		goto f5
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = GN
	if GN != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
f5:
	GO = 0
	GP = m.G1
	ama = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[1])))
	amb = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[313])))
	amc = m.Env.PyDict_SetItem(m, ama, amb, d8)
	a = m.M
	if !(GO <= amc) {
		fd = 800
		fe = d8
		ff = GO
		goto A
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < GQ {
		goto f6
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = GR
	if GR != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
f6:
	GS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < GS {
		goto f7
	}
	GT = GS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = GT
	if GT != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f7:
	GU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < GU {
		goto f8
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = GV
	if GV != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
f8:
	GW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < GW {
		goto f9
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = GX
	if GX != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
f9:
	amd = m.G1
	ame = *(*int32)(unsafe.Add(a, uint32(amd)+uint32(_consts[277])))
	gk = Fn3063(m, ame)
	a = m.M
	if gk == 0 {
		e = 1
		f = 1051
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gk
	mn = 0
	GY = 1051
	a1 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a1 == mn {
		KN = GY
		KO = gk
		KP = mn
		goto b4
	}
	GZ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < GZ {
		goto ga
	}
	G4 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = G4
	if G4 != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
ga:
	Ha = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Ha {
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = Ha + 1
mV:
	Y = Fn3064(m, a1)
	a = m.M
	if Y == 0 {
		mo = 0
		h = GY
		g = a1
		i = mo
		j = a1
		k = mo
		l = mn
		n = mo
		goto b
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Hb {
		goto gb
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Hc
	if Hc != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
gb:
	Hd = 0
	ad = Fn3065(m, Hd, Y)
	a = m.M
	if ad == 0 {
		He = 0
		L = 1051
		N = He
		O = a1
		P = Y
		Q = He
		R = Hd
		goto h
	}
	Hf = 0
	mp = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[330])))
	amf = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[49])))
	amg = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[331])))
	A = Fn3066(m, ad, Y, Hg, Hg, Hf, amf, amg)
	a = m.M
	if A != 0 {
		goto mW
	}
	Hi = 1051
	Hj = 0
	Hk = Hf
mX:
	h = Hi
	g = ad
	i = Hj
	j = a1
	k = Y
	l = Hk
	n = 0
	goto b
gc:
	Hl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Hl {
		goto gd
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Hm
	if Hm != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
gd:
	ao = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ao != 0 {
		goto mY
	}
	dc = 1051
	dd = ad
	de = A
	df = Y
	goto u
mW:
	if Y == a1 {
		goto gc
	}
	Hh = 0
	amh = m.G1
	ami = m.Env.PyDict_SetItemString(m, A, amh+84701, a1)
	a = m.M
	if Hh <= ami {
		goto gc
	}
	Hi = 1051
	Hj = A
	Hk = Hh
	goto mX
mY:
	b3 = 1074
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		mI = b3
		mJ = ad
		mK = A
		mL = ao
		mM = Y
		goto aa
	}
	Hn = m.G1
	amj = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[332])))
	amk = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[333])))
	aml = m.Env.PyDict_SetItem(m, ae, amj, amk)
	a = m.M
	if aml < 0 {
		bc = b3
		bd = ae
		goto m
	}
	Ho = m.G1
	amm = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[301])))
	amn = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[334])))
	amo = m.Env.PyDict_SetItem(m, ae, amm, amn)
	a = m.M
	if amo < 0 {
		bc = b3
		bd = ae
		goto m
	}
	Hp = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[303])))
	amq = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[53])))
	amr = m.Env.PyDict_SetItem(m, ae, amp, amq)
	a = m.M
	if amr < 0 {
		bc = b3
		bd = ae
		goto m
	}
	Hq = m.G1
	ams = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[335])))
	amt = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[58])))
	amu = m.Env.PyDict_SetItem(m, ae, ams, amt)
	a = m.M
	if amu < 0 {
		bc = b3
		bd = ae
		goto m
	}
	Hr = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[336])))
	amw = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[58])))
	amx = m.Env.PyDict_SetItem(m, ae, amv, amw)
	a = m.M
	if amx < 0 {
		bc = b3
		bd = ae
		goto m
	}
	Hs = m.G1
	amy = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[63])))
	amz = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[99])))
	amA = m.Env.PyDict_SetItem(m, ae, amy, amz)
	a = m.M
	if amA < 0 {
		bc = b3
		bd = ae
		goto m
	}
	ij = m.G1
	mq = 0
	amB = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[337])))
	amC = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[49])))
	amD = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	amE = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[338])))
	av = Fn3067(m, ij+724688, mq, amB, mq, amC, amD, amE)
	a = m.M
	if av == mq {
		bc = b3
		bd = ae
		goto m
	}
	amF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	amG = m.Env.PyList_Append(m, ao, av)
	a = m.M
	amH = m.G1
	amI = *(*int32)(unsafe.Add(a, uint32(amH)+uint32(_consts[339])))
	Ht = m.Env.PyObject_CallObject(m, amI, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+56)) = Ht
	if Ht == 0 {
		h = b3
		g = ad
		i = A
		j = ao
		k = Y
		l = ae
		n = av
		goto b
	}
	amJ = m.G1
	amK = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[306])))
	LH = Fn3074(m, amK)
	a = m.M
	if base.F64_ne(LH, float64(-1)) != 0 {
		goto mZ
	}
	amL = m.Env.PyErr_Occurred(m)
	a = m.M
	if amL != 0 {
		goto dB
	}
mZ:
	Hu = m.Env.PyFloat_FromDouble(m, LH)
	a = m.M
	if Hu == 0 {
		goto dB
	}
	amM = *(*int32)(unsafe.Add(a, uint32(av)+56))
	*(*int32)(unsafe.Add(a, uint32(amM)+8)) = Hu
	amN = m.G1
	amO = *(*int32)(unsafe.Add(a, uint32(amN)+uint32(_consts[167])))
	Hv = Fn3063(m, amO)
	a = m.M
	if Hv == 0 {
		h = 1080
		g = ad
		i = A
		j = ao
		k = Y
		l = ae
		n = av
		goto b
	}
	amP = *(*int32)(unsafe.Add(a, uint32(av)+56))
	*(*int32)(unsafe.Add(a, uint32(amP)+12)) = Hv
	amQ = m.G1
	amR = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[168])))
	Hw = Fn3063(m, amR)
	a = m.M
	if Hw == 0 {
		h = 1081
		g = ad
		i = A
		j = ao
		k = Y
		l = ae
		n = av
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = ae
	amS = *(*int32)(unsafe.Add(a, uint32(av)+56))
	*(*int32)(unsafe.Add(a, uint32(amS)+16)) = Hw
	amT = m.G2
	*(*int32)(unsafe.Add(a, uint32(av)+72)) = amT + 1680
	ik = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ik {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ik + 1
	if ik == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ik
	if ik != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	amU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	amV = m.G11
	amW = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[196])))
	if amU != amV {
		goto m0
	}
	amX = m.Env.PyDict_SetItem(m, A, Hx, av)
	a = m.M
	Hy = amX
m1:
	Hz = 0
	if Hz <= Hy {
		goto m2
	}
	h = b3
	g = ad
	i = A
	j = ao
	k = Y
	l = Hz
	n = av
	goto b
m0:
	amY = m.Env.PyObject_SetItem(m, A, Hx, av)
	a = m.M
	Hy = amY
	goto m1
m2:
	HA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < HA {
		goto ge
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = HB
	if HB != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ge:
	mr = 1115
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		j2 = mr
		goto S
	}
	HC = 0
	HD = m.G1
	amZ = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[200])))
	am0 = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[64])))
	am1 = m.Env.PyDict_SetItem(m, cX, amZ, am0)
	a = m.M
	if am1 < HC {
		mE = HC
		goto ao
	}
	HE = 0
	HF = m.G1
	am2 = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[63])))
	am3 = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[58])))
	am4 = m.Env.PyDict_SetItem(m, cX, am2, am3)
	a = m.M
	if am4 < HE {
		mE = HE
		goto ao
	}
	jS = 0
	il = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[340])))
	am6 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[49])))
	am7 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[1])))
	am8 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[341])))
	cY = Fn3067(m, il+724704, jS, am5, jS, am6, am7, am8)
	a = m.M
	if cY == jS {
		mE = jS
		goto ao
	}
	am9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+76)) = cX
	im = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < im {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = im + 1
	if im == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = im
	if im != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ba:
	ana = *(*int32)(unsafe.Add(a, uint32(A)+4))
	anb = m.G11
	anc = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(anc)+uint32(_consts[203])))
	if ana != anb {
		goto m3
	}
	and = m.Env.PyDict_SetItem(m, A, HG, cY)
	a = m.M
	HH = and
m4:
	if 0 <= HH {
		goto m5
	}
	h = mr
	g = ad
	i = A
	j = ao
	k = Y
	l = cY
	n = 0
	goto b
m3:
	ane = m.Env.PyObject_SetItem(m, A, HG, cY)
	a = m.M
	HH = ane
	goto m4
m5:
	HI = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < HI {
		goto gf
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = HJ
	if HJ != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
gf:
	gl = 1151
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		j2 = gl
		goto S
	}
	HK = m.G1
	anf = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[200])))
	ang = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[64])))
	anh = m.Env.PyDict_SetItem(m, bn, anf, ang)
	a = m.M
	if anh < 0 {
		bc = gl
		bd = bn
		goto m
	}
	HL = m.G1
	ani = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[322])))
	anj = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[58])))
	ank = m.Env.PyDict_SetItem(m, bn, ani, anj)
	a = m.M
	if ank < 0 {
		bc = gl
		bd = bn
		goto m
	}
	HM = m.G1
	anl = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[63])))
	anm = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[58])))
	ann = m.Env.PyDict_SetItem(m, bn, anl, anm)
	a = m.M
	if ann < 0 {
		bc = gl
		bd = bn
		goto m
	}
	in = m.G1
	ms = 0
	ano = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[342])))
	anp = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[49])))
	anq = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[1])))
	anr = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[343])))
	cZ = Fn3067(m, in+724720, ms, ano, ms, anp, anq, anr)
	a = m.M
	if cZ == ms {
		bc = gl
		bd = bn
		goto m
	}
	ans = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+76)) = bn
	io = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < io {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = io + 1
	if io == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = io
	if io != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bb:
	ant = *(*int32)(unsafe.Add(a, uint32(A)+4))
	anu = m.G11
	anv = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[325])))
	if ant != anu {
		goto m6
	}
	anw = m.Env.PyDict_SetItem(m, A, HN, cZ)
	a = m.M
	HO = anw
m7:
	HP = 0
	if HP <= HO {
		goto m8
	}
	h = gl
	g = ad
	i = A
	j = ao
	k = Y
	l = HP
	n = cZ
	goto b
m6:
	anx = m.Env.PyObject_SetItem(m, A, HN, cZ)
	a = m.M
	HO = anx
	goto m7
m8:
	HQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < HQ {
		goto gg
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = HR
	if HR != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
gg:
	mt = 1792
	d9 = m.Env.PyDict_New(m)
	a = m.M
	if d9 == 0 {
		j2 = mt
		goto S
	}
	HS = 0
	HT = m.G1
	anz = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[63])))
	anA = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[99])))
	anB = m.Env.PyDict_SetItem(m, d9, anz, anA)
	a = m.M
	if anB < HS {
		Kk = HS
		goto dC
	}
	jT = 0
	ip = m.G1
	anC = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[344])))
	anD = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[49])))
	anE = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[1])))
	anF = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[345])))
	c0 = Fn3067(m, ip+724736, jT, anC, jT, anD, anE, anF)
	a = m.M
	if c0 == jT {
		Kk = jT
		goto dC
	}
	anG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+76)) = d9
	iq = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iq {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iq + 1
	if iq == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iq
	if iq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bc:
	anH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	anI = m.G11
	anJ = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(anJ)+uint32(_consts[210])))
	if anH != anI {
		goto m9
	}
	anK = m.Env.PyDict_SetItem(m, A, HU, c0)
	a = m.M
	HV = anK
na:
	if 0 <= HV {
		goto nb
	}
	h = mt
	g = ad
	i = A
	j = ao
	k = Y
	l = c0
	n = 0
	goto b
m9:
	anL = m.Env.PyObject_SetItem(m, A, HU, c0)
	a = m.M
	HV = anL
	goto na
nb:
	HW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < HW {
		goto gh
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = HX
	if HX != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
gh:
	jU = 1808
	c1 = m.Env.PyDict_New(m)
	a = m.M
	if c1 == 0 {
		j2 = jU
		goto S
	}
	HY = m.G1
	anM = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[63])))
	anN = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[180])))
	anO = m.Env.PyDict_SetItem(m, c1, anM, anN)
	a = m.M
	if anO < 0 {
		bc = jU
		bd = c1
		goto m
	}
	ir = m.G1
	mu = 0
	anP = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[346])))
	anQ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[49])))
	anR = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[1])))
	anS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[347])))
	c2 = Fn3067(m, ir+724752, mu, anP, mu, anQ, anR, anS)
	a = m.M
	if c2 == mu {
		bc = jU
		bd = c1
		goto m
	}
	anT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+76)) = c1
	is = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < is {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = is + 1
	if is == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = is
	if is != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bd:
	anU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	anV = m.G11
	anW = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[232])))
	if anU != anV {
		goto nc
	}
	anX = m.Env.PyDict_SetItem(m, A, HZ, c2)
	a = m.M
	H0 = anX
nd:
	H1 = 0
	if H1 <= H0 {
		goto ne
	}
	h = jU
	g = ad
	i = A
	j = ao
	k = Y
	l = H1
	n = c2
	goto b
nc:
	anY = m.Env.PyObject_SetItem(m, A, HZ, c2)
	a = m.M
	H0 = anY
	goto nd
ne:
	H2 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < H2 {
		goto gi
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = H3
	if H3 != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
gi:
	H4 = 0
	anZ = m.G1
	an0 = *(*int32)(unsafe.Add(a, uint32(anZ)+uint32(_consts[330])))
	ea = Fn3068(m, ad, an0, Y, A, H4)
	a = m.M
	if ea == 0 {
		bc = 1051
		bd = H4
		goto m
	}
	an1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ea)
	a = m.M
	Fn3076(m, ao, ea)
	a = m.M
	H5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < H5 {
		goto gj
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = H6
	if H6 != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
gj:
	H7 = 0
	H8 = m.G1
	an2 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[1])))
	an3 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[330])))
	an4 = m.Env.PyDict_SetItem(m, an2, an3, ea)
	a = m.M
	if !(H7 <= an4) {
		h = 1051
		g = ad
		i = A
		j = 0
		k = Y
		l = H7
		n = ea
		goto b
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < H9 {
		goto gk
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Ia
	if Ia != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
gk:
	Ib = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Ib {
		goto gl
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Ic
	if Ic != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
gl:
	Id = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Id {
		goto gm
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Ie
	if Ie != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
gm:
	If = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < If {
		goto gn
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Ig
	if Ig != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
gn:
	mv = 0
	jV = m.G1
	an5 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[4])))
	Ih = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[348])))
	an6 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[49])))
	an7 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[349])))
	o = Fn3066(m, mv, an5, Ih, Ih, mv, an6, an7)
	a = m.M
	if o == 0 {
		e = 1
		f = 1812
		goto a
	}
	c3 = m.Env.PyDict_New(m)
	a = m.M
	if c3 == 0 {
		H = 1812
		I = o
		J = 0
		K = mv
		goto f
	}
	Ii = 0
	Ij = 1812
	Ik = m.G1
	an8 = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[350])))
	an9 = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[61])))
	aoa = m.Env.PyDict_SetItem(m, c3, an8, an9)
	a = m.M
	if aoa < Ii {
		B = Ij
		C = c3
		D = o
		E = Ii
		goto e
	}
	aob = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aoc = m.G11
	aod = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[60])))
	if aob != aoc {
		goto nf
	}
	aoe = m.Env.PyDict_SetItem(m, o, Il, c3)
	a = m.M
	Im = aoe
ng:
	In = 0
	if Im < In {
		aC = Ij
		aD = c3
		aE = o
		aF = In
		goto i
	}
	Io = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Io {
		goto gp
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Ip
	if Ip != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
gp:
	G = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if G != 0 {
		goto nh
	}
	b5 = 1836
	b6 = o
	goto s
nf:
	aof = m.Env.PyObject_SetItem(m, o, Il, c3)
	a = m.M
	Im = aof
	goto ng
nh:
	aog = m.G1
	aoh = *(*int32)(unsafe.Add(a, uint32(aog)+uint32(_consts[306])))
	LI = Fn3074(m, aoh)
	a = m.M
	if base.F64_ne(LI, float64(-1)) != 0 {
		goto ni
	}
	aoi = m.Env.PyErr_Occurred(m)
	a = m.M
	if aoi != 0 {
		dc = 1836
		dd = G
		de = 0
		df = o
		goto u
	}
ni:
	bA = 1836
	gm = m.Env.PyFloat_FromDouble(m, LI)
	a = m.M
	if gm == 0 {
		dc = bA
		dd = G
		de = 0
		df = o
		goto u
	}
	Iq = 0
	aoj = m.G1
	aok = *(*int32)(unsafe.Add(a, uint32(aoj)+uint32(_consts[52])))
	aol = m.Env.PyDict_SetItem(m, G, aok, gm)
	a = m.M
	if !(Iq <= aol) {
		eb = bA
		ec = G
		ed = gm
		ee = o
		ef = Iq
		goto x
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Ir {
		goto gq
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Is
	if Is != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
gq:
	aom = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[306])))
	LJ = Fn3074(m, aon)
	a = m.M
	if base.F64_ne(LJ, float64(-1)) != 0 {
		goto nj
	}
	aoo = m.Env.PyErr_Occurred(m)
	a = m.M
	if aoo != 0 {
		goto dD
	}
nj:
	gn = m.Env.PyFloat_FromDouble(m, LJ)
	a = m.M
	if gn == 0 {
		goto dD
	}
	It = 0
	aop = m.G1
	aoq = *(*int32)(unsafe.Add(a, uint32(aop)+uint32(_consts[54])))
	aor = m.Env.PyDict_SetItem(m, G, aoq, gn)
	a = m.M
	if !(It <= aor) {
		eb = bA
		ec = G
		ed = gn
		ee = o
		ef = It
		goto x
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < Iu {
		goto gr
	}
	Iv = Iu + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = Iv
	if Iv != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
gr:
	aos = m.G1
	aot = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[306])))
	LK = Fn3074(m, aot)
	a = m.M
	if base.F64_ne(LK, float64(-1)) != 0 {
		goto nk
	}
	aou = m.Env.PyErr_Occurred(m)
	a = m.M
	if aou != 0 {
		goto dE
	}
nk:
	gp = m.Env.PyFloat_FromDouble(m, LK)
	a = m.M
	if gp == 0 {
		goto dE
	}
	Iw = 0
	aov = m.G1
	aow = *(*int32)(unsafe.Add(a, uint32(aov)+uint32(_consts[56])))
	aox = m.Env.PyDict_SetItem(m, G, aow, gp)
	a = m.M
	if !(Iw <= aox) {
		eb = bA
		ec = G
		ed = gp
		ee = o
		ef = Iw
		goto x
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < Ix {
		goto gs
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = Iy
	if Iy != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
gs:
	aoy = m.G1
	aoz = *(*int32)(unsafe.Add(a, uint32(aoy)+uint32(_consts[167])))
	gq = Fn3063(m, aoz)
	a = m.M
	if gq == 0 {
		dc = 1839
		dd = G
		de = 0
		df = o
		goto u
	}
	Iz = 0
	aoA = m.G1
	aoB = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[57])))
	aoC = m.Env.PyDict_SetItem(m, G, aoB, gq)
	a = m.M
	if !(Iz <= aoC) {
		eb = bA
		ec = G
		ed = gq
		ee = o
		ef = Iz
		goto x
	}
	IA = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < IA {
		goto gt
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = IB
	if IB != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
gt:
	aoD = m.G1
	aoE = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[168])))
	gr = Fn3063(m, aoE)
	a = m.M
	if gr == 0 {
		dc = 1840
		dd = G
		de = 0
		df = o
		goto u
	}
	IC = 0
	aoF = m.G1
	aoG = *(*int32)(unsafe.Add(a, uint32(aoF)+uint32(_consts[59])))
	aoH = m.Env.PyDict_SetItem(m, G, aoG, gr)
	a = m.M
	if !(IC <= aoH) {
		eb = bA
		ec = G
		ed = gr
		ee = o
		ef = IC
		goto x
	}
	ID = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ID {
		goto gu
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = IE
	if IE != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
gu:
	IF = 0
	IG = m.G1
	aoI = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[95])))
	aoJ = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[351])))
	aoK = m.Env.PyDict_SetItem(m, G, aoI, aoJ)
	a = m.M
	if aoK < IF {
		B = bA
		C = G
		D = o
		E = IF
		goto e
	}
	IH = 0
	aoL = m.G1
	aoM = *(*int32)(unsafe.Add(a, uint32(aoL)+uint32(_consts[90])))
	aoN = m.G5
	aoO = m.Env.PyDict_SetItem(m, G, aoM, aoN)
	a = m.M
	if aoO < IH {
		B = bA
		C = G
		D = o
		E = IH
		goto e
	}
	II = 0
	aoP = m.G1
	aoQ = *(*int32)(unsafe.Add(a, uint32(aoP)+uint32(_consts[92])))
	aoR = m.G9
	aoS = m.Env.PyDict_SetItem(m, G, aoQ, aoR)
	a = m.M
	if aoS < II {
		B = bA
		C = G
		D = o
		E = II
		goto e
	}
	IJ = 0
	aoT = m.G1
	aoU = *(*int32)(unsafe.Add(a, uint32(aoT)+uint32(_consts[93])))
	aoV = m.G10
	aoW = m.Env.PyDict_SetItem(m, G, aoU, aoV)
	a = m.M
	if aoW < IJ {
		B = bA
		C = G
		D = o
		E = IJ
		goto e
	}
	IK = 0
	aoX = m.G1
	aoY = *(*int32)(unsafe.Add(a, uint32(aoX)+uint32(_consts[94])))
	aoZ = m.G10
	ao0 = m.Env.PyDict_SetItem(m, G, aoY, aoZ)
	a = m.M
	if ao0 < IK {
		B = bA
		C = G
		D = o
		E = IK
		goto e
	}
	IL = 0
	ao1 = m.G1
	ao2 = *(*int32)(unsafe.Add(a, uint32(ao1)+uint32(_consts[50])))
	ao3 = m.G10
	ao4 = m.Env.PyDict_SetItem(m, G, ao2, ao3)
	a = m.M
	if ao4 < IL {
		aC = bA
		aD = G
		aE = o
		aF = IL
		goto i
	}
	ao5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao6 = m.G11
	ao7 = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[350])))
	if ao5 != ao6 {
		goto nl
	}
	ao8 = m.Env.PyDict_SetItem(m, o, IM, G)
	a = m.M
	IN = ao8
nm:
	IO = 0
	if IO <= IN {
		goto nn
	}
	dc = 1835
	dd = G
	de = IO
	df = o
	goto u
nl:
	ao9 = m.Env.PyObject_SetItem(m, o, IM, G)
	a = m.M
	IN = ao9
	goto nm
nn:
	IP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < IP {
		goto gv
	}
	IQ = IP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = IQ
	if IQ != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
gv:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		b5 = 1850
		b6 = o
		goto s
	}
	IR = 0
	b4 = 1850
	IS = m.G1
	apa = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[190])))
	apb = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[180])))
	apc = m.Env.PyDict_SetItem(m, ab, apa, apb)
	a = m.M
	if apc < IR {
		B = b4
		C = ab
		D = o
		E = IR
		goto e
	}
	IT = 0
	IU = m.G1
	apd = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[352])))
	ape = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[353])))
	apf = m.Env.PyDict_SetItem(m, ab, apd, ape)
	a = m.M
	if apf < IT {
		B = b4
		C = ab
		D = o
		E = IT
		goto e
	}
	IV = 0
	IW = m.G1
	apg = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[354])))
	aph = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[355])))
	api = m.Env.PyDict_SetItem(m, ab, apg, aph)
	a = m.M
	if api < IV {
		B = b4
		C = ab
		D = o
		E = IV
		goto e
	}
	IX = 0
	IY = m.G1
	apj = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[76])))
	apk = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[356])))
	apl = m.Env.PyDict_SetItem(m, ab, apj, apk)
	a = m.M
	if apl < IX {
		B = b4
		C = ab
		D = o
		E = IX
		goto e
	}
	IZ = 0
	I0 = m.G1
	apm = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[332])))
	apn = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[357])))
	apo = m.Env.PyDict_SetItem(m, ab, apm, apn)
	a = m.M
	if apo < IZ {
		B = b4
		C = ab
		D = o
		E = IZ
		goto e
	}
	I1 = 0
	I2 = m.G1
	app = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[235])))
	apq = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[192])))
	apr = m.Env.PyDict_SetItem(m, ab, app, apq)
	a = m.M
	if apr < I1 {
		B = b4
		C = ab
		D = o
		E = I1
		goto e
	}
	I3 = 0
	I4 = m.G1
	aps = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[236])))
	apt = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[358])))
	apu = m.Env.PyDict_SetItem(m, ab, aps, apt)
	a = m.M
	if apu < I3 {
		B = b4
		C = ab
		D = o
		E = I3
		goto e
	}
	I5 = 0
	I6 = m.G1
	apv = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[63])))
	apw = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[99])))
	apx = m.Env.PyDict_SetItem(m, ab, apv, apw)
	a = m.M
	if apx < I5 {
		B = b4
		C = ab
		D = o
		E = I5
		goto e
	}
	jW = 0
	it = m.G1
	apy = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[359])))
	apz = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[49])))
	apA = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	apB = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[360])))
	bb = Fn3067(m, it+724768, jW, apy, jW, apz, apA, apB)
	a = m.M
	if bb == jW {
		B = b4
		C = ab
		D = o
		E = jW
		goto e
	}
	apC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	jX = 0
	apD = m.G1
	apE = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[239])))
	I7 = m.Env.PyObject_CallObject(m, apE, jX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = I7
	if I7 == jX {
		eb = b4
		ec = ab
		ed = bb
		ee = o
		ef = jX
		goto x
	}
	I8 = m.Env.PyDict_New(m)
	a = m.M
	if I8 == 0 {
		eg = 1858
		eh = ab
		ei = bb
		ej = o
		ek = jX
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = ab
	apF = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	*(*int32)(unsafe.Add(a, uint32(apF)+8)) = I8
	apG = m.G2
	*(*int32)(unsafe.Add(a, uint32(bb)+72)) = apG + 1681
	iu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iu {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = iu + 1
	if iu == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = iu
	if iu != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
be:
	apH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	apI = m.G11
	apJ = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[196])))
	if apH != apI {
		goto no
	}
	apK = m.Env.PyDict_SetItem(m, o, I9, bb)
	a = m.M
	Ja = apK
np:
	Jb = 0
	if Jb <= Ja {
		goto nq
	}
	Jc = 0
	L = 1850
	N = bb
	O = Jc
	P = o
	Q = Jc
	R = Jb
	goto h
no:
	apL = m.Env.PyObject_SetItem(m, o, I9, bb)
	a = m.M
	Ja = apL
	goto np
nq:
	Jd = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Jd {
		goto gw
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Je
	if Je != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
gw:
	jY = 2117
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		b5 = jY
		b6 = o
		goto s
	}
	Jf = m.G1
	apM = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[200])))
	apN = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[64])))
	apO = m.Env.PyDict_SetItem(m, bM, apM, apN)
	a = m.M
	if apO < 0 {
		bq = jY
		br = bM
		bs = o
		goto o
	}
	Jg = m.G1
	apP = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[63])))
	apQ = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[58])))
	apR = m.Env.PyDict_SetItem(m, bM, apP, apQ)
	a = m.M
	if apR < 0 {
		bq = jY
		br = bM
		bs = o
		goto o
	}
	iv = m.G1
	mw = 0
	apS = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[361])))
	apT = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[49])))
	apU = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1])))
	apV = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[362])))
	c4 = Fn3067(m, iv+724784, mw, apS, mw, apT, apU, apV)
	a = m.M
	if c4 == mw {
		bq = jY
		br = bM
		bs = o
		goto o
	}
	apW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = bM
	iw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = iw + 1
	if iw == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = iw
	if iw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bf:
	apX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	apY = m.G11
	apZ = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(apZ)+uint32(_consts[203])))
	if apX != apY {
		goto nr
	}
	ap0 = m.Env.PyDict_SetItem(m, o, Jh, c4)
	a = m.M
	Ji = ap0
ns:
	Jj = 0
	if Jj <= Ji {
		goto nt
	}
	eg = 2117
	eh = c4
	ei = 0
	ej = o
	ek = Jj
	goto w
nr:
	ap1 = m.Env.PyObject_SetItem(m, o, Jh, c4)
	a = m.M
	Ji = ap1
	goto ns
nt:
	Jk = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Jk {
		goto gx
	}
	Jl = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Jl
	if Jl != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
gx:
	c5 = m.Env.PyDict_New(m)
	a = m.M
	if c5 == 0 {
		b5 = 2132
		b6 = o
		goto s
	}
	Jm = 0
	Jn = 2132
	Jo = m.G1
	ap2 = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[63])))
	ap3 = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[99])))
	ap4 = m.Env.PyDict_SetItem(m, c5, ap2, ap3)
	a = m.M
	if ap4 < Jm {
		B = Jn
		C = c5
		D = o
		E = Jm
		goto e
	}
	jZ = 0
	ix = m.G1
	ap5 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[363])))
	ap6 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[49])))
	ap7 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[1])))
	ap8 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[364])))
	c6 = Fn3067(m, ix+724800, jZ, ap5, jZ, ap6, ap7, ap8)
	a = m.M
	if c6 == jZ {
		aC = Jn
		aD = c5
		aE = o
		aF = jZ
		goto i
	}
	ap9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+76)) = c5
	iy = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < iy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = iy + 1
	if iy == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = iy
	if iy != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bg:
	aqa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aqb = m.G11
	aqc = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(aqc)+uint32(_consts[210])))
	if aqa != aqb {
		goto nu
	}
	aqd = m.Env.PyDict_SetItem(m, o, Jp, c6)
	a = m.M
	Jq = aqd
nv:
	Jr = 0
	if Jr <= Jq {
		goto nw
	}
	iI = 2132
	iJ = c6
	iK = o
	iL = Jr
	goto G
nu:
	aqe = m.Env.PyObject_SetItem(m, o, Jp, c6)
	a = m.M
	Jq = aqe
	goto nv
nw:
	Js = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Js {
		goto gy
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Jt
	if Jt != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
gy:
	mx = 2137
	c7 = m.Env.PyDict_New(m)
	a = m.M
	if c7 == 0 {
		b5 = mx
		b6 = o
		goto s
	}
	Ju = m.G1
	aqf = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[63])))
	aqg = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[99])))
	aqh = m.Env.PyDict_SetItem(m, c7, aqf, aqg)
	a = m.M
	if aqh < 0 {
		bq = mx
		br = c7
		bs = o
		goto o
	}
	iz = m.G1
	my = 0
	aqi = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[365])))
	aqj = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[49])))
	aqk = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[1])))
	aql = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[366])))
	c8 = Fn3067(m, iz+724816, my, aqi, my, aqj, aqk, aql)
	a = m.M
	if c8 == my {
		bq = mx
		br = c7
		bs = o
		goto o
	}
	aqm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = c7
	iA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iA + 1
	if iA == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iA
	if iA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bh:
	aqn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aqo = m.G11
	aqp = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[213])))
	if aqn != aqo {
		goto nx
	}
	aqq = m.Env.PyDict_SetItem(m, o, Jv, c8)
	a = m.M
	Jw = aqq
ny:
	Jx = 0
	if Jx <= Jw {
		goto nz
	}
	eg = 2137
	eh = c8
	ei = 0
	ej = o
	ek = Jx
	goto w
nx:
	aqr = m.Env.PyObject_SetItem(m, o, Jv, c8)
	a = m.M
	Jw = aqr
	goto ny
nz:
	Jy = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Jy {
		goto gz
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Jz
	if Jz != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
gz:
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		b5 = 2142
		b6 = o
		goto s
	}
	JA = 0
	JB = 2142
	JC = m.G1
	aqs = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[63])))
	aqt = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[180])))
	aqu = m.Env.PyDict_SetItem(m, c9, aqs, aqt)
	a = m.M
	if aqu < JA {
		B = JB
		C = c9
		D = o
		E = JA
		goto e
	}
	j0 = 0
	iB = m.G1
	aqv = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[367])))
	aqw = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[49])))
	aqx = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	aqy = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[368])))
	da = Fn3067(m, iB+724832, j0, aqv, j0, aqw, aqx, aqy)
	a = m.M
	if da == j0 {
		aC = JB
		aD = c9
		aE = o
		aF = j0
		goto i
	}
	aqz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+76)) = c9
	iC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iC + 1
	if iC == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iC
	if iC != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bi:
	aqA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aqB = m.G11
	aqC = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[232])))
	if aqA != aqB {
		goto nA
	}
	aqD = m.Env.PyDict_SetItem(m, o, JD, da)
	a = m.M
	JE = aqD
nB:
	JF = 0
	if JF <= JE {
		goto nC
	}
	iI = 2142
	iJ = da
	iK = o
	iL = JF
	goto G
nA:
	aqE = m.Env.PyObject_SetItem(m, o, JD, da)
	a = m.M
	JE = aqE
	goto nB
nC:
	JG = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < JG {
		goto gA
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = JH
	if JH != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
gA:
	JI = m.G1
	aqF = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[4])))
	aqG = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[348])))
	JJ = 1812
	mz = 0
	aqH = m.G8
	fb = Fn3068(m, aqH, aqG, aqF, o, mz)
	a = m.M
	if fb == mz {
		bq = JJ
		br = mz
		bs = o
		goto o
	}
	aqI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fb)
	a = m.M
	JK = m.G1
	aqJ = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[1])))
	aqK = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[348])))
	aqL = m.Env.PyDict_SetItem(m, aqJ, aqK, fb)
	a = m.M
	if !(0 <= aqL) {
		mA = 0
		L = JJ
		N = fb
		O = mA
		P = o
		Q = mA
		R = mA
		goto h
	}
	JL = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < JL {
		goto gB
	}
	JM = JL + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = JM
	if JM != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
gB:
	JN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < JN {
		goto gC
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = JO
	if JO != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
gC:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		e = 1
		f = 2146
		goto a
	}
	JP = 0
	fc = 2146
	JQ = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[369])))
	aqN = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[370])))
	aqO = m.Env.PyDict_SetItem(m, aw, aqM, aqN)
	a = m.M
	if aqO < JP {
		bq = fc
		br = JP
		bs = aw
		goto o
	}
	JR = 0
	JS = m.G1
	aqP = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[352])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[353])))
	aqR = m.Env.PyDict_SetItem(m, aw, aqP, aqQ)
	a = m.M
	if aqR < JR {
		bq = fc
		br = JR
		bs = aw
		goto o
	}
	JT = 0
	JU = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[354])))
	aqT = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[355])))
	aqU = m.Env.PyDict_SetItem(m, aw, aqS, aqT)
	a = m.M
	if aqU < JT {
		bq = fc
		br = JT
		bs = aw
		goto o
	}
	JV = 0
	JW = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[236])))
	aqW = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[358])))
	aqX = m.Env.PyDict_SetItem(m, aw, aqV, aqW)
	a = m.M
	if aqX < JV {
		bq = fc
		br = JV
		bs = aw
		goto o
	}
	JX = 0
	JY = m.G1
	aqY = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[63])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[348])))
	aq0 = m.Env.PyDict_SetItem(m, aw, aqY, aqZ)
	a = m.M
	if aq0 < JX {
		bq = fc
		br = JX
		bs = aw
		goto o
	}
	iD = m.G1
	mB = 0
	aq1 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[371])))
	aq2 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[49])))
	aq3 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	aq4 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[372])))
	bo = Fn3067(m, iD+724848, mB, aq1, mB, aq2, aq3, aq4)
	a = m.M
	if bo == mB {
		b5 = fc
		b6 = aw
		goto s
	}
	aq5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	j1 = 0
	aq6 = m.G1
	aq7 = *(*int32)(unsafe.Add(a, uint32(aq6)+uint32(_consts[239])))
	JZ = m.Env.PyObject_CallObject(m, aq7, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+56)) = JZ
	if JZ == j1 {
		iI = fc
		iJ = bo
		iK = aw
		iL = j1
		goto G
	}
	J0 = m.Env.PyDict_New(m)
	a = m.M
	if J0 == 0 {
		iI = 2150
		iJ = bo
		iK = aw
		iL = j1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = aw
	aq8 = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	*(*int32)(unsafe.Add(a, uint32(aq8)+8)) = J0
	aq9 = m.G2
	*(*int32)(unsafe.Add(a, uint32(bo)+72)) = aq9 + 1682
	iE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iE {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = iE + 1
	if iE == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = iE
	if iE != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bj:
	J1 = m.G1
	ara = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[1])))
	arb = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[371])))
	arc = m.Env.PyDict_SetItem(m, ara, arb, bo)
	a = m.M
	if !(0 <= arc) {
		i8 = 2146
		i9 = bo
		goto bw
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < J2 {
		goto gD
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = J3
	if J3 != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
gD:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		e = 1
		f = 2184
		goto a
	}
	J4 = m.G1
	ard = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[369])))
	are = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[370])))
	arf = m.Env.PyDict_SetItem(m, bp, ard, are)
	a = m.M
	if arf < 0 {
		goto B
	}
	J5 = m.G1
	arg = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[373])))
	arh = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[48])))
	ari = m.Env.PyDict_SetItem(m, bp, arg, arh)
	a = m.M
	if ari < 0 {
		goto B
	}
	J6 = m.G1
	arj = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[352])))
	ark = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[353])))
	arl = m.Env.PyDict_SetItem(m, bp, arj, ark)
	a = m.M
	if arl < 0 {
		goto B
	}
	J7 = m.G1
	arm = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[354])))
	arn = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[355])))
	aro = m.Env.PyDict_SetItem(m, bp, arm, arn)
	a = m.M
	if aro < 0 {
		goto B
	}
	J8 = m.G1
	arp = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[374])))
	arq = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[58])))
	arr = m.Env.PyDict_SetItem(m, bp, arp, arq)
	a = m.M
	if arr < 0 {
		goto B
	}
	J9 = m.G1
	ars = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[63])))
	art = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[99])))
	aru = m.Env.PyDict_SetItem(m, bp, ars, art)
	a = m.M
	if aru < 0 {
		goto B
	}
	iF = m.G1
	mC = 0
	arv = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[375])))
	arw = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[49])))
	arx = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[1])))
	ary = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[376])))
	db = Fn3067(m, iF+724864, mC, arv, mC, arw, arx, ary)
	a = m.M
	if db == mC {
		goto B
	}
	arz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	arA = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(arA)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(db)+64)) = mD
	Ka = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < Ka {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = Ka + 1
nD:
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = bp
	iG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = iG + 1
	if iG == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = iG
	if iG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bk:
	Kb = 0
	Kc = m.G1
	arB = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[1])))
	arC = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[375])))
	arD = m.Env.PyDict_SetItem(m, arB, arC, db)
	a = m.M
	if Kb <= arD {
		goto nE
	}
	H = 2184
	I = db
	J = 0
	K = Kb
	goto f
B:
	i8 = 2184
	i9 = bp
	goto bw
nE:
	Kd = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Kd {
		goto gE
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = Ke
	if Ke != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
gE:
	gs = m.Env.PyDict_New(m)
	a = m.M
	if gs == 0 {
		goto k
	}
	Kf = 0
	Kg = m.G1
	arE = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[1])))
	arF = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[378])))
	arG = m.Env.PyDict_SetItem(m, arE, arF, gs)
	a = m.M
	if !(Kf <= arG) {
		H = 1
		I = gs
		J = 0
		K = Kf
		goto f
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Kh {
		goto v
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Ki
	if Ki != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	goto v
gJ:
	arO = m.Env.PyErr_Occurred(m)
	a = m.M
	if arO != 0 {
		goto v
	}
	arP = m.G1
	arQ = m.G3
	arR = *(*int32)(unsafe.Add(a, uint32(arQ)))
	m.Env.PyErr_SetString(m, arR, arP+6862)
	a = m.M
	goto v
gL:
	LE = 0
	goto gM
}
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+67975)
	a = m.M
	return 0
}
func Fn10916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hu, b, c6, hv, c7, cr, cs, c8, ct, hw, hx, c9, bM, da, cu, hy int32
	var bN, hz, hA, hB, bO, db, dc, cv, dd, bP, de, j, P, df, dg, hC int32
	var cw, hD, aK, dh, bQ, hE, hF, hG, bR, di, dj, dk, dl, hH, hI, hJ int32
	var dm, G, hK, hL, dn, do, ah, Q, hM, dp, cx, hN, hO, cy, dq, hP int32
	var hQ, hR, hS, dr, ds, u, dt, du, dv, dw, dx, hT, hU, dy, dz, bS int32
	var dA, hV, cz, bT, dB, hW, cA, bU, dC, hX, cB, bV, dD, hY, cC, bW int32
	var dE, hZ, cD, bX, dF, h0, dG, cE, dH, dI, aL, h1, h2, h3, h4, cF int32
	var dJ, dK, dL, h5, h6, h7, bY, dM, bZ, dN, b0, dO, b1, dP, b2, dQ int32
	var b3, dR, cG, dS, dT, dU, dV, dW, cH, dX, dY, dZ, aM, aN, aO, aP int32
	var aQ, aR, aS, d0, d1, w, d2, d3, h8, h9, R, ai, aA, ia, cI, H int32
	var ib, J, d4, d5, d6, ic, S, id, aj, ie, aB, ig, aT, ih, ii, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, d, h, i, g, e, c, f int32
	var eh, ij, cJ, ik, aU, ei, ej, ek, il, im, in, cK, io, aV, cL, el int32
	var em, ip, cM, iq, aW, en, eo, ir, is, it, ep, K, iu, iv, iw, eq int32
	var er, es, et, eu, ev, ew, ix, iy, iz, iA, ex, ey, iB, iC, iD, iE int32
	var ez, iF, iG, B, eA, cN, iH, iI, eB, eC, aX, ak, eD, eE, eF, iJ int32
	var iK, b4, iL, iM, aY, cO, eG, eH, v, iN, iO, iP, iQ, eI, eJ, iR int32
	var iS, iT, iU, eK, eL, iV, iW, iX, iY, eM, eN, eO, iZ, cP, i0, aZ int32
	var eP, eQ, i1, i2, i3, eR, al, eS, eT, eU, eV, i4, i5, i6, i7, eW int32
	var eX, eY, eZ, e0, i8, i9, ja, jb, jc, jd, je, x, jf, e1, jg, jh int32
	var ji, jj, a0, cQ, e2, e3, jk, e4, jl, jm, jn, jo, jp, e5, jq, e6 int32
	var jr, a1, e7, e8, js, e9, b5, fa, fb, jt, cR, fc, ju, jv, b6, fd int32
	var fe, jw, ff, jx, fg, jy, fh, fi, fj, z, jz, jA, jB, jC, fk, fl int32
	var jD, fm, jE, fn, jF, fo, jG, jH, I, jI, jJ, jK, jL, fp, fq, jM int32
	var fr, jN, fs, jO, ft, jP, jQ, L, jR, jS, jT, jU, fu, fv, jV, fw int32
	var jW, fx, jX, fy, jY, jZ, T, j0, j1, j2, j3, fz, fA, j4, fB, j5 int32
	var fC, j6, fD, j7, j8, C, A, D, E, F, j9, ka, fE, b7, kb, kc int32
	var kd, fF, N, ke, fG, b8, kf, kg, kh, fH, U, ki, kj, fI, kk, kl int32
	var fJ, fK, fL, fM, fN, b9, fO, fP, fQ, fR, fS, fT, am, fU, fV, km int32
	var cS, kn, a2, fW, fX, ko, kp, kq, fY, O, kr, ks, cT, cU, fZ, f0 int32
	var f1, f2, f3, aC, a3, f4, a4, f5, f6, f7, f8, kt, ku, a5, a6, f9 int32
	var ga, cV, cW, gb, gc, V, ca, an, cb, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, cX, cY, cZ, c0, c1, c2, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, aD, aE, aF, aG, a7, aH, a8, gB, gC, kv int32
	var kw, kx, ky, kz, gD, a9, c3, c4, ao, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, gE, gF, c5, cc, cd, bl, ce, aI, cf, cg, ch, ci int32
	var cj, ck, cl, gG, gH, bm, bn, cm, bo, bp, cn, co, bq, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, gS, y, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, aJ, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, g5, g6, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, g7, g8, az, k, l, n, o, p int32
	var q, r, s, t, g9, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, cp, hq int32
	var hr, cq, hs, ht, bL int32
	var kA int64
	_, _, _, _, _, _ = hB, hG, h4, h7, jc, kz
	hu = m.G0
	b = hu - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	c6 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hv
	kA = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kA
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cr < 0 {
		goto k
	}
	if cr == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ + 53089
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ + 104833
	hE = m.G12
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, bQ+104287, b+64)
	a = m.M
e:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bR == 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < di {
		goto l
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = dj
	if dj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
l:
	dk = m.G1
	Fn10711(m, dk+53076, 627, dk+2414)
	a = m.M
	bL = 0
f:
	m.G0 = b + 176
	return bL
V:
	if bC == 0 {
		goto m
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ha {
		goto m
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hb
	if hb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
m:
	if bE == 0 {
		goto n
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hc {
		goto n
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hd
	if hd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
n:
	if bJ == 0 {
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < he {
		goto o
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hf
	if hf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
o:
	if bG == 0 {
		goto p
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hg {
		goto p
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hh
	if hh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
p:
	if bH == 0 {
		goto q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hi {
		goto q
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hj
	if hj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	if bK == 0 {
		goto r
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hk {
		goto r
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hl
	if hl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
r:
	if bI == 0 {
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hm {
		goto s
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hn
	if hn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
s:
	if bD == 0 {
		goto t
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ho {
		goto t
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hp
	if hp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cp == 0 {
		goto u
	}
	hq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hq {
		goto u
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hr
	if hr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
u:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cq == 0 {
		bL = bF
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hs {
		bL = bF
		goto f
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ht
	if ht != 0 {
		bL = bF
		goto f
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	bL = bF
	goto f
a:
	g9 = m.G1
	Fn10711(m, g9+53076, q, g9+2414)
	a = m.M
	bC = k
	bD = l
	bE = n
	bF = 0
	bG = o
	bH = p
	bI = r
	bJ = s
	bK = t
	goto V
W:
	az = 0
	k = az
	l = j
	n = az
	o = az
	p = az
	q = 635
	r = az
	s = az
	t = az
	goto a
v:
	hK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hL = m.G31
	if hK != hL {
		goto aW
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dn {
		Q = P
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dn + 1
	Q = P
X:
	hM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hM)+64))
	if dp == 0 {
		goto aX
	}
	cx = 635
	hN = m.G1
	hO = m.Env.Py_EnterRecursiveCall(m, hN+11065)
	a = m.M
	if hO == 0 {
		goto aY
	}
	cc = cx
	cd = 0
w:
	bl = 0
	ce = Q
	aI = G
	cf = bl
	cg = bl
	ch = bl
	ci = cc
	cj = cd
	ck = bl
	cl = bl
x:
	gG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gG {
		goto Y
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gH
	if gH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Y:
	bm = ce
	bn = cf
	cm = ck
	bo = cg
	bp = ch
	cn = ci
	co = cj
	bq = cl
aZ:
	if bm == 0 {
		goto y
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gI {
		goto y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gJ
	if gJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
y:
	if bq == 0 {
		goto z
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gK {
		goto z
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gL
	if gL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	if bo == 0 {
		goto A
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gM {
		goto A
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gN
	if gN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
A:
	if bp == 0 {
		goto B
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gO {
		goto B
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gP
	if gP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
B:
	gQ = 0
	if bn == gQ {
		goto Z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gR {
		goto Z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gS
	y = 0
	if gS != 0 {
		W = y
		X = j
		Y = y
		Z = cm
		aa = y
		ab = y
		ac = cn
		ad = co
		ae = y
		af = y
		ag = y
		goto b
	}
	gT = y
	gU = j
	gV = y
	gW = bn
	gX = cm
	gY = y
	gZ = y
	g0 = cn
	g1 = co
	g2 = y
	g3 = y
	g4 = y
a0:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	W = gT
	X = gU
	Y = gV
	Z = gX
	aa = gY
	ab = gZ
	ac = g0
	ad = g1
	ae = g2
	af = g3
	ag = g4
b:
	if Z == 0 {
		ap = W
		aq = X
		ar = Y
		as = aa
		at = ab
		au = ac
		av = ad
		aw = ae
		ax = af
		ay = ag
		goto C
	}
	br = W
	bs = X
	bt = Y
	bu = Z
	bv = aa
	bw = ab
	bx = ac
	by = ad
	bz = ae
	bA = af
	bB = ag
aa:
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g5 {
		ap = br
		aq = bs
		ar = bt
		as = bv
		at = bw
		au = bx
		av = by
		aw = bz
		ax = bA
		ay = bB
		goto C
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g6
	if g6 != 0 {
		ap = br
		aq = bs
		ar = bt
		as = bv
		at = bw
		au = bx
		av = by
		aw = bz
		ax = bA
		ay = bB
		goto C
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	ap = br
	aq = bs
	ar = bt
	as = bv
	at = bw
	au = bx
	av = by
	aw = bz
	ax = bA
	ay = bB
C:
	if av == 0 {
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = aw
		s = ax
		t = ay
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g7 {
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = aw
		s = ax
		t = ay
		goto a
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g8
	if g8 != 0 {
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = aw
		s = ax
		t = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	k = ap
	l = aq
	n = ar
	o = as
	p = at
	q = au
	r = aw
	s = ax
	t = ay
	goto a
a1:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto a2
	}
	hH = m.G16
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dl, hI)
	a = m.M
	if hJ == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	dm = Fn10718(m, cw)
	a = m.M
	if dm == 0 {
		goto W
	}
	G = dm
	goto v
D:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = df + 1
a3:
	dg = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[381])))
	cw = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[382])))
	hD = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, hC, cw, hD)
	a = m.M
	if aK == 0 {
		goto a1
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dh {
		G = aK
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dh + 1
	G = aK
	goto v
T:
	if l2 != 1 {
		goto aV
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	bP = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	de = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < de {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = de + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	j = bP
	goto D
k:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO == 0 {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < db {
		goto e
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = dc
	if dc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto e
U:
	ct = 0
	hw = m.G1
	hx = Fn10842(m, l3, l1+l2<<2, b+128, ct, b+120, l2, cr, hw+53089, ct)
	a = m.M
	if hx < ct {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c9 != 0 {
		cu = c9
		goto a6
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	da = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < da {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = da + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	cu = bM
a6:
	if l2 != 0 {
		j = cu
		goto D
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if hy != 0 {
		j = cu
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN + 53089
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN + 104833
	hz = m.G12
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, bN+104287, b+96)
	a = m.M
	goto k
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < c8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = c8 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	goto U
Z:
	aJ = 0
	W = gQ
	X = j
	Y = aJ
	Z = cm
	aa = aJ
	ab = aJ
	ac = cn
	ad = co
	ae = aJ
	af = aJ
	ag = aJ
	goto b
aW:
	do = m.Env.PySequence_Tuple(m, P)
	a = m.M
	if do != 0 {
		Q = do
		goto X
	}
	ah = 0
	ce = ah
	aI = G
	cf = ah
	cg = ah
	ch = ah
	ci = 635
	cj = ah
	ck = ah
	cl = ah
	goto x
ab:
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto ac
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	dv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dv {
		goto ad
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dw
	if dw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	dx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hT = m.G31
	if dx == hT {
		goto a9
	}
	hU = m.G32
	if dx != hU {
		goto ba
	}
	dy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dy != 7 {
		aL = dy
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dA {
		cz = dz
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dA + 1
	hV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cz = hV
bb:
	bT = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dB {
		cA = cz
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dB + 1
	hW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cA = hW
bc:
	bU = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dC {
		cB = cA
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dC + 1
	hX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cB = hX
bd:
	bV = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dD {
		cC = cB
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dD + 1
	hY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cC = hY
be:
	bW = *(*int32)(unsafe.Add(a, uint32(cC)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dE {
		cD = cC
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dE + 1
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cD = hZ
bf:
	bX = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dF {
		dG = cD
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dF + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dG = h0
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(dG)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if dH <= 1073741823 {
		dT = bS
		dU = bT
		dV = bV
		dW = bW
		cH = cE
		dX = bU
		dY = bX
		dZ = dH
		goto af
	}
	aM = bS
	aN = bT
	aO = bV
	aP = bW
	aQ = cE
	aR = bU
	aS = bX
ag:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d0 {
		d = aM
		h = aN
		i = aO
		g = aP
		e = aQ
		c = aR
		f = aS
		goto g
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d1
	if d1 == 0 {
		d9 = aM
		ea = aN
		eb = u
		ec = aO
		ed = aP
		ee = aQ
		ef = aR
		eg = aS
		goto ah
	}
	d = aM
	h = aN
	i = aO
	g = aP
	e = aQ
	c = aR
	f = aS
g:
	eh = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[381])))
	cJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[383])))
	ik = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ij, cJ, ik)
	a = m.M
	if aU == 0 {
		goto bh
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ei < 1073741824 {
		goto bi
	}
	if j == aU {
		goto E
	}
ai:
	ix = m.G9
	if j == ix {
		goto aj
	}
	iy = m.G10
	if j == iy {
		goto aj
	}
	iz = m.G5
	if j != iz {
		goto bj
	}
aj:
	iA = m.G9
	ey = base.B2i32(j == iA)
bk:
	if ey == 0 {
		v = j
		goto F
	}
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[384])))
	iD = m.Env.PyObject_GetOptionalAttr(m, P, iC, b+128)
	a = m.M
	if iD != 0 {
		goto bl
	}
	iE = m.G9
	ez = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < ez {
		goto bm
	}
	iF = m.G9
	*(*int32)(unsafe.Add(a, uint32(iF))) = ez + 1
bm:
	iG = m.G9
	aX = 1
	ak = iG
h:
	eD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eD {
		goto ak
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eE
	if eE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	if aX != 0 {
		v = j
		goto F
	}
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eF
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iK
	b4 = 639
	iL = m.G22
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	aY = Fn10701(m, iM, b+132, -2147483647)
	a = m.M
	if aY == eF {
		k = d
		l = j
		n = h
		o = i
		p = g
		q = b4
		r = e
		s = c
		t = f
		goto a
	}
	cO = 0
	Fn10744(m, aY, cO, cO, cO)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eG {
		k = d
		l = j
		n = h
		o = i
		p = g
		q = b4
		r = e
		s = c
		t = f
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eH
	if eH != 0 {
		k = d
		l = j
		n = h
		o = i
		p = g
		q = b4
		r = e
		s = c
		t = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	k = d
	l = j
	n = h
	o = i
	p = g
	q = b4
	r = e
	s = c
	t = f
	goto a
aX:
	dr = 0
	ds = m.Env.PyObject_Call(m, G, Q, dr)
	a = m.M
	if ds != 0 {
		u = ds
		goto ab
	}
	cc = 635
	cd = dr
	goto w
aY:
	cy = 0
	dq = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, G, Q, cy)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dq != 0 {
		u = dq
		goto ab
	}
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP != 0 {
		cc = cx
		cd = cy
		goto w
	}
	hQ = m.G1
	hR = m.G19
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	m.Env.PyErr_SetString(m, hS, hQ+43629)
	a = m.M
	cc = cx
	cd = cy
	goto w
G:
	gE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if gE <= 1073741823 {
		goto bn
	}
	W = ba
	X = bb
	Y = bc
	Z = be
	aa = bf
	ab = bg
	ac = bh
	ad = 0
	ae = bi
	af = bj
	ag = bk
	goto b
H:
	ao = 0
	ba = ao
	bb = j
	bc = ao
	bd = u
	be = c3
	bf = ao
	bg = ao
	bh = c4
	bi = ao
	bj = ao
	bk = ao
	goto G
c:
	gB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gB {
		goto al
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gC
	if gC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	kv = Fn10874(m)
	a = m.M
	if kv != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	kw = m.G1
	kx = m.G22
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, kw+45284, b+48)
	a = m.M
bo:
	gD = 634
	a9 = 0
	if aD == a9 {
		bm = ai
		bn = aE
		cm = a9
		bo = aF
		bp = aG
		cn = gD
		co = a9
		bq = aH
		goto aZ
	}
	ce = ai
	aI = aD
	cf = aE
	cg = aF
	ch = aG
	ci = gD
	cj = a9
	ck = a9
	cl = aH
	goto x
am:
	gA = 0
	aD = gw
	aE = cI
	aF = gA
	aG = gA
	a7 = gx
	aH = gy
	a8 = gz
	goto c
ah:
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	d = d9
	h = ea
	i = ec
	g = ed
	e = ee
	c = ef
	f = eg
	goto g
bp:
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto an
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d3
	if d3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	R = *(*int32)(unsafe.Add(a, uint32(h9)+112))
	ai = m.T0[R].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if ai != 0 {
		goto bq
	}
	aA = 0
	aD = aA
	aE = aA
	aF = aA
	aG = aA
	a7 = h8 + 21920
	aH = aA
	a8 = aA
	goto c
ao:
	c3 = 0
	c4 = 634
	goto H
ba:
	w = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if w != 0 {
		goto bp
	}
	goto ao
af:
	*(*int32)(unsafe.Add(a, uint32(cH))) = dZ + 1
	aM = dT
	aN = dU
	aO = dV
	aP = dW
	aQ = cH
	aR = dX
	aS = dY
	goto ag
br:
	bY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dM + 1
bs:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dN {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dN + 1
bt:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dO + 1
bu:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dP + 1
bv:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	dQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dQ + 1
bw:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dR {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dR + 1
bx:
	cG = *(*int32)(unsafe.Add(a, uint32(u)+40))
	dS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741824 <= dS {
		aM = bY
		aN = bZ
		aO = b1
		aP = b2
		aQ = cG
		aR = b0
		aS = b3
		goto ag
	}
	dT = bY
	dU = bZ
	dV = b1
	dW = b2
	cH = cG
	dX = b0
	dY = b3
	dZ = dS
	goto af
ae:
	if aL < 8 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	h1 = m.G1
	h2 = m.G22
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_Format(m, h3, h1+104371, b+16)
	a = m.M
	goto ao
a9:
	dI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dI == 7 {
		goto br
	}
	aL = dI
	goto ae
by:
	cF = 0
	dJ = 634
	if aL < cF {
		c3 = cF
		c4 = dJ
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	dK = m.G1
	if aL == 1 {
		goto bz
	}
	dL = 21920
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK + dL
	h5 = m.G22
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, dK+45284, b+32)
	a = m.M
	c3 = cF
	c4 = dJ
	goto H
bz:
	dL = 104833
	goto bA
bq:
	ia = m.G1
	cI = 0
	H = m.T0[R].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if H != 0 {
		goto bB
	}
	d4 = 0
	d5 = ia + 104833
	d6 = 1
bC:
	gw = d4
	gx = d5
	gy = 0
	gz = d6
	goto am
bD:
	ic = m.G1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if S != 0 {
		goto bE
	}
	gw = H
	gx = ic + 21920
	gy = J
	gz = 3
	goto am
bB:
	ib = m.G1
	J = m.T0[R].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if J != 0 {
		goto bD
	}
	d4 = H
	d5 = ib + 21920
	d6 = 2
	goto bC
bE:
	id = m.G1
	aj = m.T0[R].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aj == 0 {
		aD = H
		aE = cI
		aF = S
		aG = 0
		a7 = id + 21920
		aH = J
		a8 = 4
		goto c
	}
	ie = m.G1
	aB = m.T0[R].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aB == 0 {
		aD = H
		aE = cI
		aF = S
		aG = aj
		a7 = ie + 21920
		aH = J
		a8 = 5
		goto c
	}
	ig = m.G1
	aT = m.T0[R].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aT == 0 {
		aD = H
		aE = aB
		aF = S
		aG = aj
		a7 = ig + 21920
		aH = J
		a8 = 6
		goto c
	}
	ih = m.T0[R].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	ii = Fn10872(m, ih, 7)
	a = m.M
	if !(0 <= ii) {
		ce = ai
		aI = H
		cf = aB
		cg = S
		ch = aj
		ci = 634
		cj = w
		ck = aT
		cl = J
		goto x
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d7 {
		d = ai
		h = H
		i = S
		g = aj
		e = aT
		c = J
		f = aB
		goto g
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d8
	if d8 != 0 {
		d = ai
		h = H
		i = S
		g = aj
		e = aT
		c = J
		f = aB
		goto g
	}
	d9 = ai
	ea = H
	eb = w
	ec = S
	ed = aj
	ee = aT
	ef = J
	eg = aB
	goto ah
F:
	iN = m.G9
	if v == iN {
		goto ap
	}
	iO = m.G10
	if v == iO {
		goto ap
	}
	iP = m.G5
	if v != iP {
		goto bF
	}
ap:
	iQ = m.G9
	eJ = base.B2i32(v == iQ)
bG:
	if eJ == 0 {
		goto bH
	}
	C = f
	A = i
	D = g
	E = h
	F = d
i:
	j9 = m.G5
	if A != j9 {
		goto bI
	}
	am = c
I:
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fU + 1
bJ:
	fV = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[381])))
	cS = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[386])))
	kn = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, km, cS, kn)
	a = m.M
	if a2 == 0 {
		goto bK
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fW {
		O = a2
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fW + 1
	O = a2
aq:
	kr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ks = m.G21
	if kr == ks {
		goto bL
	}
	f3 = b + 128 | 4
	aC = 0
	a3 = O
	f4 = -2147483643
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	a4 = Fn10701(m, a3, f3, f4)
	a = m.M
	if aC == 0 {
		goto J
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	f7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f7 {
		goto ar
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f8
	if f8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ar:
	if a4 == 0 {
		goto K
	}
	kt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ku = m.G21
	if kt == ku {
		goto bN
	}
	V = 0
	ca = b + 132
	an = e
	cb = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	gd = Fn10701(m, an, ca, cb)
	a = m.M
	if V == 0 {
		goto M
	}
	ge = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ge {
		goto M
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gf
	if gf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	gg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gg {
		goto as
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gh
	if gh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
as:
	gi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gi {
		goto at
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gj
	if gj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
at:
	if gd == 0 {
		goto bO
	}
	bC = F
	bD = v
	bE = E
	bF = gd
	bG = A
	bH = D
	bI = e
	bJ = am
	bK = C
	goto V
E:
	em = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[381])))
	cM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[387])))
	iq = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, ip, cM, iq)
	a = m.M
	if aW == 0 {
		goto bP
	}
	en = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < en {
		K = aW
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = en + 1
	K = aW
au:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[384])))
	iw = m.Env.PyObject_GetOptionalAttr(m, P, iv, b+128)
	a = m.M
	if iw != 0 {
		goto bQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eq + 1
bR:
	es = K
bS:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	v = es
	goto F
ax:
	if 1073741823 < cL {
		goto ay
	}
	el = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = el
	if el != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	if j != aV {
		goto ai
	}
	goto E
bh:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto az
	}
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, ek, im)
	a = m.M
	if in != 0 {
		goto bT
	}
	k = d
	l = j
	n = h
	o = i
	p = g
	q = 636
	r = e
	s = c
	t = f
	goto a
bi:
	ej = ei + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ej
	aV = aU
	cL = ej
	goto ax
az:
	cK = Fn10718(m, cJ)
	a = m.M
	if cK != 0 {
		goto bU
	}
	k = d
	l = j
	n = h
	o = i
	p = g
	q = 636
	r = e
	s = c
	t = f
	goto a
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bU:
	io = *(*int32)(unsafe.Add(a, uint32(cK)))
	aV = cK
	cL = io
	goto ax
ay:
	if j != aV {
		goto ai
	}
	goto E
bP:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aA
	}
	ir = m.G16
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, eo, is)
	a = m.M
	if it != 0 {
		goto bV
	}
	k = d
	l = j
	n = h
	o = i
	p = g
	q = 637
	r = e
	s = c
	t = f
	goto a
aA:
	ep = Fn10718(m, cM)
	a = m.M
	if ep != 0 {
		K = ep
		goto au
	}
	k = d
	l = j
	n = h
	o = i
	p = g
	q = 637
	r = e
	s = c
	t = f
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bQ:
	er = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if er != 0 {
		es = er
		goto bS
	}
	ba = d
	bb = j
	bc = h
	bd = K
	be = 0
	bf = i
	bg = g
	bh = 637
	bi = e
	bj = c
	bk = f
	goto G
bj:
	ex = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ex {
		ey = ex
		goto bk
	}
	k = d
	l = j
	n = h
	o = i
	p = g
	q = 638
	r = e
	s = c
	t = f
	goto a
bl:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		k = d
		l = j
		n = h
		o = i
		p = g
		q = 638
		r = e
		s = c
		t = f
		goto a
	}
	eA = m.G9
	cN = base.B2i32(B == eA)
	if B == eA {
		aX = cN
		ak = B
		goto h
	}
	iH = m.G10
	if B == iH {
		aX = cN
		ak = B
		goto h
	}
	iI = m.G5
	if B == iI {
		aX = cN
		ak = B
		goto h
	}
	eB = 0
	eC = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if eB <= eC {
		aX = eC
		ak = B
		goto h
	}
	W = d
	X = j
	Y = h
	Z = B
	aa = i
	ab = g
	ac = 638
	ad = eB
	ae = e
	af = c
	ag = f
	goto b
bF:
	eI = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= eI {
		eJ = eI
		goto bG
	}
	k = d
	l = v
	n = h
	o = i
	p = g
	q = 642
	r = e
	s = c
	t = f
	goto a
aB:
	k = gp
	l = v
	n = gq
	o = gu
	p = gv
	q = gr
	r = e
	s = gs
	t = gt
	goto a
N:
	gp = c2
	gq = c1
	gr = cX
	gs = c
	gt = cY
	gu = cZ
	gv = c0
	goto aB
bH:
	iR = m.G9
	if h == iR {
		goto aC
	}
	iS = m.G10
	if h == iS {
		goto aC
	}
	iT = m.G5
	if h != iT {
		goto bW
	}
aC:
	iU = m.G9
	eL = base.B2i32(h == iU)
bX:
	if eL == 0 {
		goto bY
	}
	z = h
d:
	jz = m.G9
	if d == jz {
		goto aD
	}
	jA = m.G10
	if d == jA {
		goto aD
	}
	jB = m.G5
	if d != jB {
		goto bZ
	}
aD:
	jC = m.G9
	fl = base.B2i32(d == jC)
b0:
	if fl == 0 {
		goto b1
	}
	I = d
O:
	jI = m.G9
	if i == jI {
		goto aE
	}
	jJ = m.G10
	if i == jJ {
		goto aE
	}
	jK = m.G5
	if i != jK {
		goto b2
	}
aE:
	jL = m.G9
	fq = base.B2i32(i == jL)
b3:
	if fq == 0 {
		goto b4
	}
	L = i
P:
	jR = m.G9
	if g == jR {
		goto aF
	}
	jS = m.G10
	if g == jS {
		goto aF
	}
	jT = m.G5
	if g != jT {
		goto b5
	}
aF:
	jU = m.G9
	fv = base.B2i32(g == jU)
b6:
	if fv == 0 {
		goto b7
	}
	T = g
Q:
	j0 = m.G9
	if f == j0 {
		goto aG
	}
	j1 = m.G10
	if f == j1 {
		goto aG
	}
	j2 = m.G5
	if f != j2 {
		goto b8
	}
aG:
	j3 = m.G9
	fA = base.B2i32(f == j3)
b9:
	if fA != 0 {
		C = f
		A = L
		D = T
		E = z
		F = I
		goto i
	}
	j4 = m.G5
	fB = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < fB {
		goto ca
	}
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j5))) = fB + 1
ca:
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	j6 = m.G5
	if fC <= 1073741823 {
		goto cb
	}
	C = j6
	A = L
	D = T
	E = z
	F = I
	goto i
bW:
	eK = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= eK {
		eL = eK
		goto bX
	}
	k = d
	l = v
	n = h
	o = i
	p = g
	q = 643
	r = e
	s = c
	t = f
	goto a
bY:
	iV = m.G9
	if d == iV {
		goto aH
	}
	iW = m.G10
	if d == iW {
		goto aH
	}
	iX = m.G5
	if d != iX {
		goto cc
	}
aH:
	iY = m.G9
	eN = base.B2i32(d == iY)
cd:
	if eN == 0 {
		goto R
	}
	eO = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[381])))
	cP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[388])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cP, i0)
	a = m.M
	if aZ == 0 {
		goto ce
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eP {
		al = aZ
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eP + 1
	al = aZ
aI:
	eS = 0
	eT = m.Env.PySequence_Contains(m, al, d)
	a = m.M
	if eS <= eT {
		goto cf
	}
	br = d
	bs = v
	bt = h
	bu = al
	bv = i
	bw = g
	bx = 644
	by = eS
	bz = e
	bA = c
	bB = f
	goto aa
cc:
	eM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= eM {
		eN = eM
		goto cd
	}
	k = d
	l = v
	n = h
	o = i
	p = g
	q = 644
	r = e
	s = c
	t = f
	goto a
aJ:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = fj
	goto d
R:
	jw = m.G5
	ff = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < ff {
		goto cg
	}
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(jx))) = ff + 1
cg:
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	jy = m.G5
	if 1073741823 < fg {
		z = jy
		goto d
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fh
	fi = m.G5
	if fh != 0 {
		z = fi
		goto d
	}
	fj = fi
	goto aJ
ce:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto aK
	}
	i1 = m.G16
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, eQ, i2)
	a = m.M
	if i3 != 0 {
		goto ch
	}
	k = d
	l = v
	n = h
	o = i
	p = g
	q = 644
	r = e
	s = c
	t = f
	goto a
aK:
	eR = Fn10718(m, cP)
	a = m.M
	if eR != 0 {
		al = eR
		goto aI
	}
	k = d
	l = v
	n = h
	o = i
	p = g
	q = 644
	r = e
	s = c
	t = f
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cf:
	eU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eU {
		goto aL
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eV
	if eV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	if eT != 1 {
		goto R
	}
	i4 = m.G9
	if c == i4 {
		goto aM
	}
	i5 = m.G10
	if c == i5 {
		goto aM
	}
	i6 = m.G5
	if c != i6 {
		goto ci
	}
aM:
	i7 = m.G9
	eX = base.B2i32(c == i7)
cj:
	if eX == 0 {
		goto aN
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+56))
	if eZ == 0 {
		goto ck
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	if e0 != 0 {
		goto cl
	}
ck:
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = i8
	i9 = m.G1
	ja = m.G12
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_Format(m, jb, i9+61493, b)
	a = m.M
	k = d
	l = v
	n = h
	o = i
	p = g
	q = 644
	r = e
	s = c
	t = f
	goto a
ci:
	eW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= eW {
		eX = eW
		goto cj
	}
	k = d
	l = v
	n = h
	o = i
	p = g
	q = 644
	r = e
	s = c
	t = f
	goto a
aN:
	jt = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[389])))
	fc = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fc {
		b6 = cR
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fc + 1
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[389])))
	b6 = jv
cm:
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		z = b6
		goto d
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		z = b6
		goto d
	}
	fj = b6
	goto aJ
cl:
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[390])))
	x = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, je)
	a = m.M
	if x == 0 {
		k = d
		l = v
		n = h
		o = i
		p = g
		q = 644
		r = e
		s = c
		t = f
		goto a
	}
	jf = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[391])))
	if x != e1 {
		goto cn
	}
	b5 = 1
S:
	fa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fa {
		goto aO
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fb
	if fb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	if b5 == 0 {
		goto R
	}
	goto aN
cn:
	jg = m.G5
	if x == jg {
		b5 = 0
		goto S
	}
	jh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ji = m.G27
	if jh != ji {
		goto co
	}
	jj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jj != 1 {
		goto cp
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cQ = a0 & 32
	e2 = int32(uint32(a0)>>2) & 7
	if e2 == 1 {
		goto cq
	}
	if e2 != 2 {
		goto cr
	}
	if cQ == 0 {
		goto cs
	}
	if a0&64 != 0 {
		goto ct
	}
	e3 = 28
cu:
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(x+e3))))
	a1 = jk
j:
	if a1 == 47 {
		e7 = 2
		goto cv
	}
cp:
	e7 = 3
cv:
	b5 = base.B2i32(2 == e7)
	goto S
co:
	e8 = 0
	js = m.Env.PyObject_RichCompare(m, x, e1, int32(2))
	a = m.M
	e9 = Fn10856(m, js)
	a = m.M
	if e8 <= e9 {
		b5 = e9
		goto S
	}
	W = d
	X = v
	Y = h
	Z = x
	aa = i
	ab = g
	ac = 644
	ad = e8
	ae = e
	af = c
	ag = f
	goto b
cr:
	if cQ == 0 {
		goto cw
	}
	if a0&64 != 0 {
		goto cx
	}
	e5 = 28
cy:
	e6 = x + e5
cz:
	jr = *(*int32)(unsafe.Add(a, uint32(e6)))
	a1 = jr
	goto j
cs:
	jo = *(*int32)(unsafe.Add(a, uint32(x)+28))
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(jo))))
	a1 = jp
	goto j
cq:
	if cQ == 0 {
		goto cA
	}
	if a0&64 != 0 {
		goto cB
	}
	e4 = 28
cC:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(x+e4))))
	a1 = jl
	goto j
ct:
	e3 = 20
	goto cu
cA:
	jm = *(*int32)(unsafe.Add(a, uint32(x)+28))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	a1 = jn
	goto j
cB:
	e4 = 20
	goto cC
cw:
	jq = *(*int32)(unsafe.Add(a, uint32(x)+28))
	e6 = jq
	goto cz
cx:
	e5 = 20
	goto cy
bZ:
	fk = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= fk {
		fl = fk
		goto b0
	}
	k = d
	l = v
	n = z
	o = i
	p = g
	q = 648
	r = e
	s = c
	t = f
	goto a
b1:
	jD = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < fm {
		goto cD
	}
	jE = m.G5
	*(*int32)(unsafe.Add(a, uint32(jE))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	jF = m.G5
	if 1073741823 < fn {
		I = jF
		goto O
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	jG = m.G5
	if fo != 0 {
		I = jG
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	jH = m.G5
	I = jH
	goto O
b2:
	fp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= fp {
		fq = fp
		goto b3
	}
	k = I
	l = v
	n = z
	o = i
	p = g
	q = 649
	r = e
	s = c
	t = f
	goto a
b4:
	jM = m.G5
	fr = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < fr {
		goto cE
	}
	jN = m.G5
	*(*int32)(unsafe.Add(a, uint32(jN))) = fr + 1
cE:
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	jO = m.G5
	if 1073741823 < fs {
		L = jO
		goto P
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	jP = m.G5
	if ft != 0 {
		L = jP
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	jQ = m.G5
	L = jQ
	goto P
b5:
	fu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= fu {
		fv = fu
		goto b6
	}
	k = I
	l = v
	n = z
	o = L
	p = g
	q = 650
	r = e
	s = c
	t = f
	goto a
b7:
	jV = m.G5
	fw = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < fw {
		goto cF
	}
	jW = m.G5
	*(*int32)(unsafe.Add(a, uint32(jW))) = fw + 1
cF:
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	jX = m.G5
	if 1073741823 < fx {
		T = jX
		goto Q
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fy
	jY = m.G5
	if fy != 0 {
		T = jY
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	jZ = m.G5
	T = jZ
	goto Q
b8:
	fz = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= fz {
		fA = fz
		goto b9
	}
	cX = 651
	cY = f
	cZ = L
	c0 = T
	c1 = z
	c2 = I
	goto N
cb:
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	j7 = m.G5
	if fD != 0 {
		C = j7
		A = L
		D = T
		E = z
		F = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j8 = m.G5
	C = j8
	A = L
	D = T
	E = z
	F = I
	goto i
aP:
	br = F
	bs = v
	bt = E
	bu = gk
	bv = A
	bw = D
	bx = gl
	by = gm
	bz = e
	bA = gn
	bB = C
	goto aa
aQ:
	gk = N
	gl = 653
	gm = fG
	gn = c
	goto aP
bI:
	ka = m.G1
	fE = 653
	b7 = m.Env.PyObject_Str(m, c)
	a = m.M
	if b7 == 0 {
		cX = fE
		cY = C
		cZ = A
		c0 = D
		c1 = E
		c2 = F
		goto N
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[392])))
	kc = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	kd = m.G27
	if kc == kd {
		N = b7
		goto cG
	}
	fF = Fn10877(m, b7, kb)
	a = m.M
	if fF == 0 {
		cX = fE
		cY = C
		cZ = A
		c0 = D
		c1 = E
		c2 = F
		goto N
	}
	N = fF
cG:
	ke = m.G1
	fG = 0
	b8 = m.Env.PyObject_Str(m, A)
	a = m.M
	if b8 == fG {
		goto aQ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[392])))
	kg = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	kh = m.G27
	if kg == kh {
		U = b8
		goto cH
	}
	fH = Fn10877(m, b8, kf)
	a = m.M
	if fH == 0 {
		goto aQ
	}
	U = fH
cH:
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	fI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	kk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	fK = 25
	fL = 31
	fM = 2
	fN = 7
	b9 = Fn10918(m, b+164, kk+kl+1, fJ<<(uint(fK)%32)>>(uint(fL)%32)+int32(uint32(fJ)>>(uint(fM)%32))&fN|(fI<<(uint(fK)%32)>>(uint(fL)%32)+int32(uint32(fI)>>(uint(fM)%32))&fN))
	a = m.M
	if b9 == 0 {
		ba = F
		bb = v
		bc = E
		bd = U
		be = N
		bf = A
		bg = D
		bh = 653
		bi = e
		bj = c
		bk = C
		goto G
	}
	fO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fO {
		goto aR
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fP
	if fP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aR:
	fQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fQ {
		goto aS
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fR
	if fR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		am = b9
		goto I
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fT
	if fT != 0 {
		am = b9
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	am = b9
	goto I
K:
	gk = e
	gl = 654
	gm = 0
	gn = am
	goto aP
bK:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto cI
	}
	ko = m.G16
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, fX, kp)
	a = m.M
	if kq == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	fY = Fn10718(m, cS)
	a = m.M
	if fY == 0 {
		goto K
	}
	O = fY
	goto aq
bL:
	cT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fZ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fZ + 1
cJ:
	f0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f0 + 1
cK:
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f1 {
		goto aT
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f2
	if f2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	f3 = b + 128
	aC = cU
	a3 = cT
	f4 = 6
	goto bM
bN:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f9 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = f9 + 1
cL:
	ga = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ga {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ga + 1
cM:
	cV = 2
	cW = b + 128
	gb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gb {
		V = a6
		ca = cW
		an = a5
		cb = cV
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gc
	if gc != 0 {
		V = a6
		ca = cW
		an = a5
		cb = cV
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = a6
	ca = cW
	an = a5
	cb = cV
	goto L
bO:
	gp = F
	gq = E
	gr = 654
	gs = am
	gt = C
	gu = A
	gv = D
	goto aB
bn:
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gF
	c5 = 0
	if gF == c5 {
		gT = ba
		gU = bb
		gV = bc
		gW = bd
		gX = be
		gY = bf
		gZ = bg
		g0 = bh
		g1 = c5
		g2 = bi
		g3 = bj
		g4 = bk
		goto a0
	}
	W = ba
	X = bb
	Y = bc
	Z = be
	aa = bf
	ab = bg
	ac = bh
	ad = c5
	ae = bi
	af = bj
	ag = bk
	goto b
}
