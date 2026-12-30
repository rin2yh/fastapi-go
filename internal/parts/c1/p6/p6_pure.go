//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p5"
	"unsafe"
)

func Fn9767(m *base.Module, l0 int32) int32 {
	a := m.M
	var Qe, b, Qf, qD, Qg, Qh, Qi, qE, qF, kP, mA, qG, qH, qI, qJ, qK int32
	var qL, mB, Qj, Qk, Ql, Qm, mC, qM, mD, qN, Qn, qO, mE, Qo, qP, Qp int32
	var qQ, qR, qS, qT, qU, qV, qW, mF, a4, hn, qX, qY, mG, Qq, Qr, f0 int32
	var kQ, eh, Qs, Qt, qZ, q0, Qu, q1, q2, mH, ho, Qv, Qw, mI, kR, mJ int32
	var mK, kS, kT, mL, mM, kU, mN, Qx, Qy, q3, q4, kV, Qz, kW, q5, q6 int32
	var QA, q7, q8, mO, kX, q9, ra, rb, mP, mQ, rc, rd, re, rf, rg, mR int32
	var rh, QB, QC, QD, ri, rj, QE, rk, QF, QG, rl, hp, rm, rn, ro, rp int32
	var QH, QI, rq, QJ, QK, mS, QL, rr, QM, QN, QO, mT, QP, QQ, QR, QS int32
	var mU, QT, QU, rs, QV, QW, QX, QY, QZ, Q0, Q1, Q2, Q3, Q4, Q5, Q6 int32
	var Q7, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, aN, Rl int32
	var Rm, Rn, kY, f1, rt, ru, Ro, Rp, Rq, rv, rw, hq, Rr, Rs, f2, rx int32
	var Rt, Ru, Rv, ry, rz, hr, Rw, Rx, f3, rA, Ry, Rz, RA, rB, rC, hs int32
	var RB, RC, f4, rD, RD, RE, RF, rE, rF, ht, RG, RH, f5, rG, RI, RJ int32
	var RK, rH, rI, hu, RL, RM, f6, rJ, RN, RO, RP, rK, rL, hv, RQ, RR int32
	var f7, rM, RS, RT, RU, rN, rO, hw, RV, RW, f8, rP, RX, RY, RZ, rQ int32
	var rR, hx, R0, R1, f9, rS, R2, R3, R4, rT, rU, hy, R5, R6, ga, rV int32
	var R7, R8, R9, rW, rX, hz, Sa, Sb, gb, rY, Sc, Sd, Se, rZ, r0, hA int32
	var Sf, Sg, gc, r1, Sh, Si, Sj, r2, r3, hB, Sk, Sl, gd, r4, Sm, Sn int32
	var So, r5, r6, mV, Sp, Sq, mW, Sr, bz, r7, r8, kZ, r9, ge, sa, Ss int32
	var St, Su, sb, sc, gf, sd, Sv, Sw, Sx, se, sf, sg, sh, si, Sy, mX int32
	var Sz, ei, SA, sj, gg, sk, SB, SC, SD, sl, sm, sn, so, sp, SE, mY int32
	var SF, ej, SG, sq, gh, sr, SH, SI, SJ, ss, st, su, sv, sw, SK, mZ int32
	var SL, ek, SM, sx, gi, sy, SN, SO, SP, sz, sA, sB, sC, sD, SQ, m0 int32
	var SR, el, SS, sE, gj, sF, ST, SU, SV, sG, sH, sI, sJ, sK, SW, m1 int32
	var SX, em, SY, sL, gk, sM, SZ, S0, S1, sN, sO, sP, sQ, m2, S2, S3 int32
	var sR, S4, en, sS, S5, sT, gl, sU, S6, S7, S8, sV, sW, sX, sY, k0 int32
	var S9, Ta, Tb, Tc, bA, sZ, s0, k1, s1, gm, s2, Td, Te, Tf, s3, s4 int32
	var gn, s5, Tg, Th, Ti, s6, s7, s8, s9, m3, Tj, Tk, ta, Tl, eo, tb int32
	var Tm, tc, gp, td, Tn, To, Tp, te, tf, tg, th, gq, Tq, Tr, Ts, Tt int32
	var Tu, Tv, aO, k2, ti, tj, tk, cO, tl, gr, tm, Tw, Tx, Ty, tn, to int32
	var gs, tp, Tz, TA, TB, tq, tr, gt, ts, TC, TD, TE, tt, tu, gu, tv int32
	var TF, TG, TH, tw, tx, ty, tz, hC, TI, TJ, TK, TL, TM, a5, m4, tA int32
	var tB, gv, tC, gw, tD, TN, TO, TP, tE, tF, gx, tG, TQ, TR, TS, tH int32
	var tI, gy, tJ, TT, TU, TV, tK, tL, tM, tN, k3, TW, TX, TY, TZ, bB int32
	var tO, tP, k4, tQ, gz, tR, T1, T2, T3, tS, tT, gA, tU, T4, T5, T6 int32
	var tV, tW, tX, tY, m5, T7, T8, tZ, T9, ep, t0, Ua, t1, gB, t2, Ub int32
	var Uc, Ud, t3, t4, t5, t6, aZ, Ue, Uf, Ug, Uh, Ui, Uj, Uk, Ul, Um int32
	var Un, Uo, Up, Uq, gC, m6, t7, Ur, Us, Ut, t8, t9, Uu, Uv, aC, ua int32
	var aD, k5, ub, uc, ud, a0, k6, ue, m7, uf, Uw, Ux, aa, m8, Uy, Uz int32
	var ug, uh, bW, ui, uj, UA, UB, UC, uk, hD, ul, UD, UE, UF, UG, bX int32
	var UH, hE, UI, UJ, UK, um, UL, UM, un, uo, up, uq, ur, cP, us, ut int32
	var UN, UO, UP, k7, hF, UQ, UR, US, UT, eq, UU, hG, m9, UV, UW, er int32
	var uu, uv, UX, UY, UZ, uw, U0, U1, ux, uy, uz, uA, na, U2, U3, es int32
	var U4, uB, uC, U5, U6, U7, uD, uE, uF, uG, uH, uI, uJ, uK, U8, U9 int32
	var aE, uL, bo, uM, uN, uO, cQ, uP, nb, uQ, Va, Vb, bY, uR, Vc, Vd int32
	var uS, uT, nc, Ve, Vf, et, k8, Vg, uU, uV, Vh, Vi, Vj, uW, uX, uY int32
	var uZ, u0, u1, u2, u3, nd, k9, Vk, u4, Vl, Vm, v, Vn, Vo, cR, Vp int32
	var u5, Vq, u6, Vr, Vs, gD, ne, u7, u8, nf, Vt, Vu, cS, u9, va, vb int32
	var ng, Vv, Vw, eu, vc, vd, Vx, Vy, Vz, ve, VA, VB, vf, vg, vh, vi int32
	var vj, hH, VC, VD, VE, VF, ev, VG, ew, vk, vl, VH, VI, VJ, vm, VK int32
	var VL, vn, vo, vp, vq, hI, VM, vr, VN, VO, VP, ex, VQ, VR, nh, vs int32
	var vt, VS, VT, ey, vu, vv, VU, VV, VW, vw, VX, VY, vx, vy, vz, vA int32
	var cT, vB, vC, VZ, V0, V1, ni, hJ, V2, V3, V4, V5, ez, V6, hK, nj int32
	var V7, V8, eA, vD, vE, V9, Wa, Wb, vF, Wc, Wd, vG, vH, vI, vJ, vK int32
	var We, Wf, nk, Wg, eB, Wh, vL, vM, Wi, Wj, Wk, vN, vO, vP, vQ, Wl int32
	var Wm, cU, Wn, vR, Wo, vS, Wp, Wq, eC, vT, vU, aF, vV, vW, vX, a6 int32
	var gE, vY, vZ, v0, bC, la, v1, v2, nl, Wr, bi, Ws, Wt, v3, v4, a7 int32
	var hL, v5, Wu, Wv, Ww, v6, Wx, Wy, Wz, v7, WA, WB, WC, WD, WE, WF int32
	var v8, WG, WH, v9, wa, wb, lb, WI, WJ, eD, WK, wc, WL, WM, WN, lc int32
	var wd, we, wf, wg, wh, wi, wj, wk, nm, ld, WO, wl, WP, WQ, d, bj int32
	var wm, wn, WR, WS, WT, wo, wp, WU, WV, WW, wq, wr, WX, WY, WZ, ws int32
	var wt, W0, W1, W2, W3, W4, W5, wu, W6, W7, wv, ww, wx, wy, W8, W9 int32
	var cV, Xa, wz, Xb, wA, Xc, Xd, gF, wB, wC, nn, Xe, Xf, eE, wD, wE int32
	var Xg, Xh, Xi, wF, Xj, Xk, wG, wH, wI, wJ, Xl, Xm, Xn, wK, Xo, Xp int32
	var Xq, Xr, wL, no, bk, wM, wN, Xs, Xt, Xu, wO, wP, Xv, Xw, Xx, wQ int32
	var wR, Xy, Xz, XA, wS, wT, XB, XC, XD, np, hM, XE, XF, XG, XH, bZ int32
	var XI, hN, XJ, XK, XL, wU, XM, XN, wV, wW, wX, wY, wZ, cW, w0, w1 int32
	var XO, XP, XQ, nq, hO, XR, XS, XT, XU, b0, XV, hP, XW, XX, XY, w2 int32
	var XZ, X0, w3, w4, w5, w6, cX, w7, X1, X2, X3, hQ, nr, X4, X5, X6 int32
	var X7, eF, X8, hR, ns, X9, Ya, eG, w8, w9, Yb, Yc, Yd, xa, Ye, Yf int32
	var xb, xc, xd, xe, cY, xf, xg, Yg, Yh, Yi, le, hS, Yj, Yk, Yl, Ym int32
	var eH, Yn, hT, nt, Yo, Yp, eI, xh, xi, Yq, Yr, Ys, xj, Yt, Yu, xk int32
	var xl, xm, xn, cZ, xo, Yv, Yw, Yx, hU, nu, Yy, Yz, YA, YB, eJ, YC int32
	var hV, nv, YD, YE, eK, xp, xq, YF, YG, YH, xr, YI, YJ, xs, xt, xu int32
	var xv, YK, YL, c0, YM, xw, YN, xx, YO, YP, c1, lf, xy, xz, xA, c2 int32
	var xB, YQ, YR, YS, hW, nw, YT, YU, YV, YW, eL, YX, hX, xC, eM, xD int32
	var xE, xF, xG, YY, YZ, Y0, xH, Y1, Y2, xI, xJ, xK, xL, nx, hY, Y3 int32
	var Y4, Y5, Y6, c3, Y7, Y8, Y9, Za, xM, Zb, Zc, xN, xO, xP, xQ, ny int32
	var hZ, Zd, Ze, Zf, Zg, c4, Zh, Zi, Zj, Zk, xR, Zl, Zm, xS, xT, xU int32
	var xV, h0, Zn, xW, Zo, Zp, Zq, gG, Zr, xX, Zs, Zt, eN, xY, xZ, Zu int32
	var Zv, Zw, x0, Zx, Zy, x1, x2, x3, x4, nz, h1, Zz, ZA, ZB, ZC, c5 int32
	var ZD, ZE, ZF, ZG, x5, ZH, ZI, x6, x7, x8, x9, nA, h2, ZJ, ZK, ZL int32
	var ZM, c6, ZN, ZO, ZP, ZQ, ya, ZR, ZS, yb, yc, yd, ye, nB, h3, ZT int32
	var ZU, ZV, ZW, c7, ZX, ZY, ZZ, Z0, yf, Z1, Z2, yg, yh, yi, yj, nC int32
	var h4, Z3, Z4, Z5, Z6, c8, Z7, Z8, Z9, aaa, yk, aab, aac, yl, ym, yn int32
	var yo, nD, h5, aad, aae, aaf, aag, c9, aah, aai, aaj, aak, yp, aal, aam, yq int32
	var yr, ys, yt, b1, yu, yv, aan, aao, aap, nE, h6, aaq, aar, aas, aat, b2 int32
	var aau, h7, aav, aaw, aax, yw, aay, aaz, yx, yy, yz, yA, yB, aaA, aaB, aaC int32
	var yC, eO, yD, aaD, nF, yE, aaE, aaF, aaG, yF, yG, yH, yI, yJ, yK, yL int32
	var aaH, aG, yM, B, yN, yO, yP, E, nG, yQ, aaI, aaJ, s, nH, aaK, aaL int32
	var yR, yS, aaM, aaN, yT, yU, yV, aaO, aaP, yW, nI, b3, yX, aaQ, aaR, aaS int32
	var yY, aaT, aaU, aaV, h8, nJ, aaW, aaX, aaY, aaZ, b4, aa0, h9, aa1, aa2, aa3 int32
	var yZ, aa4, aa5, y0, y1, y2, y3, nK, ia, aa6, aa7, aa8, aa9, da, aba, abb int32
	var abc, abd, y4, abe, abf, y5, y6, y7, y8, db, y9, za, abg, abh, abi, lg int32
	var ib, abj, abk, abl, abm, b5, abn, ic, abo, abp, abq, zb, abr, abs, zc, zd int32
	var ze, zf, zg, nL, zh, zi, nM, dc, zj, abt, abu, abv, id, nN, abw, abx int32
	var aby, abz, eP, abA, ie, zk, abB, abC, eQ, zl, zm, abD, abE, abF, zn, abG int32
	var abH, zo, lh, zp, zq, dd, zr, zs, abI, abJ, abK, li, ig, abL, abM, abN int32
	var abO, eR, abP, ih, zt, abQ, abR, eS, zu, zv, abS, abT, abU, zw, abV, abW int32
	var zx, lj, zy, zz, ii, abX, abY, abZ, ab0, eT, ab1, eU, lk, zA, zB, ab2 int32
	var ab3, ab4, zC, ab5, ab6, zD, ll, zE, zF, ij, ab7, zG, ab8, ab9, aca, gH int32
	var acb, zH, acc, acd, eV, zI, zJ, ace, acf, acg, zK, ach, aci, zL, lm, zM int32
	var zN, acj, ack, zO, eW, acl, zP, acm, acn, aco, ln, zQ, zR, zS, zT, zU int32
	var zV, zW, zX, acp, acq, de, acr, zY, acs, zZ, act, acu, eX, z0, z1, z2 int32
	var z3, z4, aH, nO, z5, z6, z7, lo, ao, nP, z8, z9, aS, nQ, Aa, acv int32
	var acw, x, nR, acx, acy, Ab, Ac, bp, Ad, acz, acA, acB, Ae, acC, acD, acE int32
	var Af, acF, acG, acH, acI, acJ, acK, Ag, acL, acM, Ah, Ai, Aj, bD, Ak, acN int32
	var acO, acP, Al, acQ, acR, acS, ik, Am, acT, acU, acV, acW, bE, acX, acY, nS int32
	var An, il, acZ, ac0, ac1, Ao, ac2, ac3, Ap, Aq, Ar, As, b6, At, Au, ac4 int32
	var ac5, ac6, nT, im, ac7, ac8, ac9, ada, b7, adb, in, adc, add, ade, Av, adf int32
	var adg, Aw, Ax, Ay, Az, b8, AA, adh, adi, adj, io, AB, adk, adl, adm, adn int32
	var b9, ado, ip, adp, adq, adr, AC, ads, adt, AD, AE, AF, AG, nU, adu, adv int32
	var eY, adw, AH, AI, adx, ady, adz, AJ, AK, AL, AM, AN, AO, AP, AQ, nV int32
	var nW, adA, AR, adB, aP, ca, AS, adC, adD, adE, AT, adF, adG, adH, iq, nX int32
	var adI, adJ, adK, adL, cb, adM, ir, adN, adO, adP, AU, adQ, adR, AV, AW, AX int32
	var nY, df, AY, adS, adT, adU, is, nZ, adV, adW, adX, adY, cc, adZ, it, ad0 int32
	var ad1, ad2, AZ, ad3, ad4, A0, A1, A2, A3, A4, ad5, ad6, ad7, A5, eZ, n0 int32
	var ad8, A6, ad9, aea, aeb, A7, A8, A9, Ba, Bb, h, aec, aed, dg, aee, Bc int32
	var aef, Bd, aeg, aeh, g, Be, Bf, Bg, lp, aei, Bh, aej, aek, c, Bi, Bj int32
	var ael, aem, dh, aen, Bk, aeo, Bl, aep, aeq, di, Bm, Bn, Bo, dj, Bp, Bq int32
	var Br, aer, aes, aet, lq, iu, aeu, aev, aew, aex, e0, aey, iv, Bs, e1, Bt int32
	var Bu, Bv, Bw, aez, aeA, aeB, Bx, aeC, aeD, By, Bz, BA, BB, aeE, aeF, dk int32
	var BC, aeG, BD, aeH, BE, aeI, aeJ, dl, BF, BG, BH, cd, BI, aeK, aeL, aeM int32
	var BJ, aeN, aeO, aeP, iw, n1, aeQ, aeR, aeS, aeT, e2, aeU, ix, BK, e3, BL int32
	var BM, BN, BO, aeV, aeW, aeX, BP, aeY, aeZ, BQ, BR, BS, BT, bF, BU, BV int32
	var ae0, ae1, ae2, BW, BX, ae3, ae4, ae5, BY, iy, ae6, ae7, ae8, ae9, dm, afa int32
	var iz, e4, BZ, B0, afb, afc, afd, B1, afe, aff, B2, B3, B4, B5, bG, B6 int32
	var afg, afh, afi, afj, bH, B7, B8, afk, afl, afm, B9, Ca, afn, afo, afp, n2 int32
	var iA, afq, afr, afs, aft, ce, afu, Cb, Cc, Cd, Ce, Cf, Cg, e5, Ch, Ci int32
	var afv, afw, afx, Cj, afy, afz, Ck, Cl, Cm, Cn, cf, Co, Cp, afA, afB, afC int32
	var Cq, Cr, afD, afE, afF, n3, iB, afG, afH, afI, afJ, e6, afK, iC, n4, afL int32
	var afM, e7, Cs, Ct, afN, afO, afP, Cu, afQ, afR, Cv, Cw, Cx, Cy, n5, cg int32
	var Cz, afS, afT, afU, CA, afV, afW, afX, iD, afY, CB, afZ, af0, af1, e8, af2 int32
	var iE, CC, af3, af4, e9, CD, CE, af5, af6, af7, CF, af8, af9, CG, CH, CI int32
	var CJ, iF, aga, CK, agb, agc, agd, gI, age, CL, agf, agg, fa, CM, CN, agh int32
	var agi, agj, CO, agk, agl, CP, CQ, CR, CS, dn, CT, CU, agm, agn, ago, lr int32
	var iG, agp, agq, agr, ags, fb, agt, iH, n6, agu, agv, fc, CV, CW, agw, agx int32
	var agy, CX, agz, agA, CY, CZ, C0, C1, ch, C2, C3, agB, agC, agD, C4, C5 int32
	var agE, agF, agG, n7, iI, agH, agI, agJ, agK, fd, agL, iJ, n8, agM, agN, fe int32
	var C6, C7, agO, agP, agQ, C8, agR, agS, C9, Da, Db, Dc, bI, Dd, agT, agU int32
	var agV, De, agW, agX, agY, iK, Df, agZ, ag0, ag1, ag2, ci, ag3, iL, ag4, ag5 int32
	var ag6, Dg, ag7, ag8, Dh, Di, Dj, Dk, n9, do, Dl, ag9, aha, ahb, iM, oa int32
	var ahc, ahd, ahe, ahf, ff, ahg, iN, Dm, ahh, ahi, fg, Dn, Do, ahj, ahk, ahl int32
	var Dp, ahm, ahn, Dq, Dr, Ds, Dt, iO, ob, aho, ahp, ahq, ahr, gJ, ahs, Du int32
	var aht, ahu, fh, Dv, Dw, ahv, ahw, ahx, Dx, ahy, ahz, Dy, Dz, DA, DB, dp int32
	var DC, DD, ahA, ahB, ahC, ls, iP, ahD, ahE, ahF, ahG, fi, ahH, iQ, oc, ahI int32
	var ahJ, fj, DE, DF, ahK, ahL, ahM, DG, ahN, ahO, DH, DI, DJ, DK, cj, DL int32
	var ahP, ahQ, ahR, iR, DM, ahS, ahT, ahU, ahV, fk, ahW, iS, od, ahX, ahY, fl int32
	var DN, DO, ahZ, ah0, ah1, DP, ah2, ah3, DQ, DR, DS, DT, oe, dq, DU, ah4 int32
	var ah5, ah6, iT, of, ah7, ah8, ah9, aia, fm, aib, iU, DV, aic, aid, fn, DW int32
	var DX, aie, aif, aig, DY, aih, aii, DZ, D0, D1, D2, og, iV, aij, aik, ail int32
	var aim, dr, ain, aio, aip, aiq, D3, air, ais, D4, D5, D6, D7, oh, iW, ait int32
	var aiu, aiv, aiw, ds, aix, aiy, aiz, aiA, D8, aiB, aiC, D9, Ea, Eb, Ec, oi int32
	var iX, aiD, aiE, aiF, aiG, dt, aiH, aiI, aiJ, aiK, Ed, aiL, aiM, Ee, Ef, Eg int32
	var Eh, du, Ei, Ej, aiN, aiO, aiP, lt, iY, aiQ, aiR, aiS, aiT, fo, aiU, iZ int32
	var oj, aiV, aiW, fp, Ek, El, aiX, aiY, aiZ, Em, ai0, ai1, En, Eo, Ep, Eq int32
	var ok, i0, ai2, ai3, ai4, ai5, dv, ai6, ai7, ai8, ai9, Er, aja, ajb, Es, Et int32
	var Eu, Ev, ol, i1, ajc, ajd, aje, ajf, dw, ajg, ajh, aji, ajj, Ew, ajk, ajl int32
	var Ex, Ey, Ez, EA, EB, i2, ajm, ajn, ajo, ajp, fq, ajq, fr, EC, ED, ajr int32
	var ajs, ajt, EE, aju, ajv, EF, EG, EH, EI, i3, ajw, EJ, ajx, ajy, ajz, gK int32
	var ajA, EK, ajB, ajC, fs, EL, EM, ajD, ajE, ajF, EN, ajG, ajH, EO, EP, EQ int32
	var i4, om, ajI, ajJ, ajK, ajL, gL, ajM, ER, ajN, ajO, ft, ES, ET, ajP, ajQ int32
	var ajR, EU, ajS, ajT, EV, EW, EX, i5, EY, ajU, ajV, ajW, ajX, dx, ajY, ajZ int32
	var aj0, aj1, EZ, aj2, aj3, E0, E1, E2, E3, aj4, aj5, fu, E4, aj6, E5, aj7 int32
	var aj8, aj9, E6, E7, E8, E9, Fa, Fb, Fc, Fd, aka, akb, gM, aI, Fe, Ff int32
	var Fg, ab, Fh, Fi, Fj, aQ, on, oo, Fk, akc, akd, y, ake, akf, Fl, Fm int32
	var Fn, i6, akg, akh, aki, akj, akk, ap, akl, akm, akn, Fo, ako, akp, akq, akr int32
	var Fp, Fq, op, i7, aks, akt, aku, akv, dy, akw, akx, aky, akz, Fr, akA, akB int32
	var Fs, Ft, Fu, Fv, dz, Fw, Fx, akC, akD, akE, lu, i8, akF, akG, akH, akI int32
	var fv, akJ, i9, oq, akK, akL, fw, Fy, Fz, akM, akN, akO, FA, akP, akQ, FB int32
	var FC, FD, FE, FF, akR, akS, akT, FG, dA, FH, or, akU, akV, akW, akX, FI int32
	var akY, akZ, FJ, FK, FL, FM, FN, FO, ak0, ak1, dB, FP, ak2, FQ, ak3, FR int32
	var ak4, ak5, ck, FS, FT, bJ, os, FU, ak6, ak7, ak8, ja, ot, ak9, ala, alb int32
	var alc, bl, ald, FV, ale, alf, FW, alg, alh, FX, ali, alj, FY, gN, FZ, F0 int32
	var F1, F2, alk, all, jb, F3, fx, F4, F5, F6, F7, alm, aln, alo, F8, alp int32
	var alq, F9, Ga, Gb, alr, als, Gc, fy, alt, Gd, alu, alv, alw, Ge, Gf, Gg int32
	var Gh, Gi, Gj, Gk, Gl, alx, aly, gO, ou, jc, alz, alA, alB, alC, gP, alD int32
	var Gm, gQ, Gn, Go, Gp, Gq, Gr, Gs, alE, alF, alG, Gt, Gu, Gv, ov, lv int32
	var alH, Gw, alI, alJ, u, bq, Gx, alK, alL, dC, ow, Gy, alM, alN, dD, alO int32
	var Gz, alP, GA, alQ, alR, gR, GB, GC, GD, gS, GE, GF, GG, jd, alS, alT int32
	var alU, alV, fz, alW, alX, GH, je, GI, GJ, GK, GL, GM, gT, GN, GO, GP int32
	var GQ, GR, alY, alZ, al0, GS, GT, ox, jf, al1, al2, al3, al4, dE, al5, al6 int32
	var al7, al8, GU, al9, ama, GV, GW, GX, GY, oy, jg, amb, amc, amd, ame, dF int32
	var amf, amg, amh, ami, GZ, amj, amk, G4, G8, G9, Ha, oz, jh, aml, amm, amn int32
	var amo, dG, amp, amq, amr, ams, Hb, amt, amu, Hc, Hd, He, Hf, oA, ji, amv int32
	var amw, amx, amy, dH, amz, amA, amB, amC, Hg, amD, amE, Hh, Hi, Hj, Hk, oB int32
	var jj, amF, amG, amH, amI, dI, amJ, amK, amL, amM, Hl, amN, amO, Hm, Hn, Ho int32
	var Hp, jk, oC, amP, amQ, amR, amS, gU, amT, Hq, amU, amV, fA, Hr, Hs, amW int32
	var amX, amY, Ht, amZ, am0, Hu, Hv, Hw, Hx, am1, am2, gV, oD, jl, am3, am4 int32
	var am5, am6, gW, am7, Hy, fB, Hz, HA, HB, HC, am8, am9, ana, HD, anb, anc int32
	var HE, HF, HG, HH, HI, and, ane, oE, anf, dJ, ang, HJ, HK, HL, HM, anh int32
	var ani, anj, oF, HN, HO, HP, HQ, oG, lw, ank, HR, anl, anm, aR, dK, HS int32
	var ann, ano, anp, jm, oH, anq, anr, ans, ant, cl, anu, jn, anv, anw, anx, HT int32
	var anz, anA, HU, HV, HW, HX, dL, HY, anB, anC, anD, jo, oI, anE, anF, anG int32
	var anH, cm, anI, jp, anJ, anK, anL, HZ, anM, anN, H0, H1, H2, H3, H4, anO int32
	var anP, oJ, anQ, fC, anR, H5, H6, anS, anT, anU, H7, H8, H9, Ia, Ib, lx int32
	var anV, Ic, anW, anX, w, anY, anZ, an0, Id, an1, an2, an3, an4, Ie, If, an5 int32
	var an6, an7, Ig, an8, an9, aoa, aob, Ih, oK, dM, Ii, aoc, aod, aoe, jq, oL int32
	var aof, aog, aoh, aoi, cn, aoj, jr, aok, aol, aom, Ij, aon, aoo, Ik, Il, Im int32
	var In, js, aop, Io, aoq, aor, aos, gX, aot, Ip, aou, aov, fD, Iq, Ir, aow int32
	var aox, aoy, Is, aoz, aoA, It, Iu, Iv, Iw, jt, aoB, Ix, aoC, aoD, aoE, gY int32
	var aoF, Iy, aoG, aoH, fE, Iz, IA, aoI, aoJ, aoK, IB, aoL, aoM, IC, ID, IE int32
	var IF, oM, ju, aoN, aoO, aoP, aoQ, dN, aoR, aoS, aoT, aoU, IG, aoV, aoW, IH int32
	var II, IJ, IK, IL, aoX, aoY, oN, aoZ, fF, ao0, IM, IN, ao1, ao2, ao3, IO int32
	var IP, IQ, IR, ao4, ao5, gZ, aJ, oO, IS, IT, IU, F, IV, IW, aK, ly int32
	var IX, IY, IZ, ao6, z, oP, I0, ao7, ao8, oQ, I1, I2, g0, co, I3, I4 int32
	var ao9, apa, apb, jv, apc, apd, ape, apf, aT, lz, apg, aph, api, I5, I6, apj int32
	var apk, dO, apl, I7, apm, I8, apn, apo, g1, I9, Ja, Jb, Jc, Jd, app, apq int32
	var jw, fG, Je, Jf, Jg, apr, aps, apt, Jh, apu, apv, Ji, Jj, oR, Jk, Jl int32
	var oS, jx, apw, apx, apy, apz, fH, apA, fI, oT, Jm, Jn, apB, apC, apD, Jo int32
	var apE, apF, Jp, lA, Jq, Jr, jy, cp, Js, apG, apH, apI, jz, apJ, Jt, apK int32
	var apL, apM, dP, apN, jA, fJ, lB, Ju, Jv, apO, apP, apQ, Jw, apR, apS, Jx int32
	var Jy, Jz, JA, oU, apT, apU, fK, apV, JB, apW, apX, apY, lC, JC, JD, JE int32
	var JF, JG, JH, JI, JJ, apZ, ap0, g2, aL, jB, JK, JL, JM, A, lD, JN int32
	var JO, JP, C, oV, JQ, JR, JS, ap1, t, oW, ap2, ap3, lE, JT, JU, aq int32
	var jC, bK, JV, ap4, ap5, ap6, JW, ap7, ap8, ap9, jD, JX, aqa, aqb, aqc, aqd int32
	var cq, oX, aqe, jE, aqf, aqg, aqh, JY, aqi, aqj, JZ, J0, J1, J2, cr, J3 int32
	var J4, aqk, aql, aqm, J5, J6, aqn, aqo, aqp, lF, jF, aqq, aqr, aqs, aqt, cs int32
	var aqu, jG, aqv, aqw, aqx, J7, aqy, aqz, J8, J9, Ka, Kb, Kc, aqA, aqB, dQ int32
	var aqC, Kd, aqD, Ke, aqE, aqF, ct, oY, Kf, Kg, aqG, Kh, aqH, Ki, aqI, aqJ int32
	var cu, Kj, Kk, Kl, aqK, aqL, Km, aqM, aqN, Kn, oZ, dR, aqO, Ko, aqP, Kp int32
	var aqQ, aqR, Kq, Kr, Ks, Kt, Ku, Kv, cv, Kw, Kx, aqS, aqT, aqU, Ky, Kz int32
	var aqV, aqW, aqX, lG, jH, aqY, aqZ, aq0, aq1, cw, aq2, jI, aq3, aq4, aq5, KA int32
	var aq6, aq7, KB, KC, KD, KE, KF, jJ, o0, aq8, aq9, ara, arb, fL, arc, ard int32
	var KG, are, arf, fM, KH, KI, arg, arh, ari, KJ, arj, ark, KK, o1, KL, KM int32
	var jK, arl, KN, arm, arn, aro, g3, arp, KO, arq, arr, fN, KP, KQ, ars, art int32
	var aru, KR, arv, arw, KS, o2, KT, KU, arx, ary, KV, dS, arz, KW, KX, KY int32
	var arA, arB, arC, lH, KZ, K0, K1, K2, K3, K4, K5, K6, bL, K7, K8, arD int32
	var arE, arF, K9, La, arG, arH, arI, o3, jL, arJ, arK, arL, arM, dT, arN, jM int32
	var Lb, Lc, arO, arP, arQ, Ld, Le, dU, Lf, arR, arS, arT, jN, o4, arU, arV int32
	var arW, arX, dV, arY, jO, Lg, Lh, arZ, ar0, ar1, Li, Lj, bM, Lk, Ll, ar2 int32
	var ar3, ar4, Lm, Ln, ar5, ar6, ar7, o5, jP, ar8, ar9, asa, asb, dW, asc, jQ int32
	var Lo, Lp, asd, ase, asf, Lq, Lr, cx, Ls, asg, ash, asi, Lt, asj, ask, asl int32
	var jR, o6, asm, asn, aso, asp, dX, asq, jS, Lu, Lv, asr, ass, ast, Lw, Lx int32
	var asu, asv, dY, asw, Ly, asx, Lz, asy, asz, br, LA, LB, asA, asB, cy, asC int32
	var asD, dZ, asE, LC, asF, LD, asG, asH, g4, LE, LF, LG, o7, asI, asJ, g5 int32
	var LH, LI, LJ, asK, fO, LK, g6, LL, LM, LN, LO, LP, LQ, LR, LS, o8 int32
	var LT, LU, LV, o9, LW, LX, asL, asM, asN, LY, LZ, cz, L0, L3, asO, asP int32
	var asQ, pa, jT, asR, asS, asT, asU, d0, asV, jU, L5, L7, asW, asX, asY, Ma int32
	var Mb, cA, Mc, asZ, as0, as1, Md, as2, as3, as4, jV, pb, as5, as6, as7, as8 int32
	var d1, as9, jW, Me, Mf, ata, atb, atc, Mg, Mh, bN, Mi, Mj, atd, ate, atf int32
	var Mk, Ml, atg, ath, ati, pc, jX, atj, atk, atl, atm, d2, atn, jY, Mm, Mn int32
	var ato, atp, atq, Mo, Mp, d3, Mq, atr, ats, att, jZ, pd, atu, atv, atw, atx int32
	var d4, aty, j0, Mr, Ms, atz, atA, atB, Mt, Mu, pe, j1, atC, atD, atE, atF int32
	var fP, atG, Mv, atH, atI, atJ, Mw, Mx, bO, My, Mz, atK, atL, atM, MA, MB int32
	var atN, atO, atP, pf, j2, atQ, atR, atS, atT, d5, atU, j3, MC, MD, atV, atW int32
	var atX, pg, ME, MF, cB, MG, atY, atZ, at0, MH, at1, at2, at3, j4, ph, at4 int32
	var at5, at6, at7, d6, at8, j5, MI, MJ, at9, aua, aub, MK, ML, pi, j6, auc int32
	var aud, aue, auf, fQ, aug, MM, auh, aui, auj, MN, MO, bm, MP, MQ, auk, aul int32
	var aum, MR, MS, aun, auo, aup, MT, MU, auq, aur, aus, MV, MW, aut, auu, auv int32
	var MX, MY, auw, aux, auy, MZ, M0, auz, auA, auB, M1, M2, j7, lI, M3, lJ int32
	var M4, lK, pj, pk, pl, pm, pn, po, pp, M5, j8, M6, j9, M7, M8, M9 int32
	var lL, Na, pq, Nb, pr, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, ps int32
	var ka, Nm, Nn, No, Np, Nq, lM, lN, Nr, pt, pu, pv, pw, Ns, px, py int32
	var pz, pA, pB, Nt, Nu, pC, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE int32
	var lO, kb, kc, NF, NG, NH, NI, NJ, NK, pD, pE, lP, pF, pG, NL, pH int32
	var d7, d8, d9, NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY int32
	var NZ, N0, N1, N2, fR, fS, N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc int32
	var Od, pI, pJ, pK, lQ, lR, lS, lT, Oe, Of, Og, Oh, Oi, Oj, Ok, pL int32
	var Ol, pM, Om, pN, On, pO, Oo, pP, Op, pQ, lU, pR, pS, Oq, lV, aM int32
	var pT, pU, Or, g7, g8, g9, Os, Ot, Ou, Ov, Ow, Ox, Oy, Oz, pV, pW int32
	var cC, cD, cE, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK, OL, OM int32
	var ON, pX, pY, pZ, p0, OO, OP, OQ, OR, OS, OT, OU, OV, p1, OW, OX int32
	var OY, OZ, O0, O1, p2, ea, eb, ec, p3, lW, cF, cG, cH, cI, O2, O3 int32
	var O4, O5, O6, O7, O8, O9, p4, lX, Pa, p5, Pb, Pc, Pd, lY, bP, bQ int32
	var Pe, lZ, kd, p6, Pf, Pg, ke, l1, Ph, Pi, l2, l3, a1, a2, a3, p7 int32
	var l4, l5, l6, l7, l8, l9, ma, Pj, p8, p9, qa, kf, mb, bR, bS, ac int32
	var ad, ae, af, Pk, ha, mc, kg, kh, ki, kj, kk, Pl, kl, hb, Pm, bT int32
	var bU, bV, fT, fU, fV, fW, G, H, I, J, K, km, kn, ko, kp, kq int32
	var kr, Pn, qb, qc, qd, qe, ar, as, at, au, qf, md, me, mf, mg, mh int32
	var mi, mj, Po, Pp, Pq, qg, Pr, Ps, Pt, Pu, Pv, Pw, Px, ks, kt, ku int32
	var kv, Py, qh, qi, qj, qk, ql, qm, mk, ml, mm, mn, mo, mp, mq, Pz int32
	var PA, PB, qn, a8, a9, ba, bb, qo, aU, aV, ed, ee, ef, eg, qp, mr int32
	var ms, mt, mu, mv, mw, mx, hc, hd, he, PC, aW, aX, aY, PD, PE, PF int32
	var PG, PH, PI, L, N, O, P, Q, R, PJ, bn, bs, bt, bu, bv, bw int32
	var bx, by, PK, PL, kw, S, T, D, U, V, W, X, Y, Z, PM, PN int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, i, j, k, l, n, o, p int32
	var q, r, PO, PP, hf, hg, hh, hi, hj, hk, hl, hm, ag, ah, ai, aj int32
	var ak, al, am, an, PQ, PR, kx, ky, kz, kA, kB, kC, kD, av, aw, ax int32
	var ay, az, aA, aB, PS, PT, kE, kF, kG, kH, kI, kJ, bc, bd, be, bf int32
	var bg, bh, PU, PV, kK, kL, kM, kN, kO, cJ, cK, cL, cM, cN, PW, PX int32
	var fX, fY, my, fZ, PY, PZ, P0, P1, P2, P3, P4, auC, auD, auE, qz, qA int32
	var P5, P6, P7, P8, e, f, auF, P9, auG, auH, qB, Qa, mz, auI, Qb, Qc int32
	var auJ, auK, auL, auM, auN, auO, Qd, qC int32
	var auP int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Qn, UH, UU, U4, Vg, VG, VQ, V6, Wh, WK, XI, XV, X8, Yn, YC, YX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Y7, Zh, Zr, ZD, ZN, ZX, Z7, aah, aau, aaD, aa0, aba, abn, abA, abP, ab1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = acb, acl, acX, adb, ado, adw, adM, adZ, ad8, aey, aeU, afa, afu, afK, af2, age
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = agt, agL, ag3, ahg, ahs, ahH, ahW, aib, ain, aix, aiH, aiU, ai6, ajg, ajq, ajA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ajM, ajY, aj6, akw, akJ, akU, ald, alt, alD, alW, alX, al5, amf, amp, amz, amJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = amT, am7, ang, anu, anI, anR, aoj, aot, aoF, aoR, ao0, apg, apA, apN, apV, aqe
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aqu, aq2, arc, ard, arp, arz, arN, arY, asc, asq, asV, as9, atn, aty, atG, atU
	_, _ = at8, aug
	Qe = m.G0
	b = Qe - 256
	m.G0 = b
	Qf = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[0])))
	if qD == 0 {
		goto hM
	}
	if qD != l0 {
		goto hN
	}
	qC = 0
bp:
	m.G0 = b + 256
	return qC
hM:
	qE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qE {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qE + 1
hO:
	qF = m.G1
	*(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[0]))) = l0
	kP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[1]))) = kP
	mA = 0
	if kP != 0 {
		goto hP
	}
	e = 1
	f = mA
a:
	auF = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(auF)+uint32(_consts[0])))
	if P9 == 0 {
		goto hQ
	}
	auG = m.G1
	auH = *(*int32)(unsafe.Add(a, uint32(auG)+uint32(_consts[1])))
	if f^1|base.B2i32(auH == 0) != 0 {
		mz = P9
		goto hR
	}
	qB = m.G1
	Fn9809(m, qB+71581, e, qB+3661)
	a = m.M
	Qa = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[0])))
	if Qa == 0 {
		goto v
	}
	mz = Qa
hR:
	auI = m.G1
	*(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[0]))) = 0
	Qb = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < Qb {
		goto v
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = Qc
	if Qc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
v:
	auN = m.G1
	auO = *(*int32)(unsafe.Add(a, uint32(auN)+uint32(_consts[0])))
	if auO != 0 {
		goto hS
	}
	Qd = -1
hT:
	qC = Qd
	goto bp
hN:
	Qg = m.G1
	Qh = m.G6
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)))
	m.Env.PyErr_SetString(m, Qi, Qg+98074)
	a = m.M
	qC = -1
	goto bp
hP:
	qG = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < qG {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = qG + 1
hU:
	qH = m.G1
	qI = m.Env.PyImport_AddModuleRef(m, qH+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[2]))) = qI
	if qI == 0 {
		e = 1
		f = mA
		goto a
	}
	qJ = m.G1
	qK = m.Env.PyImport_AddModuleRef(m, qJ+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[3]))) = qK
	if qK == 0 {
		e = 1
		f = mA
		goto a
	}
	qL = 0
	mB = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[0])))
	Qk = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[2])))
	Ql = m.Env.PyObject_SetAttrString(m, Qj, mB+79331, Qk)
	a = m.M
	if !(qL <= Ql) {
		e = 1
		f = qL
		goto a
	}
	Qm = m.G7
	mC = *(*int32)(unsafe.Add(a, uint32(Qm)))
	if mC&-65536 == 51314688 {
		goto hV
	}
	qM = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(mC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(mC)>>(uint(qM)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	mD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mD + 71586
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mD + 50919
	qN = b + 48
	Qn = m.Env.PyOS_snprintf(m, qN, int32(200), mD+70480, b+qM)
	a = m.M
	qO = 1
	mE = 0
	Qo = m.Env.PyErr_WarnEx(m, mE, qN, qO)
	a = m.M
	if Qo < mE {
		e = qO
		f = mE
		goto a
	}
hV:
	qP = 0
	Qp = m.G1
	qQ = m.Env.PyTuple_New(m, qP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[4]))) = qQ
	if qQ == 0 {
		e = 1
		f = qP
		goto a
	}
	qR = 0
	qS = m.G1
	qT = m.Env.PyBytes_FromStringAndSize(m, qS+99017, qR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[5]))) = qT
	if qT == 0 {
		e = 1
		f = qR
		goto a
	}
	qU = 0
	qV = m.G1
	qW = m.Env.PyUnicode_FromStringAndSize(m, qV+99017, qU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[6]))) = qW
	if qW == 0 {
		e = 1
		f = qU
		goto a
	}
	mF = 0
	a4 = m.Env.PyBytes_FromStringAndSize(m, mF, int32(16699))
	a = m.M
	if a4 == mF {
		e = 1
		f = mF
		goto a
	}
	hn = a4 + 16
	qX = 0
	qY = qX
	mG = qX
hW:
	Qq = m.G1
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(Qq+538464+mG))))
	f0 = qY
	kQ = Qr | 65280
	eh = mG + 1
hX:
	if kQ&1 == 0 {
		goto hY
	}
	Qs = m.G1
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(Qs+538464+eh))))
	*(*uint8)(unsafe.Add(a, uint32(hn+f0))) = uint8(Qt)
	qZ = 1
	kS = f0 + qZ
	kT = eh + qZ
hZ:
	if 16699 <= uint32(kS) {
		goto h0
	}
	if kQ&512 == 0 {
		qY = kS
		mG = kT
		goto hW
	}
	f0 = kS
	kQ = int32(uint32(kQ) >> 1)
	eh = kT
	goto hX
h0:
	if kT != 8752 {
		goto h1
	}
	mL = 0
	mM = mL
	kU = mL
	mN = mL
h2:
	Qx = m.G1
	Qy = int32(*(*uint16)(unsafe.Add(a, uint32(Qx+535856+kU))))
	q3 = Qy & 2047
	q4 = 0
	kV = m.Env.PyUnicode_DecodeUTF8(m, hn+mM, q3, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kV
	if kV == q4 {
		kW = kV
		goto bq
	}
	if uint32(mN) < 96 {
		kW = kV
		goto bq
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Qz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kW = Qz
bq:
	if kW != 0 {
		goto h3
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < q5 {
		goto br
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = q6
	if q6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
br:
	e = 1
	f = 0
	goto a
hY:
	q0 = eh + 2
	Qu = m.G1
	q1 = Qu + 538464 + eh
	q2 = int32(*(*int8)(unsafe.Add(a, uint32(q1))))
	mH = q2 & 255
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(q1+1))))
	if q2 <= -1 {
		goto h4
	}
	mI = q0
	kR = ho
	mJ = mH
bs:
	mK = kR + 3
	if mK == 0 {
		goto h5
	}
	base.MemoryCopy(m, hn+f0, hn+(f0-(mJ+kR))+-3, mK)
h5:
	kS = mK + f0
	kT = mI
	goto hZ
h4:
	if !(base.I32_extend8_s(ho) < 0) {
		mI = q0
		kR = ho & 31
		mJ = ho<<2&384 + mH
		goto bs
	}
	Qv = m.G1
	Qw = int32(*(*uint8)(unsafe.Add(a, uint32(Qv+538464+eh+2))))
	mI = eh + 3
	kR = Qw
	mJ = ho<<7&16256 + mH
	goto bs
bt:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	e = P7
	f = P8
	goto a
h1:
	auC = m.G1
	auD = m.G6
	auE = *(*int32)(unsafe.Add(a, uint32(auD)))
	m.Env.PyErr_SetString(m, auE, auC+69012)
	a = m.M
	qz = 0
	qA = 1
	P5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < P5 {
		e = qA
		f = qz
		goto a
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = P6
	if P6 != 0 {
		e = qA
		f = qz
		goto a
	}
	P7 = qA
	P8 = qz
	goto bt
h6:
	mO = q7
	kX = -460
h7:
	q9 = m.G1
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(q9+538000+kX+460))))
	rb = m.Env.PyBytes_FromStringAndSize(m, hn+mO, ra)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q9+977540+kX+3388))) = rb
	if rb != 0 {
		goto h8
	}
	mP = 0
	mQ = 1
	rc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < rc {
		e = mQ
		f = mP
		goto a
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = rd
	if rd == 0 {
		P7 = mQ
		P8 = mP
		goto bt
	}
	e = mQ
	f = mP
	goto a
h3:
	QA = m.G1
	*(*int32)(unsafe.Add(a, uint32(QA+977540+kU+784))) = kW
	q7 = mM + q3
	q8 = mN + 1
	if q8 != 536 {
		mM = q7
		kU = kU + 4
		mN = q8
		goto h2
	}
	goto h6
h9:
	rf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < rf {
		goto bu
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = rg
	if rg != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bu:
	mR = 784
ia:
	rh = 0
	QB = m.G1
	QC = *(*int32)(unsafe.Add(a, uint32(QB+977540+mR)))
	QD = m.Env.PyObject_Hash(m, QC)
	a = m.M
	if QD == -1 {
		goto ib
	}
	ri = mR + 4
	if ri == 3388 {
		goto ic
	}
	mR = ri
	goto ia
h8:
	re = kX + 4
	if re != 0 {
		mO = mO + ra
		kX = re
		goto h7
	}
	goto h9
ic:
	rj = 1
	QE = m.G1
	rk = m.Env.PyLong_FromLong(m, rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[7]))) = rk
	if rk == 0 {
		e = rj
		f = rh
		goto a
	}
	QF = m.Env.PyErr_Occurred(m)
	a = m.M
	if QF != 0 {
		goto c
	}
	QG = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = QG
	rl = 1
	hp = m.Env.PyTuple_Pack(m, rl, b)
	a = m.M
	if hp == 0 {
		goto id
	}
	rm = m.G1
	rn = Fn9768(m, 0, rm+839056, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[8]))) = rn
	ro = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < ro {
		rq = rn
		goto ie
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = rp
	if rp != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
ig:
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[8])))
	rq = QI
ie:
	if rq != 0 {
		goto bv
	}
id:
	QJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if QJ == 0 {
		goto bv
	}
	e = rl
	f = 1
	goto a
ib:
	e = 1
	f = rh
	goto a
c:
	P4 = 1
	e = P4
	f = P4
	goto a
bv:
	QK = m.Env.PyErr_Occurred(m)
	a = m.M
	if QK != 0 {
		goto c
	}
	mS = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[8])))
	rr = Fn9768(m, QL, mS+839144, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[9]))) = rr
	if rr != 0 {
		goto ih
	}
	QM = m.Env.PyErr_Occurred(m)
	a = m.M
	if QM != 0 {
		goto c
	}
ih:
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[10])))
	if QO == 0 {
		goto ii
	}
	mT = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[0])))
	QQ = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[11])))
	QR = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[12])))
	QS = m.Env.PyObject_SetAttr(m, QP, QQ, QR)
	a = m.M
	if QS < 0 {
		goto c
	}
ii:
	mU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if mU == 0 {
		goto c
	}
	QT = m.G1
	QU = m.Env.PyDict_GetItemString(m, mU, QT+71586)
	a = m.M
	if QU != 0 {
		goto ij
	}
	rs = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[0])))
	QW = m.Env.PyDict_SetItemString(m, mU, rs+71586, QV)
	a = m.M
	if QW < 0 {
		goto c
	}
ij:
	QX = Fn9769(m)
	a = m.M
	if QX < 0 {
		goto c
	}
	QY = Fn9770(m)
	a = m.M
	if QY < 0 {
		goto c
	}
	QZ = Fn9771(m)
	a = m.M
	if QZ < 0 {
		goto c
	}
	Q0 = Fn9772(m)
	a = m.M
	if Q0 < 0 {
		goto c
	}
	Q1 = Fn9773(m)
	a = m.M
	if Q1 < 0 {
		goto c
	}
	Q2 = Fn9774(m)
	a = m.M
	if Q2 < 0 {
		goto c
	}
	Q3 = Fn9775(m)
	a = m.M
	if Q3 < 0 {
		goto c
	}
	Q4 = Fn9776(m)
	a = m.M
	if Q4 < 0 {
		goto c
	}
	Q5 = Fn9777(m)
	a = m.M
	if Q5 < 0 {
		goto c
	}
	Q6 = Fn9778(m)
	a = m.M
	if Q6 < 0 {
		goto c
	}
	Q7 = Fn9779(m)
	a = m.M
	if Q7 < 0 {
		goto c
	}
	Q8 = Fn9780(m)
	a = m.M
	if Q8 < 0 {
		goto c
	}
	Q9 = Fn9781(m)
	a = m.M
	if Q9 < 0 {
		goto c
	}
	Ra = Fn9782(m)
	a = m.M
	if Ra < 0 {
		goto c
	}
	Rb = Fn9783(m)
	a = m.M
	if Rb < 0 {
		goto c
	}
	Rc = Fn9784(m)
	a = m.M
	if Rc < 0 {
		goto c
	}
	Rd = Fn9785(m)
	a = m.M
	if Rd < 0 {
		goto c
	}
	Re = Fn9786(m)
	a = m.M
	if Re < 0 {
		goto c
	}
	Rf = Fn9787(m)
	a = m.M
	if Rf < 0 {
		goto c
	}
	Rg = Fn9788(m)
	a = m.M
	if Rg < 0 {
		goto c
	}
	Rh = Fn9789(m)
	a = m.M
	if Rh < 0 {
		goto c
	}
	Ri = Fn9790(m)
	a = m.M
	if Ri < 0 {
		goto c
	}
	Rj = Fn9791(m)
	a = m.M
	if Rj < 0 {
		goto c
	}
	Rk = Fn9792(m)
	a = m.M
	if Rk < 0 {
		goto c
	}
	aN = 1
	Rl = Fn9793(m)
	a = m.M
	if !(0 <= Rl) {
		e = 1
		f = aN
		goto a
	}
	Rm = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[13])))
	kY = 0
	f1 = Fn9794(m, Rn, kY, kY, kY, kY)
	a = m.M
	if f1 == 0 {
		e = 12
		f = aN
		goto a
	}
	rt = 0
	ru = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[1])))
	Rp = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[13])))
	Rq = m.Env.PyDict_SetItem(m, Ro, Rp, f1)
	a = m.M
	if rt <= Rq {
		goto ik
	}
	aW = f1
	aX = rt
	aY = 12
m:
	PD = 0
	PE = aW
	PF = aX
	PG = PD
	PH = PD
	PI = aY
il:
	L = PE
	N = PF
	O = PG
	P = 0
	Q = PH
	R = PI
e:
	PJ = 0
	bn = L
	bs = N
	bt = PJ
	bu = PJ
	bv = O
	bw = P
	bx = Q
	by = R
t:
	PK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < PK {
		goto bw
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = PL
	if PL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bw:
	kw = 0
	if bt == kw {
		qq = kw
		qr = bs
		qs = kw
		qt = bu
		qu = bv
		qv = bw
		qw = bx
		qx = by
		goto im
	}
	S = bs
	T = kw
	D = bt
	U = bu
	V = bv
	W = bw
	X = bx
	Y = by
	Z = kw
f:
	PM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < PM {
		goto bx
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = PN
	if PN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bx:
	qq = Z
	qr = S
	qs = T
	qt = U
	qu = V
	qv = W
	qw = X
	qx = Y
im:
	qy = 0
	if qt == qy {
		hf = qq
		hg = qr
		hh = qs
		hi = qu
		hj = qv
		hk = qw
		hl = qx
		hm = qy
		goto K
	}
	i = qq
	j = qr
	k = qs
	l = qt
	n = qu
	o = qv
	p = qw
	q = qx
	r = qy
b:
	PO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < PO {
		hf = i
		hg = j
		hh = k
		hi = n
		hj = o
		hk = p
		hl = q
		hm = r
		goto K
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = PP
	if PP != 0 {
		hf = i
		hg = j
		hh = k
		hi = n
		hj = o
		hk = p
		hl = q
		hm = r
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	hf = i
	hg = j
	hh = k
	hi = n
	hj = o
	hk = p
	hl = q
	hm = r
K:
	if hj == 0 {
		kx = hf
		ky = hg
		kz = hh
		kA = hi
		kB = hk
		kC = hl
		kD = hm
		goto T
	}
	ag = hf
	ah = hg
	ai = hh
	aj = hi
	ak = hj
	al = hk
	am = hl
	an = hm
i:
	PQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < PQ {
		kx = ag
		ky = ah
		kz = ai
		kA = aj
		kB = al
		kC = am
		kD = an
		goto T
	}
	PR = PQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = PR
	if PR != 0 {
		kx = ag
		ky = ah
		kz = ai
		kA = aj
		kB = al
		kC = am
		kD = an
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	kx = ag
	ky = ah
	kz = ai
	kA = aj
	kB = al
	kC = am
	kD = an
T:
	if kA == 0 {
		kE = kx
		kF = ky
		kG = kz
		kH = kB
		kI = kC
		kJ = kD
		goto U
	}
	av = kx
	aw = ky
	ax = kz
	ay = kA
	az = kB
	aA = kC
	aB = kD
k:
	PS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < PS {
		kE = av
		kF = aw
		kG = ax
		kH = az
		kI = aA
		kJ = aB
		goto U
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = PT
	if PT != 0 {
		kE = av
		kF = aw
		kG = ax
		kH = az
		kI = aA
		kJ = aB
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	kE = av
	kF = aw
	kG = ax
	kH = az
	kI = aA
	kJ = aB
U:
	if kH == 0 {
		kK = kE
		kL = kF
		kM = kG
		kN = kI
		kO = kJ
		goto V
	}
	bc = kE
	bd = kF
	be = kG
	bf = kH
	bg = kI
	bh = kJ
p:
	PU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < PU {
		kK = bc
		kL = bd
		kM = be
		kN = bg
		kO = bh
		goto V
	}
	PV = PU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = PV
	if PV != 0 {
		kK = bc
		kL = bd
		kM = be
		kN = bg
		kO = bh
		goto V
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	kK = bc
	kL = bd
	kM = be
	kN = bg
	kO = bh
V:
	if kL == 0 {
		fX = kK
		fY = kM
		my = kN
		fZ = kO
		goto W
	}
	cJ = kK
	cK = kL
	cL = kM
	cM = kN
	cN = kO
C:
	PW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < PW {
		fX = cJ
		fY = cL
		my = cM
		fZ = cN
		goto W
	}
	PX = PW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = PX
	if PX != 0 {
		fX = cJ
		fY = cL
		my = cM
		fZ = cN
		goto W
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	fX = cJ
	fY = cL
	my = cM
	fZ = cN
W:
	if fY == 0 {
		goto X
	}
	PY = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < PY {
		goto X
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = PZ
	if PZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
X:
	if fX == 0 {
		goto Y
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < P0 {
		goto Y
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = P1
	if P1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
Y:
	if fZ == 0 {
		goto Z
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < P2 {
		goto Z
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = P3
	if P3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
Z:
	e = my
	f = aN
	goto a
ik:
	rv = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < rv {
		goto by
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = rw
	if rw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
by:
	hq = 0
	Rr = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(Rr)+uint32(_consts[14])))
	f2 = Fn9794(m, Rs, hq, hq, hq, hq)
	a = m.M
	if f2 == 0 {
		e = 13
		f = aN
		goto a
	}
	rx = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[1])))
	Ru = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[14])))
	Rv = m.Env.PyDict_SetItem(m, Rt, Ru, f2)
	a = m.M
	if !(0 <= Rv) {
		aW = f2
		aX = hq
		aY = 13
		goto m
	}
	ry = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ry {
		goto bz
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = rz
	if rz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
bz:
	hr = 0
	Rw = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[15])))
	f3 = Fn9794(m, Rx, hr, hr, hr, hr)
	a = m.M
	if f3 == 0 {
		e = 14
		f = aN
		goto a
	}
	rA = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[1])))
	Rz = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[15])))
	RA = m.Env.PyDict_SetItem(m, Ry, Rz, f3)
	a = m.M
	if !(0 <= RA) {
		aW = f3
		aX = hr
		aY = 14
		goto m
	}
	rB = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < rB {
		goto bA
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = rC
	if rC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bA:
	hs = 0
	RB = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[16])))
	f4 = Fn9794(m, RC, hs, hs, hs, hs)
	a = m.M
	if f4 == 0 {
		e = 15
		f = aN
		goto a
	}
	rD = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[1])))
	RE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[16])))
	RF = m.Env.PyDict_SetItem(m, RD, RE, f4)
	a = m.M
	if !(0 <= RF) {
		aW = f4
		aX = hs
		aY = 15
		goto m
	}
	rE = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < rE {
		goto bB
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = rF
	if rF != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
bB:
	ht = 0
	RG = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[17])))
	f5 = Fn9794(m, RH, ht, ht, ht, ht)
	a = m.M
	if f5 == 0 {
		e = 16
		f = aN
		goto a
	}
	rG = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[1])))
	RJ = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[17])))
	RK = m.Env.PyDict_SetItem(m, RI, RJ, f5)
	a = m.M
	if !(0 <= RK) {
		aW = f5
		aX = ht
		aY = 16
		goto m
	}
	rH = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < rH {
		goto bC
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = rI
	if rI != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
bC:
	hu = 0
	RL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[18])))
	f6 = Fn9794(m, RM, hu, hu, hu, hu)
	a = m.M
	if f6 == 0 {
		e = 17
		f = aN
		goto a
	}
	rJ = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[1])))
	RO = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[18])))
	RP = m.Env.PyDict_SetItem(m, RN, RO, f6)
	a = m.M
	if !(0 <= RP) {
		aW = f6
		aX = hu
		aY = 17
		goto m
	}
	rK = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < rK {
		goto bD
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = rL
	if rL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bD:
	hv = 0
	RQ = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[19])))
	f7 = Fn9794(m, RR, hv, hv, hv, hv)
	a = m.M
	if f7 == 0 {
		e = 18
		f = aN
		goto a
	}
	rM = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[1])))
	RT = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[19])))
	RU = m.Env.PyDict_SetItem(m, RS, RT, f7)
	a = m.M
	if !(0 <= RU) {
		aW = f7
		aX = hv
		aY = 18
		goto m
	}
	rN = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < rN {
		goto bE
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = rO
	if rO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bE:
	hw = 0
	RV = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[20])))
	f8 = Fn9794(m, RW, hw, hw, hw, hw)
	a = m.M
	if f8 == 0 {
		e = 19
		f = aN
		goto a
	}
	rP = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[1])))
	RY = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[20])))
	RZ = m.Env.PyDict_SetItem(m, RX, RY, f8)
	a = m.M
	if !(0 <= RZ) {
		aW = f8
		aX = hw
		aY = 19
		goto m
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < rQ {
		goto bF
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = rR
	if rR != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
bF:
	hx = 0
	R0 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[21])))
	f9 = Fn9794(m, R1, hx, hx, hx, hx)
	a = m.M
	if f9 == 0 {
		e = 20
		f = aN
		goto a
	}
	rS = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[1])))
	R3 = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[21])))
	R4 = m.Env.PyDict_SetItem(m, R2, R3, f9)
	a = m.M
	if !(0 <= R4) {
		aW = f9
		aX = hx
		aY = 20
		goto m
	}
	rT = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < rT {
		goto bG
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = rU
	if rU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
bG:
	hy = 0
	R5 = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[22])))
	ga = Fn9794(m, R6, hy, hy, hy, hy)
	a = m.M
	if ga == 0 {
		e = 21
		f = aN
		goto a
	}
	rV = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[1])))
	R8 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[22])))
	R9 = m.Env.PyDict_SetItem(m, R7, R8, ga)
	a = m.M
	if !(0 <= R9) {
		aW = ga
		aX = hy
		aY = 21
		goto m
	}
	rW = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < rW {
		goto bH
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = rX
	if rX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bH:
	hz = 0
	Sa = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[23])))
	gb = Fn9794(m, Sb, hz, hz, hz, hz)
	a = m.M
	if gb == 0 {
		e = 22
		f = aN
		goto a
	}
	rY = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[1])))
	Sd = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[23])))
	Se = m.Env.PyDict_SetItem(m, Sc, Sd, gb)
	a = m.M
	if !(0 <= Se) {
		aW = gb
		aX = hz
		aY = 22
		goto m
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < rZ {
		goto bI
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = r0
	if r0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
bI:
	hA = 0
	Sf = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[24])))
	gc = Fn9794(m, Sg, hA, hA, hA, hA)
	a = m.M
	if gc == 0 {
		e = 23
		f = aN
		goto a
	}
	r1 = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[1])))
	Si = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[24])))
	Sj = m.Env.PyDict_SetItem(m, Sh, Si, gc)
	a = m.M
	if !(0 <= Sj) {
		aW = gc
		aX = hA
		aY = 23
		goto m
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < r2 {
		goto bJ
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = r3
	if r3 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bJ:
	hB = 0
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[25])))
	gd = Fn9794(m, Sl, hB, hB, hB, hB)
	a = m.M
	if gd == 0 {
		e = 24
		f = aN
		goto a
	}
	r4 = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[1])))
	Sn = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[25])))
	So = m.Env.PyDict_SetItem(m, Sm, Sn, gd)
	a = m.M
	if !(0 <= So) {
		aW = gd
		aX = hB
		aY = 24
		goto m
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < r5 {
		goto bK
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = r6
	if r6 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bK:
	mV = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sp
	Sq = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Sq
	mW = 0
	Sr = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[28])))
	bz = Fn9794(m, Sr, b+48, 2, mW, mW)
	a = m.M
	if bz == 0 {
		e = 25
		f = aN
		goto a
	}
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[27])))
	kZ = 25
	r9 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[26])))
	ge = Fn9795(m, bz, r9)
	a = m.M
	if ge == 0 {
		hc = bz
		hd = mW
		he = kZ
		goto D
	}
	sa = 0
	Ss = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[1])))
	Su = m.Env.PyDict_SetItem(m, St, r9, ge)
	a = m.M
	if Su < sa {
		ed = bz
		ee = ge
		ef = sa
		eg = kZ
		goto w
	}
	sb = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < sb {
		goto bL
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = sc
	if sc != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bL:
	gf = Fn9795(m, bz, r8)
	a = m.M
	if gf == 0 {
		aU = bz
		aV = kZ
		goto l
	}
	sd = 0
	Sv = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[1])))
	Sx = m.Env.PyDict_SetItem(m, Sw, r8, gf)
	a = m.M
	if Sx < sd {
		a8 = bz
		a9 = gf
		ba = sd
		bb = kZ
		goto o
	}
	se = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < se {
		goto bM
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = sf
	if sf != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
bM:
	sg = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < sg {
		goto bN
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = sh
	if sh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bN:
	si = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sy
	mX = 0
	Sz = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[30])))
	ei = Fn9794(m, Sz, b+48, 1, mX, mX)
	a = m.M
	if ei != 0 {
		goto in
	}
	e = 26
	f = 1
	goto a
D:
	PC = 0
	PE = hc
	PF = PC
	PG = hd
	PH = PC
	PI = he
	goto il
L:
	bn = mr
	bs = ms
	bt = mt
	bu = 0
	bv = mu
	bw = mv
	bx = mw
	by = mx
	goto t
w:
	qp = 0
	mr = ed
	ms = qp
	mt = ee
	mu = ef
	mv = qp
	mw = qp
	mx = eg
	goto L
l:
	aW = aU
	aX = 0
	aY = aV
	goto m
o:
	qo = 0
	mr = a8
	ms = qo
	mt = a9
	mu = qo
	mv = ba
	mw = qo
	mx = bb
	goto L
in:
	SA = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[29])))
	gg = Fn9795(m, ei, sj)
	a = m.M
	if gg == 0 {
		hc = ei
		hd = mX
		he = 26
		goto D
	}
	sk = 0
	SB = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[1])))
	SD = m.Env.PyDict_SetItem(m, SC, sj, gg)
	a = m.M
	if !(sk <= SD) {
		a8 = ei
		a9 = gg
		ba = sk
		bb = 26
		goto o
	}
	sl = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < sl {
		goto bO
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = sm
	if sm != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bO:
	sn = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < sn {
		goto bP
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = so
	if so != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bP:
	sp = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SE
	mY = 0
	SF = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[32])))
	ej = Fn9794(m, SF, b+48, 1, mY, mY)
	a = m.M
	if ej == 0 {
		e = 27
		f = 1
		goto a
	}
	SG = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[31])))
	gh = Fn9795(m, ej, sq)
	a = m.M
	if gh == 0 {
		hc = ej
		hd = mY
		he = 27
		goto D
	}
	sr = 0
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[1])))
	SJ = m.Env.PyDict_SetItem(m, SI, sq, gh)
	a = m.M
	if !(sr <= SJ) {
		a8 = ej
		a9 = gh
		ba = sr
		bb = 27
		goto o
	}
	ss = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < ss {
		goto bQ
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = st
	if st != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
bQ:
	su = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < su {
		goto bR
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = sv
	if sv != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bR:
	sw = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SK
	mZ = 0
	SL = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[34])))
	ek = Fn9794(m, SL, b+48, 1, mZ, mZ)
	a = m.M
	if ek == 0 {
		e = 28
		f = 1
		goto a
	}
	SM = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[33])))
	gi = Fn9795(m, ek, sx)
	a = m.M
	if gi == 0 {
		hc = ek
		hd = mZ
		he = 28
		goto D
	}
	sy = 0
	SN = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[1])))
	SP = m.Env.PyDict_SetItem(m, SO, sx, gi)
	a = m.M
	if !(sy <= SP) {
		a8 = ek
		a9 = gi
		ba = sy
		bb = 28
		goto o
	}
	sz = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < sz {
		goto bS
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = sA
	if sA != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
bS:
	sB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < sB {
		goto bT
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sC
	if sC != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bT:
	sD = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SQ
	m0 = 0
	SR = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[17])))
	el = Fn9794(m, SR, b+48, 1, m0, m0)
	a = m.M
	if el == 0 {
		e = 29
		f = 1
		goto a
	}
	SS = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[35])))
	gj = Fn9795(m, el, sE)
	a = m.M
	if gj == 0 {
		hc = el
		hd = m0
		he = 29
		goto D
	}
	sF = 0
	ST = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[1])))
	SV = m.Env.PyDict_SetItem(m, SU, sE, gj)
	a = m.M
	if !(sF <= SV) {
		a8 = el
		a9 = gj
		ba = sF
		bb = 29
		goto o
	}
	sG = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < sG {
		goto bU
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = sH
	if sH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
bU:
	sI = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sI {
		goto bV
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sJ
	if sJ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bV:
	sK = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SW
	m1 = 0
	SX = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[37])))
	em = Fn9794(m, SX, b+48, 1, m1, m1)
	a = m.M
	if em == 0 {
		e = 30
		f = 1
		goto a
	}
	SY = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[36])))
	gk = Fn9795(m, em, sL)
	a = m.M
	if gk == 0 {
		hc = em
		hd = m1
		he = 30
		goto D
	}
	sM = 0
	SZ = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[1])))
	S1 = m.Env.PyDict_SetItem(m, S0, sL, gk)
	a = m.M
	if !(sM <= S1) {
		a8 = em
		a9 = gk
		ba = sM
		bb = 30
		goto o
	}
	sN = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < sN {
		goto bW
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = sO
	if sO != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bW:
	sP = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sP {
		goto bX
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sQ
	if sQ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bX:
	m2 = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S2
	S3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[39])))
	sR = 1
	S4 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[40])))
	en = Fn9794(m, S3, b+48, sR, S4, sR)
	a = m.M
	if en == 0 {
		e = 32
		f = 1
		goto a
	}
	sS = 32
	S5 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[38])))
	gl = Fn9795(m, en, sT)
	a = m.M
	if gl == 0 {
		aU = en
		aV = sS
		goto l
	}
	sU = 0
	S6 = m.G1
	S7 = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[1])))
	S8 = m.Env.PyDict_SetItem(m, S7, sT, gl)
	a = m.M
	if S8 < sU {
		a8 = en
		a9 = gl
		ba = sU
		bb = sS
		goto o
	}
	sV = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < sV {
		goto bY
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = sW
	if sW != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bY:
	sX = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sX {
		goto bZ
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sY
	if sY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bZ:
	k0 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S9
	Ta = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ta
	Tb = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[43])))
	Tc = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[44])))
	bA = Fn9794(m, Tb, b+48, 2, Tc, 1)
	a = m.M
	if bA == 0 {
		e = 33
		f = 1
		goto a
	}
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[42])))
	k1 = 33
	s1 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[41])))
	gm = Fn9795(m, bA, s1)
	a = m.M
	if gm == 0 {
		aU = bA
		aV = k1
		goto l
	}
	s2 = 0
	Td = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[1])))
	Tf = m.Env.PyDict_SetItem(m, Te, s1, gm)
	a = m.M
	if Tf < s2 {
		ed = bA
		ee = gm
		ef = s2
		eg = k1
		goto w
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < s3 {
		goto b0
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = s4
	if s4 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
b0:
	gn = Fn9795(m, bA, s0)
	a = m.M
	if gn == 0 {
		aU = bA
		aV = k1
		goto l
	}
	s5 = 0
	Tg = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[1])))
	Ti = m.Env.PyDict_SetItem(m, Th, s0, gn)
	a = m.M
	if Ti < s5 {
		a8 = bA
		a9 = gn
		ba = s5
		bb = k1
		goto o
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < s6 {
		goto b1
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = s7
	if s7 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
b1:
	s8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < s8 {
		goto b2
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = s9
	if s9 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b2:
	m3 = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Tj
	Tk = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[46])))
	ta = 1
	Tl = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[47])))
	eo = Fn9794(m, Tk, b+48, ta, Tl, ta)
	a = m.M
	if eo == 0 {
		e = 34
		f = 1
		goto a
	}
	tb = 34
	Tm = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[45])))
	gp = Fn9795(m, eo, tc)
	a = m.M
	if gp == 0 {
		aU = eo
		aV = tb
		goto l
	}
	td = 0
	Tn = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[1])))
	Tp = m.Env.PyDict_SetItem(m, To, tc, gp)
	a = m.M
	if Tp < td {
		a8 = eo
		a9 = gp
		ba = td
		bb = tb
		goto o
	}
	te = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < te {
		goto b3
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = tf
	if tf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
b3:
	tg = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < tg {
		goto b4
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = th
	if th != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
b4:
	gq = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Tq
	Tr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Tr
	Ts = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ts
	Tt = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Tt
	Tu = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[52])))
	Tv = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[53])))
	aO = Fn9794(m, Tu, b+48, 4, Tv, 1)
	a = m.M
	if aO == 0 {
		e = 35
		f = 1
		goto a
	}
	k2 = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[51])))
	tj = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[50])))
	tk = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[49])))
	cO = 35
	tl = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[48])))
	gr = Fn9795(m, aO, tl)
	a = m.M
	if gr == 0 {
		aU = aO
		aV = cO
		goto l
	}
	tm = 0
	Tw = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[1])))
	Ty = m.Env.PyDict_SetItem(m, Tx, tl, gr)
	a = m.M
	if Ty < tm {
		ed = aO
		ee = gr
		ef = tm
		eg = cO
		goto w
	}
	tn = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < tn {
		goto b5
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = to
	if to != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
b5:
	gs = Fn9795(m, aO, tk)
	a = m.M
	if gs == 0 {
		aU = aO
		aV = cO
		goto l
	}
	tp = 0
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[1])))
	TB = m.Env.PyDict_SetItem(m, TA, tk, gs)
	a = m.M
	if TB < tp {
		ed = aO
		ee = gs
		ef = tp
		eg = cO
		goto w
	}
	tq = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < tq {
		goto b6
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = tr
	if tr != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
b6:
	gt = Fn9795(m, aO, tj)
	a = m.M
	if gt == 0 {
		aU = aO
		aV = cO
		goto l
	}
	ts = 0
	TC = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[1])))
	TE = m.Env.PyDict_SetItem(m, TD, tj, gt)
	a = m.M
	if TE < ts {
		ed = aO
		ee = gt
		ef = ts
		eg = cO
		goto w
	}
	tt = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < tt {
		goto b7
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = tu
	if tu != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
b7:
	gu = Fn9795(m, aO, ti)
	a = m.M
	if gu == 0 {
		aU = aO
		aV = cO
		goto l
	}
	tv = 0
	TF = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[1])))
	TH = m.Env.PyDict_SetItem(m, TG, ti, gu)
	a = m.M
	if TH < tv {
		a8 = aO
		a9 = gu
		ba = tv
		bb = cO
		goto o
	}
	tw = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < tw {
		goto b8
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = tx
	if tx != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
b8:
	ty = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ty {
		goto b9
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = tz
	if tz != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b9:
	hC = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TI
	TJ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TJ
	TK = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TK
	TL = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[57])))
	TM = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[58])))
	a5 = Fn9794(m, TL, b+48, 3, TM, 1)
	a = m.M
	if a5 == 0 {
		e = 36
		f = 1
		goto a
	}
	m4 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[56])))
	tB = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[55])))
	gv = 36
	tC = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[54])))
	gw = Fn9795(m, a5, tC)
	a = m.M
	if gw == 0 {
		aU = a5
		aV = gv
		goto l
	}
	tD = 0
	TN = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[1])))
	TP = m.Env.PyDict_SetItem(m, TO, tC, gw)
	a = m.M
	if TP < tD {
		ed = a5
		ee = gw
		ef = tD
		eg = gv
		goto w
	}
	tE = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < tE {
		goto ca
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = tF
	if tF != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
ca:
	gx = Fn9795(m, a5, tB)
	a = m.M
	if gx == 0 {
		aU = a5
		aV = gv
		goto l
	}
	tG = 0
	TQ = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[1])))
	TS = m.Env.PyDict_SetItem(m, TR, tB, gx)
	a = m.M
	if TS < tG {
		ed = a5
		ee = gx
		ef = tG
		eg = gv
		goto w
	}
	tH = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < tH {
		goto cb
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = tI
	if tI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
cb:
	gy = Fn9795(m, a5, tA)
	a = m.M
	if gy == 0 {
		aU = a5
		aV = gv
		goto l
	}
	tJ = 0
	TT = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[1])))
	TV = m.Env.PyDict_SetItem(m, TU, tA, gy)
	a = m.M
	if TV < tJ {
		a8 = a5
		a9 = gy
		ba = tJ
		bb = gv
		goto o
	}
	tK = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < tK {
		goto cc
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = tL
	if tL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
cc:
	tM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < tM {
		goto cd
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = tN
	if tN != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cd:
	k3 = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TW
	TX = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TX
	TY = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[38])))
	TZ = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[61])))
	bB = Fn9794(m, TY, b+48, 2, TZ, 1)
	a = m.M
	if bB == 0 {
		e = 37
		f = 1
		goto a
	}
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[60])))
	k4 = 37
	tQ = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[59])))
	gz = Fn9795(m, bB, tQ)
	a = m.M
	if gz == 0 {
		aU = bB
		aV = k4
		goto l
	}
	tR = 0
	T1 = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[1])))
	T3 = m.Env.PyDict_SetItem(m, T2, tQ, gz)
	a = m.M
	if T3 < tR {
		ed = bB
		ee = gz
		ef = tR
		eg = k4
		goto w
	}
	tS = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < tS {
		goto ce
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = tT
	if tT != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
ce:
	gA = Fn9795(m, bB, tP)
	a = m.M
	if gA == 0 {
		aU = bB
		aV = k4
		goto l
	}
	tU = 0
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[1])))
	T6 = m.Env.PyDict_SetItem(m, T5, tP, gA)
	a = m.M
	if T6 < tU {
		a8 = bB
		a9 = gA
		ba = tU
		bb = k4
		goto o
	}
	tV = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < tV {
		goto cf
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = tW
	if tW != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
cf:
	tX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < tX {
		goto cg
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = tY
	if tY != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cg:
	m5 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T7
	T8 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[63])))
	tZ = 1
	T9 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[64])))
	ep = Fn9794(m, T8, b+48, tZ, T9, tZ)
	a = m.M
	if ep == 0 {
		e = 38
		f = 1
		goto a
	}
	t0 = 38
	Ua = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[62])))
	gB = Fn9795(m, ep, t1)
	a = m.M
	if gB == 0 {
		aU = ep
		aV = t0
		goto l
	}
	t2 = 0
	Ub = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(Ub)+uint32(_consts[1])))
	Ud = m.Env.PyDict_SetItem(m, Uc, t1, gB)
	a = m.M
	if Ud < t2 {
		a8 = ep
		a9 = gB
		ba = t2
		bb = t0
		goto o
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < t3 {
		goto ch
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = t4
	if t4 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
ch:
	t5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < t5 {
		goto ci
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = t6
	if t6 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ci:
	aZ = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ue
	Uf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Uf
	auP = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = auP
	Ug = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ug
	Uh = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Uh
	Ui = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ui
	Uj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Uj
	Uk = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Uk
	Ul = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ul
	Um = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Um
	Un = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Un
	Uo = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Uo
	Up = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Up
	Uq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Uq
	gC = Fn9796(m, b+48, 15)
	a = m.M
	if gC == 0 {
		e = 40
		f = 1
		goto a
	}
	m6 = 0
	t7 = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[1])))
	Us = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[77])))
	Ut = m.Env.PyDict_SetItem(m, Ur, Us, gC)
	a = m.M
	if !(m6 <= Ut) {
		aW = gC
		aX = m6
		aY = 40
		goto m
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < t8 {
		goto cj
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = t9
	if t9 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
cj:
	Uu = m.G70
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Uv
	aC = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aC == 0 {
		e = 59
		f = 1
		goto a
	}
	ua = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ua {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ua + 1
io:
	aD = Fn9797(m, aC)
	a = m.M
	if aD == 0 {
		k5 = 0
		bn = aC
		bs = m6
		bt = aC
		bu = k5
		bv = k5
		bw = k5
		bx = k5
		by = 59
		goto t
	}
	ub = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ub {
		goto ck
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = uc
	if uc != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ck:
	ud = 0
	a0 = Fn9798(m, ud, aD)
	a = m.M
	if a0 == 0 {
		k6 = 0
		bn = aC
		bs = k6
		bt = k6
		bu = aD
		bv = ud
		bw = k6
		bx = k6
		by = 59
		goto t
	}
	ue = 0
	m7 = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[78])))
	Uw = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[79])))
	Ux = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[80])))
	aa = Fn9799(m, a0, aD, uf, uf, ue, Uw, Ux)
	a = m.M
	if aa == 0 {
		m8 = 0
		bn = aC
		bs = m8
		bt = a0
		bu = aD
		bv = ue
		bw = m8
		bx = m8
		by = 59
		goto t
	}
	if aD == aC {
		goto cl
	}
	Uy = m.G1
	Uz = m.Env.PyDict_SetItemString(m, aa, Uy+79663, aC)
	a = m.M
	if 0 <= Uz {
		goto cl
	}
	PA = aC
	PB = 59
ip:
	qn = 0
	bn = PA
	bs = qn
	bt = a0
	bu = aD
	bv = qn
	bw = aa
	bx = qn
	by = PB
	goto t
cl:
	ug = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ug {
		goto cm
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = uh
	if uh != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cm:
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW != 0 {
		goto iq
	}
	ks = a0
	kt = aD
	ku = aa
	kv = 62
M:
	Py = 0
	qh = ks
	qi = kt
	qj = Py
	qk = ku
	ql = Py
	qm = kv
cn:
	mk = 0
	ml = qh
	mm = qi
	mn = qj
	mo = qk
	mp = ql
	mq = qm
aa:
	Pz = 0
	S = mk
	T = Pz
	D = ml
	U = mm
	V = mn
	W = mo
	X = mp
	Y = mq
	Z = Pz
	goto f
iq:
	ui = 0
	uj = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[81])))
	UB = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[82])))
	UC = m.Env.PyDict_SetItem(m, bW, UA, UB)
	a = m.M
	if !(ui <= UC) {
		uk = 0
		bn = bW
		bs = uk
		bt = a0
		bu = aD
		bv = ui
		bw = aa
		bx = uk
		by = 62
		goto t
	}
	hD = m.G1
	ul = 0
	UD = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[83])))
	UE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[79])))
	UF = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[1])))
	UG = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[84])))
	bX = Fn9800(m, hD+837536, ul, UD, ul, UE, UF, UG)
	a = m.M
	if bX == 0 {
		PA = bW
		PB = 62
		goto ip
	}
	UH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = bW
	hE = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = hE + 1
	if hE == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = hE
	if hE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ab:
	UI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	UJ = m.G23
	UK = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[85])))
	if UI != UJ {
		goto ir
	}
	UL = m.Env.PyDict_SetItem(m, aa, um, bX)
	a = m.M
	un = UL
is:
	uo = 0
	if uo <= un {
		goto it
	}
	qh = a0
	qi = aD
	qj = bX
	qk = aa
	ql = uo
	qm = 62
	goto cn
ir:
	UM = m.Env.PyObject_SetItem(m, aa, um, bX)
	a = m.M
	un = UM
	goto is
it:
	up = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < up {
		goto co
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = uq
	if uq != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
co:
	ur = 65
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		ks = a0
		kt = aD
		ku = aa
		kv = ur
		goto M
	}
	us = 0
	ut = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[81])))
	UO = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[82])))
	UP = m.Env.PyDict_SetItem(m, cP, UN, UO)
	a = m.M
	if UP < us {
		Pt = us
		goto cp
	}
	k7 = 0
	hF = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[86])))
	UR = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[79])))
	US = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[1])))
	UT = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[87])))
	eq = Fn9800(m, hF+837552, k7, UQ, k7, UR, US, UT)
	a = m.M
	if eq == k7 {
		Pt = k7
		goto cp
	}
	UU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = cP
	hG = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hG + 1
	if hG == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hG
	if hG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ac:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m9
	UV = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eq
	er = Fn9801(m, UW, b+52, -2147483647, m9)
	a = m.M
	uu = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < uu {
		goto cq
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = uv
	if uv != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cq:
	if er != 0 {
		goto iu
	}
	Pr = 0
	Ps = m9
iv:
	Pu = Pr
	Pv = 0
	Pw = Ps
iw:
	Px = 0
	S = Px
	T = Px
	D = a0
	U = aD
	V = Pu
	W = aa
	X = Pv
	Y = ur
	Z = Pw
	goto f
cp:
	Pu = 0
	Pv = cP
	Pw = Pt
	goto iw
iu:
	UX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	UY = m.G23
	UZ = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[89])))
	if UX != UY {
		goto ix
	}
	U0 = m.Env.PyDict_SetItem(m, aa, uw, er)
	a = m.M
	ux = U0
iy:
	uy = 0
	if uy <= ux {
		goto iz
	}
	Pr = er
	Ps = uy
	goto iv
ix:
	U1 = m.Env.PyObject_SetItem(m, aa, uw, er)
	a = m.M
	ux = U1
	goto iy
iz:
	uz = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < uz {
		goto cr
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = uA
	if uA != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cr:
	na = 0
	U2 = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[78])))
	es = Fn9802(m, a0, U3, aD, aa, na, na)
	a = m.M
	if es != 0 {
		goto iA
	}
	Pp = 0
	Pq = na
iB:
	qg = 0
	S = qg
	T = qg
	D = a0
	U = aD
	V = Pp
	W = aa
	X = qg
	Y = 59
	Z = Pq
	goto f
iA:
	U4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
	a = m.M
	uB = 0
	uC = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[1])))
	U6 = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[78])))
	U7 = m.Env.PyDict_SetItem(m, U5, U6, es)
	a = m.M
	if !(uB <= U7) {
		Pp = es
		Pq = uB
		goto iB
	}
	uD = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < uD {
		goto cs
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uE
	if uE != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
cs:
	uF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uF {
		goto ct
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = uG
	if uG != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ct:
	uH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < uH {
		goto cu
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = uI
	if uI != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cu:
	uJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < uJ {
		goto cv
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = uK
	if uK != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cv:
	U8 = m.G78
	U9 = *(*int32)(unsafe.Add(a, uint32(U8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U9
	aE = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aE == 0 {
		e = 71
		f = 1
		goto a
	}
	uL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < uL {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = uL + 1
iC:
	bo = Fn9797(m, aE)
	a = m.M
	if bo == 0 {
		ks = aE
		kt = aE
		ku = 0
		kv = 71
		goto M
	}
	uM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < uM {
		goto cw
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = uN
	if uN != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cw:
	uO = 0
	cQ = Fn9798(m, uO, bo)
	a = m.M
	if cQ != 0 {
		goto iD
	}
	ar = aE
	as = bo
	at = 71
	au = uO
h:
	qf = 0
	md = qf
	me = qf
	mf = qf
	mg = ar
	mh = as
	mi = at
	mj = au
ad:
	Po = 0
	i = md
	j = me
	k = mf
	l = mg
	n = Po
	o = mh
	p = Po
	q = mi
	r = mj
	goto b
iD:
	uP = 0
	nb = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[68])))
	Va = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[79])))
	Vb = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[90])))
	bY = Fn9799(m, cQ, bo, uQ, uQ, uP, Va, Vb)
	a = m.M
	if bY != 0 {
		goto iE
	}
	qb = aE
	qc = 0
	qd = uP
cx:
	qe = 0
	S = qe
	T = qe
	D = cQ
	U = qb
	V = qc
	W = bo
	X = qe
	Y = 71
	Z = qd
	goto f
iE:
	if bo == aE {
		goto iF
	}
	uR = 0
	Vc = m.G1
	Vd = m.Env.PyDict_SetItemString(m, bY, Vc+79663, aE)
	a = m.M
	if !(uR <= Vd) {
		qb = aE
		qc = bY
		qd = uR
		goto cx
	}
iF:
	uS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < uS {
		goto cy
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = uT
	if uT != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cy:
	nc = 0
	Ve = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[68])))
	et = Fn9802(m, cQ, Vf, bo, bY, nc, nc)
	a = m.M
	if et == 0 {
		k8 = 0
		S = k8
		T = k8
		D = cQ
		U = nc
		V = bY
		W = bo
		X = k8
		Y = 71
		Z = k8
		goto f
	}
	Vg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	uU = 0
	uV = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[1])))
	Vi = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[68])))
	Vj = m.Env.PyDict_SetItem(m, Vh, Vi, et)
	a = m.M
	if !(uU <= Vj) {
		qb = et
		qc = bY
		qd = uU
		goto cx
	}
	uW = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < uW {
		goto cz
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = uX
	if uX != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
cz:
	uY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < uY {
		goto cA
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = uZ
	if uZ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cA:
	u0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < u0 {
		goto cB
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = u1
	if u1 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cB:
	u2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < u2 {
		goto cC
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = u3
	if u3 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cC:
	nd = 0
	k9 = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[4])))
	u4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[91])))
	Vl = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[79])))
	Vm = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[92])))
	v = Fn9799(m, nd, Vk, u4, u4, nd, Vl, Vm)
	a = m.M
	if v == 0 {
		e = 75
		f = 1
		goto a
	}
	Vn = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[24])))
	cR = Fn9803(m, Vo)
	a = m.M
	if cR == 0 {
		Pm = nd
		goto cD
	}
	Vp = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[93])))
	Vq = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	u6 = *(*int32)(unsafe.Add(a, uint32(Vq)+72))
	if u6 == 0 {
		goto iG
	}
	Vr = m.T0[u6].(func(*base.Module, int32, int32) int32)(m, cR, u5)
	a = m.M
	gD = Vr
iH:
	if gD != 0 {
		goto iI
	}
	ne = 0
	L = cR
	N = ne
	O = ne
	P = v
	Q = ne
	R = 104
	goto e
G:
	Pn = 0
	ag = Pn
	ah = km
	ai = kn
	aj = ko
	ak = kp
	al = kq
	am = kr
	an = Pn
	goto i
d:
	km = G
	kn = 0
	ko = H
	kp = I
	kq = J
	kr = K
	goto G
y:
	G = 0
	H = fT
	I = fU
	J = fV
	K = fW
	goto d
q:
	fT = bT
	fU = bU
	fV = 0
	fW = bV
	goto y
cD:
	bT = Pm
	bU = v
	bV = 104
	goto q
iG:
	Vs = m.Env.PyObject_GetAttr(m, cR, u5)
	a = m.M
	gD = Vs
	goto iH
iI:
	u7 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < u7 {
		goto cE
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = u8
	if u8 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cE:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nf
	Vt = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Vu
	cS = Fn9801(m, gD, b+52, -2147483647, nf)
	a = m.M
	u9 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < u9 {
		goto cF
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = va
	if va != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
cF:
	if cS == 0 {
		Pm = nf
		goto cD
	}
	vb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < vb {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = vb + 1
iJ:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	Vv = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[95])))
	eu = m.Env.PyObject_VectorcallMethod(m, Vw, b+48, int32(-2147483647), ng)
	a = m.M
	Fn9766(m, cS)
	a = m.M
	vc = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < vc {
		goto cG
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = vd
	if vd != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cG:
	if eu == 0 {
		bT = ng
		bU = v
		bV = 114
		goto q
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Vy = m.G23
	Vz = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[96])))
	if Vx != Vy {
		goto iK
	}
	VA = m.Env.PyDict_SetItem(m, v, ve, eu)
	a = m.M
	vf = VA
iL:
	vg = 0
	if vg <= vf {
		goto iM
	}
	ks = eu
	kt = vg
	ku = v
	kv = 104
	goto M
iK:
	VB = m.Env.PyObject_SetItem(m, v, ve, eu)
	a = m.M
	vf = VB
	goto iL
iM:
	vh = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < vh {
		goto cH
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = vi
	if vi != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
cH:
	vj = 0
	hH = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[97])))
	VD = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[79])))
	VE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	VF = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[98])))
	ev = Fn9800(m, hH+837568, 2, VC, vj, VD, VE, VF)
	a = m.M
	if ev == 0 {
		bT = vj
		bU = v
		bV = 116
		goto q
	}
	VG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	ew = Fn9804(m, ev)
	a = m.M
	if ew == 0 {
		ks = ev
		kt = 0
		ku = v
		kv = 116
		goto M
	}
	vk = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < vk {
		goto cI
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = vl
	if vl != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
cI:
	VH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	VI = m.G23
	VJ = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[99])))
	if VH != VI {
		goto iN
	}
	VK = m.Env.PyDict_SetItem(m, v, vm, ew)
	a = m.M
	vn = VK
iO:
	vo = 0
	if vo <= vn {
		goto iP
	}
	ar = ew
	as = v
	at = 116
	au = vo
	goto h
iN:
	VL = m.Env.PyObject_SetItem(m, v, vm, ew)
	a = m.M
	vn = VL
	goto iO
iP:
	vp = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < vp {
		goto cJ
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = vq
	if vq != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
cJ:
	hI = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[100])))
	vr = 0
	VN = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[79])))
	VO = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[1])))
	VP = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[101])))
	ex = Fn9800(m, hI+837584, 1, VM, vr, VN, VO, VP)
	a = m.M
	if ex == vr {
		goto cK
	}
	VQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ex)
	a = m.M
	VR = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(VR)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(ex)+64)) = nh
	vs = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < vs {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(nh))) = vs + 1
iQ:
	vt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vt
	VS = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	ey = Fn9801(m, VT, b+52, -2147483647, vt)
	a = m.M
	vu = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < vu {
		goto cL
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = vv
	if vv != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cL:
	if ey == 0 {
		goto cK
	}
	VU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	VV = m.G23
	VW = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[104])))
	if VU != VV {
		goto iR
	}
	VX = m.Env.PyDict_SetItem(m, v, vw, ey)
	a = m.M
	vx = VX
iS:
	vy = 0
	if vy <= vx {
		goto iT
	}
	ar = ey
	as = v
	at = 124
	au = vy
	goto h
cK:
	hb = 0
	ag = hb
	ah = hb
	ai = hb
	aj = hb
	ak = v
	al = hb
	am = 124
	an = hb
	goto i
iR:
	VY = m.Env.PyObject_SetItem(m, v, vw, ey)
	a = m.M
	vx = VY
	goto iS
iT:
	vz = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < vz {
		goto cM
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = vA
	if vA != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
cM:
	cT = m.Env.PyDict_New(m)
	a = m.M
	if cT == 0 {
		bT = 0
		bU = v
		bV = 135
		goto q
	}
	vB = 0
	vC = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[105])))
	V0 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[82])))
	V1 = m.Env.PyDict_SetItem(m, cT, VZ, V0)
	a = m.M
	if V1 < vB {
		Pl = vB
		goto cN
	}
	ni = 0
	hJ = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[106])))
	V3 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[79])))
	V4 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[1])))
	V5 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[107])))
	ez = Fn9800(m, hJ+837600, 1, V2, ni, V3, V4, V5)
	a = m.M
	if ez == ni {
		Pl = ni
		goto cN
	}
	V6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+76)) = cT
	hK = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = hK + 1
	if hK == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = hK
	if hK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
ae:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nj
	V7 = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	eA = Fn9801(m, V8, b+52, -2147483647, nj)
	a = m.M
	vD = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < vD {
		goto cO
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = vE
	if vE != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cO:
	if eA != 0 {
		goto iU
	}
	bT = nj
	bU = v
	bV = 135
	goto q
cN:
	kl = 0
	S = kl
	T = kl
	D = cT
	U = Pl
	V = kl
	W = v
	X = kl
	Y = 135
	Z = kl
	goto f
iU:
	V9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Wa = m.G23
	Wb = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[108])))
	if V9 != Wa {
		goto iV
	}
	Wc = m.Env.PyDict_SetItem(m, v, vF, eA)
	a = m.M
	vG = Wc
iW:
	vH = 0
	if vH <= vG {
		goto iX
	}
	ar = eA
	as = v
	at = 135
	au = vH
	goto h
iV:
	Wd = m.Env.PyObject_SetItem(m, v, vF, eA)
	a = m.M
	vG = Wd
	goto iW
iX:
	vI = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < vI {
		goto cP
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = vJ
	if vJ != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
cP:
	vK = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[4])))
	Wf = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[91])))
	nk = 0
	Wg = m.G10
	eB = Fn9802(m, Wg, Wf, We, v, nk, nk)
	a = m.M
	if eB == 0 {
		bT = nk
		bU = v
		bV = 75
		goto q
	}
	Wh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eB)
	a = m.M
	vL = 0
	vM = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[1])))
	Wj = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[91])))
	Wk = m.Env.PyDict_SetItem(m, Wi, Wj, eB)
	a = m.M
	if !(vL <= Wk) {
		ar = eB
		as = v
		at = 75
		au = vL
		goto h
	}
	vN = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < vN {
		goto cQ
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = vO
	if vO != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
cQ:
	vP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vP {
		goto cR
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = vQ
	if vQ != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cR:
	Wl = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[25])))
	cU = Fn9803(m, Wm)
	a = m.M
	if cU == 0 {
		e = 140
		f = 1
		goto a
	}
	Wn = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[109])))
	Wo = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	vS = *(*int32)(unsafe.Add(a, uint32(Wo)+72))
	if vS == 0 {
		goto iY
	}
	Wp = m.T0[vS].(func(*base.Module, int32, int32) int32)(m, cU, vR)
	a = m.M
	eC = Wp
iZ:
	if eC != 0 {
		goto i0
	}
	bT = 0
	bU = cU
	bV = 140
	goto q
iY:
	Wq = m.Env.PyObject_GetAttr(m, cU, vR)
	a = m.M
	eC = Wq
	goto iZ
i0:
	vT = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < vT {
		goto cS
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = vU
	if vU != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eC
	aF = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aF != 0 {
		goto i1
	}
	z0 = eC
	z1 = 140
	z2 = 0
i2:
	cF = 0
	cG = z0
	cH = z1
	cI = z2
x:
	O2 = 0
	O3 = cF
	O4 = O2
	O5 = O2
	O6 = cG
	O7 = cH
	O8 = cI
i3:
	l4 = O3
	l5 = O4
	l6 = O5
	l7 = O6
	l8 = 0
	l9 = O7
	ma = O8
af:
	Pj = 0
	i = l4
	j = l5
	k = l6
	l = l7
	n = Pj
	o = Pj
	p = l8
	q = l9
	r = ma
	goto b
H:
	kk = 0
	i = kk
	j = kk
	k = kk
	l = kg
	n = kk
	o = kh
	p = ki
	q = kj
	r = kk
	goto b
E:
	mc = 0
	i = mc
	j = mc
	k = mc
	l = bC
	n = bi
	o = ha
	p = a6
	q = la
	r = mc
	goto b
g:
	Pk = 0
	bc = Pk
	bd = ac
	be = ad
	bf = ae
	bg = af
	bh = Pk
	goto p
r:
	ac = bR
	ad = 0
	ae = d
	af = bS
	goto g
N:
	kg = bj
	kh = mb
	ki = d
	kj = 146
	goto H
ag:
	kf = 0
	i = kf
	j = kf
	k = kf
	l = p8
	n = kf
	o = p9
	p = d
	q = qa
	r = kf
	goto b
n:
	p7 = 0
	l4 = p7
	l5 = p7
	l6 = p7
	l7 = a1
	l8 = d
	l9 = a2
	ma = a3
	goto af
O:
	kg = bk
	kh = l3
	ki = d
	kj = 214
	goto H
cT:
	l2 = 0
	S = l2
	T = l2
	D = cW
	U = Ph
	V = l2
	W = Pi
	X = d
	Y = 218
	Z = l2
	goto f
cU:
	l1 = 0
	av = l1
	aw = l1
	ax = l1
	ay = cX
	az = d
	aA = 227
	aB = l1
	goto k
cV:
	ke = 0
	S = ke
	T = ke
	D = cY
	U = Pg
	V = ke
	W = ke
	X = d
	Y = 231
	Z = ke
	goto f
ah:
	Pf = 0
	ac = Pf
	ad = Pf
	ae = d
	af = p6
	goto g
cW:
	kd = 0
	ag = kd
	ah = kd
	ai = kd
	aj = kd
	ak = cZ
	al = d
	am = 235
	an = kd
	goto i
cX:
	p6 = 239
	goto ah
cY:
	fT = c2
	fU = c1
	fV = d
	fW = xA
	goto y
cZ:
	lZ = 0
	bc = lZ
	bd = lZ
	be = lZ
	bf = d
	bg = 279
	bh = lZ
	goto p
s:
	Pe = 0
	md = Pe
	me = E
	mf = Pe
	mg = B
	mh = s
	mi = bP
	mj = bQ
	goto ad
ai:
	lY = 0
	i = lY
	j = E
	k = lY
	l = B
	n = lY
	o = s
	p = b3
	q = 324
	r = lY
	goto b
c0:
	mk = E
	ml = Pb
	mm = B
	mn = Pc
	mo = s
	mp = 0
	mq = Pd
	goto aa
c1:
	p5 = 0
	S = E
	T = p5
	D = db
	U = B
	V = p5
	W = s
	X = p5
	Y = 340
	Z = Pa
	goto f
c2:
	bP = nM
	bQ = 0
	goto s
c3:
	lX = 0
	i = lX
	j = E
	k = lX
	l = B
	n = dc
	o = s
	p = lX
	q = nM
	r = lX
	goto b
c4:
	p4 = 0
	S = E
	T = p4
	D = dd
	U = B
	V = p4
	W = s
	X = p4
	Y = 354
	Z = O9
	goto f
c5:
	bP = 365
	bQ = 0
	goto s
i4:
	z3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < z3 {
		goto c6
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = z4
	if z4 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eX
	aH = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aH != 0 {
		goto i5
	}
	nO = 0
	cJ = nO
	cK = eX
	cL = nO
	cM = 373
	cN = nO
	goto C
i1:
	vV = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < vV {
		goto c7
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = vW
	if vW != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
c7:
	vX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < vX {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = vX + 1
i6:
	a6 = Fn9797(m, aF)
	a = m.M
	if a6 == 0 {
		gE = 0
		i = gE
		j = gE
		k = gE
		l = aF
		n = gE
		o = aF
		p = gE
		q = 140
		r = gE
		goto b
	}
	vY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < vY {
		goto c8
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = vZ
	if vZ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
c8:
	v0 = 0
	bC = Fn9798(m, v0, a6)
	a = m.M
	if bC == 0 {
		fT = v0
		fU = aF
		fV = a6
		fW = 140
		goto y
	}
	la = 140
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[110])))
	nl = 0
	Wr = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[79])))
	bi = Fn9799(m, bC, a6, v2, v2, nl, Wr, nl)
	a = m.M
	if bi == nl {
		kg = bC
		kh = aF
		ki = a6
		kj = la
		goto H
	}
	if a6 == aF {
		goto i7
	}
	Ws = m.G1
	Wt = m.Env.PyDict_SetItemString(m, bi, Ws+79663, aF)
	a = m.M
	if Wt < 0 {
		ha = aF
		goto E
	}
i7:
	v3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < v3 {
		goto c9
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = v4
	if v4 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
c9:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 == 0 {
		hL = 0
		i = hL
		j = hL
		k = hL
		l = bC
		n = bi
		o = hL
		p = a6
		q = la
		r = hL
		goto b
	}
	v5 = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[111])))
	Wv = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[82])))
	Ww = m.Env.PyDict_SetItem(m, a7, Wu, Wv)
	a = m.M
	if Ww < 0 {
		ha = a7
		goto E
	}
	v6 = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[112])))
	Wy = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[82])))
	Wz = m.Env.PyDict_SetItem(m, a7, Wx, Wy)
	a = m.M
	if Wz < 0 {
		ha = a7
		goto E
	}
	v7 = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[113])))
	WB = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[82])))
	WC = m.Env.PyDict_SetItem(m, a7, WA, WB)
	a = m.M
	if WC < 0 {
		ha = a7
		goto E
	}
	WD = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	WE = m.G23
	WF = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[114])))
	if WD != WE {
		goto i8
	}
	WG = m.Env.PyDict_SetItem(m, bi, v8, a7)
	a = m.M
	v9 = WG
i9:
	if v9 < 0 {
		ha = a7
		goto E
	}
	wa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < wa {
		goto da
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = wb
	if wb != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
da:
	lb = 0
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[110])))
	eD = Fn9802(m, bC, WJ, a6, bi, lb, lb)
	a = m.M
	if eD == lb {
		ha = lb
		goto E
	}
	WK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eD)
	a = m.M
	wc = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[1])))
	WM = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[110])))
	WN = m.Env.PyDict_SetItem(m, WL, WM, eD)
	a = m.M
	if 0 <= WN {
		goto ja
	}
	lc = 0
	i = lc
	j = lc
	k = lc
	l = bC
	n = bi
	o = eD
	p = a6
	q = la
	r = lc
	goto b
i8:
	WH = m.Env.PyObject_SetItem(m, bi, v8, a7)
	a = m.M
	v9 = WH
	goto i9
ja:
	wd = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < wd {
		goto db
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = we
	if we != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
db:
	wf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < wf {
		goto dc
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = wg
	if wg != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dc:
	wh = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < wh {
		goto dd
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = wi
	if wi != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dd:
	wj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < wj {
		goto de
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = wk
	if wk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
de:
	nm = 0
	ld = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[4])))
	wl = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[115])))
	WP = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[79])))
	WQ = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[116])))
	d = Fn9799(m, nm, WO, wl, wl, nm, WP, WQ)
	a = m.M
	if d == 0 {
		e = 146
		f = 1
		goto a
	}
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		bR = nm
		bS = 146
		goto r
	}
	wm = 0
	wn = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[89])))
	WS = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[82])))
	WT = m.Env.PyDict_SetItem(m, bj, WR, WS)
	a = m.M
	if WT < wm {
		mb = wm
		goto N
	}
	wo = 0
	wp = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[117])))
	WV = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[82])))
	WW = m.Env.PyDict_SetItem(m, bj, WU, WV)
	a = m.M
	if WW < wo {
		mb = wo
		goto N
	}
	wq = 0
	wr = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[118])))
	WY = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[82])))
	WZ = m.Env.PyDict_SetItem(m, bj, WX, WY)
	a = m.M
	if WZ < wq {
		mb = wq
		goto N
	}
	ws = 0
	wt = m.G1
	W0 = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[119])))
	W1 = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[120])))
	W2 = m.Env.PyDict_SetItem(m, bj, W0, W1)
	a = m.M
	if W2 < ws {
		mb = ws
		goto N
	}
	W3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W4 = m.G23
	W5 = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[114])))
	if W3 != W4 {
		goto jb
	}
	W6 = m.Env.PyDict_SetItem(m, d, wu, bj)
	a = m.M
	wv = W6
jc:
	ww = 0
	if ww <= wv {
		goto jd
	}
	p8 = bj
	p9 = ww
	qa = 146
	goto ag
jb:
	W7 = m.Env.PyObject_SetItem(m, d, wu, bj)
	a = m.M
	wv = W7
	goto jc
jd:
	wx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < wx {
		goto df
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = wy
	if wy != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
df:
	W8 = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[22])))
	cV = Fn9803(m, W9)
	a = m.M
	if cV == 0 {
		bR = 0
		bS = 187
		goto r
	}
	Xa = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[121])))
	Xb = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	wA = *(*int32)(unsafe.Add(a, uint32(Xb)+72))
	if wA == 0 {
		goto je
	}
	Xc = m.T0[wA].(func(*base.Module, int32, int32) int32)(m, cV, wz)
	a = m.M
	gF = Xc
jf:
	if gF != 0 {
		goto jg
	}
	fT = 0
	fU = cV
	fV = d
	fW = 187
	goto y
je:
	Xd = m.Env.PyObject_GetAttr(m, cV, wz)
	a = m.M
	gF = Xd
	goto jf
jg:
	wB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < wB {
		goto dg
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = wC
	if wC != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dg:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nn
	Xe = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Xf
	eE = Fn9801(m, gF, b+52, -2147483647, nn)
	a = m.M
	wD = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < wD {
		goto dh
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = wE
	if wE != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
dh:
	if eE == 0 {
		bR = nn
		bS = 187
		goto r
	}
	Xg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Xh = m.G23
	Xi = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[123])))
	if Xg != Xh {
		goto jh
	}
	Xj = m.Env.PyDict_SetItem(m, d, wF, eE)
	a = m.M
	wG = Xj
ji:
	wH = 0
	if wH <= wG {
		goto jj
	}
	a1 = eE
	a2 = 187
	a3 = wH
	goto n
jh:
	Xk = m.Env.PyObject_SetItem(m, d, wF, eE)
	a = m.M
	wG = Xk
	goto ji
jj:
	wI = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < wI {
		goto di
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = wJ
	if wJ != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
di:
	Xl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Xm = m.G23
	Xn = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[119])))
	if Xl != Xm {
		goto jk
	}
	Xo = m.G5
	Xp = m.Env.PyDict_SetItem(m, d, wK, Xo)
	a = m.M
	wL = Xp
jl:
	no = 0
	if no <= wL {
		goto jm
	}
	bR = no
	bS = 212
	goto r
jk:
	Xq = m.G5
	Xr = m.Env.PyObject_SetItem(m, d, wK, Xq)
	a = m.M
	wL = Xr
	goto jl
jm:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		bR = no
		bS = 214
		goto r
	}
	wM = 0
	wN = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[89])))
	Xt = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[82])))
	Xu = m.Env.PyDict_SetItem(m, bk, Xs, Xt)
	a = m.M
	if Xu < wM {
		l3 = wM
		goto O
	}
	wO = 0
	wP = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[117])))
	Xw = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[82])))
	Xx = m.Env.PyDict_SetItem(m, bk, Xv, Xw)
	a = m.M
	if Xx < wO {
		l3 = wO
		goto O
	}
	wQ = 0
	wR = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[118])))
	Xz = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[82])))
	XA = m.Env.PyDict_SetItem(m, bk, Xy, Xz)
	a = m.M
	if XA < wQ {
		l3 = wQ
		goto O
	}
	wS = 0
	wT = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[81])))
	XC = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[124])))
	XD = m.Env.PyDict_SetItem(m, bk, XB, XC)
	a = m.M
	if XD < wS {
		l3 = wS
		goto O
	}
	np = 0
	hM = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[125])))
	XF = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[79])))
	XG = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[1])))
	XH = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[126])))
	bZ = Fn9800(m, hM+837616, np, XE, np, XF, XG, XH)
	a = m.M
	if bZ == 0 {
		p8 = bk
		p9 = np
		qa = 214
		goto ag
	}
	XI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = bk
	hN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = hN + 1
	if hN == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = hN
	if hN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aj:
	XJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	XK = m.G23
	XL = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[127])))
	if XJ != XK {
		goto jn
	}
	XM = m.Env.PyDict_SetItem(m, d, wU, bZ)
	a = m.M
	wV = XM
jo:
	wW = 0
	if wW <= wV {
		goto jp
	}
	wX = 0
	qh = bZ
	qi = wW
	qj = wX
	qk = wX
	ql = d
	qm = 214
	goto cn
jn:
	XN = m.Env.PyObject_SetItem(m, d, wU, bZ)
	a = m.M
	wV = XN
	goto jo
jp:
	wY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < wY {
		goto dj
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = wZ
	if wZ != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dj:
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW == 0 {
		bR = 0
		bS = 218
		goto r
	}
	w0 = 0
	w1 = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[81])))
	XP = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[36])))
	XQ = m.Env.PyDict_SetItem(m, cW, XO, XP)
	a = m.M
	if !(w0 <= XQ) {
		Ph = w0
		Pi = 0
		goto cT
	}
	nq = 0
	hO = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[128])))
	XS = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[79])))
	XT = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	XU = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[129])))
	b0 = Fn9800(m, hO+837632, nq, XR, nq, XS, XT, XU)
	a = m.M
	if b0 == 0 {
		Ph = 0
		Pi = nq
		goto cT
	}
	XV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = cW
	hP = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hP + 1
	if hP == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hP
	if hP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ak:
	XW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	XX = m.G23
	XY = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(XY)+uint32(_consts[130])))
	if XW != XX {
		goto jq
	}
	XZ = m.Env.PyDict_SetItem(m, d, w2, b0)
	a = m.M
	w3 = XZ
jr:
	w4 = 0
	if w4 <= w3 {
		goto js
	}
	a1 = b0
	a2 = 218
	a3 = w4
	goto n
jq:
	X0 = m.Env.PyObject_SetItem(m, d, w2, b0)
	a = m.M
	w3 = X0
	goto jr
js:
	w5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < w5 {
		goto dk
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = w6
	if w6 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
dk:
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		bR = 0
		bS = 227
		goto r
	}
	w7 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[81])))
	X2 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[82])))
	X3 = m.Env.PyDict_SetItem(m, cX, X1, X2)
	a = m.M
	if X3 < 0 {
		goto cU
	}
	hQ = m.G1
	nr = 0
	X4 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[131])))
	X5 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[79])))
	X6 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[1])))
	X7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[132])))
	eF = Fn9800(m, hQ+837648, nr, X4, nr, X5, X6, X7)
	a = m.M
	if eF == nr {
		goto cU
	}
	X8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+76)) = cX
	hR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hR + 1
	if hR == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hR
	if hR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
al:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ns
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eF
	eG = Fn9801(m, Ya, b+52, -2147483647, ns)
	a = m.M
	w8 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < w8 {
		goto dl
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = w9
	if w9 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dl:
	if eG == 0 {
		bR = ns
		bS = 227
		goto r
	}
	Yb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Yc = m.G23
	Yd = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[111])))
	if Yb != Yc {
		goto jt
	}
	Ye = m.Env.PyDict_SetItem(m, d, xa, eG)
	a = m.M
	xb = Ye
ju:
	xc = 0
	if xc <= xb {
		goto jv
	}
	a1 = eG
	a2 = 227
	a3 = xc
	goto n
jt:
	Yf = m.Env.PyObject_SetItem(m, d, xa, eG)
	a = m.M
	xb = Yf
	goto ju
jv:
	xd = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < xd {
		goto dm
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = xe
	if xe != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dm:
	cY = m.Env.PyDict_New(m)
	a = m.M
	if cY == 0 {
		bR = 0
		bS = 231
		goto r
	}
	xf = 0
	xg = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[81])))
	Yh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[82])))
	Yi = m.Env.PyDict_SetItem(m, cY, Yg, Yh)
	a = m.M
	if Yi < xf {
		Pg = xf
		goto cV
	}
	le = 0
	hS = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[133])))
	Yk = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[79])))
	Yl = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	Ym = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[134])))
	eH = Fn9800(m, hS+837664, le, Yj, le, Yk, Yl, Ym)
	a = m.M
	if eH == le {
		Pg = le
		goto cV
	}
	Yn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+76)) = cY
	hT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hT + 1
	if hT == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hT
	if hT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
am:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nt
	Yo = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eH
	eI = Fn9801(m, Yp, b+52, -2147483647, nt)
	a = m.M
	xh = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < xh {
		goto dn
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = xi
	if xi != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dn:
	if eI == 0 {
		bR = nt
		bS = 231
		goto r
	}
	Yq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Yr = m.G23
	Ys = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[112])))
	if Yq != Yr {
		goto jw
	}
	Yt = m.Env.PyDict_SetItem(m, d, xj, eI)
	a = m.M
	xk = Yt
jx:
	xl = 0
	if xl <= xk {
		goto jy
	}
	a1 = eI
	a2 = 231
	a3 = xl
	goto n
jw:
	Yu = m.Env.PyObject_SetItem(m, d, xj, eI)
	a = m.M
	xk = Yu
	goto jx
jy:
	xm = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < xm {
		goto do
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = xn
	if xn != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
do:
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		p6 = 235
		goto ah
	}
	xo = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[81])))
	Yw = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[135])))
	Yx = m.Env.PyDict_SetItem(m, cZ, Yv, Yw)
	a = m.M
	if Yx < 0 {
		goto cW
	}
	hU = m.G1
	nu = 0
	Yy = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[136])))
	Yz = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[79])))
	YA = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[1])))
	YB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[137])))
	eJ = Fn9800(m, hU+837680, nu, Yy, nu, Yz, YA, YB)
	a = m.M
	if eJ == nu {
		goto cW
	}
	YC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+76)) = cZ
	hV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hV + 1
	if hV == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hV
	if hV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
an:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nv
	YD = m.G1
	YE = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	eK = Fn9801(m, YE, b+52, -2147483647, nv)
	a = m.M
	xp = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < xp {
		goto dp
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = xq
	if xq != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
dp:
	if eK == 0 {
		ac = 0
		ad = nv
		ae = d
		af = 235
		goto g
	}
	YF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	YG = m.G23
	YH = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[113])))
	if YF != YG {
		goto jz
	}
	YI = m.Env.PyDict_SetItem(m, d, xr, eK)
	a = m.M
	xs = YI
jA:
	xt = 0
	if xt <= xs {
		goto jB
	}
	a1 = eK
	a2 = 235
	a3 = xt
	goto n
jz:
	YJ = m.Env.PyObject_SetItem(m, d, xr, eK)
	a = m.M
	xs = YJ
	goto jA
jB:
	xu = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < xu {
		goto dq
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = xv
	if xv != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
dq:
	YK = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[16])))
	c0 = Fn9803(m, YL)
	a = m.M
	if c0 == 0 {
		goto cX
	}
	YM = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[138])))
	YN = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	xx = *(*int32)(unsafe.Add(a, uint32(YN)+72))
	if xx == 0 {
		goto jC
	}
	YO = m.T0[xx].(func(*base.Module, int32, int32) int32)(m, c0, xw)
	a = m.M
	c1 = YO
jD:
	if c1 != 0 {
		goto jE
	}
	lf = 0
	av = lf
	aw = lf
	ax = lf
	ay = c0
	az = d
	aA = 239
	aB = lf
	goto k
jC:
	YP = m.Env.PyObject_GetAttr(m, c0, xw)
	a = m.M
	c1 = YP
	goto jD
jE:
	xy = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < xy {
		goto dr
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = xz
	if xz != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dr:
	xA = 239
	c2 = m.Env.PyDict_New(m)
	a = m.M
	if c2 == 0 {
		fT = 0
		fU = c1
		fV = d
		fW = xA
		goto y
	}
	xB = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[81])))
	YR = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[110])))
	YS = m.Env.PyDict_SetItem(m, c2, YQ, YR)
	a = m.M
	if YS < 0 {
		goto cY
	}
	hW = m.G1
	nw = 0
	YT = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[139])))
	YU = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[79])))
	YV = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[1])))
	YW = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[140])))
	eL = Fn9800(m, hW+837696, nw, YT, nw, YU, YV, YW)
	a = m.M
	if eL == nw {
		goto cY
	}
	YX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+76)) = c2
	hX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hX + 1
	if hX == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hX
	if hX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ao:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = Fn9801(m, c1, b+52, -2147483647, xC)
	a = m.M
	xD = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < xD {
		goto ds
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = xE
	if xE != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ds:
	xF = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < xF {
		goto dt
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = xG
	if xG != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
dt:
	if eM == 0 {
		goto cX
	}
	YY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	YZ = m.G23
	Y0 = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[141])))
	if YY != YZ {
		goto jF
	}
	Y1 = m.Env.PyDict_SetItem(m, d, xH, eM)
	a = m.M
	xI = Y1
jG:
	xJ = 0
	if xJ <= xI {
		goto jH
	}
	a1 = eM
	a2 = 239
	a3 = xJ
	goto n
jF:
	Y2 = m.Env.PyObject_SetItem(m, d, xH, eM)
	a = m.M
	xI = Y2
	goto jG
jH:
	xK = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < xK {
		goto du
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = xL
	if xL != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
du:
	nx = 0
	hY = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[142])))
	Y4 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[79])))
	Y5 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[1])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[143])))
	c3 = Fn9800(m, hY+837712, nx, Y3, nx, Y4, Y5, Y6)
	a = m.M
	if c3 == 0 {
		ac = 0
		ad = nx
		ae = d
		af = 251
		goto g
	}
	Y7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	Y8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y9 = m.G23
	Za = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[144])))
	if Y8 != Y9 {
		goto jI
	}
	Zb = m.Env.PyDict_SetItem(m, d, xM, c3)
	a = m.M
	xN = Zb
jJ:
	xO = 0
	if xO <= xN {
		goto jK
	}
	a1 = c3
	a2 = 251
	a3 = xO
	goto n
jI:
	Zc = m.Env.PyObject_SetItem(m, d, xM, c3)
	a = m.M
	xN = Zc
	goto jJ
jK:
	xP = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < xP {
		goto dv
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = xQ
	if xQ != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dv:
	ny = 0
	hZ = m.G1
	Zd = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[145])))
	Ze = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[79])))
	Zf = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[1])))
	Zg = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[146])))
	c4 = Fn9800(m, hZ+837728, ny, Zd, ny, Ze, Zf, Zg)
	a = m.M
	if c4 == 0 {
		ac = 0
		ad = ny
		ae = d
		af = 255
		goto g
	}
	Zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	Zi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Zj = m.G23
	Zk = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[147])))
	if Zi != Zj {
		goto jL
	}
	Zl = m.Env.PyDict_SetItem(m, d, xR, c4)
	a = m.M
	xS = Zl
jM:
	xT = 0
	if xT <= xS {
		goto jN
	}
	a1 = c4
	a2 = 255
	a3 = xT
	goto n
jL:
	Zm = m.Env.PyObject_SetItem(m, d, xR, c4)
	a = m.M
	xS = Zm
	goto jM
jN:
	xU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < xU {
		goto dw
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = xV
	if xV != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
dw:
	h0 = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[148])))
	xW = 0
	Zo = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[79])))
	Zp = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	Zq = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[149])))
	gG = Fn9800(m, h0+837744, 1, Zn, xW, Zo, Zp, Zq)
	a = m.M
	if gG == xW {
		goto cZ
	}
	Zr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gG
	xX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xX
	Zs = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[103])))
	eN = Fn9801(m, Zt, b+52, -2147483647, xX)
	a = m.M
	xY = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < xY {
		goto dx
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = xZ
	if xZ != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
dx:
	if eN == 0 {
		goto cZ
	}
	Zu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Zv = m.G23
	Zw = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[150])))
	if Zu != Zv {
		goto jO
	}
	Zx = m.Env.PyDict_SetItem(m, d, x0, eN)
	a = m.M
	x1 = Zx
jP:
	x2 = 0
	if x2 <= x1 {
		goto jQ
	}
	a1 = eN
	a2 = 279
	a3 = x2
	goto n
jO:
	Zy = m.Env.PyObject_SetItem(m, d, x0, eN)
	a = m.M
	x1 = Zy
	goto jP
jQ:
	x3 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < x3 {
		goto dy
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = x4
	if x4 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
dy:
	nz = 0
	h1 = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[151])))
	ZA = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[79])))
	ZB = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[1])))
	ZC = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[152])))
	c5 = Fn9800(m, h1+837760, nz, Zz, nz, ZA, ZB, ZC)
	a = m.M
	if c5 == 0 {
		ac = 0
		ad = nz
		ae = d
		af = 295
		goto g
	}
	ZD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	ZE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZF = m.G23
	ZG = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[153])))
	if ZE != ZF {
		goto jR
	}
	ZH = m.Env.PyDict_SetItem(m, d, x5, c5)
	a = m.M
	x6 = ZH
jS:
	x7 = 0
	if x7 <= x6 {
		goto jT
	}
	a1 = c5
	a2 = 295
	a3 = x7
	goto n
jR:
	ZI = m.Env.PyObject_SetItem(m, d, x5, c5)
	a = m.M
	x6 = ZI
	goto jS
jT:
	x8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < x8 {
		goto dz
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = x9
	if x9 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
dz:
	nA = 0
	h2 = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[154])))
	ZK = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[79])))
	ZL = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[1])))
	ZM = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[155])))
	c6 = Fn9800(m, h2+837776, nA, ZJ, nA, ZK, ZL, ZM)
	a = m.M
	if c6 == 0 {
		ac = 0
		ad = nA
		ae = d
		af = 298
		goto g
	}
	ZN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	ZO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZP = m.G23
	ZQ = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[156])))
	if ZO != ZP {
		goto jU
	}
	ZR = m.Env.PyDict_SetItem(m, d, ya, c6)
	a = m.M
	yb = ZR
jV:
	yc = 0
	if yc <= yb {
		goto jW
	}
	a1 = c6
	a2 = 298
	a3 = yc
	goto n
jU:
	ZS = m.Env.PyObject_SetItem(m, d, ya, c6)
	a = m.M
	yb = ZS
	goto jV
jW:
	yd = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < yd {
		goto dA
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ye
	if ye != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
dA:
	nB = 0
	h3 = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[157])))
	ZU = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[79])))
	ZV = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[1])))
	ZW = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[158])))
	c7 = Fn9800(m, h3+837792, nB, ZT, nB, ZU, ZV, ZW)
	a = m.M
	if c7 == 0 {
		ac = 0
		ad = nB
		ae = d
		af = 301
		goto g
	}
	ZX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	ZY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZZ = m.G23
	Z0 = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[159])))
	if ZY != ZZ {
		goto jX
	}
	Z1 = m.Env.PyDict_SetItem(m, d, yf, c7)
	a = m.M
	yg = Z1
jY:
	yh = 0
	if yh <= yg {
		goto jZ
	}
	a1 = c7
	a2 = 301
	a3 = yh
	goto n
jX:
	Z2 = m.Env.PyObject_SetItem(m, d, yf, c7)
	a = m.M
	yg = Z2
	goto jY
jZ:
	yi = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < yi {
		goto dB
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = yj
	if yj != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
dB:
	nC = 0
	h4 = m.G1
	Z3 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[160])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[79])))
	Z5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[1])))
	Z6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[161])))
	c8 = Fn9800(m, h4+837808, nC, Z3, nC, Z4, Z5, Z6)
	a = m.M
	if c8 == 0 {
		ac = 0
		ad = nC
		ae = d
		af = 304
		goto g
	}
	Z7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	Z8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z9 = m.G23
	aaa = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(aaa)+uint32(_consts[162])))
	if Z8 != Z9 {
		goto j0
	}
	aab = m.Env.PyDict_SetItem(m, d, yk, c8)
	a = m.M
	yl = aab
j1:
	ym = 0
	if ym <= yl {
		goto j2
	}
	a1 = c8
	a2 = 304
	a3 = ym
	goto n
j0:
	aac = m.Env.PyObject_SetItem(m, d, yk, c8)
	a = m.M
	yl = aac
	goto j1
j2:
	yn = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < yn {
		goto dC
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = yo
	if yo != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
dC:
	nD = 0
	h5 = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[163])))
	aae = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[79])))
	aaf = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[1])))
	aag = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[164])))
	c9 = Fn9800(m, h5+837824, nD, aad, nD, aae, aaf, aag)
	a = m.M
	if c9 == 0 {
		ac = 0
		ad = nD
		ae = d
		af = 307
		goto g
	}
	aah = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	aai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaj = m.G23
	aak = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[165])))
	if aai != aaj {
		goto j3
	}
	aal = m.Env.PyDict_SetItem(m, d, yp, c9)
	a = m.M
	yq = aal
j4:
	yr = 0
	if yr <= yq {
		goto j5
	}
	a1 = c9
	a2 = 307
	a3 = yr
	goto n
j3:
	aam = m.Env.PyObject_SetItem(m, d, yp, c9)
	a = m.M
	yq = aam
	goto j4
j5:
	ys = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ys {
		goto dD
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = yt
	if yt != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dD:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		p6 = 313
		goto ah
	}
	yu = 0
	yv = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[81])))
	aao = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[166])))
	aap = m.Env.PyDict_SetItem(m, b1, aan, aao)
	a = m.M
	if !(yu <= aap) {
		kg = b1
		kh = yu
		ki = d
		kj = 313
		goto H
	}
	nE = 0
	h6 = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[167])))
	aar = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[79])))
	aas = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[1])))
	aat = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[168])))
	b2 = Fn9800(m, h6+837840, nE, aaq, nE, aar, aas, aat)
	a = m.M
	if b2 == 0 {
		p8 = b1
		p9 = nE
		qa = 313
		goto ag
	}
	aau = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = b1
	h7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h7 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = h7 + 1
	if h7 == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = h7
	if h7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ap:
	aav = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaw = m.G23
	aax = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[169])))
	if aav != aaw {
		goto j6
	}
	aay = m.Env.PyDict_SetItem(m, d, yw, b2)
	a = m.M
	yx = aay
j7:
	yy = 0
	if yy <= yx {
		goto j8
	}
	ac = b2
	ad = yy
	ae = d
	af = 313
	goto g
j6:
	aaz = m.Env.PyObject_SetItem(m, d, yw, b2)
	a = m.M
	yx = aaz
	goto j7
j8:
	yz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < yz {
		goto dE
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = yA
	if yA != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
dE:
	yB = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[4])))
	aaB = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[115])))
	aaC = m.G10
	yC = 0
	eO = Fn9802(m, aaC, aaB, aaA, d, yC, yC)
	a = m.M
	if eO != 0 {
		goto j9
	}
	yD = 0
	yF = yD
	yG = yD
ka:
	yH = 0
	bc = yH
	bd = yF
	be = yG
	bf = d
	bg = 146
	bh = yH
	goto p
kb:
	yI = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < yI {
		goto dF
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = yJ
	if yJ != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
dF:
	yK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < yK {
		goto dG
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = yL
	if yL != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
dG:
	aaH = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aaH
	aG = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aG != 0 {
		goto kc
	}
	e = 317
	f = 1
	goto a
j9:
	aaD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eO)
	a = m.M
	nF = 0
	yE = m.G1
	aaE = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[1])))
	aaF = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[115])))
	aaG = m.Env.PyDict_SetItem(m, aaE, aaF, eO)
	a = m.M
	if nF <= aaG {
		goto kb
	}
	yF = eO
	yG = nF
	goto ka
kc:
	yM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < yM {
		goto kd
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = yM + 1
kd:
	B = Fn9797(m, aG)
	a = m.M
	if B == 0 {
		ac = aG
		ad = nF
		ae = aG
		af = 317
		goto g
	}
	yN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < yN {
		goto dH
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = yO
	if yO != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dH:
	yP = 0
	E = Fn9798(m, yP, B)
	a = m.M
	if E == 0 {
		kg = B
		kh = yP
		ki = aG
		kj = 317
		goto H
	}
	nG = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[170])))
	aaI = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[79])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[171])))
	s = Fn9799(m, E, B, yQ, yQ, 0, aaI, aaJ)
	a = m.M
	if s == 0 {
		nH = 0
		l4 = nH
		l5 = E
		l6 = nH
		l7 = B
		l8 = aG
		l9 = 317
		ma = nH
		goto af
	}
	if B == aG {
		goto dI
	}
	aaK = m.G1
	aaL = m.Env.PyDict_SetItemString(m, s, aaK+79663, aG)
	a = m.M
	if 0 <= aaL {
		goto dI
	}
	ze = aG
	zf = 317
	zg = 0
ke:
	nL = 0
	i = nL
	j = E
	k = nL
	l = B
	n = nL
	o = s
	p = ze
	q = zf
	r = zg
	goto b
kf:
	zh = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < zh {
		goto dJ
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = zi
	if zi != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dJ:
	nM = 347
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		goto c2
	}
	zj = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[81])))
	abu = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[172])))
	abv = m.Env.PyDict_SetItem(m, dc, abt, abu)
	a = m.M
	if abv < 0 {
		goto c3
	}
	id = m.G1
	nN = 0
	abw = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[173])))
	abx = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[79])))
	aby = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[1])))
	abz = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[174])))
	eP = Fn9800(m, id+837904, nN, abw, nN, abx, aby, abz)
	a = m.M
	if eP == nN {
		goto c3
	}
	abA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+76)) = dc
	ie = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ie {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ie + 1
	if ie == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ie
	if ie != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aq:
	zk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zk
	abB = m.G1
	abC = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eP
	eQ = Fn9801(m, abC, b+52, -2147483647, zk)
	a = m.M
	zl = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < zl {
		goto dK
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = zm
	if zm != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
dK:
	if eQ == 0 {
		goto c2
	}
	abD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	abE = m.G23
	abF = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[175])))
	if abD != abE {
		goto kg
	}
	abG = m.Env.PyDict_SetItem(m, s, zn, eQ)
	a = m.M
	zo = abG
kh:
	if 0 <= zo {
		goto ki
	}
	lh = 0
	i = lh
	j = E
	k = lh
	l = B
	n = lh
	o = s
	p = eQ
	q = nM
	r = lh
	goto b
dI:
	yR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < yR {
		goto dL
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = yS
	if yS != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
dL:
	aaM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aaN = m.G23
	yT = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[4])))
	yV = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[176])))
	if aaM != aaN {
		goto kj
	}
	aaO = m.Env.PyDict_SetItem(m, s, yV, yU)
	a = m.M
	yW = aaO
kk:
	nI = 0
	if nI <= yW {
		goto kl
	}
	bP = 322
	bQ = nI
	goto s
kj:
	aaP = m.Env.PyObject_SetItem(m, s, yV, yU)
	a = m.M
	yW = aaP
	goto kk
kl:
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		bP = 324
		bQ = nI
		goto s
	}
	yX = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[89])))
	aaR = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[82])))
	aaS = m.Env.PyDict_SetItem(m, b3, aaQ, aaR)
	a = m.M
	if aaS < 0 {
		goto ai
	}
	yY = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[81])))
	aaU = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[115])))
	aaV = m.Env.PyDict_SetItem(m, b3, aaT, aaU)
	a = m.M
	if aaV < 0 {
		goto ai
	}
	h8 = m.G1
	nJ = 0
	aaW = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[177])))
	aaX = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[79])))
	aaY = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[178])))
	b4 = Fn9800(m, h8+837856, nJ, aaW, nJ, aaX, aaY, aaZ)
	a = m.M
	if b4 == nJ {
		goto ai
	}
	aa0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = b3
	h9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < h9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = h9 + 1
	if h9 == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = h9
	if h9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ar:
	aa1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aa2 = m.G23
	aa3 = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[179])))
	if aa1 != aa2 {
		goto km
	}
	aa4 = m.Env.PyDict_SetItem(m, s, yZ, b4)
	a = m.M
	y0 = aa4
kn:
	y1 = 0
	if y1 <= y0 {
		goto ko
	}
	Pb = b4
	Pc = y1
	Pd = 324
	goto c0
km:
	aa5 = m.Env.PyObject_SetItem(m, s, yZ, b4)
	a = m.M
	y0 = aa5
	goto kn
ko:
	y2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < y2 {
		goto dM
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = y3
	if y3 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dM:
	nK = 0
	ia = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[180])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[79])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[1])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[181])))
	da = Fn9800(m, ia+837872, nK, aa6, nK, aa7, aa8, aa9)
	a = m.M
	if da == 0 {
		bP = 333
		bQ = nK
		goto s
	}
	aba = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	abb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	abc = m.G23
	abd = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[165])))
	if abb != abc {
		goto kp
	}
	abe = m.Env.PyDict_SetItem(m, s, y4, da)
	a = m.M
	y5 = abe
kq:
	y6 = 0
	if y6 <= y5 {
		goto kr
	}
	Pb = da
	Pc = y6
	Pd = 333
	goto c0
kp:
	abf = m.Env.PyObject_SetItem(m, s, y4, da)
	a = m.M
	y5 = abf
	goto kq
kr:
	y7 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < y7 {
		goto dN
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = y8
	if y8 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dN:
	db = m.Env.PyDict_New(m)
	a = m.M
	if db == 0 {
		bP = 340
		bQ = 0
		goto s
	}
	y9 = 0
	za = m.G1
	abg = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[81])))
	abh = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[170])))
	abi = m.Env.PyDict_SetItem(m, db, abg, abh)
	a = m.M
	if abi < y9 {
		Pa = y9
		goto c1
	}
	lg = 0
	ib = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[182])))
	abk = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[79])))
	abl = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[1])))
	abm = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[183])))
	b5 = Fn9800(m, ib+837888, lg, abj, lg, abk, abl, abm)
	a = m.M
	if b5 == lg {
		Pa = lg
		goto c1
	}
	abn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = db
	ic = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ic {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ic + 1
	if ic == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ic
	if ic != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
as:
	abo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	abp = m.G23
	abq = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[184])))
	if abo != abp {
		goto ks
	}
	abr = m.Env.PyDict_SetItem(m, s, zb, b5)
	a = m.M
	zc = abr
kt:
	zd = 0
	if zd <= zc {
		goto kf
	}
	ze = b5
	zf = 340
	zg = zd
	goto ke
ks:
	abs = m.Env.PyObject_SetItem(m, s, zb, b5)
	a = m.M
	zc = abs
	goto kt
kg:
	abH = m.Env.PyObject_SetItem(m, s, zn, eQ)
	a = m.M
	zo = abH
	goto kh
ki:
	zp = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < zp {
		goto dO
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = zq
	if zq != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
dO:
	dd = m.Env.PyDict_New(m)
	a = m.M
	if dd == 0 {
		bP = 354
		bQ = 0
		goto s
	}
	zr = 0
	zs = m.G1
	abI = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[81])))
	abJ = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[172])))
	abK = m.Env.PyDict_SetItem(m, dd, abI, abJ)
	a = m.M
	if abK < zr {
		O9 = zr
		goto c4
	}
	li = 0
	ig = m.G1
	abL = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[185])))
	abM = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[79])))
	abN = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[1])))
	abO = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[186])))
	eR = Fn9800(m, ig+837920, li, abL, li, abM, abN, abO)
	a = m.M
	if eR == li {
		O9 = li
		goto c4
	}
	abP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+76)) = dd
	ih = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ih {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ih + 1
	if ih == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ih
	if ih != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
at:
	zt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zt
	abQ = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(abQ)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	eS = Fn9801(m, abR, b+52, -2147483647, zt)
	a = m.M
	zu = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < zu {
		goto dP
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = zv
	if zv != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
dP:
	if eS == 0 {
		bP = 354
		bQ = 0
		goto s
	}
	abS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	abT = m.G23
	abU = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(abU)+uint32(_consts[187])))
	if abS != abT {
		goto ku
	}
	abV = m.Env.PyDict_SetItem(m, s, zw, eS)
	a = m.M
	zx = abV
kv:
	if 0 <= zx {
		goto kw
	}
	lj = 0
	i = lj
	j = E
	k = lj
	l = B
	n = lj
	o = s
	p = eS
	q = 354
	r = lj
	goto b
ku:
	abW = m.Env.PyObject_SetItem(m, s, zw, eS)
	a = m.M
	zx = abW
	goto kv
kw:
	zy = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < zy {
		goto dQ
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = zz
	if zz != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
dQ:
	ii = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[188])))
	abY = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[79])))
	abZ = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[189])))
	eT = Fn9800(m, ii+837936, 2, abX, 0, abY, abZ, ab0)
	a = m.M
	if eT == 0 {
		bP = 361
		bQ = 0
		goto s
	}
	ab1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	eU = Fn9804(m, eT)
	a = m.M
	if eU == 0 {
		lk = 0
		i = lk
		j = E
		k = lk
		l = B
		n = lk
		o = s
		p = eT
		q = 361
		r = lk
		goto b
	}
	zA = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < zA {
		goto dR
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = zB
	if zB != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
dR:
	ab2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ab3 = m.G23
	ab4 = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(ab4)+uint32(_consts[190])))
	if ab2 != ab3 {
		goto kx
	}
	ab5 = m.Env.PyDict_SetItem(m, s, zC, eU)
	a = m.M
	zD = ab5
ky:
	if 0 <= zD {
		goto kz
	}
	ll = 0
	i = ll
	j = E
	k = ll
	l = B
	n = eU
	o = s
	p = ll
	q = 361
	r = ll
	goto b
kx:
	ab6 = m.Env.PyObject_SetItem(m, s, zC, eU)
	a = m.M
	zD = ab6
	goto ky
kz:
	zE = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < zE {
		goto dS
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = zF
	if zF != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
dS:
	ij = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[191])))
	zG = 0
	ab8 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[79])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	aca = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[192])))
	gH = Fn9800(m, ij+837952, 1, ab7, zG, ab8, ab9, aca)
	a = m.M
	if gH == zG {
		goto c5
	}
	acb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gH
	zH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zH
	acc = m.G1
	acd = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[103])))
	eV = Fn9801(m, acd, b+52, -2147483647, zH)
	a = m.M
	zI = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < zI {
		goto dT
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = zJ
	if zJ != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
dT:
	if eV == 0 {
		goto c5
	}
	ace = *(*int32)(unsafe.Add(a, uint32(s)+4))
	acf = m.G23
	acg = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(acg)+uint32(_consts[193])))
	if ace != acf {
		goto kA
	}
	ach = m.Env.PyDict_SetItem(m, s, zK, eV)
	a = m.M
	zL = ach
kB:
	if 0 <= zL {
		goto kC
	}
	lm = 0
	i = lm
	j = E
	k = lm
	l = B
	n = eV
	o = s
	p = lm
	q = 365
	r = lm
	goto b
kA:
	aci = m.Env.PyObject_SetItem(m, s, zK, eV)
	a = m.M
	zL = aci
	goto kB
kC:
	zM = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < zM {
		goto dU
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = zN
	if zN != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
dU:
	acj = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(acj)+uint32(_consts[170])))
	zO = 0
	eW = Fn9802(m, E, ack, B, s, zO, zO)
	a = m.M
	if eW == 0 {
		bP = 317
		bQ = 0
		goto s
	}
	acl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eW)
	a = m.M
	zP = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[1])))
	acn = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[170])))
	aco = m.Env.PyDict_SetItem(m, acm, acn, eW)
	a = m.M
	if !(0 <= aco) {
		ln = 0
		i = ln
		j = E
		k = ln
		l = B
		n = eW
		o = s
		p = ln
		q = 317
		r = ln
		goto b
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < zQ {
		goto dV
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = zR
	if zR != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
dV:
	zS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < zS {
		goto dW
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = zT
	if zT != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
dW:
	zU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < zU {
		goto dX
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = zV
	if zV != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
dX:
	zW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < zW {
		goto dY
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = zX
	if zX != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
dY:
	acp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[20])))
	de = Fn9803(m, acq)
	a = m.M
	if de == 0 {
		e = 373
		f = 1
		goto a
	}
	acr = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[194])))
	acs = *(*int32)(unsafe.Add(a, uint32(de)+4))
	zZ = *(*int32)(unsafe.Add(a, uint32(acs)+72))
	if zZ == 0 {
		goto kD
	}
	act = m.T0[zZ].(func(*base.Module, int32, int32) int32)(m, de, zY)
	a = m.M
	eX = act
kE:
	if eX != 0 {
		goto i4
	}
	z0 = de
	z1 = 373
	z2 = 0
	goto i2
kD:
	acu = m.Env.PyObject_GetAttr(m, de, zY)
	a = m.M
	eX = acu
	goto kE
i5:
	z5 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < z5 {
		goto dZ
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = z6
	if z6 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
dZ:
	z7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < z7 {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = z7 + 1
kF:
	lo = 373
	ao = Fn9797(m, aH)
	a = m.M
	if ao == 0 {
		nP = 0
		O3 = nP
		O4 = aH
		O5 = nP
		O6 = aH
		O7 = lo
		O8 = nP
		goto i3
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < z8 {
		goto d0
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = z9
	if z9 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
d0:
	aS = Fn9798(m, 0, ao)
	a = m.M
	if aS == 0 {
		ar = aH
		as = ao
		at = lo
		au = 0
		goto h
	}
	nQ = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[67])))
	acv = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[79])))
	acw = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[195])))
	x = Fn9799(m, aS, ao, Aa, Aa, 0, acv, acw)
	a = m.M
	if x == 0 {
		nR = 0
		md = nR
		me = aS
		mf = nR
		mg = aH
		mh = ao
		mi = lo
		mj = nR
		goto ad
	}
	if ao == aH {
		goto d1
	}
	acx = m.G1
	acy = m.Env.PyDict_SetItemString(m, x, acx+79663, aH)
	a = m.M
	if 0 <= acy {
		goto d1
	}
	ea = aH
	eb = lo
	ec = 0
z:
	p3 = 0
	i = p3
	j = aS
	k = p3
	l = ea
	n = x
	o = ao
	p = p3
	q = eb
	r = ec
	goto b
P:
	G = aS
	H = x
	I = ao
	J = 0
	K = lW
	goto d
d1:
	Ab = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Ab {
		goto d2
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Ac
	if Ac != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
d2:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		lW = 373
		goto P
	}
	Ad = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[196])))
	acA = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[197])))
	acB = m.Env.PyDict_SetItem(m, bp, acz, acA)
	a = m.M
	if acB < 0 {
		goto au
	}
	Ae = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[198])))
	acD = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[166])))
	acE = m.Env.PyDict_SetItem(m, bp, acC, acD)
	a = m.M
	if acE < 0 {
		goto au
	}
	Af = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[119])))
	acG = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[65])))
	acH = m.Env.PyDict_SetItem(m, bp, acF, acG)
	a = m.M
	if acH < 0 {
		goto au
	}
	acI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	acJ = m.G23
	acK = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(acK)+uint32(_consts[114])))
	if acI != acJ {
		goto kG
	}
	acL = m.Env.PyDict_SetItem(m, x, Ag, bp)
	a = m.M
	Ah = acL
kH:
	if 0 <= Ah {
		goto kI
	}
	ea = bp
	eb = 373
	ec = 0
	goto z
au:
	ea = bp
	eb = 373
	ec = 0
	goto z
kG:
	acM = m.Env.PyObject_SetItem(m, x, Ag, bp)
	a = m.M
	Ah = acM
	goto kH
kI:
	Ai = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Ai {
		goto d3
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Aj
	if Aj != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
d3:
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		lW = 380
		goto P
	}
	Ak = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[199])))
	acO = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[82])))
	acP = m.Env.PyDict_SetItem(m, bD, acN, acO)
	a = m.M
	if acP < 0 {
		goto d4
	}
	Al = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[81])))
	acR = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[82])))
	acS = m.Env.PyDict_SetItem(m, bD, acQ, acR)
	a = m.M
	if acS < 0 {
		goto d4
	}
	ik = m.G1
	Am = 0
	acT = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[200])))
	acU = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[79])))
	acV = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	acW = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[201])))
	bE = Fn9800(m, ik+837968, Am, acT, Am, acU, acV, acW)
	a = m.M
	if bE != 0 {
		goto kJ
	}
	ea = bD
	eb = 380
	ec = 0
	goto z
d4:
	ea = bD
	eb = 380
	ec = 0
	goto z
kJ:
	acX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	acY = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(bE)+64)) = nS
	An = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < An {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(nS))) = An + 1
kK:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = bD
	il = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < il {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = il + 1
	if il == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = il
	if il != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
av:
	acZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ac0 = m.G23
	ac1 = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[203])))
	if acZ != ac0 {
		goto kL
	}
	ac2 = m.Env.PyDict_SetItem(m, x, Ao, bE)
	a = m.M
	Ap = ac2
kM:
	Aq = 0
	if Aq <= Ap {
		goto kN
	}
	L = bE
	N = aS
	O = x
	P = ao
	Q = Aq
	R = 380
	goto e
kL:
	ac3 = m.Env.PyObject_SetItem(m, x, Ao, bE)
	a = m.M
	Ap = ac3
	goto kM
kN:
	Ar = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Ar {
		goto d5
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = As
	if As != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
d5:
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		lW = 383
		goto P
	}
	At = 0
	Au = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[81])))
	ac5 = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[204])))
	ac6 = m.Env.PyDict_SetItem(m, b6, ac4, ac5)
	a = m.M
	if At <= ac6 {
		goto kO
	}
	Os = b6
	Ot = aS
	Ou = At
	Ov = x
	Ow = ao
	Ox = 383
kP:
	Oy = 0
	bn = Os
	bs = Ot
	bt = Oy
	bu = Ou
	bv = Ov
	bw = Ow
	bx = Oy
	by = Ox
	goto t
d6:
	p2 = 0
	ag = p2
	ah = OZ
	ai = p2
	aj = O0
	ak = aP
	al = O1
	am = 392
	an = p2
	goto i
d7:
	OY = 0
	OZ = OY
	O0 = OX
	O1 = OY
	goto d6
aw:
	OW = 0
	OZ = ca
	O0 = OW
	O1 = OW
	goto d6
d8:
	bT = df
	bU = aP
	bV = nY
	goto q
d9:
	p1 = 0
	ag = p1
	ah = OT
	ai = p1
	aj = OU
	ak = aP
	al = OV
	am = 391
	an = p1
	goto i
ea:
	OS = 0
	ag = OS
	ah = OO
	ai = OP
	aj = OQ
	ak = h
	al = OR
	am = 399
	an = OS
	goto i
ax:
	OO = pY
	OP = 0
	OQ = pZ
	OR = p0
	goto ea
eb:
	pX = 0
	ag = pX
	ah = c
	ai = pX
	aj = g
	ak = h
	al = ON
	am = 410
	an = pX
	goto i
ec:
	mk = c
	ml = di
	mm = OM
	mn = g
	mo = h
	mp = dj
	mq = Bo
	goto aa
ed:
	OL = 0
	ag = OL
	ah = c
	ai = OJ
	aj = g
	ak = h
	al = OK
	am = 433
	an = OL
	goto i
ee:
	i = OE
	j = c
	k = OF
	l = OG
	n = g
	o = h
	p = 0
	q = OH
	r = OI
	goto b
ef:
	OE = OA
	OF = 0
	OG = OB
	OH = OC
	OI = OD
	goto ee
u:
	OA = 0
	OB = cC
	OC = cD
	OD = cE
	goto ef
ay:
	cC = pV
	cD = pW
	cE = 0
	goto u
az:
	Oz = 0
	OE = Oz
	OF = cd
	OG = dl
	OH = BH
	OI = Oz
	goto ee
kO:
	nT = 0
	im = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[205])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[79])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[1])))
	ada = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[206])))
	b7 = Fn9800(m, im+837984, nT, ac7, nT, ac8, ac9, ada)
	a = m.M
	if b7 == 0 {
		mr = b6
		ms = aS
		mt = nT
		mu = x
		mv = ao
		mw = 0
		mx = 383
		goto L
	}
	adb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = b6
	in = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < in {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = in + 1
	if in == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = in
	if in != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aA:
	adc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	add = m.G23
	ade = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(ade)+uint32(_consts[207])))
	if adc != add {
		goto kQ
	}
	adf = m.Env.PyDict_SetItem(m, x, Av, b7)
	a = m.M
	Aw = adf
kR:
	Ax = 0
	if Ax <= Aw {
		goto kS
	}
	ea = b7
	eb = 383
	ec = Ax
	goto z
kQ:
	adg = m.Env.PyObject_SetItem(m, x, Av, b7)
	a = m.M
	Aw = adg
	goto kR
kS:
	Ay = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Ay {
		goto eg
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Az
	if Az != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
eg:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		lW = 386
		goto P
	}
	AA = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[81])))
	adi = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[60])))
	adj = m.Env.PyDict_SetItem(m, b8, adh, adi)
	a = m.M
	if !(0 <= adj) {
		ea = b8
		eb = 386
		ec = 0
		goto z
	}
	io = m.G1
	AB = 0
	adk = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[208])))
	adl = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[79])))
	adm = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[1])))
	adn = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[209])))
	b9 = Fn9800(m, io+838000, AB, adk, AB, adl, adm, adn)
	a = m.M
	if b9 == 0 {
		ea = b8
		eb = 386
		ec = 0
		goto z
	}
	ado = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = b8
	ip = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ip {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ip + 1
	if ip == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ip
	if ip != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aB:
	adp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	adq = m.G23
	adr = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(adr)+uint32(_consts[210])))
	if adp != adq {
		goto kT
	}
	ads = m.Env.PyDict_SetItem(m, x, AC, b9)
	a = m.M
	AD = ads
kU:
	AE = 0
	if AE <= AD {
		goto kV
	}
	L = b9
	N = aS
	O = x
	P = ao
	Q = AE
	R = 386
	goto e
kT:
	adt = m.Env.PyObject_SetItem(m, x, AC, b9)
	a = m.M
	AD = adt
	goto kU
kV:
	AF = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < AF {
		goto eh
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = AG
	if AG != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
eh:
	nU = 0
	adu = m.G1
	adv = *(*int32)(unsafe.Add(a, uint32(adu)+uint32(_consts[67])))
	eY = Fn9802(m, aS, adv, ao, x, nU, nU)
	a = m.M
	if eY == 0 {
		G = aS
		H = x
		I = ao
		J = nU
		K = 373
		goto d
	}
	adw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	AH = 0
	AI = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[1])))
	ady = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[67])))
	adz = m.Env.PyDict_SetItem(m, adx, ady, eY)
	a = m.M
	if !(AH <= adz) {
		L = eY
		N = aS
		O = x
		P = ao
		Q = AH
		R = 373
		goto e
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < AJ {
		goto ei
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = AK
	if AK != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
ei:
	AL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < AL {
		goto ej
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = AM
	if AM != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ej:
	AN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < AN {
		goto ek
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = AO
	if AO != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ek:
	AP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < AP {
		goto el
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = AQ
	if AQ != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
el:
	nV = 0
	nW = m.G1
	adA = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[4])))
	AR = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[211])))
	adB = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[79])))
	aP = Fn9799(m, nV, adA, AR, AR, nV, adB, nV)
	a = m.M
	if aP == 0 {
		e = 391
		f = 1
		goto a
	}
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		OX = 0
		goto d7
	}
	AS = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[212])))
	adD = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[82])))
	adE = m.Env.PyDict_SetItem(m, ca, adC, adD)
	a = m.M
	if adE < 0 {
		goto aw
	}
	AT = m.G1
	adF = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[81])))
	adG = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[124])))
	adH = m.Env.PyDict_SetItem(m, ca, adF, adG)
	a = m.M
	if adH < 0 {
		goto aw
	}
	iq = m.G1
	nX = 0
	adI = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[213])))
	adJ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[79])))
	adK = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[1])))
	adL = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[214])))
	cb = Fn9800(m, iq+838016, nX, adI, nX, adJ, adK, adL)
	a = m.M
	if cb == nX {
		goto aw
	}
	adM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = ca
	ir = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ir {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ir + 1
	if ir == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ir
	if ir != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aC:
	adN = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	adO = m.G23
	adP = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(adP)+uint32(_consts[127])))
	if adN != adO {
		goto kW
	}
	adQ = m.Env.PyDict_SetItem(m, aP, AU, cb)
	a = m.M
	AV = adQ
kX:
	if 0 <= AV {
		goto kY
	}
	OX = cb
	goto d7
kW:
	adR = m.Env.PyObject_SetItem(m, aP, AU, cb)
	a = m.M
	AV = adR
	goto kX
kY:
	AW = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < AW {
		goto em
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = AX
	if AX != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
em:
	nY = 395
	df = m.Env.PyDict_New(m)
	a = m.M
	if df == 0 {
		bT = 0
		bU = aP
		bV = nY
		goto q
	}
	AY = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[81])))
	adT = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[82])))
	adU = m.Env.PyDict_SetItem(m, df, adS, adT)
	a = m.M
	if adU < 0 {
		goto d8
	}
	is = m.G1
	nZ = 0
	adV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[215])))
	adW = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[79])))
	adX = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[1])))
	adY = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[216])))
	cc = Fn9800(m, is+838032, nZ, adV, nZ, adW, adX, adY)
	a = m.M
	if cc == nZ {
		goto d8
	}
	adZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = df
	it = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < it {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = it + 1
	if it == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = it
	if it != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aD:
	ad0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ad1 = m.G23
	ad2 = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(ad2)+uint32(_consts[165])))
	if ad0 != ad1 {
		goto kZ
	}
	ad3 = m.Env.PyDict_SetItem(m, aP, AZ, cc)
	a = m.M
	A0 = ad3
k0:
	if 0 <= A0 {
		goto k1
	}
	A1 = 0
	G = cc
	H = A1
	I = aP
	J = A1
	K = nY
	goto d
kZ:
	ad4 = m.Env.PyObject_SetItem(m, aP, AZ, cc)
	a = m.M
	A0 = ad4
	goto k0
k1:
	A2 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < A2 {
		goto en
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = A3
	if A3 != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
en:
	A4 = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[4])))
	ad6 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[211])))
	ad7 = m.G10
	A5 = 0
	eZ = Fn9802(m, ad7, ad6, ad5, aP, A5, A5)
	a = m.M
	if eZ == 0 {
		n0 = 0
		OT = n0
		OU = n0
		OV = n0
		goto d9
	}
	ad8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	A6 = m.G1
	ad9 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[1])))
	aea = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[211])))
	aeb = m.Env.PyDict_SetItem(m, ad9, aea, eZ)
	a = m.M
	if !(0 <= aeb) {
		A7 = 0
		OT = eZ
		OU = A7
		OV = A7
		goto d9
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < A8 {
		goto eo
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = A9
	if A9 != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
eo:
	Ba = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Ba {
		goto ep
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = Bb
	if Bb != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ep:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		e = 399
		f = 1
		goto a
	}
	aec = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[13])))
	dg = Fn9803(m, aed)
	a = m.M
	if dg != 0 {
		goto k2
	}
	Bi = 0
k3:
	Bj = 0
	pY = Bj
	pZ = Bi
	p0 = Bj
	goto ax
k4:
	ael = m.G1
	aem = *(*int32)(unsafe.Add(a, uint32(ael)+uint32(_consts[13])))
	dh = Fn9803(m, aem)
	a = m.M
	if dh != 0 {
		goto k5
	}
	ON = 0
	goto eb
k2:
	aee = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[217])))
	aef = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	Bd = *(*int32)(unsafe.Add(a, uint32(aef)+72))
	if Bd == 0 {
		goto k6
	}
	aeg = m.T0[Bd].(func(*base.Module, int32, int32) int32)(m, dg, Bc)
	a = m.M
	g = aeg
k7:
	if g != 0 {
		goto k8
	}
	Be = 0
	pY = dg
	pZ = Be
	p0 = Be
	goto ax
k6:
	aeh = m.Env.PyObject_GetAttr(m, dg, Bc)
	a = m.M
	g = aeh
	goto k7
k8:
	Bf = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Bf {
		goto eq
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Bg
	if Bg != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
eq:
	lp = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[4])))
	Bh = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[65])))
	aej = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[79])))
	aek = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[218])))
	c = Fn9799(m, g, aei, Bh, Bh, h, aej, aek)
	a = m.M
	if c != 0 {
		goto k4
	}
	Bi = g
	goto k3
k5:
	aen = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(aen)+uint32(_consts[219])))
	aeo = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(aeo)+72))
	if Bl == 0 {
		goto k9
	}
	aep = m.T0[Bl].(func(*base.Module, int32, int32) int32)(m, dh, Bk)
	a = m.M
	di = aep
la:
	if di != 0 {
		goto lb
	}
	ON = dh
	goto eb
k9:
	aeq = m.Env.PyObject_GetAttr(m, dh, Bk)
	a = m.M
	di = aeq
	goto la
lb:
	Bm = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Bm {
		goto er
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = Bn
	if Bn != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
er:
	Bo = 410
	dj = m.Env.PyDict_New(m)
	a = m.M
	if dj == 0 {
		Bp = 0
		mk = c
		ml = di
		mm = Bp
		mn = g
		mo = h
		mp = Bp
		mq = Bo
		goto aa
	}
	Bq = 0
	Br = m.G1
	aer = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[81])))
	aes = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[220])))
	aet = m.Env.PyDict_SetItem(m, dj, aer, aes)
	a = m.M
	if aet < Bq {
		OM = Bq
		goto ec
	}
	lq = 0
	iu = m.G1
	aeu = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[221])))
	aev = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[79])))
	aew = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[1])))
	aex = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[222])))
	e0 = Fn9800(m, iu+838048, lq, aeu, lq, aev, aew, aex)
	a = m.M
	if e0 == lq {
		OM = lq
		goto ec
	}
	aey = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+76)) = dj
	iv = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iv + 1
	if iv == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iv
	if iv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aE:
	Bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bs
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e0
	e1 = Fn9801(m, di, b+52, -2147483647, Bs)
	a = m.M
	Bt = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < Bt {
		goto es
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = Bu
	if Bu != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
es:
	Bv = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Bv {
		goto et
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Bw
	if Bw != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
et:
	if e1 != 0 {
		goto lc
	}
	aM = 410
j:
	G = c
	H = g
	I = h
	J = 0
	K = aM
	goto d
F:
	Os = g7
	Ot = c
	Ou = g8
	Ov = g
	Ow = h
	Ox = g9
	goto kP
eu:
	g7 = bF
	g8 = Or
	g9 = 451
	goto F
ev:
	g7 = bG
	g8 = B6
	g9 = 469
	goto F
aF:
	bn = bG
	bs = c
	bt = pU
	bu = bH
	bv = g
	bw = h
	bx = 0
	by = 469
	goto t
aG:
	g7 = cf
	g8 = pT
	g9 = 489
	goto F
lc:
	aez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aeA = m.G23
	aeB = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(aeB)+uint32(_consts[203])))
	if aez != aeA {
		goto ld
	}
	aeC = m.Env.PyDict_SetItem(m, c, Bx, e1)
	a = m.M
	By = aeC
le:
	Bz = 0
	if Bz <= By {
		goto lf
	}
	L = e1
	N = c
	O = g
	P = h
	Q = Bz
	R = 410
	goto e
ld:
	aeD = m.Env.PyObject_SetItem(m, c, Bx, e1)
	a = m.M
	By = aeD
	goto le
lf:
	BA = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < BA {
		goto ew
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = BB
	if BB != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
ew:
	aeE = m.G1
	aeF = *(*int32)(unsafe.Add(a, uint32(aeE)+uint32(_consts[13])))
	dk = Fn9803(m, aeF)
	a = m.M
	if dk == 0 {
		BC = 0
		OJ = BC
		OK = BC
		goto ed
	}
	aeG = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(aeG)+uint32(_consts[219])))
	aeH = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	BE = *(*int32)(unsafe.Add(a, uint32(aeH)+72))
	if BE == 0 {
		goto lg
	}
	aeI = m.T0[BE].(func(*base.Module, int32, int32) int32)(m, dk, BD)
	a = m.M
	dl = aeI
lh:
	if dl != 0 {
		goto li
	}
	OJ = dk
	OK = 0
	goto ed
lg:
	aeJ = m.Env.PyObject_GetAttr(m, dk, BD)
	a = m.M
	dl = aeJ
	goto lh
li:
	BF = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < BF {
		goto ex
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = BG
	if BG != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ex:
	BH = 433
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		pV = dl
		pW = BH
		goto ay
	}
	BI = m.G1
	aeK = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[223])))
	aeL = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[224])))
	aeM = m.Env.PyDict_SetItem(m, cd, aeK, aeL)
	a = m.M
	if aeM < 0 {
		goto az
	}
	BJ = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[81])))
	aeO = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[60])))
	aeP = m.Env.PyDict_SetItem(m, cd, aeN, aeO)
	a = m.M
	if aeP < 0 {
		goto az
	}
	iw = m.G1
	n1 = 0
	aeQ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[225])))
	aeR = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[79])))
	aeS = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[1])))
	aeT = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[226])))
	e2 = Fn9800(m, iw+838064, n1, aeQ, n1, aeR, aeS, aeT)
	a = m.M
	if e2 == n1 {
		goto az
	}
	aeU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+76)) = cd
	ix = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ix {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ix + 1
	if ix == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ix
	if ix != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aH:
	BK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e2
	e3 = Fn9801(m, dl, b+52, -2147483647, BK)
	a = m.M
	BL = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < BL {
		goto ey
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = BM
	if BM != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
ey:
	BN = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < BN {
		goto ez
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = BO
	if BO != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ez:
	if e3 == 0 {
		aM = 433
		goto j
	}
	aeV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aeW = m.G23
	aeX = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[227])))
	if aeV != aeW {
		goto lj
	}
	aeY = m.Env.PyDict_SetItem(m, c, BP, e3)
	a = m.M
	BQ = aeY
lk:
	BR = 0
	if BR <= BQ {
		goto ll
	}
	L = e3
	N = c
	O = g
	P = h
	Q = BR
	R = 433
	goto e
lj:
	aeZ = m.Env.PyObject_SetItem(m, c, BP, e3)
	a = m.M
	BQ = aeZ
	goto lk
ll:
	BS = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < BS {
		goto eA
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = BT
	if BT != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
eA:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		aM = 451
		goto j
	}
	BU = 0
	BV = m.G1
	ae0 = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[89])))
	ae1 = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[82])))
	ae2 = m.Env.PyDict_SetItem(m, bF, ae0, ae1)
	a = m.M
	if ae2 < BU {
		Or = BU
		goto eu
	}
	BW = 0
	BX = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[81])))
	ae4 = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[65])))
	ae5 = m.Env.PyDict_SetItem(m, bF, ae3, ae4)
	a = m.M
	if ae5 < BW {
		Or = BW
		goto eu
	}
	BY = 0
	iy = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[228])))
	ae7 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[79])))
	ae8 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	ae9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[229])))
	dm = Fn9800(m, iy+838080, 2, ae6, BY, ae7, ae8, ae9)
	a = m.M
	if dm == 0 {
		mr = bF
		ms = c
		mt = BY
		mu = g
		mv = h
		mw = 0
		mx = 451
		goto L
	}
	afa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = bF
	iz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iz + 1
	if iz == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iz
	if iz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aI:
	e4 = Fn9804(m, dm)
	a = m.M
	if e4 == 0 {
		cC = dm
		cD = 451
		cE = 0
		goto u
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < BZ {
		goto eB
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = B0
	if B0 != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
eB:
	afb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afc = m.G23
	afd = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(afd)+uint32(_consts[230])))
	if afb != afc {
		goto lm
	}
	afe = m.Env.PyDict_SetItem(m, c, B1, e4)
	a = m.M
	B2 = afe
ln:
	B3 = 0
	if B3 <= B2 {
		goto lo
	}
	L = e4
	N = c
	O = g
	P = h
	Q = B3
	R = 451
	goto e
lm:
	aff = m.Env.PyObject_SetItem(m, c, B1, e4)
	a = m.M
	B2 = aff
	goto ln
lo:
	B4 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < B4 {
		goto eC
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = B5
	if B5 != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
eC:
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		aM = 469
		goto j
	}
	B6 = 0
	afg = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(afg)+uint32(_consts[231])))
	afi = m.G5
	afj = m.Env.PyDict_SetItem(m, bG, afh, afi)
	a = m.M
	if afj < B6 {
		goto ev
	}
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		goto ev
	}
	B7 = 0
	B8 = m.G1
	afk = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[231])))
	afl = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[232])))
	afm = m.Env.PyDict_SetItem(m, bH, afk, afl)
	a = m.M
	if afm < B7 {
		pU = B7
		goto aF
	}
	B9 = 0
	Ca = m.G1
	afn = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[81])))
	afo = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[233])))
	afp = m.Env.PyDict_SetItem(m, bH, afn, afo)
	a = m.M
	if afp < B9 {
		pU = B9
		goto aF
	}
	n2 = 0
	iA = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[234])))
	afr = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[79])))
	afs = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[1])))
	aft = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[235])))
	ce = Fn9800(m, iA+838096, 2, afq, n2, afr, afs, aft)
	a = m.M
	if ce == n2 {
		pU = n2
		goto aF
	}
	afu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+68)) = bG
	Cb = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Cb {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = Cb + 1
lp:
	*(*int32)(unsafe.Add(a, uint32(ce)+76)) = bH
	Cc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < Cc {
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = Cc + 1
lq:
	Cd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Cd {
		goto eD
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Ce
	if Ce != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
eD:
	Cf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < Cf {
		goto eE
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = Cg
	if Cg != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
eE:
	e5 = Fn9804(m, ce)
	a = m.M
	if e5 == 0 {
		km = c
		kn = 0
		ko = g
		kp = h
		kq = ce
		kr = 469
		goto G
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < Ch {
		goto eF
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = Ci
	if Ci != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eF:
	afv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afw = m.G23
	afx = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[236])))
	if afv != afw {
		goto lr
	}
	afy = m.Env.PyDict_SetItem(m, c, Cj, e5)
	a = m.M
	Ck = afy
ls:
	Cl = 0
	if Cl <= Ck {
		goto lt
	}
	cC = e5
	cD = 469
	cE = Cl
	goto u
lr:
	afz = m.Env.PyObject_SetItem(m, c, Cj, e5)
	a = m.M
	Ck = afz
	goto ls
lt:
	Cm = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < Cm {
		goto eG
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = Cn
	if Cn != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
eG:
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf == 0 {
		aM = 489
		goto j
	}
	Co = 0
	Cp = m.G1
	afA = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[237])))
	afB = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[233])))
	afC = m.Env.PyDict_SetItem(m, cf, afA, afB)
	a = m.M
	if afC < Co {
		pT = Co
		goto aG
	}
	Cq = 0
	Cr = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[81])))
	afE = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[233])))
	afF = m.Env.PyDict_SetItem(m, cf, afD, afE)
	a = m.M
	if afF < Cq {
		pT = Cq
		goto aG
	}
	n3 = 0
	iB = m.G1
	afG = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[238])))
	afH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[79])))
	afI = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	afJ = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[239])))
	e6 = Fn9800(m, iB+838112, 1, afG, n3, afH, afI, afJ)
	a = m.M
	if e6 == n3 {
		pT = n3
		goto aG
	}
	afK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+76)) = cf
	iC = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = iC + 1
	if iC == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = iC
	if iC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aJ:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n4
	afL = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(afL)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e6
	e7 = Fn9801(m, afM, b+52, -2147483647, n4)
	a = m.M
	Cs = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < Cs {
		goto eH
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = Ct
	if Ct != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
eH:
	if e7 == 0 {
		G = c
		H = g
		I = h
		J = n4
		K = 489
		goto d
	}
	afN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afO = m.G23
	afP = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(afP)+uint32(_consts[240])))
	if afN != afO {
		goto lu
	}
	afQ = m.Env.PyDict_SetItem(m, c, Cu, e7)
	a = m.M
	Cv = afQ
lv:
	Cw = 0
	if Cw <= Cv {
		goto lw
	}
	cC = e7
	cD = 489
	cE = Cw
	goto u
lu:
	afR = m.Env.PyObject_SetItem(m, c, Cu, e7)
	a = m.M
	Cv = afR
	goto lv
lw:
	Cx = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < Cx {
		goto eI
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = Cy
	if Cy != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
eI:
	n5 = 504
	cg = m.Env.PyDict_New(m)
	a = m.M
	if cg == 0 {
		aM = n5
		goto j
	}
	Cz = m.G1
	afS = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[223])))
	afT = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[224])))
	afU = m.Env.PyDict_SetItem(m, cg, afS, afT)
	a = m.M
	if afU < 0 {
		goto aK
	}
	CA = m.G1
	afV = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[81])))
	afW = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[65])))
	afX = m.Env.PyDict_SetItem(m, cg, afV, afW)
	a = m.M
	if afX < 0 {
		goto aK
	}
	iD = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[241])))
	CB = 0
	afZ = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[79])))
	af0 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	af1 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[242])))
	e8 = Fn9800(m, iD+838128, 1, afY, CB, afZ, af0, af1)
	a = m.M
	if e8 == CB {
		goto aK
	}
	af2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+76)) = cg
	iE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iE {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = iE + 1
	if iE == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = iE
	if iE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aL:
	CC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CC
	af3 = m.G1
	af4 = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e8
	e9 = Fn9801(m, af4, b+52, -2147483647, CC)
	a = m.M
	CD = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < CD {
		goto eJ
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = CE
	if CE != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
eJ:
	if e9 == 0 {
		aM = n5
		goto j
	}
	af5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af6 = m.G23
	af7 = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(af7)+uint32(_consts[243])))
	if af5 != af6 {
		goto lx
	}
	af8 = m.Env.PyDict_SetItem(m, c, CF, e9)
	a = m.M
	CG = af8
ly:
	CH = 0
	if CH <= CG {
		goto lz
	}
	cC = e9
	cD = 504
	cE = CH
	goto u
aK:
	G = c
	H = g
	I = h
	J = cg
	K = n5
	goto d
lx:
	af9 = m.Env.PyObject_SetItem(m, c, CF, e9)
	a = m.M
	CG = af9
	goto ly
lz:
	CI = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < CI {
		goto eK
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = CJ
	if CJ != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
eK:
	iF = m.G1
	aga = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[244])))
	CK = 0
	agb = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[79])))
	agc = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[1])))
	agd = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[245])))
	gI = Fn9800(m, iF+838144, 1, aga, CK, agb, agc, agd)
	a = m.M
	if gI == CK {
		goto eL
	}
	age = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gI
	CL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CL
	agf = m.G1
	agg = *(*int32)(unsafe.Add(a, uint32(agf)+uint32(_consts[103])))
	fa = Fn9801(m, agg, b+52, -2147483647, CL)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < CM {
		goto eM
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = CN
	if CN != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
eM:
	if fa == 0 {
		goto eL
	}
	agh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agi = m.G23
	agj = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(agj)+uint32(_consts[246])))
	if agh != agi {
		goto lA
	}
	agk = m.Env.PyDict_SetItem(m, c, CO, fa)
	a = m.M
	CP = agk
lB:
	CQ = 0
	if CQ <= CP {
		goto lC
	}
	cC = fa
	cD = 513
	cE = CQ
	goto u
eL:
	lV = 0
	ag = lV
	ah = c
	ai = lV
	aj = g
	ak = h
	al = lV
	am = 513
	an = lV
	goto i
lA:
	agl = m.Env.PyObject_SetItem(m, c, CO, fa)
	a = m.M
	CP = agl
	goto lB
lC:
	CR = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < CR {
		goto eN
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = CS
	if CS != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
eN:
	dn = m.Env.PyDict_New(m)
	a = m.M
	if dn == 0 {
		aM = 521
		goto j
	}
	CT = 0
	CU = m.G1
	agm = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[81])))
	agn = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[247])))
	ago = m.Env.PyDict_SetItem(m, dn, agm, agn)
	a = m.M
	if ago < CT {
		Oq = CT
		goto eO
	}
	lr = 0
	iG = m.G1
	agp = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[248])))
	agq = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[79])))
	agr = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[1])))
	ags = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[249])))
	fb = Fn9800(m, iG+838160, lr, agp, lr, agq, agr, ags)
	a = m.M
	if fb == lr {
		Oq = lr
		goto eO
	}
	agt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+76)) = dn
	iH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < iH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = iH + 1
	if iH == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = iH
	if iH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aM:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n6
	agu = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(agu)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fb
	fc = Fn9801(m, agv, b+52, -2147483647, n6)
	a = m.M
	CV = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < CV {
		goto eP
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = CW
	if CW != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
eP:
	if fc != 0 {
		goto lD
	}
	G = c
	H = g
	I = h
	J = n6
	K = 521
	goto d
eO:
	g7 = dn
	g8 = Oq
	g9 = 521
	goto F
lD:
	agw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agx = m.G23
	agy = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(agy)+uint32(_consts[73])))
	if agw != agx {
		goto lE
	}
	agz = m.Env.PyDict_SetItem(m, c, CX, fc)
	a = m.M
	CY = agz
lF:
	CZ = 0
	if CZ <= CY {
		goto lG
	}
	cC = fc
	cD = 521
	cE = CZ
	goto u
lE:
	agA = m.Env.PyObject_SetItem(m, c, CX, fc)
	a = m.M
	CY = agA
	goto lF
lG:
	C0 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < C0 {
		goto eQ
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = C1
	if C1 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
eQ:
	ch = m.Env.PyDict_New(m)
	a = m.M
	if ch == 0 {
		aM = 545
		goto j
	}
	C2 = 0
	C3 = m.G1
	agB = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[250])))
	agC = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[82])))
	agD = m.Env.PyDict_SetItem(m, ch, agB, agC)
	a = m.M
	if agD < C2 {
		pR = C2
		goto aN
	}
	C4 = 0
	C5 = m.G1
	agE = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[81])))
	agF = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[247])))
	agG = m.Env.PyDict_SetItem(m, ch, agE, agF)
	a = m.M
	if agG < C4 {
		pR = C4
		goto aN
	}
	n7 = 0
	iI = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[251])))
	agI = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[79])))
	agJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[1])))
	agK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[252])))
	fd = Fn9800(m, iI+838176, 1, agH, n7, agI, agJ, agK)
	a = m.M
	if fd == n7 {
		pR = n7
		goto aN
	}
	agL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+76)) = ch
	iJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = iJ + 1
	if iJ == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = iJ
	if iJ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aO:
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n8
	agM = m.G1
	agN = *(*int32)(unsafe.Add(a, uint32(agM)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fd
	fe = Fn9801(m, agN, b+52, -2147483647, n8)
	a = m.M
	C6 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < C6 {
		goto eR
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = C7
	if C7 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
eR:
	if fe != 0 {
		goto lH
	}
	G = c
	H = g
	I = h
	J = n8
	K = 545
	goto d
aN:
	pS = 0
	S = c
	T = pS
	D = ch
	U = pR
	V = g
	W = h
	X = pS
	Y = 545
	Z = pS
	goto f
lH:
	agO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agP = m.G23
	agQ = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(agQ)+uint32(_consts[253])))
	if agO != agP {
		goto lI
	}
	agR = m.Env.PyDict_SetItem(m, c, C8, fe)
	a = m.M
	C9 = agR
lJ:
	Da = 0
	if Da <= C9 {
		goto lK
	}
	OA = Da
	OB = fe
	OC = 545
	OD = 0
	goto ef
lI:
	agS = m.Env.PyObject_SetItem(m, c, C8, fe)
	a = m.M
	C9 = agS
	goto lJ
lK:
	Db = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < Db {
		goto eS
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = Dc
	if Dc != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
eS:
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		aM = 552
		goto j
	}
	Dd = m.G1
	agT = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[250])))
	agU = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[220])))
	agV = m.Env.PyDict_SetItem(m, bI, agT, agU)
	a = m.M
	if agV < 0 {
		goto eT
	}
	De = m.G1
	agW = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[81])))
	agX = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[82])))
	agY = m.Env.PyDict_SetItem(m, bI, agW, agX)
	a = m.M
	if agY < 0 {
		goto eT
	}
	iK = m.G1
	Df = 0
	agZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[254])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[79])))
	ag1 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[1])))
	ag2 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[255])))
	ci = Fn9800(m, iK+838192, Df, agZ, Df, ag0, ag1, ag2)
	a = m.M
	if ci != 0 {
		goto lL
	}
	cC = bI
	cD = 552
	cE = 0
	goto u
eT:
	pV = bI
	pW = 552
	goto ay
lL:
	ag3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = bI
	iL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iL + 1
	if iL == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iL
	if iL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aP:
	ag4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag5 = m.G23
	ag6 = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(ag6)+uint32(_consts[256])))
	if ag4 != ag5 {
		goto lM
	}
	ag7 = m.Env.PyDict_SetItem(m, c, Dg, ci)
	a = m.M
	Dh = ag7
lN:
	Di = 0
	if Di <= Dh {
		goto lO
	}
	L = ci
	N = c
	O = g
	P = h
	Q = Di
	R = 552
	goto e
lM:
	ag8 = m.Env.PyObject_SetItem(m, c, Dg, ci)
	a = m.M
	Dh = ag8
	goto lN
lO:
	Dj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < Dj {
		goto eU
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = Dk
	if Dk != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
eU:
	n9 = 558
	do = m.Env.PyDict_New(m)
	a = m.M
	if do == 0 {
		aM = n9
		goto j
	}
	Dl = m.G1
	ag9 = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[81])))
	aha = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[82])))
	ahb = m.Env.PyDict_SetItem(m, do, ag9, aha)
	a = m.M
	if ahb < 0 {
		goto eV
	}
	iM = m.G1
	oa = 0
	ahc = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[257])))
	ahd = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[79])))
	ahe = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[1])))
	ahf = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[258])))
	ff = Fn9800(m, iM+838208, oa, ahc, oa, ahd, ahe, ahf)
	a = m.M
	if ff == oa {
		goto eV
	}
	ahg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+76)) = do
	iN = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = iN + 1
	if iN == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = iN
	if iN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aQ:
	Dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dm
	ahh = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	fg = Fn9801(m, ahi, b+52, -2147483647, Dm)
	a = m.M
	Dn = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < Dn {
		goto eW
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = Do
	if Do != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
eW:
	if fg == 0 {
		aM = n9
		goto j
	}
	ahj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahk = m.G23
	ahl = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[89])))
	if ahj != ahk {
		goto lP
	}
	ahm = m.Env.PyDict_SetItem(m, c, Dp, fg)
	a = m.M
	Dq = ahm
lQ:
	Dr = 0
	if Dr <= Dq {
		goto lR
	}
	L = fg
	N = c
	O = g
	P = h
	Q = Dr
	R = 558
	goto e
eV:
	G = c
	H = g
	I = h
	J = do
	K = n9
	goto d
lP:
	ahn = m.Env.PyObject_SetItem(m, c, Dp, fg)
	a = m.M
	Dq = ahn
	goto lQ
lR:
	Ds = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Ds {
		goto eX
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Dt
	if Dt != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
eX:
	iO = m.G1
	ob = 0
	aho = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[259])))
	ahp = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[79])))
	ahq = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	ahr = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[260])))
	gJ = Fn9800(m, iO+838224, ob, aho, ob, ahp, ahq, ahr)
	a = m.M
	if gJ == ob {
		goto eY
	}
	ahs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gJ
	Du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Du
	aht = m.G1
	ahu = *(*int32)(unsafe.Add(a, uint32(aht)+uint32(_consts[88])))
	fh = Fn9801(m, ahu, b+52, -2147483647, Du)
	a = m.M
	Dv = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < Dv {
		goto eZ
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = Dw
	if Dw != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
eZ:
	if fh == 0 {
		goto eY
	}
	ahv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahw = m.G23
	ahx = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[261])))
	if ahv != ahw {
		goto lS
	}
	ahy = m.Env.PyDict_SetItem(m, c, Dx, fh)
	a = m.M
	Dy = ahy
lT:
	Dz = 0
	if Dz <= Dy {
		goto lU
	}
	L = fh
	N = c
	O = g
	P = h
	Q = Dz
	R = 563
	goto e
eY:
	lU = 0
	ag = lU
	ah = c
	ai = lU
	aj = g
	ak = h
	al = lU
	am = 563
	an = lU
	goto i
lS:
	ahz = m.Env.PyObject_SetItem(m, c, Dx, fh)
	a = m.M
	Dy = ahz
	goto lT
lU:
	DA = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < DA {
		goto e0
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = DB
	if DB != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
e0:
	dp = m.Env.PyDict_New(m)
	a = m.M
	if dp == 0 {
		aM = 568
		goto j
	}
	DC = 0
	DD = m.G1
	ahA = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[81])))
	ahB = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[82])))
	ahC = m.Env.PyDict_SetItem(m, dp, ahA, ahB)
	a = m.M
	if ahC < DC {
		Op = DC
		goto e1
	}
	ls = 0
	iP = m.G1
	ahD = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[262])))
	ahE = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[79])))
	ahF = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[1])))
	ahG = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[263])))
	fi = Fn9800(m, iP+838240, ls, ahD, ls, ahE, ahF, ahG)
	a = m.M
	if fi == ls {
		Op = ls
		goto e1
	}
	ahH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+76)) = dp
	iQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < iQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = iQ + 1
	if iQ == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = iQ
	if iQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aR:
	oc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oc
	ahI = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(ahI)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fi
	fj = Fn9801(m, ahJ, b+52, -2147483647, oc)
	a = m.M
	DE = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < DE {
		goto e2
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = DF
	if DF != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
e2:
	if fj != 0 {
		goto lV
	}
	G = c
	H = g
	I = h
	J = oc
	K = 568
	goto d
e1:
	pQ = 0
	S = c
	T = pQ
	D = dp
	U = Op
	V = g
	W = h
	X = pQ
	Y = 568
	Z = pQ
	goto f
lV:
	ahK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahL = m.G23
	ahM = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(ahM)+uint32(_consts[76])))
	if ahK != ahL {
		goto lW
	}
	ahN = m.Env.PyDict_SetItem(m, c, DG, fj)
	a = m.M
	DH = ahN
lX:
	DI = 0
	if DI <= DH {
		goto lY
	}
	L = fj
	N = c
	O = g
	P = h
	Q = DI
	R = 568
	goto e
lW:
	ahO = m.Env.PyObject_SetItem(m, c, DG, fj)
	a = m.M
	DH = ahO
	goto lX
lY:
	DJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < DJ {
		goto e3
	}
	DK = DJ + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = DK
	if DK != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
e3:
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		aM = 573
		goto j
	}
	DL = m.G1
	ahP = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[81])))
	ahQ = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[170])))
	ahR = m.Env.PyDict_SetItem(m, cj, ahP, ahQ)
	a = m.M
	if !(0 <= ahR) {
		pV = cj
		pW = 573
		goto ay
	}
	iR = m.G1
	DM = 0
	ahS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[264])))
	ahT = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[79])))
	ahU = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[1])))
	ahV = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[265])))
	fk = Fn9800(m, iR+838256, DM, ahS, DM, ahT, ahU, ahV)
	a = m.M
	if fk == 0 {
		cC = cj
		cD = 573
		cE = 0
		goto u
	}
	ahW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+76)) = cj
	iS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iS + 1
	if iS == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iS
	if iS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aS:
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = od
	ahX = m.G1
	ahY = *(*int32)(unsafe.Add(a, uint32(ahX)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	fl = Fn9801(m, ahY, b+52, -2147483647, od)
	a = m.M
	DN = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < DN {
		goto e4
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = DO
	if DO != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
e4:
	if fl == 0 {
		G = c
		H = g
		I = h
		J = od
		K = 573
		goto d
	}
	ahZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah0 = m.G23
	ah1 = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(ah1)+uint32(_consts[71])))
	if ahZ != ah0 {
		goto lZ
	}
	ah2 = m.Env.PyDict_SetItem(m, c, DP, fl)
	a = m.M
	DQ = ah2
l0:
	DR = 0
	if DR <= DQ {
		goto l1
	}
	L = fl
	N = c
	O = g
	P = h
	Q = DR
	R = 573
	goto e
lZ:
	ah3 = m.Env.PyObject_SetItem(m, c, DP, fl)
	a = m.M
	DQ = ah3
	goto l0
l1:
	DS = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < DS {
		goto e5
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = DT
	if DT != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
e5:
	oe = 583
	dq = m.Env.PyDict_New(m)
	a = m.M
	if dq == 0 {
		aM = oe
		goto j
	}
	DU = m.G1
	ah4 = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[81])))
	ah5 = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[266])))
	ah6 = m.Env.PyDict_SetItem(m, dq, ah4, ah5)
	a = m.M
	if ah6 < 0 {
		goto e6
	}
	iT = m.G1
	of = 0
	ah7 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[267])))
	ah8 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[79])))
	ah9 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[1])))
	aia = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[268])))
	fm = Fn9800(m, iT+838272, of, ah7, of, ah8, ah9, aia)
	a = m.M
	if fm == of {
		goto e6
	}
	aib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+76)) = dq
	iU = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iU + 1
	if iU == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iU
	if iU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aT:
	DV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DV
	aic = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	fn = Fn9801(m, aid, b+52, -2147483647, DV)
	a = m.M
	DW = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < DW {
		goto e7
	}
	DX = DW + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = DX
	if DX != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
e7:
	if fn == 0 {
		aM = oe
		goto j
	}
	aie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aif = m.G23
	aig = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[72])))
	if aie != aif {
		goto l2
	}
	aih = m.Env.PyDict_SetItem(m, c, DY, fn)
	a = m.M
	DZ = aih
l3:
	D0 = 0
	if D0 <= DZ {
		goto l4
	}
	L = fn
	N = c
	O = g
	P = h
	Q = D0
	R = 583
	goto e
e6:
	G = c
	H = g
	I = h
	J = dq
	K = oe
	goto d
l2:
	aii = m.Env.PyObject_SetItem(m, c, DY, fn)
	a = m.M
	DZ = aii
	goto l3
l4:
	D1 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < D1 {
		goto e8
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = D2
	if D2 != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
e8:
	og = 0
	iV = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[269])))
	aik = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[79])))
	ail = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[1])))
	aim = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[270])))
	dr = Fn9800(m, iV+838288, og, aij, og, aik, ail, aim)
	a = m.M
	if dr == 0 {
		G = c
		H = g
		I = h
		J = og
		K = 626
		goto d
	}
	ain = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	aio = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aip = m.G23
	aiq = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[271])))
	if aio != aip {
		goto l5
	}
	air = m.Env.PyDict_SetItem(m, c, D3, dr)
	a = m.M
	D4 = air
l6:
	D5 = 0
	if D5 <= D4 {
		goto l7
	}
	L = dr
	N = c
	O = g
	P = h
	Q = D5
	R = 626
	goto e
l5:
	ais = m.Env.PyObject_SetItem(m, c, D3, dr)
	a = m.M
	D4 = ais
	goto l6
l7:
	D6 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < D6 {
		goto e9
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = D7
	if D7 != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
e9:
	oh = 0
	iW = m.G1
	ait = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[272])))
	aiu = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[79])))
	aiv = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[1])))
	aiw = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[273])))
	ds = Fn9800(m, iW+838304, oh, ait, oh, aiu, aiv, aiw)
	a = m.M
	if ds == 0 {
		G = c
		H = g
		I = h
		J = oh
		K = 633
		goto d
	}
	aix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	aiy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiz = m.G23
	aiA = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[274])))
	if aiy != aiz {
		goto l8
	}
	aiB = m.Env.PyDict_SetItem(m, c, D8, ds)
	a = m.M
	D9 = aiB
l9:
	Ea = 0
	if Ea <= D9 {
		goto ma
	}
	L = ds
	N = c
	O = g
	P = h
	Q = Ea
	R = 633
	goto e
l8:
	aiC = m.Env.PyObject_SetItem(m, c, D8, ds)
	a = m.M
	D9 = aiC
	goto l9
ma:
	Eb = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Eb {
		goto fa
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Ec
	if Ec != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
fa:
	oi = 0
	iX = m.G1
	aiD = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[275])))
	aiE = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[79])))
	aiF = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1])))
	aiG = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[276])))
	dt = Fn9800(m, iX+838320, oi, aiD, oi, aiE, aiF, aiG)
	a = m.M
	if dt == 0 {
		G = c
		H = g
		I = h
		J = oi
		K = 661
		goto d
	}
	aiH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	aiI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiJ = m.G23
	aiK = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[277])))
	if aiI != aiJ {
		goto mb
	}
	aiL = m.Env.PyDict_SetItem(m, c, Ed, dt)
	a = m.M
	Ee = aiL
mc:
	Ef = 0
	if Ef <= Ee {
		goto md
	}
	L = dt
	N = c
	O = g
	P = h
	Q = Ef
	R = 661
	goto e
mb:
	aiM = m.Env.PyObject_SetItem(m, c, Ed, dt)
	a = m.M
	Ee = aiM
	goto mc
md:
	Eg = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Eg {
		goto fb
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Eh
	if Eh != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
fb:
	du = m.Env.PyDict_New(m)
	a = m.M
	if du == 0 {
		aM = 676
		goto j
	}
	Ei = 0
	Ej = m.G1
	aiN = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[81])))
	aiO = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[278])))
	aiP = m.Env.PyDict_SetItem(m, du, aiN, aiO)
	a = m.M
	if aiP < Ei {
		Oo = Ei
		goto fc
	}
	lt = 0
	iY = m.G1
	aiQ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[279])))
	aiR = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[79])))
	aiS = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[1])))
	aiT = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[280])))
	fo = Fn9800(m, iY+838336, lt, aiQ, lt, aiR, aiS, aiT)
	a = m.M
	if fo == lt {
		Oo = lt
		goto fc
	}
	aiU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+76)) = du
	iZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < iZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = iZ + 1
	if iZ == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = iZ
	if iZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
aU:
	oj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oj
	aiV = m.G1
	aiW = *(*int32)(unsafe.Add(a, uint32(aiV)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	fp = Fn9801(m, aiW, b+52, -2147483647, oj)
	a = m.M
	Ek = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < Ek {
		goto fd
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = El
	if El != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
fd:
	if fp != 0 {
		goto me
	}
	G = c
	H = g
	I = h
	J = oj
	K = 676
	goto d
fc:
	pP = 0
	S = c
	T = pP
	D = du
	U = Oo
	V = g
	W = h
	X = pP
	Y = 676
	Z = pP
	goto f
me:
	aiX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiY = m.G23
	aiZ = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(aiZ)+uint32(_consts[75])))
	if aiX != aiY {
		goto mf
	}
	ai0 = m.Env.PyDict_SetItem(m, c, Em, fp)
	a = m.M
	En = ai0
mg:
	Eo = 0
	if Eo <= En {
		goto mh
	}
	L = fp
	N = c
	O = g
	P = h
	Q = Eo
	R = 676
	goto e
mf:
	ai1 = m.Env.PyObject_SetItem(m, c, Em, fp)
	a = m.M
	En = ai1
	goto mg
mh:
	Ep = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < Ep {
		goto fe
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = Eq
	if Eq != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
fe:
	ok = 0
	i0 = m.G1
	ai2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[281])))
	ai3 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[79])))
	ai4 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[1])))
	ai5 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[282])))
	dv = Fn9800(m, i0+838352, ok, ai2, ok, ai3, ai4, ai5)
	a = m.M
	if dv == 0 {
		G = c
		H = g
		I = h
		J = ok
		K = 682
		goto d
	}
	ai6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	ai7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai8 = m.G23
	ai9 = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(ai9)+uint32(_consts[283])))
	if ai7 != ai8 {
		goto mi
	}
	aja = m.Env.PyDict_SetItem(m, c, Er, dv)
	a = m.M
	Es = aja
mj:
	Et = 0
	if Et <= Es {
		goto mk
	}
	L = dv
	N = c
	O = g
	P = h
	Q = Et
	R = 682
	goto e
mi:
	ajb = m.Env.PyObject_SetItem(m, c, Er, dv)
	a = m.M
	Es = ajb
	goto mj
mk:
	Eu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Eu {
		goto ff
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Ev
	if Ev != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
ff:
	ol = 0
	i1 = m.G1
	ajc = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[284])))
	ajd = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[79])))
	aje = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[1])))
	ajf = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[285])))
	dw = Fn9800(m, i1+838368, ol, ajc, ol, ajd, aje, ajf)
	a = m.M
	if dw == 0 {
		G = c
		H = g
		I = h
		J = ol
		K = 685
		goto d
	}
	ajg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	ajh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aji = m.G23
	ajj = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(ajj)+uint32(_consts[286])))
	if ajh != aji {
		goto ml
	}
	ajk = m.Env.PyDict_SetItem(m, c, Ew, dw)
	a = m.M
	Ex = ajk
mm:
	Ey = 0
	if Ey <= Ex {
		goto mn
	}
	g7 = dw
	g8 = Ey
	g9 = 685
	goto F
ml:
	ajl = m.Env.PyObject_SetItem(m, c, Ew, dw)
	a = m.M
	Ex = ajl
	goto mm
mn:
	Ez = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < Ez {
		goto fg
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = EA
	if EA != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
fg:
	EB = 0
	i2 = m.G1
	ajm = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[287])))
	ajn = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[79])))
	ajo = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	ajp = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[288])))
	fq = Fn9800(m, i2+838384, 2, ajm, EB, ajn, ajo, ajp)
	a = m.M
	if fq == 0 {
		km = c
		kn = EB
		ko = g
		kp = h
		kq = 0
		kr = 689
		goto G
	}
	ajq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	fr = Fn9804(m, fq)
	a = m.M
	if fr == 0 {
		g7 = fq
		g8 = 0
		g9 = 689
		goto F
	}
	EC = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < EC {
		goto fh
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ED
	if ED != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
fh:
	ajr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajs = m.G23
	ajt = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(ajt)+uint32(_consts[289])))
	if ajr != ajs {
		goto mo
	}
	aju = m.Env.PyDict_SetItem(m, c, EE, fr)
	a = m.M
	EF = aju
mp:
	EG = 0
	if EG <= EF {
		goto mq
	}
	km = c
	kn = EG
	ko = g
	kp = h
	kq = fr
	kr = 689
	goto G
mo:
	ajv = m.Env.PyObject_SetItem(m, c, EE, fr)
	a = m.M
	EF = ajv
	goto mp
mq:
	EH = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < EH {
		goto fi
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = EI
	if EI != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
fi:
	i3 = m.G1
	ajw = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[290])))
	EJ = 0
	ajx = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[79])))
	ajy = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	ajz = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[291])))
	gK = Fn9800(m, i3+838400, 1, ajw, EJ, ajx, ajy, ajz)
	a = m.M
	if gK == EJ {
		goto fj
	}
	ajA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gK
	EK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EK
	ajB = m.G1
	ajC = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[103])))
	fs = Fn9801(m, ajC, b+52, -2147483647, EK)
	a = m.M
	EL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < EL {
		goto fk
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = EM
	if EM != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
fk:
	if fs == 0 {
		goto fj
	}
	ajD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajE = m.G23
	ajF = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(ajF)+uint32(_consts[292])))
	if ajD != ajE {
		goto mr
	}
	ajG = m.Env.PyDict_SetItem(m, c, EN, fs)
	a = m.M
	EO = ajG
ms:
	if 0 <= EO {
		goto mt
	}
	On = fs
mu:
	pO = 0
	ag = pO
	ah = c
	ai = pO
	aj = g
	ak = h
	al = On
	am = 693
	an = pO
	goto i
fj:
	On = 0
	goto mu
mr:
	ajH = m.Env.PyObject_SetItem(m, c, EN, fs)
	a = m.M
	EO = ajH
	goto ms
mt:
	EP = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < EP {
		goto fl
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = EQ
	if EQ != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
fl:
	i4 = m.G1
	om = 0
	ajI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[293])))
	ajJ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[79])))
	ajK = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[1])))
	ajL = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[294])))
	gL = Fn9800(m, i4+838416, om, ajI, om, ajJ, ajK, ajL)
	a = m.M
	if gL == om {
		goto fm
	}
	ajM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gL
	ER = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ER
	ajN = m.G1
	ajO = *(*int32)(unsafe.Add(a, uint32(ajN)+uint32(_consts[88])))
	ft = Fn9801(m, ajO, b+52, -2147483647, ER)
	a = m.M
	ES = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < ES {
		goto fn
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = ET
	if ET != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
fn:
	if ft == 0 {
		goto fm
	}
	ajP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajQ = m.G23
	ajR = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[295])))
	if ajP != ajQ {
		goto mv
	}
	ajS = m.Env.PyDict_SetItem(m, c, EU, ft)
	a = m.M
	EV = ajS
mw:
	if 0 <= EV {
		goto mx
	}
	Om = ft
my:
	pN = 0
	ag = pN
	ah = c
	ai = pN
	aj = g
	ak = h
	al = Om
	am = 728
	an = pN
	goto i
fm:
	Om = 0
	goto my
mv:
	ajT = m.Env.PyObject_SetItem(m, c, EU, ft)
	a = m.M
	EV = ajT
	goto mw
mx:
	EW = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < EW {
		goto fo
	}
	EX = EW + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = EX
	if EX != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
fo:
	i5 = m.G1
	EY = 0
	ajU = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[296])))
	ajV = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[79])))
	ajW = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[1])))
	ajX = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[297])))
	dx = Fn9800(m, i5+838432, EY, ajU, EY, ajV, ajW, ajX)
	a = m.M
	if dx != 0 {
		goto mz
	}
	Ol = 0
mA:
	pM = 0
	ag = pM
	ah = c
	ai = pM
	aj = g
	ak = h
	al = Ol
	am = 732
	an = pM
	goto i
mz:
	ajY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	ajZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj0 = m.G23
	aj1 = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(aj1)+uint32(_consts[298])))
	if ajZ != aj0 {
		goto mB
	}
	aj2 = m.Env.PyDict_SetItem(m, c, EZ, dx)
	a = m.M
	E0 = aj2
mC:
	if 0 <= E0 {
		goto mD
	}
	Ol = dx
	goto mA
mB:
	aj3 = m.Env.PyObject_SetItem(m, c, EZ, dx)
	a = m.M
	E0 = aj3
	goto mC
mD:
	E1 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < E1 {
		goto fp
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = E2
	if E2 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
fp:
	E3 = m.G1
	aj4 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[65])))
	aj5 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[4])))
	fu = Fn9802(m, g, aj4, aj5, c, h, 1)
	a = m.M
	if fu == 0 {
		E4 = 0
		OO = c
		OP = E4
		OQ = g
		OR = E4
		goto ea
	}
	aj6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	E5 = m.G1
	aj7 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[1])))
	aj8 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[65])))
	aj9 = m.Env.PyDict_SetItem(m, aj7, aj8, fu)
	a = m.M
	if !(0 <= aj9) {
		pY = c
		pZ = g
		p0 = fu
		goto ax
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < E6 {
		goto fq
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = E7
	if E7 != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
fq:
	E8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E8 {
		goto fr
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E9
	if E9 != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fr:
	Fa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Fa {
		goto fs
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Fb
	if Fb != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
fs:
	Fc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Fc {
		goto ft
	}
	Fd = Fc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Fd
	if Fd != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ft:
	aka = m.G1
	akb = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[33])))
	gM = Fn9803(m, akb)
	a = m.M
	if gM == 0 {
		e = 742
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gM
	aI = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aI != 0 {
		goto mE
	}
	Oe = 0
	Of = gM
mF:
	Og = 0
	Oh = Og
	Oi = Oe
	Oj = Of
	Ok = Og
mG:
	pL = 0
	ag = pL
	ah = Oh
	ai = pL
	aj = Oi
	ak = Oj
	al = Ok
	am = 742
	an = pL
	goto i
mE:
	Fe = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < Fe {
		goto fu
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = Ff
	if Ff != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
fu:
	Fg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Fg {
		goto mH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = Fg + 1
mH:
	ab = Fn9797(m, aI)
	a = m.M
	if ab == 0 {
		Oe = aI
		Of = aI
		goto mF
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Fh {
		goto fv
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Fi
	if Fi != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
fv:
	Fj = 0
	aQ = Fn9798(m, Fj, ab)
	a = m.M
	if aQ == 0 {
		on = 0
		av = Fj
		aw = ab
		ax = on
		ay = aI
		az = on
		aA = 742
		aB = on
		goto k
	}
	oo = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[66])))
	akc = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[79])))
	akd = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[299])))
	y = Fn9799(m, aQ, ab, Fk, Fk, 0, akc, akd)
	a = m.M
	if y != 0 {
		goto mI
	}
	lS = aI
	lT = 0
aV:
	Oh = ab
	Oi = lS
	Oj = aQ
	Ok = lT
	goto mG
mI:
	if ab == aI {
		goto mJ
	}
	ake = m.G1
	akf = m.Env.PyDict_SetItemString(m, y, ake+79663, aI)
	a = m.M
	if !(0 <= akf) {
		lS = aI
		lT = y
		goto aV
	}
mJ:
	Fl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Fl {
		goto fw
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Fm
	if Fm != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
fw:
	Fn = 0
	i6 = m.G1
	akg = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[4])))
	akh = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[300])))
	aki = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[301])))
	akj = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[79])))
	akk = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[302])))
	ap = Fn9799(m, Fn, akg, akh, aki, Fn, akj, akk)
	a = m.M
	if ap != 0 {
		goto mK
	}
	FH = 0
mL:
	or = 0
	ag = or
	ah = ab
	ai = or
	aj = FH
	ak = aQ
	al = y
	am = 750
	an = or
	goto i
Q:
	km = ab
	kn = lQ
	ko = ap
	kp = aQ
	kq = y
	kr = lR
	goto G
aW:
	bn = pI
	bs = ab
	bt = 0
	bu = pJ
	bv = ap
	bw = aQ
	bx = y
	by = pK
	goto t
fx:
	Od = 0
	S = ab
	T = Od
	D = dz
	U = Oc
	V = ap
	W = aQ
	X = y
	Y = 782
	Z = Od
	goto f
mM:
	akU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	akV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	akW = m.G23
	akX = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(akX)+uint32(_consts[300])))
	if akV != akW {
		goto mN
	}
	akY = m.Env.PyDict_SetItem(m, y, FI, dA)
	a = m.M
	FJ = akY
mO:
	FK = 0
	if FK <= FJ {
		goto mP
	}
	pI = dA
	pJ = FK
	pK = 750
	goto aW
mK:
	akl = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	akm = m.G23
	akn = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(akn)+uint32(_consts[89])))
	if akl != akm {
		goto mQ
	}
	ako = m.G5
	akp = m.Env.PyDict_SetItem(m, ap, Fo, ako)
	a = m.M
	Fp = akp
mR:
	Fq = 0
	if Fq <= Fp {
		goto mS
	}
	lQ = Fq
	lR = 773
	goto Q
mQ:
	akq = m.G5
	akr = m.Env.PyObject_SetItem(m, ap, Fo, akq)
	a = m.M
	Fp = akr
	goto mR
mS:
	op = 0
	i7 = m.G1
	aks = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[303])))
	akt = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[79])))
	aku = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	akv = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[304])))
	dy = Fn9800(m, i7+838448, op, aks, op, akt, aku, akv)
	a = m.M
	if dy == 0 {
		lQ = op
		lR = 779
		goto Q
	}
	akw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	akx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aky = m.G23
	akz = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[127])))
	if akx != aky {
		goto mT
	}
	akA = m.Env.PyDict_SetItem(m, ap, Fr, dy)
	a = m.M
	Fs = akA
mU:
	Ft = 0
	if Ft <= Fs {
		goto mV
	}
	pI = dy
	pJ = Ft
	pK = 779
	goto aW
mT:
	akB = m.Env.PyObject_SetItem(m, ap, Fr, dy)
	a = m.M
	Fs = akB
	goto mU
mV:
	Fu = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Fu {
		goto fy
	}
	Fv = Fu + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Fv
	if Fv != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
fy:
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz == 0 {
		lQ = 0
		lR = 782
		goto Q
	}
	Fw = 0
	Fx = m.G1
	akC = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[81])))
	akD = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[135])))
	akE = m.Env.PyDict_SetItem(m, dz, akC, akD)
	a = m.M
	if akE < Fw {
		Oc = Fw
		goto fx
	}
	lu = 0
	i8 = m.G1
	akF = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[305])))
	akG = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[79])))
	akH = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	akI = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[306])))
	fv = Fn9800(m, i8+838464, lu, akF, lu, akG, akH, akI)
	a = m.M
	if fv == lu {
		Oc = lu
		goto fx
	}
	akJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+76)) = dz
	i9 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < i9 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = i9 + 1
	if i9 == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = i9
	if i9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aX:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oq
	akK = m.G1
	akL = *(*int32)(unsafe.Add(a, uint32(akK)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	fw = Fn9801(m, akL, b+52, -2147483647, oq)
	a = m.M
	Fy = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Fy {
		goto fz
	}
	Fz = Fy + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = Fz
	if Fz != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
fz:
	if fw == 0 {
		lQ = oq
		lR = 782
		goto Q
	}
	akM = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	akN = m.G23
	akO = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(akO)+uint32(_consts[223])))
	if akM != akN {
		goto mW
	}
	akP = m.Env.PyDict_SetItem(m, ap, FA, fw)
	a = m.M
	FB = akP
mX:
	FC = 0
	if FC <= FB {
		goto mY
	}
	pI = fw
	pJ = FC
	pK = 782
	goto aW
mW:
	akQ = m.Env.PyObject_SetItem(m, ap, FA, fw)
	a = m.M
	FB = akQ
	goto mX
mY:
	FD = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < FD {
		goto fA
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = FE
	if FE != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
fA:
	FF = m.G1
	akR = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[4])))
	akS = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[300])))
	akT = m.G10
	FG = 0
	dA = Fn9802(m, akT, akS, akR, ap, FG, FG)
	a = m.M
	if dA != 0 {
		goto mM
	}
	FH = ap
	goto mL
mN:
	akZ = m.Env.PyObject_SetItem(m, y, FI, dA)
	a = m.M
	FJ = akZ
	goto mO
mP:
	FL = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < FL {
		goto fB
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = FM
	if FM != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
fB:
	FN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < FN {
		goto fC
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = FO
	if FO != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
fC:
	ak0 = m.G1
	ak1 = *(*int32)(unsafe.Add(a, uint32(ak0)+uint32(_consts[13])))
	dB = Fn9803(m, ak1)
	a = m.M
	if dB != 0 {
		goto mZ
	}
	FP = 0
	N9 = FP
	Oa = FP
m0:
	Ob = 0
	ag = Ob
	ah = ab
	ai = N9
	aj = Oa
	ak = aQ
	al = y
	am = 793
	an = Ob
	goto i
mZ:
	ak2 = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[219])))
	ak3 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	FR = *(*int32)(unsafe.Add(a, uint32(ak3)+72))
	if FR == 0 {
		goto m1
	}
	ak4 = m.T0[FR].(func(*base.Module, int32, int32) int32)(m, dB, FQ)
	a = m.M
	ck = ak4
m2:
	if ck != 0 {
		goto m3
	}
	N9 = dB
	Oa = 0
	goto m0
m1:
	ak5 = m.Env.PyObject_GetAttr(m, dB, FQ)
	a = m.M
	ck = ak5
	goto m2
m3:
	FS = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < FS {
		goto fD
	}
	FT = FS + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = FT
	if FT != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
fD:
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ != 0 {
		goto m4
	}
	os = 0
	N6 = os
	N7 = os
	N8 = os
m5:
	i = N6
	j = ab
	k = N7
	l = ck
	n = 0
	o = aQ
	p = y
	q = 793
	r = N8
	goto b
m4:
	FU = m.G1
	ak6 = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[81])))
	ak7 = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[233])))
	ak8 = m.Env.PyDict_SetItem(m, bJ, ak6, ak7)
	a = m.M
	if ak8 < 0 {
		goto fE
	}
	ja = m.G1
	ot = 0
	ak9 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[307])))
	ala = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[79])))
	alb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	alc = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[308])))
	bl = Fn9800(m, ja+838480, ot, ak9, ot, ala, alb, alc)
	a = m.M
	if bl == ot {
		goto fE
	}
	ald = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	FV = 0
	ale = m.G1
	alf = *(*int32)(unsafe.Add(a, uint32(ale)+uint32(_consts[309])))
	FW = m.Env.PyObject_CallObject(m, alf, FV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+56)) = FW
	if FW != 0 {
		goto m6
	}
	N4 = 793
m7:
	S = ab
	T = bJ
	D = bl
	U = ck
	V = FV
	W = aQ
	X = y
	Y = N4
	Z = 0
	goto f
fE:
	N5 = 0
	N6 = N5
	N7 = bJ
	N8 = N5
	goto m5
m6:
	alg = m.G1
	alh = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[300])))
	FX = m.Env.PyObject_GetItem(m, y, alh)
	a = m.M
	if FX != 0 {
		gN = FX
		goto fF
	}
	ali = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	alj = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[300])))
	FY = Fn9803(m, alj)
	a = m.M
	if FY != 0 {
		gN = FY
		goto fF
	}
	N4 = 794
	goto m7
fF:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	FZ = 0
	F0 = Fn9801(m, gN, b+48|4, -2147483648, FZ)
	a = m.M
	if F0 == 0 {
		S = ab
		T = bJ
		D = bl
		U = ck
		V = FZ
		W = aQ
		X = y
		Y = 794
		Z = gN
		goto f
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < F1 {
		goto fG
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = F2
	if F2 != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
fG:
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = bJ
	alk = *(*int32)(unsafe.Add(a, uint32(bl)+56))
	*(*int32)(unsafe.Add(a, uint32(alk)+8)) = F0
	all = m.G2
	*(*int32)(unsafe.Add(a, uint32(bl)+72)) = all + 5275
	jb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jb + 1
	if jb == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jb
	if jb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aY:
	F3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	fx = Fn9801(m, ck, b+52, -2147483647, F3)
	a = m.M
	F4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < F4 {
		goto fH
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = F5
	if F5 != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
fH:
	F6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < F6 {
		goto fI
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = F7
	if F7 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
fI:
	if fx != 0 {
		goto m8
	}
	N3 = 0
m9:
	G = ab
	H = N3
	I = aQ
	J = y
	K = 793
	goto d
m8:
	alm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aln = m.G23
	alo = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[310])))
	if alm != aln {
		goto na
	}
	alp = m.Env.PyDict_SetItem(m, y, F8, fx)
	a = m.M
	F9 = alp
nb:
	if 0 <= F9 {
		goto nc
	}
	N3 = fx
	goto m9
na:
	alq = m.Env.PyObject_SetItem(m, y, F8, fx)
	a = m.M
	F9 = alq
	goto nb
nc:
	Ga = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < Ga {
		goto fJ
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = Gb
	if Gb != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
fJ:
	alr = m.G1
	als = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[66])))
	Gc = 0
	fy = Fn9802(m, aQ, als, ab, y, Gc, Gc)
	a = m.M
	if fy == 0 {
		lS = 0
		lT = y
		goto aV
	}
	alt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	Gd = m.G1
	alu = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[1])))
	alv = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[66])))
	alw = m.Env.PyDict_SetItem(m, alu, alv, fy)
	a = m.M
	if !(0 <= alw) {
		lS = fy
		lT = y
		goto aV
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < Ge {
		goto fK
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = Gf
	if Gf != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
fK:
	Gg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Gg {
		goto fL
	}
	Gh = Gg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Gh
	if Gh != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
fL:
	Gi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Gi {
		goto fM
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Gj
	if Gj != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
fM:
	Gk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < Gk {
		goto fN
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Gl
	if Gl != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
fN:
	alx = m.G1
	aly = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[51])))
	gO = Fn9803(m, aly)
	a = m.M
	if gO == 0 {
		goto fO
	}
	ou = 0
	jc = m.G1
	alz = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[311])))
	alA = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[79])))
	alB = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	alC = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[312])))
	gP = Fn9800(m, jc+838496, ou, alz, ou, alA, alB, alC)
	a = m.M
	if gP != 0 {
		goto nd
	}
	ac = 0
	ad = ou
	ae = gO
	af = 804
	goto g
fO:
	e = 804
	f = 1
	goto a
nd:
	alD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP
	Gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gm
	gQ = Fn9801(m, gO, b+52, -2147483647, Gm)
	a = m.M
	Gn = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < Gn {
		goto fP
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = Go
	if Go != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
fP:
	Gp = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < Gp {
		goto fQ
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = Gq
	if Gq != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
fQ:
	if gQ == 0 {
		goto fO
	}
	Gr = 0
	Gs = m.G1
	alE = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[1])))
	alF = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[311])))
	alG = m.Env.PyDict_SetItem(m, alE, alF, gQ)
	a = m.M
	if !(Gr <= alG) {
		Gt = 0
		cJ = Gr
		cK = gQ
		cL = Gt
		cM = 804
		cN = Gt
		goto C
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < Gu {
		goto fR
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = Gv
	if Gv != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
fR:
	ov = 0
	lv = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[4])))
	Gw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[313])))
	alI = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[79])))
	alJ = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[314])))
	u = Fn9799(m, ov, alH, Gw, Gw, ov, alI, alJ)
	a = m.M
	if u == 0 {
		e = 818
		f = 1
		goto a
	}
	bq = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bq == 0 {
		Gx = 0
		cJ = ov
		cK = u
		cL = Gx
		cM = 818
		cN = Gx
		goto C
	}
	alK = m.G1
	alL = *(*int32)(unsafe.Add(a, uint32(alK)+uint32(_consts[311])))
	dC = Fn9803(m, alL)
	a = m.M
	if dC == 0 {
		goto fS
	}
	ow = 0
	Gy = 835
	alM = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[16])))
	dD = Fn9803(m, alN)
	a = m.M
	if dD == ow {
		NW = ow
		goto fT
	}
	alO = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(alO)+uint32(_consts[315])))
	alP = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	GA = *(*int32)(unsafe.Add(a, uint32(alP)+72))
	if GA == 0 {
		goto ne
	}
	alQ = m.T0[GA].(func(*base.Module, int32, int32) int32)(m, dD, Gz)
	a = m.M
	gR = alQ
nf:
	if gR != 0 {
		goto ng
	}
	NY = dD
	NZ = ow
	N0 = 0
nh:
	N1 = 0
	i = NY
	j = u
	k = N1
	l = dC
	n = N1
	o = NZ
	p = bq
	q = Gy
	r = N0
	goto b
A:
	ac = u
	ad = fR
	ae = bq
	af = fS
	goto g
fU:
	fR = 0
	fS = N2
	goto A
fS:
	N2 = 834
	goto fU
fT:
	NX = 0
	NY = NX
	NZ = NW
	N0 = NX
	goto nh
ne:
	alR = m.Env.PyObject_GetAttr(m, dD, Gz)
	a = m.M
	gR = alR
	goto nf
ng:
	GB = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < GB {
		goto fV
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = GC
	if GC != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
fV:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	GD = 0
	gS = Fn9801(m, gR, b+52, -2147483648, GD)
	a = m.M
	GE = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < GE {
		goto fW
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = GF
	if GF != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
fW:
	if gS == 0 {
		NW = GD
		goto fT
	}
	GG = 0
	jd = m.G1
	alS = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[316])))
	alT = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[79])))
	alU = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[1])))
	alV = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[317])))
	fz = Fn9800(m, jd+838512, 1, alS, GG, alT, alU, alV)
	a = m.M
	if fz != 0 {
		goto ni
	}
	NR = GG
	NS = gS
	NT = dC
	NU = 834
	NV = 0
nj:
	l4 = NR
	l5 = u
	l6 = NS
	l7 = NT
	l8 = bq
	l9 = NU
	ma = NV
	goto af
ni:
	alW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	alX = m.Env.PyList_Append(m, bq, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fz
	GH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GH
	je = Fn9801(m, gS, b+52, -2147483647, GH)
	a = m.M
	GI = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < GI {
		goto fX
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = GJ
	if GJ != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
fX:
	GK = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < GK {
		goto fY
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = GL
	if GL != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
fY:
	if je != 0 {
		goto nk
	}
	NN = 0
	NO = dC
	NP = Gy
nl:
	NQ = 0
	NR = NN
	NS = NQ
	NT = NO
	NU = NP
	NV = NQ
	goto nj
nk:
	GM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = je
	gT = Fn9801(m, dC, b+52, -2147483647, GM)
	a = m.M
	GN = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < GN {
		goto fZ
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = GO
	if GO != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
fZ:
	GP = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < GP {
		goto f0
	}
	GQ = GP + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = GQ
	if GQ != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
f0:
	if gT == 0 {
		goto fS
	}
	GR = 0
	alY = m.G1
	alZ = *(*int32)(unsafe.Add(a, uint32(alY)+uint32(_consts[318])))
	al0 = Fn9806(m, u, alZ, gT)
	a = m.M
	if GR <= al0 {
		goto nm
	}
	d7 = GR
	d8 = gT
	d9 = 834
B:
	NM = 0
	av = d7
	aw = u
	ax = NM
	ay = d8
	az = bq
	aA = d9
	aB = NM
	goto k
nm:
	GS = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < GS {
		goto f1
	}
	GT = GS + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = GT
	if GT != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
f1:
	ox = 0
	jf = m.G1
	al1 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[319])))
	al2 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[79])))
	al3 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[1])))
	al4 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[320])))
	dE = Fn9800(m, jf+838528, ox, al1, ox, al2, al3, al4)
	a = m.M
	if dE == 0 {
		fR = ox
		fS = 839
		goto A
	}
	al5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
	a = m.M
	al6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al7 = m.G23
	al8 = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(al8)+uint32(_consts[127])))
	if al6 != al7 {
		goto nn
	}
	al9 = m.Env.PyDict_SetItem(m, u, GU, dE)
	a = m.M
	GV = al9
no:
	GW = 0
	if GW <= GV {
		goto np
	}
	d7 = GW
	d8 = dE
	d9 = 839
	goto B
nn:
	ama = m.Env.PyObject_SetItem(m, u, GU, dE)
	a = m.M
	GV = ama
	goto no
np:
	GX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < GX {
		goto f2
	}
	GY = GX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = GY
	if GY != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
f2:
	oy = 0
	jg = m.G1
	amb = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[321])))
	amc = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[79])))
	amd = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[1])))
	ame = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[322])))
	dF = Fn9800(m, jg+838544, oy, amb, oy, amc, amd, ame)
	a = m.M
	if dF == 0 {
		fR = oy
		fS = 842
		goto A
	}
	amf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	amg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amh = m.G23
	ami = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(ami)+uint32(_consts[323])))
	if amg != amh {
		goto nq
	}
	amj = m.Env.PyDict_SetItem(m, u, GZ, dF)
	a = m.M
	G4 = amj
nr:
	G8 = 0
	if G8 <= G4 {
		goto ns
	}
	d7 = G8
	d8 = dF
	d9 = 842
	goto B
nq:
	amk = m.Env.PyObject_SetItem(m, u, GZ, dF)
	a = m.M
	G4 = amk
	goto nr
ns:
	G9 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < G9 {
		goto f3
	}
	Ha = G9 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Ha
	if Ha != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
f3:
	oz = 0
	jh = m.G1
	aml = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[324])))
	amm = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[79])))
	amn = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[1])))
	amo = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[325])))
	dG = Fn9800(m, jh+838560, oz, aml, oz, amm, amn, amo)
	a = m.M
	if dG == 0 {
		fR = oz
		fS = 845
		goto A
	}
	amp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	amq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amr = m.G23
	ams = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(ams)+uint32(_consts[326])))
	if amq != amr {
		goto nt
	}
	amt = m.Env.PyDict_SetItem(m, u, Hb, dG)
	a = m.M
	Hc = amt
nu:
	Hd = 0
	if Hd <= Hc {
		goto nv
	}
	d7 = Hd
	d8 = dG
	d9 = 845
	goto B
nt:
	amu = m.Env.PyObject_SetItem(m, u, Hb, dG)
	a = m.M
	Hc = amu
	goto nu
nv:
	He = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < He {
		goto f4
	}
	Hf = He + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Hf
	if Hf != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
f4:
	oA = 0
	ji = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[327])))
	amw = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[79])))
	amx = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	amy = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[328])))
	dH = Fn9800(m, ji+838576, oA, amv, oA, amw, amx, amy)
	a = m.M
	if dH == 0 {
		fR = oA
		fS = 852
		goto A
	}
	amz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	amA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amB = m.G23
	amC = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(amC)+uint32(_consts[329])))
	if amA != amB {
		goto nw
	}
	amD = m.Env.PyDict_SetItem(m, u, Hg, dH)
	a = m.M
	Hh = amD
nx:
	Hi = 0
	if Hi <= Hh {
		goto ny
	}
	d7 = Hi
	d8 = dH
	d9 = 852
	goto B
nw:
	amE = m.Env.PyObject_SetItem(m, u, Hg, dH)
	a = m.M
	Hh = amE
	goto nx
ny:
	Hj = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < Hj {
		goto f5
	}
	Hk = Hj + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = Hk
	if Hk != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
f5:
	oB = 0
	jj = m.G1
	amF = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[330])))
	amG = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[79])))
	amH = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[1])))
	amI = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[331])))
	dI = Fn9800(m, jj+838592, oB, amF, oB, amG, amH, amI)
	a = m.M
	if dI == 0 {
		fR = oB
		fS = 862
		goto A
	}
	amJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	amK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amL = m.G23
	amM = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(amM)+uint32(_consts[332])))
	if amK != amL {
		goto nz
	}
	amN = m.Env.PyDict_SetItem(m, u, Hl, dI)
	a = m.M
	Hm = amN
nA:
	Hn = 0
	if Hn <= Hm {
		goto nB
	}
	d7 = Hn
	d8 = dI
	d9 = 862
	goto B
nz:
	amO = m.Env.PyObject_SetItem(m, u, Hl, dI)
	a = m.M
	Hm = amO
	goto nA
nB:
	Ho = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Ho {
		goto f6
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = Hp
	if Hp != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
f6:
	jk = m.G1
	oC = 0
	amP = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[333])))
	amQ = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[79])))
	amR = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[1])))
	amS = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[334])))
	gU = Fn9800(m, jk+838608, oC, amP, oC, amQ, amR, amS)
	a = m.M
	if gU == oC {
		goto f7
	}
	amT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gU
	Hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hq
	amU = m.G1
	amV = *(*int32)(unsafe.Add(a, uint32(amU)+uint32(_consts[88])))
	fA = Fn9801(m, amV, b+52, -2147483647, Hq)
	a = m.M
	Hr = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Hr {
		goto f8
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Hs
	if Hs != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
f8:
	if fA == 0 {
		goto f7
	}
	amW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amX = m.G23
	amY = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[335])))
	if amW != amX {
		goto nC
	}
	amZ = m.Env.PyDict_SetItem(m, u, Ht, fA)
	a = m.M
	Hu = amZ
nD:
	Hv = 0
	if Hv <= Hu {
		goto nE
	}
	d7 = Hv
	d8 = fA
	d9 = 865
	goto B
f7:
	pH = 0
	bc = pH
	bd = u
	be = pH
	bf = bq
	bg = 865
	bh = pH
	goto p
nC:
	am0 = m.Env.PyObject_SetItem(m, u, Ht, fA)
	a = m.M
	Hu = am0
	goto nD
nE:
	Hw = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < Hw {
		goto f9
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = Hx
	if Hx != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
f9:
	am1 = m.G1
	am2 = *(*int32)(unsafe.Add(a, uint32(am1)+uint32(_consts[48])))
	gV = Fn9803(m, am2)
	a = m.M
	if gV == 0 {
		goto ga
	}
	oD = 0
	jl = m.G1
	am3 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[336])))
	am4 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[79])))
	am5 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	am6 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[337])))
	gW = Fn9800(m, jl+838624, oD, am3, oD, am4, am5, am6)
	a = m.M
	if gW != 0 {
		goto nF
	}
	NN = oD
	NO = gV
	NP = 871
	goto nl
ga:
	N2 = 871
	goto fU
nF:
	am7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW
	Hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hy
	fB = Fn9801(m, gV, b+52, -2147483647, Hy)
	a = m.M
	Hz = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Hz {
		goto gb
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = HA
	if HA != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
gb:
	HB = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < HB {
		goto gc
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = HC
	if HC != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
gc:
	if fB == 0 {
		goto ga
	}
	am8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	am9 = m.G23
	ana = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(ana)+uint32(_consts[338])))
	if am8 != am9 {
		goto nG
	}
	anb = m.Env.PyDict_SetItem(m, u, HD, fB)
	a = m.M
	HE = anb
nH:
	HF = 0
	if HF <= HE {
		goto nI
	}
	d7 = HF
	d8 = fB
	d9 = 871
	goto B
nG:
	anc = m.Env.PyObject_SetItem(m, u, HD, fB)
	a = m.M
	HE = anc
	goto nH
nI:
	HG = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < HG {
		goto gd
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = HH
	if HH != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
gd:
	HI = m.G1
	and = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[4])))
	ane = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[313])))
	oE = 0
	anf = m.G10
	dJ = Fn9802(m, anf, ane, and, u, oE, oE)
	a = m.M
	if dJ == 0 {
		fR = oE
		fS = 818
		goto A
	}
	ang = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	Fn9807(m, bq, dJ)
	a = m.M
	HJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < HJ {
		goto ge
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = HK
	if HK != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ge:
	HL = 0
	HM = m.G1
	anh = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[1])))
	ani = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[313])))
	anj = m.Env.PyDict_SetItem(m, anh, ani, dJ)
	a = m.M
	if !(HL <= anj) {
		oF = 0
		av = HL
		aw = u
		ax = oF
		ay = dJ
		az = oF
		aA = 818
		aB = oF
		goto k
	}
	HN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < HN {
		goto gf
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = HO
	if HO != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
gf:
	HP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < HP {
		goto gg
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = HQ
	if HQ != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
gg:
	oG = 0
	lw = m.G1
	ank = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[4])))
	HR = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[339])))
	anl = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[79])))
	anm = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[340])))
	aR = Fn9799(m, oG, ank, HR, HR, oG, anl, anm)
	a = m.M
	if aR == 0 {
		e = 876
		f = 1
		goto a
	}
	dK = m.Env.PyDict_New(m)
	a = m.M
	if dK != 0 {
		goto nJ
	}
	pF = oG
	pG = 881
gh:
	NL = 0
	cJ = pF
	cK = aR
	cL = NL
	cM = pG
	cN = NL
	goto C
nJ:
	HS = m.G1
	ann = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[223])))
	ano = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[313])))
	anp = m.Env.PyDict_SetItem(m, dK, ann, ano)
	a = m.M
	if anp < 0 {
		goto gi
	}
	jm = m.G1
	oH = 0
	anq = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[341])))
	anr = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[79])))
	ans = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[1])))
	ant = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[342])))
	cl = Fn9800(m, jm+838640, oH, anq, oH, anr, ans, ant)
	a = m.M
	if cl == oH {
		goto gi
	}
	anu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = dK
	jn = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jn {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jn + 1
	if jn == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jn
	if jn != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aZ:
	anv = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	anw = m.G23
	anx = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(anx)+uint32(_consts[127])))
	if anv != anw {
		goto nK
	}
	anz = m.Env.PyDict_SetItem(m, aR, HT, cl)
	a = m.M
	HU = anz
nL:
	HV = 0
	if HV <= HU {
		goto nM
	}
	ac = aR
	ad = HV
	ae = cl
	af = 881
	goto g
gi:
	lP = 0
	av = lP
	aw = aR
	ax = lP
	ay = dK
	az = lP
	aA = 881
	aB = lP
	goto k
nK:
	anA = m.Env.PyObject_SetItem(m, aR, HT, cl)
	a = m.M
	HU = anA
	goto nL
nM:
	HW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < HW {
		goto gj
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = HX
	if HX != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
gj:
	dL = m.Env.PyDict_New(m)
	a = m.M
	if dL == 0 {
		pF = 0
		pG = 910
		goto gh
	}
	HY = m.G1
	anB = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[343])))
	anC = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[344])))
	anD = m.Env.PyDict_SetItem(m, dL, anB, anC)
	a = m.M
	if anD < 0 {
		goto gk
	}
	jo = m.G1
	oI = 0
	anE = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[345])))
	anF = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[79])))
	anG = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	anH = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[346])))
	cm = Fn9800(m, jo+838656, oI, anE, oI, anF, anG, anH)
	a = m.M
	if cm == oI {
		goto gk
	}
	anI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+76)) = dL
	jp = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jp + 1
	if jp == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jp
	if jp != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
a0:
	anJ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	anK = m.G23
	anL = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(anL)+uint32(_consts[332])))
	if anJ != anK {
		goto nN
	}
	anM = m.Env.PyDict_SetItem(m, aR, HZ, cm)
	a = m.M
	H0 = anM
nO:
	H1 = 0
	if H1 <= H0 {
		goto nP
	}
	NI = H1
	NJ = cm
	NK = 910
nQ:
	pD = 0
	av = NI
	aw = aR
	ax = pD
	ay = NJ
	az = pD
	aA = NK
	aB = pD
	goto k
gk:
	pE = 0
	bc = pE
	bd = aR
	be = pE
	bf = dL
	bg = 910
	bh = pE
	goto p
nN:
	anN = m.Env.PyObject_SetItem(m, aR, HZ, cm)
	a = m.M
	H0 = anN
	goto nO
nP:
	H2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < H2 {
		goto gl
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = H3
	if H3 != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
gl:
	H4 = m.G1
	anO = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[4])))
	anP = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[339])))
	oJ = 0
	anQ = m.G10
	fC = Fn9802(m, anQ, anP, anO, aR, oJ, oJ)
	a = m.M
	if fC == 0 {
		pF = oJ
		pG = 876
		goto gh
	}
	anR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	H5 = 0
	H6 = m.G1
	anS = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[1])))
	anT = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[339])))
	anU = m.Env.PyDict_SetItem(m, anS, anT, fC)
	a = m.M
	if !(H5 <= anU) {
		NI = H5
		NJ = fC
		NK = 876
		goto nQ
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < H7 {
		goto gm
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = H8
	if H8 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
gm:
	H9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < H9 {
		goto gn
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Ia
	if Ia != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
gn:
	Ib = 0
	lx = m.G1
	anV = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[4])))
	Ic = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[344])))
	anW = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[79])))
	anX = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[347])))
	w = Fn9799(m, Ib, anV, Ic, Ic, Ib, anW, anX)
	a = m.M
	if w == 0 {
		e = 927
		f = 1
		goto a
	}
	anY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	anZ = m.G23
	an0 = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(an0)+uint32(_consts[348])))
	if anY != anZ {
		goto nR
	}
	an1 = m.G5
	an2 = m.Env.PyDict_SetItem(m, w, Id, an1)
	a = m.M
	Ie = an2
nS:
	If = 0
	if If <= Ie {
		goto nT
	}
	kb = If
	kc = 947
R:
	NF = kb
	NG = kc
	NH = 0
nU:
	cJ = NF
	cK = w
	cL = 0
	cM = NG
	cN = NH
	goto C
nR:
	an3 = m.G5
	an4 = m.Env.PyObject_SetItem(m, w, Id, an3)
	a = m.M
	Ie = an4
	goto nS
nT:
	an5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an6 = m.G23
	an7 = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[349])))
	if an5 != an6 {
		goto nV
	}
	an8 = m.G5
	an9 = m.Env.PyDict_SetItem(m, w, Ig, an8)
	a = m.M
	Ih = an9
nW:
	oK = 0
	if oK <= Ih {
		goto nX
	}
	kb = oK
	kc = 948
	goto R
nV:
	aoa = m.G5
	aob = m.Env.PyObject_SetItem(m, w, Ig, aoa)
	a = m.M
	Ih = aob
	goto nW
nX:
	dM = m.Env.PyDict_New(m)
	a = m.M
	if dM == 0 {
		kb = oK
		kc = 950
		goto R
	}
	Ii = m.G1
	aoc = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[89])))
	aod = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[220])))
	aoe = m.Env.PyDict_SetItem(m, dM, aoc, aod)
	a = m.M
	if aoe < 0 {
		goto gp
	}
	jq = m.G1
	oL = 0
	aof = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[350])))
	aog = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[79])))
	aoh = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	aoi = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[351])))
	cn = Fn9800(m, jq+838672, oL, aof, oL, aog, aoh, aoi)
	a = m.M
	if cn == oL {
		goto gp
	}
	aoj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = dM
	jr = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jr {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jr + 1
	if jr == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jr
	if jr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
a1:
	aok = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aol = m.G23
	aom = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[127])))
	if aok != aol {
		goto nY
	}
	aon = m.Env.PyDict_SetItem(m, w, Ij, cn)
	a = m.M
	Ik = aon
nZ:
	Il = 0
	if Il <= Ik {
		goto n0
	}
	ac = w
	ad = Il
	ae = cn
	af = 950
	goto g
gp:
	lO = 0
	av = lO
	aw = w
	ax = lO
	ay = dM
	az = lO
	aA = 950
	aB = lO
	goto k
nY:
	aoo = m.Env.PyObject_SetItem(m, w, Ij, cn)
	a = m.M
	Ik = aoo
	goto nZ
n0:
	Im = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Im {
		goto gq
	}
	In = Im + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = In
	if In != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
gq:
	js = m.G1
	aop = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[352])))
	Io = 0
	aoq = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[79])))
	aor = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[1])))
	aos = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[353])))
	gX = Fn9800(m, js+838688, 1, aop, Io, aoq, aor, aos)
	a = m.M
	if gX == Io {
		goto gr
	}
	aot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gX
	Ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ip
	aou = m.G1
	aov = *(*int32)(unsafe.Add(a, uint32(aou)+uint32(_consts[103])))
	fD = Fn9801(m, aov, b+52, -2147483647, Ip)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < Iq {
		goto gs
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = Ir
	if Ir != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
gs:
	if fD == 0 {
		goto gr
	}
	aow = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aox = m.G23
	aoy = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(aoy)+uint32(_consts[354])))
	if aow != aox {
		goto n1
	}
	aoz = m.Env.PyDict_SetItem(m, w, Is, fD)
	a = m.M
	It = aoz
n2:
	Iu = 0
	if Iu <= It {
		goto n3
	}
	ac = w
	ad = Iu
	ae = fD
	af = 957
	goto g
gt:
	NE = 0
	NF = NE
	NG = ND
	NH = NE
	goto nU
gr:
	ND = 957
	goto gt
n1:
	aoA = m.Env.PyObject_SetItem(m, w, Is, fD)
	a = m.M
	It = aoA
	goto n2
n3:
	Iv = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < Iv {
		goto gu
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = Iw
	if Iw != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
gu:
	jt = m.G1
	aoB = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[355])))
	Ix = 0
	aoC = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[79])))
	aoD = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	aoE = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[356])))
	gY = Fn9800(m, jt+838704, 1, aoB, Ix, aoC, aoD, aoE)
	a = m.M
	if gY == Ix {
		goto gv
	}
	aoF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gY
	Iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Iy
	aoG = m.G1
	aoH = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[103])))
	fE = Fn9801(m, aoH, b+52, -2147483647, Iy)
	a = m.M
	Iz = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < Iz {
		goto gw
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = IA
	if IA != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
gw:
	if fE == 0 {
		goto gv
	}
	aoI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aoJ = m.G23
	aoK = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[357])))
	if aoI != aoJ {
		goto n4
	}
	aoL = m.Env.PyDict_SetItem(m, w, IB, fE)
	a = m.M
	IC = aoL
n5:
	ID = 0
	if ID <= IC {
		goto n6
	}
	ac = w
	ad = ID
	ae = fE
	af = 971
	goto g
gv:
	ND = 971
	goto gt
n4:
	aoM = m.Env.PyObject_SetItem(m, w, IB, fE)
	a = m.M
	IC = aoM
	goto n5
n6:
	IE = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < IE {
		goto gx
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = IF
	if IF != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
gx:
	oM = 0
	ju = m.G1
	aoN = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[358])))
	aoO = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[79])))
	aoP = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[1])))
	aoQ = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[359])))
	dN = Fn9800(m, ju+838720, oM, aoN, oM, aoO, aoP, aoQ)
	a = m.M
	if dN == 0 {
		kb = oM
		kc = 979
		goto R
	}
	aoR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	aoS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aoT = m.G23
	aoU = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(aoU)+uint32(_consts[360])))
	if aoS != aoT {
		goto n7
	}
	aoV = m.Env.PyDict_SetItem(m, w, IG, dN)
	a = m.M
	IH = aoV
n8:
	II = 0
	if II <= IH {
		goto n9
	}
	ac = w
	ad = II
	ae = dN
	af = 979
	goto g
n7:
	aoW = m.Env.PyObject_SetItem(m, w, IG, dN)
	a = m.M
	IH = aoW
	goto n8
n9:
	IJ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < IJ {
		goto gy
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = IK
	if IK != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
gy:
	IL = m.G1
	aoX = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[4])))
	aoY = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[344])))
	oN = 0
	aoZ = m.G10
	fF = Fn9802(m, aoZ, aoY, aoX, w, oN, oN)
	a = m.M
	if fF == 0 {
		kb = oN
		kc = 927
		goto R
	}
	ao0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	IM = 0
	IN = m.G1
	ao1 = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[1])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[344])))
	ao3 = m.Env.PyDict_SetItem(m, ao1, ao2, fF)
	a = m.M
	if IM <= ao3 {
		goto oa
	}
	pm = IM
	pn = w
	po = fF
	pp = 927
gz:
	M5 = 0
	bc = pm
	bd = pn
	be = M5
	bf = po
	bg = pp
	bh = M5
	goto p
gA:
	NC = 0
	i = Nv
	j = Nw
	k = Nx
	l = Ny
	n = Nz
	o = NC
	p = NC
	q = NA
	r = NB
	goto b
gB:
	pC = 0
	Nv = pC
	Nw = aK
	Nx = pC
	Ny = z
	Nz = F
	NA = Nu
	NB = pC
	goto gA
a2:
	Nt = 0
	i = Nt
	j = aK
	k = Nt
	l = z
	n = F
	o = pz
	p = co
	q = pA
	r = pB
	goto b
a3:
	pz = px
	pA = py
	pB = 0
	goto a2
a4:
	Ns = 0
	i = pt
	j = aK
	k = Ns
	l = z
	n = F
	o = pu
	p = Ns
	q = pv
	r = pw
	goto b
S:
	Nr = 0
	pt = Nr
	pu = lM
	pv = lN
	pw = Nr
	goto a4
gC:
	Nq = 0
	i = Nn
	j = aq
	k = Nq
	l = A
	n = C
	o = t
	p = Nq
	q = No
	r = Np
	goto b
I:
	Nm = 0
	Nn = Nm
	No = ka
	Np = Nm
	goto gC
gD:
	ps = 0
	i = ps
	j = aq
	k = ps
	l = A
	n = C
	o = t
	p = bK
	q = 1013
	r = ps
	goto b
gE:
	S = aq
	T = 0
	D = Ni
	U = A
	V = C
	W = t
	X = Nj
	Y = Nk
	Z = Nl
	goto f
gF:
	Ni = Nf
	Nj = 0
	Nk = Ng
	Nl = Nh
	goto gE
gG:
	Nn = Nd
	No = Ne
	Np = 0
	goto gC
a5:
	Nc = 0
	S = aq
	T = Nc
	D = cr
	U = A
	V = C
	W = t
	X = Nc
	Y = 1020
	Z = pr
	goto f
a6:
	Nb = 0
	S = aq
	T = Nb
	D = cv
	U = A
	V = C
	W = t
	X = Nb
	Y = 1034
	Z = pq
	goto f
gH:
	ka = 1037
	goto I
gI:
	ka = 1049
	goto I
gJ:
	ar = bL
	as = Na
	at = 1067
	au = 0
	goto h
gK:
	lL = 0
	av = M7
	aw = lL
	ax = lL
	ay = M8
	az = lL
	aA = M9
	aB = lL
	goto k
gL:
	j9 = 0
	av = j9
	aw = j9
	ax = j9
	ay = dU
	az = j9
	aA = 1076
	aB = j9
	goto k
gM:
	ar = bM
	as = M6
	at = 1084
	au = 0
	goto h
a7:
	j8 = 0
	av = j8
	aw = j8
	ax = j8
	ay = cx
	az = j8
	aA = 1094
	aB = j8
	goto k
oa:
	IO = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < IO {
		goto gN
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = IP
	if IP != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
gN:
	IQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < IQ {
		goto gO
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = IR
	if IR != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
gO:
	ao4 = m.G1
	ao5 = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[66])))
	gZ = Fn9803(m, ao5)
	a = m.M
	if gZ == 0 {
		e = 983
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gZ
	aJ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aJ == 0 {
		oO = 0
		cJ = oO
		cK = gZ
		cL = oO
		cM = 983
		cN = oO
		goto C
	}
	IS = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < IS {
		goto gP
	}
	IT = IS + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = IT
	if IT != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
gP:
	IU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < IU {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = IU + 1
ob:
	F = Fn9797(m, aJ)
	a = m.M
	if F == 0 {
		pm = 0
		pn = aJ
		po = aJ
		pp = 983
		goto gz
	}
	IV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < IV {
		goto gQ
	}
	IW = IV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = IW
	if IW != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
gQ:
	aK = Fn9798(m, 0, F)
	a = m.M
	if aK == 0 {
		ly = 0
		av = ly
		aw = ly
		ax = ly
		ay = F
		az = aJ
		aA = 983
		aB = ly
		goto k
	}
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[361])))
	IZ = 0
	ao6 = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[79])))
	z = Fn9799(m, aK, F, IY, IY, IZ, ao6, IZ)
	a = m.M
	if z == 0 {
		oP = 0
		av = oP
		aw = aK
		ax = oP
		ay = F
		az = aJ
		aA = 983
		aB = oP
		goto k
	}
	if F == aJ {
		goto oc
	}
	I0 = 0
	ao7 = m.G1
	ao8 = m.Env.PyDict_SetItemString(m, z, ao7+79663, aJ)
	a = m.M
	if !(I0 <= ao8) {
		oQ = 0
		i = I0
		j = aK
		k = oQ
		l = z
		n = F
		o = oQ
		p = aJ
		q = 983
		r = oQ
		goto b
	}
oc:
	I1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < I1 {
		goto gR
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I2
	if I2 != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
gR:
	g0 = 984
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == 0 {
		Nu = g0
		goto gB
	}
	I3 = 0
	I4 = m.G1
	ao9 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[81])))
	apa = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[362])))
	apb = m.Env.PyDict_SetItem(m, co, ao9, apa)
	a = m.M
	if apb < I3 {
		px = I3
		py = g0
		goto a3
	}
	jv = m.G1
	apc = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[363])))
	apd = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[79])))
	ape = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	apf = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[364])))
	aT = Fn9800(m, jv+838736, 2, apc, 0, apd, ape, apf)
	a = m.M
	if aT == 0 {
		lz = 0
		i = lz
		j = aK
		k = lz
		l = z
		n = F
		o = lz
		p = co
		q = g0
		r = lz
		goto b
	}
	apg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	aph = m.G1
	api = *(*int32)(unsafe.Add(a, uint32(aph)+uint32(_consts[309])))
	I5 = 0
	I6 = m.Env.PyObject_CallObject(m, api, I5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+56)) = I6
	if I6 == I5 {
		px = aT
		py = g0
		goto a3
	}
	apj = m.G1
	apk = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[66])))
	dO = Fn9803(m, apk)
	a = m.M
	if dO == 0 {
		px = aT
		py = 986
		goto a3
	}
	apl = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(apl)+uint32(_consts[300])))
	apm = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	I8 = *(*int32)(unsafe.Add(a, uint32(apm)+72))
	if I8 == 0 {
		goto od
	}
	apn = m.T0[I8].(func(*base.Module, int32, int32) int32)(m, dO, I7)
	a = m.M
	g1 = apn
oe:
	if g1 != 0 {
		goto of
	}
	pz = aT
	pA = 986
	pB = dO
	goto a2
od:
	apo = m.Env.PyObject_GetAttr(m, dO, I7)
	a = m.M
	g1 = apo
	goto oe
of:
	I9 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < I9 {
		goto gS
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Ja
	if Ja != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
gS:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Jb = Fn9801(m, g1, b+52, -2147483648, 0)
	a = m.M
	Jc = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Jc {
		goto gT
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = Jd
	if Jd != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
gT:
	if Jb == 0 {
		pz = aT
		pA = 986
		pB = 0
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = co
	app = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	*(*int32)(unsafe.Add(a, uint32(app)+8)) = Jb
	apq = m.G2
	*(*int32)(unsafe.Add(a, uint32(aT)+72)) = apq + 5276
	jw = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = jw + 1
	if jw == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = jw
	if jw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a8:
	fG = Fn9804(m, aT)
	a = m.M
	if fG == 0 {
		Je = 0
		pt = Je
		pu = aT
		pv = g0
		pw = Je
		goto a4
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Jf {
		goto gU
	}
	Jg = Jf + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Jg
	if Jg != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
gU:
	apr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aps = m.G23
	apt = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(apt)+uint32(_consts[310])))
	if apr != aps {
		goto og
	}
	apu = m.Env.PyDict_SetItem(m, z, Jh, fG)
	a = m.M
	Ji = apu
oh:
	Jj = 0
	if Jj <= Ji {
		goto oi
	}
	oR = 0
	i = oR
	j = aK
	k = oR
	l = z
	n = F
	o = Jj
	p = fG
	q = g0
	r = oR
	goto b
og:
	apv = m.Env.PyObject_SetItem(m, z, Jh, fG)
	a = m.M
	Ji = apv
	goto oh
oi:
	Jk = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < Jk {
		goto gV
	}
	Jl = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = Jl
	if Jl != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
gV:
	oS = 0
	jx = m.G1
	apw = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[365])))
	apx = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[79])))
	apy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	apz = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[366])))
	fH = Fn9800(m, jx+838752, 2, apw, oS, apx, apy, apz)
	a = m.M
	if fH == 0 {
		lM = oS
		lN = 999
		goto S
	}
	apA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	fI = Fn9804(m, fH)
	a = m.M
	if fI == 0 {
		oT = 0
		i = oT
		j = aK
		k = oT
		l = z
		n = F
		o = oS
		p = fH
		q = 999
		r = oT
		goto b
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < Jm {
		goto gW
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = Jn
	if Jn != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
gW:
	apB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	apC = m.G23
	apD = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[367])))
	if apB != apC {
		goto oj
	}
	apE = m.Env.PyDict_SetItem(m, z, Jo, fI)
	a = m.M
	Jp = apE
ok:
	if 0 <= Jp {
		goto ol
	}
	lA = 0
	i = lA
	j = aK
	k = lA
	l = z
	n = F
	o = fI
	p = lA
	q = 999
	r = lA
	goto b
oj:
	apF = m.Env.PyObject_SetItem(m, z, Jo, fI)
	a = m.M
	Jp = apF
	goto ok
ol:
	Jq = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < Jq {
		goto gX
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = Jr
	if Jr != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
gX:
	jy = 1007
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		Nu = jy
		goto gB
	}
	Js = m.G1
	apG = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[81])))
	apH = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[124])))
	apI = m.Env.PyDict_SetItem(m, cp, apG, apH)
	a = m.M
	if apI < 0 {
		lM = cp
		lN = jy
		goto S
	}
	jz = m.G1
	apJ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[368])))
	Jt = 0
	apK = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[79])))
	apL = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	apM = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[369])))
	dP = Fn9800(m, jz+838768, 2, apJ, Jt, apK, apL, apM)
	a = m.M
	if dP == Jt {
		lM = cp
		lN = jy
		goto S
	}
	apN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+76)) = cp
	jA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jA {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = jA + 1
	if jA == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = jA
	if jA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a9:
	fJ = Fn9804(m, dP)
	a = m.M
	if fJ == 0 {
		lB = 0
		i = lB
		j = aK
		k = lB
		l = z
		n = F
		o = lB
		p = dP
		q = jy
		r = lB
		goto b
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Ju {
		goto gY
	}
	Jv = Ju + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Jv
	if Jv != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
gY:
	apO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	apP = m.G23
	apQ = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[370])))
	if apO != apP {
		goto om
	}
	apR = m.Env.PyDict_SetItem(m, z, Jw, fJ)
	a = m.M
	Jx = apR
on:
	if 0 <= Jx {
		goto oo
	}
	Jy = 0
	pt = Jy
	pu = fJ
	pv = jy
	pw = Jy
	goto a4
om:
	apS = m.Env.PyObject_SetItem(m, z, Jw, fJ)
	a = m.M
	Jx = apS
	goto on
oo:
	Jz = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Jz {
		goto gZ
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = JA
	if JA != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
gZ:
	oU = 0
	apT = m.G1
	apU = *(*int32)(unsafe.Add(a, uint32(apT)+uint32(_consts[361])))
	fK = Fn9802(m, aK, apU, F, z, oU, oU)
	a = m.M
	if fK == 0 {
		lM = oU
		lN = 983
		goto S
	}
	apV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	JB = m.G1
	apW = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[1])))
	apX = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[361])))
	apY = m.Env.PyDict_SetItem(m, apW, apX, fK)
	a = m.M
	if !(0 <= apY) {
		lC = 0
		i = lC
		j = aK
		k = lC
		l = z
		n = F
		o = fK
		p = lC
		q = 983
		r = lC
		goto b
	}
	JC = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < JC {
		goto g0
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = JD
	if JD != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
g0:
	JE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < JE {
		goto g1
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = JF
	if JF != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g1:
	JG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < JG {
		goto g2
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = JH
	if JH != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
g2:
	JI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < JI {
		goto g3
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = JJ
	if JJ != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g3:
	apZ = m.G1
	ap0 = *(*int32)(unsafe.Add(a, uint32(apZ)+uint32(_consts[65])))
	g2 = Fn9803(m, ap0)
	a = m.M
	if g2 == 0 {
		e = 1012
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g2
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aL == 0 {
		jB = 0
		av = jB
		aw = jB
		ax = jB
		ay = g2
		az = jB
		aA = 1012
		aB = jB
		goto k
	}
	JK = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < JK {
		goto g4
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = JL
	if JL != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
g4:
	JM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < JM {
		goto op
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = JM + 1
op:
	A = Fn9797(m, aL)
	a = m.M
	if A == 0 {
		lD = 0
		av = lD
		aw = aL
		ax = lD
		ay = aL
		az = lD
		aA = 1012
		aB = lD
		goto k
	}
	JN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < JN {
		goto g5
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = JO
	if JO != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
g5:
	JP = 0
	C = Fn9798(m, JP, A)
	a = m.M
	if C == 0 {
		oV = 0
		md = oV
		me = aL
		mf = oV
		mg = A
		mh = JP
		mi = 1012
		mj = oV
		goto ad
	}
	JQ = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[371])))
	JS = 0
	ap1 = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[79])))
	t = Fn9799(m, C, A, JR, JR, JS, ap1, JS)
	a = m.M
	if t == 0 {
		oW = 0
		Nv = oW
		Nw = aL
		Nx = oW
		Ny = A
		Nz = C
		NA = 1012
		NB = oW
		goto gA
	}
	if A == aL {
		goto oq
	}
	ap2 = m.G1
	ap3 = m.Env.PyDict_SetItemString(m, t, ap2+79663, aL)
	a = m.M
	if !(0 <= ap3) {
		lE = 0
		i = lE
		j = aL
		k = lE
		l = A
		n = C
		o = t
		p = lE
		q = 1012
		r = lE
		goto b
	}
oq:
	JT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < JT {
		goto g6
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = JU
	if JU != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
g6:
	aq = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aq == 0 {
		jC = 0
		i = jC
		j = jC
		k = jC
		l = A
		n = C
		o = t
		p = jC
		q = 1012
		r = jC
		goto b
	}
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		ka = 1013
		goto I
	}
	JV = m.G1
	ap4 = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[223])))
	ap5 = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[60])))
	ap6 = m.Env.PyDict_SetItem(m, bK, ap4, ap5)
	a = m.M
	if ap6 < 0 {
		goto gD
	}
	JW = m.G1
	ap7 = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[81])))
	ap8 = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[124])))
	ap9 = m.Env.PyDict_SetItem(m, bK, ap7, ap8)
	a = m.M
	if ap9 < 0 {
		goto gD
	}
	jD = m.G1
	JX = 0
	aqa = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[372])))
	aqb = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[79])))
	aqc = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	aqd = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[373])))
	cq = Fn9800(m, jD+838784, JX, aqa, JX, aqb, aqc, aqd)
	a = m.M
	if cq == 0 {
		oX = 0
		i = oX
		j = aq
		k = oX
		l = A
		n = C
		o = t
		p = bK
		q = 1013
		r = oX
		goto b
	}
	aqe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+76)) = bK
	jE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jE {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jE + 1
	if jE == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jE
	if jE != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ba:
	aqf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aqg = m.G23
	aqh = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(aqh)+uint32(_consts[127])))
	if aqf != aqg {
		goto or
	}
	aqi = m.Env.PyDict_SetItem(m, t, JY, cq)
	a = m.M
	JZ = aqi
os:
	J0 = 0
	if J0 <= JZ {
		goto ot
	}
	Nf = cq
	Ng = 1013
	Nh = J0
	goto gF
or:
	aqj = m.Env.PyObject_SetItem(m, t, JY, cq)
	a = m.M
	JZ = aqj
	goto os
ot:
	J1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < J1 {
		goto g7
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = J2
	if J2 != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
g7:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		Nd = 0
		Ne = 1020
		goto gG
	}
	J3 = 0
	J4 = m.G1
	aqk = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[374])))
	aql = *(*int32)(unsafe.Add(a, uint32(J4)+uint32(_consts[224])))
	aqm = m.Env.PyDict_SetItem(m, cr, aqk, aql)
	a = m.M
	if aqm < J3 {
		pr = J3
		goto a5
	}
	J5 = 0
	J6 = m.G1
	aqn = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[81])))
	aqo = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[220])))
	aqp = m.Env.PyDict_SetItem(m, cr, aqn, aqo)
	a = m.M
	if aqp < J5 {
		pr = J5
		goto a5
	}
	lF = 0
	jF = m.G1
	aqq = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[375])))
	aqr = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[79])))
	aqs = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	aqt = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[376])))
	cs = Fn9800(m, jF+838800, lF, aqq, lF, aqr, aqs, aqt)
	a = m.M
	if cs == lF {
		pr = lF
		goto a5
	}
	aqu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = cr
	jG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jG + 1
	if jG == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jG
	if jG != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bb:
	aqv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aqw = m.G23
	aqx = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(aqx)+uint32(_consts[203])))
	if aqv != aqw {
		goto ou
	}
	aqy = m.Env.PyDict_SetItem(m, t, J7, cs)
	a = m.M
	J8 = aqy
ov:
	J9 = 0
	if J9 <= J8 {
		goto ow
	}
	Ka = 0
	i = J9
	j = aq
	k = Ka
	l = A
	n = C
	o = t
	p = cs
	q = 1020
	r = Ka
	goto b
ou:
	aqz = m.Env.PyObject_SetItem(m, t, J7, cs)
	a = m.M
	J8 = aqz
	goto ov
ow:
	Kb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < Kb {
		goto g8
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = Kc
	if Kc != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
g8:
	aqA = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[65])))
	dQ = Fn9803(m, aqB)
	a = m.M
	if dQ == 0 {
		ka = 1032
		goto I
	}
	aqC = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[203])))
	aqD = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	Ke = *(*int32)(unsafe.Add(a, uint32(aqD)+72))
	if Ke == 0 {
		goto ox
	}
	aqE = m.T0[Ke].(func(*base.Module, int32, int32) int32)(m, dQ, Kd)
	a = m.M
	ct = aqE
oy:
	if ct != 0 {
		goto oz
	}
	oY = 0
	i = oY
	j = aq
	k = oY
	l = A
	n = C
	o = t
	p = dQ
	q = 1032
	r = oY
	goto b
ox:
	aqF = m.Env.PyObject_GetAttr(m, dQ, Kd)
	a = m.M
	ct = aqF
	goto oy
oz:
	Kf = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < Kf {
		goto g9
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Kg
	if Kg != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
g9:
	aqG = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[377])))
	aqH = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	Ki = *(*int32)(unsafe.Add(a, uint32(aqH)+72))
	if Ki == 0 {
		goto oA
	}
	aqI = m.T0[Ki].(func(*base.Module, int32, int32) int32)(m, ct, Kh)
	a = m.M
	cu = aqI
oB:
	Kj = 1032
	if cu != 0 {
		goto oC
	}
	Nf = ct
	Ng = Kj
	Nh = 0
	goto gF
oA:
	aqJ = m.Env.PyObject_GetAttr(m, ct, Kh)
	a = m.M
	cu = aqJ
	goto oB
oC:
	Kk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < Kk {
		goto ha
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = Kl
	if Kl != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ha:
	aqK = m.G1
	aqL = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[203])))
	Km = m.Env.PyObject_GetItem(m, t, aqL)
	a = m.M
	if Km != 0 {
		dR = Km
		goto hb
	}
	aqM = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aqN = *(*int32)(unsafe.Add(a, uint32(aqM)+uint32(_consts[203])))
	Kn = Fn9803(m, aqN)
	a = m.M
	if Kn != 0 {
		dR = Kn
		goto hb
	}
	oZ = 0
	i = oZ
	j = aq
	k = oZ
	l = A
	n = C
	o = t
	p = cu
	q = 1032
	r = oZ
	goto b
hb:
	aqO = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[377])))
	aqP = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	Kp = *(*int32)(unsafe.Add(a, uint32(aqP)+76))
	if Kp == 0 {
		goto oD
	}
	aqQ = m.T0[Kp].(func(*base.Module, int32, int32, int32) int32)(m, dR, Ko, cu)
	a = m.M
	Kq = aqQ
oE:
	Kr = 0
	if Kr <= Kq {
		goto oF
	}
	Ni = dR
	Nj = cu
	Nk = Kj
	Nl = Kr
	goto gE
oD:
	aqR = m.Env.PyObject_SetAttr(m, dR, Ko, cu)
	a = m.M
	Kq = aqR
	goto oE
oF:
	Ks = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < Ks {
		goto hc
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = Kt
	if Kt != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
hc:
	Ku = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Ku {
		goto hd
	}
	Kv = Ku + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Kv
	if Kv != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
hd:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		Nd = 0
		Ne = 1034
		goto gG
	}
	Kw = 0
	Kx = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[223])))
	aqT = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[224])))
	aqU = m.Env.PyDict_SetItem(m, cv, aqS, aqT)
	a = m.M
	if aqU < Kw {
		pq = Kw
		goto a6
	}
	Ky = 0
	Kz = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[81])))
	aqW = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[60])))
	aqX = m.Env.PyDict_SetItem(m, cv, aqV, aqW)
	a = m.M
	if aqX < Ky {
		pq = Ky
		goto a6
	}
	lG = 0
	jH = m.G1
	aqY = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[378])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[79])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	aq1 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[379])))
	cw = Fn9800(m, jH+838816, lG, aqY, lG, aqZ, aq0, aq1)
	a = m.M
	if cw == lG {
		pq = lG
		goto a6
	}
	aq2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = cv
	jI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jI {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = jI + 1
	if jI == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = jI
	if jI != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bc:
	aq3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aq4 = m.G23
	aq5 = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(aq5)+uint32(_consts[227])))
	if aq3 != aq4 {
		goto oG
	}
	aq6 = m.Env.PyDict_SetItem(m, t, KA, cw)
	a = m.M
	KB = aq6
oH:
	KC = 0
	if KC <= KB {
		goto oI
	}
	KD = 0
	i = KC
	j = aq
	k = KD
	l = A
	n = C
	o = t
	p = cw
	q = 1034
	r = KD
	goto b
oG:
	aq7 = m.Env.PyObject_SetItem(m, t, KA, cw)
	a = m.M
	KB = aq7
	goto oH
oI:
	KE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < KE {
		goto he
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = KF
	if KF != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
he:
	jJ = m.G1
	o0 = 0
	aq8 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[380])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[79])))
	ara = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	arb = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[381])))
	fL = Fn9800(m, jJ+838832, o0, aq8, o0, aq9, ara, arb)
	a = m.M
	if fL == o0 {
		goto gH
	}
	arc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	ard = m.Env.PyList_Append(m, aq, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fL
	KG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KG
	are = m.G1
	arf = *(*int32)(unsafe.Add(a, uint32(are)+uint32(_consts[88])))
	fM = Fn9801(m, arf, b+52, -2147483647, KG)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < KH {
		goto hf
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = KI
	if KI != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
hf:
	if fM == 0 {
		goto gH
	}
	arg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	arh = m.G23
	ari = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(ari)+uint32(_consts[261])))
	if arg != arh {
		goto oJ
	}
	arj = m.Env.PyDict_SetItem(m, t, KJ, fM)
	a = m.M
	KK = arj
oK:
	if 0 <= KK {
		goto oL
	}
	o1 = 0
	i = o1
	j = aq
	k = o1
	l = A
	n = C
	o = t
	p = fM
	q = 1037
	r = o1
	goto b
oJ:
	ark = m.Env.PyObject_SetItem(m, t, KJ, fM)
	a = m.M
	KK = ark
	goto oK
oL:
	KL = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < KL {
		goto hg
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = KM
	if KM != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
hg:
	jK = m.G1
	arl = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[382])))
	KN = 0
	arm = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[79])))
	arn = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	aro = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[383])))
	g3 = Fn9800(m, jK+838848, 1, arl, KN, arm, arn, aro)
	a = m.M
	if g3 == KN {
		goto gI
	}
	arp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g3
	KO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KO
	arq = m.G1
	arr = *(*int32)(unsafe.Add(a, uint32(arq)+uint32(_consts[103])))
	fN = Fn9801(m, arr, b+52, -2147483647, KO)
	a = m.M
	KP = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < KP {
		goto hh
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = KQ
	if KQ != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
hh:
	if fN == 0 {
		goto gI
	}
	ars = *(*int32)(unsafe.Add(a, uint32(t)+4))
	art = m.G23
	aru = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(aru)+uint32(_consts[384])))
	if ars != art {
		goto oM
	}
	arv = m.Env.PyDict_SetItem(m, t, KR, fN)
	a = m.M
	KS = arv
oN:
	if 0 <= KS {
		goto oO
	}
	o2 = 0
	i = o2
	j = aq
	k = o2
	l = A
	n = C
	o = t
	p = fN
	q = 1049
	r = o2
	goto b
oM:
	arw = m.Env.PyObject_SetItem(m, t, KR, fN)
	a = m.M
	KS = arw
	goto oN
oO:
	KT = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < KT {
		goto hi
	}
	KU = KT + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = KU
	if KU != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
hi:
	arx = m.G1
	ary = *(*int32)(unsafe.Add(a, uint32(arx)+uint32(_consts[371])))
	KV = 0
	dS = Fn9802(m, C, ary, A, t, KV, KV)
	a = m.M
	if dS == 0 {
		ka = 1012
		goto I
	}
	arz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	Fn9807(m, aq, dS)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < KW {
		goto hj
	}
	KX = KW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = KX
	if KX != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
hj:
	KY = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[1])))
	arB = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[371])))
	arC = m.Env.PyDict_SetItem(m, arA, arB, dS)
	a = m.M
	if !(0 <= arC) {
		lH = 0
		i = lH
		j = lH
		k = lH
		l = A
		n = C
		o = t
		p = dS
		q = 1012
		r = lH
		goto b
	}
	KZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < KZ {
		goto hk
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = K0
	if K0 != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
hk:
	K1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K1 {
		goto hl
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = K2
	if K2 != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
hl:
	K3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K3 {
		goto hm
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = K4
	if K4 != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
hm:
	K5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K5 {
		goto hn
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = K6
	if K6 != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
hn:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		e = 1067
		f = 1
		goto a
	}
	K7 = 0
	K8 = m.G1
	arD = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[385])))
	arE = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[82])))
	arF = m.Env.PyDict_SetItem(m, bL, arD, arE)
	a = m.M
	if arF < K7 {
		Na = K7
		goto gJ
	}
	K9 = 0
	La = m.G1
	arG = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[81])))
	arH = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[65])))
	arI = m.Env.PyDict_SetItem(m, bL, arG, arH)
	a = m.M
	if arI < K9 {
		Na = K9
		goto gJ
	}
	o3 = 0
	jL = m.G1
	arJ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[69])))
	arK = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[79])))
	arL = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	arM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[386])))
	dT = Fn9800(m, jL+838864, o3, arJ, o3, arK, arL, arM)
	a = m.M
	if dT == 0 {
		ar = bL
		as = o3
		at = 1067
		au = 0
		goto h
	}
	arN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+76)) = bL
	jM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jM {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jM + 1
	if jM == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jM
	if jM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bd:
	Lb = 0
	Lc = m.G1
	arO = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[1])))
	arP = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[69])))
	arQ = m.Env.PyDict_SetItem(m, arO, arP, dT)
	a = m.M
	if !(Lb <= arQ) {
		M7 = Lb
		M8 = dT
		M9 = 1067
		goto gK
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Ld {
		goto ho
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Le
	if Le != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
ho:
	dU = m.Env.PyDict_New(m)
	a = m.M
	if dU == 0 {
		e = 1076
		f = 1
		goto a
	}
	Lf = m.G1
	arR = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[81])))
	arS = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[233])))
	arT = m.Env.PyDict_SetItem(m, dU, arR, arS)
	a = m.M
	if arT < 0 {
		goto gL
	}
	jN = m.G1
	o4 = 0
	arU = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[70])))
	arV = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[79])))
	arW = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	arX = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[387])))
	dV = Fn9800(m, jN+838880, o4, arU, o4, arV, arW, arX)
	a = m.M
	if dV == o4 {
		goto gL
	}
	arY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+76)) = dU
	jO = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < jO {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = jO + 1
	if jO == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = jO
	if jO != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
be:
	Lg = 0
	Lh = m.G1
	arZ = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[1])))
	ar0 = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[70])))
	ar1 = m.Env.PyDict_SetItem(m, arZ, ar0, dV)
	a = m.M
	if !(Lg <= ar1) {
		cF = Lg
		cG = dV
		cH = 1076
		cI = 0
		goto x
	}
	Li = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Li {
		goto hp
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = Lj
	if Lj != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
hp:
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		e = 1084
		f = 1
		goto a
	}
	Lk = 0
	Ll = m.G1
	ar2 = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[385])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[82])))
	ar4 = m.Env.PyDict_SetItem(m, bM, ar2, ar3)
	a = m.M
	if ar4 < Lk {
		M6 = Lk
		goto gM
	}
	Lm = 0
	Ln = m.G1
	ar5 = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[81])))
	ar6 = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[247])))
	ar7 = m.Env.PyDict_SetItem(m, bM, ar5, ar6)
	a = m.M
	if ar7 < Lm {
		M6 = Lm
		goto gM
	}
	o5 = 0
	jP = m.G1
	ar8 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[73])))
	ar9 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[79])))
	asa = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	asb = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[388])))
	dW = Fn9800(m, jP+838896, o5, ar8, o5, ar9, asa, asb)
	a = m.M
	if dW == 0 {
		ar = bM
		as = o5
		at = 1084
		au = 0
		goto h
	}
	asc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+76)) = bM
	jQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = jQ + 1
	if jQ == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = jQ
	if jQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bf:
	Lo = 0
	Lp = m.G1
	asd = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[1])))
	ase = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[73])))
	asf = m.Env.PyDict_SetItem(m, asd, ase, dW)
	a = m.M
	if !(Lo <= asf) {
		M7 = Lo
		M8 = dW
		M9 = 1084
		goto gK
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Lq {
		goto hq
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Lr
	if Lr != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
hq:
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		e = 1094
		f = 1
		goto a
	}
	Ls = m.G1
	asg = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[385])))
	ash = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[82])))
	asi = m.Env.PyDict_SetItem(m, cx, asg, ash)
	a = m.M
	if asi < 0 {
		goto a7
	}
	Lt = m.G1
	asj = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[81])))
	ask = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[82])))
	asl = m.Env.PyDict_SetItem(m, cx, asj, ask)
	a = m.M
	if asl < 0 {
		goto a7
	}
	jR = m.G1
	o6 = 0
	asm = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[76])))
	asn = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[79])))
	aso = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	asp = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[389])))
	dX = Fn9800(m, jR+838912, o6, asm, o6, asn, aso, asp)
	a = m.M
	if dX == o6 {
		goto a7
	}
	asq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+76)) = cx
	jS = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jS {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = jS + 1
	if jS == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = jS
	if jS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bg:
	Lu = 0
	Lv = m.G1
	asr = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[1])))
	ass = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[76])))
	ast = m.Env.PyDict_SetItem(m, asr, ass, dX)
	a = m.M
	if !(Lu <= ast) {
		cF = Lu
		cG = dX
		cH = 1094
		cI = 0
		goto x
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Lw {
		goto hr
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = Lx
	if Lx != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
hr:
	asu = m.G1
	asv = *(*int32)(unsafe.Add(a, uint32(asu)+uint32(_consts[16])))
	dY = Fn9803(m, asv)
	a = m.M
	if dY == 0 {
		e = 1104
		f = 1
		goto a
	}
	asw = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[390])))
	asx = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	Lz = *(*int32)(unsafe.Add(a, uint32(asx)+72))
	if Lz == 0 {
		goto oP
	}
	asy = m.T0[Lz].(func(*base.Module, int32, int32) int32)(m, dY, Ly)
	a = m.M
	br = asy
oQ:
	if br != 0 {
		goto oR
	}
	bT = 0
	bU = dY
	bV = 1104
	goto q
oP:
	asz = m.Env.PyObject_GetAttr(m, dY, Ly)
	a = m.M
	br = asz
	goto oQ
oR:
	LA = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < LA {
		goto hs
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = LB
	if LB != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
hs:
	asA = m.G1
	asB = *(*int32)(unsafe.Add(a, uint32(asA)+uint32(_consts[56])))
	cy = Fn9803(m, asB)
	a = m.M
	if cy != 0 {
		goto oS
	}
	pj = 0
	pk = br
	pl = 1105
ht:
	pm = pj
	pn = 0
	po = pk
	pp = pl
	goto gz
oS:
	asC = m.G1
	asD = *(*int32)(unsafe.Add(a, uint32(asC)+uint32(_consts[18])))
	dZ = Fn9803(m, asD)
	a = m.M
	if dZ == 0 {
		fT = 0
		fU = cy
		fV = br
		fW = 1106
		goto y
	}
	asE = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(asE)+uint32(_consts[391])))
	asF = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	LD = *(*int32)(unsafe.Add(a, uint32(asF)+72))
	if LD == 0 {
		goto oT
	}
	asG = m.T0[LD].(func(*base.Module, int32, int32) int32)(m, dZ, LC)
	a = m.M
	g4 = asG
oU:
	if g4 != 0 {
		goto oV
	}
	LE = 0
	L = dZ
	N = LE
	O = LE
	P = cy
	Q = br
	R = 1106
	goto e
oT:
	asH = m.Env.PyObject_GetAttr(m, dZ, LC)
	a = m.M
	g4 = asH
	goto oU
oV:
	LF = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < LF {
		goto hu
	}
	LG = LF + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = LG
	if LG != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
hu:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o7
	asI = m.G1
	asJ = *(*int32)(unsafe.Add(a, uint32(asI)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = asJ
	g5 = Fn9801(m, g4, b+52, -2147483647, o7)
	a = m.M
	LH = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < LH {
		goto hv
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = LI
	if LI != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
hv:
	if g5 == 0 {
		fT = o7
		fU = cy
		fV = br
		fW = 1106
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	LJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LJ
	asK = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[392])))
	if fO != 0 {
		goto oW
	}
	LT = g5
	LU = cy
	LV = br
oX:
	o9 = 0
	hf = o9
	hg = LT
	hh = o9
	hi = o9
	hj = LU
	hk = LV
	hl = 1104
	hm = LJ
	goto K
oY:
	LW = 0
	LX = m.G1
	asL = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[1])))
	asM = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[393])))
	asN = m.Env.PyDict_SetItem(m, asL, asM, g6)
	a = m.M
	if LW <= asN {
		goto oZ
	}
	cF = LW
	cG = g6
	cH = 1104
	cI = 0
	goto x
oW:
	LK = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < LK {
		goto o0
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = LK + 1
o0:
	g6 = m.Env.PyObject_Vectorcall(m, br, b+52, int32(-2147483647), fO)
	a = m.M
	LL = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < LL {
		goto hw
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = LM
	if LM != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
hw:
	LN = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < LN {
		goto hx
	}
	LO = LN + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = LO
	if LO != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
hx:
	LP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < LP {
		goto hy
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = LQ
	if LQ != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
hy:
	LR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < LR {
		goto hz
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = LS
	if LS != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
hz:
	if g6 != 0 {
		goto oY
	}
	o8 = 0
	LT = o8
	LU = o8
	LV = o8
	goto oX
oZ:
	LY = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < LY {
		goto hA
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = LZ
	if LZ != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
hA:
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		e = 1113
		f = 1
		goto a
	}
	L0 = 0
	L3 = m.G1
	asO = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[81])))
	asP = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[170])))
	asQ = m.Env.PyDict_SetItem(m, cz, asO, asP)
	a = m.M
	if !(L0 <= asQ) {
		ar = cz
		as = L0
		at = 1113
		au = 0
		goto h
	}
	pa = 0
	jT = m.G1
	asR = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[71])))
	asS = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[79])))
	asT = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
	asU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[394])))
	d0 = Fn9800(m, jT+838928, pa, asR, pa, asS, asT, asU)
	a = m.M
	if d0 == 0 {
		ar = cz
		as = pa
		at = 1113
		au = 0
		goto h
	}
	asV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+76)) = cz
	jU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jU {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = jU + 1
	if jU == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = jU
	if jU != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bh:
	L5 = 0
	L7 = m.G1
	asW = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[1])))
	asX = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[71])))
	asY = m.Env.PyDict_SetItem(m, asW, asX, d0)
	a = m.M
	if !(L5 <= asY) {
		pj = L5
		pk = d0
		pl = 1113
		goto ht
	}
	Ma = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Ma {
		goto hB
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Mb
	if Mb != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
hB:
	cA = m.Env.PyDict_New(m)
	a = m.M
	if cA == 0 {
		e = 1128
		f = 1
		goto a
	}
	Mc = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[385])))
	as0 = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[82])))
	as1 = m.Env.PyDict_SetItem(m, cA, asZ, as0)
	a = m.M
	if as1 < 0 {
		goto bi
	}
	Md = m.G1
	as2 = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[81])))
	as3 = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[266])))
	as4 = m.Env.PyDict_SetItem(m, cA, as2, as3)
	a = m.M
	if as4 < 0 {
		goto bi
	}
	jV = m.G1
	pb = 0
	as5 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[72])))
	as6 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[79])))
	as7 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[1])))
	as8 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[395])))
	d1 = Fn9800(m, jV+838944, pb, as5, pb, as6, as7, as8)
	a = m.M
	if d1 == pb {
		goto bi
	}
	as9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+76)) = cA
	jW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jW {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jW + 1
	if jW == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jW
	if jW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bj:
	Me = 0
	Mf = m.G1
	ata = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[1])))
	atb = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[72])))
	atc = m.Env.PyDict_SetItem(m, ata, atb, d1)
	a = m.M
	if Me <= atc {
		goto o1
	}
	cF = Me
	cG = d1
	cH = 1128
	cI = 0
	goto x
bi:
	lK = 0
	bc = lK
	bd = lK
	be = lK
	bf = cA
	bg = 1128
	bh = lK
	goto p
o1:
	Mg = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Mg {
		goto hC
	}
	Mh = Mg + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Mh
	if Mh != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
hC:
	bN = m.Env.PyDict_New(m)
	a = m.M
	if bN == 0 {
		e = 1137
		f = 1
		goto a
	}
	Mi = 0
	Mj = m.G1
	atd = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[385])))
	ate = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[82])))
	atf = m.Env.PyDict_SetItem(m, bN, atd, ate)
	a = m.M
	if atf < Mi {
		M4 = Mi
		goto hD
	}
	Mk = 0
	Ml = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[81])))
	ath = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[278])))
	ati = m.Env.PyDict_SetItem(m, bN, atg, ath)
	a = m.M
	if ati < Mk {
		M4 = Mk
		goto hD
	}
	pc = 0
	jX = m.G1
	atj = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[75])))
	atk = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[79])))
	atl = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	atm = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[396])))
	d2 = Fn9800(m, jX+838960, pc, atj, pc, atk, atl, atm)
	a = m.M
	if d2 != 0 {
		goto o2
	}
	ar = bN
	as = pc
	at = 1137
	au = 0
	goto h
hD:
	ar = bN
	as = M4
	at = 1137
	au = 0
	goto h
o2:
	atn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+76)) = bN
	jY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jY {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = jY + 1
	if jY == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = jY
	if jY != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bk:
	Mm = 0
	Mn = m.G1
	ato = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[1])))
	atp = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[75])))
	atq = m.Env.PyDict_SetItem(m, ato, atp, d2)
	a = m.M
	if !(Mm <= atq) {
		pj = Mm
		pk = d2
		pl = 1137
		goto ht
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Mo {
		goto hE
	}
	Mp = Mo + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Mp
	if Mp != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
hE:
	d3 = m.Env.PyDict_New(m)
	a = m.M
	if d3 == 0 {
		e = 1147
		f = 1
		goto a
	}
	Mq = m.G1
	atr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[81])))
	ats = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[397])))
	att = m.Env.PyDict_SetItem(m, d3, atr, ats)
	a = m.M
	if att < 0 {
		goto hF
	}
	jZ = m.G1
	pd = 0
	atu = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[74])))
	atv = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[79])))
	atw = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	atx = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[398])))
	d4 = Fn9800(m, jZ+838976, pd, atu, pd, atv, atw, atx)
	a = m.M
	if d4 == pd {
		goto hF
	}
	aty = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+76)) = d3
	j0 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < j0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = j0 + 1
	if j0 == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = j0
	if j0 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bl:
	Mr = 0
	Ms = m.G1
	atz = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[1])))
	atA = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[74])))
	atB = m.Env.PyDict_SetItem(m, atz, atA, d4)
	a = m.M
	if Mr <= atB {
		goto o3
	}
	cF = Mr
	cG = d4
	cH = 1147
	cI = 0
	goto x
hF:
	lJ = 0
	bc = lJ
	bd = lJ
	be = lJ
	bf = d3
	bg = 1147
	bh = lJ
	goto p
o3:
	Mt = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Mt {
		goto hG
	}
	Mu = Mt + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Mu
	if Mu != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
hG:
	pe = 0
	j1 = m.G1
	atC = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[399])))
	atD = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[79])))
	atE = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	atF = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[400])))
	fP = Fn9800(m, j1+838992, pe, atC, pe, atD, atE, atF)
	a = m.M
	if fP == 0 {
		e = 1164
		f = 1
		goto a
	}
	atG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	Mv = m.G1
	atH = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[1])))
	atI = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[399])))
	atJ = m.Env.PyDict_SetItem(m, atH, atI, fP)
	a = m.M
	if !(0 <= atJ) {
		cF = pe
		cG = fP
		cH = 1164
		cI = 0
		goto x
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < Mw {
		goto hH
	}
	Mx = Mw + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = Mx
	if Mx != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
hH:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		e = 1168
		f = 1
		goto a
	}
	My = 0
	Mz = m.G1
	atK = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[89])))
	atL = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[67])))
	atM = m.Env.PyDict_SetItem(m, bO, atK, atL)
	a = m.M
	if atM < My {
		M3 = My
		goto hI
	}
	MA = 0
	MB = m.G1
	atN = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[81])))
	atO = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[220])))
	atP = m.Env.PyDict_SetItem(m, bO, atN, atO)
	a = m.M
	if atP < MA {
		M3 = MA
		goto hI
	}
	pf = 0
	j2 = m.G1
	atQ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[401])))
	atR = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[79])))
	atS = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[1])))
	atT = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[402])))
	d5 = Fn9800(m, j2+839008, pf, atQ, pf, atR, atS, atT)
	a = m.M
	if d5 != 0 {
		goto o4
	}
	ar = bO
	as = pf
	at = 1168
	au = 0
	goto h
hI:
	ar = bO
	as = M3
	at = 1168
	au = 0
	goto h
o4:
	atU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+76)) = bO
	j3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < j3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = j3 + 1
	if j3 == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = j3
	if j3 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bm:
	MC = 0
	MD = m.G1
	atV = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[1])))
	atW = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[401])))
	atX = m.Env.PyDict_SetItem(m, atV, atW, d5)
	a = m.M
	if !(MC <= atX) {
		pg = 0
		bc = MC
		bd = pg
		be = pg
		bf = d5
		bg = 1168
		bh = pg
		goto p
	}
	ME = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ME {
		goto hJ
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = MF
	if MF != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
hJ:
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		e = 1176
		f = 1
		goto a
	}
	MG = m.G1
	atY = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[89])))
	atZ = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[67])))
	at0 = m.Env.PyDict_SetItem(m, cB, atY, atZ)
	a = m.M
	if at0 < 0 {
		goto bn
	}
	MH = m.G1
	at1 = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[81])))
	at2 = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[82])))
	at3 = m.Env.PyDict_SetItem(m, cB, at1, at2)
	a = m.M
	if at3 < 0 {
		goto bn
	}
	j4 = m.G1
	ph = 0
	at4 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[403])))
	at5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[79])))
	at6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	at7 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[404])))
	d6 = Fn9800(m, j4+839024, ph, at4, ph, at5, at6, at7)
	a = m.M
	if d6 == ph {
		goto bn
	}
	at8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+76)) = cB
	j5 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j5 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = j5 + 1
	if j5 == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = j5
	if j5 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bo:
	MI = 0
	MJ = m.G1
	at9 = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[1])))
	aua = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[403])))
	aub = m.Env.PyDict_SetItem(m, at9, aua, d6)
	a = m.M
	if MI <= aub {
		goto o5
	}
	cF = MI
	cG = d6
	cH = 1176
	cI = 0
	goto x
bn:
	lI = 0
	bc = lI
	bd = lI
	be = lI
	bf = cB
	bg = 1176
	bh = lI
	goto p
o5:
	MK = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < MK {
		goto hK
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ML
	if ML != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
hK:
	pi = 0
	j6 = m.G1
	auc = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[405])))
	aud = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[79])))
	aue = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	auf = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[406])))
	fQ = Fn9800(m, j6+839040, pi, auc, pi, aud, aue, auf)
	a = m.M
	if fQ == 0 {
		e = 1200
		f = 1
		goto a
	}
	aug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fQ)
	a = m.M
	MM = m.G1
	auh = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[1])))
	aui = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[405])))
	auj = m.Env.PyDict_SetItem(m, auh, aui, fQ)
	a = m.M
	if !(0 <= auj) {
		cF = pi
		cG = fQ
		cH = 1200
		cI = 0
		goto x
	}
	MN = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < MN {
		goto hL
	}
	MO = MN + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = MO
	if MO != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
hL:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		goto c
	}
	MP = 0
	MQ = m.G1
	auk = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[407])))
	aul = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[408])))
	aum = m.Env.PyDict_SetItem(m, bm, auk, aul)
	a = m.M
	if aum < MP {
		j7 = MP
		goto J
	}
	MR = 0
	MS = m.G1
	aun = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[409])))
	auo = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[410])))
	aup = m.Env.PyDict_SetItem(m, bm, aun, auo)
	a = m.M
	if aup < MR {
		j7 = MR
		goto J
	}
	MT = 0
	MU = m.G1
	auq = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[411])))
	aur = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[412])))
	aus = m.Env.PyDict_SetItem(m, bm, auq, aur)
	a = m.M
	if aus < MT {
		j7 = MT
		goto J
	}
	MV = 0
	MW = m.G1
	aut = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[413])))
	auu = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[414])))
	auv = m.Env.PyDict_SetItem(m, bm, aut, auu)
	a = m.M
	if auv < MV {
		j7 = MV
		goto J
	}
	MX = 0
	MY = m.G1
	auw = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[415])))
	aux = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[416])))
	auy = m.Env.PyDict_SetItem(m, bm, auw, aux)
	a = m.M
	if auy < MX {
		j7 = MX
		goto J
	}
	MZ = 0
	M0 = m.G1
	auz = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[1])))
	auA = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[417])))
	auB = m.Env.PyDict_SetItem(m, auz, auA, bm)
	a = m.M
	if MZ <= auB {
		goto o6
	}
	ar = bm
	as = MZ
	at = 1
	au = 0
	goto h
J:
	ar = bm
	as = j7
	at = 1
	au = 0
	goto h
o6:
	M1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < M1 {
		goto v
	}
	M2 = M1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = M2
	if M2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto v
hQ:
	auJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if auJ != 0 {
		goto v
	}
	auK = m.G1
	auL = m.G3
	auM = *(*int32)(unsafe.Add(a, uint32(auL)))
	m.Env.PyErr_SetString(m, auM, auK+71581)
	a = m.M
	goto v
hS:
	Qd = 0
	goto hT
}
func Fn11986(m *base.Module) int32 {
	a := m.M
	var bm, b, am, c, J, bn, bo, bp, bq, br, an, K, bs, bt, bu, bv int32
	var bw, ao, L, bx, by, bz, bA, bB, ap, N, bC, bD, bE, bF, bG, aq int32
	var e, bH, bI, bJ, bK, bL, bM, ar, f, bN, bO, bP, bQ, bR, bS, as int32
	var O, bT, bU, bV, bW, bX, at, P, bY, bZ, b0, b1, b2, au, g, b3 int32
	var b4, b5, b6, b7, b8, av, h, b9, ca, cb, cc, cd, ce, aw, i, cf int32
	var cg, ch, ci, cj, ck, ax, j, cl, cm, cn, co, cp, cq, ay, k, cr int32
	var cs, ct, cu, cv, cw, az, l, cx, cy, cz, cA, cB, cC, aA, n, cD int32
	var cE, cF, cG, cH, cI, aB, o, cJ, cK, cL, cM, cN, cO, aC, Q, cP int32
	var cQ, cR, cS, cT, aD, R, cU, cV, cW, cX, cY, aE, p, cZ, c0, c1 int32
	var c2, c3, c4, aF, S, c5, c6, c7, c8, c9, aG, T, da, db, dc, dd int32
	var de, aH, U, df, dg, dh, di, dj, aI, V, dk, dl, dm, dn, do, aJ int32
	var q, dp, dq, dr, ds, dt, du, aK, r, dv, dw, dx, dy, dz, dA, aL int32
	var s, dB, dC, dD, dE, dF, dG, aM, t, dH, dI, dJ, dK, dL, dM, aN int32
	var u, dN, dO, dP, dQ, dR, dS, aO, v, dT, dU, dV, dW, dX, dY, aP int32
	var w, dZ, d0, d1, d2, d3, d4, aQ, x, d5, d6, d7, d8, d9, ea, aR int32
	var y, eb, ec, ed, ee, ef, eg, aS, W, eh, ei, ej, ek, el, aT, X int32
	var em, en, eo, ep, eq, aU, Y, er, es, et, eu, ev, aV, Z, ew, ex int32
	var ey, ez, eA, aW, aa, eB, eC, eD, eE, eF, aX, ab, eG, eH, eI, eJ int32
	var eK, aY, ac, eL, eM, eN, eO, eP, aZ, ad, eQ, eR, eS, eT, eU, a0 int32
	var ae, eV, eW, eX, eY, eZ, a1, d, e0, e1, e2, e3, e4, e5, e6, a2 int32
	var z, e7, e8, e9, fa, fb, fc, a3, A, fd, fe, ff, fg, fh, fi, a4 int32
	var B, fj, fk, fl, fm, fn, fo, a5, C, fp, fq, fr, fs, ft, fu, a6 int32
	var D, fv, fw, fx, fy, fz, fA, a7, E, fB, fC, fD, fE, fF, fG, a8 int32
	var F, fH, fI, fJ, fK, fL, fM, a9, G, fN, fO, fP, fQ, fR, fS, ba int32
	var H, fT, fU, fV, fW, fX, fY, bb, I, fZ, f0, f1, f2, f3, f4, bc int32
	var af, f5, f6, f7, f8, f9, bd, ag, ga, gb, gc, gd, ge, be, ah, gf int32
	var gg, gh, gi, gj, bf, ai, gk, gl, gm, gn, gp, bg, bh, bi, ak, bj int32
	var al, bk, bl, aj int32
	bm = m.G0
	b = bm - 240
	m.G0 = b
	am = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aj = am
		goto b
	}
	J = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[420])))
	bq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[421])))
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[422])))
	an = Fn11998(m, b+224, b+228, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[423]))) = an
	if an == 0 {
		goto a
	}
	K = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[420])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[425])))
	bw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[426])))
	ao = Fn11998(m, b+220, b+228, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[427]))) = ao
	if ao == 0 {
		goto a
	}
	L = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[420])))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[429])))
	bB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[430])))
	ap = Fn11998(m, b+216, b+228, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[431]))) = ap
	if ap == 0 {
		goto a
	}
	N = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[420])))
	bF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[433])))
	bG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[430])))
	aq = Fn11998(m, b+212, b+228, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[434]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[420])))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[437])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[438])))
	ar = Fn11998(m, b+208, b+228, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[439]))) = ar
	if ar == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[420])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[441])))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[438])))
	as = Fn11998(m, b+204, b+228, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[442]))) = as
	if as == 0 {
		goto a
	}
	O = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[420])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[444])))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[438])))
	at = Fn11998(m, b+200, b+228, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[445]))) = at
	if at == 0 {
		goto a
	}
	P = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[420])))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[447])))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[438])))
	au = Fn11998(m, b+196, b+228, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[448]))) = au
	if au == 0 {
		goto a
	}
	g = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[420])))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[450])))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[451])))
	av = Fn11998(m, b+192, b+228, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[452]))) = av
	if av == 0 {
		goto a
	}
	h = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[420])))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[454])))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[455])))
	aw = Fn11998(m, b+188, b+228, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[456]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[420])))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[458])))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[438])))
	ax = Fn11998(m, b+184, b+228, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[459]))) = ax
	if ax == 0 {
		goto a
	}
	j = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[420])))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[461])))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[438])))
	ay = Fn11998(m, b+180, b+228, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[462]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[420])))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[464])))
	cw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[438])))
	az = Fn11998(m, b+176, b+228, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[465]))) = az
	if az == 0 {
		goto a
	}
	l = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[420])))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[467])))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[438])))
	aA = Fn11998(m, b+172, b+228, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[468]))) = aA
	if aA == 0 {
		goto a
	}
	n = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[420])))
	cH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[471])))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[438])))
	aB = Fn11998(m, b+168, b+228, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[472]))) = aB
	if aB == 0 {
		goto a
	}
	o = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[420])))
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[475])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[438])))
	aC = Fn11998(m, b+164, b+228, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[476]))) = aC
	if aC == 0 {
		goto a
	}
	Q = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[420])))
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[478])))
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[438])))
	aD = Fn11998(m, b+160, b+228, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[479]))) = aD
	if aD == 0 {
		goto a
	}
	R = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[420])))
	cX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[481])))
	cY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[438])))
	aE = Fn11998(m, b+156, b+228, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[482]))) = aE
	if aE == 0 {
		goto a
	}
	p = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[420])))
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[484])))
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[438])))
	aF = Fn11998(m, b+152, b+228, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[485]))) = aF
	if aF == 0 {
		goto a
	}
	S = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[420])))
	c8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[487])))
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[488])))
	aG = Fn11998(m, b+148, b+228, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[489]))) = aG
	if aG == 0 {
		goto a
	}
	T = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = da
	db = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[420])))
	dd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[491])))
	de = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[492])))
	aH = Fn11998(m, b+144, b+228, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[493]))) = aH
	if aH == 0 {
		goto a
	}
	U = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[420])))
	di = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[495])))
	dj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[438])))
	aI = Fn11998(m, b+140, b+228, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[496]))) = aI
	if aI == 0 {
		goto a
	}
	V = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[420])))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[498])))
	do = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[438])))
	aJ = Fn11998(m, b+136, b+228, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[499]))) = aJ
	if aJ == 0 {
		goto a
	}
	q = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[420])))
	dt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[502])))
	du = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[503])))
	aK = Fn11998(m, b+132, b+228, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[504]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[420])))
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[506])))
	dA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[507])))
	aL = Fn11998(m, b+128, b+228, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[508]))) = aL
	if aL == 0 {
		goto a
	}
	s = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[420])))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[510])))
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[511])))
	aM = Fn11998(m, b+124, b+228, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[512]))) = aM
	if aM == 0 {
		goto a
	}
	t = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[420])))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[514])))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[438])))
	aN = Fn11998(m, b+120, b+228, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[515]))) = aN
	if aN == 0 {
		goto a
	}
	u = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[420])))
	dR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[517])))
	dS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[438])))
	aO = Fn11998(m, b+116, b+228, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[518]))) = aO
	if aO == 0 {
		goto a
	}
	v = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[420])))
	dX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[520])))
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[438])))
	aP = Fn11998(m, b+112, b+228, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[521]))) = aP
	if aP == 0 {
		goto a
	}
	w = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[420])))
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[523])))
	d4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[438])))
	aQ = Fn11998(m, b+108, b+228, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[524]))) = aQ
	if aQ == 0 {
		goto a
	}
	x = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[420])))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[526])))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[488])))
	aR = Fn11998(m, b+104, b+228, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[527]))) = aR
	if aR == 0 {
		goto a
	}
	y = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[420])))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[529])))
	eg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[438])))
	aS = Fn11998(m, b+100, b+228, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[530]))) = aS
	if aS == 0 {
		goto a
	}
	W = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[420])))
	ek = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[421])))
	el = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[532])))
	aT = Fn11998(m, b+96, b+228, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[533]))) = aT
	if aT == 0 {
		goto a
	}
	X = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = em
	en = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[420])))
	ep = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[429])))
	eq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[535])))
	aU = Fn11998(m, b+92, b+228, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[536]))) = aU
	if aU == 0 {
		goto a
	}
	Y = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = er
	es = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = es
	et = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[420])))
	eu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[433])))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[538])))
	aV = Fn11998(m, b+88, b+228, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[539]))) = aV
	if aV == 0 {
		goto a
	}
	Z = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[420])))
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[481])))
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[541])))
	aW = Fn11998(m, b+84, b+228, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[542]))) = aW
	if aW == 0 {
		goto a
	}
	aa = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[420])))
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[544])))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[545])))
	aX = Fn11998(m, b+80, b+228, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[546]))) = aX
	if aX == 0 {
		goto a
	}
	ab = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[420])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[548])))
	eK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[430])))
	aY = Fn11998(m, b+76, b+228, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[549]))) = aY
	if aY == 0 {
		goto a
	}
	ac = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[420])))
	eO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[487])))
	eP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[551])))
	aZ = Fn11998(m, b+72, b+228, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[552]))) = aZ
	if aZ == 0 {
		goto a
	}
	ad = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[420])))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[554])))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[438])))
	a0 = Fn11998(m, b+68, b+228, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[555]))) = a0
	if a0 == 0 {
		goto a
	}
	ae = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[420])))
	eY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[557])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[558])))
	a1 = Fn11998(m, b+64, b+228, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[559]))) = a1
	if a1 == 0 {
		goto a
	}
	d = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[420])))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[471])))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[562])))
	a2 = Fn11998(m, b+60, b+228, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[563]))) = a2
	if a2 == 0 {
		goto a
	}
	z = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[420])))
	fb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[565])))
	fc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[438])))
	a3 = Fn11998(m, b+56, b+228, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[566]))) = a3
	if a3 == 0 {
		goto a
	}
	A = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[420])))
	fh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[568])))
	fi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[438])))
	a4 = Fn11998(m, b+52, b+228, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[569]))) = a4
	if a4 == 0 {
		goto a
	}
	B = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[420])))
	fn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[571])))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[438])))
	a5 = Fn11998(m, b+48, b+228, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[572]))) = a5
	if a5 == 0 {
		goto a
	}
	C = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[420])))
	ft = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[574])))
	fu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[438])))
	a6 = Fn11998(m, b+44, b+228, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[575]))) = a6
	if a6 == 0 {
		goto a
	}
	D = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[420])))
	fz = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[577])))
	fA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[438])))
	a7 = Fn11998(m, b+40, b+228, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[578]))) = a7
	if a7 == 0 {
		goto a
	}
	E = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[420])))
	fF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[580])))
	fG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[438])))
	a8 = Fn11998(m, b+36, b+228, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[581]))) = a8
	if a8 == 0 {
		goto a
	}
	F = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[420])))
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[583])))
	fM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[438])))
	a9 = Fn11998(m, b+32, b+228, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[584]))) = a9
	if a9 == 0 {
		goto a
	}
	G = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[420])))
	fR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[586])))
	fS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[438])))
	ba = Fn11998(m, b+28, b+228, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[587]))) = ba
	if ba == 0 {
		goto a
	}
	H = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[420])))
	fX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[589])))
	fY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[438])))
	bb = Fn11998(m, b+24, b+228, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[590]))) = bb
	if bb == 0 {
		goto a
	}
	I = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[420])))
	f3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[592])))
	f4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[438])))
	bc = Fn11998(m, b+20, b+228, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[593]))) = bc
	if bc == 0 {
		goto a
	}
	af = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[420])))
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[595])))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[438])))
	bd = Fn11998(m, b+16, b+228, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[596]))) = bd
	if bd == 0 {
		goto a
	}
	ag = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[420])))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[487])))
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[598])))
	be = Fn11998(m, b+12, b+228, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[599]))) = be
	if be == 0 {
		goto a
	}
	ah = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[420])))
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[544])))
	gj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[535])))
	bf = Fn11998(m, b+8, b+228, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[601]))) = bf
	if bf == 0 {
		goto a
	}
	ai = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[420])))
	gn = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[548])))
	gp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[538])))
	bg = Fn11998(m, b+4, b+228, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[603]))) = bg
	if bg == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		aj = 0
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	ak = 0
	if bi == ak {
		bl = ak
		goto c
	}
	aj = ak
b:
	m.G0 = b + 240
	return aj
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = bl
	goto b
a:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		aj = am
		goto b
	}
	al = -1
	bk = bj + al
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		aj = al
		goto b
	}
	bl = al
	goto c
}
