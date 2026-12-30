//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p2"
	"unsafe"
)

func Fn3966(m *base.Module, l0 int32) int32 {
	a := m.M
	var Mp, b, Mq, pH, Mr, Ms, Mt, pI, pJ, ls, mV, pK, pL, pM, pN, pO int32
	var pP, mW, Mu, Mv, Mw, Mx, mX, pQ, mY, pR, My, pS, mZ, Mz, pT, MA int32
	var pU, pV, pW, pX, pY, pZ, p0, m0, aB, g6, p1, p2, m1, MB, MC, gb int32
	var lt, eR, MD, ME, p3, p4, MF, p5, p6, m2, g7, MG, MH, m3, lu, m4 int32
	var m5, lv, lw, m6, m7, lx, m8, MI, MJ, p7, p8, ly, MK, lz, p9, qa int32
	var ML, qb, qc, m9, lA, qd, MM, qe, qf, na, nb, qg, qh, qi, qj, qk int32
	var nc, ql, MN, MO, MP, qm, gc, MQ, qn, lB, MR, qo, MS, qp, MT, qq int32
	var MU, qr, g8, qs, qt, qu, qv, MV, MW, nd, MX, MY, MZ, qw, qx, qy int32
	var qz, qA, qB, qC, M0, M1, M2, M3, M4, ne, M5, M6, M7, M8, nf, M9 int32
	var Na, qD, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No int32
	var Np, Nq, Nr, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE int32
	var eS, NF, NG, NH, lC, gd, qE, qF, NI, NJ, NK, qG, qH, g9, NL, NM int32
	var ge, qI, NN, NO, NP, qJ, qK, qL, NQ, ng, NR, eT, qM, NS, qN, gf int32
	var qO, NT, NU, NV, qP, qQ, qR, qS, qT, NW, nh, NX, eU, qU, NY, qV int32
	var gg, qW, NZ, N0, N1, qX, qY, qZ, q0, q1, N2, ni, N3, eV, q2, N4 int32
	var q3, gh, q4, N5, N6, N7, q5, q6, q7, q8, q9, N8, nj, N9, eW, ra int32
	var Oa, rb, gi, rc, Ob, Oc, Od, rd, re, rf, rg, rh, Oe, nk, Of, eX int32
	var ri, Og, rj, gj, rk, Oh, Oi, Oj, rl, rm, rn, ro, nl, Ok, Ol, Om int32
	var eY, rp, On, rq, gk, rr, Oo, Op, Oq, rs, rt, ru, rv, nm, Or, Os int32
	var rw, Ot, eZ, rx, Ou, ry, gl, rz, Ov, Ow, Ox, rA, rB, rC, rD, lD int32
	var Oy, Oz, OA, OB, bG, rE, rF, lE, rG, gm, rH, OC, OD, OE, rI, rJ int32
	var gn, rK, OF, OG, OH, rL, rM, rN, rO, nn, OI, OJ, rP, OK, e0, rQ int32
	var OL, rR, gp, rS, OM, ON, OO, rT, rU, rV, rW, lF, OP, OQ, OR, OS int32
	var bH, rX, rY, lG, rZ, gq, r0, OT, OU, OV, r1, r2, gr, r3, OW, OX int32
	var OY, r4, r5, r6, r7, OZ, O0, dY, O1, r8, O2, r9, O3, O4, e1, sa int32
	var sb, sc, O5, O6, O7, sd, se, sf, sg, O8, no, O9, e2, Pa, sh, gs int32
	var si, Pb, Pc, Pd, sj, sk, sl, sm, sn, Pe, np, Pf, e3, Pg, so, gt int32
	var sp, Ph, Pi, Pj, sq, sr, ss, st, su, Pk, Pl, ha, Pm, Pn, gu, sv int32
	var sw, sx, sy, Po, Pp, Pq, sz, sA, sB, lH, Pr, sC, Ps, Pt, ao, nq int32
	var dZ, sD, Pu, Pv, Pw, Px, Py, Pz, sE, PA, PB, sF, sG, sH, sI, PC int32
	var PD, PE, bh, PF, lI, PG, PH, gv, PI, nr, PJ, e4, sJ, hb, sK, sL int32
	var sM, sN, gw, sO, sP, sQ, sR, PK, PL, PM, sS, sT, sU, sV, sW, sX int32
	var sY, lJ, PN, sZ, PO, PP, ap, ns, bi, s0, PQ, PR, PS, s1, PT, PU int32
	var PV, s2, PW, PX, PY, s3, PZ, P0, P1, P2, P3, P4, s4, P5, P6, s5 int32
	var s6, s7, s8, P7, P8, P9, bj, Qa, lK, Qb, Qc, gx, Qd, nt, Qe, e5 int32
	var s9, hc, ta, tb, tc, td, gy, te, tf, tg, th, Qf, Qg, Qh, ti, tj int32
	var tk, tl, tm, tn, to, lL, Qi, tp, Qj, Qk, at, nu, bI, tq, Ql, Qm int32
	var Qn, tr, Qo, Qp, Qq, ts, Qr, Qs, Qt, Qu, Qv, Qw, tt, Qx, Qy, tu int32
	var tv, tw, tx, Qz, QA, QB, bJ, QC, nv, QD, QE, gz, QF, ty, QG, e6 int32
	var tz, hd, tA, tB, tC, tD, tE, gA, tF, tG, tH, tI, QH, QI, QJ, tJ int32
	var tK, tL, tM, tN, tO, tP, lM, QK, tQ, QL, QM, aq, nw, bU, tR, QN int32
	var QO, QP, tS, QQ, QR, QS, QT, QU, QV, tT, QW, QX, tU, tV, tW, tX int32
	var QY, QZ, Q0, bk, Q1, lN, Q2, Q3, gB, Q4, nx, Q5, e7, tY, he, tZ int32
	var t0, t1, t2, gC, t3, t4, t5, t6, Q6, Q7, Q8, t7, t8, t9, ua, ub int32
	var uc, ud, lO, Q9, ue, Ra, Rb, ar, ny, d0, uf, Rc, Rd, Re, Rf, Rg int32
	var Rh, ug, Ri, Rj, uh, ui, uj, uk, Rk, Rl, Rm, bl, Rn, lP, Ro, Rp int32
	var gD, Rq, nz, Rr, e8, ul, hf, um, un, uo, up, gE, uq, ur, us, ut int32
	var Rs, Rt, Ru, uu, uv, uw, ux, uy, uz, uA, nA, Rv, uB, Rw, r, Rx int32
	var Ry, uC, uD, uE, Rz, RA, uF, nB, uG, d1, uH, RB, RC, RD, hg, RE int32
	var RF, RG, RH, d2, RI, hh, uI, RJ, RK, RL, uJ, uK, bV, uL, uM, uN int32
	var RM, RN, RO, hi, RP, RQ, RR, RS, bW, RT, hj, RU, RV, RW, uO, RX int32
	var RY, uP, uQ, uR, uS, nC, bX, uT, RZ, R0, R1, hk, uU, R2, R3, R4 int32
	var R5, bY, R6, hl, R7, R8, R9, uV, Sa, Sb, uW, uX, uY, uZ, bZ, nD int32
	var u0, u1, Sc, Sd, Se, hm, Sf, Sg, Sh, Si, b0, nE, Sj, hn, Sk, Sl int32
	var Sm, u2, Sn, So, u3, u4, u5, u6, nF, b1, u7, Sp, Sq, Sr, ho, u8 int32
	var Ss, St, Su, Sv, b2, Sw, hp, Sx, Sy, Sz, u9, SA, SB, va, vb, vc int32
	var vd, ve, SC, SD, SE, e9, SF, vf, vg, SG, SH, SI, vh, vi, vj, vk int32
	var SJ, SK, gF, ah, vl, vm, vn, lQ, N, gG, vo, vp, Q, vq, vr, vs int32
	var SL, l, lR, SM, SN, vt, vu, SO, SP, vv, vw, vx, SQ, SR, vy, nG int32
	var b3, vz, vA, SS, ST, SU, hq, SV, SW, SX, SY, d3, SZ, hr, vB, S0 int32
	var S1, S2, vC, vD, vE, d4, vF, S3, S4, S5, hs, vG, S6, S7, S8, S9 int32
	var b4, Ta, ht, Tb, Tc, Td, vH, Te, Tf, vI, vJ, vK, vL, nH, d5, vM int32
	var Tg, Th, Ti, hu, vN, Tj, Tk, Tl, Tm, fa, Tn, hv, To, Tp, fb, vO int32
	var vP, Tq, Tr, Ts, vQ, Tt, Tu, vR, vS, vT, vU, b5, vV, vW, vX, Tv int32
	var Tw, Tx, hw, vY, Ty, Tz, TA, TB, b6, TC, hx, TD, TE, TF, vZ, TG int32
	var TH, v0, v1, v2, v3, v4, d6, v5, TI, TJ, TK, hy, v6, TL, TM, TN int32
	var TO, b7, TP, hz, TQ, TR, TS, v7, TT, TU, v8, v9, wa, wb, b8, nI int32
	var wc, wd, TV, TW, TX, hA, TY, TZ, T1, T2, b9, nJ, T3, hB, T4, T5 int32
	var T6, we, T7, T8, wf, wg, wh, wi, wj, d7, wk, T9, Ua, Ub, hC, wl int32
	var Uc, Ud, Ue, Uf, ca, Ug, hD, Uh, Ui, Uj, wm, Uk, Ul, wn, wo, wp int32
	var wq, Um, Un, fc, Uo, wr, ws, Up, Uq, Ur, wt, wu, wv, ww, wx, wy int32
	var wz, wA, wB, nK, Us, wC, Ut, h, Uu, Uv, wD, wE, wF, Uw, Ux, wG int32
	var nL, bm, nM, Uy, Uz, UA, UB, bK, wH, UC, UD, UE, wI, UF, UG, UH int32
	var hE, UI, UJ, UK, UL, cb, UM, wJ, wK, wL, wM, wN, wO, wP, UN, UO int32
	var UP, wQ, wR, cc, nN, wS, wT, UQ, UR, US, hF, UT, UU, UV, UW, cd int32
	var UX, hG, UY, UZ, U0, wU, U1, U2, wV, wW, wX, wY, nO, aT, wZ, U3 int32
	var U4, U5, w0, U6, U7, U8, w1, U9, Va, Vb, w2, Vc, Vd, Ve, hH, Vf int32
	var Vg, Vh, Vi, ce, lS, Vj, hI, Vk, Vl, Vm, w3, Vn, Vo, w4, w5, w6 int32
	var w7, cf, nP, w8, w9, Vp, Vq, Vr, hJ, Vs, Vt, Vu, Vv, cg, Vw, hK int32
	var Vx, Vy, Vz, xa, VA, VB, xb, xc, xd, xe, nQ, ch, xf, VC, VD, VE int32
	var lT, hL, VF, VG, VH, VI, ci, lU, VJ, hM, VK, VL, VM, xg, VN, VO int32
	var xh, xi, xj, xk, cj, xl, xm, xn, VP, VQ, VR, nR, hN, VS, VT, VU int32
	var VV, ck, VW, hO, VX, VY, VZ, xo, V0, V1, xp, xq, xr, xs, nS, cl int32
	var xt, V2, V3, V4, lV, hP, V5, V6, V7, V8, cm, lW, V9, hQ, Wa, Wb int32
	var Wc, xu, Wd, We, xv, xw, xx, xy, cn, xz, xA, xB, xC, Wf, Wg, Wh int32
	var nT, hR, Wi, Wj, Wk, Wl, co, Wm, hS, Wn, Wo, Wp, xD, Wq, Wr, xE int32
	var xF, xG, xH, xI, Ws, Wt, xJ, Wu, fd, Wv, xK, Ww, Wx, Wy, lX, xL int32
	var xM, xN, xO, Wz, WA, gH, ai, xP, xQ, xR, o, lY, xS, xT, hT, q int32
	var nU, xU, xV, xW, WB, g, lZ, xX, WC, WD, xY, xZ, WE, WF, x0, x1 int32
	var x2, WG, WH, x3, nV, bL, x4, WI, WJ, WK, WL, bM, x5, x6, WM, WN int32
	var WO, nW, x7, WP, WQ, WR, hU, WS, WT, WU, WV, cp, WW, x8, x9, ya int32
	var yb, yc, yd, WX, WY, WZ, l1, ye, yf, bN, yg, yh, W0, W1, W2, W3 int32
	var cq, yi, yj, W4, W5, W6, nX, hV, W7, W8, W9, Xa, bO, Xb, yk, yl int32
	var ym, yn, yo, yp, Xc, Xd, Xe, yq, Xf, Xg, yr, l2, ys, yt, d8, yu int32
	var yv, yw, Xh, Xi, Xj, nY, hW, Xk, Xl, Xm, Xn, fe, Xo, hX, yx, Xp int32
	var Xq, ff, yy, yz, Xr, Xs, Xt, yA, Xu, Xv, yB, l3, yC, yD, d9, yE int32
	var yF, Xw, Xx, Xy, hY, Xz, XA, XB, XC, cr, XD, hZ, XE, XF, XG, yG int32
	var XH, XI, yH, yI, yJ, bn, yK, yL, yM, XJ, XK, XL, yN, yO, XM, XN int32
	var XO, yP, yQ, XP, XQ, XR, nZ, yR, XS, XT, XU, h0, XV, XW, XX, XY int32
	var cs, XZ, h1, X0, X1, X2, yS, X3, X4, yT, l4, yU, yV, ea, yW, yX int32
	var X5, X6, X7, h2, X8, X9, Ya, Yb, ct, Yc, h3, Yd, Ye, Yf, yY, Yg int32
	var Yh, yZ, y0, y1, eb, y2, y3, y4, Yi, Yj, Yk, n0, h4, Yl, Ym, Yn int32
	var Yo, cu, Yp, h5, Yq, Yr, Ys, y5, Yt, Yu, y6, l5, y7, y8, ec, y9 int32
	var za, Yv, Yw, Yx, h6, zb, Yy, Yz, YA, YB, cv, YC, h7, YD, YE, YF int32
	var zc, YG, YH, zd, ze, zf, ed, zg, zh, zi, YI, YJ, YK, n1, h8, YL int32
	var YM, YN, YO, cw, YP, h9, YQ, YR, YS, zj, YT, YU, zk, l6, zl, zm int32
	var ee, zn, zo, YV, YW, YX, ia, zp, YY, YZ, Y0, Y1, cx, Y2, ib, Y3 int32
	var Y4, Y5, zq, Y6, Y7, zr, zs, zt, Y8, Y9, fg, zu, Za, zv, Zb, Zc int32
	var Zd, zw, zx, zy, zz, zA, zB, zC, zD, zE, n2, Ze, zF, Zf, c, Zg int32
	var Zh, zG, zH, zI, Zi, Zj, zJ, n3, l7, cy, zK, zL, Zk, Zl, Zm, n4 int32
	var ic, Zn, Zo, Zp, Zq, bP, Zr, Zs, n5, zM, id, Zt, Zu, Zv, zN, Zw int32
	var Zx, zO, zP, zQ, zR, l8, cz, n6, zS, Zy, Zz, ZA, ie, ZB, ZC, ZD int32
	var ZE, cA, ZF, ig, ZG, ZH, ZI, zT, ZJ, ZK, zU, zV, zW, zX, fh, au int32
	var zY, zZ, ZL, ZM, ZN, z0, z1, ZO, ZP, ZQ, z2, z3, ZR, ZS, ZT, n7 int32
	var z4, ZU, ZV, ZW, ih, ZX, ZY, ZZ, Z0, cB, Z1, ii, Z2, Z3, Z4, z5 int32
	var Z5, Z6, z6, z7, z8, z9, l9, cC, Aa, Ab, Z7, Z8, Z9, n8, ij, aaa int32
	var aab, aac, aad, cD, aae, ik, aaf, aag, aah, Ac, aai, aaj, Ad, Ae, Af, Ag int32
	var ma, cE, n9, Ah, aak, aal, aam, il, aan, aao, aap, aaq, cF, aar, im, aas int32
	var aat, aau, Ai, aav, aaw, Aj, Ak, Al, Am, mb, cG, An, Ao, aax, aay, aaz int32
	var oa, in, aaA, aaB, aaC, aaD, cH, aaE, io, aaF, aaG, aaH, Ap, aaI, aaJ, Aq int32
	var Ar, As, At, mc, cI, Au, Av, aaK, aaL, aaM, ob, ip, aaN, aaO, aaP, aaQ int32
	var cJ, aaR, iq, aaS, aaT, aaU, Aw, aaV, aaW, Ax, Ay, Az, AA, md, cK, AB int32
	var AC, aaX, aaY, aaZ, oc, ir, aa0, aa1, aa2, aa3, cL, aa4, is, aa5, aa6, aa7 int32
	var AD, aa8, aa9, AE, AF, AG, AH, it, bo, AI, AJ, aba, abb, abc, AK, AL int32
	var abd, abe, abf, od, iu, abg, abh, abi, abj, bQ, abk, abl, oe, AM, iv, abm int32
	var abn, abo, AN, abp, abq, AO, AP, AQ, AR, me, cM, AS, AT, abr, abs, abt int32
	var of, iw, abu, abv, abw, abx, cN, aby, ix, abz, abA, abB, AU, abC, abD, AV int32
	var AW, AX, AY, mf, cO, og, AZ, abE, abF, abG, iy, abH, abI, abJ, abK, cP int32
	var abL, iz, abM, abN, abO, A0, abP, abQ, A1, A2, A3, A4, iA, bp, A5, A6 int32
	var abR, abS, abT, oh, A7, abU, abV, abW, iB, abX, abY, abZ, ab0, cQ, ab1, iC int32
	var ab2, ab3, ab4, A8, ab5, ab6, A9, Ba, Bb, Bc, mg, cR, Bd, Be, ab7, ab8 int32
	var ab9, oi, iD, aca, acb, acc, acd, cS, ace, iE, acf, acg, ach, Bf, aci, acj int32
	var Bg, Bh, Bi, Bj, Bk, ack, acl, Bl, acm, fi, acn, Bm, Bn, aco, acp, acq int32
	var Bo, Bp, Bq, Br, Bs, oj, acr, Bt, acs, f, act, acu, Bu, Bv, Bw, acv int32
	var acw, Bx, ok, bR, aj, ol, By, acx, acy, acz, acA, om, acB, acC, acD, acE int32
	var as, Bz, BA, acF, acG, acH, BB, BC, acI, acJ, acK, BD, BE, acL, acM, acN int32
	var on, BF, acO, acP, acQ, iF, acR, acS, acT, acU, cT, acV, BG, BH, BI, BJ int32
	var BK, BL, BM, acW, acX, acY, BN, BO, mh, bq, BP, acZ, ac0, ac1, ac2, oo int32
	var ac3, ac4, ac5, ac6, br, BQ, BR, ac7, ac8, ac9, BS, BT, ada, adb, adc, BU int32
	var BV, add, ade, adf, op, iG, adg, adh, adi, adj, bS, adk, BW, BX, BY, BZ int32
	var B0, B1, adl, adm, adn, B2, ado, adp, B3, B4, iH, B5, B6, mi, cU, oq int32
	var B7, adq, adr, ads, iI, adt, adu, adv, adw, cV, adx, iJ, ady, adz, adA, B8 int32
	var adB, adC, B9, Ca, iK, Cb, Cc, fj, av, Cd, Ce, adD, adE, adF, Cf, Cg int32
	var adG, adH, adI, Ch, Ci, adJ, adK, adL, or, Cj, adM, adN, adO, iL, adP, adQ int32
	var adR, adS, cW, adT, iM, adU, adV, adW, Ck, adX, adY, Cl, Cm, iN, Cn, Co int32
	var mj, cX, os, Cp, adZ, ad0, ad1, iO, ad2, ad3, ad4, ad5, cY, ad6, iP, ad7 int32
	var ad8, ad9, Cq, aea, aeb, Cr, Cs, iQ, Ct, Cu, mk, cZ, Cv, Cw, aec, aed int32
	var aee, ot, iR, aef, aeg, aeh, aei, c0, aej, iS, aek, ael, aem, Cx, aen, aeo int32
	var Cy, Cz, iT, CA, CB, ml, c1, CC, CD, aep, aeq, aer, ou, iU, aes, aet int32
	var aeu, aev, c2, aew, iV, aex, aey, aez, CE, aeA, aeB, CF, CG, iW, CH, CI int32
	var mm, ef, CJ, CK, aeC, aeD, aeE, ov, iX, aeF, aeG, aeH, aeI, fk, aeJ, iY int32
	var CL, aeK, aeL, fl, CM, CN, aeM, aeN, aeO, CO, aeP, aeQ, CP, CQ, iZ, CR int32
	var CS, i0, c3, CT, CU, aeR, aeS, aeT, ow, i1, aeU, aeV, aeW, aeX, fm, aeY int32
	var i2, CV, aeZ, ae0, fn, CW, CX, ae1, ae2, ae3, CY, ae4, ae5, CZ, C0, i3 int32
	var C1, C2, mn, c4, C3, C4, ae6, ae7, ae8, ox, i4, ae9, afa, afb, afc, c5 int32
	var afd, i5, afe, aff, afg, C5, afh, afi, C6, C7, C8, C9, Da, afj, afk, Db int32
	var afl, fo, afm, Dc, Dd, afn, afo, afp, De, Df, Dg, Dh, afq, afr, gI, Di int32
	var Dj, ak, mo, Dk, Dl, Dm, O, i6, Dn, Do, R, Dp, Dq, Dr, Ds, afs int32
	var k, Dt, aft, afu, Du, Dv, Dw, S, afv, afw, Dx, Dy, Dz, afx, afy, DA int32
	var oy, gJ, aH, afz, afA, afB, afC, afD, afE, afF, afG, aU, DB, afH, afI, afJ int32
	var DC, afK, afL, afM, DD, afN, afO, afP, DE, afQ, afR, afS, i7, afT, afU, afV int32
	var afW, c6, afX, DF, DG, DH, DI, DJ, DK, DL, afY, afZ, af0, DM, DN, DO int32
	var mp, bs, DP, af1, af2, af3, af4, oz, af5, af6, af7, af8, aV, DQ, DR, af9 int32
	var aga, agb, DS, DT, agc, agd, age, DU, DV, agf, agg, agh, DW, DX, agi, agj int32
	var agk, oA, i8, agl, agm, agn, ago, bt, agp, agq, DY, DZ, D0, D1, D2, D3 int32
	var agr, ags, agt, D4, agu, agv, D5, oB, D6, D7, mq, eg, D8, D9, agw, agx int32
	var agy, oC, i9, agz, agA, agB, agC, fp, agD, ja, Ea, agE, agF, fq, Eb, Ec int32
	var agG, agH, agI, Ed, agJ, agK, Ee, oD, Ef, Eg, mr, c7, Eh, agL, agM, agN int32
	var jb, agO, agP, agQ, agR, c8, agS, jc, agT, agU, agV, Ei, agW, agX, Ej, Ek int32
	var El, Em, oE, eh, En, Eo, agY, agZ, ag0, oF, jd, ag1, ag2, ag3, ag4, c9 int32
	var ag5, je, ag6, ag7, ag8, Ep, ag9, aha, Eq, oG, Er, Es, ms, da, Et, ahb int32
	var ahc, ahd, jf, Eu, ahe, ahf, ahg, ahh, db, ahi, jg, ahj, ahk, ahl, Ev, ahm int32
	var ahn, Ew, Ex, Ey, Ez, mt, ei, EA, EB, aho, ahp, ahq, oH, jh, ahr, ahs int32
	var aht, ahu, fr, ahv, ji, EC, ahw, ahx, fs, ED, EE, ahy, ahz, ahA, EF, ahB int32
	var ahC, EG, EH, EI, EJ, jj, dc, EK, ahD, ahE, ahF, jk, EL, ahG, ahH, ahI int32
	var ahJ, ft, ahK, jl, EM, ahL, ahM, fu, EN, EO, ahN, ahO, ahP, EP, ahQ, ahR int32
	var EQ, ER, ES, ET, oI, ej, EU, EV, ahS, ahT, ahU, oJ, jm, ahV, ahW, ahX int32
	var ahY, dd, ahZ, jn, ah0, ah1, ah2, EW, ah3, ah4, EX, EY, EZ, E0, E1, ah5 int32
	var ah6, ek, ah7, E2, E3, E4, E5, ah8, ah9, aia, oK, E6, E7, E8, E9, Fa int32
	var Fb, Fc, Fd, Fe, oL, aib, Ff, aic, e, aid, aie, Fg, Fh, Fi, aif, aig int32
	var Fj, oM, bu, Fk, oN, Fl, aih, aii, aij, oO, Fm, aik, ail, aim, jo, ain int32
	var aio, aip, aiq, el, air, jp, Fn, ais, ait, aiu, Fo, Fp, oP, de, Fq, aiv int32
	var aiw, aix, mu, jq, aiy, aiz, aiA, aiB, df, mv, aiC, jr, aiD, aiE, aiF, Fr int32
	var aiG, aiH, Fs, Ft, Fu, Fv, aw, Fw, js, Fx, aiI, aiJ, aiK, Fy, Fz, aiL int32
	var aiM, aiN, FA, FB, aiO, aiP, aiQ, oQ, FC, aiR, aiS, aiT, jt, aiU, aiV, aiW int32
	var aiX, dg, aiY, ju, aiZ, ai0, ai1, FD, ai2, ai3, FE, FF, FG, FH, mw, em int32
	var FI, ai4, ai5, ai6, jv, FJ, ai7, ai8, ai9, aja, fv, ajb, jw, ajc, ajd, fw int32
	var FK, FL, aje, ajf, ajg, FM, ajh, aji, FN, mx, FO, FP, ajj, ajk, FQ, ajl int32
	var ajm, FR, en, ajn, FS, ajo, FT, ajp, ajq, eo, FU, FV, dh, FW, FX, ajr int32
	var ajs, ajt, FY, FZ, aju, ajv, ajw, oR, jx, ajx, ajy, ajz, ajA, fx, ajB, jy int32
	var fy, F0, F1, F2, F3, F4, ajC, ajD, ajE, F5, ajF, ajG, F6, my, F7, F8 int32
	var mz, ep, F9, ajH, ajI, ajJ, jz, Ga, ajK, ajL, ajM, ajN, fz, ajO, jA, ajP int32
	var ajQ, fA, Gb, Gc, ajR, ajS, ajT, Gd, ajU, ajV, Ge, mA, Gf, Gg, mB, eq int32
	var Gh, ajW, ajX, ajY, jB, Gi, ajZ, aj0, aj1, aj2, fB, aj3, jC, aj4, aj5, fC int32
	var Gj, Gk, aj6, aj7, aj8, Gl, aj9, aka, Gm, mC, Gn, Go, oS, er, Gp, akb int32
	var akc, akd, jD, Gq, ake, akf, akg, akh, di, aki, jE, akj, akk, akl, Gr, akm int32
	var akn, Gs, Gt, Gu, oT, dj, Gv, ako, akp, akq, Gw, akr, aks, akt, jF, Gx int32
	var aku, akv, akw, akx, dk, aky, jG, akz, akA, akB, Gy, akC, akD, Gz, mD, GA int32
	var GB, oU, es, GC, akE, akF, akG, jH, akH, akI, akJ, akK, dl, akL, jI, akM int32
	var akN, akO, GD, akP, akQ, GE, GF, GG, oV, dm, GH, akR, akS, akT, GI, akU int32
	var akV, akW, jJ, akX, akY, akZ, ak0, dn, ak1, jK, ak2, ak3, ak4, GJ, ak5, ak6 int32
	var GK, mE, GL, GM, oW, et, GN, ak7, ak8, ak9, jL, GO, ala, alb, alc, ald int32
	var do, ale, jM, alf, alg, alh, GP, ali, alj, GQ, GR, GS, oX, dp, GT, alk int32
	var all, alm, GU, aln, alo, alp, jN, GV, alq, alr, als, alt, dq, alu, jO, alv int32
	var alw, alx, GW, aly, alz, GX, mF, GY, GZ, oY, eu, G2, alA, alB, alC, jP int32
	var G4, alD, alE, alF, alG, dr, alH, jQ, alI, alJ, alK, Ha, alL, alM, Hb, Hc int32
	var Hd, He, alN, alO, Hf, alP, fD, alQ, Hg, alR, alS, alT, Hh, Hi, Hj, Hk int32
	var alU, alV, gK, al, Hl, Hm, Hn, n, mG, Ho, Hp, p, Hq, Hr, Hs, alW int32
	var d, alX, alY, Ht, Hu, alZ, al0, Hv, Hw, Hx, al1, al2, Hy, oZ, ds, Hz int32
	var al3, al4, al5, HA, al6, al7, al8, jR, al9, ama, amb, amc, ev, amd, jS, ame int32
	var amf, amg, HB, HC, HD, o0, dt, HE, amh, ami, amj, HF, amk, aml, amm, jT int32
	var HG, amn, amo, amp, amq, du, amr, jU, ams, amt, amu, HH, amv, amw, HI, HJ int32
	var HK, ew, HL, HM, amx, amy, amz, o1, jV, amA, amB, amC, amD, fE, amE, jW int32
	var amF, amG, fF, HN, HO, amH, amI, amJ, HP, amK, amL, HQ, HR, HS, o2, ex int32
	var HT, amM, amN, amO, jX, amP, amQ, amR, amS, dv, amT, jY, amU, amV, amW, HU int32
	var amX, amY, HV, HW, HX, HY, o3, bv, HZ, amZ, am0, am1, H0, am2, am3, am4 int32
	var H1, am5, am6, am7, H2, am8, am9, ana, jZ, anb, anc, and, ane, dw, anf, j0 int32
	var ang, anh, ani, H3, anj, ank, H4, H5, H6, mH, ey, H7, anl, anm, ann, j1 int32
	var H8, ano, anp, anq, anr, fG, ans, j2, ant, anu, fH, H9, Ia, anv, anw, anx int32
	var Ib, anz, anA, Ic, Id, Ie, anB, anC, If, anD, anE, Ig, ez, anF, Ih, anG int32
	var Ii, anH, anI, eA, j3, Ij, Ik, Il, dx, Im, In, anJ, anK, anL, Io, anM int32
	var anN, anO, j4, Ip, anP, anQ, anR, anS, fI, anT, j5, fJ, Iq, Ir, Is, It int32
	var anU, anV, anW, Iu, anX, anY, Iv, Iw, Ix, eB, Iy, anZ, an0, an1, j6, Iz int32
	var an2, an3, an4, an5, fK, an6, j7, an7, an8, fL, IA, IB, an9, aoa, aob, IC int32
	var aoc, aod, ID, IE, IF, mI, eC, IG, aoe, aof, aog, j8, IH, aoh, aoi, aoj int32
	var aok, fM, aol, j9, aom, aon, fN, II, IJ, aoo, aop, aoq, IK, aor, aos, IL int32
	var IM, IN, IO, eD, IP, aot, aou, aov, ka, IQ, aow, aox, aoy, aoz, dy, aoA int32
	var kb, aoB, aoC, aoD, IR, aoE, aoF, IS, IT, IU, IV, dz, IW, aoG, aoH, aoI int32
	var IX, aoJ, aoK, aoL, kc, IY, aoM, aoN, aoO, aoP, dA, aoQ, kd, aoR, aoS, aoT int32
	var IZ, aoU, aoV, I0, I1, I2, I3, I4, eE, I5, aoW, aoX, aoY, ke, aoZ, ao0 int32
	var ao1, ao2, dB, ao3, kf, ao4, ao5, ao6, I6, ao7, ao8, I7, I8, I9, Ja, dC int32
	var Jb, ao9, apa, apb, Jc, apc, apd, ape, kg, apf, apg, aph, api, dD, apj, kh int32
	var apk, apl, apm, Jd, apn, apo, Je, Jf, Jg, Jh, Ji, eF, Jj, app, apq, apr int32
	var ki, Jk, aps, apt, apu, apv, dE, apw, kj, apx, apy, apz, Jl, apA, apB, Jm int32
	var Jn, Jo, Jp, dF, Jq, apC, apD, apE, Jr, apF, apG, apH, kk, Js, apI, apJ int32
	var apK, apL, dG, apM, kl, apN, apO, apP, Jt, apQ, apR, Ju, Jv, Jw, Jx, Jy int32
	var eG, Jz, apS, apT, apU, km, JA, apV, apW, apX, apY, dH, apZ, kn, ap0, ap1 int32
	var ap2, JB, ap3, ap4, JC, JD, JE, JF, ap5, ap6, fO, ap7, JG, JH, ap8, ap9 int32
	var aqa, JI, JJ, JK, JL, JM, JN, JO, JP, mJ, aqb, JQ, aqc, aqd, P, aqe int32
	var aqf, JR, JS, JT, aqg, aqh, JU, dI, JV, aqi, aqj, aqk, ko, aql, aqm, aqn int32
	var aqo, bT, aqp, aqq, o4, JW, kp, aqr, aqs, aqt, JX, aqu, aqv, JY, JZ, J0 int32
	var J1, eH, J2, aqw, aqx, aqy, kq, J3, aqz, aqA, aqB, aqC, dJ, aqD, kr, aqE int32
	var aqF, aqG, J4, aqH, aqI, J5, J6, J7, J8, aW, J9, aqJ, aqK, aqL, Ka, aqM int32
	var aqN, aqO, Kb, aqP, aqQ, aqR, Kc, aqS, aqT, aqU, ks, aqV, aqW, aqX, aqY, dK int32
	var aqZ, kt, aq0, aq1, aq2, Kd, aq3, aq4, Ke, Kf, Kg, Kh, aq5, aq6, Ki, aq7 int32
	var fP, aq8, Kj, aq9, ara, arb, Kk, Kl, Km, Kn, gL, Ko, arc, ard, are, Kp int32
	var Kq, gM, gN, ku, kv, kw, Kr, o5, o6, o7, Ks, gO, gP, gQ, Kt, gR int32
	var gS, gT, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, KD, KE, mK, mL, mM int32
	var mN, mO, KF, o8, KG, KH, KI, KJ, KK, KL, aI, o9, pa, pb, gU, gV int32
	var gW, gX, gY, KM, kx, ky, KN, KO, KP, KQ, KR, KS, KT, kz, pc, KU int32
	var eI, KV, aX, aY, pd, pe, KW, KX, KY, gZ, pf, mP, pg, KZ, eJ, eK int32
	var eL, eM, ph, fQ, fR, fS, pi, am, an, K0, K1, K2, kA, K3, K4, K5 int32
	var pj, K6, K7, K8, aJ, aK, aL, aM, pk, mQ, kB, kC, dL, dM, dN, dO int32
	var W, X, Y, Z, aa, K9, La, Lb, Lc, kD, Ld, Le, Lf, kE, Lg, eN int32
	var eO, eP, aZ, a0, a1, a2, kF, kG, kH, kI, kJ, Lh, g0, g1, g2, g3 int32
	var g4, g5, pl, pm, eQ, Li, dP, dQ, dR, dS, dT, ab, ac, ad, ae, af int32
	var ag, fT, fU, fV, fW, fX, fY, fZ, Lj, dU, dV, dW, dX, Lk, Ll, Lm int32
	var Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, kK, kL, kM, kN, kO, kP, kQ, Lv int32
	var bw, bx, Lw, Lx, Ly, Lz, LA, pn, po, pp, pq, pr, ps, LB, LC, LD int32
	var LE, pt, pu, pv, pw, px, py, T, U, V, ax, ay, az, aA, LF, a3 int32
	var a4, a5, a6, a7, a8, LG, f0, f1, f2, f3, pz, a9, ba, bb, bc, pA int32
	var kR, kS, kT, kU, kV, kW, kX, LH, bd, be, bf, bg, f4, f5, I, J int32
	var K, L, aC, aD, aE, aF, aG, aN, aO, aP, aQ, aR, aS, LI, LJ, LK int32
	var LL, LM, LN, LO, LP, kY, kZ, k0, pB, mR, mS, mT, k1, k2, k3, k4 int32
	var LQ, LR, LS, LT, LU, k5, k6, k7, k8, k9, la, pC, t, s, u, v int32
	var w, x, y, z, A, LV, LW, by, bz, bA, bB, bC, bD, bE, bF, LX int32
	var LY, lb, lc, ld, le, lf, lg, lh, B, C, D, E, F, G, H, LZ int32
	var L0, li, lj, f6, lk, ll, lm, L3, L5, ln, lo, lp, lq, lr, L7, Ma int32
	var f7, f8, f9, ga, Mb, Mc, Md, Me, Mf, Mg, Mh, arf, arg, arh, pD, pE int32
	var Mi, Mj, i, j, ari, Mk, arj, ark, pF, Ml, mU, arl, Mm, Mn, arm, arn int32
	var aro, arp, arq, arr, Mo, pG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = My, PF, Qa, QC, Q1, Rn, RI, RT, R6, Sj, Sw, SF, SZ, Ta, Tn, TC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = TP, T3, Ug, Uo, UM, UX, Vj, Vw, VJ, VW, V9, Wm, Wv, WW, Xb, Xo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = XD, XZ, Yc, Yp, YC, YP, Y2, Za, Zr, ZF, Z1, aae, aar, aaE, aaR, aa4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abk, aby, abL, ab1, ace, acn, acV, adk, adx, adT, ad6, aej, aew, aeJ, aeY, afd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = afm, afX, agp, agq, agD, agS, ag5, ahi, ahv, ahK, ahZ, ah7, air, aiC, aiY, ajb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ajB, ajO, aj3, aki, aky, akL, ak1, ale, alu, alH, alQ, amd, amr, amE, amT, anf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ans, anT, an6, aol, aoA, aoQ, ao3, apj, apw, apM, apZ, ap7, aqp, aqD, aqZ, aq8
	Mp = m.G0
	b = Mp - 256
	m.G0 = b
	Mq = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[0])))
	if pH == 0 {
		goto gY
	}
	if pH != l0 {
		goto gZ
	}
	pG = 0
b9:
	m.G0 = b + 256
	return pG
gY:
	pI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pI {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = pI + 1
g0:
	pJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[0]))) = l0
	ls = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[1]))) = ls
	mV = 0
	if ls != 0 {
		goto g1
	}
	i = mV
	j = 1
a:
	ari = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(ari)+uint32(_consts[0])))
	if Mk == 0 {
		goto g2
	}
	arj = m.G1
	ark = *(*int32)(unsafe.Add(a, uint32(arj)+uint32(_consts[1])))
	if i^1|base.B2i32(ark == 0) != 0 {
		mU = Mk
		goto g3
	}
	pF = m.G1
	Fn4009(m, pF+51278, j, pF+2358)
	a = m.M
	Ml = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[0])))
	if Ml == 0 {
		goto y
	}
	mU = Ml
g3:
	arl = m.G1
	*(*int32)(unsafe.Add(a, uint32(arl)+uint32(_consts[0]))) = 0
	Mm = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < Mm {
		goto y
	}
	Mn = Mm + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = Mn
	if Mn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
y:
	arq = m.G1
	arr = *(*int32)(unsafe.Add(a, uint32(arq)+uint32(_consts[0])))
	if arr != 0 {
		goto g4
	}
	Mo = -1
g5:
	pG = Mo
	goto b9
gZ:
	Mr = m.G1
	Ms = m.G6
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)))
	m.Env.PyErr_SetString(m, Mt, Mr+122971)
	a = m.M
	pG = -1
	goto b9
g1:
	pK = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < pK {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = pK + 1
g6:
	pL = m.G1
	pM = m.Env.PyImport_AddModuleRef(m, pL+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[2]))) = pM
	if pM == 0 {
		i = mV
		j = 1
		goto a
	}
	pN = m.G1
	pO = m.Env.PyImport_AddModuleRef(m, pN+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[3]))) = pO
	if pO == 0 {
		i = mV
		j = 1
		goto a
	}
	pP = 0
	mW = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[0])))
	Mv = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[2])))
	Mw = m.Env.PyObject_SetAttrString(m, Mu, mW+106005, Mv)
	a = m.M
	if !(pP <= Mw) {
		i = pP
		j = 1
		goto a
	}
	Mx = m.G7
	mX = *(*int32)(unsafe.Add(a, uint32(Mx)))
	if mX&-65536 == 51314688 {
		goto g7
	}
	pQ = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(mX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(mX)>>(uint(pQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	mY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mY + 51283
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mY + 61814
	pR = b + 48
	My = m.Env.PyOS_snprintf(m, pR, int32(200), mY+92658, b+pQ)
	a = m.M
	pS = 1
	mZ = 0
	Mz = m.Env.PyErr_WarnEx(m, mZ, pR, pS)
	a = m.M
	if Mz < mZ {
		i = mZ
		j = pS
		goto a
	}
g7:
	pT = 0
	MA = m.G1
	pU = m.Env.PyTuple_New(m, pT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[4]))) = pU
	if pU == 0 {
		i = pT
		j = 1
		goto a
	}
	pV = 0
	pW = m.G1
	pX = m.Env.PyBytes_FromStringAndSize(m, pW+125401, pV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[5]))) = pX
	if pX == 0 {
		i = pV
		j = 1
		goto a
	}
	pY = 0
	pZ = m.G1
	p0 = m.Env.PyUnicode_FromStringAndSize(m, pZ+125401, pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[6]))) = p0
	if p0 == 0 {
		i = pY
		j = 1
		goto a
	}
	m0 = 0
	aB = m.Env.PyBytes_FromStringAndSize(m, m0, int32(7558))
	a = m.M
	if aB == m0 {
		i = m0
		j = 1
		goto a
	}
	g6 = aB + 16
	p1 = 0
	p2 = p1
	m1 = p1
g8:
	MB = m.G1
	MC = int32(*(*uint8)(unsafe.Add(a, uint32(MB+334272+m1))))
	gb = p2
	lt = MC | 65280
	eR = m1 + 1
g9:
	if lt&1 == 0 {
		goto ha
	}
	MD = m.G1
	ME = int32(*(*uint8)(unsafe.Add(a, uint32(MD+334272+eR))))
	*(*uint8)(unsafe.Add(a, uint32(g6+gb))) = uint8(ME)
	p3 = 1
	lv = gb + p3
	lw = eR + p3
hb:
	if 7558 <= uint32(lv) {
		goto hc
	}
	if lt&512 == 0 {
		p2 = lv
		m1 = lw
		goto g8
	}
	gb = lv
	lt = int32(uint32(lt) >> 1)
	eR = lw
	goto g9
hc:
	if lw != 3785 {
		goto hd
	}
	m6 = 0
	m7 = m6
	lx = m6
	m8 = m6
he:
	MI = m.G1
	MJ = int32(*(*uint16)(unsafe.Add(a, uint32(MI+332864+lx))))
	p7 = MJ & 511
	p8 = 0
	ly = m.Env.PyUnicode_DecodeUTF8(m, g6+m7, p7, p8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ly
	if ly == p8 {
		lz = ly
		goto ca
	}
	if uint32(m8) < 33 {
		lz = ly
		goto ca
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	MK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	lz = MK
ca:
	if lz != 0 {
		goto hf
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < p9 {
		goto cb
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = qa
	if qa != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cb:
	i = 0
	j = 1
	goto a
ha:
	p4 = eR + 2
	MF = m.G1
	p5 = MF + 334272 + eR
	p6 = int32(*(*int8)(unsafe.Add(a, uint32(p5))))
	m2 = p6 & 255
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(p5+1))))
	if p6 <= -1 {
		goto hg
	}
	m3 = p4
	lu = g7
	m4 = m2
cc:
	m5 = lu + 3
	if m5 == 0 {
		goto hh
	}
	base.MemoryCopy(m, g6+gb, g6+(gb-(m4+lu))+-3, m5)
hh:
	lv = m5 + gb
	lw = m3
	goto hb
hg:
	if !(base.I32_extend8_s(g7) < 0) {
		m3 = p4
		lu = g7 & 31
		m4 = g7<<2&384 + m2
		goto cc
	}
	MG = m.G1
	MH = int32(*(*uint8)(unsafe.Add(a, uint32(MG+334272+eR+2))))
	m3 = eR + 3
	lu = MH
	m4 = g7<<7&16256 + m2
	goto cc
hd:
	arf = m.G1
	arg = m.G6
	arh = *(*int32)(unsafe.Add(a, uint32(arg)))
	m.Env.PyErr_SetString(m, arh, arf+90949)
	a = m.M
	pD = 0
	pE = 1
	Mi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Mi {
		i = pD
		j = pE
		goto a
	}
	Mj = Mi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = Mj
	if Mj != 0 {
		i = pD
		j = pE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	i = pD
	j = pE
	goto a
hi:
	m9 = qb
	lA = -280
hj:
	qd = m.G1
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(qd+333984+lA+280))))
	qe = MM & 127
	qf = m.Env.PyBytes_FromStringAndSize(m, g6+m9, qe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qd+945828+lA+2144))) = qf
	if qf != 0 {
		goto hk
	}
	na = 0
	nb = 1
	qg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < qg {
		i = na
		j = nb
		goto a
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = qh
	if qh != 0 {
		i = na
		j = nb
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	i = na
	j = nb
	goto a
hf:
	ML = m.G1
	*(*int32)(unsafe.Add(a, uint32(ML+945828+lx+748))) = lz
	qb = m7 + p7
	qc = m8 + 1
	if qc != 279 {
		m7 = qb
		lx = lx + 4
		m8 = qc
		goto he
	}
	goto hi
hl:
	qj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < qj {
		goto cd
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = qk
	if qk != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cd:
	nc = 748
hm:
	ql = 1
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN+945828+nc)))
	MP = m.Env.PyObject_Hash(m, MO)
	a = m.M
	if MP == -1 {
		goto hn
	}
	qm = nc + 4
	if qm != 2144 {
		nc = qm
		goto hm
	}
	gc = 0
	MQ = m.G1
	qn = m.Env.PyLong_FromLong(m, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[7]))) = qn
	if qn == gc {
		i = gc
		j = ql
		goto a
	}
	lB = 1
	MR = m.G1
	qo = m.Env.PyLong_FromLong(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[8]))) = qo
	if qo == 0 {
		i = gc
		j = lB
		goto a
	}
	MS = m.G1
	qp = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[9]))) = qp
	if qp == 0 {
		i = gc
		j = lB
		goto a
	}
	MT = m.G1
	qq = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[10]))) = qq
	if qq == 0 {
		i = gc
		j = lB
		goto a
	}
	MU = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = MU
	qr = 1
	g8 = m.Env.PyTuple_Pack(m, qr, b)
	a = m.M
	if g8 == 0 {
		goto ho
	}
	qs = m.G1
	qt = Fn3967(m, 0, qs+726064, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[11]))) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < qu {
		nd = qt
		goto hp
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = qv
	if qv != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
hq:
	MV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[11])))
	nd = MW
hp:
	if nd != 0 {
		qw = nd
		goto ce
	}
ho:
	MX = m.Env.PyErr_Occurred(m)
	a = m.M
	if MX == 0 {
		goto hr
	}
	i = 1
	j = qr
	goto a
hk:
	qi = lA + 4
	if qi != 0 {
		m9 = m9 + qe
		lA = qi
		goto hj
	}
	goto hl
e:
	Mh = 1
	i = Mh
	j = Mh
	goto a
ad:
	if ga == 0 {
		goto am
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < Mb {
		goto am
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = Mc
	if Mc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
am:
	if f8 == 0 {
		goto an
	}
	Md = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < Md {
		goto an
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = Me
	if Me != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
an:
	if f9 == 0 {
		i = eS
		j = f7
		goto a
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < Mf {
		i = eS
		j = f7
		goto a
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = Mg
	if Mg != 0 {
		i = eS
		j = f7
		goto a
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	i = eS
	j = f7
	goto a
ao:
	L7 = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < L7 {
		f7 = ln
		f8 = lo
		f9 = lp
		ga = lr
		goto ad
	}
	Ma = L7 + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = Ma
	if Ma != 0 {
		f7 = ln
		f8 = lo
		f9 = lp
		ga = lr
		goto ad
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
	f7 = ln
	f8 = lo
	f9 = lp
	ga = lr
	goto ad
ae:
	if f6 == 0 {
		goto ap
	}
	L3 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < L3 {
		goto ap
	}
	L5 = L3 + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = L5
	if L5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
ap:
	if ll == 0 {
		f7 = li
		f8 = lj
		f9 = lk
		ga = lm
		goto ad
	}
	ln = li
	lo = lj
	lp = lk
	lq = ll
	lr = lm
	goto ao
c:
	LZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < LZ {
		li = B
		lj = C
		f6 = D
		lk = E
		ll = F
		lm = H
		goto ae
	}
	L0 = LZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = L0
	if L0 != 0 {
		li = B
		lj = C
		f6 = D
		lk = E
		ll = F
		lm = H
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	li = B
	lj = C
	f6 = D
	lk = E
	ll = F
	lm = H
	goto ae
af:
	if lg == 0 {
		li = lb
		lj = lc
		f6 = ld
		lk = le
		ll = lf
		lm = lh
		goto ae
	}
	B = lb
	C = lc
	D = ld
	E = le
	F = lf
	G = lg
	H = lh
	goto c
u:
	LX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < LX {
		lb = by
		lc = bz
		ld = bB
		le = bC
		lf = bD
		lg = bE
		lh = bF
		goto af
	}
	LY = LX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = LY
	if LY != 0 {
		lb = by
		lc = bz
		ld = bB
		le = bC
		lf = bD
		lg = bE
		lh = bF
		goto af
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	lb = by
	lc = bz
	ld = bB
	le = bC
	lf = bD
	lg = bE
	lh = bF
	goto af
b:
	LV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < LV {
		goto cf
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = LW
	if LW != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cf:
	if v == 0 {
		lb = t
		lc = u
		ld = w
		le = x
		lf = y
		lg = z
		lh = A
		goto af
	}
	by = t
	bz = u
	bA = v
	bB = w
	bC = x
	bD = y
	bE = z
	bF = A
	goto u
O:
	pC = 0
	t = k5
	s = k6
	u = k7
	v = pC
	w = pC
	x = k8
	y = k9
	z = pC
	A = la
	goto b
cg:
	k5 = LQ
	k6 = LR
	k7 = LS
	k8 = LT
	k9 = 0
	la = LU
	goto O
P:
	LQ = k1
	LR = k2
	LS = k3
	LT = k4
	LU = 0
	goto cg
ag:
	k1 = mR
	k2 = mS
	k3 = 0
	k4 = mT
	goto P
Q:
	pB = 0
	k5 = kY
	k6 = kZ
	k7 = pB
	k8 = pB
	k9 = k0
	la = pB
	goto O
ch:
	LP = 0
	t = LI
	s = LJ
	u = LK
	v = LL
	w = LP
	x = LM
	y = LP
	z = LN
	A = LO
	goto b
l:
	LI = aN
	LJ = aO
	LK = aP
	LL = aQ
	LM = aR
	LN = aS
	LO = 0
	goto ch
k:
	aN = aC
	aO = aD
	aP = 0
	aQ = aE
	aR = aF
	aS = aG
	goto l
d:
	aC = I
	aD = J
	aE = K
	aF = 0
	aG = L
	goto k
D:
	mR = f4
	mS = f5
	mT = 0
	goto ag
o:
	aC = bd
	aD = be
	aE = bf
	aF = 0
	aG = bg
	goto k
R:
	LH = 0
	t = kR
	s = kS
	u = kT
	v = kU
	w = LH
	x = kV
	y = kW
	z = LH
	A = kX
	goto b
p:
	pA = 0
	kR = a9
	kS = ba
	kT = pA
	kU = bb
	kV = pA
	kW = bc
	kX = pA
	goto R
E:
	pz = 0
	kR = f0
	kS = f1
	kT = pz
	kU = f2
	kV = f3
	kW = pz
	kX = pz
	goto R
ci:
	i = 1
	j = 22
	goto a
q:
	LG = 0
	by = a3
	bz = LG
	bA = a4
	bB = a5
	bC = LG
	bD = a6
	bE = a7
	bF = a8
	goto u
j:
	LF = 0
	a3 = ax
	a4 = ay
	a5 = az
	a6 = LF
	a7 = aA
	a8 = LF
	goto q
f:
	ax = T
	ay = U
	az = 0
	aA = V
	goto j
cj:
	ax = nq
	ay = ao
	az = 0
	aA = dZ
	goto j
aq:
	py = 0
	by = pt
	bz = pu
	bA = pv
	bB = pw
	bC = py
	bD = py
	bE = px
	bF = py
	goto u
ck:
	pt = LB
	pu = 0
	pv = LC
	pw = LD
	px = LE
	goto aq
S:
	ax = ns
	ay = ap
	az = 0
	aA = bi
	goto j
ar:
	ps = 0
	by = pn
	bz = ps
	bA = po
	bB = pp
	bC = pq
	bD = ps
	bE = pr
	bF = ps
	goto u
cl:
	pn = Lx
	po = Ly
	pp = Lz
	pq = 0
	pr = LA
	goto ar
ah:
	ax = nu
	ay = at
	az = 0
	aA = bI
	goto j
as:
	ax = nw
	ay = aq
	az = 0
	aA = bU
	goto j
cm:
	ax = ny
	ay = ar
	az = 0
	aA = d0
	goto j
cn:
	ax = uG
	ay = r
	az = 0
	aA = d1
	goto j
t:
	Lw = 0
	ax = bw
	ay = bx
	az = Lw
	aA = Lw
	goto j
T:
	Lv = 0
	t = kK
	s = kL
	u = kM
	v = Lv
	w = Lv
	x = kN
	y = kO
	z = kP
	A = kQ
	goto b
co:
	kK = Lp
	kL = Lq
	kM = Lr
	kN = Ls
	kO = 0
	kP = Lt
	kQ = Lu
	goto T
cp:
	Lp = Lk
	Lq = Ll
	Lr = Lm
	Ls = Ln
	Lt = Lo
	Lu = 0
	goto co
v:
	Lk = dU
	Ll = dV
	Lm = 0
	Ln = dW
	Lo = dX
	goto cp
F:
	Lj = 0
	t = fT
	s = fU
	u = fV
	v = fW
	w = Lj
	x = fX
	y = fY
	z = fZ
	A = Lj
	goto b
g:
	fT = ab
	fU = ac
	fV = 0
	fW = ad
	fX = ae
	fY = af
	fZ = ag
	goto F
w:
	ab = dP
	ac = dQ
	ad = dR
	ae = 0
	af = dS
	ag = dT
	goto g
z:
	Li = 0
	a3 = eQ
	a4 = Q
	a5 = Li
	a6 = l
	a7 = N
	a8 = Li
	goto q
cq:
	a3 = vE
	a4 = Q
	a5 = d4
	a6 = l
	a7 = N
	a8 = 0
	goto q
cr:
	pm = 0
	by = nH
	bz = pm
	bA = Q
	bB = pm
	bC = d5
	bD = l
	bE = N
	bF = pm
	goto u
H:
	pl = 0
	t = g0
	s = g1
	u = pl
	v = g2
	w = g3
	x = pl
	y = g4
	z = g5
	A = pl
	goto b
cs:
	a3 = v4
	a4 = Q
	a5 = 0
	a6 = l
	a7 = N
	a8 = d6
	goto q
ct:
	a3 = wj
	a4 = Q
	a5 = 0
	a6 = l
	a7 = N
	a8 = d7
	goto q
U:
	Lh = 0
	B = kF
	C = kG
	D = Lh
	E = kH
	F = Lh
	G = kI
	H = kJ
	goto c
r:
	kF = aZ
	kG = a0
	kH = a1
	kI = a2
	kJ = 0
	goto U
A:
	aZ = eN
	a0 = 0
	a1 = eO
	a2 = eP
	goto r
at:
	Lg = 0
	a3 = nM
	a4 = bm
	a5 = Lg
	a6 = bK
	a7 = h
	a8 = Lg
	goto q
cu:
	kE = 0
	t = Ld
	s = Le
	u = kE
	v = kE
	w = Lf
	x = kE
	y = kE
	z = h
	A = kE
	goto b
cv:
	kD = 0
	t = La
	s = Lb
	u = kD
	v = kD
	w = Lc
	x = kD
	y = kD
	z = h
	A = kD
	goto b
h:
	K9 = 0
	B = W
	C = X
	D = K9
	E = Y
	F = Z
	G = aa
	H = K9
	goto c
x:
	W = dL
	X = 0
	Y = dM
	Z = dN
	aa = dO
	goto h
V:
	eN = kB
	eO = 0
	eP = kC
	goto A
ai:
	mQ = 0
	B = nO
	C = mQ
	D = mQ
	E = mQ
	F = aT
	G = h
	H = mQ
	goto c
m:
	pk = 0
	kK = aJ
	kL = aK
	kM = pk
	kN = pk
	kO = aL
	kP = aM
	kQ = pk
	goto T
cw:
	K8 = 0
	aZ = K7
	a0 = K8
	a1 = K8
	a2 = h
	goto r
cx:
	g0 = 214
	g1 = o
	g2 = g
	g3 = x4
	g4 = bL
	g5 = q
	goto H
au:
	K6 = 0
	t = 214
	s = o
	u = K6
	v = g
	w = pj
	x = K6
	y = bL
	z = q
	A = bM
	goto b
cy:
	g0 = 217
	g1 = o
	g2 = g
	g3 = bN
	g4 = yh
	g5 = q
	goto H
cz:
	K5 = 0
	t = 217
	s = o
	u = K5
	v = g
	w = bN
	x = K5
	y = K4
	z = q
	A = cq
	goto b
cA:
	g0 = 221
	g1 = o
	g2 = g
	g3 = d8
	g4 = K3
	g5 = q
	goto H
cB:
	ab = 230
	ac = o
	ad = g
	ae = 0
	af = d9
	ag = q
	goto g
W:
	ab = 233
	ac = o
	ad = g
	ae = bn
	af = kA
	ag = q
	goto g
cC:
	ab = 242
	ac = o
	ad = g
	ae = 0
	af = ea
	ag = q
	goto g
cD:
	ab = 246
	ac = o
	ad = g
	ae = eb
	af = K2
	ag = q
	goto g
cE:
	ab = 255
	ac = o
	ad = g
	ae = 0
	af = ec
	ag = q
	goto g
cF:
	ab = 259
	ac = o
	ad = g
	ae = ed
	af = K1
	ag = q
	goto g
cG:
	ab = 266
	ac = o
	ad = g
	ae = 0
	af = ee
	ag = q
	goto g
i:
	K0 = 0
	k1 = am
	k2 = an
	k3 = K0
	k4 = K0
	goto P
G:
	pi = 0
	kK = fQ
	kL = c
	kM = pi
	kN = pi
	kO = fR
	kP = fS
	kQ = pi
	goto T
B:
	ph = 0
	kR = eJ
	kS = eK
	kT = ph
	kU = eL
	kV = ph
	kW = eM
	kX = ph
	goto R
av:
	KZ = 0
	k5 = mh
	k6 = f
	k7 = KZ
	k8 = bq
	k9 = pg
	la = KZ
	goto O
aj:
	aC = mh
	aD = f
	aE = mP
	aF = bq
	aG = br
	goto k
I:
	pf = 0
	LQ = gZ
	LR = f
	LS = pf
	LT = pf
	LU = pf
	goto cg
cH:
	dU = mm
	dV = f
	dW = ef
	dX = KY
	goto v
cI:
	dU = KW
	dV = f
	dW = 0
	dX = KX
	goto v
aw:
	kK = pd
	kL = R
	kM = 0
	kN = S
	kO = k
	kP = O
	kQ = pe
	goto T
s:
	ab = aX
	ac = R
	ad = aY
	ae = S
	af = k
	ag = O
	goto g
X:
	KV = 0
	t = gJ
	s = R
	u = KV
	v = aH
	w = KV
	x = S
	y = k
	z = O
	A = aU
	goto b
C:
	pd = eI
	pe = 0
	goto aw
ax:
	KU = 0
	t = mp
	s = R
	u = KU
	v = pc
	w = bs
	x = S
	y = k
	z = O
	A = KU
	goto b
Y:
	t = mp
	s = R
	u = 0
	v = kz
	w = bs
	x = S
	y = k
	z = O
	A = aV
	goto b
cJ:
	KT = 0
	t = mq
	s = R
	u = KT
	v = KS
	w = eg
	x = S
	y = k
	z = O
	A = KT
	goto b
cK:
	fT = oE
	fU = R
	fV = eh
	fW = KR
	fX = S
	fY = k
	fZ = O
	goto F
cL:
	KQ = 0
	t = mt
	s = R
	u = KQ
	v = KP
	w = KQ
	x = S
	y = k
	z = O
	A = ei
	goto b
cM:
	fT = oI
	fU = R
	fV = ej
	fW = KO
	fX = S
	fY = k
	fZ = O
	goto F
Z:
	KN = 0
	kF = kx
	kG = KN
	kH = KN
	kI = e
	kJ = ky
	goto U
J:
	KM = 0
	B = gU
	C = KM
	D = KM
	E = gV
	F = gW
	G = gX
	H = gY
	goto c
ay:
	gU = o9
	gV = 0
	gW = pa
	gX = e
	gY = pb
	goto J
n:
	kx = aI
	ky = 0
	goto Z
cN:
	KL = 0
	Lp = KI
	Lq = KJ
	Lr = KL
	Ls = KL
	Lt = e
	Lu = KK
	goto co
cO:
	KH = 0
	kF = mw
	kG = KH
	kH = KH
	kI = e
	kJ = em
	goto U
az:
	KG = 0
	LI = 573
	LJ = dh
	LK = KG
	LL = o8
	LM = KG
	LN = e
	LO = eo
	goto ch
cP:
	aZ = mz
	a0 = ep
	a1 = 0
	a2 = e
	goto r
cQ:
	KF = 0
	kF = mB
	kG = KF
	kH = KF
	kI = e
	kJ = eq
	goto U
cR:
	mO = 0
	B = oS
	C = mO
	D = mO
	E = mO
	F = er
	G = e
	H = mO
	goto c
aA:
	aZ = oT
	a0 = dj
	a1 = 0
	a2 = e
	goto r
cS:
	mN = 0
	B = oU
	C = mN
	D = mN
	E = mN
	F = es
	G = e
	H = mN
	goto c
aB:
	aZ = oV
	a0 = dm
	a1 = 0
	a2 = e
	goto r
cT:
	mM = 0
	B = oW
	C = mM
	D = mM
	E = mM
	F = et
	G = e
	H = mM
	goto c
aC:
	aZ = oX
	a0 = dp
	a1 = 0
	a2 = e
	goto r
cU:
	mL = 0
	B = oY
	C = mL
	D = mL
	E = mL
	F = eu
	G = e
	H = mL
	goto c
aD:
	W = 657
	X = ds
	Y = d
	Z = n
	aa = p
	goto h
ak:
	gU = mK
	gV = d
	gW = n
	gX = p
	gY = 0
	goto J
aE:
	KE = 0
	B = o0
	C = KE
	D = KE
	E = d
	F = n
	G = p
	H = dt
	goto c
cV:
	ab = 664
	ac = ew
	ad = KD
	ae = d
	af = n
	ag = p
	goto g
cW:
	W = o2
	X = ex
	Y = d
	Z = n
	aa = p
	goto h
aa:
	KC = 0
	B = o3
	C = KC
	D = bv
	E = d
	F = n
	G = p
	H = KC
	goto c
cX:
	KB = 0
	B = mH
	C = KB
	D = KB
	E = d
	F = n
	G = p
	H = ey
	goto c
cY:
	dL = KA
	dM = d
	dN = n
	dO = p
	goto x
aF:
	B = j3
	C = 0
	D = dx
	E = d
	F = n
	G = p
	H = eA
	goto c
cZ:
	Kz = 0
	B = Ku
	C = Kz
	D = Kv
	E = Kw
	F = Kx
	G = Ky
	H = Kz
	goto c
K:
	Ku = gS
	Kv = gT
	Kw = d
	Kx = n
	Ky = p
	goto cZ
L:
	gS = gR
	gT = 0
	goto K
M:
	Kt = 0
	by = gO
	bz = Kt
	bA = gP
	bB = gQ
	bC = d
	bD = n
	bE = p
	bF = Kt
	goto u
c0:
	gO = 704
	gP = eB
	gQ = 0
	goto M
c1:
	Ks = 0
	B = mI
	C = Ks
	D = Ks
	E = d
	F = n
	G = p
	H = eC
	goto c
c2:
	W = IO
	X = eD
	Y = d
	Z = n
	aa = p
	goto h
aG:
	o7 = 0
	by = 721
	bz = o7
	bA = dz
	bB = o7
	bC = d
	bD = n
	bE = p
	bF = o7
	goto u
c3:
	W = I4
	X = eE
	Y = d
	Z = n
	aa = p
	goto h
aH:
	o6 = 0
	by = 727
	bz = o6
	bA = dC
	bB = o6
	bC = d
	bD = n
	bE = p
	bF = o6
	goto u
c4:
	W = Ji
	X = eF
	Y = d
	Z = n
	aa = p
	goto h
aI:
	o5 = 0
	by = 733
	bz = o5
	bA = dF
	bB = o5
	bC = d
	bD = n
	bE = p
	bF = o5
	goto u
c5:
	W = Jy
	X = eG
	Y = d
	Z = n
	aa = p
	goto h
ab:
	Kr = 0
	ln = ku
	lo = Kr
	lp = kv
	lq = kw
	lr = Kr
	goto ao
N:
	ku = gM
	kv = 0
	kw = gN
	goto ab
c6:
	ku = J1
	kv = eH
	kw = P
	goto ab
al:
	dL = 774
	dM = 0
	dN = P
	dO = aW
	goto x
hn:
	i = 0
	j = ql
	goto a
ce:
	qx = m.G1
	qy = 0
	qz = Fn3967(m, qw, qx+726152, qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[12]))) = qz
	if qz == qy {
		goto hs
	}
	qA = m.G1
	qB = 0
	qC = Fn3967(m, qB, qA+726172, qB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[13]))) = qC
	if qC != 0 {
		goto ht
	}
hs:
	M0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M0 != 0 {
		goto e
	}
ht:
	M1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M1 != 0 {
		goto e
	}
	M2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M2 != 0 {
		goto e
	}
	M3 = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[14])))
	if M4 == 0 {
		goto hu
	}
	ne = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[0])))
	M6 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[15])))
	M7 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[16])))
	M8 = m.Env.PyObject_SetAttr(m, M5, M6, M7)
	a = m.M
	if M8 < 0 {
		goto e
	}
hu:
	nf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if nf == 0 {
		goto e
	}
	M9 = m.G1
	Na = m.Env.PyDict_GetItemString(m, nf, M9+51283)
	a = m.M
	if Na != 0 {
		goto hv
	}
	qD = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[0])))
	Nc = m.Env.PyDict_SetItemString(m, nf, qD+51283, Nb)
	a = m.M
	if Nc < 0 {
		goto e
	}
hv:
	Nd = Fn3968(m)
	a = m.M
	if Nd < 0 {
		goto e
	}
	Ne = Fn3969(m)
	a = m.M
	if Ne < 0 {
		goto e
	}
	Nf = Fn3970(m)
	a = m.M
	if Nf < 0 {
		goto e
	}
	Ng = Fn3971(m)
	a = m.M
	if Ng < 0 {
		goto e
	}
	Nh = Fn3972(m)
	a = m.M
	if Nh < 0 {
		goto e
	}
	Ni = Fn3973(m)
	a = m.M
	if Ni < 0 {
		goto e
	}
	Nj = Fn3974(m)
	a = m.M
	if Nj < 0 {
		goto e
	}
	Nk = Fn3975(m)
	a = m.M
	if Nk < 0 {
		goto e
	}
	Nl = Fn3976(m)
	a = m.M
	if Nl < 0 {
		goto e
	}
	Nm = Fn3977(m)
	a = m.M
	if Nm < 0 {
		goto e
	}
	Nn = Fn3978(m)
	a = m.M
	if Nn < 0 {
		goto e
	}
	No = Fn3979(m)
	a = m.M
	if No < 0 {
		goto e
	}
	Np = Fn3980(m)
	a = m.M
	if Np < 0 {
		goto e
	}
	Nq = Fn3981(m)
	a = m.M
	if Nq < 0 {
		goto e
	}
	Nr = Fn3982(m)
	a = m.M
	if Nr < 0 {
		goto e
	}
	Ns = Fn3983(m)
	a = m.M
	if Ns < 0 {
		goto e
	}
	Nt = Fn3984(m)
	a = m.M
	if Nt < 0 {
		goto e
	}
	Nu = Fn3985(m)
	a = m.M
	if Nu < 0 {
		goto e
	}
	Nv = Fn3986(m)
	a = m.M
	if Nv < 0 {
		goto e
	}
	Nw = Fn3987(m)
	a = m.M
	if Nw < 0 {
		goto e
	}
	Nx = Fn3988(m)
	a = m.M
	if Nx < 0 {
		goto e
	}
	Ny = Fn3989(m)
	a = m.M
	if Ny < 0 {
		goto e
	}
	Nz = Fn3990(m)
	a = m.M
	if Nz < 0 {
		goto e
	}
	NA = Fn3991(m)
	a = m.M
	if NA < 0 {
		goto e
	}
	NB = Fn3992(m)
	a = m.M
	if NB < 0 {
		goto e
	}
	NC = Fn3993(m)
	a = m.M
	if NC < 0 {
		goto e
	}
	ND = Fn3994(m)
	a = m.M
	if ND < 0 {
		goto e
	}
	NE = Fn3995(m)
	a = m.M
	if NE < 0 {
		goto e
	}
	eS = 1
	NF = Fn3996(m)
	a = m.M
	if 0 <= NF {
		goto hw
	}
	i = eS
	j = 1
	goto a
hr:
	MY = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[11])))
	qw = MZ
	goto ce
hw:
	NG = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[17])))
	lC = 0
	gd = Fn3997(m, NH, lC, lC, lC, lC)
	a = m.M
	if gd == 0 {
		i = eS
		j = 3
		goto a
	}
	qE = 0
	qF = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[1])))
	NJ = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[17])))
	NK = m.Env.PyDict_SetItem(m, NI, NJ, gd)
	a = m.M
	if !(qE <= NK) {
		mR = 3
		mS = gd
		mT = qE
		goto ag
	}
	qG = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < qG {
		goto c7
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = qH
	if qH != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
c7:
	g9 = 0
	NL = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[18])))
	ge = Fn3997(m, NM, g9, g9, g9, g9)
	a = m.M
	if ge == 0 {
		i = eS
		j = 4
		goto a
	}
	qI = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[1])))
	NO = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[18])))
	NP = m.Env.PyDict_SetItem(m, NN, NO, ge)
	a = m.M
	if !(0 <= NP) {
		mR = 4
		mS = ge
		mT = g9
		goto ag
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < qJ {
		goto c8
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = qK
	if qK != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
c8:
	qL = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = NQ
	ng = 0
	NR = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[20])))
	eT = Fn3997(m, NR, b+48, 1, ng, ng)
	a = m.M
	if eT == 0 {
		i = 1
		j = 5
		goto a
	}
	qM = 5
	NS = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[19])))
	gf = Fn3998(m, eT, qN)
	a = m.M
	if gf == 0 {
		kY = qM
		kZ = eT
		k0 = ng
		goto Q
	}
	qO = 0
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[1])))
	NV = m.Env.PyDict_SetItem(m, NU, qN, gf)
	a = m.M
	if NV < qO {
		I = qM
		J = eT
		K = gf
		L = qO
		goto d
	}
	qP = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < qP {
		goto c9
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = qQ
	if qQ != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
c9:
	qR = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < qR {
		goto da
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = qS
	if qS != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
da:
	qT = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = NW
	nh = 0
	NX = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[22])))
	eU = Fn3997(m, NX, b+48, 1, nh, nh)
	a = m.M
	if eU == 0 {
		i = 1
		j = 6
		goto a
	}
	qU = 6
	NY = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[21])))
	gg = Fn3998(m, eU, qV)
	a = m.M
	if gg == 0 {
		kY = qU
		kZ = eU
		k0 = nh
		goto Q
	}
	qW = 0
	NZ = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[1])))
	N1 = m.Env.PyDict_SetItem(m, N0, qV, gg)
	a = m.M
	if N1 < qW {
		I = qU
		J = eU
		K = gg
		L = qW
		goto d
	}
	qX = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < qX {
		goto db
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = qY
	if qY != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
db:
	qZ = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < qZ {
		goto dc
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = q0
	if q0 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
dc:
	q1 = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N2
	ni = 0
	N3 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[24])))
	eV = Fn3997(m, N3, b+48, 1, ni, ni)
	a = m.M
	if eV == 0 {
		i = 1
		j = 7
		goto a
	}
	q2 = 7
	N4 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[23])))
	gh = Fn3998(m, eV, q3)
	a = m.M
	if gh == 0 {
		kY = q2
		kZ = eV
		k0 = ni
		goto Q
	}
	q4 = 0
	N5 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[1])))
	N7 = m.Env.PyDict_SetItem(m, N6, q3, gh)
	a = m.M
	if N7 < q4 {
		I = q2
		J = eV
		K = gh
		L = q4
		goto d
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < q5 {
		goto dd
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = q6
	if q6 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
dd:
	q7 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < q7 {
		goto de
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = q8
	if q8 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
de:
	q9 = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N8
	nj = 0
	N9 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[26])))
	eW = Fn3997(m, N9, b+48, 1, nj, nj)
	a = m.M
	if eW == 0 {
		i = 1
		j = 8
		goto a
	}
	ra = 8
	Oa = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[25])))
	gi = Fn3998(m, eW, rb)
	a = m.M
	if gi == 0 {
		kY = ra
		kZ = eW
		k0 = nj
		goto Q
	}
	rc = 0
	Ob = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[1])))
	Od = m.Env.PyDict_SetItem(m, Oc, rb, gi)
	a = m.M
	if Od < rc {
		I = ra
		J = eW
		K = gi
		L = rc
		goto d
	}
	rd = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < rd {
		goto df
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = re
	if re != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
df:
	rf = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < rf {
		goto dg
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = rg
	if rg != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
dg:
	rh = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Oe
	nk = 0
	Of = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[28])))
	eX = Fn3997(m, Of, b+48, 1, nk, nk)
	a = m.M
	if eX == 0 {
		i = 1
		j = 9
		goto a
	}
	ri = 9
	Og = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[27])))
	gj = Fn3998(m, eX, rj)
	a = m.M
	if gj == 0 {
		kY = ri
		kZ = eX
		k0 = nk
		goto Q
	}
	rk = 0
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[1])))
	Oj = m.Env.PyDict_SetItem(m, Oi, rj, gj)
	a = m.M
	if Oj < rk {
		I = ri
		J = eX
		K = gj
		L = rk
		goto d
	}
	rl = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < rl {
		goto dh
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = rm
	if rm != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
dh:
	rn = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < rn {
		goto di
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = ro
	if ro != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
di:
	nl = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ok
	Ol = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[30])))
	Om = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[31])))
	eY = Fn3997(m, Ol, b+48, 1, Om, 2)
	a = m.M
	if eY == 0 {
		i = 1
		j = 11
		goto a
	}
	rp = 11
	On = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[29])))
	gk = Fn3998(m, eY, rq)
	a = m.M
	if gk == 0 {
		f4 = rp
		f5 = eY
		goto D
	}
	rr = 0
	Oo = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[1])))
	Oq = m.Env.PyDict_SetItem(m, Op, rq, gk)
	a = m.M
	if Oq < rr {
		I = rp
		J = eY
		K = gk
		L = rr
		goto d
	}
	rs = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < rs {
		goto dj
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = rt
	if rt != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
dj:
	ru = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < ru {
		goto dk
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = rv
	if rv != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
dk:
	nm = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Or
	Os = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[33])))
	rw = 1
	Ot = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[34])))
	eZ = Fn3997(m, Os, b+48, rw, Ot, rw)
	a = m.M
	if eZ == 0 {
		i = 1
		j = 12
		goto a
	}
	rx = 12
	Ou = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[32])))
	gl = Fn3998(m, eZ, ry)
	a = m.M
	if gl == 0 {
		f4 = rx
		f5 = eZ
		goto D
	}
	rz = 0
	Ov = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[1])))
	Ox = m.Env.PyDict_SetItem(m, Ow, ry, gl)
	a = m.M
	if Ox < rz {
		bd = rx
		be = eZ
		bf = gl
		bg = rz
		goto o
	}
	rA = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < rA {
		goto dl
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = rB
	if rB != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
dl:
	rC = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < rC {
		goto dm
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = rD
	if rD != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
dm:
	lD = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Oy
	Oz = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Oz
	OA = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[37])))
	OB = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[38])))
	bG = Fn3997(m, OA, b+48, 2, OB, 1)
	a = m.M
	if bG == 0 {
		i = 1
		j = 13
		goto a
	}
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[36])))
	lE = 13
	rG = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[35])))
	gm = Fn3998(m, bG, rG)
	a = m.M
	if gm == 0 {
		f4 = lE
		f5 = bG
		goto D
	}
	rH = 0
	OC = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[1])))
	OE = m.Env.PyDict_SetItem(m, OD, rG, gm)
	a = m.M
	if OE < rH {
		a9 = lE
		ba = bG
		bb = gm
		bc = rH
		goto p
	}
	rI = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < rI {
		goto dn
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = rJ
	if rJ != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
dn:
	gn = Fn3998(m, bG, rF)
	a = m.M
	if gn == 0 {
		f4 = lE
		f5 = bG
		goto D
	}
	rK = 0
	OF = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[1])))
	OH = m.Env.PyDict_SetItem(m, OG, rF, gn)
	a = m.M
	if OH < rK {
		bd = lE
		be = bG
		bf = gn
		bg = rK
		goto o
	}
	rL = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < rL {
		goto do
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = rM
	if rM != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
do:
	rN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rN {
		goto dp
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rO
	if rO != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dp:
	nn = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = OI
	OJ = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[40])))
	rP = 1
	OK = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[41])))
	e0 = Fn3997(m, OJ, b+48, rP, OK, rP)
	a = m.M
	if e0 == 0 {
		i = 1
		j = 14
		goto a
	}
	rQ = 14
	OL = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[39])))
	gp = Fn3998(m, e0, rR)
	a = m.M
	if gp == 0 {
		f4 = rQ
		f5 = e0
		goto D
	}
	rS = 0
	OM = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[1])))
	OO = m.Env.PyDict_SetItem(m, ON, rR, gp)
	a = m.M
	if OO < rS {
		bd = rQ
		be = e0
		bf = gp
		bg = rS
		goto o
	}
	rT = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < rT {
		goto dq
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = rU
	if rU != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
dq:
	rV = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < rV {
		goto dr
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = rW
	if rW != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
dr:
	lF = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = OP
	OQ = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = OQ
	OR = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[44])))
	OS = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[45])))
	bH = Fn3997(m, OR, b+48, 2, OS, 1)
	a = m.M
	if bH == 0 {
		i = 1
		j = 15
		goto a
	}
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[43])))
	lG = 15
	rZ = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[42])))
	gq = Fn3998(m, bH, rZ)
	a = m.M
	if gq == 0 {
		f4 = lG
		f5 = bH
		goto D
	}
	r0 = 0
	OT = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[1])))
	OV = m.Env.PyDict_SetItem(m, OU, rZ, gq)
	a = m.M
	if OV < r0 {
		a9 = lG
		ba = bH
		bb = gq
		bc = r0
		goto p
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < r1 {
		goto ds
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = r2
	if r2 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
ds:
	gr = Fn3998(m, bH, rY)
	a = m.M
	if gr == 0 {
		f4 = lG
		f5 = bH
		goto D
	}
	r3 = 0
	OW = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[1])))
	OY = m.Env.PyDict_SetItem(m, OX, rY, gr)
	a = m.M
	if OY < r3 {
		bd = lG
		be = bH
		bf = gr
		bg = r3
		goto o
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < r4 {
		goto dt
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = r5
	if r5 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
dt:
	r6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < r6 {
		goto du
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = r7
	if r7 != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
du:
	OZ = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[18])))
	dY = Fn3999(m, O0)
	a = m.M
	if dY == 0 {
		i = 1
		j = 17
		goto a
	}
	O1 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[46])))
	O2 = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(O2)+72))
	if r9 == 0 {
		goto hx
	}
	O3 = m.T0[r9].(func(*base.Module, int32, int32) int32)(m, dY, r8)
	a = m.M
	e1 = O3
hy:
	if e1 != 0 {
		goto hz
	}
	mR = 17
	mS = dY
	mT = 0
	goto ag
hx:
	O4 = m.Env.PyObject_GetAttr(m, dY, r8)
	a = m.M
	e1 = O4
	goto hy
hz:
	sa = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < sa {
		goto dv
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = sb
	if sb != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dv:
	sc = 0
	O5 = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)+uint32(_consts[47])))
	O7 = m.Env.PyObject_RichCompare(m, e1, O6, int32(5))
	a = m.M
	sd = Fn4000(m, O7)
	a = m.M
	if !(sc <= sd) {
		ax = 17
		ay = e1
		az = 0
		aA = sc
		goto j
	}
	se = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < se {
		goto dw
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = sf
	if sf != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
dw:
	if sd == 0 {
		goto hA
	}
	sg = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O8
	no = 0
	O9 = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[28])))
	e2 = Fn3997(m, O9, b+48, 1, no, no)
	a = m.M
	if e2 != 0 {
		goto hB
	}
	i = 1
	j = 18
	goto a
ac:
	Pk = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[27])))
	ha = Fn3999(m, Pl)
	a = m.M
	if ha == 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Pm = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Pn
	gu = Fn4001(m, ha, b+52, -2147483647)
	a = m.M
	sv = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < sv {
		goto dx
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = sw
	if sw != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
dx:
	if gu == 0 {
		goto ci
	}
	sx = 0
	sy = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[1])))
	Pp = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[49])))
	Pq = m.Env.PyDict_SetItem(m, Po, Pp, gu)
	a = m.M
	if sx <= Pq {
		goto hC
	}
	ax = 22
	ay = gu
	az = 0
	aA = sx
	goto j
dy:
	m.Env.X_Py_Dealloc(m, su)
	a = m.M
	goto ac
hA:
	sn = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Pe
	np = 0
	Pf = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[50])))
	e3 = Fn3997(m, Pf, b+48, 1, np, np)
	a = m.M
	if e3 != 0 {
		goto hD
	}
	i = 1
	j = 20
	goto a
hB:
	Pa = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[48])))
	gs = Fn3998(m, e2, sh)
	a = m.M
	if gs == 0 {
		ax = 18
		ay = e2
		az = 0
		aA = no
		goto j
	}
	si = 0
	Pb = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[1])))
	Pd = m.Env.PyDict_SetItem(m, Pc, sh, gs)
	a = m.M
	if !(si <= Pd) {
		f0 = 18
		f1 = gs
		f2 = e2
		f3 = si
		goto E
	}
	sj = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < sj {
		goto dz
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = sk
	if sk != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
dz:
	sl = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < sl {
		goto ac
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = sm
	if sm == 0 {
		su = e2
		goto dy
	}
	goto ac
hD:
	Pg = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[48])))
	gt = Fn3998(m, e3, so)
	a = m.M
	if gt == 0 {
		ax = 20
		ay = e3
		az = 0
		aA = np
		goto j
	}
	sp = 0
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[1])))
	Pj = m.Env.PyDict_SetItem(m, Pi, so, gt)
	a = m.M
	if !(sp <= Pj) {
		f0 = 20
		f1 = gt
		f2 = e3
		f3 = sp
		goto E
	}
	sq = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < sq {
		goto dA
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = sr
	if sr != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
dA:
	ss = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < ss {
		goto ac
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = st
	if st != 0 {
		goto ac
	}
	su = e3
	goto dy
hC:
	sz = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < sz {
		goto dB
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = sA
	if sA != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
dB:
	sB = 0
	lH = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[4])))
	sC = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[51])))
	Ps = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[52])))
	Pt = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[53])))
	ao = Fn4002(m, sB, Pr, sC, sC, Ps, Pt)
	a = m.M
	if ao == 0 {
		i = 1
		j = 26
		goto a
	}
	nq = 26
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ == 0 {
		T = nq
		U = ao
		V = sB
		goto f
	}
	sD = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[54])))
	Pv = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[55])))
	Pw = m.Env.PyDict_SetItem(m, dZ, Pu, Pv)
	a = m.M
	if Pw < 0 {
		goto cj
	}
	Px = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Py = m.G9
	Pz = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[56])))
	if Px != Py {
		goto hE
	}
	PA = m.Env.PyDict_SetItem(m, ao, sE, dZ)
	a = m.M
	sF = PA
hF:
	if sF < 0 {
		goto cj
	}
	sG = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < sG {
		goto dC
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = sH
	if sH != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
dC:
	sI = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[4])))
	PD = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[51])))
	PE = m.G8
	bh = Fn4003(m, PE, PD, PC, ao)
	a = m.M
	if bh == 0 {
		bw = nq
		bx = ao
		goto t
	}
	PF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	lI = 25
	PG = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[23])))
	gv = Fn3999(m, PH)
	a = m.M
	if gv == 0 {
		T = lI
		U = ao
		V = bh
		goto f
	}
	PI = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PI
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nr
	PJ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[57])))
	if e4 != 0 {
		goto hG
	}
	pt = lI
	pu = gv
	pv = ao
	pw = nr
	px = bh
	goto aq
hE:
	PB = m.Env.PyObject_SetItem(m, ao, sE, dZ)
	a = m.M
	sF = PB
	goto hF
hG:
	sJ = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < sJ {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = sJ + 1
hH:
	hb = m.Env.PyObject_Vectorcall(m, gv, b+52, int32(-2147483648), e4)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < sK {
		goto dD
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = sL
	if sL != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
dD:
	sM = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < sM {
		goto dE
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = sN
	if sN != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
dE:
	if hb == 0 {
		LB = lI
		LC = ao
		LD = nr
		LE = bh
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gw = Fn4001(m, hb, b+52, -2147483647)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < sO {
		goto dF
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = sP
	if sP != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
dF:
	if gw == 0 {
		T = lI
		U = ao
		V = bh
		goto f
	}
	sQ = 0
	sR = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[1])))
	PL = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[51])))
	PM = m.Env.PyDict_SetItem(m, PK, PL, gw)
	a = m.M
	if !(sQ <= PM) {
		aC = 26
		aD = gw
		aE = ao
		aF = sQ
		aG = bh
		goto k
	}
	sS = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < sS {
		goto dG
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = sT
	if sT != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
dG:
	sU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < sU {
		goto dH
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = sV
	if sV != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dH:
	sW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < sW {
		goto dI
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = sX
	if sX != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dI:
	sY = 0
	lJ = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[4])))
	sZ = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[58])))
	PO = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[52])))
	PP = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[59])))
	ap = Fn4002(m, sY, PN, sZ, sZ, PO, PP)
	a = m.M
	if ap == 0 {
		i = 1
		j = 35
		goto a
	}
	ns = 35
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		T = ns
		U = ap
		V = sY
		goto f
	}
	s0 = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[60])))
	PR = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[55])))
	PS = m.Env.PyDict_SetItem(m, bi, PQ, PR)
	a = m.M
	if PS < 0 {
		goto S
	}
	s1 = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[61])))
	PU = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[62])))
	PV = m.Env.PyDict_SetItem(m, bi, PT, PU)
	a = m.M
	if PV < 0 {
		goto S
	}
	s2 = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[63])))
	PX = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[64])))
	PY = m.Env.PyDict_SetItem(m, bi, PW, PX)
	a = m.M
	if PY < 0 {
		goto S
	}
	s3 = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[54])))
	P0 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[55])))
	P1 = m.Env.PyDict_SetItem(m, bi, PZ, P0)
	a = m.M
	if P1 < 0 {
		goto S
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	P3 = m.G9
	P4 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(P4)+uint32(_consts[56])))
	if P2 != P3 {
		goto hI
	}
	P5 = m.Env.PyDict_SetItem(m, ap, s4, bi)
	a = m.M
	s5 = P5
hJ:
	if s5 < 0 {
		goto S
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < s6 {
		goto dJ
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = s7
	if s7 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dJ:
	s8 = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[4])))
	P8 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[58])))
	P9 = m.G8
	bj = Fn4003(m, P9, P8, P7, ap)
	a = m.M
	if bj == 0 {
		bw = ns
		bx = ap
		goto t
	}
	Qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	lK = 34
	Qb = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[23])))
	gx = Fn3999(m, Qc)
	a = m.M
	if gx == 0 {
		T = lK
		U = ap
		V = bj
		goto f
	}
	Qd = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Qd
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nt
	Qe = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[57])))
	if e5 != 0 {
		goto hK
	}
	pn = lK
	po = ap
	pp = nt
	pq = gx
	pr = bj
	goto ar
hI:
	P6 = m.Env.PyObject_SetItem(m, ap, s4, bi)
	a = m.M
	s5 = P6
	goto hJ
hK:
	s9 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < s9 {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = s9 + 1
hL:
	hc = m.Env.PyObject_Vectorcall(m, gx, b+52, int32(-2147483648), e5)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < ta {
		goto dK
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = tb
	if tb != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
dK:
	tc = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < tc {
		goto dL
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = td
	if td != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
dL:
	if hc == 0 {
		Lx = lK
		Ly = ap
		Lz = nt
		LA = bj
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gy = Fn4001(m, hc, b+52, -2147483647)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < te {
		goto dM
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = tf
	if tf != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
dM:
	if gy == 0 {
		T = lK
		U = ap
		V = bj
		goto f
	}
	tg = 0
	th = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[1])))
	Qg = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[58])))
	Qh = m.Env.PyDict_SetItem(m, Qf, Qg, gy)
	a = m.M
	if !(tg <= Qh) {
		aC = 35
		aD = gy
		aE = ap
		aF = tg
		aG = bj
		goto k
	}
	ti = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ti {
		goto dN
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = tj
	if tj != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
dN:
	tk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < tk {
		goto dO
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = tl
	if tl != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
dO:
	tm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < tm {
		goto dP
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = tn
	if tn != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
dP:
	to = 0
	lL = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[4])))
	tp = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[65])))
	Qj = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[52])))
	Qk = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[66])))
	at = Fn4002(m, to, Qi, tp, tp, Qj, Qk)
	a = m.M
	if at == 0 {
		i = 1
		j = 53
		goto a
	}
	nu = 53
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		T = nu
		U = at
		V = to
		goto f
	}
	tq = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[67])))
	Qm = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[68])))
	Qn = m.Env.PyDict_SetItem(m, bI, Ql, Qm)
	a = m.M
	if Qn < 0 {
		goto ah
	}
	tr = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[69])))
	Qp = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[70])))
	Qq = m.Env.PyDict_SetItem(m, bI, Qo, Qp)
	a = m.M
	if Qq < 0 {
		goto ah
	}
	ts = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[54])))
	Qs = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[55])))
	Qt = m.Env.PyDict_SetItem(m, bI, Qr, Qs)
	a = m.M
	if Qt < 0 {
		goto ah
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	Qv = m.G9
	Qw = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(Qw)+uint32(_consts[56])))
	if Qu != Qv {
		goto hM
	}
	Qx = m.Env.PyDict_SetItem(m, at, tt, bI)
	a = m.M
	tu = Qx
hN:
	if tu < 0 {
		goto ah
	}
	tv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < tv {
		goto dQ
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = tw
	if tw != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dQ:
	tx = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[4])))
	QA = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[65])))
	QB = m.G8
	bJ = Fn4003(m, QB, QA, Qz, at)
	a = m.M
	if bJ == 0 {
		bw = nu
		bx = at
		goto t
	}
	QC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	nv = 52
	QD = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[23])))
	gz = Fn3999(m, QE)
	a = m.M
	if gz == 0 {
		T = nv
		U = at
		V = bJ
		goto f
	}
	QF = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = QF
	ty = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ty
	QG = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[57])))
	if e6 != 0 {
		goto hO
	}
	tE = gz
hP:
	a3 = nv
	a4 = at
	a5 = ty
	a6 = 0
	a7 = bJ
	a8 = tE
	goto q
hM:
	Qy = m.Env.PyObject_SetItem(m, at, tt, bI)
	a = m.M
	tu = Qy
	goto hN
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gA = Fn4001(m, hd, b+52, -2147483647)
	a = m.M
	tF = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < tF {
		goto dR
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = tG
	if tG != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
dR:
	if gA == 0 {
		T = nv
		U = at
		V = bJ
		goto f
	}
	tH = 0
	tI = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[1])))
	QI = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[65])))
	QJ = m.Env.PyDict_SetItem(m, QH, QI, gA)
	a = m.M
	if tH <= QJ {
		goto hR
	}
	aC = 53
	aD = gA
	aE = at
	aF = tH
	aG = bJ
	goto k
hO:
	tz = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < tz {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = tz + 1
hS:
	hd = m.Env.PyObject_Vectorcall(m, gz, b+52, int32(-2147483648), e6)
	a = m.M
	tA = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < tA {
		goto dS
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = tB
	if tB != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
dS:
	tC = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < tC {
		goto dT
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = tD
	if tD != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
dT:
	if hd != 0 {
		goto hQ
	}
	tE = 0
	goto hP
hR:
	tJ = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < tJ {
		goto dU
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = tK
	if tK != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
dU:
	tL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < tL {
		goto dV
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = tM
	if tM != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dV:
	tN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < tN {
		goto dW
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = tO
	if tO != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
dW:
	tP = 0
	lM = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[4])))
	tQ = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[71])))
	QL = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[52])))
	QM = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[72])))
	aq = Fn4002(m, tP, QK, tQ, tQ, QL, QM)
	a = m.M
	if aq == 0 {
		i = 1
		j = 67
		goto a
	}
	nw = 67
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		T = nw
		U = aq
		V = tP
		goto f
	}
	tR = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[54])))
	QO = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[55])))
	QP = m.Env.PyDict_SetItem(m, bU, QN, QO)
	a = m.M
	if QP < 0 {
		goto as
	}
	tS = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[73])))
	QR = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[65])))
	QS = m.Env.PyDict_SetItem(m, bU, QQ, QR)
	a = m.M
	if QS < 0 {
		goto as
	}
	QT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	QU = m.G9
	QV = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[56])))
	if QT != QU {
		goto hT
	}
	QW = m.Env.PyDict_SetItem(m, aq, tT, bU)
	a = m.M
	tU = QW
hU:
	if tU < 0 {
		goto as
	}
	tV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tV {
		goto dX
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tW
	if tW != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
dX:
	tX = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[4])))
	QZ = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[71])))
	Q0 = m.G8
	bk = Fn4003(m, Q0, QZ, QY, aq)
	a = m.M
	if bk == 0 {
		bw = nw
		bx = aq
		goto t
	}
	Q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	lN = 66
	Q2 = m.G1
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[23])))
	gB = Fn3999(m, Q3)
	a = m.M
	if gB == 0 {
		T = lN
		U = aq
		V = bk
		goto f
	}
	Q4 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q4
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nx
	Q5 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[57])))
	if e7 != 0 {
		goto hV
	}
	pt = lN
	pu = gB
	pv = aq
	pw = nx
	px = bk
	goto aq
hT:
	QX = m.Env.PyObject_SetItem(m, aq, tT, bU)
	a = m.M
	tU = QX
	goto hU
hV:
	tY = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < tY {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = tY + 1
hW:
	he = m.Env.PyObject_Vectorcall(m, gB, b+52, int32(-2147483648), e7)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < tZ {
		goto dY
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = t0
	if t0 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
dY:
	t1 = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < t1 {
		goto dZ
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = t2
	if t2 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
dZ:
	if he == 0 {
		LB = lN
		LC = aq
		LD = nx
		LE = bk
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gC = Fn4001(m, he, b+52, -2147483647)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < t3 {
		goto d0
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = t4
	if t4 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
d0:
	if gC == 0 {
		T = lN
		U = aq
		V = bk
		goto f
	}
	t5 = 0
	t6 = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[1])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[71])))
	Q8 = m.Env.PyDict_SetItem(m, Q6, Q7, gC)
	a = m.M
	if !(t5 <= Q8) {
		aC = 67
		aD = gC
		aE = aq
		aF = t5
		aG = bk
		goto k
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < t7 {
		goto d1
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = t8
	if t8 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
d1:
	t9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < t9 {
		goto d2
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ua
	if ua != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
d2:
	ub = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ub {
		goto d3
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = uc
	if uc != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
d3:
	ud = 0
	lO = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[4])))
	ue = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[74])))
	Ra = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[52])))
	Rb = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[75])))
	ar = Fn4002(m, ud, Q9, ue, ue, Ra, Rb)
	a = m.M
	if ar == 0 {
		i = 1
		j = 79
		goto a
	}
	ny = 79
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 == 0 {
		T = ny
		U = ar
		V = ud
		goto f
	}
	uf = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[54])))
	Rd = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[55])))
	Re = m.Env.PyDict_SetItem(m, d0, Rc, Rd)
	a = m.M
	if Re < 0 {
		goto cm
	}
	Rf = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Rg = m.G9
	Rh = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[56])))
	if Rf != Rg {
		goto hX
	}
	Ri = m.Env.PyDict_SetItem(m, ar, ug, d0)
	a = m.M
	uh = Ri
hY:
	if uh < 0 {
		goto cm
	}
	ui = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ui {
		goto d4
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = uj
	if uj != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
d4:
	uk = m.G1
	Rk = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[4])))
	Rl = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[74])))
	Rm = m.G8
	bl = Fn4003(m, Rm, Rl, Rk, ar)
	a = m.M
	if bl == 0 {
		bw = ny
		bx = ar
		goto t
	}
	Rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	lP = 78
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[23])))
	gD = Fn3999(m, Rp)
	a = m.M
	if gD == 0 {
		T = lP
		U = ar
		V = bl
		goto f
	}
	Rq = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Rq
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nz
	Rr = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(Rr)+uint32(_consts[57])))
	if e8 != 0 {
		goto hZ
	}
	pn = lP
	po = ar
	pp = nz
	pq = gD
	pr = bl
	goto ar
hX:
	Rj = m.Env.PyObject_SetItem(m, ar, ug, d0)
	a = m.M
	uh = Rj
	goto hY
hZ:
	ul = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < ul {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = ul + 1
h0:
	hf = m.Env.PyObject_Vectorcall(m, gD, b+52, int32(-2147483648), e8)
	a = m.M
	um = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < um {
		goto d5
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = un
	if un != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
d5:
	uo = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < uo {
		goto d6
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = up
	if up != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
d6:
	if hf == 0 {
		Lx = lP
		Ly = ar
		Lz = nz
		LA = bl
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gE = Fn4001(m, hf, b+52, -2147483647)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < uq {
		goto d7
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = ur
	if ur != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
d7:
	if gE == 0 {
		T = lP
		U = ar
		V = bl
		goto f
	}
	us = 0
	ut = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[1])))
	Rt = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[74])))
	Ru = m.Env.PyDict_SetItem(m, Rs, Rt, gE)
	a = m.M
	if !(us <= Ru) {
		aC = 79
		aD = gE
		aE = ar
		aF = us
		aG = bl
		goto k
	}
	uu = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < uu {
		goto d8
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = uv
	if uv != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
d8:
	uw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < uw {
		goto d9
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ux
	if ux != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
d9:
	uy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < uy {
		goto ea
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = uz
	if uz != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ea:
	uA = 0
	nA = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[4])))
	uB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[76])))
	Rw = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[52])))
	r = Fn4002(m, uA, Rv, uB, uB, Rw, uA)
	a = m.M
	if r == 0 {
		i = 1
		j = 88
		goto a
	}
	Rx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ry = m.G9
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[77])))
	uE = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[78])))
	if Rx != Ry {
		goto h1
	}
	Rz = m.Env.PyDict_SetItem(m, r, uE, uD)
	a = m.M
	uF = Rz
h2:
	nB = 0
	if nB <= uF {
		goto h3
	}
	ax = 89
	ay = r
	az = 0
	aA = nB
	goto j
h1:
	RA = m.Env.PyObject_SetItem(m, r, uE, uD)
	a = m.M
	uF = RA
	goto h2
h3:
	uG = 91
	d1 = m.Env.PyDict_New(m)
	a = m.M
	if d1 == 0 {
		T = uG
		U = r
		V = nB
		goto f
	}
	uH = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[79])))
	RC = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[76])))
	RD = m.Env.PyDict_SetItem(m, d1, RB, RC)
	a = m.M
	if RD < 0 {
		goto cn
	}
	hg = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[80])))
	RF = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[52])))
	RG = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[1])))
	RH = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[81])))
	d2 = Fn4004(m, hg+724544, 1, RE, RF, RG, RH)
	a = m.M
	if d2 == 0 {
		goto cn
	}
	RI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+76)) = d1
	hh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hh {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hh + 1
	if hh == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hh
	if hh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aJ:
	uI = 0
	RJ = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[82])))
	RL = Fn4005(m, r, RK, d2)
	a = m.M
	if !(uI <= RL) {
		f0 = 91
		f1 = d2
		f2 = r
		f3 = uI
		goto E
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < uJ {
		goto eb
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = uK
	if uK != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
eb:
	bV = m.Env.PyDict_New(m)
	a = m.M
	if bV == 0 {
		bw = 97
		bx = r
		goto t
	}
	uL = 0
	uM = 97
	uN = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[79])))
	RN = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[83])))
	RO = m.Env.PyDict_SetItem(m, bV, RM, RN)
	a = m.M
	if RO < uL {
		a9 = uM
		ba = bV
		bb = r
		bc = uL
		goto p
	}
	hi = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[84])))
	RQ = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[52])))
	RR = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[1])))
	RS = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[85])))
	bW = Fn4004(m, hi+724560, 0, RP, RQ, RR, RS)
	a = m.M
	if bW == 0 {
		f0 = uM
		f1 = bV
		f2 = r
		f3 = 0
		goto E
	}
	RT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = bV
	hj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hj + 1
	if hj == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hj
	if hj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aK:
	RU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	RV = m.G9
	RW = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[86])))
	if RU != RV {
		goto h4
	}
	RX = m.Env.PyDict_SetItem(m, r, uO, bW)
	a = m.M
	uP = RX
h5:
	uQ = 0
	if uQ <= uP {
		goto h6
	}
	ax = 97
	ay = r
	az = uQ
	aA = bW
	goto j
h4:
	RY = m.Env.PyObject_SetItem(m, r, uO, bW)
	a = m.M
	uP = RY
	goto h5
h6:
	uR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < uR {
		goto ec
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = uS
	if uS != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ec:
	nC = 101
	bX = m.Env.PyDict_New(m)
	a = m.M
	if bX == 0 {
		bw = nC
		bx = r
		goto t
	}
	uT = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[79])))
	R0 = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[68])))
	R1 = m.Env.PyDict_SetItem(m, bX, RZ, R0)
	a = m.M
	if R1 < 0 {
		T = nC
		U = r
		V = bX
		goto f
	}
	hk = m.G1
	uU = 0
	R2 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[87])))
	R3 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[52])))
	R4 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[1])))
	R5 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[88])))
	bY = Fn4004(m, hk+724576, uU, R2, R3, R4, R5)
	a = m.M
	if bY == uU {
		T = nC
		U = r
		V = bX
		goto f
	}
	R6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = bX
	hl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hl + 1
	if hl == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hl
	if hl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aL:
	R7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	R8 = m.G9
	R9 = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[89])))
	if R7 != R8 {
		goto h7
	}
	Sa = m.Env.PyDict_SetItem(m, r, uV, bY)
	a = m.M
	uW = Sa
h8:
	uX = 0
	if uX <= uW {
		goto h9
	}
	f0 = 101
	f1 = bY
	f2 = r
	f3 = uX
	goto E
h7:
	Sb = m.Env.PyObject_SetItem(m, r, uV, bY)
	a = m.M
	uW = Sb
	goto h8
h9:
	uY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < uY {
		goto ed
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = uZ
	if uZ != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ed:
	bZ = m.Env.PyDict_New(m)
	a = m.M
	if bZ == 0 {
		bw = 105
		bx = r
		goto t
	}
	nD = 0
	u0 = 105
	u1 = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[79])))
	Sd = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[83])))
	Se = m.Env.PyDict_SetItem(m, bZ, Sc, Sd)
	a = m.M
	if Se < nD {
		a9 = u0
		ba = bZ
		bb = r
		bc = nD
		goto p
	}
	hm = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[90])))
	Sg = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[52])))
	Sh = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[1])))
	Si = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[91])))
	b0 = Fn4004(m, hm+724592, 8, Sf, Sg, Sh, Si)
	a = m.M
	if b0 == 0 {
		nE = 0
		kR = u0
		kS = bZ
		kT = nE
		kU = r
		kV = nE
		kW = nD
		kX = nE
		goto R
	}
	Sj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = bZ
	hn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hn {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hn + 1
	if hn == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hn
	if hn != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aM:
	Sk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Sl = m.G9
	Sm = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[92])))
	if Sk != Sl {
		goto ia
	}
	Sn = m.Env.PyDict_SetItem(m, r, u2, b0)
	a = m.M
	u3 = Sn
ib:
	u4 = 0
	if u4 <= u3 {
		goto ic
	}
	ax = 105
	ay = r
	az = u4
	aA = b0
	goto j
ia:
	So = m.Env.PyObject_SetItem(m, r, u2, b0)
	a = m.M
	u3 = So
	goto ib
ic:
	u5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < u5 {
		goto ee
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = u6
	if u6 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ee:
	nF = 115
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		bw = nF
		bx = r
		goto t
	}
	u7 = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[79])))
	Sq = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[51])))
	Sr = m.Env.PyDict_SetItem(m, b1, Sp, Sq)
	a = m.M
	if Sr < 0 {
		T = nF
		U = r
		V = b1
		goto f
	}
	ho = m.G1
	u8 = 0
	Ss = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[93])))
	St = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[52])))
	Su = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[1])))
	Sv = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[94])))
	b2 = Fn4004(m, ho+724608, u8, Ss, St, Su, Sv)
	a = m.M
	if b2 == u8 {
		T = nF
		U = r
		V = b1
		goto f
	}
	Sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = b1
	hp = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hp + 1
	if hp == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hp
	if hp != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aN:
	Sx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Sy = m.G9
	Sz = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[95])))
	if Sx != Sy {
		goto id
	}
	SA = m.Env.PyDict_SetItem(m, r, u9, b2)
	a = m.M
	va = SA
ie:
	vb = 0
	if vb <= va {
		goto ig
	}
	f0 = 115
	f1 = b2
	f2 = r
	f3 = vb
	goto E
id:
	SB = m.Env.PyObject_SetItem(m, r, u9, b2)
	a = m.M
	va = SB
	goto ie
ig:
	vc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < vc {
		goto ef
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = vd
	if vd != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ef:
	ve = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[4])))
	SD = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[76])))
	SE = m.G8
	e9 = Fn4003(m, SE, SD, SC, r)
	a = m.M
	if e9 == 0 {
		bw = 88
		bx = r
		goto t
	}
	SF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	vf = 0
	vg = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[1])))
	SH = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[76])))
	SI = m.Env.PyDict_SetItem(m, SG, SH, e9)
	a = m.M
	if !(vf <= SI) {
		f0 = 88
		f1 = e9
		f2 = r
		f3 = vf
		goto E
	}
	vh = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < vh {
		goto eg
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = vi
	if vi != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
eg:
	vj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < vj {
		goto eh
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = vk
	if vk != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
eh:
	SJ = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[76])))
	gF = Fn3999(m, SK)
	a = m.M
	if gF == 0 {
		i = 1
		j = 120
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	ah = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ah == 0 {
		bw = 120
		bx = gF
		goto t
	}
	vl = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < vl {
		goto ei
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = vm
	if vm != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
ei:
	vn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < vn {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = vn + 1
ih:
	lQ = 120
	N = Fn4006(m, ah)
	a = m.M
	if N == 0 {
		gG = 0
		t = lQ
		s = ah
		u = gG
		v = ah
		w = gG
		x = gG
		y = gG
		z = gG
		A = gG
		goto b
	}
	vo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < vo {
		goto ej
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = vp
	if vp != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ej:
	Q = Fn4007(m, N)
	a = m.M
	if Q == 0 {
		dU = lQ
		dV = ah
		dW = 0
		dX = N
		goto v
	}
	vq = 0
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[96])))
	SL = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[52])))
	l = Fn4002(m, Q, N, vs, vs, SL, vq)
	a = m.M
	if l == 0 {
		lR = 0
		t = lQ
		s = ah
		u = lR
		v = Q
		w = vq
		x = lR
		y = lR
		z = N
		A = lR
		goto b
	}
	if N == ah {
		goto ii
	}
	SM = m.G1
	SN = m.Env.PyDict_SetItemString(m, l, SM+106098, ah)
	a = m.M
	if SN < 0 {
		dP = lQ
		dQ = ah
		dR = Q
		dS = l
		dT = N
		goto w
	}
ii:
	vt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < vt {
		goto ek
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = vu
	if vu != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ek:
	SO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	SP = m.G9
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[97])))
	vx = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[78])))
	if SO != SP {
		goto ij
	}
	SQ = m.Env.PyDict_SetItem(m, l, vx, vw)
	a = m.M
	vy = SQ
ik:
	nG = 0
	if nG <= vy {
		goto il
	}
	a3 = 121
	a4 = Q
	a5 = nG
	a6 = l
	a7 = N
	a8 = 0
	goto q
ij:
	SR = m.Env.PyObject_SetItem(m, l, vx, vw)
	a = m.M
	vy = SR
	goto ik
il:
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		a3 = 123
		a4 = Q
		a5 = nG
		a6 = l
		a7 = N
		a8 = 0
		goto q
	}
	vz = 123
	vA = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[79])))
	ST = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[48])))
	SU = m.Env.PyDict_SetItem(m, b3, SS, ST)
	a = m.M
	if !(0 <= SU) {
		ab = vz
		ac = b3
		ad = Q
		ae = 0
		af = l
		ag = N
		goto g
	}
	hq = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[98])))
	SW = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[52])))
	SX = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[1])))
	SY = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[99])))
	d3 = Fn4004(m, hq+724624, 1, SV, SW, SX, SY)
	a = m.M
	if d3 == 0 {
		dP = vz
		dQ = b3
		dR = Q
		dS = l
		dT = N
		goto w
	}
	SZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+76)) = b3
	hr = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hr {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hr + 1
	if hr == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hr
	if hr != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aO:
	vB = 0
	S0 = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[82])))
	S2 = Fn4005(m, l, S1, d3)
	a = m.M
	if !(vB <= S2) {
		a3 = 123
		a4 = Q
		a5 = d3
		a6 = l
		a7 = N
		a8 = vB
		goto q
	}
	vC = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < vC {
		goto el
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = vD
	if vD != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
el:
	vE = 126
	d4 = m.Env.PyDict_New(m)
	a = m.M
	if d4 == 0 {
		eQ = vE
		goto z
	}
	vF = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[79])))
	S4 = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[83])))
	S5 = m.Env.PyDict_SetItem(m, d4, S3, S4)
	a = m.M
	if S5 < 0 {
		goto cq
	}
	hs = m.G1
	vG = 0
	S6 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[100])))
	S7 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[52])))
	S8 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[1])))
	S9 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[101])))
	b4 = Fn4004(m, hs+724640, vG, S6, S7, S8, S9)
	a = m.M
	if b4 == vG {
		goto cq
	}
	Ta = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = d4
	ht = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < ht {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = ht + 1
	if ht == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = ht
	if ht != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
aP:
	Tb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Tc = m.G9
	Td = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[102])))
	if Tb != Tc {
		goto im
	}
	Te = m.Env.PyDict_SetItem(m, l, vH, b4)
	a = m.M
	vI = Te
in:
	vJ = 0
	if vJ <= vI {
		goto io
	}
	ab = 126
	ac = b4
	ad = Q
	ae = vJ
	af = l
	ag = N
	goto g
im:
	Tf = m.Env.PyObject_SetItem(m, l, vH, b4)
	a = m.M
	vI = Tf
	goto in
io:
	vK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < vK {
		goto em
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = vL
	if vL != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
em:
	nH = 130
	d5 = m.Env.PyDict_New(m)
	a = m.M
	if d5 == 0 {
		eQ = nH
		goto z
	}
	vM = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[79])))
	Th = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[76])))
	Ti = m.Env.PyDict_SetItem(m, d5, Tg, Th)
	a = m.M
	if Ti < 0 {
		goto cr
	}
	hu = m.G1
	vN = 0
	Tj = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[103])))
	Tk = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[52])))
	Tl = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[1])))
	Tm = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[104])))
	fa = Fn4004(m, hu+724656, vN, Tj, Tk, Tl, Tm)
	a = m.M
	if fa == vN {
		goto cr
	}
	Tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+76)) = d5
	hv = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < hv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = hv + 1
	if hv == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = hv
	if hv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	To = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fa
	fb = Fn4001(m, Tp, b+52, -2147483647)
	a = m.M
	vO = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < vO {
		goto en
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = vP
	if vP != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
en:
	if fb == 0 {
		eQ = nH
		goto z
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Tr = m.G9
	Ts = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[106])))
	if Tq != Tr {
		goto ip
	}
	Tt = m.Env.PyDict_SetItem(m, l, vQ, fb)
	a = m.M
	vR = Tt
iq:
	vS = 0
	if vS <= vR {
		goto ir
	}
	ab = 130
	ac = fb
	ad = Q
	ae = vS
	af = l
	ag = N
	goto g
ip:
	Tu = m.Env.PyObject_SetItem(m, l, vQ, fb)
	a = m.M
	vR = Tu
	goto iq
ir:
	vT = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < vT {
		goto eo
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = vU
	if vU != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
eo:
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		eQ = 139
		goto z
	}
	vV = 0
	vW = 139
	vX = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[79])))
	Tw = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[83])))
	Tx = m.Env.PyDict_SetItem(m, b5, Tv, Tw)
	a = m.M
	if Tx < vV {
		g0 = vW
		g1 = b5
		g2 = Q
		g3 = vV
		g4 = l
		g5 = N
		goto H
	}
	hw = m.G1
	vY = 0
	Ty = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[107])))
	Tz = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[52])))
	TA = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[1])))
	TB = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[108])))
	b6 = Fn4004(m, hw+724672, vY, Ty, Tz, TA, TB)
	a = m.M
	if b6 == vY {
		dP = vW
		dQ = b5
		dR = Q
		dS = l
		dT = N
		goto w
	}
	TC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = b5
	hx = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = hx + 1
	if hx == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = hx
	if hx != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aR:
	TD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	TE = m.G9
	TF = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[86])))
	if TD != TE {
		goto is
	}
	TG = m.Env.PyDict_SetItem(m, l, vZ, b6)
	a = m.M
	v0 = TG
it:
	v1 = 0
	if v1 <= v0 {
		goto iu
	}
	a3 = 139
	a4 = Q
	a5 = v1
	a6 = l
	a7 = N
	a8 = b6
	goto q
is:
	TH = m.Env.PyObject_SetItem(m, l, vZ, b6)
	a = m.M
	v0 = TH
	goto it
iu:
	v2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < v2 {
		goto ep
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = v3
	if v3 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ep:
	v4 = 145
	d6 = m.Env.PyDict_New(m)
	a = m.M
	if d6 == 0 {
		eQ = v4
		goto z
	}
	v5 = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[79])))
	TJ = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[68])))
	TK = m.Env.PyDict_SetItem(m, d6, TI, TJ)
	a = m.M
	if TK < 0 {
		goto cs
	}
	hy = m.G1
	v6 = 0
	TL = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[109])))
	TM = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[52])))
	TN = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[1])))
	TO = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[110])))
	b7 = Fn4004(m, hy+724688, v6, TL, TM, TN, TO)
	a = m.M
	if b7 == v6 {
		goto cs
	}
	TP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = d6
	hz = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < hz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = hz + 1
	if hz == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = hz
	if hz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
aS:
	TQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	TR = m.G9
	TS = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[89])))
	if TQ != TR {
		goto iv
	}
	TT = m.Env.PyDict_SetItem(m, l, v7, b7)
	a = m.M
	v8 = TT
iw:
	v9 = 0
	if v9 <= v8 {
		goto ix
	}
	ab = 145
	ac = b7
	ad = Q
	ae = v9
	af = l
	ag = N
	goto g
iv:
	TU = m.Env.PyObject_SetItem(m, l, v7, b7)
	a = m.M
	v8 = TU
	goto iw
ix:
	wa = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < wa {
		goto eq
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = wb
	if wb != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
eq:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		eQ = 151
		goto z
	}
	nI = 0
	wc = 151
	wd = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[79])))
	TW = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[83])))
	TX = m.Env.PyDict_SetItem(m, b8, TV, TW)
	a = m.M
	if TX < nI {
		g0 = wc
		g1 = b8
		g2 = Q
		g3 = nI
		g4 = l
		g5 = N
		goto H
	}
	hA = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[111])))
	TZ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[52])))
	T1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	T2 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[112])))
	b9 = Fn4004(m, hA+724704, 8, TY, TZ, T1, T2)
	a = m.M
	if b9 == 0 {
		nJ = 0
		t = wc
		s = b8
		u = nJ
		v = Q
		w = nI
		x = nJ
		y = l
		z = N
		A = nJ
		goto b
	}
	T3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = b8
	hB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hB + 1
	if hB == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hB
	if hB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aT:
	T4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T5 = m.G9
	T6 = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[92])))
	if T4 != T5 {
		goto iy
	}
	T7 = m.Env.PyDict_SetItem(m, l, we, b9)
	a = m.M
	wf = T7
iz:
	wg = 0
	if wg <= wf {
		goto iA
	}
	a3 = 151
	a4 = Q
	a5 = wg
	a6 = l
	a7 = N
	a8 = b9
	goto q
iy:
	T8 = m.Env.PyObject_SetItem(m, l, we, b9)
	a = m.M
	wf = T8
	goto iz
iA:
	wh = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < wh {
		goto er
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = wi
	if wi != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
er:
	wj = 154
	d7 = m.Env.PyDict_New(m)
	a = m.M
	if d7 == 0 {
		eQ = wj
		goto z
	}
	wk = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[79])))
	Ua = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[51])))
	Ub = m.Env.PyDict_SetItem(m, d7, T9, Ua)
	a = m.M
	if Ub < 0 {
		goto ct
	}
	hC = m.G1
	wl = 0
	Uc = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[113])))
	Ud = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[52])))
	Ue = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[1])))
	Uf = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[114])))
	ca = Fn4004(m, hC+724720, wl, Uc, Ud, Ue, Uf)
	a = m.M
	if ca == wl {
		goto ct
	}
	Ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = d7
	hD = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < hD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = hD + 1
	if hD == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = hD
	if hD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
aU:
	Uh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Ui = m.G9
	Uj = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[95])))
	if Uh != Ui {
		goto iB
	}
	Uk = m.Env.PyDict_SetItem(m, l, wm, ca)
	a = m.M
	wn = Uk
iC:
	wo = 0
	if wo <= wn {
		goto iD
	}
	ab = 154
	ac = ca
	ad = Q
	ae = wo
	af = l
	ag = N
	goto g
iB:
	Ul = m.Env.PyObject_SetItem(m, l, wm, ca)
	a = m.M
	wn = Ul
	goto iC
iD:
	wp = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < wp {
		goto es
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = wq
	if wq != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
es:
	Um = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[96])))
	fc = Fn4003(m, Q, Un, N, l)
	a = m.M
	if fc == 0 {
		eQ = 120
		goto z
	}
	Uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fc)
	a = m.M
	wr = 0
	ws = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[1])))
	Uq = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[96])))
	Ur = m.Env.PyDict_SetItem(m, Up, Uq, fc)
	a = m.M
	if !(wr <= Ur) {
		ab = 120
		ac = fc
		ad = Q
		ae = wr
		af = l
		ag = N
		goto g
	}
	wt = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < wt {
		goto et
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = wu
	if wu != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
et:
	wv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < wv {
		goto eu
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ww
	if ww != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
eu:
	wx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < wx {
		goto ev
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = wy
	if wy != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ev:
	wz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < wz {
		goto ew
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = wA
	if wA != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ew:
	wB = 0
	nK = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[4])))
	wC = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[115])))
	Ut = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[52])))
	h = Fn4002(m, wB, Us, wC, wC, Ut, wB)
	a = m.M
	if h == 0 {
		i = 1
		j = 161
		goto a
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Uv = m.G9
	wD = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[77])))
	wF = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[78])))
	if Uu != Uv {
		goto iE
	}
	Uw = m.Env.PyDict_SetItem(m, h, wF, wE)
	a = m.M
	wG = Uw
iF:
	nL = 0
	if nL <= wG {
		goto iG
	}
	eN = 162
	eO = nL
	eP = h
	goto A
iE:
	Ux = m.Env.PyObject_SetItem(m, h, wF, wE)
	a = m.M
	wG = Ux
	goto iF
iG:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		eN = 164
		eO = nL
		eP = h
		goto A
	}
	nM = 164
	Uy = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[116])))
	UA = m.G30
	UB = m.Env.PyDict_SetItem(m, bm, Uz, UA)
	a = m.M
	if UB < 0 {
		T = nM
		U = bm
		V = h
		goto f
	}
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		T = nM
		U = bm
		V = h
		goto f
	}
	wH = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[116])))
	UD = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[68])))
	UE = m.Env.PyDict_SetItem(m, bK, UC, UD)
	a = m.M
	if UE < 0 {
		goto at
	}
	wI = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[79])))
	UG = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[115])))
	UH = m.Env.PyDict_SetItem(m, bK, UF, UG)
	a = m.M
	if UH < 0 {
		goto at
	}
	hE = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[117])))
	UJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[52])))
	UK = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[1])))
	UL = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[118])))
	cb = Fn4004(m, hE+724736, 1, UI, UJ, UK, UL)
	a = m.M
	if cb == 0 {
		goto at
	}
	UM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+68)) = bm
	wJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < wJ {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = wJ + 1
iH:
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = bK
	wK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < wK {
		goto iI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = wK + 1
iI:
	wL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < wL {
		goto ex
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = wM
	if wM != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ex:
	wN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < wN {
		goto ey
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = wO
	if wO != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ey:
	wP = 0
	UN = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[82])))
	UP = Fn4005(m, h, UO, cb)
	a = m.M
	if !(wP <= UP) {
		dU = 164
		dV = cb
		dW = wP
		dX = h
		goto v
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < wQ {
		goto ez
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = wR
	if wR != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ez:
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		eN = 170
		eO = 0
		eP = h
		goto A
	}
	nN = 0
	wS = 170
	wT = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[79])))
	UR = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[83])))
	US = m.Env.PyDict_SetItem(m, cc, UQ, UR)
	a = m.M
	if US < nN {
		Ld = wS
		Le = cc
		Lf = nN
		goto cu
	}
	hF = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[119])))
	UU = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[52])))
	UV = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[1])))
	UW = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[120])))
	cd = Fn4004(m, hF+724752, 8, UT, UU, UV, UW)
	a = m.M
	if cd == 0 {
		La = wS
		Lb = cc
		Lc = nN
		goto cv
	}
	UX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = cc
	hG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hG + 1
	if hG == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hG
	if hG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aV:
	UY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	UZ = m.G9
	U0 = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[121])))
	if UY != UZ {
		goto iJ
	}
	U1 = m.Env.PyDict_SetItem(m, h, wU, cd)
	a = m.M
	wV = U1
iK:
	wW = 0
	if wW <= wV {
		goto iL
	}
	dL = 170
	dM = wW
	dN = cd
	dO = h
	goto x
iJ:
	U2 = m.Env.PyObject_SetItem(m, h, wU, cd)
	a = m.M
	wV = U2
	goto iK
iL:
	wX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < wX {
		goto eA
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = wY
	if wY != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
eA:
	nO = 173
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		kB = nO
		kC = h
		goto V
	}
	wZ = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[122])))
	U4 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[123])))
	U5 = m.Env.PyDict_SetItem(m, aT, U3, U4)
	a = m.M
	if U5 < 0 {
		goto ai
	}
	w0 = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[124])))
	U7 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[125])))
	U8 = m.Env.PyDict_SetItem(m, aT, U6, U7)
	a = m.M
	if U8 < 0 {
		goto ai
	}
	w1 = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[126])))
	Va = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[127])))
	Vb = m.Env.PyDict_SetItem(m, aT, U9, Va)
	a = m.M
	if Vb < 0 {
		goto ai
	}
	w2 = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[79])))
	Vd = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[83])))
	Ve = m.Env.PyDict_SetItem(m, aT, Vc, Vd)
	a = m.M
	if Ve < 0 {
		goto ai
	}
	hH = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[128])))
	Vg = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[52])))
	Vh = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	Vi = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[129])))
	ce = Fn4004(m, hH+724768, 8, Vf, Vg, Vh, Vi)
	a = m.M
	if ce == 0 {
		lS = 0
		B = nO
		C = lS
		D = lS
		E = lS
		F = aT
		G = h
		H = lS
		goto c
	}
	Vj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+76)) = aT
	hI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hI + 1
	if hI == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hI
	if hI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aW:
	Vk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Vl = m.G9
	Vm = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[130])))
	if Vk != Vl {
		goto iM
	}
	Vn = m.Env.PyDict_SetItem(m, h, w3, ce)
	a = m.M
	w4 = Vn
iN:
	w5 = 0
	if w5 <= w4 {
		goto iO
	}
	dU = 173
	dV = ce
	dW = w5
	dX = h
	goto v
iM:
	Vo = m.Env.PyObject_SetItem(m, h, w3, ce)
	a = m.M
	w4 = Vo
	goto iN
iO:
	w6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < w6 {
		goto eB
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = w7
	if w7 != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eB:
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf == 0 {
		eN = 181
		eO = 0
		eP = h
		goto A
	}
	nP = 0
	w8 = 181
	w9 = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[79])))
	Vq = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[83])))
	Vr = m.Env.PyDict_SetItem(m, cf, Vp, Vq)
	a = m.M
	if Vr < nP {
		Ld = w8
		Le = cf
		Lf = nP
		goto cu
	}
	hJ = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[131])))
	Vt = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[52])))
	Vu = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[1])))
	Vv = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[132])))
	cg = Fn4004(m, hJ+724784, 8, Vs, Vt, Vu, Vv)
	a = m.M
	if cg == 0 {
		La = w8
		Lb = cf
		Lc = nP
		goto cv
	}
	Vw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = cf
	hK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hK + 1
	if hK == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hK
	if hK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aX:
	Vx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Vy = m.G9
	Vz = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[133])))
	if Vx != Vy {
		goto iP
	}
	VA = m.Env.PyDict_SetItem(m, h, xa, cg)
	a = m.M
	xb = VA
iQ:
	xc = 0
	if xc <= xb {
		goto iR
	}
	dL = 181
	dM = xc
	dN = cg
	dO = h
	goto x
iP:
	VB = m.Env.PyObject_SetItem(m, h, xa, cg)
	a = m.M
	xb = VB
	goto iQ
iR:
	xd = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < xd {
		goto eC
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = xe
	if xe != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
eC:
	nQ = 185
	ch = m.Env.PyDict_New(m)
	a = m.M
	if ch == 0 {
		kB = nQ
		kC = h
		goto V
	}
	xf = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[79])))
	VD = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[83])))
	VE = m.Env.PyDict_SetItem(m, ch, VC, VD)
	a = m.M
	if !(0 <= VE) {
		lT = 0
		B = nQ
		C = lT
		D = lT
		E = lT
		F = ch
		G = h
		H = lT
		goto c
	}
	hL = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[134])))
	VG = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[52])))
	VH = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[1])))
	VI = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[135])))
	ci = Fn4004(m, hL+724800, 0, VF, VG, VH, VI)
	a = m.M
	if ci == 0 {
		lU = 0
		B = nQ
		C = lU
		D = lU
		E = lU
		F = ch
		G = h
		H = lU
		goto c
	}
	VJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = ch
	hM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hM {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hM + 1
	if hM == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hM
	if hM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aY:
	VK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	VL = m.G9
	VM = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[136])))
	if VK != VL {
		goto iS
	}
	VN = m.Env.PyDict_SetItem(m, h, xg, ci)
	a = m.M
	xh = VN
iT:
	xi = 0
	if xi <= xh {
		goto iU
	}
	dU = 185
	dV = ci
	dW = xi
	dX = h
	goto v
iS:
	VO = m.Env.PyObject_SetItem(m, h, xg, ci)
	a = m.M
	xh = VO
	goto iT
iU:
	xj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < xj {
		goto eD
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = xk
	if xk != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
eD:
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		eN = 194
		eO = 0
		eP = h
		goto A
	}
	xl = 0
	xm = 194
	xn = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[79])))
	VQ = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[83])))
	VR = m.Env.PyDict_SetItem(m, cj, VP, VQ)
	a = m.M
	if VR < xl {
		aJ = xm
		aK = cj
		aL = xl
		aM = h
		goto m
	}
	nR = 0
	hN = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[137])))
	VT = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[52])))
	VU = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[1])))
	VV = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[138])))
	ck = Fn4004(m, hN+724816, nR, VS, VT, VU, VV)
	a = m.M
	if ck == nR {
		I = xm
		J = cj
		K = nR
		L = h
		goto d
	}
	VW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = cj
	hO = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hO {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hO + 1
	if hO == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hO
	if hO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aZ:
	VX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	VY = m.G9
	VZ = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[139])))
	if VX != VY {
		goto iV
	}
	V0 = m.Env.PyDict_SetItem(m, h, xo, ck)
	a = m.M
	xp = V0
iW:
	xq = 0
	if xq <= xp {
		goto iX
	}
	W = 194
	X = xq
	Y = 0
	Z = ck
	aa = h
	goto h
iV:
	V1 = m.Env.PyObject_SetItem(m, h, xo, ck)
	a = m.M
	xp = V1
	goto iW
iX:
	xr = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < xr {
		goto eE
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = xs
	if xs != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
eE:
	nS = 198
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		K7 = nS
		goto cw
	}
	xt = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[79])))
	V3 = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[68])))
	V4 = m.Env.PyDict_SetItem(m, cl, V2, V3)
	a = m.M
	if !(0 <= V4) {
		lV = 0
		B = nS
		C = lV
		D = lV
		E = lV
		F = cl
		G = h
		H = lV
		goto c
	}
	hP = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[140])))
	V6 = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[52])))
	V7 = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[1])))
	V8 = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[141])))
	cm = Fn4004(m, hP+724832, 0, V5, V6, V7, V8)
	a = m.M
	if cm == 0 {
		lW = 0
		B = nS
		C = lW
		D = lW
		E = lW
		F = cl
		G = h
		H = lW
		goto c
	}
	V9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+76)) = cl
	hQ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hQ + 1
	if hQ == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hQ
	if hQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a0:
	Wa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Wb = m.G9
	Wc = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[67])))
	if Wa != Wb {
		goto iY
	}
	Wd = m.Env.PyDict_SetItem(m, h, xu, cm)
	a = m.M
	xv = Wd
iZ:
	xw = 0
	if xw <= xv {
		goto i0
	}
	Lk = 198
	Ll = cm
	Lm = xw
	Ln = 0
	Lo = h
	goto cp
iY:
	We = m.Env.PyObject_SetItem(m, h, xu, cm)
	a = m.M
	xv = We
	goto iZ
i0:
	xx = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < xx {
		goto eF
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = xy
	if xy != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
eF:
	cn = m.Env.PyDict_New(m)
	a = m.M
	if cn == 0 {
		xz = 0
		aZ = 202
		a0 = xz
		a1 = xz
		a2 = h
		goto r
	}
	xA = 0
	xB = 202
	xC = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[79])))
	Wg = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[65])))
	Wh = m.Env.PyDict_SetItem(m, cn, Wf, Wg)
	a = m.M
	if Wh < xA {
		aJ = xB
		aK = cn
		aL = xA
		aM = h
		goto m
	}
	nT = 0
	hR = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[142])))
	Wj = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[52])))
	Wk = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[1])))
	Wl = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[143])))
	co = Fn4004(m, hR+724848, nT, Wi, Wj, Wk, Wl)
	a = m.M
	if co == nT {
		I = xB
		J = cn
		K = nT
		L = h
		goto d
	}
	Wm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = cn
	hS = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hS {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = hS + 1
	if hS == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = hS
	if hS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
a1:
	Wn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Wo = m.G9
	Wp = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[95])))
	if Wn != Wo {
		goto i1
	}
	Wq = m.Env.PyDict_SetItem(m, h, xD, co)
	a = m.M
	xE = Wq
i2:
	xF = 0
	if xF <= xE {
		goto i3
	}
	W = 202
	X = xF
	Y = 0
	Z = co
	aa = h
	goto h
i1:
	Wr = m.Env.PyObject_SetItem(m, h, xD, co)
	a = m.M
	xE = Wr
	goto i2
i3:
	xG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < xG {
		goto eG
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = xH
	if xH != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
eG:
	xI = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[4])))
	Wt = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[115])))
	xJ = 161
	Wu = m.G8
	fd = Fn4003(m, Wu, Wt, Ws, h)
	a = m.M
	if fd == 0 {
		K7 = xJ
		goto cw
	}
	Wv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	xK = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[1])))
	Wx = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[115])))
	Wy = m.Env.PyDict_SetItem(m, Ww, Wx, fd)
	a = m.M
	if !(0 <= Wy) {
		lX = 0
		B = xJ
		C = lX
		D = lX
		E = lX
		F = fd
		G = h
		H = lX
		goto c
	}
	xL = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < xL {
		goto eH
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = xM
	if xM != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
eH:
	xN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < xN {
		goto eI
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = xO
	if xO != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
eI:
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[115])))
	gH = Fn3999(m, WA)
	a = m.M
	if gH == 0 {
		i = 1
		j = 211
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gH
	ai = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ai == 0 {
		eN = 211
		eO = 0
		eP = gH
		goto A
	}
	xP = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < xP {
		goto eJ
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = xQ
	if xQ != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
eJ:
	xR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < xR {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = xR + 1
i4:
	o = Fn4006(m, ai)
	a = m.M
	if o == 0 {
		lY = 0
		B = 211
		C = lY
		D = lY
		E = lY
		F = ai
		G = ai
		H = lY
		goto c
	}
	xS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < xS {
		goto eK
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = xT
	if xT != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
eK:
	hT = 211
	q = Fn4007(m, o)
	a = m.M
	if q == 0 {
		nU = 0
		k5 = hT
		k6 = o
		k7 = nU
		k8 = nU
		k9 = ai
		la = nU
		goto O
	}
	xU = 0
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[144])))
	WB = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[52])))
	g = Fn4002(m, q, o, xW, xW, WB, xU)
	a = m.M
	if g == 0 {
		lZ = 0
		t = hT
		s = o
		u = lZ
		v = lZ
		w = xU
		x = lZ
		y = ai
		z = q
		A = lZ
		goto b
	}
	if o == ai {
		goto i5
	}
	xX = 0
	WC = m.G1
	WD = m.Env.PyDict_SetItemString(m, g, WC+106098, ai)
	a = m.M
	if WD < xX {
		g0 = hT
		g1 = o
		g2 = g
		g3 = xX
		g4 = ai
		g5 = q
		goto H
	}
i5:
	xY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < xY {
		goto eL
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = xZ
	if xZ != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
eL:
	WE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	WF = m.G9
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[145])))
	x2 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[78])))
	if WE != WF {
		goto i6
	}
	WG = m.Env.PyDict_SetItem(m, g, x2, x1)
	a = m.M
	x3 = WG
i7:
	nV = 0
	if nV <= x3 {
		goto i8
	}
	aN = 212
	aO = o
	aP = nV
	aQ = g
	aR = 0
	aS = q
	goto l
i6:
	WH = m.Env.PyObject_SetItem(m, g, x2, x1)
	a = m.M
	x3 = WH
	goto i7
i8:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		aN = 214
		aO = o
		aP = nV
		aQ = g
		aR = 0
		aS = q
		goto l
	}
	x4 = 0
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[116])))
	WK = m.G30
	WL = m.Env.PyDict_SetItem(m, bL, WJ, WK)
	a = m.M
	if WL < x4 {
		goto cx
	}
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		goto cx
	}
	x5 = 0
	x6 = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[116])))
	WN = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[68])))
	WO = m.Env.PyDict_SetItem(m, bM, WM, WN)
	a = m.M
	if WO < x5 {
		pj = x5
		goto au
	}
	nW = 0
	x7 = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[79])))
	WQ = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[48])))
	WR = m.Env.PyDict_SetItem(m, bM, WP, WQ)
	a = m.M
	if WR < nW {
		pj = nW
		goto au
	}
	hU = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[146])))
	WT = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[52])))
	WU = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[1])))
	WV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[147])))
	cp = Fn4004(m, hU+724864, 1, WS, WT, WU, WV)
	a = m.M
	if cp == 0 {
		pj = nW
		goto au
	}
	WW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+68)) = bL
	x8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < x8 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = x8 + 1
i9:
	*(*int32)(unsafe.Add(a, uint32(cp)+76)) = bM
	x9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < x9 {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = x9 + 1
ja:
	ya = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ya {
		goto eM
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = yb
	if yb != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
eM:
	yc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < yc {
		goto eN
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = yd
	if yd != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
eN:
	WX = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[82])))
	WZ = Fn4005(m, g, WY, cp)
	a = m.M
	if !(0 <= WZ) {
		l1 = 0
		t = 214
		s = o
		u = l1
		v = g
		w = cp
		x = l1
		y = l1
		z = q
		A = l1
		goto b
	}
	ye = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ye {
		goto eO
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = yf
	if yf != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
eO:
	bN = m.Env.PyDict_New(m)
	a = m.M
	if bN == 0 {
		yg = 0
		aN = 217
		aO = o
		aP = yg
		aQ = g
		aR = yg
		aS = q
		goto l
	}
	yh = 0
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[116])))
	W2 = m.G30
	W3 = m.Env.PyDict_SetItem(m, bN, W1, W2)
	a = m.M
	if W3 < yh {
		goto cy
	}
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq == 0 {
		goto cy
	}
	yi = 0
	yj = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[116])))
	W5 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[68])))
	W6 = m.Env.PyDict_SetItem(m, cq, W4, W5)
	a = m.M
	if W6 < yi {
		K4 = yi
		goto cz
	}
	nX = 0
	hV = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[148])))
	W8 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[52])))
	W9 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[1])))
	Xa = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[149])))
	bO = Fn4004(m, hV+724880, nX, W7, W8, W9, Xa)
	a = m.M
	if bO == nX {
		K4 = nX
		goto cz
	}
	Xb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+68)) = bN
	yk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < yk {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = yk + 1
jb:
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = cq
	yl = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < yl {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = yl + 1
jc:
	ym = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ym {
		goto eP
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = yn
	if yn != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
eP:
	yo = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < yo {
		goto eQ
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = yp
	if yp != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
eQ:
	Xc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Xd = m.G9
	Xe = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[102])))
	if Xc != Xd {
		goto jd
	}
	Xf = m.Env.PyDict_SetItem(m, g, yq, bO)
	a = m.M
	yr = Xf
je:
	if 0 <= yr {
		goto jf
	}
	l2 = 0
	t = 217
	s = o
	u = l2
	v = g
	w = l2
	x = l2
	y = bO
	z = q
	A = l2
	goto b
jd:
	Xg = m.Env.PyObject_SetItem(m, g, yq, bO)
	a = m.M
	yr = Xg
	goto je
jf:
	ys = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ys {
		goto eR
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = yt
	if yt != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
eR:
	d8 = m.Env.PyDict_New(m)
	a = m.M
	if d8 == 0 {
		yu = 0
		aN = 221
		aO = o
		aP = yu
		aQ = g
		aR = yu
		aS = q
		goto l
	}
	yv = 0
	yw = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[79])))
	Xi = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[115])))
	Xj = m.Env.PyDict_SetItem(m, d8, Xh, Xi)
	a = m.M
	if Xj < yv {
		K3 = yv
		goto cA
	}
	nY = 0
	hW = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[150])))
	Xl = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[52])))
	Xm = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[1])))
	Xn = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[151])))
	fe = Fn4004(m, hW+724896, nY, Xk, Xl, Xm, Xn)
	a = m.M
	if fe == nY {
		K3 = nY
		goto cA
	}
	Xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+76)) = d8
	hX = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hX + 1
	if hX == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hX
	if hX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
a2:
	yx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yx
	Xp = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	ff = Fn4001(m, Xq, b+52, -2147483647)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < yy {
		goto eS
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = yz
	if yz != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
eS:
	if ff == 0 {
		ab = 221
		ac = o
		ad = g
		ae = 0
		af = yx
		ag = q
		goto g
	}
	Xr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Xs = m.G9
	Xt = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[152])))
	if Xr != Xs {
		goto jg
	}
	Xu = m.Env.PyDict_SetItem(m, g, yA, ff)
	a = m.M
	yB = Xu
jh:
	if 0 <= yB {
		goto ji
	}
	l3 = 0
	t = 221
	s = o
	u = l3
	v = g
	w = l3
	x = l3
	y = ff
	z = q
	A = l3
	goto b
jg:
	Xv = m.Env.PyObject_SetItem(m, g, yA, ff)
	a = m.M
	yB = Xv
	goto jh
ji:
	yC = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < yC {
		goto eT
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = yD
	if yD != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
eT:
	d9 = m.Env.PyDict_New(m)
	a = m.M
	if d9 == 0 {
		yE = 0
		aN = 230
		aO = o
		aP = yE
		aQ = g
		aR = yE
		aS = q
		goto l
	}
	yF = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[79])))
	Xx = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[83])))
	Xy = m.Env.PyDict_SetItem(m, d9, Xw, Xx)
	a = m.M
	if Xy < 0 {
		goto cB
	}
	hY = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[153])))
	XA = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[52])))
	XB = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[1])))
	XC = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[154])))
	cr = Fn4004(m, hY+724912, 8, Xz, XA, XB, XC)
	a = m.M
	if cr == 0 {
		goto cB
	}
	XD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+76)) = d9
	hZ = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hZ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hZ + 1
	if hZ == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hZ
	if hZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
a3:
	XE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	XF = m.G9
	XG = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[121])))
	if XE != XF {
		goto jj
	}
	XH = m.Env.PyDict_SetItem(m, g, yG, cr)
	a = m.M
	yH = XH
jk:
	if 0 <= yH {
		goto jl
	}
	aC = 230
	aD = o
	aE = g
	aF = cr
	aG = q
	goto k
jj:
	XI = m.Env.PyObject_SetItem(m, g, yG, cr)
	a = m.M
	yH = XI
	goto jk
jl:
	yI = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < yI {
		goto eU
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = yJ
	if yJ != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
eU:
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		yK = 0
		aN = 233
		aO = o
		aP = yK
		aQ = g
		aR = yK
		aS = q
		goto l
	}
	yL = 0
	yM = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[122])))
	XK = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[123])))
	XL = m.Env.PyDict_SetItem(m, bn, XJ, XK)
	a = m.M
	if XL < yL {
		kA = yL
		goto W
	}
	yN = 0
	yO = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[124])))
	XN = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[125])))
	XO = m.Env.PyDict_SetItem(m, bn, XM, XN)
	a = m.M
	if XO < yN {
		kA = yN
		goto W
	}
	yP = 0
	yQ = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[126])))
	XQ = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[127])))
	XR = m.Env.PyDict_SetItem(m, bn, XP, XQ)
	a = m.M
	if XR < yP {
		kA = yP
		goto W
	}
	nZ = 0
	yR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[79])))
	XT = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[83])))
	XU = m.Env.PyDict_SetItem(m, bn, XS, XT)
	a = m.M
	if XU < nZ {
		kA = nZ
		goto W
	}
	h0 = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[155])))
	XW = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[52])))
	XX = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	XY = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[156])))
	cs = Fn4004(m, h0+724928, 8, XV, XW, XX, XY)
	a = m.M
	if cs == 0 {
		kA = nZ
		goto W
	}
	XZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = bn
	h1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = h1 + 1
	if h1 == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = h1
	if h1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a4:
	X0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X1 = m.G9
	X2 = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[130])))
	if X0 != X1 {
		goto jm
	}
	X3 = m.Env.PyDict_SetItem(m, g, yS, cs)
	a = m.M
	yT = X3
jn:
	if 0 <= yT {
		goto jo
	}
	l4 = 0
	t = 233
	s = o
	u = l4
	v = g
	w = l4
	x = l4
	y = cs
	z = q
	A = l4
	goto b
jm:
	X4 = m.Env.PyObject_SetItem(m, g, yS, cs)
	a = m.M
	yT = X4
	goto jn
jo:
	yU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < yU {
		goto eV
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = yV
	if yV != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
eV:
	ea = m.Env.PyDict_New(m)
	a = m.M
	if ea == 0 {
		yW = 0
		aN = 242
		aO = o
		aP = yW
		aQ = g
		aR = yW
		aS = q
		goto l
	}
	yX = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[79])))
	X6 = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[83])))
	X7 = m.Env.PyDict_SetItem(m, ea, X5, X6)
	a = m.M
	if X7 < 0 {
		goto cC
	}
	h2 = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[157])))
	X9 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[52])))
	Ya = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[1])))
	Yb = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[158])))
	ct = Fn4004(m, h2+724944, 8, X8, X9, Ya, Yb)
	a = m.M
	if ct == 0 {
		goto cC
	}
	Yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = ea
	h3 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < h3 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = h3 + 1
	if h3 == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = h3
	if h3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
a5:
	Yd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ye = m.G9
	Yf = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[133])))
	if Yd != Ye {
		goto jp
	}
	Yg = m.Env.PyDict_SetItem(m, g, yY, ct)
	a = m.M
	yZ = Yg
jq:
	if 0 <= yZ {
		goto jr
	}
	aC = 242
	aD = o
	aE = g
	aF = ct
	aG = q
	goto k
jp:
	Yh = m.Env.PyObject_SetItem(m, g, yY, ct)
	a = m.M
	yZ = Yh
	goto jq
jr:
	y0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < y0 {
		goto eW
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = y1
	if y1 != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
eW:
	eb = m.Env.PyDict_New(m)
	a = m.M
	if eb == 0 {
		y2 = 0
		aN = 246
		aO = o
		aP = y2
		aQ = g
		aR = y2
		aS = q
		goto l
	}
	y3 = 0
	y4 = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[79])))
	Yj = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[83])))
	Yk = m.Env.PyDict_SetItem(m, eb, Yi, Yj)
	a = m.M
	if Yk < y3 {
		K2 = y3
		goto cD
	}
	n0 = 0
	h4 = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[159])))
	Ym = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[52])))
	Yn = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[1])))
	Yo = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[160])))
	cu = Fn4004(m, h4+724960, n0, Yl, Ym, Yn, Yo)
	a = m.M
	if cu == n0 {
		K2 = n0
		goto cD
	}
	Yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+76)) = eb
	h5 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < h5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = h5 + 1
	if h5 == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = h5
	if h5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
a6:
	Yq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Yr = m.G9
	Ys = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[136])))
	if Yq != Yr {
		goto js
	}
	Yt = m.Env.PyDict_SetItem(m, g, y5, cu)
	a = m.M
	y6 = Yt
jt:
	if 0 <= y6 {
		goto ju
	}
	l5 = 0
	t = 246
	s = o
	u = l5
	v = g
	w = l5
	x = l5
	y = cu
	z = q
	A = l5
	goto b
js:
	Yu = m.Env.PyObject_SetItem(m, g, y5, cu)
	a = m.M
	y6 = Yu
	goto jt
ju:
	y7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < y7 {
		goto eX
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = y8
	if y8 != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
eX:
	ec = m.Env.PyDict_New(m)
	a = m.M
	if ec == 0 {
		y9 = 0
		aN = 255
		aO = o
		aP = y9
		aQ = g
		aR = y9
		aS = q
		goto l
	}
	za = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[79])))
	Yw = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[83])))
	Yx = m.Env.PyDict_SetItem(m, ec, Yv, Yw)
	a = m.M
	if Yx < 0 {
		goto cE
	}
	h6 = m.G1
	zb = 0
	Yy = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[161])))
	Yz = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[52])))
	YA = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[1])))
	YB = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[162])))
	cv = Fn4004(m, h6+724976, zb, Yy, Yz, YA, YB)
	a = m.M
	if cv == zb {
		goto cE
	}
	YC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = ec
	h7 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < h7 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = h7 + 1
	if h7 == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = h7
	if h7 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
a7:
	YD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	YE = m.G9
	YF = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[139])))
	if YD != YE {
		goto jv
	}
	YG = m.Env.PyDict_SetItem(m, g, zc, cv)
	a = m.M
	zd = YG
jw:
	if 0 <= zd {
		goto jx
	}
	aC = 255
	aD = o
	aE = g
	aF = cv
	aG = q
	goto k
jv:
	YH = m.Env.PyObject_SetItem(m, g, zc, cv)
	a = m.M
	zd = YH
	goto jw
jx:
	ze = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ze {
		goto eY
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = zf
	if zf != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
eY:
	ed = m.Env.PyDict_New(m)
	a = m.M
	if ed == 0 {
		zg = 0
		aN = 259
		aO = o
		aP = zg
		aQ = g
		aR = zg
		aS = q
		goto l
	}
	zh = 0
	zi = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[79])))
	YJ = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[68])))
	YK = m.Env.PyDict_SetItem(m, ed, YI, YJ)
	a = m.M
	if YK < zh {
		K1 = zh
		goto cF
	}
	n1 = 0
	h8 = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[163])))
	YM = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[52])))
	YN = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	YO = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[164])))
	cw = Fn4004(m, h8+724992, n1, YL, YM, YN, YO)
	a = m.M
	if cw == n1 {
		K1 = n1
		goto cF
	}
	YP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = ed
	h9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < h9 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = h9 + 1
	if h9 == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = h9
	if h9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
a8:
	YQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	YR = m.G9
	YS = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(YS)+uint32(_consts[67])))
	if YQ != YR {
		goto jy
	}
	YT = m.Env.PyDict_SetItem(m, g, zj, cw)
	a = m.M
	zk = YT
jz:
	if 0 <= zk {
		goto jA
	}
	l6 = 0
	t = 259
	s = o
	u = l6
	v = g
	w = l6
	x = l6
	y = cw
	z = q
	A = l6
	goto b
jy:
	YU = m.Env.PyObject_SetItem(m, g, zj, cw)
	a = m.M
	zk = YU
	goto jz
jA:
	zl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < zl {
		goto eZ
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = zm
	if zm != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
eZ:
	ee = m.Env.PyDict_New(m)
	a = m.M
	if ee == 0 {
		zn = 0
		aN = 266
		aO = o
		aP = zn
		aQ = g
		aR = zn
		aS = q
		goto l
	}
	zo = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[79])))
	YW = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[65])))
	YX = m.Env.PyDict_SetItem(m, ee, YV, YW)
	a = m.M
	if YX < 0 {
		goto cG
	}
	ia = m.G1
	zp = 0
	YY = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[165])))
	YZ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[52])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[1])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[166])))
	cx = Fn4004(m, ia+725008, zp, YY, YZ, Y0, Y1)
	a = m.M
	if cx == zp {
		goto cG
	}
	Y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = ee
	ib = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ib {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = ib + 1
	if ib == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = ib
	if ib != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
a9:
	Y3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y4 = m.G9
	Y5 = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(Y5)+uint32(_consts[95])))
	if Y3 != Y4 {
		goto jB
	}
	Y6 = m.Env.PyDict_SetItem(m, g, zq, cx)
	a = m.M
	zr = Y6
jC:
	if 0 <= zr {
		goto jD
	}
	aC = 266
	aD = o
	aE = g
	aF = cx
	aG = q
	goto k
jB:
	Y7 = m.Env.PyObject_SetItem(m, g, zq, cx)
	a = m.M
	zr = Y7
	goto jC
jD:
	zs = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < zs {
		goto e0
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = zt
	if zt != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
e0:
	Y8 = m.G1
	Y9 = *(*int32)(unsafe.Add(a, uint32(Y8)+uint32(_consts[144])))
	fg = Fn4003(m, q, Y9, o, g)
	a = m.M
	if fg == 0 {
		zu = 0
		aN = hT
		aO = o
		aP = zu
		aQ = g
		aR = zu
		aS = q
		goto l
	}
	Za = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fg)
	a = m.M
	zv = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[1])))
	Zc = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[144])))
	Zd = m.Env.PyDict_SetItem(m, Zb, Zc, fg)
	a = m.M
	if !(0 <= Zd) {
		aC = hT
		aD = o
		aE = g
		aF = fg
		aG = q
		goto k
	}
	zw = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < zw {
		goto e1
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = zx
	if zx != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
e1:
	zy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < zy {
		goto e2
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = zz
	if zz != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e2:
	zA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < zA {
		goto e3
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = zB
	if zB != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e3:
	zC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < zC {
		goto e4
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = zD
	if zD != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e4:
	zE = 0
	n2 = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[4])))
	zF = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[167])))
	Zf = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[52])))
	c = Fn4002(m, zE, Ze, zF, zF, Zf, zE)
	a = m.M
	if c == 0 {
		i = 1
		j = 279
		goto a
	}
	Zg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zh = m.G9
	zG = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[168])))
	zI = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[78])))
	if Zg != Zh {
		goto jE
	}
	Zi = m.Env.PyDict_SetItem(m, c, zI, zH)
	a = m.M
	zJ = Zi
jF:
	n3 = 0
	if n3 <= zJ {
		goto jG
	}
	k1 = 280
	k2 = c
	k3 = n3
	k4 = 0
	goto P
jE:
	Zj = m.Env.PyObject_SetItem(m, c, zI, zH)
	a = m.M
	zJ = Zj
	goto jF
jG:
	l7 = 282
	cy = m.Env.PyDict_New(m)
	a = m.M
	if cy == 0 {
		k1 = l7
		k2 = c
		k3 = n3
		k4 = 0
		goto P
	}
	zK = 0
	zL = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[169])))
	Zl = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[170])))
	Zm = m.Env.PyDict_SetItem(m, cy, Zk, Zl)
	a = m.M
	if Zm < zK {
		aJ = l7
		aK = c
		aL = zK
		aM = cy
		goto m
	}
	n4 = 0
	ic = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[171])))
	Zo = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[52])))
	Zp = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[1])))
	Zq = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[172])))
	bP = Fn4004(m, ic+725024, n4, Zn, Zo, Zp, Zq)
	a = m.M
	if bP == n4 {
		aJ = l7
		aK = c
		aL = n4
		aM = cy
		goto m
	}
	Zr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	Zs = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(bP)+64)) = n5
	zM = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < zM {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(n5))) = zM + 1
jH:
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = cy
	id = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < id {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = id + 1
	if id == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = id
	if id != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ba:
	Zt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zu = m.G9
	Zv = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[102])))
	if Zt != Zu {
		goto jI
	}
	Zw = m.Env.PyDict_SetItem(m, c, zN, bP)
	a = m.M
	zO = Zw
jJ:
	zP = 0
	if zO < zP {
		bd = l7
		be = c
		bf = bP
		bg = zP
		goto o
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < zQ {
		goto e5
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = zR
	if zR != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
e5:
	l8 = 286
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		am = l8
		an = c
		goto i
	}
	n6 = 0
	zS = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[79])))
	Zz = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[83])))
	ZA = m.Env.PyDict_SetItem(m, cz, Zy, Zz)
	a = m.M
	if ZA < n6 {
		a9 = l8
		ba = c
		bb = cz
		bc = n6
		goto p
	}
	ie = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[174])))
	ZC = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[52])))
	ZD = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[1])))
	ZE = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[175])))
	cA = Fn4004(m, ie+725040, 8, ZB, ZC, ZD, ZE)
	a = m.M
	if cA == 0 {
		a9 = l8
		ba = c
		bb = cz
		bc = n6
		goto p
	}
	ZF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = cz
	ig = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ig {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ig + 1
	if ig == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ig
	if ig != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bb:
	ZG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ZH = m.G9
	ZI = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[121])))
	if ZG != ZH {
		goto jK
	}
	ZJ = m.Env.PyDict_SetItem(m, c, zT, cA)
	a = m.M
	zU = ZJ
jL:
	zV = 0
	if zU < zV {
		I = l8
		J = c
		K = zV
		L = cA
		goto d
	}
	zW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < zW {
		goto e6
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = zX
	if zX != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
e6:
	fh = 289
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		am = fh
		an = c
		goto i
	}
	zY = 0
	zZ = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[122])))
	ZM = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[123])))
	ZN = m.Env.PyDict_SetItem(m, au, ZL, ZM)
	a = m.M
	if ZN < zY {
		aJ = fh
		aK = c
		aL = zY
		aM = au
		goto m
	}
	z0 = 0
	z1 = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[124])))
	ZP = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[125])))
	ZQ = m.Env.PyDict_SetItem(m, au, ZO, ZP)
	a = m.M
	if ZQ < z0 {
		aJ = fh
		aK = c
		aL = z0
		aM = au
		goto m
	}
	z2 = 0
	z3 = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[126])))
	ZS = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[127])))
	ZT = m.Env.PyDict_SetItem(m, au, ZR, ZS)
	a = m.M
	if ZT < z2 {
		aJ = fh
		aK = c
		aL = z2
		aM = au
		goto m
	}
	n7 = 0
	z4 = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[79])))
	ZV = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[83])))
	ZW = m.Env.PyDict_SetItem(m, au, ZU, ZV)
	a = m.M
	if ZW < n7 {
		aJ = fh
		aK = c
		aL = n7
		aM = au
		goto m
	}
	ih = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[176])))
	ZY = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[52])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[1])))
	Z0 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[177])))
	cB = Fn4004(m, ih+725056, 8, ZX, ZY, ZZ, Z0)
	a = m.M
	if cB == 0 {
		aJ = fh
		aK = c
		aL = n7
		aM = au
		goto m
	}
	Z1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+76)) = au
	ii = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ii {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ii + 1
	if ii == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ii
	if ii != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bc:
	Z2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z3 = m.G9
	Z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[130])))
	if Z2 != Z3 {
		goto jM
	}
	Z5 = m.Env.PyDict_SetItem(m, c, z5, cB)
	a = m.M
	z6 = Z5
jN:
	z7 = 0
	if z6 < z7 {
		bd = fh
		be = c
		bf = cB
		bg = z7
		goto o
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < z8 {
		goto e7
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = z9
	if z9 != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
e7:
	l9 = 297
	cC = m.Env.PyDict_New(m)
	a = m.M
	if cC == 0 {
		am = l9
		an = c
		goto i
	}
	Aa = 0
	Ab = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[79])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[83])))
	Z9 = m.Env.PyDict_SetItem(m, cC, Z7, Z8)
	a = m.M
	if Z9 < Aa {
		a9 = l9
		ba = c
		bb = cC
		bc = Aa
		goto p
	}
	n8 = 0
	ij = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[178])))
	aab = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[52])))
	aac = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	aad = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[179])))
	cD = Fn4004(m, ij+725072, n8, aaa, aab, aac, aad)
	a = m.M
	if cD == n8 {
		a9 = l9
		ba = c
		bb = cC
		bc = n8
		goto p
	}
	aae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+76)) = cC
	ik = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ik {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ik + 1
	if ik == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ik
	if ik != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bd:
	aaf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aag = m.G9
	aah = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[180])))
	if aaf != aag {
		goto jO
	}
	aai = m.Env.PyDict_SetItem(m, c, Ac, cD)
	a = m.M
	Ad = aai
jP:
	Ae = 0
	if Ad < Ae {
		I = l9
		J = c
		K = Ae
		L = cD
		goto d
	}
	Af = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < Af {
		goto e8
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = Ag
	if Ag != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
e8:
	ma = 301
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		am = ma
		an = c
		goto i
	}
	n9 = 0
	Ah = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[79])))
	aal = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[83])))
	aam = m.Env.PyDict_SetItem(m, cE, aak, aal)
	a = m.M
	if aam < n9 {
		aJ = ma
		aK = c
		aL = n9
		aM = cE
		goto m
	}
	il = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[181])))
	aao = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[52])))
	aap = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[1])))
	aaq = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[182])))
	cF = Fn4004(m, il+725088, 8, aan, aao, aap, aaq)
	a = m.M
	if cF == 0 {
		aJ = ma
		aK = c
		aL = n9
		aM = cE
		goto m
	}
	aar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+76)) = cE
	im = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < im {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = im + 1
	if im == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = im
	if im != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
be:
	aas = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aat = m.G9
	aau = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[133])))
	if aas != aat {
		goto jQ
	}
	aav = m.Env.PyDict_SetItem(m, c, Ai, cF)
	a = m.M
	Aj = aav
jR:
	Ak = 0
	if Aj < Ak {
		bd = ma
		be = c
		bf = cF
		bg = Ak
		goto o
	}
	Al = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Al {
		goto e9
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = Am
	if Am != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
e9:
	mb = 305
	cG = m.Env.PyDict_New(m)
	a = m.M
	if cG == 0 {
		am = mb
		an = c
		goto i
	}
	An = 0
	Ao = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[79])))
	aay = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[83])))
	aaz = m.Env.PyDict_SetItem(m, cG, aax, aay)
	a = m.M
	if aaz < An {
		a9 = mb
		ba = c
		bb = cG
		bc = An
		goto p
	}
	oa = 0
	in = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[183])))
	aaB = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[52])))
	aaC = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[1])))
	aaD = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[184])))
	cH = Fn4004(m, in+725104, oa, aaA, aaB, aaC, aaD)
	a = m.M
	if cH == oa {
		a9 = mb
		ba = c
		bb = cG
		bc = oa
		goto p
	}
	aaE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = cG
	io = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < io {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = io + 1
	if io == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = io
	if io != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bf:
	aaF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaG = m.G9
	aaH = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[136])))
	if aaF != aaG {
		goto jS
	}
	aaI = m.Env.PyDict_SetItem(m, c, Ap, cH)
	a = m.M
	Aq = aaI
jT:
	Ar = 0
	if Aq < Ar {
		I = mb
		J = c
		K = Ar
		L = cH
		goto d
	}
	As = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < As {
		goto fa
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = At
	if At != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
fa:
	mc = 314
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		am = mc
		an = c
		goto i
	}
	Au = 0
	Av = m.G1
	aaK = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[79])))
	aaL = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[83])))
	aaM = m.Env.PyDict_SetItem(m, cI, aaK, aaL)
	a = m.M
	if aaM < Au {
		aJ = mc
		aK = c
		aL = Au
		aM = cI
		goto m
	}
	ob = 0
	ip = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[185])))
	aaO = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[52])))
	aaP = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[1])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[186])))
	cJ = Fn4004(m, ip+725120, ob, aaN, aaO, aaP, aaQ)
	a = m.M
	if cJ == ob {
		aJ = mc
		aK = c
		aL = ob
		aM = cI
		goto m
	}
	aaR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = cI
	iq = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = iq + 1
	if iq == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = iq
	if iq != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bg:
	aaS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaT = m.G9
	aaU = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[139])))
	if aaS != aaT {
		goto jU
	}
	aaV = m.Env.PyDict_SetItem(m, c, Aw, cJ)
	a = m.M
	Ax = aaV
jV:
	Ay = 0
	if Ax < Ay {
		bd = mc
		be = c
		bf = cJ
		bg = Ay
		goto o
	}
	Az = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Az {
		goto fb
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = AA
	if AA != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
fb:
	md = 318
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		am = md
		an = c
		goto i
	}
	AB = 0
	AC = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[79])))
	aaY = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[68])))
	aaZ = m.Env.PyDict_SetItem(m, cK, aaX, aaY)
	a = m.M
	if aaZ < AB {
		a9 = md
		ba = c
		bb = cK
		bc = AB
		goto p
	}
	oc = 0
	ir = m.G1
	aa0 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[187])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[52])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[1])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[188])))
	cL = Fn4004(m, ir+725136, oc, aa0, aa1, aa2, aa3)
	a = m.M
	if cL == oc {
		a9 = md
		ba = c
		bb = cK
		bc = oc
		goto p
	}
	aa4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+76)) = cK
	is = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < is {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = is + 1
	if is == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = is
	if is != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bh:
	aa5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa6 = m.G9
	aa7 = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[67])))
	if aa5 != aa6 {
		goto jW
	}
	aa8 = m.Env.PyDict_SetItem(m, c, AD, cL)
	a = m.M
	AE = aa8
jX:
	AF = 0
	if AE < AF {
		I = md
		J = c
		K = AF
		L = cL
		goto d
	}
	AG = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < AG {
		goto fc
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = AH
	if AH != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
fc:
	it = 322
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		am = it
		an = c
		goto i
	}
	AI = 0
	AJ = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[189])))
	abb = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[55])))
	abc = m.Env.PyDict_SetItem(m, bo, aba, abb)
	a = m.M
	if abc < AI {
		fQ = it
		fR = AI
		fS = bo
		goto G
	}
	AK = 0
	AL = m.G1
	abd = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[79])))
	abe = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[83])))
	abf = m.Env.PyDict_SetItem(m, bo, abd, abe)
	a = m.M
	if abf < AK {
		fQ = it
		fR = AK
		fS = bo
		goto G
	}
	od = 0
	iu = m.G1
	abg = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[190])))
	abh = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[52])))
	abi = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[1])))
	abj = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[191])))
	bQ = Fn4004(m, iu+725152, od, abg, abh, abi, abj)
	a = m.M
	if bQ == od {
		fQ = it
		fR = od
		fS = bo
		goto G
	}
	abk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	abl = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+64)) = oe
	AM = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < AM {
		goto jY
	}
	*(*int32)(unsafe.Add(a, uint32(oe))) = AM + 1
jY:
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = bo
	iv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iv + 1
	if iv == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iv
	if iv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bi:
	abm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abn = m.G9
	abo = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[193])))
	if abm != abn {
		goto jZ
	}
	abp = m.Env.PyDict_SetItem(m, c, AN, bQ)
	a = m.M
	AO = abp
j0:
	AP = 0
	if AO < AP {
		bd = it
		be = c
		bf = bQ
		bg = AP
		goto o
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < AQ {
		goto fd
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = AR
	if AR != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
fd:
	me = 333
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		am = me
		an = c
		goto i
	}
	AS = 0
	AT = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[79])))
	abs = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[83])))
	abt = m.Env.PyDict_SetItem(m, cM, abr, abs)
	a = m.M
	if abt < AS {
		eJ = me
		eK = c
		eL = cM
		eM = AS
		goto B
	}
	of = 0
	iw = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[194])))
	abv = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[52])))
	abw = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[1])))
	abx = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[195])))
	cN = Fn4004(m, iw+725168, of, abu, abv, abw, abx)
	a = m.M
	if cN == of {
		eJ = me
		eK = c
		eL = cM
		eM = of
		goto B
	}
	aby = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+76)) = cM
	ix = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ix {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ix + 1
	if ix == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ix
	if ix != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bj:
	abz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abA = m.G9
	abB = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[196])))
	if abz != abA {
		goto j1
	}
	abC = m.Env.PyDict_SetItem(m, c, AU, cN)
	a = m.M
	AV = abC
j2:
	AW = 0
	if AV < AW {
		I = me
		J = c
		K = AW
		L = cN
		goto d
	}
	AX = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < AX {
		goto fe
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = AY
	if AY != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fe:
	mf = 341
	cO = m.Env.PyDict_New(m)
	a = m.M
	if cO == 0 {
		am = mf
		an = c
		goto i
	}
	og = 0
	AZ = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[79])))
	abF = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[83])))
	abG = m.Env.PyDict_SetItem(m, cO, abE, abF)
	a = m.M
	if abG < og {
		fQ = mf
		fR = og
		fS = cO
		goto G
	}
	iy = m.G1
	abH = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[197])))
	abI = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[52])))
	abJ = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	abK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[198])))
	cP = Fn4004(m, iy+725184, 8, abH, abI, abJ, abK)
	a = m.M
	if cP == 0 {
		fQ = mf
		fR = og
		fS = cO
		goto G
	}
	abL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+76)) = cO
	iz = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < iz {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = iz + 1
	if iz == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = iz
	if iz != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bk:
	abM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abN = m.G9
	abO = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(abO)+uint32(_consts[92])))
	if abM != abN {
		goto j3
	}
	abP = m.Env.PyDict_SetItem(m, c, A0, cP)
	a = m.M
	A1 = abP
j4:
	A2 = 0
	if A1 < A2 {
		bd = mf
		be = c
		bf = cP
		bg = A2
		goto o
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < A3 {
		goto ff
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = A4
	if A4 != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ff:
	iA = 363
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		am = iA
		an = c
		goto i
	}
	A5 = 0
	A6 = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[199])))
	abS = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[200])))
	abT = m.Env.PyDict_SetItem(m, bp, abR, abS)
	a = m.M
	if abT < A5 {
		eJ = iA
		eK = c
		eL = bp
		eM = A5
		goto B
	}
	oh = 0
	A7 = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[79])))
	abV = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[49])))
	abW = m.Env.PyDict_SetItem(m, bp, abU, abV)
	a = m.M
	if abW < oh {
		eJ = iA
		eK = c
		eL = bp
		eM = oh
		goto B
	}
	iB = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[201])))
	abY = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[52])))
	abZ = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[202])))
	cQ = Fn4004(m, iB+725200, 8, abX, abY, abZ, ab0)
	a = m.M
	if cQ == 0 {
		eJ = iA
		eK = c
		eL = bp
		eM = oh
		goto B
	}
	ab1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+76)) = bp
	iC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = iC + 1
	if iC == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = iC
	if iC != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bl:
	ab2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab3 = m.G9
	ab4 = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(ab4)+uint32(_consts[203])))
	if ab2 != ab3 {
		goto j5
	}
	ab5 = m.Env.PyDict_SetItem(m, c, A8, cQ)
	a = m.M
	A9 = ab5
j6:
	Ba = 0
	if A9 < Ba {
		I = iA
		J = c
		K = Ba
		L = cQ
		goto d
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < Bb {
		goto fg
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Bc
	if Bc != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
fg:
	mg = 379
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR == 0 {
		am = mg
		an = c
		goto i
	}
	Bd = 0
	Be = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[79])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[71])))
	ab9 = m.Env.PyDict_SetItem(m, cR, ab7, ab8)
	a = m.M
	if ab9 < Bd {
		fQ = mg
		fR = Bd
		fS = cR
		goto G
	}
	oi = 0
	iD = m.G1
	aca = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[204])))
	acb = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[52])))
	acc = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	acd = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[205])))
	cS = Fn4004(m, iD+725216, oi, aca, acb, acc, acd)
	a = m.M
	if cS == oi {
		fQ = mg
		fR = oi
		fS = cR
		goto G
	}
	ace = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+76)) = cR
	iE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < iE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = iE + 1
	if iE == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = iE
	if iE != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bm:
	acf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acg = m.G9
	ach = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[95])))
	if acf != acg {
		goto j7
	}
	aci = m.Env.PyDict_SetItem(m, c, Bf, cS)
	a = m.M
	Bg = aci
j8:
	Bh = 0
	if Bg < Bh {
		bd = mg
		be = c
		bf = cS
		bg = Bh
		goto o
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Bi {
		goto fh
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Bj
	if Bj != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
fh:
	Bk = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[4])))
	acl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[167])))
	Bl = 279
	acm = m.G8
	fi = Fn4003(m, acm, acl, ack, c)
	a = m.M
	if fi == 0 {
		am = Bl
		an = c
		goto i
	}
	acn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fi)
	a = m.M
	Bm = 0
	Bn = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[1])))
	acp = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[167])))
	acq = m.Env.PyDict_SetItem(m, aco, acp, fi)
	a = m.M
	if acq < Bm {
		bd = Bl
		be = c
		bf = fi
		bg = Bm
		goto o
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < Bo {
		goto fi
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = Bp
	if Bp != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
fi:
	Bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Bq {
		goto fj
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Br
	if Br != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fj:
	Bs = 0
	oj = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[4])))
	Bt = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[206])))
	acs = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[52])))
	f = Fn4002(m, Bs, acr, Bt, Bt, acs, Bs)
	a = m.M
	if f != 0 {
		goto j9
	}
	i = 1
	j = 388
	goto a
jI:
	Zx = m.Env.PyObject_SetItem(m, c, zN, bP)
	a = m.M
	zO = Zx
	goto jJ
jK:
	ZK = m.Env.PyObject_SetItem(m, c, zT, cA)
	a = m.M
	zU = ZK
	goto jL
jM:
	Z6 = m.Env.PyObject_SetItem(m, c, z5, cB)
	a = m.M
	z6 = Z6
	goto jN
jO:
	aaj = m.Env.PyObject_SetItem(m, c, Ac, cD)
	a = m.M
	Ad = aaj
	goto jP
jQ:
	aaw = m.Env.PyObject_SetItem(m, c, Ai, cF)
	a = m.M
	Aj = aaw
	goto jR
jS:
	aaJ = m.Env.PyObject_SetItem(m, c, Ap, cH)
	a = m.M
	Aq = aaJ
	goto jT
jU:
	aaW = m.Env.PyObject_SetItem(m, c, Aw, cJ)
	a = m.M
	Ax = aaW
	goto jV
jW:
	aa9 = m.Env.PyObject_SetItem(m, c, AD, cL)
	a = m.M
	AE = aa9
	goto jX
jZ:
	abq = m.Env.PyObject_SetItem(m, c, AN, bQ)
	a = m.M
	AO = abq
	goto j0
j1:
	abD = m.Env.PyObject_SetItem(m, c, AU, cN)
	a = m.M
	AV = abD
	goto j2
j3:
	abQ = m.Env.PyObject_SetItem(m, c, A0, cP)
	a = m.M
	A1 = abQ
	goto j4
j5:
	ab6 = m.Env.PyObject_SetItem(m, c, A8, cQ)
	a = m.M
	A9 = ab6
	goto j6
j7:
	acj = m.Env.PyObject_SetItem(m, c, Bf, cS)
	a = m.M
	Bg = acj
	goto j8
j9:
	act = *(*int32)(unsafe.Add(a, uint32(f)+4))
	acu = m.G9
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[207])))
	Bw = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[78])))
	if act != acu {
		goto ka
	}
	acv = m.Env.PyDict_SetItem(m, f, Bw, Bv)
	a = m.M
	Bx = acv
kb:
	ok = 0
	if ok <= Bx {
		goto kc
	}
	k1 = 389
	k2 = f
	k3 = ok
	k4 = 0
	goto P
ka:
	acw = m.Env.PyObject_SetItem(m, f, Bw, Bv)
	a = m.M
	Bx = acw
	goto kb
kc:
	bR = 391
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		ol = 0
		k5 = bR
		k6 = f
		k7 = ok
		k8 = ol
		k9 = ol
		la = ol
		goto O
	}
	By = 0
	acx = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[208])))
	acz = m.G5
	acA = m.Env.PyDict_SetItem(m, aj, acy, acz)
	a = m.M
	if acA < By {
		eJ = bR
		eK = f
		eL = aj
		eM = By
		goto B
	}
	om = 0
	acB = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[116])))
	acD = m.G30
	acE = m.Env.PyDict_SetItem(m, aj, acC, acD)
	a = m.M
	if acE < om {
		eJ = bR
		eK = f
		eL = aj
		eM = om
		goto B
	}
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		eJ = bR
		eK = f
		eL = aj
		eM = om
		goto B
	}
	Bz = 0
	BA = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[209])))
	acG = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[55])))
	acH = m.Env.PyDict_SetItem(m, as, acF, acG)
	a = m.M
	if acH < Bz {
		dP = bR
		dQ = f
		dR = aj
		dS = Bz
		dT = as
		goto w
	}
	BB = 0
	BC = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[208])))
	acJ = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[210])))
	acK = m.Env.PyDict_SetItem(m, as, acI, acJ)
	a = m.M
	if acK < BB {
		dP = bR
		dQ = f
		dR = aj
		dS = BB
		dT = as
		goto w
	}
	BD = 0
	BE = m.G1
	acL = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[116])))
	acM = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[68])))
	acN = m.Env.PyDict_SetItem(m, as, acL, acM)
	a = m.M
	if acN < BD {
		dP = bR
		dQ = f
		dR = aj
		dS = BD
		dT = as
		goto w
	}
	on = 0
	BF = m.G1
	acO = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[79])))
	acP = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[206])))
	acQ = m.Env.PyDict_SetItem(m, as, acO, acP)
	a = m.M
	if acQ < on {
		dP = bR
		dQ = f
		dR = aj
		dS = on
		dT = as
		goto w
	}
	iF = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[211])))
	acS = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[52])))
	acT = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[1])))
	acU = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[212])))
	cT = Fn4004(m, iF+725232, 1, acR, acS, acT, acU)
	a = m.M
	if cT == 0 {
		dP = bR
		dQ = f
		dR = aj
		dS = on
		dT = as
		goto w
	}
	acV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+68)) = aj
	BG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < BG {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = BG + 1
kd:
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = as
	BH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < BH {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = BH + 1
ke:
	BI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < BI {
		goto fk
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = BJ
	if BJ != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
fk:
	BK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < BK {
		goto fl
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = BL
	if BL != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
fl:
	BM = 0
	acW = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[82])))
	acY = Fn4005(m, f, acX, cT)
	a = m.M
	if !(BM <= acY) {
		dU = bR
		dV = f
		dW = cT
		dX = BM
		goto v
	}
	BN = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < BN {
		goto fm
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = BO
	if BO != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
fm:
	mh = 405
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		am = mh
		an = f
		goto i
	}
	BP = 0
	acZ = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[208])))
	ac1 = m.G5
	ac2 = m.Env.PyDict_SetItem(m, bq, ac0, ac1)
	a = m.M
	if ac2 < BP {
		pg = BP
		goto av
	}
	oo = 0
	ac3 = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[116])))
	ac5 = m.G30
	ac6 = m.Env.PyDict_SetItem(m, bq, ac4, ac5)
	a = m.M
	if ac6 < oo {
		pg = oo
		goto av
	}
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		pg = oo
		goto av
	}
	BQ = 0
	BR = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[209])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[55])))
	ac9 = m.Env.PyDict_SetItem(m, br, ac7, ac8)
	a = m.M
	if ac9 < BQ {
		mP = BQ
		goto aj
	}
	BS = 0
	BT = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[208])))
	adb = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[210])))
	adc = m.Env.PyDict_SetItem(m, br, ada, adb)
	a = m.M
	if adc < BS {
		mP = BS
		goto aj
	}
	BU = 0
	BV = m.G1
	add = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[116])))
	ade = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[68])))
	adf = m.Env.PyDict_SetItem(m, br, add, ade)
	a = m.M
	if adf < BU {
		mP = BU
		goto aj
	}
	op = 0
	iG = m.G1
	adg = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[213])))
	adh = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[52])))
	adi = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[1])))
	adj = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[214])))
	bS = Fn4004(m, iG+725248, op, adg, adh, adi, adj)
	a = m.M
	if bS == op {
		mP = op
		goto aj
	}
	adk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+68)) = bq
	BW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < BW {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = BW + 1
kf:
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = br
	BX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < BX {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = BX + 1
kg:
	BY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < BY {
		goto fn
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = BZ
	if BZ != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
fn:
	B0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < B0 {
		goto fo
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = B1
	if B1 != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
fo:
	adl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	adm = m.G9
	adn = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[102])))
	if adl != adm {
		goto kh
	}
	ado = m.Env.PyDict_SetItem(m, f, B2, bS)
	a = m.M
	B3 = ado
ki:
	B4 = 0
	if B4 <= B3 {
		goto kj
	}
	iH = 0
	t = mh
	s = f
	u = iH
	v = bS
	w = iH
	x = iH
	y = iH
	z = B4
	A = iH
	goto b
kh:
	adp = m.Env.PyObject_SetItem(m, f, B2, bS)
	a = m.M
	B3 = adp
	goto ki
kj:
	B5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < B5 {
		goto fp
	}
	B6 = B5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = B6
	if B6 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
fp:
	mi = 426
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		am = mi
		an = f
		goto i
	}
	oq = 0
	B7 = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[79])))
	adr = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[48])))
	ads = m.Env.PyDict_SetItem(m, cU, adq, adr)
	a = m.M
	if ads < oq {
		I = mi
		J = f
		K = cU
		L = oq
		goto d
	}
	iI = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[215])))
	adu = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[52])))
	adv = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[1])))
	adw = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[216])))
	cV = Fn4004(m, iI+725264, 8, adt, adu, adv, adw)
	a = m.M
	if cV == 0 {
		I = mi
		J = f
		K = cU
		L = oq
		goto d
	}
	adx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+76)) = cU
	iJ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = iJ + 1
	if iJ == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = iJ
	if iJ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bn:
	ady = *(*int32)(unsafe.Add(a, uint32(f)+4))
	adz = m.G9
	adA = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(adA)+uint32(_consts[121])))
	if ady != adz {
		goto kk
	}
	adB = m.Env.PyDict_SetItem(m, f, B8, cV)
	a = m.M
	B9 = adB
kl:
	Ca = 0
	if Ca <= B9 {
		goto km
	}
	iK = 0
	t = mi
	s = f
	u = iK
	v = Ca
	w = iK
	x = iK
	y = iK
	z = cV
	A = iK
	goto b
kk:
	adC = m.Env.PyObject_SetItem(m, f, B8, cV)
	a = m.M
	B9 = adC
	goto kl
km:
	Cb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < Cb {
		goto fq
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = Cc
	if Cc != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
fq:
	fj = 430
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		am = fj
		an = f
		goto i
	}
	Cd = 0
	Ce = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[122])))
	adE = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[123])))
	adF = m.Env.PyDict_SetItem(m, av, adD, adE)
	a = m.M
	if adF < Cd {
		I = fj
		J = f
		K = Cd
		L = av
		goto d
	}
	Cf = 0
	Cg = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[124])))
	adH = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[125])))
	adI = m.Env.PyDict_SetItem(m, av, adG, adH)
	a = m.M
	if adI < Cf {
		I = fj
		J = f
		K = Cf
		L = av
		goto d
	}
	Ch = 0
	Ci = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[126])))
	adK = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[127])))
	adL = m.Env.PyDict_SetItem(m, av, adJ, adK)
	a = m.M
	if adL < Ch {
		I = fj
		J = f
		K = Ch
		L = av
		goto d
	}
	or = 0
	Cj = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[79])))
	adN = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[83])))
	adO = m.Env.PyDict_SetItem(m, av, adM, adN)
	a = m.M
	if adO < or {
		I = fj
		J = f
		K = or
		L = av
		goto d
	}
	iL = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[217])))
	adQ = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[52])))
	adR = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[1])))
	adS = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[218])))
	cW = Fn4004(m, iL+725280, 8, adP, adQ, adR, adS)
	a = m.M
	if cW == 0 {
		I = fj
		J = f
		K = or
		L = av
		goto d
	}
	adT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+76)) = av
	iM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = iM + 1
	if iM == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = iM
	if iM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bo:
	adU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	adV = m.G9
	adW = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[130])))
	if adU != adV {
		goto kn
	}
	adX = m.Env.PyDict_SetItem(m, f, Ck, cW)
	a = m.M
	Cl = adX
ko:
	Cm = 0
	if Cm <= Cl {
		goto kp
	}
	iN = 0
	t = fj
	s = f
	u = iN
	v = cW
	w = iN
	x = iN
	y = iN
	z = Cm
	A = iN
	goto b
kn:
	adY = m.Env.PyObject_SetItem(m, f, Ck, cW)
	a = m.M
	Cl = adY
	goto ko
kp:
	Cn = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Cn {
		goto fr
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Co
	if Co != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
fr:
	mj = 438
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		am = mj
		an = f
		goto i
	}
	os = 0
	Cp = m.G1
	adZ = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[79])))
	ad0 = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[83])))
	ad1 = m.Env.PyDict_SetItem(m, cX, adZ, ad0)
	a = m.M
	if ad1 < os {
		I = mj
		J = f
		K = cX
		L = os
		goto d
	}
	iO = m.G1
	ad2 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[219])))
	ad3 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[52])))
	ad4 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	ad5 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[220])))
	cY = Fn4004(m, iO+725296, 8, ad2, ad3, ad4, ad5)
	a = m.M
	if cY == 0 {
		I = mj
		J = f
		K = cX
		L = os
		goto d
	}
	ad6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+76)) = cX
	iP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iP {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = iP + 1
	if iP == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = iP
	if iP != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bp:
	ad7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad8 = m.G9
	ad9 = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[133])))
	if ad7 != ad8 {
		goto kq
	}
	aea = m.Env.PyDict_SetItem(m, f, Cq, cY)
	a = m.M
	Cr = aea
kr:
	Cs = 0
	if Cs <= Cr {
		goto ks
	}
	iQ = 0
	t = mj
	s = f
	u = iQ
	v = Cs
	w = iQ
	x = iQ
	y = iQ
	z = cY
	A = iQ
	goto b
kq:
	aeb = m.Env.PyObject_SetItem(m, f, Cq, cY)
	a = m.M
	Cr = aeb
	goto kr
ks:
	Ct = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Ct {
		goto fs
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Cu
	if Cu != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
fs:
	mk = 442
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		gZ = mk
		goto I
	}
	Cv = 0
	Cw = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[79])))
	aed = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[83])))
	aee = m.Env.PyDict_SetItem(m, cZ, aec, aed)
	a = m.M
	if aee < Cv {
		I = mk
		J = f
		K = Cv
		L = cZ
		goto d
	}
	ot = 0
	iR = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[221])))
	aeg = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[52])))
	aeh = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[1])))
	aei = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[222])))
	c0 = Fn4004(m, iR+725312, ot, aef, aeg, aeh, aei)
	a = m.M
	if c0 == ot {
		I = mk
		J = f
		K = ot
		L = cZ
		goto d
	}
	aej = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+76)) = cZ
	iS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iS {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iS + 1
	if iS == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iS
	if iS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bq:
	aek = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ael = m.G9
	aem = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(aem)+uint32(_consts[136])))
	if aek != ael {
		goto kt
	}
	aen = m.Env.PyDict_SetItem(m, f, Cx, c0)
	a = m.M
	Cy = aen
ku:
	Cz = 0
	if Cz <= Cy {
		goto kv
	}
	iT = 0
	t = mk
	s = f
	u = iT
	v = c0
	w = iT
	x = iT
	y = iT
	z = Cz
	A = iT
	goto b
kt:
	aeo = m.Env.PyObject_SetItem(m, f, Cx, c0)
	a = m.M
	Cy = aeo
	goto ku
kv:
	CA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < CA {
		goto ft
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = CB
	if CB != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ft:
	ml = 451
	c1 = m.Env.PyDict_New(m)
	a = m.M
	if c1 == 0 {
		gZ = ml
		goto I
	}
	CC = 0
	CD = m.G1
	aep = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[79])))
	aeq = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[83])))
	aer = m.Env.PyDict_SetItem(m, c1, aep, aeq)
	a = m.M
	if aer < CC {
		I = ml
		J = f
		K = c1
		L = CC
		goto d
	}
	ou = 0
	iU = m.G1
	aes = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[223])))
	aet = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[52])))
	aeu = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[1])))
	aev = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[224])))
	c2 = Fn4004(m, iU+725328, ou, aes, aet, aeu, aev)
	a = m.M
	if c2 == ou {
		I = ml
		J = f
		K = c1
		L = ou
		goto d
	}
	aew = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+76)) = c1
	iV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iV {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = iV + 1
	if iV == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = iV
	if iV != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
br:
	aex = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aey = m.G9
	aez = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(aez)+uint32(_consts[139])))
	if aex != aey {
		goto kw
	}
	aeA = m.Env.PyDict_SetItem(m, f, CE, c2)
	a = m.M
	CF = aeA
kx:
	CG = 0
	if CG <= CF {
		goto ky
	}
	iW = 0
	t = ml
	s = f
	u = iW
	v = CG
	w = iW
	x = iW
	y = iW
	z = c2
	A = iW
	goto b
kw:
	aeB = m.Env.PyObject_SetItem(m, f, CE, c2)
	a = m.M
	CF = aeB
	goto kx
ky:
	CH = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < CH {
		goto fu
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = CI
	if CI != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
fu:
	mm = 455
	ef = m.Env.PyDict_New(m)
	a = m.M
	if ef == 0 {
		gZ = mm
		goto I
	}
	CJ = 0
	CK = m.G1
	aeC = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[79])))
	aeD = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[55])))
	aeE = m.Env.PyDict_SetItem(m, ef, aeC, aeD)
	a = m.M
	if aeE < CJ {
		KY = CJ
		goto cH
	}
	ov = 0
	iX = m.G1
	aeF = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[225])))
	aeG = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[52])))
	aeH = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1])))
	aeI = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[226])))
	fk = Fn4004(m, iX+725344, ov, aeF, aeG, aeH, aeI)
	a = m.M
	if fk == ov {
		KY = ov
		goto cH
	}
	aeJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+76)) = ef
	iY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iY {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = iY + 1
	if iY == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = iY
	if iY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bs:
	CL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CL
	aeK = m.G1
	aeL = *(*int32)(unsafe.Add(a, uint32(aeK)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	fl = Fn4001(m, aeL, b+52, -2147483647)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < CM {
		goto fv
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = CN
	if CN != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
fv:
	if fl == 0 {
		KW = mm
		KX = CL
		goto cI
	}
	aeM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aeN = m.G9
	aeO = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(aeO)+uint32(_consts[227])))
	if aeM != aeN {
		goto kz
	}
	aeP = m.Env.PyDict_SetItem(m, f, CO, fl)
	a = m.M
	CP = aeP
kA:
	CQ = 0
	if CQ <= CP {
		goto kB
	}
	iZ = 0
	t = mm
	s = f
	u = iZ
	v = CQ
	w = iZ
	x = iZ
	y = iZ
	z = fl
	A = iZ
	goto b
kz:
	aeQ = m.Env.PyObject_SetItem(m, f, CO, fl)
	a = m.M
	CP = aeQ
	goto kA
kB:
	CR = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < CR {
		goto fw
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = CS
	if CS != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
fw:
	i0 = 460
	c3 = m.Env.PyDict_New(m)
	a = m.M
	if c3 == 0 {
		gZ = i0
		goto I
	}
	CT = 0
	CU = m.G1
	aeR = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[79])))
	aeS = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[210])))
	aeT = m.Env.PyDict_SetItem(m, c3, aeR, aeS)
	a = m.M
	if aeT < CT {
		I = i0
		J = f
		K = c3
		L = CT
		goto d
	}
	ow = 0
	i1 = m.G1
	aeU = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[228])))
	aeV = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[52])))
	aeW = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[1])))
	aeX = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[229])))
	fm = Fn4004(m, i1+725360, ow, aeU, aeV, aeW, aeX)
	a = m.M
	if fm == ow {
		I = i0
		J = f
		K = c3
		L = ow
		goto d
	}
	aeY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+76)) = c3
	i2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < i2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i2 + 1
	if i2 == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i2
	if i2 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bt:
	CV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CV
	aeZ = m.G1
	ae0 = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	fn = Fn4001(m, ae0, b+52, -2147483647)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < CW {
		goto fx
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = CX
	if CX != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
fx:
	if fn == 0 {
		KW = i0
		KX = CV
		goto cI
	}
	ae1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae2 = m.G9
	ae3 = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(ae3)+uint32(_consts[208])))
	if ae1 != ae2 {
		goto kC
	}
	ae4 = m.Env.PyDict_SetItem(m, f, CY, fn)
	a = m.M
	CZ = ae4
kD:
	C0 = 0
	if C0 <= CZ {
		goto kE
	}
	i3 = 0
	t = i0
	s = f
	u = i3
	v = C0
	w = i3
	x = i3
	y = i3
	z = fn
	A = i3
	goto b
kC:
	ae5 = m.Env.PyObject_SetItem(m, f, CY, fn)
	a = m.M
	CZ = ae5
	goto kD
kE:
	C1 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < C1 {
		goto fy
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = C2
	if C2 != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
fy:
	mn = 465
	c4 = m.Env.PyDict_New(m)
	a = m.M
	if c4 == 0 {
		gZ = mn
		goto I
	}
	C3 = 0
	C4 = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[79])))
	ae7 = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[74])))
	ae8 = m.Env.PyDict_SetItem(m, c4, ae6, ae7)
	a = m.M
	if ae8 < C3 {
		I = mn
		J = f
		K = C3
		L = c4
		goto d
	}
	ox = 0
	i4 = m.G1
	ae9 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[230])))
	afa = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[52])))
	afb = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[1])))
	afc = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[231])))
	c5 = Fn4004(m, i4+725376, ox, ae9, afa, afb, afc)
	a = m.M
	if c5 == ox {
		I = mn
		J = f
		K = ox
		L = c4
		goto d
	}
	afd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+76)) = c4
	i5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < i5 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = i5 + 1
	if i5 == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = i5
	if i5 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bu:
	afe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aff = m.G9
	afg = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(afg)+uint32(_consts[95])))
	if afe != aff {
		goto kF
	}
	afh = m.Env.PyDict_SetItem(m, f, C5, c5)
	a = m.M
	C6 = afh
kG:
	C7 = 0
	if C7 <= C6 {
		goto kH
	}
	dU = mn
	dV = f
	dW = c5
	dX = C7
	goto v
kF:
	afi = m.Env.PyObject_SetItem(m, f, C5, c5)
	a = m.M
	C6 = afi
	goto kG
kH:
	C8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < C8 {
		goto fz
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = C9
	if C9 != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
fz:
	Da = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[4])))
	afk = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[206])))
	Db = 388
	afl = m.G8
	fo = Fn4003(m, afl, afk, afj, f)
	a = m.M
	if fo == 0 {
		gZ = Db
		goto I
	}
	afm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	Dc = 0
	Dd = m.G1
	afn = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[1])))
	afo = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[206])))
	afp = m.Env.PyDict_SetItem(m, afn, afo, fo)
	a = m.M
	if !(Dc <= afp) {
		dU = Db
		dV = f
		dW = fo
		dX = Dc
		goto v
	}
	De = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < De {
		goto fA
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Df
	if Df != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
fA:
	Dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Dg {
		goto fB
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Dh
	if Dh != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
fB:
	afq = m.G1
	afr = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[206])))
	gI = Fn3999(m, afr)
	a = m.M
	if gI == 0 {
		i = 1
		j = 474
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gI
	Di = 0
	Dj = 474
	ak = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ak == 0 {
		mo = 0
		kR = Dj
		kS = gI
		kT = mo
		kU = Di
		kV = mo
		kW = mo
		kX = mo
		goto R
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Dk {
		goto fC
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Dl
	if Dl != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
fC:
	Dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Dm {
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = Dm + 1
kI:
	O = Fn4006(m, ak)
	a = m.M
	if O == 0 {
		i6 = 0
		t = Dj
		s = ak
		u = i6
		v = Di
		w = i6
		x = ak
		y = i6
		z = i6
		A = i6
		goto b
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Dn {
		goto fD
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = Do
	if Do != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
fD:
	R = Fn4007(m, O)
	a = m.M
	if R == 0 {
		Dp = 0
		kF = 474
		kG = Dp
		kH = ak
		kI = O
		kJ = Dp
		goto U
	}
	Dq = 0
	Dr = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[232])))
	afs = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[52])))
	k = Fn4002(m, R, O, Ds, Ds, afs, Dq)
	a = m.M
	if k == 0 {
		aC = 474
		aD = R
		aE = Dq
		aF = ak
		aG = O
		goto k
	}
	if O == ak {
		goto kJ
	}
	Dt = 0
	aft = m.G1
	afu = m.Env.PyDict_SetItemString(m, k, aft+106098, ak)
	a = m.M
	if !(Dt <= afu) {
		ab = 474
		ac = R
		ad = Dt
		ae = ak
		af = k
		ag = O
		goto g
	}
kJ:
	Du = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Du {
		goto fE
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = Dv
	if Dv != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
fE:
	Dw = 0
	S = m.Env.PyList_New(m, Dw)
	a = m.M
	if S == 0 {
		dP = 474
		dQ = R
		dR = Dw
		dS = k
		dT = O
		goto w
	}
	afv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	afw = m.G9
	Dx = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[233])))
	Dz = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[78])))
	if afv != afw {
		goto kK
	}
	afx = m.Env.PyDict_SetItem(m, k, Dz, Dy)
	a = m.M
	DA = afx
kL:
	oy = 0
	if oy <= DA {
		goto kM
	}
	pd = 475
	pe = oy
	goto aw
kK:
	afy = m.Env.PyObject_SetItem(m, k, Dz, Dy)
	a = m.M
	DA = afy
	goto kL
kM:
	gJ = 477
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		kK = gJ
		kL = R
		kM = 0
		kN = S
		kO = k
		kP = O
		kQ = oy
		goto T
	}
	afz = m.G1
	afA = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[208])))
	afB = m.G5
	afC = m.Env.PyDict_SetItem(m, aH, afA, afB)
	a = m.M
	if afC < 0 {
		aX = gJ
		aY = aH
		goto s
	}
	afD = m.G1
	afE = *(*int32)(unsafe.Add(a, uint32(afD)+uint32(_consts[116])))
	afF = m.G30
	afG = m.Env.PyDict_SetItem(m, aH, afE, afF)
	a = m.M
	if afG < 0 {
		aX = gJ
		aY = aH
		goto s
	}
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		aX = gJ
		aY = aH
		goto s
	}
	DB = m.G1
	afH = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[209])))
	afI = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[55])))
	afJ = m.Env.PyDict_SetItem(m, aU, afH, afI)
	a = m.M
	if afJ < 0 {
		goto X
	}
	DC = m.G1
	afK = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[208])))
	afL = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[210])))
	afM = m.Env.PyDict_SetItem(m, aU, afK, afL)
	a = m.M
	if afM < 0 {
		goto X
	}
	DD = m.G1
	afN = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[116])))
	afO = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[68])))
	afP = m.Env.PyDict_SetItem(m, aU, afN, afO)
	a = m.M
	if afP < 0 {
		goto X
	}
	DE = m.G1
	afQ = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[79])))
	afR = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[48])))
	afS = m.Env.PyDict_SetItem(m, aU, afQ, afR)
	a = m.M
	if afS < 0 {
		goto X
	}
	i7 = m.G1
	afT = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[234])))
	afU = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[52])))
	afV = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	afW = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[235])))
	c6 = Fn4004(m, i7+725392, 1, afT, afU, afV, afW)
	a = m.M
	if c6 == 0 {
		goto X
	}
	afX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+68)) = aH
	DF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < DF {
		goto kN
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = DF + 1
kN:
	*(*int32)(unsafe.Add(a, uint32(c6)+76)) = aU
	DG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < DG {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = DG + 1
kO:
	DH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < DH {
		goto fF
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = DI
	if DI != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
fF:
	DJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < DJ {
		goto fG
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = DK
	if DK != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
fG:
	DL = 0
	afY = m.G1
	afZ = *(*int32)(unsafe.Add(a, uint32(afY)+uint32(_consts[82])))
	af0 = Fn4005(m, k, afZ, c6)
	a = m.M
	if !(DL <= af0) {
		DM = 0
		t = gJ
		s = R
		u = DM
		v = DL
		w = c6
		x = S
		y = k
		z = O
		A = DM
		goto b
	}
	DN = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < DN {
		goto fH
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = DO
	if DO != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
fH:
	mp = 486
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		eI = mp
		goto C
	}
	DP = 0
	af1 = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[208])))
	af3 = m.G5
	af4 = m.Env.PyDict_SetItem(m, bs, af2, af3)
	a = m.M
	if af4 < DP {
		pc = DP
		goto ax
	}
	oz = 0
	af5 = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[116])))
	af7 = m.G30
	af8 = m.Env.PyDict_SetItem(m, bs, af6, af7)
	a = m.M
	if af8 < oz {
		pc = oz
		goto ax
	}
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		pc = oz
		goto ax
	}
	DQ = 0
	DR = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[209])))
	aga = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[55])))
	agb = m.Env.PyDict_SetItem(m, aV, af9, aga)
	a = m.M
	if agb < DQ {
		kz = DQ
		goto Y
	}
	DS = 0
	DT = m.G1
	agc = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[208])))
	agd = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[210])))
	age = m.Env.PyDict_SetItem(m, aV, agc, agd)
	a = m.M
	if age < DS {
		kz = DS
		goto Y
	}
	DU = 0
	DV = m.G1
	agf = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[116])))
	agg = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[68])))
	agh = m.Env.PyDict_SetItem(m, aV, agf, agg)
	a = m.M
	if agh < DU {
		kz = DU
		goto Y
	}
	DW = 0
	DX = m.G1
	agi = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[79])))
	agj = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[83])))
	agk = m.Env.PyDict_SetItem(m, aV, agi, agj)
	a = m.M
	if agk < DW {
		kz = DW
		goto Y
	}
	oA = 0
	i8 = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[236])))
	agm = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[52])))
	agn = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	ago = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[237])))
	bt = Fn4004(m, i8+725408, oA, agl, agm, agn, ago)
	a = m.M
	if bt == oA {
		kz = oA
		goto Y
	}
	agp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	agq = m.Env.PyList_Append(m, S, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+68)) = bs
	DY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < DY {
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = DY + 1
kP:
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = aV
	DZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < DZ {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = DZ + 1
kQ:
	D0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < D0 {
		goto fI
	}
	D1 = D0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = D1
	if D1 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
fI:
	D2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < D2 {
		goto fJ
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = D3
	if D3 != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
fJ:
	agr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ags = m.G9
	agt = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(agt)+uint32(_consts[102])))
	if agr != ags {
		goto kR
	}
	agu = m.Env.PyDict_SetItem(m, k, D4, bt)
	a = m.M
	D5 = agu
kS:
	if 0 <= D5 {
		goto kT
	}
	oB = 0
	t = mp
	s = R
	u = oB
	v = bt
	w = oB
	x = S
	y = k
	z = O
	A = oB
	goto b
kR:
	agv = m.Env.PyObject_SetItem(m, k, D4, bt)
	a = m.M
	D5 = agv
	goto kS
kT:
	D6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < D6 {
		goto fK
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = D7
	if D7 != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
fK:
	mq = 498
	eg = m.Env.PyDict_New(m)
	a = m.M
	if eg == 0 {
		eI = mq
		goto C
	}
	D8 = 0
	D9 = m.G1
	agw = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[79])))
	agx = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[206])))
	agy = m.Env.PyDict_SetItem(m, eg, agw, agx)
	a = m.M
	if agy < D8 {
		KS = D8
		goto cJ
	}
	oC = 0
	i9 = m.G1
	agz = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[238])))
	agA = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[52])))
	agB = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[1])))
	agC = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[239])))
	fp = Fn4004(m, i9+725424, oC, agz, agA, agB, agC)
	a = m.M
	if fp == oC {
		KS = oC
		goto cJ
	}
	agD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fp)+76)) = eg
	ja = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < ja {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = ja + 1
	if ja == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = ja
	if ja != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bv:
	Ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ea
	agE = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	fq = Fn4001(m, agF, b+52, -2147483647)
	a = m.M
	Eb = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < Eb {
		goto fL
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = Ec
	if Ec != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
fL:
	if fq == 0 {
		aX = mq
		aY = Ea
		goto s
	}
	agG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	agH = m.G9
	agI = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(agI)+uint32(_consts[240])))
	if agG != agH {
		goto kU
	}
	agJ = m.Env.PyDict_SetItem(m, k, Ed, fq)
	a = m.M
	Ee = agJ
kV:
	if 0 <= Ee {
		goto kW
	}
	oD = 0
	t = mq
	s = R
	u = oD
	v = fq
	w = oD
	x = S
	y = k
	z = O
	A = oD
	goto b
kU:
	agK = m.Env.PyObject_SetItem(m, k, Ed, fq)
	a = m.M
	Ee = agK
	goto kV
kW:
	Ef = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < Ef {
		goto fM
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = Eg
	if Eg != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
fM:
	mr = 509
	c7 = m.Env.PyDict_New(m)
	a = m.M
	if c7 == 0 {
		eI = mr
		goto C
	}
	Eh = m.G1
	agL = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[79])))
	agM = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[83])))
	agN = m.Env.PyDict_SetItem(m, c7, agL, agM)
	a = m.M
	if agN < 0 {
		aX = mr
		aY = c7
		goto s
	}
	jb = m.G1
	agO = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[241])))
	agP = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[52])))
	agQ = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[1])))
	agR = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[242])))
	c8 = Fn4004(m, jb+725440, 8, agO, agP, agQ, agR)
	a = m.M
	if c8 == 0 {
		aX = mr
		aY = c7
		goto s
	}
	agS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = c7
	jc = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jc {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = jc + 1
	if jc == 1073741823 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = jc
	if jc != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bw:
	agT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	agU = m.G9
	agV = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(agV)+uint32(_consts[133])))
	if agT != agU {
		goto kX
	}
	agW = m.Env.PyDict_SetItem(m, k, Ei, c8)
	a = m.M
	Ej = agW
kY:
	Ek = 0
	if Ek <= Ej {
		goto kZ
	}
	fT = mr
	fU = R
	fV = c8
	fW = Ek
	fX = S
	fY = k
	fZ = O
	goto F
kX:
	agX = m.Env.PyObject_SetItem(m, k, Ei, c8)
	a = m.M
	Ej = agX
	goto kY
kZ:
	El = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < El {
		goto fN
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Em
	if Em != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
fN:
	oE = 512
	eh = m.Env.PyDict_New(m)
	a = m.M
	if eh == 0 {
		eI = oE
		goto C
	}
	En = 0
	Eo = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[79])))
	agZ = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[83])))
	ag0 = m.Env.PyDict_SetItem(m, eh, agY, agZ)
	a = m.M
	if ag0 < En {
		KR = En
		goto cK
	}
	oF = 0
	jd = m.G1
	ag1 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[243])))
	ag2 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[52])))
	ag3 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[1])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[244])))
	c9 = Fn4004(m, jd+725456, oF, ag1, ag2, ag3, ag4)
	a = m.M
	if c9 == oF {
		KR = oF
		goto cK
	}
	ag5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+76)) = eh
	je = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < je {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = je + 1
	if je == 1073741823 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = je
	if je != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bx:
	ag6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ag7 = m.G9
	ag8 = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(ag8)+uint32(_consts[136])))
	if ag6 != ag7 {
		goto k0
	}
	ag9 = m.Env.PyDict_SetItem(m, k, Ep, c9)
	a = m.M
	Eq = ag9
k1:
	if 0 <= Eq {
		goto k2
	}
	oG = 0
	t = oE
	s = R
	u = oG
	v = c9
	w = oG
	x = S
	y = k
	z = O
	A = oG
	goto b
k0:
	aha = m.Env.PyObject_SetItem(m, k, Ep, c9)
	a = m.M
	Eq = aha
	goto k1
k2:
	Er = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Er {
		goto fO
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = Es
	if Es != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
fO:
	ms = 515
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		eI = ms
		goto C
	}
	Et = m.G1
	ahb = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[79])))
	ahc = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[83])))
	ahd = m.Env.PyDict_SetItem(m, da, ahb, ahc)
	a = m.M
	if ahd < 0 {
		aX = ms
		aY = da
		goto s
	}
	jf = m.G1
	Eu = 0
	ahe = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[245])))
	ahf = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[52])))
	ahg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[1])))
	ahh = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[246])))
	db = Fn4004(m, jf+725472, Eu, ahe, ahf, ahg, ahh)
	a = m.M
	if db == Eu {
		aX = ms
		aY = da
		goto s
	}
	ahi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = da
	jg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < jg {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = jg + 1
	if jg == 1073741823 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = jg
	if jg != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
by:
	ahj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ahk = m.G9
	ahl = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[139])))
	if ahj != ahk {
		goto k3
	}
	ahm = m.Env.PyDict_SetItem(m, k, Ev, db)
	a = m.M
	Ew = ahm
k4:
	Ex = 0
	if Ex <= Ew {
		goto k5
	}
	fT = ms
	fU = R
	fV = db
	fW = Ex
	fX = S
	fY = k
	fZ = O
	goto F
k3:
	ahn = m.Env.PyObject_SetItem(m, k, Ev, db)
	a = m.M
	Ew = ahn
	goto k4
k5:
	Ey = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Ey {
		goto fP
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = Ez
	if Ez != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
fP:
	mt = 518
	ei = m.Env.PyDict_New(m)
	a = m.M
	if ei == 0 {
		eI = mt
		goto C
	}
	EA = 0
	EB = m.G1
	aho = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[79])))
	ahp = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[55])))
	ahq = m.Env.PyDict_SetItem(m, ei, aho, ahp)
	a = m.M
	if ahq < EA {
		KP = EA
		goto cL
	}
	oH = 0
	jh = m.G1
	ahr = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[247])))
	ahs = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[52])))
	aht = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[1])))
	ahu = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[248])))
	fr = Fn4004(m, jh+725488, oH, ahr, ahs, aht, ahu)
	a = m.M
	if fr == oH {
		KP = oH
		goto cL
	}
	ahv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+76)) = ei
	ji = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ji {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = ji + 1
	if ji == 1073741823 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = ji
	if ji != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bz:
	EC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EC
	ahw = m.G1
	ahx = *(*int32)(unsafe.Add(a, uint32(ahw)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fr
	fs = Fn4001(m, ahx, b+52, -2147483647)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < ED {
		goto fQ
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = EE
	if EE != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
fQ:
	if fs == 0 {
		aX = mt
		aY = EC
		goto s
	}
	ahy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ahz = m.G9
	ahA = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[227])))
	if ahy != ahz {
		goto k6
	}
	ahB = m.Env.PyDict_SetItem(m, k, EF, fs)
	a = m.M
	EG = ahB
k7:
	EH = 0
	if EH <= EG {
		goto k8
	}
	fT = mt
	fU = R
	fV = fs
	fW = EH
	fX = S
	fY = k
	fZ = O
	goto F
k6:
	ahC = m.Env.PyObject_SetItem(m, k, EF, fs)
	a = m.M
	EG = ahC
	goto k7
k8:
	EI = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < EI {
		goto fR
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = EJ
	if EJ != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
fR:
	jj = 525
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		eI = jj
		goto C
	}
	EK = m.G1
	ahD = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[79])))
	ahE = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[210])))
	ahF = m.Env.PyDict_SetItem(m, dc, ahD, ahE)
	a = m.M
	if ahF < 0 {
		aX = jj
		aY = dc
		goto s
	}
	jk = m.G1
	EL = 0
	ahG = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[249])))
	ahH = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[52])))
	ahI = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[1])))
	ahJ = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[250])))
	ft = Fn4004(m, jk+725504, EL, ahG, ahH, ahI, ahJ)
	a = m.M
	if ft == EL {
		aX = jj
		aY = dc
		goto s
	}
	ahK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft)+76)) = dc
	jl = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = jl + 1
	if jl == 1073741823 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = jl
	if jl != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bA:
	EM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EM
	ahL = m.G1
	ahM = *(*int32)(unsafe.Add(a, uint32(ahL)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ft
	fu = Fn4001(m, ahM, b+52, -2147483647)
	a = m.M
	EN = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < EN {
		goto fS
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = EO
	if EO != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
fS:
	if fu == 0 {
		aX = jj
		aY = EM
		goto s
	}
	ahN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ahO = m.G9
	ahP = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[208])))
	if ahN != ahO {
		goto k9
	}
	ahQ = m.Env.PyDict_SetItem(m, k, EP, fu)
	a = m.M
	EQ = ahQ
la:
	ER = 0
	if ER <= EQ {
		goto lb
	}
	fT = jj
	fU = R
	fV = fu
	fW = ER
	fX = S
	fY = k
	fZ = O
	goto F
k9:
	ahR = m.Env.PyObject_SetItem(m, k, EP, fu)
	a = m.M
	EQ = ahR
	goto la
lb:
	ES = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ES {
		goto fT
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ET
	if ET != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
fT:
	oI = 529
	ej = m.Env.PyDict_New(m)
	a = m.M
	if ej == 0 {
		eI = oI
		goto C
	}
	EU = 0
	EV = m.G1
	ahS = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[79])))
	ahT = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[74])))
	ahU = m.Env.PyDict_SetItem(m, ej, ahS, ahT)
	a = m.M
	if ahU < EU {
		KO = EU
		goto cM
	}
	oJ = 0
	jm = m.G1
	ahV = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[251])))
	ahW = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[52])))
	ahX = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[1])))
	ahY = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[252])))
	dd = Fn4004(m, jm+725520, oJ, ahV, ahW, ahX, ahY)
	a = m.M
	if dd == oJ {
		KO = oJ
		goto cM
	}
	ahZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+76)) = ej
	jn = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jn {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = jn + 1
	if jn == 1073741823 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = jn
	if jn != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bB:
	ah0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ah1 = m.G9
	ah2 = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(ah2)+uint32(_consts[95])))
	if ah0 != ah1 {
		goto lc
	}
	ah3 = m.Env.PyDict_SetItem(m, k, EW, dd)
	a = m.M
	EX = ah3
ld:
	EY = 0
	if EY <= EX {
		goto le
	}
	EZ = 0
	t = oI
	s = R
	u = EZ
	v = EY
	w = EZ
	x = S
	y = k
	z = O
	A = dd
	goto b
lc:
	ah4 = m.Env.PyObject_SetItem(m, k, EW, dd)
	a = m.M
	EX = ah4
	goto ld
le:
	E0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < E0 {
		goto fU
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = E1
	if E1 != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
fU:
	ah5 = m.G1
	ah6 = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[232])))
	ek = Fn4003(m, R, ah6, O, k)
	a = m.M
	if ek == 0 {
		pd = 474
		pe = 0
		goto aw
	}
	ah7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
	a = m.M
	Fn4008(m, S, ek)
	a = m.M
	E2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < E2 {
		goto fV
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = E3
	if E3 != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
fV:
	E4 = 0
	E5 = m.G1
	ah8 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[1])))
	ah9 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[232])))
	aia = m.Env.PyDict_SetItem(m, ah8, ah9, ek)
	a = m.M
	if !(E4 <= aia) {
		oK = 0
		t = 474
		s = R
		u = oK
		v = E4
		w = oK
		x = oK
		y = k
		z = O
		A = ek
		goto b
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < E6 {
		goto fW
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = E7
	if E7 != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
fW:
	E8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E8 {
		goto fX
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E9
	if E9 != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
fX:
	Fa = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Fa {
		goto fY
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Fb
	if Fb != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
fY:
	Fc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Fc {
		goto fZ
	}
	Fd = Fc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Fd
	if Fd != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
fZ:
	Fe = 0
	oL = m.G1
	aib = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[4])))
	Ff = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[253])))
	aic = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[52])))
	e = Fn4002(m, Fe, aib, Ff, Ff, aic, Fe)
	a = m.M
	if e == 0 {
		i = 1
		j = 536
		goto a
	}
	aid = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aie = m.G9
	Fg = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[77])))
	Fi = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[78])))
	if aid != aie {
		goto lf
	}
	aif = m.Env.PyDict_SetItem(m, e, Fi, Fh)
	a = m.M
	Fj = aif
lg:
	oM = 0
	if oM <= Fj {
		goto lh
	}
	kx = 537
	ky = oM
	goto Z
lf:
	aig = m.Env.PyObject_SetItem(m, e, Fi, Fh)
	a = m.M
	Fj = aig
	goto lg
lh:
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		kx = 539
		ky = oM
		goto Z
	}
	Fk = 0
	oN = 539
	Fl = m.G1
	aih = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[61])))
	aii = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[62])))
	aij = m.Env.PyDict_SetItem(m, bu, aih, aii)
	a = m.M
	if aij < Fk {
		I = oN
		J = bu
		K = Fk
		L = e
		goto d
	}
	oO = 0
	Fm = m.G1
	aik = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[79])))
	ail = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[253])))
	aim = m.Env.PyDict_SetItem(m, bu, aik, ail)
	a = m.M
	if aim < oO {
		I = oN
		J = bu
		K = oO
		L = e
		goto d
	}
	jo = m.G1
	ain = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[254])))
	aio = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[52])))
	aip = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	aiq = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[255])))
	el = Fn4004(m, jo+725536, 1, ain, aio, aip, aiq)
	a = m.M
	if el == 0 {
		I = oN
		J = bu
		K = oO
		L = e
		goto d
	}
	air = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+76)) = bu
	jp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = jp + 1
	if jp == 1073741823 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = jp
	if jp != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bC:
	Fn = 0
	ais = m.G1
	ait = *(*int32)(unsafe.Add(a, uint32(ais)+uint32(_consts[82])))
	aiu = Fn4005(m, e, ait, el)
	a = m.M
	if !(Fn <= aiu) {
		o9 = 539
		pa = el
		pb = Fn
		goto ay
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < Fo {
		goto f0
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = Fp
	if Fp != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
f0:
	oP = 545
	de = m.Env.PyDict_New(m)
	a = m.M
	if de == 0 {
		aI = oP
		goto n
	}
	Fq = m.G1
	aiv = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[79])))
	aiw = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[83])))
	aix = m.Env.PyDict_SetItem(m, de, aiv, aiw)
	a = m.M
	if !(0 <= aix) {
		mu = 0
		B = oP
		C = mu
		D = mu
		E = mu
		F = de
		G = e
		H = mu
		goto c
	}
	jq = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[256])))
	aiz = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[52])))
	aiA = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	aiB = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[257])))
	df = Fn4004(m, jq+725552, 8, aiy, aiz, aiA, aiB)
	a = m.M
	if df == 0 {
		mv = 0
		B = oP
		C = mv
		D = mv
		E = mv
		F = de
		G = e
		H = mv
		goto c
	}
	aiC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+76)) = de
	jr = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < jr {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = jr + 1
	if jr == 1073741823 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = jr
	if jr != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bD:
	aiD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aiE = m.G9
	aiF = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(aiF)+uint32(_consts[121])))
	if aiD != aiE {
		goto li
	}
	aiG = m.Env.PyDict_SetItem(m, e, Fr, df)
	a = m.M
	Fs = aiG
lj:
	Ft = 0
	if Ft <= Fs {
		goto lk
	}
	KI = 545
	KJ = df
	KK = Ft
	goto cN
li:
	aiH = m.Env.PyObject_SetItem(m, e, Fr, df)
	a = m.M
	Fs = aiH
	goto lj
lk:
	Fu = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Fu {
		goto f1
	}
	Fv = Fu + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = Fv
	if Fv != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
f1:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		kx = 548
		ky = 0
		goto Z
	}
	Fw = 0
	js = 548
	Fx = m.G1
	aiI = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[122])))
	aiJ = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[123])))
	aiK = m.Env.PyDict_SetItem(m, aw, aiI, aiJ)
	a = m.M
	if aiK < Fw {
		I = js
		J = aw
		K = Fw
		L = e
		goto d
	}
	Fy = 0
	Fz = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[124])))
	aiM = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[125])))
	aiN = m.Env.PyDict_SetItem(m, aw, aiL, aiM)
	a = m.M
	if aiN < Fy {
		I = js
		J = aw
		K = Fy
		L = e
		goto d
	}
	FA = 0
	FB = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[126])))
	aiP = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[127])))
	aiQ = m.Env.PyDict_SetItem(m, aw, aiO, aiP)
	a = m.M
	if aiQ < FA {
		I = js
		J = aw
		K = FA
		L = e
		goto d
	}
	oQ = 0
	FC = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[79])))
	aiS = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[83])))
	aiT = m.Env.PyDict_SetItem(m, aw, aiR, aiS)
	a = m.M
	if aiT < oQ {
		I = js
		J = aw
		K = oQ
		L = e
		goto d
	}
	jt = m.G1
	aiU = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[258])))
	aiV = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[52])))
	aiW = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	aiX = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[259])))
	dg = Fn4004(m, jt+725568, 8, aiU, aiV, aiW, aiX)
	a = m.M
	if dg == 0 {
		I = js
		J = aw
		K = oQ
		L = e
		goto d
	}
	aiY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+76)) = aw
	ju = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ju {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ju + 1
	if ju == 1073741823 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ju
	if ju != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bE:
	aiZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai0 = m.G9
	ai1 = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(ai1)+uint32(_consts[130])))
	if aiZ != ai0 {
		goto ll
	}
	ai2 = m.Env.PyDict_SetItem(m, e, FD, dg)
	a = m.M
	FE = ai2
lm:
	FF = 0
	if FF <= FE {
		goto ln
	}
	o9 = 548
	pa = dg
	pb = FF
	goto ay
ll:
	ai3 = m.Env.PyObject_SetItem(m, e, FD, dg)
	a = m.M
	FE = ai3
	goto lm
ln:
	FG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < FG {
		goto f2
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = FH
	if FH != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
f2:
	mw = 556
	em = m.Env.PyDict_New(m)
	a = m.M
	if em == 0 {
		aI = mw
		goto n
	}
	FI = m.G1
	ai4 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[79])))
	ai5 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[62])))
	ai6 = m.Env.PyDict_SetItem(m, em, ai4, ai5)
	a = m.M
	if ai6 < 0 {
		goto cO
	}
	jv = m.G1
	FJ = 0
	ai7 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[260])))
	ai8 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[52])))
	ai9 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	aja = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[261])))
	fv = Fn4004(m, jv+725584, FJ, ai7, ai8, ai9, aja)
	a = m.M
	if fv == FJ {
		goto cO
	}
	ajb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+76)) = em
	jw = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jw {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = jw + 1
	if jw == 1073741823 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = jw
	if jw != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ajc = m.G1
	ajd = *(*int32)(unsafe.Add(a, uint32(ajc)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	fw = Fn4001(m, ajd, b+52, -2147483647)
	a = m.M
	FK = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < FK {
		goto f3
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = FL
	if FL != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
f3:
	if fw == 0 {
		kB = mw
		kC = e
		goto V
	}
	aje = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ajf = m.G9
	ajg = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[61])))
	if aje != ajf {
		goto lo
	}
	ajh = m.Env.PyDict_SetItem(m, e, FM, fw)
	a = m.M
	FN = ajh
lp:
	if 0 <= FN {
		goto lq
	}
	mx = 0
	B = mw
	C = mx
	D = mx
	E = mx
	F = fw
	G = e
	H = mx
	goto c
lo:
	aji = m.Env.PyObject_SetItem(m, e, FM, fw)
	a = m.M
	FN = aji
	goto lp
lq:
	FO = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < FO {
		goto f4
	}
	FP = FO + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = FP
	if FP != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
f4:
	ajj = m.G1
	ajk = *(*int32)(unsafe.Add(a, uint32(ajj)+uint32(_consts[61])))
	FQ = m.Env.PyObject_GetItem(m, e, ajk)
	a = m.M
	if FQ != 0 {
		en = FQ
		goto f5
	}
	ajl = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ajm = *(*int32)(unsafe.Add(a, uint32(ajl)+uint32(_consts[61])))
	FR = Fn3999(m, ajm)
	a = m.M
	if FR != 0 {
		en = FR
		goto f5
	}
	kx = 573
	ky = 0
	goto Z
f5:
	ajn = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(ajn)+uint32(_consts[262])))
	ajo = *(*int32)(unsafe.Add(a, uint32(en)+4))
	FT = *(*int32)(unsafe.Add(a, uint32(ajo)+72))
	if FT == 0 {
		goto lr
	}
	ajp = m.T0[FT].(func(*base.Module, int32, int32) int32)(m, en, FS)
	a = m.M
	eo = ajp
ls:
	if eo != 0 {
		goto lt
	}
	KI = 573
	KJ = en
	KK = 0
	goto cN
lr:
	ajq = m.Env.PyObject_GetAttr(m, en, FS)
	a = m.M
	eo = ajq
	goto ls
lt:
	FU = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < FU {
		goto f6
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = FV
	if FV != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
f6:
	dh = m.Env.PyDict_New(m)
	a = m.M
	if dh == 0 {
		o9 = 573
		pa = 0
		pb = eo
		goto ay
	}
	FW = 0
	FX = m.G1
	ajr = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[227])))
	ajs = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[62])))
	ajt = m.Env.PyDict_SetItem(m, dh, ajr, ajs)
	a = m.M
	if ajt < FW {
		o8 = FW
		goto az
	}
	FY = 0
	FZ = m.G1
	aju = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[79])))
	ajv = *(*int32)(unsafe.Add(a, uint32(FZ)+uint32(_consts[83])))
	ajw = m.Env.PyDict_SetItem(m, dh, aju, ajv)
	a = m.M
	if ajw < FY {
		o8 = FY
		goto az
	}
	oR = 0
	jx = m.G1
	ajx = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[260])))
	ajy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[52])))
	ajz = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	ajA = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[263])))
	fx = Fn4004(m, jx+725600, oR, ajx, ajy, ajz, ajA)
	a = m.M
	if fx == oR {
		o8 = oR
		goto az
	}
	ajB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fx)+76)) = dh
	jy = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jy {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = jy + 1
	if jy == 1073741823 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = jy
	if jy != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fx
	fy = Fn4001(m, eo, b+52, -2147483647)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < F0 {
		goto f7
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = F1
	if F1 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
f7:
	F2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < F2 {
		goto f8
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = F3
	if F3 != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
f8:
	F4 = 573
	if fy == 0 {
		aI = F4
		goto n
	}
	ajC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ajD = m.G9
	ajE = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(ajE)+uint32(_consts[61])))
	if ajC != ajD {
		goto lu
	}
	ajF = m.Env.PyDict_SetItem(m, e, F5, fy)
	a = m.M
	F6 = ajF
lv:
	if 0 <= F6 {
		goto lw
	}
	my = 0
	B = F4
	C = my
	D = my
	E = my
	F = fy
	G = e
	H = my
	goto c
lu:
	ajG = m.Env.PyObject_SetItem(m, e, F5, fy)
	a = m.M
	F6 = ajG
	goto lv
lw:
	F7 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < F7 {
		goto f9
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = F8
	if F8 != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
f9:
	mz = 577
	ep = m.Env.PyDict_New(m)
	a = m.M
	if ep == 0 {
		aI = mz
		goto n
	}
	F9 = m.G1
	ajH = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[79])))
	ajI = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[55])))
	ajJ = m.Env.PyDict_SetItem(m, ep, ajH, ajI)
	a = m.M
	if ajJ < 0 {
		goto cP
	}
	jz = m.G1
	Ga = 0
	ajK = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[264])))
	ajL = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[52])))
	ajM = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	ajN = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[265])))
	fz = Fn4004(m, jz+725616, Ga, ajK, ajL, ajM, ajN)
	a = m.M
	if fz == Ga {
		goto cP
	}
	ajO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+76)) = ep
	jA = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = jA + 1
	if jA == 1073741823 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = jA
	if jA != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ajP = m.G1
	ajQ = *(*int32)(unsafe.Add(a, uint32(ajP)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fz
	fA = Fn4001(m, ajQ, b+52, -2147483647)
	a = m.M
	Gb = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < Gb {
		goto ga
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = Gc
	if Gc != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
ga:
	if fA == 0 {
		kB = mz
		kC = e
		goto V
	}
	ajR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ajS = m.G9
	ajT = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(ajT)+uint32(_consts[60])))
	if ajR != ajS {
		goto lx
	}
	ajU = m.Env.PyDict_SetItem(m, e, Gd, fA)
	a = m.M
	Ge = ajU
ly:
	if 0 <= Ge {
		goto lz
	}
	mA = 0
	B = mz
	C = mA
	D = mA
	E = mA
	F = fA
	G = e
	H = mA
	goto c
lx:
	ajV = m.Env.PyObject_SetItem(m, e, Gd, fA)
	a = m.M
	Ge = ajV
	goto ly
lz:
	Gf = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < Gf {
		goto gb
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = Gg
	if Gg != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
gb:
	mB = 582
	eq = m.Env.PyDict_New(m)
	a = m.M
	if eq == 0 {
		aI = mB
		goto n
	}
	Gh = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[79])))
	ajX = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[62])))
	ajY = m.Env.PyDict_SetItem(m, eq, ajW, ajX)
	a = m.M
	if ajY < 0 {
		goto cQ
	}
	jB = m.G1
	Gi = 0
	ajZ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[266])))
	aj0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[52])))
	aj1 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	aj2 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[267])))
	fB = Fn4004(m, jB+725632, Gi, ajZ, aj0, aj1, aj2)
	a = m.M
	if fB == Gi {
		goto cQ
	}
	aj3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+76)) = eq
	jC = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jC {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jC + 1
	if jC == 1073741823 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jC
	if jC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aj4 = m.G1
	aj5 = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fB
	fC = Fn4001(m, aj5, b+52, -2147483647)
	a = m.M
	Gj = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < Gj {
		goto gc
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = Gk
	if Gk != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
gc:
	if fC == 0 {
		kB = mB
		kC = e
		goto V
	}
	aj6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj7 = m.G9
	aj8 = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[268])))
	if aj6 != aj7 {
		goto lA
	}
	aj9 = m.Env.PyDict_SetItem(m, e, Gl, fC)
	a = m.M
	Gm = aj9
lB:
	if 0 <= Gm {
		goto lC
	}
	mC = 0
	B = mB
	C = mC
	D = mC
	E = mC
	F = fC
	G = e
	H = mC
	goto c
lA:
	aka = m.Env.PyObject_SetItem(m, e, Gl, fC)
	a = m.M
	Gm = aka
	goto lB
lC:
	Gn = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < Gn {
		goto gd
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = Go
	if Go != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
gd:
	oS = 587
	er = m.Env.PyDict_New(m)
	a = m.M
	if er == 0 {
		aI = oS
		goto n
	}
	Gp = m.G1
	akb = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[79])))
	akc = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[83])))
	akd = m.Env.PyDict_SetItem(m, er, akb, akc)
	a = m.M
	if akd < 0 {
		goto cR
	}
	jD = m.G1
	Gq = 0
	ake = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[269])))
	akf = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[52])))
	akg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	akh = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[270])))
	di = Fn4004(m, jD+725648, Gq, ake, akf, akg, akh)
	a = m.M
	if di == Gq {
		goto cR
	}
	aki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+76)) = er
	jE = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jE {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = jE + 1
	if jE == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = jE
	if jE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bJ:
	akj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	akk = m.G9
	akl = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[136])))
	if akj != akk {
		goto lD
	}
	akm = m.Env.PyDict_SetItem(m, e, Gr, di)
	a = m.M
	Gs = akm
lE:
	if 0 <= Gs {
		goto lF
	}
	aZ = oS
	a0 = di
	a1 = 0
	a2 = e
	goto r
lD:
	akn = m.Env.PyObject_SetItem(m, e, Gr, di)
	a = m.M
	Gs = akn
	goto lE
lF:
	Gt = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Gt {
		goto ge
	}
	Gu = Gt + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Gu
	if Gu != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ge:
	oT = 597
	dj = m.Env.PyDict_New(m)
	a = m.M
	if dj == 0 {
		aI = oT
		goto n
	}
	Gv = m.G1
	ako = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[271])))
	akp = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[272])))
	akq = m.Env.PyDict_SetItem(m, dj, ako, akp)
	a = m.M
	if akq < 0 {
		goto aA
	}
	Gw = m.G1
	akr = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[79])))
	aks = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[83])))
	akt = m.Env.PyDict_SetItem(m, dj, akr, aks)
	a = m.M
	if akt < 0 {
		goto aA
	}
	jF = m.G1
	Gx = 0
	aku = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[273])))
	akv = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[52])))
	akw = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	akx = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[274])))
	dk = Fn4004(m, jF+725664, Gx, aku, akv, akw, akx)
	a = m.M
	if dk == Gx {
		goto aA
	}
	aky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+76)) = dj
	jG = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jG {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = jG + 1
	if jG == 1073741823 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = jG
	if jG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bK:
	akz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	akA = m.G9
	akB = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(akB)+uint32(_consts[275])))
	if akz != akA {
		goto lG
	}
	akC = m.Env.PyDict_SetItem(m, e, Gy, dk)
	a = m.M
	Gz = akC
lH:
	if 0 <= Gz {
		goto lI
	}
	mD = 0
	B = oT
	C = mD
	D = mD
	E = mD
	F = dk
	G = e
	H = mD
	goto c
lG:
	akD = m.Env.PyObject_SetItem(m, e, Gy, dk)
	a = m.M
	Gz = akD
	goto lH
lI:
	GA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < GA {
		goto gf
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = GB
	if GB != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
gf:
	oU = 607
	es = m.Env.PyDict_New(m)
	a = m.M
	if es == 0 {
		aI = oU
		goto n
	}
	GC = m.G1
	akE = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[79])))
	akF = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[83])))
	akG = m.Env.PyDict_SetItem(m, es, akE, akF)
	a = m.M
	if akG < 0 {
		goto cS
	}
	jH = m.G1
	akH = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[276])))
	akI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[52])))
	akJ = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	akK = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[277])))
	dl = Fn4004(m, jH+725680, 8, akH, akI, akJ, akK)
	a = m.M
	if dl == 0 {
		goto cS
	}
	akL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+76)) = es
	jI = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jI {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jI + 1
	if jI == 1073741823 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jI
	if jI != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
bL:
	akM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	akN = m.G9
	akO = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(akO)+uint32(_consts[133])))
	if akM != akN {
		goto lJ
	}
	akP = m.Env.PyDict_SetItem(m, e, GD, dl)
	a = m.M
	GE = akP
lK:
	if 0 <= GE {
		goto lL
	}
	aZ = oU
	a0 = dl
	a1 = 0
	a2 = e
	goto r
lJ:
	akQ = m.Env.PyObject_SetItem(m, e, GD, dl)
	a = m.M
	GE = akQ
	goto lK
lL:
	GF = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < GF {
		goto gg
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = GG
	if GG != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
gg:
	oV = 615
	dm = m.Env.PyDict_New(m)
	a = m.M
	if dm == 0 {
		aI = oV
		goto n
	}
	GH = m.G1
	akR = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[271])))
	akS = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[272])))
	akT = m.Env.PyDict_SetItem(m, dm, akR, akS)
	a = m.M
	if akT < 0 {
		goto aB
	}
	GI = m.G1
	akU = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[79])))
	akV = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[83])))
	akW = m.Env.PyDict_SetItem(m, dm, akU, akV)
	a = m.M
	if akW < 0 {
		goto aB
	}
	jJ = m.G1
	akX = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[278])))
	akY = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[52])))
	akZ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	ak0 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[279])))
	dn = Fn4004(m, jJ+725696, 8, akX, akY, akZ, ak0)
	a = m.M
	if dn == 0 {
		goto aB
	}
	ak1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+76)) = dm
	jK = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jK {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = jK + 1
	if jK == 1073741823 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = jK
	if jK != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bM:
	ak2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak3 = m.G9
	ak4 = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(ak4)+uint32(_consts[280])))
	if ak2 != ak3 {
		goto lM
	}
	ak5 = m.Env.PyDict_SetItem(m, e, GJ, dn)
	a = m.M
	GK = ak5
lN:
	if 0 <= GK {
		goto lO
	}
	mE = 0
	B = oV
	C = mE
	D = mE
	E = mE
	F = dn
	G = e
	H = mE
	goto c
lM:
	ak6 = m.Env.PyObject_SetItem(m, e, GJ, dn)
	a = m.M
	GK = ak6
	goto lN
lO:
	GL = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < GL {
		goto gh
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = GM
	if GM != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
gh:
	oW = 624
	et = m.Env.PyDict_New(m)
	a = m.M
	if et == 0 {
		aI = oW
		goto n
	}
	GN = m.G1
	ak7 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[79])))
	ak8 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[83])))
	ak9 = m.Env.PyDict_SetItem(m, et, ak7, ak8)
	a = m.M
	if ak9 < 0 {
		goto cT
	}
	jL = m.G1
	GO = 0
	ala = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[281])))
	alb = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[52])))
	alc = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	ald = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[282])))
	do = Fn4004(m, jL+725712, GO, ala, alb, alc, ald)
	a = m.M
	if do == GO {
		goto cT
	}
	ale = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+76)) = et
	jM = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jM {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jM + 1
	if jM == 1073741823 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jM
	if jM != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bN:
	alf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	alg = m.G9
	alh = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(alh)+uint32(_consts[139])))
	if alf != alg {
		goto lP
	}
	ali = m.Env.PyDict_SetItem(m, e, GP, do)
	a = m.M
	GQ = ali
lQ:
	if 0 <= GQ {
		goto lR
	}
	aZ = oW
	a0 = do
	a1 = 0
	a2 = e
	goto r
lP:
	alj = m.Env.PyObject_SetItem(m, e, GP, do)
	a = m.M
	GQ = alj
	goto lQ
lR:
	GR = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < GR {
		goto gi
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = GS
	if GS != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
gi:
	oX = 634
	dp = m.Env.PyDict_New(m)
	a = m.M
	if dp == 0 {
		aI = oX
		goto n
	}
	GT = m.G1
	alk = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[271])))
	all = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[272])))
	alm = m.Env.PyDict_SetItem(m, dp, alk, all)
	a = m.M
	if alm < 0 {
		goto aC
	}
	GU = m.G1
	aln = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[79])))
	alo = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[83])))
	alp = m.Env.PyDict_SetItem(m, dp, aln, alo)
	a = m.M
	if alp < 0 {
		goto aC
	}
	jN = m.G1
	GV = 0
	alq = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[283])))
	alr = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[52])))
	als = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	alt = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[284])))
	dq = Fn4004(m, jN+725728, GV, alq, alr, als, alt)
	a = m.M
	if dq == GV {
		goto aC
	}
	alu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+76)) = dp
	jO = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < jO {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = jO + 1
	if jO == 1073741823 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = jO
	if jO != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bO:
	alv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	alw = m.G9
	alx = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[285])))
	if alv != alw {
		goto lS
	}
	aly = m.Env.PyDict_SetItem(m, e, GW, dq)
	a = m.M
	GX = aly
lT:
	if 0 <= GX {
		goto lU
	}
	mF = 0
	B = oX
	C = mF
	D = mF
	E = mF
	F = dq
	G = e
	H = mF
	goto c
lS:
	alz = m.Env.PyObject_SetItem(m, e, GW, dq)
	a = m.M
	GX = alz
	goto lT
lU:
	GY = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < GY {
		goto gj
	}
	GZ = GY + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = GZ
	if GZ != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
gj:
	oY = 644
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu == 0 {
		aI = oY
		goto n
	}
	G2 = m.G1
	alA = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[79])))
	alB = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[58])))
	alC = m.Env.PyDict_SetItem(m, eu, alA, alB)
	a = m.M
	if alC < 0 {
		goto cU
	}
	jP = m.G1
	G4 = 0
	alD = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[286])))
	alE = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[52])))
	alF = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	alG = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[287])))
	dr = Fn4004(m, jP+725744, G4, alD, alE, alF, alG)
	a = m.M
	if dr == G4 {
		goto cU
	}
	alH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr)+76)) = eu
	jQ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = jQ + 1
	if jQ == 1073741823 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = jQ
	if jQ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bP:
	alI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	alJ = m.G9
	alK = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(alK)+uint32(_consts[95])))
	if alI != alJ {
		goto lV
	}
	alL = m.Env.PyDict_SetItem(m, e, Ha, dr)
	a = m.M
	Hb = alL
lW:
	if 0 <= Hb {
		goto lX
	}
	aZ = oY
	a0 = dr
	a1 = 0
	a2 = e
	goto r
lV:
	alM = m.Env.PyObject_SetItem(m, e, Ha, dr)
	a = m.M
	Hb = alM
	goto lW
lX:
	Hc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Hc {
		goto gk
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Hd
	if Hd != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
gk:
	He = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[4])))
	alO = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[253])))
	Hf = 536
	alP = m.G8
	fD = Fn4003(m, alP, alO, alN, e)
	a = m.M
	if fD == 0 {
		aI = Hf
		goto n
	}
	alQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	Hg = m.G1
	alR = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[1])))
	alS = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[253])))
	alT = m.Env.PyDict_SetItem(m, alR, alS, fD)
	a = m.M
	if !(0 <= alT) {
		aZ = Hf
		a0 = fD
		a1 = 0
		a2 = e
		goto r
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < Hh {
		goto gl
	}
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = Hi
	if Hi != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
gl:
	Hj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Hj {
		goto gm
	}
	Hk = Hj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Hk
	if Hk != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
gm:
	alU = m.G1
	alV = *(*int32)(unsafe.Add(a, uint32(alU)+uint32(_consts[253])))
	gK = Fn3999(m, alV)
	a = m.M
	if gK == 0 {
		i = 1
		j = 654
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gK
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		eN = 654
		eO = 0
		eP = gK
		goto A
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < Hl {
		goto gn
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = Hm
	if Hm != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
gn:
	Hn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Hn {
		goto lY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = Hn + 1
lY:
	n = Fn4006(m, al)
	a = m.M
	if n == 0 {
		mG = 0
		B = 654
		C = al
		D = mG
		E = mG
		F = mG
		G = al
		H = mG
		goto c
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Ho {
		goto gp
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Hp
	if Hp != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
gp:
	p = Fn4007(m, n)
	a = m.M
	if p == 0 {
		Hq = 0
		ln = 654
		lo = al
		lp = Hq
		lq = n
		lr = Hq
		goto ao
	}
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[288])))
	alW = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[52])))
	d = Fn4002(m, p, n, Hs, Hs, alW, 0)
	a = m.M
	if d == 0 {
		W = 654
		X = al
		Y = 0
		Z = n
		aa = p
		goto h
	}
	if n == al {
		goto lZ
	}
	alX = m.G1
	alY = m.Env.PyDict_SetItemString(m, d, alX+106098, al)
	a = m.M
	if !(0 <= alY) {
		W = 654
		X = al
		Y = d
		Z = n
		aa = p
		goto h
	}
lZ:
	Ht = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Ht {
		goto gq
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Hu
	if Hu != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
gq:
	alZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al0 = m.G9
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[289])))
	Hx = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[78])))
	if alZ != al0 {
		goto l0
	}
	al1 = m.Env.PyDict_SetItem(m, d, Hx, Hw)
	a = m.M
	Hy = al1
l1:
	oZ = 0
	if oZ <= Hy {
		goto l2
	}
	gU = 655
	gV = d
	gW = n
	gX = p
	gY = oZ
	goto J
l0:
	al2 = m.Env.PyObject_SetItem(m, d, Hx, Hw)
	a = m.M
	Hy = al2
	goto l1
l2:
	ds = m.Env.PyDict_New(m)
	a = m.M
	if ds == 0 {
		gU = 657
		gV = d
		gW = n
		gX = p
		gY = oZ
		goto J
	}
	Hz = m.G1
	al3 = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[61])))
	al4 = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[62])))
	al5 = m.Env.PyDict_SetItem(m, ds, al3, al4)
	a = m.M
	if al5 < 0 {
		goto aD
	}
	HA = m.G1
	al6 = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[79])))
	al7 = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[48])))
	al8 = m.Env.PyDict_SetItem(m, ds, al6, al7)
	a = m.M
	if al8 < 0 {
		goto aD
	}
	jR = m.G1
	al9 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[290])))
	ama = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[52])))
	amb = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	amc = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[291])))
	ev = Fn4004(m, jR+725760, 1, al9, ama, amb, amc)
	a = m.M
	if ev == 0 {
		goto aD
	}
	amd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+76)) = ds
	jS = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < jS {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = jS + 1
	if jS == 1073741823 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = jS
	if jS != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bQ:
	ame = m.G1
	amf = *(*int32)(unsafe.Add(a, uint32(ame)+uint32(_consts[82])))
	amg = Fn4005(m, d, amf, ev)
	a = m.M
	if !(0 <= amg) {
		HB = 0
		B = 657
		C = HB
		D = HB
		E = d
		F = n
		G = p
		H = ev
		goto c
	}
	HC = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < HC {
		goto gr
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = HD
	if HD != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
gr:
	o0 = 660
	dt = m.Env.PyDict_New(m)
	a = m.M
	if dt == 0 {
		mK = o0
		goto ak
	}
	HE = m.G1
	amh = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[61])))
	ami = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[62])))
	amj = m.Env.PyDict_SetItem(m, dt, amh, ami)
	a = m.M
	if amj < 0 {
		goto aE
	}
	HF = m.G1
	amk = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[79])))
	aml = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[83])))
	amm = m.Env.PyDict_SetItem(m, dt, amk, aml)
	a = m.M
	if amm < 0 {
		goto aE
	}
	jT = m.G1
	HG = 0
	amn = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[292])))
	amo = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[52])))
	amp = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
	amq = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[293])))
	du = Fn4004(m, jT+725776, HG, amn, amo, amp, amq)
	a = m.M
	if du == HG {
		goto aE
	}
	amr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+76)) = dt
	jU = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < jU {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = jU + 1
	if jU == 1073741823 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = jU
	if jU != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bR:
	ams = *(*int32)(unsafe.Add(a, uint32(d)+4))
	amt = m.G9
	amu = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(amu)+uint32(_consts[102])))
	if ams != amt {
		goto l3
	}
	amv = m.Env.PyDict_SetItem(m, d, HH, du)
	a = m.M
	HI = amv
l4:
	if 0 <= HI {
		goto l5
	}
	W = o0
	X = du
	Y = d
	Z = n
	aa = p
	goto h
l3:
	amw = m.Env.PyObject_SetItem(m, d, HH, du)
	a = m.M
	HI = amw
	goto l4
l5:
	HJ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < HJ {
		goto gs
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = HK
	if HK != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
gs:
	ew = m.Env.PyDict_New(m)
	a = m.M
	if ew == 0 {
		gU = 664
		gV = d
		gW = n
		gX = p
		gY = 0
		goto J
	}
	HL = 0
	HM = m.G1
	amx = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[79])))
	amy = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[253])))
	amz = m.Env.PyDict_SetItem(m, ew, amx, amy)
	a = m.M
	if amz < HL {
		KD = HL
		goto cV
	}
	o1 = 0
	jV = m.G1
	amA = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[294])))
	amB = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[52])))
	amC = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[1])))
	amD = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[295])))
	fE = Fn4004(m, jV+725792, o1, amA, amB, amC, amD)
	a = m.M
	if fE == o1 {
		KD = o1
		goto cV
	}
	amE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+76)) = ew
	jW = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < jW {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = jW + 1
	if jW == 1073741823 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = jW
	if jW != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	amF = m.G1
	amG = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE
	fF = Fn4001(m, amG, b+52, -2147483647)
	a = m.M
	HN = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < HN {
		goto gt
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = HO
	if HO != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
gt:
	if fF == 0 {
		dL = 664
		dM = d
		dN = n
		dO = p
		goto x
	}
	amH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	amI = m.G9
	amJ = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[296])))
	if amH != amI {
		goto l6
	}
	amK = m.Env.PyDict_SetItem(m, d, HP, fF)
	a = m.M
	HQ = amK
l7:
	if 0 <= HQ {
		goto l8
	}
	W = 664
	X = fF
	Y = d
	Z = n
	aa = p
	goto h
l6:
	amL = m.Env.PyObject_SetItem(m, d, HP, fF)
	a = m.M
	HQ = amL
	goto l7
l8:
	HR = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < HR {
		goto gu
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = HS
	if HS != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
gu:
	o2 = 673
	ex = m.Env.PyDict_New(m)
	a = m.M
	if ex == 0 {
		mK = o2
		goto ak
	}
	HT = m.G1
	amM = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[79])))
	amN = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[83])))
	amO = m.Env.PyDict_SetItem(m, ex, amM, amN)
	a = m.M
	if amO < 0 {
		goto cW
	}
	jX = m.G1
	amP = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[297])))
	amQ = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[52])))
	amR = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	amS = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[298])))
	dv = Fn4004(m, jX+725808, 8, amP, amQ, amR, amS)
	a = m.M
	if dv == 0 {
		goto cW
	}
	amT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+76)) = ex
	jY = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jY {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = jY + 1
	if jY == 1073741823 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = jY
	if jY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bT:
	amU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	amV = m.G9
	amW = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[121])))
	if amU != amV {
		goto l9
	}
	amX = m.Env.PyDict_SetItem(m, d, HU, dv)
	a = m.M
	HV = amX
ma:
	if 0 <= HV {
		goto mb
	}
	HW = 0
	B = o2
	C = HW
	D = dv
	E = d
	F = n
	G = p
	H = HW
	goto c
l9:
	amY = m.Env.PyObject_SetItem(m, d, HU, dv)
	a = m.M
	HV = amY
	goto ma
mb:
	HX = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < HX {
		goto gv
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = HY
	if HY != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
gv:
	o3 = 676
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		mK = o3
		goto ak
	}
	HZ = m.G1
	amZ = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[122])))
	am0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[123])))
	am1 = m.Env.PyDict_SetItem(m, bv, amZ, am0)
	a = m.M
	if am1 < 0 {
		goto aa
	}
	H0 = m.G1
	am2 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[124])))
	am3 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[125])))
	am4 = m.Env.PyDict_SetItem(m, bv, am2, am3)
	a = m.M
	if am4 < 0 {
		goto aa
	}
	H1 = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[126])))
	am6 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[127])))
	am7 = m.Env.PyDict_SetItem(m, bv, am5, am6)
	a = m.M
	if am7 < 0 {
		goto aa
	}
	H2 = m.G1
	am8 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[79])))
	am9 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[83])))
	ana = m.Env.PyDict_SetItem(m, bv, am8, am9)
	a = m.M
	if ana < 0 {
		goto aa
	}
	jZ = m.G1
	anb = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[299])))
	anc = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[52])))
	and = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	ane = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[300])))
	dw = Fn4004(m, jZ+725824, 8, anb, anc, and, ane)
	a = m.M
	if dw == 0 {
		goto aa
	}
	anf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+76)) = bv
	j0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < j0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = j0 + 1
	if j0 == 1073741823 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = j0
	if j0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bU:
	ang = *(*int32)(unsafe.Add(a, uint32(d)+4))
	anh = m.G9
	ani = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(ani)+uint32(_consts[130])))
	if ang != anh {
		goto mc
	}
	anj = m.Env.PyDict_SetItem(m, d, H3, dw)
	a = m.M
	H4 = anj
md:
	if 0 <= H4 {
		goto me
	}
	W = o3
	X = dw
	Y = d
	Z = n
	aa = p
	goto h
mc:
	ank = m.Env.PyObject_SetItem(m, d, H3, dw)
	a = m.M
	H4 = ank
	goto md
me:
	H5 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < H5 {
		goto gw
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = H6
	if H6 != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
gw:
	mH = 684
	ey = m.Env.PyDict_New(m)
	a = m.M
	if ey == 0 {
		mK = mH
		goto ak
	}
	H7 = m.G1
	anl = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[79])))
	anm = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[62])))
	ann = m.Env.PyDict_SetItem(m, ey, anl, anm)
	a = m.M
	if ann < 0 {
		goto cX
	}
	j1 = m.G1
	H8 = 0
	ano = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[301])))
	anp = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[52])))
	anq = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	anr = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[302])))
	fG = Fn4004(m, j1+725840, H8, ano, anp, anq, anr)
	a = m.M
	if fG == H8 {
		goto cX
	}
	ans = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+76)) = ey
	j2 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < j2 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = j2 + 1
	if j2 == 1073741823 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = j2
	if j2 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ant = m.G1
	anu = *(*int32)(unsafe.Add(a, uint32(ant)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG
	fH = Fn4001(m, anu, b+52, -2147483647)
	a = m.M
	H9 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < H9 {
		goto gx
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = Ia
	if Ia != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
gx:
	if fH == 0 {
		KA = mH
		goto cY
	}
	anv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	anw = m.G9
	anx = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(anx)+uint32(_consts[61])))
	if anv != anw {
		goto mf
	}
	anz = m.Env.PyDict_SetItem(m, d, Ib, fH)
	a = m.M
	Ic = anz
mg:
	if 0 <= Ic {
		goto mh
	}
	W = mH
	X = fH
	Y = d
	Z = n
	aa = p
	goto h
mf:
	anA = m.Env.PyObject_SetItem(m, d, Ib, fH)
	a = m.M
	Ic = anA
	goto mg
mh:
	Id = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < Id {
		goto gy
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = Ie
	if Ie != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
gy:
	anB = m.G1
	anC = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[61])))
	If = m.Env.PyObject_GetItem(m, d, anC)
	a = m.M
	if If != 0 {
		ez = If
		goto gz
	}
	anD = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	anE = *(*int32)(unsafe.Add(a, uint32(anD)+uint32(_consts[61])))
	Ig = Fn3999(m, anE)
	a = m.M
	if Ig != 0 {
		ez = Ig
		goto gz
	}
	gU = 691
	gV = d
	gW = n
	gX = p
	gY = 0
	goto J
gz:
	anF = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(anF)+uint32(_consts[262])))
	anG = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	Ii = *(*int32)(unsafe.Add(a, uint32(anG)+72))
	if Ii == 0 {
		goto mi
	}
	anH = m.T0[Ii].(func(*base.Module, int32, int32) int32)(m, ez, Ih)
	a = m.M
	eA = anH
mj:
	j3 = 691
	if eA != 0 {
		goto mk
	}
	Ij = 0
	B = j3
	C = Ij
	D = ez
	E = d
	F = n
	G = p
	H = Ij
	goto c
mi:
	anI = m.Env.PyObject_GetAttr(m, ez, Ih)
	a = m.M
	eA = anI
	goto mj
mk:
	Ik = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < Ik {
		goto gA
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = Il
	if Il != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
gA:
	dx = m.Env.PyDict_New(m)
	a = m.M
	if dx == 0 {
		Im = 0
		B = j3
		C = Im
		D = Im
		E = d
		F = n
		G = p
		H = eA
		goto c
	}
	In = m.G1
	anJ = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[227])))
	anK = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[62])))
	anL = m.Env.PyDict_SetItem(m, dx, anJ, anK)
	a = m.M
	if anL < 0 {
		goto aF
	}
	Io = m.G1
	anM = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[79])))
	anN = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[83])))
	anO = m.Env.PyDict_SetItem(m, dx, anM, anN)
	a = m.M
	if anO < 0 {
		goto aF
	}
	j4 = m.G1
	Ip = 0
	anP = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[301])))
	anQ = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[52])))
	anR = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	anS = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[303])))
	fI = Fn4004(m, j4+725856, Ip, anP, anQ, anR, anS)
	a = m.M
	if fI == Ip {
		goto aF
	}
	anT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+76)) = dx
	j5 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < j5 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = j5 + 1
	if j5 == 1073741823 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = j5
	if j5 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fI
	fJ = Fn4001(m, eA, b+52, -2147483647)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < Iq {
		goto gB
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = Ir
	if Ir != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
gB:
	Is = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < Is {
		goto gC
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = It
	if It != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
gC:
	if fJ == 0 {
		gR = j3
		goto L
	}
	anU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	anV = m.G9
	anW = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[61])))
	if anU != anV {
		goto ml
	}
	anX = m.Env.PyDict_SetItem(m, d, Iu, fJ)
	a = m.M
	Iv = anX
mm:
	if 0 <= Iv {
		goto mn
	}
	W = j3
	X = fJ
	Y = d
	Z = n
	aa = p
	goto h
ml:
	anY = m.Env.PyObject_SetItem(m, d, Iu, fJ)
	a = m.M
	Iv = anY
	goto mm
mn:
	Iw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Iw {
		goto gD
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Ix
	if Ix != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
gD:
	eB = m.Env.PyDict_New(m)
	a = m.M
	if eB == 0 {
		gS = 704
		gT = 0
		goto K
	}
	Iy = m.G1
	anZ = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[79])))
	an0 = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[55])))
	an1 = m.Env.PyDict_SetItem(m, eB, anZ, an0)
	a = m.M
	if an1 < 0 {
		goto c0
	}
	j6 = m.G1
	Iz = 0
	an2 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[304])))
	an3 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[52])))
	an4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	an5 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[305])))
	fK = Fn4004(m, j6+725872, Iz, an2, an3, an4, an5)
	a = m.M
	if fK == Iz {
		goto c0
	}
	an6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+76)) = eB
	j7 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < j7 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = j7 + 1
	if j7 == 1073741823 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = j7
	if j7 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	an7 = m.G1
	an8 = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fK
	fL = Fn4001(m, an8, b+52, -2147483647)
	a = m.M
	IA = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < IA {
		goto gE
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = IB
	if IB != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
gE:
	if fL == 0 {
		dL = 704
		dM = d
		dN = n
		dO = p
		goto x
	}
	an9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aoa = m.G9
	aob = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[60])))
	if an9 != aoa {
		goto mo
	}
	aoc = m.Env.PyDict_SetItem(m, d, IC, fL)
	a = m.M
	ID = aoc
mp:
	if 0 <= ID {
		goto mq
	}
	W = 704
	X = fL
	Y = d
	Z = n
	aa = p
	goto h
mo:
	aod = m.Env.PyObject_SetItem(m, d, IC, fL)
	a = m.M
	ID = aod
	goto mp
mq:
	IE = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < IE {
		goto gF
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = IF
	if IF != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
gF:
	mI = 711
	eC = m.Env.PyDict_New(m)
	a = m.M
	if eC == 0 {
		gR = mI
		goto L
	}
	IG = m.G1
	aoe = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[79])))
	aof = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[62])))
	aog = m.Env.PyDict_SetItem(m, eC, aoe, aof)
	a = m.M
	if aog < 0 {
		goto c1
	}
	j8 = m.G1
	IH = 0
	aoh = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[306])))
	aoi = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[52])))
	aoj = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	aok = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[307])))
	fM = Fn4004(m, j8+725888, IH, aoh, aoi, aoj, aok)
	a = m.M
	if fM == IH {
		goto c1
	}
	aol = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+76)) = eC
	j9 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < j9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = j9 + 1
	if j9 == 1073741823 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = j9
	if j9 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aom = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	fN = Fn4001(m, aon, b+52, -2147483647)
	a = m.M
	II = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < II {
		goto gG
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = IJ
	if IJ != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
gG:
	if fN == 0 {
		KA = mI
		goto cY
	}
	aoo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aop = m.G9
	aoq = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[268])))
	if aoo != aop {
		goto mr
	}
	aor = m.Env.PyDict_SetItem(m, d, IK, fN)
	a = m.M
	IL = aor
ms:
	if 0 <= IL {
		goto mt
	}
	W = mI
	X = fN
	Y = d
	Z = n
	aa = p
	goto h
mr:
	aos = m.Env.PyObject_SetItem(m, d, IK, fN)
	a = m.M
	IL = aos
	goto ms
mt:
	IM = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < IM {
		goto gH
	}
	IN = IM + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = IN
	if IN != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
gH:
	IO = 718
	eD = m.Env.PyDict_New(m)
	a = m.M
	if eD == 0 {
		gR = IO
		goto L
	}
	IP = m.G1
	aot = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[79])))
	aou = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[83])))
	aov = m.Env.PyDict_SetItem(m, eD, aot, aou)
	a = m.M
	if aov < 0 {
		goto c2
	}
	ka = m.G1
	IQ = 0
	aow = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[308])))
	aox = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[52])))
	aoy = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	aoz = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[309])))
	dy = Fn4004(m, ka+725904, IQ, aow, aox, aoy, aoz)
	a = m.M
	if dy == IQ {
		goto c2
	}
	aoA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+76)) = eD
	kb = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kb {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = kb + 1
	if kb == 1073741823 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = kb
	if kb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bZ:
	aoB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aoC = m.G9
	aoD = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[136])))
	if aoB != aoC {
		goto mu
	}
	aoE = m.Env.PyDict_SetItem(m, d, IR, dy)
	a = m.M
	IS = aoE
mv:
	IT = 0
	if IT <= IS {
		goto mw
	}
	gO = 718
	gP = dy
	gQ = IT
	goto M
mu:
	aoF = m.Env.PyObject_SetItem(m, d, IR, dy)
	a = m.M
	IS = aoF
	goto mv
mw:
	IU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < IU {
		goto gI
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = IV
	if IV != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
gI:
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz == 0 {
		gS = 721
		gT = 0
		goto K
	}
	IW = m.G1
	aoG = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[271])))
	aoH = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[272])))
	aoI = m.Env.PyDict_SetItem(m, dz, aoG, aoH)
	a = m.M
	if aoI < 0 {
		goto aG
	}
	IX = m.G1
	aoJ = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[79])))
	aoK = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[83])))
	aoL = m.Env.PyDict_SetItem(m, dz, aoJ, aoK)
	a = m.M
	if aoL < 0 {
		goto aG
	}
	kc = m.G1
	IY = 0
	aoM = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[310])))
	aoN = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[52])))
	aoO = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	aoP = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[311])))
	dA = Fn4004(m, kc+725920, IY, aoM, aoN, aoO, aoP)
	a = m.M
	if dA == IY {
		goto aG
	}
	aoQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+76)) = dz
	kd = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < kd {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = kd + 1
	if kd == 1073741823 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = kd
	if kd != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
b0:
	aoR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aoS = m.G9
	aoT = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(aoT)+uint32(_consts[275])))
	if aoR != aoS {
		goto mx
	}
	aoU = m.Env.PyDict_SetItem(m, d, IZ, dA)
	a = m.M
	I0 = aoU
my:
	I1 = 0
	if I1 <= I0 {
		goto mz
	}
	B = 721
	C = dA
	D = I1
	E = d
	F = n
	G = p
	H = 0
	goto c
mx:
	aoV = m.Env.PyObject_SetItem(m, d, IZ, dA)
	a = m.M
	I0 = aoV
	goto my
mz:
	I2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < I2 {
		goto gJ
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = I3
	if I3 != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
gJ:
	I4 = 724
	eE = m.Env.PyDict_New(m)
	a = m.M
	if eE == 0 {
		gR = I4
		goto L
	}
	I5 = m.G1
	aoW = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[79])))
	aoX = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[83])))
	aoY = m.Env.PyDict_SetItem(m, eE, aoW, aoX)
	a = m.M
	if aoY < 0 {
		goto c3
	}
	ke = m.G1
	aoZ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[312])))
	ao0 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[52])))
	ao1 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[313])))
	dB = Fn4004(m, ke+725936, 8, aoZ, ao0, ao1, ao2)
	a = m.M
	if dB == 0 {
		goto c3
	}
	ao3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = eE
	kf = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kf {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kf + 1
	if kf == 1073741823 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kf
	if kf != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
b1:
	ao4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao5 = m.G9
	ao6 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[133])))
	if ao4 != ao5 {
		goto mA
	}
	ao7 = m.Env.PyDict_SetItem(m, d, I6, dB)
	a = m.M
	I7 = ao7
mB:
	I8 = 0
	if I8 <= I7 {
		goto mC
	}
	gO = 724
	gP = dB
	gQ = I8
	goto M
mA:
	ao8 = m.Env.PyObject_SetItem(m, d, I6, dB)
	a = m.M
	I7 = ao8
	goto mB
mC:
	I9 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < I9 {
		goto gK
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Ja
	if Ja != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
gK:
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC == 0 {
		gS = 727
		gT = 0
		goto K
	}
	Jb = m.G1
	ao9 = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[271])))
	apa = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[272])))
	apb = m.Env.PyDict_SetItem(m, dC, ao9, apa)
	a = m.M
	if apb < 0 {
		goto aH
	}
	Jc = m.G1
	apc = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[79])))
	apd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[83])))
	ape = m.Env.PyDict_SetItem(m, dC, apc, apd)
	a = m.M
	if ape < 0 {
		goto aH
	}
	kg = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[314])))
	apg = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[52])))
	aph = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[1])))
	api = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[315])))
	dD = Fn4004(m, kg+725952, 8, apf, apg, aph, api)
	a = m.M
	if dD == 0 {
		goto aH
	}
	apj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+76)) = dC
	kh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < kh {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = kh + 1
	if kh == 1073741823 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = kh
	if kh != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
b2:
	apk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	apl = m.G9
	apm = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(apm)+uint32(_consts[280])))
	if apk != apl {
		goto mD
	}
	apn = m.Env.PyDict_SetItem(m, d, Jd, dD)
	a = m.M
	Je = apn
mE:
	Jf = 0
	if Jf <= Je {
		goto mF
	}
	B = 727
	C = dD
	D = Jf
	E = d
	F = n
	G = p
	H = 0
	goto c
mD:
	apo = m.Env.PyObject_SetItem(m, d, Jd, dD)
	a = m.M
	Je = apo
	goto mE
mF:
	Jg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Jg {
		goto gL
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Jh
	if Jh != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
gL:
	Ji = 730
	eF = m.Env.PyDict_New(m)
	a = m.M
	if eF == 0 {
		gR = Ji
		goto L
	}
	Jj = m.G1
	app = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[79])))
	apq = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[83])))
	apr = m.Env.PyDict_SetItem(m, eF, app, apq)
	a = m.M
	if apr < 0 {
		goto c4
	}
	ki = m.G1
	Jk = 0
	aps = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[316])))
	apt = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[52])))
	apu = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	apv = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[317])))
	dE = Fn4004(m, ki+725968, Jk, aps, apt, apu, apv)
	a = m.M
	if dE == Jk {
		goto c4
	}
	apw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+76)) = eF
	kj = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kj {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = kj + 1
	if kj == 1073741823 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = kj
	if kj != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
b3:
	apx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	apy = m.G9
	apz = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(apz)+uint32(_consts[139])))
	if apx != apy {
		goto mG
	}
	apA = m.Env.PyDict_SetItem(m, d, Jl, dE)
	a = m.M
	Jm = apA
mH:
	Jn = 0
	if Jn <= Jm {
		goto mI
	}
	gO = 730
	gP = dE
	gQ = Jn
	goto M
mG:
	apB = m.Env.PyObject_SetItem(m, d, Jl, dE)
	a = m.M
	Jm = apB
	goto mH
mI:
	Jo = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Jo {
		goto gM
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Jp
	if Jp != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
gM:
	dF = m.Env.PyDict_New(m)
	a = m.M
	if dF == 0 {
		gS = 733
		gT = 0
		goto K
	}
	Jq = m.G1
	apC = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[271])))
	apD = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[272])))
	apE = m.Env.PyDict_SetItem(m, dF, apC, apD)
	a = m.M
	if apE < 0 {
		goto aI
	}
	Jr = m.G1
	apF = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[79])))
	apG = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[83])))
	apH = m.Env.PyDict_SetItem(m, dF, apF, apG)
	a = m.M
	if apH < 0 {
		goto aI
	}
	kk = m.G1
	Js = 0
	apI = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[318])))
	apJ = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[52])))
	apK = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	apL = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[319])))
	dG = Fn4004(m, kk+725984, Js, apI, apJ, apK, apL)
	a = m.M
	if dG == Js {
		goto aI
	}
	apM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+76)) = dF
	kl = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < kl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = kl + 1
	if kl == 1073741823 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = kl
	if kl != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
b4:
	apN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	apO = m.G9
	apP = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[285])))
	if apN != apO {
		goto mJ
	}
	apQ = m.Env.PyDict_SetItem(m, d, Jt, dG)
	a = m.M
	Ju = apQ
mK:
	Jv = 0
	if Jv <= Ju {
		goto mL
	}
	B = 733
	C = dG
	D = Jv
	E = d
	F = n
	G = p
	H = 0
	goto c
mJ:
	apR = m.Env.PyObject_SetItem(m, d, Jt, dG)
	a = m.M
	Ju = apR
	goto mK
mL:
	Jw = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Jw {
		goto gN
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Jx
	if Jx != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
gN:
	Jy = 736
	eG = m.Env.PyDict_New(m)
	a = m.M
	if eG == 0 {
		gR = Jy
		goto L
	}
	Jz = m.G1
	apS = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[79])))
	apT = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[58])))
	apU = m.Env.PyDict_SetItem(m, eG, apS, apT)
	a = m.M
	if apU < 0 {
		goto c5
	}
	km = m.G1
	JA = 0
	apV = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[320])))
	apW = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[52])))
	apX = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[1])))
	apY = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[321])))
	dH = Fn4004(m, km+726000, JA, apV, apW, apX, apY)
	a = m.M
	if dH == JA {
		goto c5
	}
	apZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+76)) = eG
	kn = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kn {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = kn + 1
	if kn == 1073741823 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = kn
	if kn != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
b5:
	ap0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap1 = m.G9
	ap2 = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(ap2)+uint32(_consts[95])))
	if ap0 != ap1 {
		goto mM
	}
	ap3 = m.Env.PyDict_SetItem(m, d, JB, dH)
	a = m.M
	JC = ap3
mN:
	JD = 0
	if JD <= JC {
		goto mO
	}
	gO = 736
	gP = dH
	gQ = JD
	goto M
mM:
	ap4 = m.Env.PyObject_SetItem(m, d, JB, dH)
	a = m.M
	JC = ap4
	goto mN
mO:
	JE = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < JE {
		goto gO
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = JF
	if JF != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
gO:
	ap5 = m.G1
	ap6 = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[288])))
	fO = Fn4003(m, p, ap6, n, d)
	a = m.M
	if fO == 0 {
		gS = 654
		gT = 0
		goto K
	}
	ap7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
	a = m.M
	JG = 0
	JH = m.G1
	ap8 = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[1])))
	ap9 = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[288])))
	aqa = m.Env.PyDict_SetItem(m, ap8, ap9, fO)
	a = m.M
	if !(JG <= aqa) {
		gO = 654
		gP = fO
		gQ = JG
		goto M
	}
	JI = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < JI {
		goto gP
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = JJ
	if JJ != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
gP:
	JK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < JK {
		goto gQ
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = JL
	if JL != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
gQ:
	JM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < JM {
		goto gR
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = JN
	if JN != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
gR:
	JO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < JO {
		goto gS
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = JP
	if JP != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
gS:
	mJ = m.G1
	aqb = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[4])))
	JQ = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[322])))
	aqc = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[52])))
	aqd = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[323])))
	P = Fn4002(m, 0, aqb, JQ, JQ, aqc, aqd)
	a = m.M
	if P == 0 {
		i = 1
		j = 748
		goto a
	}
	aqe = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aqf = m.G9
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[324])))
	JT = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[78])))
	if aqe != aqf {
		goto mP
	}
	aqg = m.Env.PyDict_SetItem(m, P, JT, JS)
	a = m.M
	JU = aqg
mQ:
	if 0 <= JU {
		goto mR
	}
	gM = 762
	gN = P
	goto N
mP:
	aqh = m.Env.PyObject_SetItem(m, P, JT, JS)
	a = m.M
	JU = aqh
	goto mQ
mR:
	dI = m.Env.PyDict_New(m)
	a = m.M
	if dI == 0 {
		gM = 764
		gN = P
		goto N
	}
	JV = m.G1
	aqi = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[325])))
	aqj = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[326])))
	aqk = m.Env.PyDict_SetItem(m, dI, aqi, aqj)
	a = m.M
	if !(0 <= aqk) {
		dL = 764
		dM = 0
		dN = P
		dO = dI
		goto x
	}
	ko = m.G1
	aql = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[327])))
	aqm = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[52])))
	aqn = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[1])))
	aqo = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[328])))
	bT = Fn4004(m, ko+726016, 0, aql, aqm, aqn, aqo)
	a = m.M
	if bT == 0 {
		dL = 764
		dM = 0
		dN = P
		dO = dI
		goto x
	}
	aqp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	aqq = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(bT)+64)) = o4
	JW = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < JW {
		goto mS
	}
	*(*int32)(unsafe.Add(a, uint32(o4))) = JW + 1
mS:
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = dI
	kp = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < kp {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = kp + 1
	if kp == 1073741823 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = kp
	if kp != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
b6:
	aqr = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aqs = m.G9
	aqt = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[102])))
	if aqr != aqs {
		goto mT
	}
	aqu = m.Env.PyDict_SetItem(m, P, JX, bT)
	a = m.M
	JY = aqu
mU:
	if 0 <= JY {
		goto mV
	}
	ku = 764
	kv = bT
	kw = P
	goto ab
mT:
	aqv = m.Env.PyObject_SetItem(m, P, JX, bT)
	a = m.M
	JY = aqv
	goto mU
mV:
	JZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < JZ {
		goto gT
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = J0
	if J0 != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
gT:
	J1 = 768
	eH = m.Env.PyDict_New(m)
	a = m.M
	if eH == 0 {
		gM = J1
		gN = P
		goto N
	}
	J2 = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[79])))
	aqx = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[83])))
	aqy = m.Env.PyDict_SetItem(m, eH, aqw, aqx)
	a = m.M
	if aqy < 0 {
		goto c6
	}
	kq = m.G1
	J3 = 0
	aqz = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[330])))
	aqA = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[52])))
	aqB = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	aqC = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[331])))
	dJ = Fn4004(m, kq+726032, J3, aqz, aqA, aqB, aqC)
	a = m.M
	if dJ == J3 {
		goto c6
	}
	aqD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+76)) = eH
	kr = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kr {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kr + 1
	if kr == 1073741823 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kr
	if kr != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
b7:
	aqE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aqF = m.G9
	aqG = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[332])))
	if aqE != aqF {
		goto mW
	}
	aqH = m.Env.PyDict_SetItem(m, P, J4, dJ)
	a = m.M
	J5 = aqH
mX:
	J6 = 0
	if J6 <= J5 {
		goto mY
	}
	Ku = 768
	Kv = J6
	Kw = 0
	Kx = P
	Ky = dJ
	goto cZ
mW:
	aqI = m.Env.PyObject_SetItem(m, P, J4, dJ)
	a = m.M
	J5 = aqI
	goto mX
mY:
	J7 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < J7 {
		goto gU
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = J8
	if J8 != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
gU:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		gM = 774
		gN = P
		goto N
	}
	J9 = m.G1
	aqJ = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[122])))
	aqK = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[123])))
	aqL = m.Env.PyDict_SetItem(m, aW, aqJ, aqK)
	a = m.M
	if aqL < 0 {
		goto al
	}
	Ka = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[124])))
	aqN = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[125])))
	aqO = m.Env.PyDict_SetItem(m, aW, aqM, aqN)
	a = m.M
	if aqO < 0 {
		goto al
	}
	Kb = m.G1
	aqP = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[126])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[127])))
	aqR = m.Env.PyDict_SetItem(m, aW, aqP, aqQ)
	a = m.M
	if aqR < 0 {
		goto al
	}
	Kc = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[79])))
	aqT = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[83])))
	aqU = m.Env.PyDict_SetItem(m, aW, aqS, aqT)
	a = m.M
	if aqU < 0 {
		goto al
	}
	ks = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[333])))
	aqW = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[52])))
	aqX = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[1])))
	aqY = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[334])))
	dK = Fn4004(m, ks+726048, 0, aqV, aqW, aqX, aqY)
	a = m.M
	if dK == 0 {
		dL = 774
		dM = 0
		dN = P
		dO = aW
		goto x
	}
	aqZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = aW
	kt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kt {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = kt + 1
	if kt == 1073741823 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = kt
	if kt != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b8:
	aq0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aq1 = m.G9
	aq2 = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(aq2)+uint32(_consts[335])))
	if aq0 != aq1 {
		goto mZ
	}
	aq3 = m.Env.PyDict_SetItem(m, P, Kd, dK)
	a = m.M
	Ke = aq3
m0:
	if 0 <= Ke {
		goto m1
	}
	ku = 774
	kv = dK
	kw = P
	goto ab
mZ:
	aq4 = m.Env.PyObject_SetItem(m, P, Kd, dK)
	a = m.M
	Ke = aq4
	goto m0
m1:
	Kf = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Kf {
		goto gV
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Kg
	if Kg != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gV:
	Kh = m.G1
	aq5 = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[4])))
	aq6 = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[322])))
	Ki = 748
	aq7 = m.G8
	fP = Fn4003(m, aq7, aq6, aq5, P)
	a = m.M
	if fP == 0 {
		gM = Ki
		gN = P
		goto N
	}
	aq8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	Kj = m.G1
	aq9 = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[1])))
	ara = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[322])))
	arb = m.Env.PyDict_SetItem(m, aq9, ara, fP)
	a = m.M
	if !(0 <= arb) {
		ku = Ki
		kv = fP
		kw = P
		goto ab
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < Kk {
		goto gW
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = Kl
	if Kl != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
gW:
	Km = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Km {
		goto gX
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Kn
	if Kn != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
gX:
	gL = m.Env.PyDict_New(m)
	a = m.M
	if gL == 0 {
		goto e
	}
	Ko = m.G1
	arc = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[1])))
	ard = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[336])))
	are = m.Env.PyDict_SetItem(m, arc, ard, gL)
	a = m.M
	if !(0 <= are) {
		gM = 1
		gN = gL
		goto N
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < Kp {
		goto y
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = Kq
	if Kq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	goto y
g2:
	arm = m.Env.PyErr_Occurred(m)
	a = m.M
	if arm != 0 {
		goto y
	}
	arn = m.G1
	aro = m.G3
	arp = *(*int32)(unsafe.Add(a, uint32(aro)))
	m.Env.PyErr_SetString(m, arp, arn+51278)
	a = m.M
	goto y
g4:
	Mo = 0
	goto g5
}
func Fn6753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, gA, b, c, gB, gC, b9, gD, gE, gF, gG, ca, bi, gH, cb, gI int32
	var gJ, as, at, i, cc, gK, gL, gM, cd, gN, gO, gP, X, ce, gQ, gR int32
	var gS, gT, bj, Y, bk, gU, bl, C, gV, cf, bm, cg, bn, ch, gW, ci int32
	var L, gX, gY, cj, ck, gZ, g0, g1, g2, g3, bo, g4, cl, cm, cn, h int32
	var au, g5, g6, g7, g8, g9, ha, bp, hb, bq, N, br, hc, co, hd, he int32
	var cp, hf, hg, hh, hi, bs, cq, cr, cs, ct, cu, bt, cv, hj, bu, hk int32
	var Z, cw, cx, hl, hm, hn, cy, u, ho, hp, av, bv, cz, cA, cB, cC int32
	var aa, cD, cE, cF, hq, hr, aw, cG, cH, cI, cJ, cK, cL, v, hs, ht int32
	var hu, hv, cM, cN, cO, cP, cQ, cR, cS, hw, bw, hx, ab, cT, cU, hy int32
	var hz, hA, bx, A, hB, hC, O, ac, cV, cW, by, bz, cX, cY, ax, B int32
	var D, ay, cZ, w, c0, c1, c2, c3, c4, hD, c5, c6, E, hE, c7, c8 int32
	var bA, bB, c9, hF, da, hG, hH, ad, hI, db, dc, F, dd, de, df, az int32
	var hJ, G, dg, hK, aA, bC, dh, di, dj, dk, ae, P, dl, dm, dn, bD int32
	var do, dp, dq, dr, ds, dt, du, aB, dv, hL, hM, hN, dw, aC, dx, dy int32
	var hO, dz, hP, hQ, hR, hS, hT, hU, hV, hW, bE, Q, dA, dB, dC, dD int32
	var aD, dE, dF, dG, aE, dH, dI, dJ, H, hX, dK, hY, dL, hZ, h0, h1 int32
	var dM, h2, h3, h4, h5, I, dN, dO, dP, dQ, dR, h6, h7, dS, dT, dU int32
	var bF, af, dV, bG, bH, bI, ag, aF, p, dW, dX, dY, dZ, h8, h9, ia int32
	var ib, ic, bJ, d0, d1, d2, id, bK, ie, ig, ih, ii, ij, ik, J, d3 int32
	var d4, il, im, q, d5, d6, d7, d8, in, io, ip, iq, d9, ea, eb, ec int32
	var ed, K, ee, ef, eg, ir, is, it, iu, iv, ah, eh, ei, ej, ek, el int32
	var aG, em, en, aH, eo, ep, aI, eq, er, aJ, j, k, aK, es, et, l int32
	var r, eu, aL, ev, ew, ex, ey, ez, aM, eA, eB, aN, aO, bL, eC, aP int32
	var eD, eE, iw, bM, ix, ai, eF, eG, iy, iz, iA, eH, x, iB, iC, bN int32
	var bO, eI, eJ, eK, eL, R, aj, eM, eN, eO, d, eP, eQ, eR, eS, e int32
	var iD, iE, iF, iG, eT, iH, eU, bP, eV, bQ, bR, eW, eX, bS, eY, iI int32
	var ak, eZ, bT, bU, e0, iJ, e1, bV, S, iK, iL, iM, aQ, bW, e2, bX int32
	var e3, iN, e4, bY, e5, iO, e6, al, bZ, iP, aR, e7, e8, T, aS, iQ int32
	var iR, aT, e9, fa, fb, fc, fd, fe, aU, ff, U, fg, fh, iS, iT, aV int32
	var fi, fj, fk, fl, V, fm, fn, iU, iV, aW, fo, fp, fq, fr, iW, iX int32
	var iY, iZ, i0, fs, am, ft, aX, fu, fv, i1, i2, s, fw, i3, i4, i5 int32
	var i6, fx, fy, fz, fA, aY, fB, i7, fC, i8, i9, aZ, fD, fE, ja, a0 int32
	var b0, a1, fF, b1, fG, fH, b2, fI, jb, fJ, b3, fK, jc, an, fL, jd int32
	var je, jf, a2, a3, a4, ao, b4, fM, fN, jg, jh, ji, jj, jk, jl, fO int32
	var fP, jm, fQ, fR, jn, jo, jp, jq, jr, fS, js, a5, jt, fT, fU, fV int32
	var fW, ju, t, g, fX, a6, jv, a7, a8, fY, fZ, f0, f1, f2, f3, y int32
	var a9, ba, f4, f5, bb, f6, f7, bc, f8, f9, ga, z, b5, jw, gb, gc int32
	var b6, gd, ap, ge, b7, gf, aq, ar, gg, jx, gh, jy, bd, jz, gi, gj int32
	var gk, be, gl, gm, gn, gp, gq, gr, W, bf, bg, jA, jB, bh, gs, gt int32
	var gu, gv, gw, gx, n, o, jC, gy, jD, gz int32
	var b8 int64
	_, _, _ = it, iR, jB
	f = 0
	gA = m.G0
	b = gA - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gB {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
		gz = f
	}
a5:
	m.G0 = b + 80
	return gz
ae:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gz = jD
	goto a5
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6566(m, l0)
	a = m.M
	goto ae
a:
	jC = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if jC == 0 {
		goto j
	}
	gy = m.G1
	Fn6730(m)
	a = m.M
	Fn6553(m, gy+93360, o, gy+2799)
	a = m.M
	goto j
b:
	fX = *(*int32)(unsafe.Add(a, uint32(t)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(fX)))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(fX))) = jv
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a6 == 0 {
		goto p
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fY {
		goto p
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fZ
	if fZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	if a8 == 0 {
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f0 {
		goto q
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f1
	if f1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	if a7 == 0 {
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f2 {
		goto r
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f3
	if f3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
r:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ba == a9 {
		goto s
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f4 {
		goto s
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f5
	if f5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bb == 0 {
		goto t
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f6 {
		goto t
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f7
	if f7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc == 0 {
		goto u
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f8 {
		goto u
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f9
	if f9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
u:
	ga = *(*int32)(unsafe.Add(a, uint32(y)+92))
	z = *(*int32)(unsafe.Add(a, uint32(ga)))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(ga))) = b5
	if z == b5 {
		goto a6
	}
	jw = m.G5
	if z != jw {
		goto a7
	}
a6:
	if z == 0 {
		goto v
	}
	gb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gb {
		goto v
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gc
	if gc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	gf = 0
	aq = gf
	ar = gf
	gg = b5
a8:
	Fn6713(m, y, b+60, b+64, b+68)
	a = m.M
	jx = m.G5
	gh = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < gh {
		goto a9
	}
	jy = m.G5
	*(*int32)(unsafe.Add(a, uint32(jy))) = gh + 1
a9:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jz
	if bd == 0 {
		goto w
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gi {
		goto w
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gj
	if gj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
w:
	gk = *(*int32)(unsafe.Add(a, uint32(y)+92))
	be = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gg
	if be == 0 {
		goto x
	}
	gl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gl {
		goto x
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gm
	if gm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if ar == 0 {
		goto y
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gn {
		goto y
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gp
	if gp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if aq == 0 {
		goto z
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gq {
		goto z
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gr
	if gr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bg == 0 {
		goto af
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if jA == W {
		goto af
	}
	jB = m.Env.PyException_SetTraceback(m, bg, W)
	a = m.M
af:
	bh = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = bg
	if bh == 0 {
		goto A
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gs {
		goto A
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gt
	if gt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
A:
	if bf == 0 {
		goto B
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gu {
		goto B
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gv
	if gv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	if W == 0 {
		n = y
		o = g
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gw {
		n = y
		o = g
		goto a
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gx
	if gx != 0 {
		n = y
		o = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	n = y
	o = g
	goto a
e:
	jr = m.G5
	fS = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < fS {
		goto ba
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = fS + 1
ba:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jt = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = jt
	if a5 == 0 {
		goto C
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fT {
		goto C
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fU
	if fU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < fW {
		goto j
	}
	ju = m.G5
	*(*int32)(unsafe.Add(a, uint32(ju))) = fW + 1
	goto j
c:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eu
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL == eu {
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ev {
		goto D
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ew
	if ew != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
D:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	if l == ex {
		goto E
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ey {
		goto E
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
	if ez != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == 0 {
		goto F
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eA {
		goto F
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eB
	if eB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	if aN == aO {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	eC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eC + 1
bb:
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	if aP == 0 {
		goto G
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eD + 1
G:
	eE = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[337])))
	bM = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[338])))
	ix = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, iw, bM, ix)
	a = m.M
	if ai == 0 {
		goto bc
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		x = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eF + 1
	x = ai
ag:
	iB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iC = m.G43
	if iB == iC {
		goto bd
	}
	R = 0
	aj = x
	eM = b + 20
	eN = -2147483648
be:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	d = Fn6546(m, aj, eM, eN)
	a = m.M
	if R == eO {
		goto H
	}
	eP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eP {
		goto H
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eQ
	if eQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	eR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eR {
		goto ah
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eS
	if eS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	if d != 0 {
		goto bf
	}
	t = l1
	g = 275
	goto b
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK == 0 {
		l = j
		r = k
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < es {
		l = j
		r = k
		goto c
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = et
	if et != 0 {
		l = j
		r = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	l = j
	r = k
	goto c
k:
	j = aJ
	k = 268
	goto d
ai:
	j = 0
	k = 269
	goto d
aj:
	l = 0
	r = 270
	goto c
l:
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	d3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d3 + 1
bg:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d4
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	q = m.Env.PyObject_VectorcallMethod(m, im, b+16, int32(-2147483647), d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	d5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d5 {
		goto ak
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d6
	if d6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d7
	d8 = 286
	if q == d7 {
		t = l1
		g = d8
		goto b
	}
	in = m.G31
	if q == in {
		goto al
	}
	io = m.G30
	if q == io {
		goto al
	}
	ip = m.G5
	if q != ip {
		goto bh
	}
al:
	iq = m.G31
	ea = base.B2i32(q == iq)
bi:
	eb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	if ea == ed {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	ee = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ee {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ee + 1
bj:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ef != 0 {
		goto bk
	}
	eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eg + 57032
	ir = m.G27
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, eg+11197, b)
	a = m.M
bl:
	t = l1
	g = 287
	goto b
I:
	af = 0
	Fn6522(m, af)
	a = m.M
	Fn6522(m, af)
	a = m.M
	Fn6522(m, af)
	a = m.M
	dV = m.G1
	Fn6553(m, dV+93327, bF, dV+2799)
	a = m.M
	Fn6713(m, l1, b+48, b+56, b+72)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	ag = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if ag == af {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = Fn6590(m, aF, ag, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		goto an
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX
	if dX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dY {
		goto ao
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dZ
	if dZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	if p == 0 {
		goto J
	}
	h8 = m.G31
	if p == h8 {
		goto ap
	}
	h9 = m.G30
	if p == h9 {
		goto ap
	}
	ia = m.G5
	if p != ia {
		goto bm
	}
ap:
	ib = m.G31
	bJ = base.B2i32(p == ib)
bn:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d0 {
		goto aq
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d1
	if d1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	if bJ < d2 {
		goto J
	}
	if bJ != 0 {
		goto bo
	}
	id = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6583(m, id, bG, bH, bI)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
J:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6712(m, l1, ie, ig, ih)
	a = m.M
	j = af
	k = 270
	goto d
n:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	j = dU
	k = 270
	goto d
K:
	dS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dS {
		goto n
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dT
	if dT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto n
bp:
	h6 = m.G4
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	m.Env.PyErr_SetObject(m, h7, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bE
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dA
	if Q == dA {
		goto M
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dB {
		goto M
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dC
	if dC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD == dD {
		goto N
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
N:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dG
	aE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aE == dG {
		goto O
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dH {
		goto O
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI
	if dI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dJ
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == dJ {
		goto l
	}
	hX = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[340])))
	hY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hY)+64))
	if dL != 0 {
		goto bq
	}
	hZ = m.Env.PyObject_Call(m, H, dK, int32(0))
	a = m.M
	I = hZ
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	dN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP
	if I != 0 {
		goto br
	}
	j = dP
	k = 270
	goto d
P:
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g5 = m.G5
	if au != g5 {
		goto bs
	}
	g6 = m.G1
	g7 = m.G10
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+77715)
	a = m.M
	aJ = h
	goto k
Q:
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		n = l1
		o = at
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		n = l1
		o = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = l1
	o = at
	goto a
a4:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = b8
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = b8
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g4
	if l2 != 0 {
		goto bt
	}
	bF = 272
	goto I
a3:
	gC = m.G5
	if l2 == gC {
		goto bu
	}
	b9 = 242
	if l2 == 0 {
		n = l1
		o = b9
		goto a
	}
	gD = m.G1
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	m.Env.PyErr_SetString(m, gF, gD+79133)
	a = m.M
	n = l1
	o = b9
	goto a
bu:
	gG = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[341])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gH = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if cb == 0 {
		goto bv
	}
	gI = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, bi, ca)
	a = m.M
	as = gI
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	if as != 0 {
		goto bx
	}
	n = l1
	o = 249
	goto a
bv:
	gJ = m.Env.PyObject_GetAttr(m, bi, ca)
	a = m.M
	as = gJ
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	at = 251
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		n = l1
		o = at
		goto a
	}
	cc = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[342])))
	gL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[343])))
	gM = m.Env.PyDict_SetItem(m, i, gK, gL)
	a = m.M
	if gM < 0 {
		goto Q
	}
	cd = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[344])))
	gO = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[345])))
	gP = m.Env.PyDict_SetItem(m, i, gN, gO)
	a = m.M
	if gP < 0 {
		goto Q
	}
	X = m.G1
	ce = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[346])))
	gR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[347])))
	gS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[337])))
	gT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[348])))
	bj = Fn6547(m, X+779416, ce, gQ, c, gR, gS, gT)
	a = m.M
	if bj == ce {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = i
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	if Y == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	bk = b + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bl = gU
by:
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	if C == 0 {
		goto bz
	}
	gV = m.G5
	if C != gV {
		goto bA
	}
bz:
	cf = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if cf != 0 {
		bl = cf
		goto by
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	ci = bm
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gY = m.G21
	if gX != gY {
		goto bC
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		h = L
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cj + 1
	h = L
	goto P
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	cg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cg {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cg + 1
bD:
	bn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	ch = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ch {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ch + 1
bE:
	gW = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	ci = gW
	goto bB
bC:
	ck = m.Env.PySequence_Tuple(m, L)
	a = m.M
	if ck != 0 {
		h = ck
		goto P
	}
	aJ = 0
	goto k
bt:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cl {
		bE = l2
		Q = bo
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cl + 1
	bE = l2
	Q = bo
	goto L
bs:
	g9 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ha = m.G9
	if g9 != ha {
		goto bF
	}
	bp = m.Env.PyDict_Copy(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	if bp != 0 {
		N = bp
		goto at
	}
	l = h
	r = 268
	goto c
at:
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hc = *(*int32)(unsafe.Add(a, uint32(br)+4))
	co = *(*int32)(unsafe.Add(a, uint32(hc)+64))
	if co == 0 {
		goto bG
	}
	hd = m.G1
	he = m.Env.Py_EnterRecursiveCall(m, hd+19531)
	a = m.M
	if he != 0 {
		goto au
	}
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, br, h, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cp != 0 {
		cq = cp
		goto av
	}
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf != 0 {
		goto au
	}
	hg = m.G1
	hh = m.G12
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetString(m, hi, hg+56327)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aJ = h
	goto k
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	hb = m.G9
	bq = Fn6546(m, hb, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	if bq != 0 {
		N = bq
		goto at
	}
	l = h
	r = 268
	goto c
av:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto aw
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	if cs != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aw:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto ax
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cq
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	cv = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[337])))
	bu = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[349])))
	hk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bu, hk)
	a = m.M
	if Z == bt {
		goto bH
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		u = Z
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
	u = Z
ay:
	ho = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hp = m.G43
	if ho == hp {
		goto bI
	}
	aa = u
	cD = 0
	cE = -2147483647
	cF = bk
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cD
	hq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hq
	hr = Fn6546(m, aa, cF, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto S
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cG {
		goto S
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cH
	if cH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cJ {
		goto az
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cK
	if cK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	cL = 269
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		j = cI
		k = cL
		goto d
	}
	hs = m.G31
	if v == hs {
		goto aA
	}
	ht = m.G30
	if v == ht {
		goto aA
	}
	hu = m.G5
	if v != hu {
		goto bK
	}
aA:
	hv = m.G31
	cO = base.B2i32(v == hv)
bL:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto aB
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cR
	if cO == cR {
		goto bM
	}
	cS = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[337])))
	bw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[350])))
	hx = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hw, bw, hx)
	a = m.M
	if ab == 0 {
		goto bN
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cT {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cT + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	A = ab
bP:
	hB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hC = m.G43
	if hB == hC {
		goto bQ
	}
	ax = -2147483648
	B = 0
	D = A
	ay = bk
T:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	w = Fn6546(m, D, ay, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	if B == cZ {
		goto U
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c0 {
		goto U
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	if c1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c2 {
		goto aC
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c3
	if c3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	if w != 0 {
		goto bR
	}
	l = c4
	r = 270
	goto c
bG:
	bs = m.Env.PyObject_Call(m, br, h, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	if bs == 0 {
		aJ = h
		goto k
	}
	cq = bs
	goto av
bH:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bS
	}
	hl = m.G11
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, cx, hm)
	a = m.M
	if hn == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	cy = Fn6556(m, bu)
	a = m.M
	if cy == 0 {
		goto ai
	}
	u = cy
	goto ay
bI:
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cz {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cz + 1
bT:
	cA = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cA + 1
bU:
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto aD
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	aa = bv
	cD = av
	cE = 2
	cF = b + 16
	goto bJ
bK:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cN < cM {
		j = cM
		k = cL
		goto d
	}
	cO = cN
	goto bL
aE:
	hI = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[351])))
	F = m.Env.X_PyType_Lookup(m, db, dc)
	a = m.M
	if F == 0 {
		goto bp
	}
	dd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+136))
	if de != 0 {
		goto bV
	}
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < df {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = df + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	G = F
	dg = dd
bX:
	hK = m.G43
	if dg == hK {
		goto bY
	}
	ae = G
	P = 0
	dl = -2147483648
	dm = bk
bZ:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	bD = Fn6546(m, ae, dm, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	if P == dn {
		goto V
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < do {
		goto V
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dp
	if dp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dq {
		goto aF
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dr
	if dr != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ds
	if bD == ds {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dt {
		goto aG
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = du
	if du != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aG:
	Fn6718(m, l1, b+44, b+40, b+36)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dv {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	hL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hL
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[352])))
	dw = 0
	aC = m.Env.PyObject_VectorcallMethod(m, hN, b+16, int32(-2147483646), dw)
	a = m.M
	Fn6522(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dw
	if aC != 0 {
		goto b1
	}
	bF = 271
	goto I
b2:
	hG = m.G4
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.Env.PyErr_SetObject(m, hH, c6)
	a = m.M
	goto n
bM:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c9 {
		da = bB
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = c9 + 1
	hF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	da = hF
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = da
	goto l
bN:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto b4
	}
	hy = m.G11
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_GivenExceptionMatches(m, cU, hz)
	a = m.M
	if hA == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	bx = Fn6556(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	if bx == 0 {
		goto aj
	}
	A = bx
	goto bP
bQ:
	O = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV + 1
b5:
	cW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cW {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cW + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	by = 1
	bz = b + 16
	cX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cX {
		ax = by
		B = ac
		D = O
		ay = bz
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cY
	if cY != 0 {
		ax = by
		B = ac
		D = O
		ay = bz
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ax = by
	B = ac
	D = O
	ay = bz
	goto T
bR:
	hD = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[353])))
	E = m.Env.X_PyType_Lookup(m, c5, c6)
	a = m.M
	if E == 0 {
		goto b2
	}
	hE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hE)+136))
	if c7 != 0 {
		goto b7
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c8 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c8 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	ad = E
	goto aE
b7:
	bA = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, E, w, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	if bA != 0 {
		ad = bA
		goto aE
	}
	j = 0
	k = 270
	goto d
bV:
	az = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, F, w, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	if az == 0 {
		goto K
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	G = az
	dg = hJ
	goto bX
bY:
	aA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dh {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dh + 1
b9:
	di = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < di {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = di + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	dj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	ae = aA
	P = bC
	dl = 1
	dm = b + 16
	goto bZ
b1:
	dx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dx {
		goto aI
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dy
	if dy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aI:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dz = Fn6729(m, l0, hO, b+76)
	a = m.M
	if dz == 1 {
		goto cb
	}
	if dz != 0 {
		bF = 272
		goto I
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = hV
	Q = hW
	goto L
cb:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hQ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ad
	hR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = hU
	Fn6576(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto ae
bq:
	h0 = m.G1
	h1 = m.Env.Py_EnterRecursiveCall(m, h0+19531)
	a = m.M
	if h1 != 0 {
		goto aJ
	}
	dM = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, H, dK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dM != 0 {
		I = dM
		goto ar
	}
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 != 0 {
		goto aJ
	}
	h3 = m.G1
	h4 = m.G12
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	m.Env.PyErr_SetString(m, h5, h3+56327)
	a = m.M
aJ:
	I = 0
	goto ar
br:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aK
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto l
bo:
	Fn6522(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Fn6522(m, bH)
	a = m.M
	Fn6522(m, bI)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6712(m, l1, ii, ij, ik)
	a = m.M
	goto l
bm:
	ic = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bJ = ic
	goto bn
bh:
	d9 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if d9 < 0 {
		t = l1
		g = d8
		goto b
	}
	ea = d9
	goto bi
m:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG == 0 {
		goto W
	}
	em = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < em {
		goto W
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = en
	if en != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
W:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aH == 0 {
		goto X
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eo {
		goto X
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ep
	if ep != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
X:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI == 0 {
		goto e
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eq {
		goto e
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = er
	if er != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto e
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	ah = m.Env.PyObject_VectorcallMethod(m, iv, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto aL
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aL:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ej
	if ah == ej {
		goto bl
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ek {
		goto m
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = el
	if el != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto m
bc:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto aM
	}
	iy = m.G11
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eG, iz)
	a = m.M
	if iA != 0 {
		goto cc
	}
	t = l1
	g = 275
	goto b
aM:
	eH = Fn6556(m, bM)
	a = m.M
	if eH != 0 {
		x = eH
		goto ag
	}
	t = l1
	g = 275
	goto b
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
bd:
	bN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eI {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eI + 1
cd:
	eJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eJ {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eJ + 1
ce:
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eK {
		goto aN
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	if eL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	R = bO
	aj = bN
	eM = b + 16
	eN = 1
	goto be
bf:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == d {
		aR = 1
		goto Y
	}
	iD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+84))
	if -1 < iE {
		goto Z
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if iF&64 == 0 {
		goto Z
	}
	iG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iG)+84))
	if -1 < eT {
		goto aO
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if iH&64 == 0 {
		goto aO
	}
	eU = 1
	if e == d {
		ak = eU
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bP == 0 {
		goto cf
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if 1 <= eV {
		goto cg
	}
	eZ = 0
ch:
	aR = eZ
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e7 {
		goto aP
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e8
	if e8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto aQ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if iQ == T {
		goto aQ
	}
	iR = m.Env.PyException_SetTraceback(m, aS, T)
	a = m.M
aQ:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aS
	if aT == 0 {
		goto aa
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aa:
	if e == 0 {
		goto ab
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		goto ab
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fc
	if fc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	if T == 0 {
		goto ac
	}
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		goto ac
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fe
	if fe != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	if aR == aU {
		goto ci
	}
	ff = m.G1
	Fn6553(m, ff+93327, r, ff+2799)
	a = m.M
	Fn6713(m, l1, b+48, b+56, b+72)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fg {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fg + 1
cj:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fh
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	aV = m.Env.PyObject_VectorcallMethod(m, iT, b+16, int32(-2147483647), fh)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		goto aR
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	if fj != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	if aV != 0 {
		goto ck
	}
	t = l1
	g = 276
	goto b
Z:
	iP = m.Env.PyErr_GivenExceptionMatches(m, e, d)
	a = m.M
	aR = iP
	goto Y
aO:
	if eT&67108864 == 0 {
		goto Z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= bT {
		goto cl
	}
	bZ = 0
aS:
	aR = bZ
	goto Y
f:
	eZ = ak
	goto ch
cf:
	bS = e
cm:
	if bS == 0 {
		goto cn
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bS)+128))
	if eY != d {
		bS = eY
		goto cm
	}
	ak = eU
	goto f
cg:
	bQ = bP + 16
	bR = eV + -1
co:
	eW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eX = base.B2i32(eW == d)
	if eW == d {
		ak = eX
		goto f
	}
	if bR != 0 {
		bQ = bQ + 4
		bR = bR + -1
		goto co
	}
	ak = eX
	goto f
cn:
	iI = m.G14
	ak = base.B2i32(d == iI)
	goto f
cl:
	bU = d + 16
	e0 = bT
cp:
	iJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if e == iJ {
		goto cq
	}
	e1 = e0 + -1
	if e1 != 0 {
		bU = bU + 4
		e0 = e1
		goto cp
	}
	bV = 0
cr:
	S = *(*int32)(unsafe.Add(a, uint32(d+16+bV<<2)))
	iK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+84))
	if -1 < iL {
		goto g
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if iM&64 == 0 {
		goto g
	}
	aQ = 1
	if e == S {
		al = aQ
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bW == 0 {
		goto cs
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if e2 < 1 {
		goto g
	}
	bX = bW + 16
	e3 = e2
ct:
	iN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if iN == S {
		al = aQ
		goto h
	}
	e4 = e3 + -1
	if e4 == 0 {
		goto g
	}
	bX = bX + 4
	e3 = e4
	goto ct
cq:
	bZ = 1
	goto aS
h:
	bZ = al
	goto aS
cu:
	al = 0
	goto h
g:
	e6 = bV + 1
	if e6 != bT {
		bV = e6
		goto cr
	}
	goto cu
cs:
	bY = e
cv:
	if bY == 0 {
		goto cw
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)+128))
	if e5 != S {
		bY = e5
		goto cv
	}
	al = aQ
	goto h
cw:
	iO = m.G14
	if S == iO {
		al = aQ
		goto h
	}
	goto g
aT:
	Fn6522(m, fQ)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(fR)))
	Fn6522(m, jn)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6712(m, l1, jo, jp, jq)
	a = m.M
	goto e
ci:
	iY = m.G70
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = Fn6711(m, l1, iZ)
	a = m.M
	if i0 == 0 {
		t = l1
		g = r
		goto b
	}
	fs = m.G1
	Fn6553(m, fs+93327, r, fs+2799)
	a = m.M
	Fn6713(m, l1, b+72, b+56, b+48)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ft = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ft {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ft + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	aX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fu {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu + 1
cy:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[339])))
	s = m.Env.PyObject_VectorcallMethod(m, i2, b+16, int32(-2147483647), fv)
	a = m.M
	Fn6522(m, aX)
	a = m.M
	fw = 279
	if s != 0 {
		goto cz
	}
	a3 = 0
	a4 = fw
ad:
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	Fn6522(m, a3)
	a = m.M
	Fn6732(m, ao, b+44, b+32, b+28)
	a = m.M
	Fn6713(m, ao, b+52, b+36, b+40)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fM {
		goto aU
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fN
	if fN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6712(m, ao, jg, jh, ji)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6583(m, ao, jj, jk, jl)
	a = m.M
	t = ao
	g = a4
	goto b
ck:
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fk {
		goto aV
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fl
	if fl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aV:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fm {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fm + 1
cA:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fn
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	aW = m.Env.PyObject_VectorcallMethod(m, iV, b+16, int32(-2147483647), fn)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fo {
		goto aW
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fp
	if fp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aW:
	if aW == 0 {
		t = l1
		g = 277
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fq {
		goto aX
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fr
	if fr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6522(m, iW)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fQ = iX
	fR = b + 72
	goto aT
cB:
	fO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fO {
		goto aY
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fP
	if fP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6522(m, jm)
	a = m.M
	fQ = am
	fR = b + 48
	goto aT
cz:
	i3 = m.G31
	if s == i3 {
		goto aZ
	}
	i4 = m.G30
	if s == i4 {
		goto aZ
	}
	i5 = m.G5
	if s != i5 {
		goto cC
	}
aZ:
	i6 = m.G31
	fy = base.B2i32(s == i6)
cD:
	fz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fz {
		goto a0
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fA
	if fA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	if fy == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fB {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fB + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i7
	fC = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[356])))
	aZ = m.Env.PyObject_VectorcallMethod(m, i9, b+16, int32(-2147483646), fC)
	a = m.M
	Fn6522(m, aY)
	a = m.M
	if aZ != 0 {
		goto cF
	}
	a3 = fC
	a4 = 280
	goto ad
cC:
	fx = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if fx < 0 {
		a3 = s
		a4 = fw
		goto ad
	}
	fy = fx
	goto cD
o:
	ja = m.G11
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ja)))
	fF = 1
	if b0 == a1 {
		an = fF
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+172))
	if b1 == 0 {
		goto cG
	}
	fG = 0
	fH = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if fH < 1 {
		an = fG
		goto i
	}
	b2 = b1 + 16
	fI = fH
cH:
	jb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if jb == a1 {
		goto cI
	}
	fJ = fI + -1
	if fJ == 0 {
		an = fG
		goto i
	}
	b2 = b2 + 4
	fI = fJ
	goto cH
cF:
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fD {
		goto o
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fE
	if fE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto o
a1:
	if fL != 0 {
		goto cB
	}
	jd = m.Env.PyThreadState_Get(m)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6583(m, jd, je, am, jf)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = a2
	a4 = 284
	goto ad
i:
	fL = an
	goto a1
cG:
	b3 = b0
cJ:
	if b3 == 0 {
		goto cK
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b3)+128))
	if fK != a1 {
		b3 = fK
		goto cJ
	}
	an = fF
	goto i
cI:
	fL = 1
	goto a1
cK:
	jc = m.G14
	an = base.B2i32(a1 == jc)
	goto i
a7:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gd {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gd + 1
cL:
	ap = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ap != 0 {
		goto cM
	}
	b7 = 0
a2:
	aq = b7
	ar = b6
	gg = z
	goto a8
cM:
	ge = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ge {
		b7 = ap
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ge + 1
	b7 = ap
	goto a2
}
