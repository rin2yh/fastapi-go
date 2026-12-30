//go:build !arm64 && !amd64

package p5

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p4"
	"unsafe"
)

func Fn6966(m *base.Module, l0 int32) int32 {
	a := m.M
	var Qg, b, Qh, qD, Qi, Qj, Qk, qE, qF, kP, mA, qG, qH, qI, qJ, qK int32
	var qL, mB, Ql, Qm, Qn, Qo, mC, qM, mD, qN, Qp, qO, mE, Qq, qP, Qr int32
	var qQ, qR, qS, qT, qU, qV, qW, mF, a4, hn, qX, qY, mG, Qs, Qt, f0 int32
	var kQ, eh, Qu, Qv, qZ, q0, Qw, q1, q2, mH, ho, Qx, Qy, mI, kR, mJ int32
	var mK, kS, kT, mL, mM, kU, mN, Qz, QA, q3, q4, kV, QB, kW, q5, q6 int32
	var QC, q7, q8, mO, kX, q9, ra, rb, mP, mQ, rc, rd, re, rf, rg, mR int32
	var rh, QD, QE, QF, ri, rj, QG, rk, QH, QI, rl, hp, rm, rn, ro, rp int32
	var QJ, QK, rq, QL, QM, mS, QN, rr, QO, QP, QQ, mT, QR, QS, QT, QU int32
	var mU, QV, QW, rs, QX, QY, QZ, Q0, Q1, Q2, Q3, Q4, Q5, Q6, Q7, Q8 int32
	var Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, aN, Rn int32
	var Ro, Rp, kY, f1, rt, ru, Rq, Rr, Rs, rv, rw, hq, Rt, Ru, f2, rx int32
	var Rv, Rw, Rx, ry, rz, hr, Ry, Rz, f3, rA, RA, RB, RC, rB, rC, hs int32
	var RD, RE, f4, rD, RF, RG, RH, rE, rF, ht, RI, RJ, f5, rG, RK, RL int32
	var RM, rH, rI, hu, RN, RO, f6, rJ, RP, RQ, RR, rK, rL, hv, RS, RT int32
	var f7, rM, RU, RV, RW, rN, rO, hw, RX, RY, f8, rP, RZ, R0, R1, rQ int32
	var rR, hx, R2, R3, f9, rS, R4, R5, R6, rT, rU, hy, R7, R8, ga, rV int32
	var R9, Sa, Sb, rW, rX, hz, Sc, Sd, gb, rY, Se, Sf, Sg, rZ, r0, hA int32
	var Sh, Si, gc, r1, Sj, Sk, Sl, r2, r3, hB, Sm, Sn, gd, r4, So, Sp int32
	var Sq, r5, r6, mV, Sr, Ss, mW, St, bz, r7, r8, kZ, r9, ge, sa, Su int32
	var Sv, Sw, sb, sc, gf, sd, Sx, Sy, Sz, se, sf, sg, sh, si, SA, mX int32
	var SB, ei, SC, sj, gg, sk, SD, SE, SF, sl, sm, sn, so, sp, SG, mY int32
	var SH, ej, SI, sq, gh, sr, SJ, SK, SL, ss, st, su, sv, sw, SM, mZ int32
	var SN, ek, SO, sx, gi, sy, SP, SQ, SR, sz, sA, sB, sC, sD, SS, m0 int32
	var ST, el, SU, sE, gj, sF, SV, SW, SX, sG, sH, sI, sJ, sK, SY, m1 int32
	var SZ, em, S0, sL, gk, sM, S1, S2, S3, sN, sO, sP, sQ, m2, S4, S5 int32
	var sR, S6, en, sS, S7, sT, gl, sU, S8, S9, Ta, sV, sW, sX, sY, k0 int32
	var Tb, Tc, Td, Te, bA, sZ, s0, k1, s1, gm, s2, Tf, Tg, Th, s3, s4 int32
	var gn, s5, Ti, Tj, Tk, s6, s7, s8, s9, m3, Tl, Tm, ta, Tn, eo, tb int32
	var To, tc, gp, td, Tp, Tq, Tr, te, tf, tg, th, gq, Ts, Tt, Tu, Tv int32
	var Tw, Tx, aO, k2, ti, tj, tk, cO, tl, gr, tm, Ty, Tz, TA, tn, to int32
	var gs, tp, TB, TC, TD, tq, tr, gt, ts, TE, TF, TG, tt, tu, gu, tv int32
	var TH, TI, TJ, tw, tx, ty, tz, hC, TK, TL, TM, TN, TO, a5, m4, tA int32
	var tB, gv, tC, gw, tD, TP, TQ, TR, tE, tF, gx, tG, TS, TT, TU, tH int32
	var tI, gy, tJ, TV, TW, TX, tK, tL, tM, tN, k3, TY, TZ, T1, T2, bB int32
	var tO, tP, k4, tQ, gz, tR, T3, T4, T5, tS, tT, gA, tU, T6, T7, T8 int32
	var tV, tW, tX, tY, m5, T9, Ua, tZ, Ub, ep, t0, Uc, t1, gB, t2, Ud int32
	var Ue, Uf, t3, t4, t5, t6, aZ, Ug, Uh, Ui, Uj, Uk, Ul, Um, Un, Uo int32
	var Up, Uq, Ur, Us, gC, m6, t7, Ut, Uu, Uv, t8, t9, Uw, Ux, aC, ua int32
	var aD, k5, ub, uc, ud, a0, k6, ue, m7, uf, Uy, Uz, aa, m8, UA, UB int32
	var ug, uh, bW, ui, uj, UC, UD, UE, uk, hD, ul, UF, UG, UH, UI, bX int32
	var UJ, hE, UK, UL, UM, um, UN, UO, un, uo, up, uq, ur, cP, us, ut int32
	var UP, UQ, UR, k7, hF, US, UT, UU, UV, eq, UW, hG, m9, UX, UY, er int32
	var uu, uv, UZ, U0, U1, uw, U2, U3, ux, uy, uz, uA, na, U4, U5, es int32
	var U6, uB, uC, U7, U8, U9, uD, uE, uF, uG, uH, uI, uJ, uK, Va, Vb int32
	var aE, uL, bo, uM, uN, uO, cQ, uP, nb, uQ, Vc, Vd, bY, uR, Ve, Vf int32
	var uS, uT, nc, Vg, Vh, et, k8, Vi, uU, uV, Vj, Vk, Vl, uW, uX, uY int32
	var uZ, u0, u1, u2, u3, nd, k9, Vm, u4, Vn, Vo, v, Vp, Vq, cR, Vr int32
	var u5, Vs, u6, Vt, Vu, gD, ne, u7, u8, nf, Vv, Vw, cS, u9, va, vb int32
	var ng, Vx, Vy, eu, vc, vd, Vz, VA, VB, ve, VC, VD, vf, vg, vh, vi int32
	var vj, hH, VE, VF, VG, VH, ev, VI, ew, vk, vl, VJ, VK, VL, vm, VM int32
	var VN, vn, vo, vp, vq, hI, VO, vr, VP, VQ, VR, ex, VS, VT, nh, vs int32
	var vt, VU, VV, ey, vu, vv, VW, VX, VY, vw, VZ, V0, vx, vy, vz, vA int32
	var cT, vB, vC, V1, V2, V3, ni, hJ, V4, V5, V6, V7, ez, V8, hK, nj int32
	var V9, Wa, eA, vD, vE, Wb, Wc, Wd, vF, We, Wf, vG, vH, vI, vJ, vK int32
	var Wg, Wh, nk, Wi, eB, Wj, vL, vM, Wk, Wl, Wm, vN, vO, vP, vQ, Wn int32
	var Wo, cU, Wp, vR, Wq, vS, Wr, Ws, eC, vT, vU, aF, vV, vW, vX, a6 int32
	var gE, vY, vZ, v0, bC, la, v1, v2, nl, Wt, bi, Wu, Wv, v3, v4, a7 int32
	var hL, v5, Ww, Wx, Wy, v6, Wz, WA, WB, v7, WC, WD, WE, WF, WG, WH int32
	var v8, WI, WJ, v9, wa, wb, lb, WK, WL, eD, WM, wc, WN, WO, WP, lc int32
	var wd, we, wf, wg, wh, wi, wj, wk, nm, ld, WQ, wl, WR, WS, d, bj int32
	var wm, wn, WT, WU, WV, wo, wp, WW, WX, WY, wq, wr, WZ, W0, W1, ws int32
	var wt, W2, W3, W4, W5, W6, W7, wu, W8, W9, wv, ww, wx, wy, Xa, Xb int32
	var cV, Xc, wz, Xd, wA, Xe, Xf, gF, wB, wC, nn, Xg, Xh, eE, wD, wE int32
	var Xi, Xj, Xk, wF, Xl, Xm, wG, wH, wI, wJ, Xn, Xo, Xp, wK, Xq, Xr int32
	var Xs, Xt, wL, no, bk, wM, wN, Xu, Xv, Xw, wO, wP, Xx, Xy, Xz, wQ int32
	var wR, XA, XB, XC, wS, wT, XD, XE, XF, np, hM, XG, XH, XI, XJ, bZ int32
	var XK, hN, XL, XM, XN, wU, XO, XP, wV, wW, wX, wY, wZ, cW, w0, w1 int32
	var XQ, XR, XS, nq, hO, XT, XU, XV, XW, b0, XX, hP, XY, XZ, X0, w2 int32
	var X1, X2, w3, w4, w5, w6, cX, w7, X3, X4, X5, hQ, nr, X6, X7, X8 int32
	var X9, eF, Ya, hR, ns, Yb, Yc, eG, w8, w9, Yd, Ye, Yf, xa, Yg, Yh int32
	var xb, xc, xd, xe, cY, xf, xg, Yi, Yj, Yk, le, hS, Yl, Ym, Yn, Yo int32
	var eH, Yp, hT, nt, Yq, Yr, eI, xh, xi, Ys, Yt, Yu, xj, Yv, Yw, xk int32
	var xl, xm, xn, cZ, xo, Yx, Yy, Yz, hU, nu, YA, YB, YC, YD, eJ, YE int32
	var hV, nv, YF, YG, eK, xp, xq, YH, YI, YJ, xr, YK, YL, xs, xt, xu int32
	var xv, YM, YN, c0, YO, xw, YP, xx, YQ, YR, c1, lf, xy, xz, xA, c2 int32
	var xB, YS, YT, YU, hW, nw, YV, YW, YX, YY, eL, YZ, hX, xC, eM, xD int32
	var xE, xF, xG, Y0, Y1, Y2, xH, Y3, Y4, xI, xJ, xK, xL, nx, hY, Y5 int32
	var Y6, Y7, Y8, c3, Y9, Za, Zb, Zc, xM, Zd, Ze, xN, xO, xP, xQ, ny int32
	var hZ, Zf, Zg, Zh, Zi, c4, Zj, Zk, Zl, Zm, xR, Zn, Zo, xS, xT, xU int32
	var xV, h0, Zp, xW, Zq, Zr, Zs, gG, Zt, xX, Zu, Zv, eN, xY, xZ, Zw int32
	var Zx, Zy, x0, Zz, ZA, x1, x2, x3, x4, nz, h1, ZB, ZC, ZD, ZE, c5 int32
	var ZF, ZG, ZH, ZI, x5, ZJ, ZK, x6, x7, x8, x9, nA, h2, ZL, ZM, ZN int32
	var ZO, c6, ZP, ZQ, ZR, ZS, ya, ZT, ZU, yb, yc, yd, ye, nB, h3, ZV int32
	var ZW, ZX, ZY, c7, ZZ, Z0, Z1, Z2, yf, Z3, Z4, yg, yh, yi, yj, nC int32
	var h4, Z5, Z6, Z7, Z8, c8, Z9, aaa, aab, aac, yk, aad, aae, yl, ym, yn int32
	var yo, nD, h5, aaf, aag, aah, aai, c9, aaj, aak, aal, aam, yp, aan, aao, yq int32
	var yr, ys, yt, b1, yu, yv, aap, aaq, aar, nE, h6, aas, aat, aau, aav, b2 int32
	var aaw, h7, aax, aay, aaz, yw, aaA, aaB, yx, yy, yz, yA, yB, aaC, aaD, aaE int32
	var yC, eO, yD, aaF, nF, yE, aaG, aaH, aaI, yF, yG, yH, yI, yJ, yK, yL int32
	var aaJ, aG, yM, B, yN, yO, yP, E, nG, yQ, aaK, aaL, s, nH, aaM, aaN int32
	var yR, yS, aaO, aaP, yT, yU, yV, aaQ, aaR, yW, nI, b3, yX, aaS, aaT, aaU int32
	var yY, aaV, aaW, aaX, h8, nJ, aaY, aaZ, aa0, aa1, b4, aa2, h9, aa3, aa4, aa5 int32
	var yZ, aa6, aa7, y0, y1, y2, y3, nK, ia, aa8, aa9, aba, abb, da, abc, abd int32
	var abe, abf, y4, abg, abh, y5, y6, y7, y8, db, y9, za, abi, abj, abk, lg int32
	var ib, abl, abm, abn, abo, b5, abp, ic, abq, abr, abs, zb, abt, abu, zc, zd int32
	var ze, zf, zg, nL, zh, zi, nM, dc, zj, abv, abw, abx, id, nN, aby, abz int32
	var abA, abB, eP, abC, ie, zk, abD, abE, eQ, zl, zm, abF, abG, abH, zn, abI int32
	var abJ, zo, lh, zp, zq, dd, zr, zs, abK, abL, abM, li, ig, abN, abO, abP int32
	var abQ, eR, abR, ih, zt, abS, abT, eS, zu, zv, abU, abV, abW, zw, abX, abY int32
	var zx, lj, zy, zz, ii, abZ, ab0, ab1, ab2, eT, ab3, eU, lk, zA, zB, ab4 int32
	var ab5, ab6, zC, ab7, ab8, zD, ll, zE, zF, ij, ab9, zG, aca, acb, acc, gH int32
	var acd, zH, ace, acf, eV, zI, zJ, acg, ach, aci, zK, acj, ack, zL, lm, zM int32
	var zN, acl, acm, zO, eW, acn, zP, aco, acp, acq, ln, zQ, zR, zS, zT, zU int32
	var zV, zW, zX, acr, acs, de, act, zY, acu, zZ, acv, acw, eX, z0, z1, z2 int32
	var z3, z4, aH, nO, z5, z6, z7, lo, ao, nP, z8, z9, aS, nQ, Aa, acx int32
	var acy, x, nR, acz, acA, Ab, Ac, bp, Ad, acB, acC, acD, Ae, acE, acF, acG int32
	var Af, acH, acI, acJ, acK, acL, acM, Ag, acN, acO, Ah, Ai, Aj, bD, Ak, acP int32
	var acQ, acR, Al, acS, acT, acU, ik, Am, acV, acW, acX, acY, bE, acZ, ac0, nS int32
	var An, il, ac1, ac2, ac3, Ao, ac4, ac5, Ap, Aq, Ar, As, b6, At, Au, ac6 int32
	var ac7, ac8, nT, im, ac9, ada, adb, adc, b7, add, in, ade, adf, adg, Av, adh int32
	var adi, Aw, Ax, Ay, Az, b8, AA, adj, adk, adl, io, AB, adm, adn, ado, adp int32
	var b9, adq, ip, adr, ads, adt, AC, adu, adv, AD, AE, AF, AG, nU, adw, adx int32
	var eY, ady, AH, AI, adz, adA, adB, AJ, AK, AL, AM, AN, AO, AP, AQ, nV int32
	var nW, adC, AR, adD, aP, ca, AS, adE, adF, adG, AT, adH, adI, adJ, iq, nX int32
	var adK, adL, adM, adN, cb, adO, ir, adP, adQ, adR, AU, adS, adT, AV, AW, AX int32
	var nY, df, AY, adU, adV, adW, is, nZ, adX, adY, adZ, ad0, cc, ad1, it, ad2 int32
	var ad3, ad4, AZ, ad5, ad6, A0, A1, A2, A3, A4, ad7, ad8, ad9, A5, eZ, n0 int32
	var aea, A6, aeb, aec, aed, A7, A8, A9, Ba, Bb, h, aee, aef, dg, aeg, Bc int32
	var aeh, Bd, aei, aej, g, Be, Bf, Bg, lp, aek, Bh, ael, aem, c, Bi, Bj int32
	var aen, aeo, dh, aep, Bk, aeq, Bl, aer, aes, di, Bm, Bn, Bo, dj, Bp, Bq int32
	var Br, aet, aeu, aev, lq, iu, aew, aex, aey, aez, e0, aeA, iv, Bs, e1, Bt int32
	var Bu, Bv, Bw, aeB, aeC, aeD, Bx, aeE, aeF, By, Bz, BA, BB, aeG, aeH, dk int32
	var BC, aeI, BD, aeJ, BE, aeK, aeL, dl, BF, BG, BH, cd, BI, aeM, aeN, aeO int32
	var BJ, aeP, aeQ, aeR, iw, n1, aeS, aeT, aeU, aeV, e2, aeW, ix, BK, e3, BL int32
	var BM, BN, BO, aeX, aeY, aeZ, BP, ae0, ae1, BQ, BR, BS, BT, bF, BU, BV int32
	var ae2, ae3, ae4, BW, BX, ae5, ae6, ae7, BY, iy, ae8, ae9, afa, afb, dm, afc int32
	var iz, e4, BZ, B0, afd, afe, aff, B1, afg, afh, B2, B3, B4, B5, bG, B6 int32
	var afi, afj, afk, afl, bH, B7, B8, afm, afn, afo, B9, Ca, afp, afq, afr, n2 int32
	var iA, afs, aft, afu, afv, ce, afw, Cb, Cc, Cd, Ce, Cf, Cg, e5, Ch, Ci int32
	var afx, afy, afz, Cj, afA, afB, Ck, Cl, Cm, Cn, cf, Co, Cp, afC, afD, afE int32
	var Cq, Cr, afF, afG, afH, n3, iB, afI, afJ, afK, afL, e6, afM, iC, n4, afN int32
	var afO, e7, Cs, Ct, afP, afQ, afR, Cu, afS, afT, Cv, Cw, Cx, Cy, n5, cg int32
	var Cz, afU, afV, afW, CA, afX, afY, afZ, iD, af0, CB, af1, af2, af3, e8, af4 int32
	var iE, CC, af5, af6, e9, CD, CE, af7, af8, af9, CF, aga, agb, CG, CH, CI int32
	var CJ, iF, agc, CK, agd, age, agf, gI, agg, CL, agh, agi, fa, CM, CN, agj int32
	var agk, agl, CO, agm, agn, CP, CQ, CR, CS, dn, CT, CU, ago, agp, agq, lr int32
	var iG, agr, ags, agt, agu, fb, agv, iH, n6, agw, agx, fc, CV, CW, agy, agz int32
	var agA, CX, agB, agC, CY, CZ, C0, C1, ch, C2, C3, agD, agE, agF, C4, C5 int32
	var agG, agH, agI, n7, iI, agJ, agK, agL, agM, fd, agN, iJ, n8, agO, agP, fe int32
	var C6, C7, agQ, agR, agS, C8, agT, agU, C9, Da, Db, Dc, bI, Dd, agV, agW int32
	var agX, De, agY, agZ, ag0, iK, Df, ag1, ag2, ag3, ag4, ci, ag5, iL, ag6, ag7 int32
	var ag8, Dg, ag9, aha, Dh, Di, Dj, Dk, n9, do, Dl, ahb, ahc, ahd, iM, oa int32
	var ahe, ahf, ahg, ahh, ff, ahi, iN, Dm, ahj, ahk, fg, Dn, Do, ahl, ahm, ahn int32
	var Dp, aho, ahp, Dq, Dr, Ds, Dt, iO, ob, ahq, ahr, ahs, aht, gJ, ahu, Du int32
	var ahv, ahw, fh, Dv, Dw, ahx, ahy, ahz, Dx, ahA, ahB, Dy, Dz, DA, DB, dp int32
	var DC, DD, ahC, ahD, ahE, ls, iP, ahF, ahG, ahH, ahI, fi, ahJ, iQ, oc, ahK int32
	var ahL, fj, DE, DF, ahM, ahN, ahO, DG, ahP, ahQ, DH, DI, DJ, DK, cj, DL int32
	var ahR, ahS, ahT, iR, DM, ahU, ahV, ahW, ahX, fk, ahY, iS, od, ahZ, ah0, fl int32
	var DN, DO, ah1, ah2, ah3, DP, ah4, ah5, DQ, DR, DS, DT, oe, dq, DU, ah6 int32
	var ah7, ah8, iT, of, ah9, aia, aib, aic, fm, aid, iU, DV, aie, aif, fn, DW int32
	var DX, aig, aih, aii, DY, aij, aik, DZ, D0, D1, D2, og, iV, ail, aim, ain int32
	var aio, dr, aip, aiq, air, ais, D3, ait, aiu, D4, D5, D6, D7, oh, iW, aiv int32
	var aiw, aix, aiy, ds, aiz, aiA, aiB, aiC, D8, aiD, aiE, D9, Ea, Eb, Ec, oi int32
	var iX, aiF, aiG, aiH, aiI, dt, aiJ, aiK, aiL, aiM, Ed, aiN, aiO, Ee, Ef, Eg int32
	var Eh, du, Ei, Ej, aiP, aiQ, aiR, lt, iY, aiS, aiT, aiU, aiV, fo, aiW, iZ int32
	var oj, aiX, aiY, fp, Ek, El, aiZ, ai0, ai1, Em, ai2, ai3, En, Eo, Ep, Eq int32
	var ok, i0, ai4, ai5, ai6, ai7, dv, ai8, ai9, aja, ajb, Er, ajc, ajd, Es, Et int32
	var Eu, Ev, ol, i1, aje, ajf, ajg, ajh, dw, aji, ajj, ajk, ajl, Ew, ajm, ajn int32
	var Ex, Ey, Ez, EA, EB, i2, ajo, ajp, ajq, ajr, fq, ajs, fr, EC, ED, ajt int32
	var aju, ajv, EE, ajw, ajx, EF, EG, EH, EI, i3, ajy, EJ, ajz, ajA, ajB, gK int32
	var ajC, EK, ajD, ajE, fs, EL, EM, ajF, ajG, ajH, EN, ajI, ajJ, EO, EP, EQ int32
	var i4, om, ajK, ajL, ajM, ajN, gL, ajO, ER, ajP, ajQ, ft, ES, ET, ajR, ajS int32
	var ajT, EU, ajU, ajV, EV, EW, EX, i5, EY, ajW, ajX, ajY, ajZ, dx, aj0, aj1 int32
	var aj2, aj3, EZ, aj4, aj5, E0, E1, E2, E3, aj6, aj7, fu, E4, aj8, E5, aj9 int32
	var aka, akb, E6, E7, E8, E9, Fa, Fb, Fc, Fd, akc, akd, gM, aI, Fe, Ff int32
	var Fg, ab, Fh, Fi, Fj, aQ, on, oo, Fk, ake, akf, y, akg, akh, Fl, Fm int32
	var Fn, i6, aki, akj, akk, akl, akm, ap, akn, ako, akp, Fo, akq, akr, aks, akt int32
	var Fp, Fq, op, i7, aku, akv, akw, akx, dy, aky, akz, akA, akB, Fr, akC, akD int32
	var Fs, Ft, Fu, Fv, dz, Fw, Fx, akE, akF, akG, lu, i8, akH, akI, akJ, akK int32
	var fv, akL, i9, oq, akM, akN, fw, Fy, Fz, akO, akP, akQ, FA, akR, akS, FB int32
	var FC, FD, FE, FF, akT, akU, akV, FG, dA, FH, or, akW, akX, akY, akZ, FI int32
	var ak0, ak1, FJ, FK, FL, FM, FN, FO, ak2, ak3, dB, FP, ak4, FQ, ak5, FR int32
	var ak6, ak7, ck, FS, FT, bJ, os, FU, ak8, ak9, ala, ja, ot, alb, alc, ald int32
	var ale, bl, alf, FV, alg, alh, FW, ali, alj, FX, alk, all, FY, gN, FZ, F0 int32
	var F1, F2, alm, aln, jb, F3, fx, F4, F5, F6, F7, alo, alp, alq, F8, alr int32
	var als, F9, Ga, Gb, alt, alu, Gc, fy, alv, Gd, alw, alx, aly, Ge, Gf, Gg int32
	var Gh, Gi, Gj, Gk, Gl, alz, alA, gO, ou, jc, alB, alC, alD, alE, gP, alF int32
	var Gm, gQ, Gn, Go, Gp, Gq, Gr, Gs, alG, alH, alI, Gt, Gu, Gv, ov, lv int32
	var alJ, Gw, alK, alL, u, bq, Gx, alM, alN, dC, ow, Gy, alO, alP, dD, alQ int32
	var Gz, alR, GA, alS, alT, gR, GB, GC, GD, gS, GE, GF, GG, jd, alU, alV int32
	var alW, alX, fz, alY, alZ, GH, je, GI, GJ, GK, GL, GM, gT, GN, GO, GP int32
	var GQ, GR, al0, al1, al2, GS, GT, ox, jf, al3, al4, al5, al6, dE, al7, al8 int32
	var al9, ama, GU, amb, amc, GV, GW, GX, GY, oy, jg, amd, ame, amf, amg, dF int32
	var amh, ami, amj, amk, GZ, aml, amm, G4, Ha, Hb, Hc, oz, jh, amn, amo, amp int32
	var amq, dG, amr, ams, amt, amu, Hd, amv, amw, He, Hf, Hg, Hh, oA, ji, amx int32
	var amy, amz, amA, dH, amB, amC, amD, amE, Hi, amF, amG, Hj, Hk, Hl, Hm, oB int32
	var jj, amH, amI, amJ, amK, dI, amL, amM, amN, amO, Hn, amP, amQ, Ho, Hp, Hq int32
	var Hr, jk, oC, amR, amS, amT, amU, gU, amV, Hs, amW, amX, fA, Ht, Hu, amY int32
	var amZ, am0, Hv, am1, am2, Hw, Hx, Hy, Hz, am3, am4, gV, oD, jl, am5, am6 int32
	var am7, am8, gW, am9, HA, fB, HB, HC, HD, HE, ana, anb, anc, HF, and, ane int32
	var HG, HH, HI, HJ, HK, anf, ang, oE, anh, dJ, ani, HL, HM, HN, HO, anj int32
	var ank, anl, oF, HP, HQ, HR, HS, oG, lw, anm, HT, ann, ano, aR, dK, HU int32
	var anp, anq, anr, jm, oH, ans, ant, anu, anv, cl, anw, jn, anx, anz, anA, HV int32
	var anB, anC, HW, HX, HY, HZ, dL, H0, anD, anE, anF, jo, oI, anG, anH, anI int32
	var anJ, cm, anK, jp, anL, anM, anN, H1, anO, anP, H2, H3, H4, H5, H6, anQ int32
	var anR, oJ, anS, fC, anT, H7, H8, anU, anV, anW, H9, Ia, Ib, Ic, Id, lx int32
	var anX, Ie, anY, anZ, w, an0, an1, an2, If, an3, an4, an5, an6, Ig, Ih, an7 int32
	var an8, an9, Ii, aoa, aob, aoc, aod, Ij, oK, dM, Ik, aoe, aof, aog, jq, oL int32
	var aoh, aoi, aoj, aok, cn, aol, jr, aom, aon, aoo, Il, aop, aoq, Im, In, Io int32
	var Ip, js, aor, Iq, aos, aot, aou, gX, aov, Ir, aow, aox, fD, Is, It, aoy int32
	var aoz, aoA, Iu, aoB, aoC, Iv, Iw, Ix, Iy, jt, aoD, Iz, aoE, aoF, aoG, gY int32
	var aoH, IA, aoI, aoJ, fE, IB, IC, aoK, aoL, aoM, ID, aoN, aoO, IE, IF, IG int32
	var IH, oM, ju, aoP, aoQ, aoR, aoS, dN, aoT, aoU, aoV, aoW, II, aoX, aoY, IJ int32
	var IK, IL, IM, IN, aoZ, ao0, oN, ao1, fF, ao2, IO, IP, ao3, ao4, ao5, IQ int32
	var IR, IS, IT, ao6, ao7, gZ, aJ, oO, IU, IV, IW, F, IX, IY, aK, ly int32
	var IZ, I0, I1, ao8, z, oP, I2, ao9, apa, oQ, I3, I4, g0, co, I5, I6 int32
	var apb, apc, apd, jv, ape, apf, apg, aph, aT, lz, api, apj, apk, I7, I8, apl int32
	var apm, dO, apn, I9, apo, Ja, app, apq, g1, Jb, Jc, Jd, Je, Jf, apr, aps int32
	var jw, fG, Jg, Jh, Ji, apt, apu, apv, Jj, apw, apx, Jk, Jl, oR, Jm, Jn int32
	var oS, jx, apy, apz, apA, apB, fH, apC, fI, oT, Jo, Jp, apD, apE, apF, Jq int32
	var apG, apH, Jr, lA, Js, Jt, jy, cp, Ju, apI, apJ, apK, jz, apL, Jv, apM int32
	var apN, apO, dP, apP, jA, fJ, lB, Jw, Jx, apQ, apR, apS, Jy, apT, apU, Jz int32
	var JA, JB, JC, oU, apV, apW, fK, apX, JD, apY, apZ, ap0, lC, JE, JF, JG int32
	var JH, JI, JJ, JK, JL, ap1, ap2, g2, aL, jB, JM, JN, JO, A, lD, JP int32
	var JQ, JR, C, oV, JS, JT, JU, ap3, t, oW, ap4, ap5, lE, JV, JW, aq int32
	var jC, bK, JX, ap6, ap7, ap8, JY, ap9, aqa, aqb, jD, JZ, aqc, aqd, aqe, aqf int32
	var cq, oX, aqg, jE, aqh, aqi, aqj, J0, aqk, aql, J1, J2, J3, J4, cr, J5 int32
	var J6, aqm, aqn, aqo, J7, J8, aqp, aqq, aqr, lF, jF, aqs, aqt, aqu, aqv, cs int32
	var aqw, jG, aqx, aqy, aqz, J9, aqA, aqB, Ka, Kb, Kc, Kd, Ke, aqC, aqD, dQ int32
	var aqE, Kf, aqF, Kg, aqG, aqH, ct, oY, Kh, Ki, aqI, Kj, aqJ, Kk, aqK, aqL int32
	var cu, Kl, Km, Kn, aqM, aqN, Ko, aqO, aqP, Kp, oZ, dR, aqQ, Kq, aqR, Kr int32
	var aqS, aqT, Ks, Kt, Ku, Kv, Kw, Kx, cv, Ky, Kz, aqU, aqV, aqW, KA, KB int32
	var aqX, aqY, aqZ, lG, jH, aq0, aq1, aq2, aq3, cw, aq4, jI, aq5, aq6, aq7, KC int32
	var aq8, aq9, KD, KE, KF, KG, KH, jJ, o0, ara, arb, arc, ard, fL, are, arf int32
	var KI, arg, arh, fM, KJ, KK, ari, arj, ark, KL, arl, arm, KM, o1, KN, KO int32
	var jK, arn, KP, aro, arp, arq, g3, arr, KQ, ars, art, fN, KR, KS, aru, arv int32
	var arw, KT, arx, ary, KU, o2, KV, KW, arz, arA, KX, dS, arB, KY, KZ, K0 int32
	var arC, arD, arE, lH, K1, K2, K3, K4, K5, K6, K7, K8, bL, K9, La, arF int32
	var arG, arH, Lb, Lc, arI, arJ, arK, o3, jL, arL, arM, arN, arO, dT, arP, jM int32
	var Ld, Le, arQ, arR, arS, Lf, Lg, dU, Lh, arT, arU, arV, jN, o4, arW, arX int32
	var arY, arZ, dV, ar0, jO, Li, Lj, ar1, ar2, ar3, Lk, Ll, bM, Lm, Ln, ar4 int32
	var ar5, ar6, Lo, Lp, ar7, ar8, ar9, o5, jP, asa, asb, asc, asd, dW, ase, jQ int32
	var Lq, Lr, asf, asg, ash, Ls, Lt, cx, Lu, asi, asj, ask, Lv, asl, asm, asn int32
	var jR, o6, aso, asp, asq, asr, dX, ass, jS, Lw, Lx, ast, asu, asv, Ly, Lz int32
	var asw, asx, dY, asy, LA, asz, LB, asA, asB, br, LC, LD, asC, asD, cy, asE int32
	var asF, dZ, asG, LE, asH, LF, asI, asJ, g4, LG, LH, LI, o7, asK, asL, g5 int32
	var LJ, LK, LL, asM, fO, LM, g6, LN, LO, LP, LQ, LR, LS, LT, LU, o8 int32
	var LV, LW, LX, o9, LY, LZ, asN, asO, asP, L0, L3, cz, L5, L7, asQ, asR int32
	var asS, pa, jT, asT, asU, asV, asW, d0, asX, jU, Ma, Mb, asY, asZ, as0, Mc int32
	var Md, cA, Me, as1, as2, as3, Mf, as4, as5, as6, jV, pb, as7, as8, as9, ata int32
	var d1, atb, jW, Mg, Mh, atc, atd, ate, Mi, Mj, bN, Mk, Ml, atf, atg, ath int32
	var Mm, Mn, ati, atj, atk, pc, jX, atl, atm, atn, ato, d2, atp, jY, Mo, Mp int32
	var atq, atr, ats, Mq, Mr, d3, Ms, att, atu, atv, jZ, pd, atw, atx, aty, atz int32
	var d4, atA, j0, Mt, Mu, atB, atC, atD, Mv, Mw, pe, j1, atE, atF, atG, atH int32
	var fP, atI, Mx, atJ, atK, atL, My, Mz, bO, MA, MB, atM, atN, atO, MC, MD int32
	var atP, atQ, atR, pf, j2, atS, atT, atU, atV, d5, atW, j3, ME, MF, atX, atY int32
	var atZ, pg, MG, MH, cB, MI, at0, at1, at2, MJ, at3, at4, at5, j4, ph, at6 int32
	var at7, at8, at9, d6, aua, j5, MK, ML, aub, auc, aud, MM, MN, pi, j6, aue int32
	var auf, aug, auh, fQ, aui, MO, auj, auk, aul, MP, MQ, bm, MR, MS, aum, aun int32
	var auo, MT, MU, aup, auq, aur, MV, MW, aus, aut, auu, MX, MY, auv, auw, aux int32
	var MZ, M0, auy, auz, auA, M1, M2, auB, auC, auD, M3, M4, j7, lI, M5, lJ int32
	var M6, lK, pj, pk, pl, pm, pn, po, pp, M7, j8, M8, j9, M9, Na, Nb int32
	var lL, Nc, pq, Nd, pr, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, ps int32
	var ka, No, Np, Nq, Nr, Ns, lM, lN, Nt, pt, pu, pv, pw, Nu, px, py int32
	var pz, pA, pB, Nv, Nw, pC, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG int32
	var lO, kb, kc, NH, NI, NJ, NK, NL, NM, pD, pE, lP, pF, pG, NN, pH int32
	var d7, d8, d9, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ, N0 int32
	var N1, N2, N3, N4, fR, fS, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, Oe int32
	var Of, pI, pJ, pK, lQ, lR, lS, lT, Og, Oh, Oi, Oj, Ok, Ol, Om, pL int32
	var On, pM, Oo, pN, Op, pO, Oq, pP, Or, pQ, lU, pR, pS, Os, lV, aM int32
	var pT, pU, Ot, g7, g8, g9, Ou, Ov, Ow, Ox, Oy, Oz, OA, OB, pV, pW int32
	var cC, cD, cE, OC, OD, OE, OF, OG, OH, OI, OJ, OK, OL, OM, ON, OO int32
	var OP, pX, pY, pZ, p0, OQ, OR, OS, OT, OU, OV, OW, OX, p1, OY, OZ int32
	var O0, O1, O2, O3, p2, ea, eb, ec, p3, lW, cF, cG, cH, cI, O4, O5 int32
	var O6, O7, O8, O9, Pa, Pb, p4, lX, Pc, p5, Pd, Pe, Pf, lY, bP, bQ int32
	var Pg, lZ, kd, p6, Ph, Pi, ke, l1, Pj, Pk, l2, l3, a1, a2, a3, p7 int32
	var l4, l5, l6, l7, l8, l9, ma, Pl, p8, p9, qa, kf, mb, bR, bS, ac int32
	var ad, ae, af, Pm, ha, mc, kg, kh, ki, kj, kk, Pn, kl, hb, Po, bT int32
	var bU, bV, fT, fU, fV, fW, G, H, I, J, K, km, kn, ko, kp, kq int32
	var kr, Pp, qb, qc, qd, qe, ar, as, at, au, qf, md, me, mf, mg, mh int32
	var mi, mj, Pq, Pr, Ps, qg, Pt, Pu, Pv, Pw, Px, Py, Pz, ks, kt, ku int32
	var kv, PA, qh, qi, qj, qk, ql, qm, mk, ml, mm, mn, mo, mp, mq, PB int32
	var PC, PD, qn, a8, a9, ba, bb, qo, aU, aV, ed, ee, ef, eg, qp, mr int32
	var ms, mt, mu, mv, mw, mx, hc, hd, he, PE, aW, aX, aY, PF, PG, PH int32
	var PI, PJ, PK, L, N, O, P, Q, R, PL, bn, bs, bt, bu, bv, bw int32
	var bx, by, PM, PN, kw, S, T, D, U, V, W, X, Y, Z, PO, PP int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, i, j, k, l, n, o, p int32
	var q, r, PQ, PR, hf, hg, hh, hi, hj, hk, hl, hm, ag, ah, ai, aj int32
	var ak, al, am, an, PS, PT, kx, ky, kz, kA, kB, kC, kD, av, aw, ax int32
	var ay, az, aA, aB, PU, PV, kE, kF, kG, kH, kI, kJ, bc, bd, be, bf int32
	var bg, bh, PW, PX, kK, kL, kM, kN, kO, cJ, cK, cL, cM, cN, PY, PZ int32
	var fX, fY, my, fZ, P0, P1, P2, P3, P4, P5, P6, auE, auF, auG, qz, qA int32
	var P7, P8, P9, Qa, e, f, auH, Qb, auI, auJ, qB, Qc, mz, auK, Qd, Qe int32
	var auL, auM, auN, auO, auP, auQ, Qf, qC int32
	var auR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Qp, UJ, UW, U6, Vi, VI, VS, V8, Wj, WM, XK, XX, Ya, Yp, YE, YZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Y9, Zj, Zt, ZF, ZP, ZZ, Z9, aaj, aaw, aaF, aa2, abc, abp, abC, abR, ab3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = acd, acn, acZ, add, adq, ady, adO, ad1, aea, aeA, aeW, afc, afw, afM, af4, agg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = agv, agN, ag5, ahi, ahu, ahJ, ahY, aid, aip, aiz, aiJ, aiW, ai8, aji, ajs, ajC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ajO, aj0, aj8, aky, akL, akW, alf, alv, alF, alY, alZ, al7, amh, amr, amB, amL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = amV, am9, ani, anw, anK, anT, aol, aov, aoH, aoT, ao2, api, apC, apP, apX, aqg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aqw, aq4, are, arf, arr, arB, arP, ar0, ase, ass, asX, atb, atp, atA, atI, atW
	_, _ = aua, aui
	Qg = m.G0
	b = Qg - 256
	m.G0 = b
	Qh = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[0])))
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
	auH = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(auH)+uint32(_consts[0])))
	if Qb == 0 {
		goto hQ
	}
	auI = m.G1
	auJ = *(*int32)(unsafe.Add(a, uint32(auI)+uint32(_consts[1])))
	if f^1|base.B2i32(auJ == 0) != 0 {
		mz = Qb
		goto hR
	}
	qB = m.G1
	Fn7008(m, qB+67183, e, qB+4278)
	a = m.M
	Qc = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[0])))
	if Qc == 0 {
		goto v
	}
	mz = Qc
hR:
	auK = m.G1
	*(*int32)(unsafe.Add(a, uint32(auK)+uint32(_consts[0]))) = 0
	Qd = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < Qd {
		goto v
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = Qe
	if Qe != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
v:
	auP = m.G1
	auQ = *(*int32)(unsafe.Add(a, uint32(auP)+uint32(_consts[0])))
	if auQ != 0 {
		goto hS
	}
	Qf = -1
hT:
	qC = Qf
	goto bp
hN:
	Qi = m.G1
	Qj = m.G6
	Qk = *(*int32)(unsafe.Add(a, uint32(Qj)))
	m.Env.PyErr_SetString(m, Qk, Qi+94474)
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
	qI = m.Env.PyImport_AddModuleRef(m, qH+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[2]))) = qI
	if qI == 0 {
		e = 1
		f = mA
		goto a
	}
	qJ = m.G1
	qK = m.Env.PyImport_AddModuleRef(m, qJ+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[3]))) = qK
	if qK == 0 {
		e = 1
		f = mA
		goto a
	}
	qL = 0
	mB = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[0])))
	Qm = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[2])))
	Qn = m.Env.PyObject_SetAttrString(m, Ql, mB+76223, Qm)
	a = m.M
	if !(qL <= Qn) {
		e = 1
		f = qL
		goto a
	}
	Qo = m.G7
	mC = *(*int32)(unsafe.Add(a, uint32(Qo)))
	if mC&-65536 == 51314688 {
		goto hV
	}
	qM = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(mC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(mC)>>(uint(qM)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	mD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mD + 67188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mD + 49329
	qN = b + 48
	Qp = m.Env.PyOS_snprintf(m, qN, int32(200), mD+66380, b+qM)
	a = m.M
	qO = 1
	mE = 0
	Qq = m.Env.PyErr_WarnEx(m, mE, qN, qO)
	a = m.M
	if Qq < mE {
		e = qO
		f = mE
		goto a
	}
hV:
	qP = 0
	Qr = m.G1
	qQ = m.Env.PyTuple_New(m, qP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[4]))) = qQ
	if qQ == 0 {
		e = 1
		f = qP
		goto a
	}
	qR = 0
	qS = m.G1
	qT = m.Env.PyBytes_FromStringAndSize(m, qS+95378, qR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[5]))) = qT
	if qT == 0 {
		e = 1
		f = qR
		goto a
	}
	qU = 0
	qV = m.G1
	qW = m.Env.PyUnicode_FromStringAndSize(m, qV+95378, qU)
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
	Qs = m.G1
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(Qs+379376+mG))))
	f0 = qY
	kQ = Qt | 65280
	eh = mG + 1
hX:
	if kQ&1 == 0 {
		goto hY
	}
	Qu = m.G1
	Qv = int32(*(*uint8)(unsafe.Add(a, uint32(Qu+379376+eh))))
	*(*uint8)(unsafe.Add(a, uint32(hn+f0))) = uint8(Qv)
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
	Qz = m.G1
	QA = int32(*(*uint16)(unsafe.Add(a, uint32(Qz+376768+kU))))
	q3 = QA & 2047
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
	QB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kW = QB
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
	Qw = m.G1
	q1 = Qw + 379376 + eh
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
	Qx = m.G1
	Qy = int32(*(*uint8)(unsafe.Add(a, uint32(Qx+379376+eh+2))))
	mI = eh + 3
	kR = Qy
	mJ = ho<<7&16256 + mH
	goto bs
bt:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	e = P9
	f = Qa
	goto a
h1:
	auE = m.G1
	auF = m.G6
	auG = *(*int32)(unsafe.Add(a, uint32(auF)))
	m.Env.PyErr_SetString(m, auG, auE+64509)
	a = m.M
	qz = 0
	qA = 1
	P7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < P7 {
		e = qA
		f = qz
		goto a
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = P8
	if P8 != 0 {
		e = qA
		f = qz
		goto a
	}
	P9 = qA
	Qa = qz
	goto bt
h6:
	mO = q7
	kX = -460
h7:
	q9 = m.G1
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(q9+378912+kX+460))))
	rb = m.Env.PyBytes_FromStringAndSize(m, hn+mO, ra)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q9+889188+kX+3388))) = rb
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
		P9 = mQ
		Qa = mP
		goto bt
	}
	e = mQ
	f = mP
	goto a
h3:
	QC = m.G1
	*(*int32)(unsafe.Add(a, uint32(QC+889188+kU+784))) = kW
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
	QD = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(QD+889188+mR)))
	QF = m.Env.PyObject_Hash(m, QE)
	a = m.M
	if QF == -1 {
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
	QG = m.G1
	rk = m.Env.PyLong_FromLong(m, rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[7]))) = rk
	if rk == 0 {
		e = rj
		f = rh
		goto a
	}
	QH = m.Env.PyErr_Occurred(m)
	a = m.M
	if QH != 0 {
		goto c
	}
	QI = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = QI
	rl = 1
	hp = m.Env.PyTuple_Pack(m, rl, b)
	a = m.M
	if hp == 0 {
		goto id
	}
	rm = m.G1
	rn = Fn6967(m, 0, rm+739984, hp)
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
	QJ = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[8])))
	rq = QK
ie:
	if rq != 0 {
		goto bv
	}
id:
	QL = m.Env.PyErr_Occurred(m)
	a = m.M
	if QL == 0 {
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
	P6 = 1
	e = P6
	f = P6
	goto a
bv:
	QM = m.Env.PyErr_Occurred(m)
	a = m.M
	if QM != 0 {
		goto c
	}
	mS = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[8])))
	rr = Fn6967(m, QN, mS+740072, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[9]))) = rr
	if rr != 0 {
		goto ih
	}
	QO = m.Env.PyErr_Occurred(m)
	a = m.M
	if QO != 0 {
		goto c
	}
ih:
	QP = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(QP)+uint32(_consts[10])))
	if QQ == 0 {
		goto ii
	}
	mT = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[0])))
	QS = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[11])))
	QT = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[12])))
	QU = m.Env.PyObject_SetAttr(m, QR, QS, QT)
	a = m.M
	if QU < 0 {
		goto c
	}
ii:
	mU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if mU == 0 {
		goto c
	}
	QV = m.G1
	QW = m.Env.PyDict_GetItemString(m, mU, QV+67188)
	a = m.M
	if QW != 0 {
		goto ij
	}
	rs = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[0])))
	QY = m.Env.PyDict_SetItemString(m, mU, rs+67188, QX)
	a = m.M
	if QY < 0 {
		goto c
	}
ij:
	QZ = Fn6968(m)
	a = m.M
	if QZ < 0 {
		goto c
	}
	Q0 = Fn6969(m)
	a = m.M
	if Q0 < 0 {
		goto c
	}
	Q1 = Fn6970(m)
	a = m.M
	if Q1 < 0 {
		goto c
	}
	Q2 = Fn6971(m)
	a = m.M
	if Q2 < 0 {
		goto c
	}
	Q3 = Fn6972(m)
	a = m.M
	if Q3 < 0 {
		goto c
	}
	Q4 = Fn6973(m)
	a = m.M
	if Q4 < 0 {
		goto c
	}
	Q5 = Fn6974(m)
	a = m.M
	if Q5 < 0 {
		goto c
	}
	Q6 = Fn6975(m)
	a = m.M
	if Q6 < 0 {
		goto c
	}
	Q7 = Fn6976(m)
	a = m.M
	if Q7 < 0 {
		goto c
	}
	Q8 = Fn6977(m)
	a = m.M
	if Q8 < 0 {
		goto c
	}
	Q9 = Fn6978(m)
	a = m.M
	if Q9 < 0 {
		goto c
	}
	Ra = Fn6979(m)
	a = m.M
	if Ra < 0 {
		goto c
	}
	Rb = Fn6980(m)
	a = m.M
	if Rb < 0 {
		goto c
	}
	Rc = Fn6981(m)
	a = m.M
	if Rc < 0 {
		goto c
	}
	Rd = Fn6982(m)
	a = m.M
	if Rd < 0 {
		goto c
	}
	Re = Fn6983(m)
	a = m.M
	if Re < 0 {
		goto c
	}
	Rf = Fn6984(m)
	a = m.M
	if Rf < 0 {
		goto c
	}
	Rg = Fn6985(m)
	a = m.M
	if Rg < 0 {
		goto c
	}
	Rh = Fn6986(m)
	a = m.M
	if Rh < 0 {
		goto c
	}
	Ri = Fn6987(m)
	a = m.M
	if Ri < 0 {
		goto c
	}
	Rj = Fn6988(m)
	a = m.M
	if Rj < 0 {
		goto c
	}
	Rk = Fn6989(m)
	a = m.M
	if Rk < 0 {
		goto c
	}
	Rl = Fn6990(m)
	a = m.M
	if Rl < 0 {
		goto c
	}
	Rm = Fn6991(m)
	a = m.M
	if Rm < 0 {
		goto c
	}
	aN = 1
	Rn = Fn6992(m)
	a = m.M
	if !(0 <= Rn) {
		e = 1
		f = aN
		goto a
	}
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[13])))
	kY = 0
	f1 = Fn6993(m, Rp, kY, kY, kY, kY)
	a = m.M
	if f1 == 0 {
		e = 12
		f = aN
		goto a
	}
	rt = 0
	ru = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[1])))
	Rr = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[13])))
	Rs = m.Env.PyDict_SetItem(m, Rq, Rr, f1)
	a = m.M
	if rt <= Rs {
		goto ik
	}
	aW = f1
	aX = rt
	aY = 12
m:
	PF = 0
	PG = aW
	PH = aX
	PI = PF
	PJ = PF
	PK = aY
il:
	L = PG
	N = PH
	O = PI
	P = 0
	Q = PJ
	R = PK
e:
	PL = 0
	bn = L
	bs = N
	bt = PL
	bu = PL
	bv = O
	bw = P
	bx = Q
	by = R
t:
	PM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < PM {
		goto bw
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = PN
	if PN != 0 {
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
	PO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < PO {
		goto bx
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = PP
	if PP != 0 {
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
	PQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < PQ {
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
	PR = PQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = PR
	if PR != 0 {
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
	PS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < PS {
		kx = ag
		ky = ah
		kz = ai
		kA = aj
		kB = al
		kC = am
		kD = an
		goto T
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = PT
	if PT != 0 {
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
	PU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < PU {
		kE = av
		kF = aw
		kG = ax
		kH = az
		kI = aA
		kJ = aB
		goto U
	}
	PV = PU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = PV
	if PV != 0 {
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
	PW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < PW {
		kK = bc
		kL = bd
		kM = be
		kN = bg
		kO = bh
		goto V
	}
	PX = PW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = PX
	if PX != 0 {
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
	PY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < PY {
		fX = cJ
		fY = cL
		my = cM
		fZ = cN
		goto W
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = PZ
	if PZ != 0 {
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
	P0 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < P0 {
		goto X
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = P1
	if P1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
X:
	if fX == 0 {
		goto Y
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < P2 {
		goto Y
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = P3
	if P3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
Y:
	if fZ == 0 {
		goto Z
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < P4 {
		goto Z
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = P5
	if P5 != 0 {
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
	Rt = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[14])))
	f2 = Fn6993(m, Ru, hq, hq, hq, hq)
	a = m.M
	if f2 == 0 {
		e = 13
		f = aN
		goto a
	}
	rx = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[1])))
	Rw = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[14])))
	Rx = m.Env.PyDict_SetItem(m, Rv, Rw, f2)
	a = m.M
	if !(0 <= Rx) {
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
	Ry = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[15])))
	f3 = Fn6993(m, Rz, hr, hr, hr, hr)
	a = m.M
	if f3 == 0 {
		e = 14
		f = aN
		goto a
	}
	rA = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[1])))
	RB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[15])))
	RC = m.Env.PyDict_SetItem(m, RA, RB, f3)
	a = m.M
	if !(0 <= RC) {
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
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[16])))
	f4 = Fn6993(m, RE, hs, hs, hs, hs)
	a = m.M
	if f4 == 0 {
		e = 15
		f = aN
		goto a
	}
	rD = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[1])))
	RG = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[16])))
	RH = m.Env.PyDict_SetItem(m, RF, RG, f4)
	a = m.M
	if !(0 <= RH) {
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
	RI = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[17])))
	f5 = Fn6993(m, RJ, ht, ht, ht, ht)
	a = m.M
	if f5 == 0 {
		e = 16
		f = aN
		goto a
	}
	rG = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[1])))
	RL = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[17])))
	RM = m.Env.PyDict_SetItem(m, RK, RL, f5)
	a = m.M
	if !(0 <= RM) {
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
	RN = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[18])))
	f6 = Fn6993(m, RO, hu, hu, hu, hu)
	a = m.M
	if f6 == 0 {
		e = 17
		f = aN
		goto a
	}
	rJ = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[1])))
	RQ = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[18])))
	RR = m.Env.PyDict_SetItem(m, RP, RQ, f6)
	a = m.M
	if !(0 <= RR) {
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
	RS = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[19])))
	f7 = Fn6993(m, RT, hv, hv, hv, hv)
	a = m.M
	if f7 == 0 {
		e = 18
		f = aN
		goto a
	}
	rM = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[1])))
	RV = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[19])))
	RW = m.Env.PyDict_SetItem(m, RU, RV, f7)
	a = m.M
	if !(0 <= RW) {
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
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[20])))
	f8 = Fn6993(m, RY, hw, hw, hw, hw)
	a = m.M
	if f8 == 0 {
		e = 19
		f = aN
		goto a
	}
	rP = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[1])))
	R0 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[20])))
	R1 = m.Env.PyDict_SetItem(m, RZ, R0, f8)
	a = m.M
	if !(0 <= R1) {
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
	R2 = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[21])))
	f9 = Fn6993(m, R3, hx, hx, hx, hx)
	a = m.M
	if f9 == 0 {
		e = 20
		f = aN
		goto a
	}
	rS = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[1])))
	R5 = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[21])))
	R6 = m.Env.PyDict_SetItem(m, R4, R5, f9)
	a = m.M
	if !(0 <= R6) {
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
	R7 = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[22])))
	ga = Fn6993(m, R8, hy, hy, hy, hy)
	a = m.M
	if ga == 0 {
		e = 21
		f = aN
		goto a
	}
	rV = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[1])))
	Sa = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[22])))
	Sb = m.Env.PyDict_SetItem(m, R9, Sa, ga)
	a = m.M
	if !(0 <= Sb) {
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
	Sc = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[23])))
	gb = Fn6993(m, Sd, hz, hz, hz, hz)
	a = m.M
	if gb == 0 {
		e = 22
		f = aN
		goto a
	}
	rY = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[1])))
	Sf = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[23])))
	Sg = m.Env.PyDict_SetItem(m, Se, Sf, gb)
	a = m.M
	if !(0 <= Sg) {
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
	Sh = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[24])))
	gc = Fn6993(m, Si, hA, hA, hA, hA)
	a = m.M
	if gc == 0 {
		e = 23
		f = aN
		goto a
	}
	r1 = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[1])))
	Sk = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[24])))
	Sl = m.Env.PyDict_SetItem(m, Sj, Sk, gc)
	a = m.M
	if !(0 <= Sl) {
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
	Sm = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[25])))
	gd = Fn6993(m, Sn, hB, hB, hB, hB)
	a = m.M
	if gd == 0 {
		e = 24
		f = aN
		goto a
	}
	r4 = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[1])))
	Sp = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[25])))
	Sq = m.Env.PyDict_SetItem(m, So, Sp, gd)
	a = m.M
	if !(0 <= Sq) {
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
	Sr = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sr
	Ss = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ss
	mW = 0
	St = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[28])))
	bz = Fn6993(m, St, b+48, 2, mW, mW)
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
	ge = Fn6994(m, bz, r9)
	a = m.M
	if ge == 0 {
		hc = bz
		hd = mW
		he = kZ
		goto D
	}
	sa = 0
	Su = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[1])))
	Sw = m.Env.PyDict_SetItem(m, Sv, r9, ge)
	a = m.M
	if Sw < sa {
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
	gf = Fn6994(m, bz, r8)
	a = m.M
	if gf == 0 {
		aU = bz
		aV = kZ
		goto l
	}
	sd = 0
	Sx = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[1])))
	Sz = m.Env.PyDict_SetItem(m, Sy, r8, gf)
	a = m.M
	if Sz < sd {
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
	SA = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SA
	mX = 0
	SB = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[30])))
	ei = Fn6993(m, SB, b+48, 1, mX, mX)
	a = m.M
	if ei != 0 {
		goto in
	}
	e = 26
	f = 1
	goto a
D:
	PE = 0
	PG = hc
	PH = PE
	PI = hd
	PJ = PE
	PK = he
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
	SC = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[29])))
	gg = Fn6994(m, ei, sj)
	a = m.M
	if gg == 0 {
		hc = ei
		hd = mX
		he = 26
		goto D
	}
	sk = 0
	SD = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[1])))
	SF = m.Env.PyDict_SetItem(m, SE, sj, gg)
	a = m.M
	if !(sk <= SF) {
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
	SG = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SG
	mY = 0
	SH = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[32])))
	ej = Fn6993(m, SH, b+48, 1, mY, mY)
	a = m.M
	if ej == 0 {
		e = 27
		f = 1
		goto a
	}
	SI = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(SI)+uint32(_consts[31])))
	gh = Fn6994(m, ej, sq)
	a = m.M
	if gh == 0 {
		hc = ej
		hd = mY
		he = 27
		goto D
	}
	sr = 0
	SJ = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[1])))
	SL = m.Env.PyDict_SetItem(m, SK, sq, gh)
	a = m.M
	if !(sr <= SL) {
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
	SM = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SM
	mZ = 0
	SN = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[34])))
	ek = Fn6993(m, SN, b+48, 1, mZ, mZ)
	a = m.M
	if ek == 0 {
		e = 28
		f = 1
		goto a
	}
	SO = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[33])))
	gi = Fn6994(m, ek, sx)
	a = m.M
	if gi == 0 {
		hc = ek
		hd = mZ
		he = 28
		goto D
	}
	sy = 0
	SP = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[1])))
	SR = m.Env.PyDict_SetItem(m, SQ, sx, gi)
	a = m.M
	if !(sy <= SR) {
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
	SS = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SS
	m0 = 0
	ST = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[17])))
	el = Fn6993(m, ST, b+48, 1, m0, m0)
	a = m.M
	if el == 0 {
		e = 29
		f = 1
		goto a
	}
	SU = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[35])))
	gj = Fn6994(m, el, sE)
	a = m.M
	if gj == 0 {
		hc = el
		hd = m0
		he = 29
		goto D
	}
	sF = 0
	SV = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[1])))
	SX = m.Env.PyDict_SetItem(m, SW, sE, gj)
	a = m.M
	if !(sF <= SX) {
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
	SY = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SY
	m1 = 0
	SZ = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[37])))
	em = Fn6993(m, SZ, b+48, 1, m1, m1)
	a = m.M
	if em == 0 {
		e = 30
		f = 1
		goto a
	}
	S0 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[36])))
	gk = Fn6994(m, em, sL)
	a = m.M
	if gk == 0 {
		hc = em
		hd = m1
		he = 30
		goto D
	}
	sM = 0
	S1 = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[1])))
	S3 = m.Env.PyDict_SetItem(m, S2, sL, gk)
	a = m.M
	if !(sM <= S3) {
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
	S4 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S4
	S5 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[39])))
	sR = 1
	S6 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[40])))
	en = Fn6993(m, S5, b+48, sR, S6, sR)
	a = m.M
	if en == 0 {
		e = 32
		f = 1
		goto a
	}
	sS = 32
	S7 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[38])))
	gl = Fn6994(m, en, sT)
	a = m.M
	if gl == 0 {
		aU = en
		aV = sS
		goto l
	}
	sU = 0
	S8 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[1])))
	Ta = m.Env.PyDict_SetItem(m, S9, sT, gl)
	a = m.M
	if Ta < sU {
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
	Tb = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Tb
	Tc = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Tc
	Td = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[43])))
	Te = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[44])))
	bA = Fn6993(m, Td, b+48, 2, Te, 1)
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
	gm = Fn6994(m, bA, s1)
	a = m.M
	if gm == 0 {
		aU = bA
		aV = k1
		goto l
	}
	s2 = 0
	Tf = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[1])))
	Th = m.Env.PyDict_SetItem(m, Tg, s1, gm)
	a = m.M
	if Th < s2 {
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
	gn = Fn6994(m, bA, s0)
	a = m.M
	if gn == 0 {
		aU = bA
		aV = k1
		goto l
	}
	s5 = 0
	Ti = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[1])))
	Tk = m.Env.PyDict_SetItem(m, Tj, s0, gn)
	a = m.M
	if Tk < s5 {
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
	Tl = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Tl
	Tm = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[46])))
	ta = 1
	Tn = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[47])))
	eo = Fn6993(m, Tm, b+48, ta, Tn, ta)
	a = m.M
	if eo == 0 {
		e = 34
		f = 1
		goto a
	}
	tb = 34
	To = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[45])))
	gp = Fn6994(m, eo, tc)
	a = m.M
	if gp == 0 {
		aU = eo
		aV = tb
		goto l
	}
	td = 0
	Tp = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(Tp)+uint32(_consts[1])))
	Tr = m.Env.PyDict_SetItem(m, Tq, tc, gp)
	a = m.M
	if Tr < td {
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
	Ts = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ts
	Tt = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Tt
	Tu = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Tu
	Tv = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Tv
	Tw = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[52])))
	Tx = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[53])))
	aO = Fn6993(m, Tw, b+48, 4, Tx, 1)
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
	gr = Fn6994(m, aO, tl)
	a = m.M
	if gr == 0 {
		aU = aO
		aV = cO
		goto l
	}
	tm = 0
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[1])))
	TA = m.Env.PyDict_SetItem(m, Tz, tl, gr)
	a = m.M
	if TA < tm {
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
	gs = Fn6994(m, aO, tk)
	a = m.M
	if gs == 0 {
		aU = aO
		aV = cO
		goto l
	}
	tp = 0
	TB = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[1])))
	TD = m.Env.PyDict_SetItem(m, TC, tk, gs)
	a = m.M
	if TD < tp {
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
	gt = Fn6994(m, aO, tj)
	a = m.M
	if gt == 0 {
		aU = aO
		aV = cO
		goto l
	}
	ts = 0
	TE = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[1])))
	TG = m.Env.PyDict_SetItem(m, TF, tj, gt)
	a = m.M
	if TG < ts {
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
	gu = Fn6994(m, aO, ti)
	a = m.M
	if gu == 0 {
		aU = aO
		aV = cO
		goto l
	}
	tv = 0
	TH = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[1])))
	TJ = m.Env.PyDict_SetItem(m, TI, ti, gu)
	a = m.M
	if TJ < tv {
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
	TK = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TK
	TL = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TL
	TM = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TM
	TN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[57])))
	TO = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[58])))
	a5 = Fn6993(m, TN, b+48, 3, TO, 1)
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
	gw = Fn6994(m, a5, tC)
	a = m.M
	if gw == 0 {
		aU = a5
		aV = gv
		goto l
	}
	tD = 0
	TP = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[1])))
	TR = m.Env.PyDict_SetItem(m, TQ, tC, gw)
	a = m.M
	if TR < tD {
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
	gx = Fn6994(m, a5, tB)
	a = m.M
	if gx == 0 {
		aU = a5
		aV = gv
		goto l
	}
	tG = 0
	TS = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[1])))
	TU = m.Env.PyDict_SetItem(m, TT, tB, gx)
	a = m.M
	if TU < tG {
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
	gy = Fn6994(m, a5, tA)
	a = m.M
	if gy == 0 {
		aU = a5
		aV = gv
		goto l
	}
	tJ = 0
	TV = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[1])))
	TX = m.Env.PyDict_SetItem(m, TW, tA, gy)
	a = m.M
	if TX < tJ {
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
	TY = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TY
	TZ = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TZ
	T1 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[38])))
	T2 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[61])))
	bB = Fn6993(m, T1, b+48, 2, T2, 1)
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
	gz = Fn6994(m, bB, tQ)
	a = m.M
	if gz == 0 {
		aU = bB
		aV = k4
		goto l
	}
	tR = 0
	T3 = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[1])))
	T5 = m.Env.PyDict_SetItem(m, T4, tQ, gz)
	a = m.M
	if T5 < tR {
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
	gA = Fn6994(m, bB, tP)
	a = m.M
	if gA == 0 {
		aU = bB
		aV = k4
		goto l
	}
	tU = 0
	T6 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[1])))
	T8 = m.Env.PyDict_SetItem(m, T7, tP, gA)
	a = m.M
	if T8 < tU {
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
	T9 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T9
	Ua = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[63])))
	tZ = 1
	Ub = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[64])))
	ep = Fn6993(m, Ua, b+48, tZ, Ub, tZ)
	a = m.M
	if ep == 0 {
		e = 38
		f = 1
		goto a
	}
	t0 = 38
	Uc = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[62])))
	gB = Fn6994(m, ep, t1)
	a = m.M
	if gB == 0 {
		aU = ep
		aV = t0
		goto l
	}
	t2 = 0
	Ud = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(Ud)+uint32(_consts[1])))
	Uf = m.Env.PyDict_SetItem(m, Ue, t1, gB)
	a = m.M
	if Uf < t2 {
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
	Ug = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ug
	Uh = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Uh
	auR = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = auR
	Ui = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ui
	Uj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Uj
	Uk = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uk
	Ul = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ul
	Um = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Um
	Un = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Un
	Uo = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Uo
	Up = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Up
	Uq = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Uq
	Ur = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Ur
	Us = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Us
	gC = Fn6995(m, b+48, 15)
	a = m.M
	if gC == 0 {
		e = 40
		f = 1
		goto a
	}
	m6 = 0
	t7 = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[1])))
	Uu = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[77])))
	Uv = m.Env.PyDict_SetItem(m, Ut, Uu, gC)
	a = m.M
	if !(m6 <= Uv) {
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
	Uw = m.G58
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ux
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
	aD = Fn6996(m, aC)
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
	a0 = Fn6997(m, ud, aD)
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
	Uy = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[79])))
	Uz = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[80])))
	aa = Fn6998(m, a0, aD, uf, uf, ue, Uy, Uz)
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
	UA = m.G1
	UB = m.Env.PyDict_SetItemString(m, aa, UA+76538, aC)
	a = m.M
	if 0 <= UB {
		goto cl
	}
	PC = aC
	PD = 59
ip:
	qn = 0
	bn = PC
	bs = qn
	bt = a0
	bu = aD
	bv = qn
	bw = aa
	bx = qn
	by = PD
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
	PA = 0
	qh = ks
	qi = kt
	qj = PA
	qk = ku
	ql = PA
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
	PB = 0
	S = mk
	T = PB
	D = ml
	U = mm
	V = mn
	W = mo
	X = mp
	Y = mq
	Z = PB
	goto f
iq:
	ui = 0
	uj = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[81])))
	UD = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[82])))
	UE = m.Env.PyDict_SetItem(m, bW, UC, UD)
	a = m.M
	if !(ui <= UE) {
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
	UF = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[83])))
	UG = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[79])))
	UH = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[1])))
	UI = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[84])))
	bX = Fn6999(m, hD+738464, ul, UF, ul, UG, UH, UI)
	a = m.M
	if bX == 0 {
		PC = bW
		PD = 62
		goto ip
	}
	UJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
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
	UK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	UL = m.G9
	UM = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[85])))
	if UK != UL {
		goto ir
	}
	UN = m.Env.PyDict_SetItem(m, aa, um, bX)
	a = m.M
	un = UN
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
	UO = m.Env.PyObject_SetItem(m, aa, um, bX)
	a = m.M
	un = UO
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
	UP = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[81])))
	UQ = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[82])))
	UR = m.Env.PyDict_SetItem(m, cP, UP, UQ)
	a = m.M
	if UR < us {
		Pv = us
		goto cp
	}
	k7 = 0
	hF = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[86])))
	UT = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[79])))
	UU = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[1])))
	UV = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[87])))
	eq = Fn6999(m, hF+738480, k7, US, k7, UT, UU, UV)
	a = m.M
	if eq == k7 {
		Pv = k7
		goto cp
	}
	UW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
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
	UX = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eq
	er = Fn7000(m, UY, b+52, -2147483647, m9)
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
	Pt = 0
	Pu = m9
iv:
	Pw = Pt
	Px = 0
	Py = Pu
iw:
	Pz = 0
	S = Pz
	T = Pz
	D = a0
	U = aD
	V = Pw
	W = aa
	X = Px
	Y = ur
	Z = Py
	goto f
cp:
	Pw = 0
	Px = cP
	Py = Pv
	goto iw
iu:
	UZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	U0 = m.G9
	U1 = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[89])))
	if UZ != U0 {
		goto ix
	}
	U2 = m.Env.PyDict_SetItem(m, aa, uw, er)
	a = m.M
	ux = U2
iy:
	uy = 0
	if uy <= ux {
		goto iz
	}
	Pt = er
	Pu = uy
	goto iv
ix:
	U3 = m.Env.PyObject_SetItem(m, aa, uw, er)
	a = m.M
	ux = U3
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
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[78])))
	es = Fn7001(m, a0, U5, aD, aa, na, na)
	a = m.M
	if es != 0 {
		goto iA
	}
	Pr = 0
	Ps = na
iB:
	qg = 0
	S = qg
	T = qg
	D = a0
	U = aD
	V = Pr
	W = aa
	X = qg
	Y = 59
	Z = Ps
	goto f
iA:
	U6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
	a = m.M
	uB = 0
	uC = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[1])))
	U8 = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[78])))
	U9 = m.Env.PyDict_SetItem(m, U7, U8, es)
	a = m.M
	if !(uB <= U9) {
		Pr = es
		Ps = uB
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
	Va = m.G72
	Vb = *(*int32)(unsafe.Add(a, uint32(Va)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Vb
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
	bo = Fn6996(m, aE)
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
	cQ = Fn6997(m, uO, bo)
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
	Pq = 0
	i = md
	j = me
	k = mf
	l = mg
	n = Pq
	o = mh
	p = Pq
	q = mi
	r = mj
	goto b
iD:
	uP = 0
	nb = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[68])))
	Vc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[79])))
	Vd = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[90])))
	bY = Fn6998(m, cQ, bo, uQ, uQ, uP, Vc, Vd)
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
	Ve = m.G1
	Vf = m.Env.PyDict_SetItemString(m, bY, Ve+76538, aE)
	a = m.M
	if !(uR <= Vf) {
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
	Vg = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[68])))
	et = Fn7001(m, cQ, Vh, bo, bY, nc, nc)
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
	Vi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	uU = 0
	uV = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[1])))
	Vk = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[68])))
	Vl = m.Env.PyDict_SetItem(m, Vj, Vk, et)
	a = m.M
	if !(uU <= Vl) {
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
	Vm = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[4])))
	u4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[91])))
	Vn = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[79])))
	Vo = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[92])))
	v = Fn6998(m, nd, Vm, u4, u4, nd, Vn, Vo)
	a = m.M
	if v == 0 {
		e = 75
		f = 1
		goto a
	}
	Vp = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[24])))
	cR = Fn7002(m, Vq)
	a = m.M
	if cR == 0 {
		Po = nd
		goto cD
	}
	Vr = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[93])))
	Vs = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	u6 = *(*int32)(unsafe.Add(a, uint32(Vs)+72))
	if u6 == 0 {
		goto iG
	}
	Vt = m.T0[u6].(func(*base.Module, int32, int32) int32)(m, cR, u5)
	a = m.M
	gD = Vt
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
	Pp = 0
	ag = Pp
	ah = km
	ai = kn
	aj = ko
	ak = kp
	al = kq
	am = kr
	an = Pp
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
	bT = Po
	bU = v
	bV = 104
	goto q
iG:
	Vu = m.Env.PyObject_GetAttr(m, cR, u5)
	a = m.M
	gD = Vu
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
	Vv = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Vw
	cS = Fn7000(m, gD, b+52, -2147483647, nf)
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
		Po = nf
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
	Vx = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[95])))
	eu = m.Env.PyObject_VectorcallMethod(m, Vy, b+48, int32(-2147483647), ng)
	a = m.M
	Fn6965(m, cS)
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
	Vz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	VA = m.G9
	VB = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[96])))
	if Vz != VA {
		goto iK
	}
	VC = m.Env.PyDict_SetItem(m, v, ve, eu)
	a = m.M
	vf = VC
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
	VD = m.Env.PyObject_SetItem(m, v, ve, eu)
	a = m.M
	vf = VD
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
	VE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[97])))
	VF = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[79])))
	VG = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	VH = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[98])))
	ev = Fn6999(m, hH+738496, 2, VE, vj, VF, VG, VH)
	a = m.M
	if ev == 0 {
		bT = vj
		bU = v
		bV = 116
		goto q
	}
	VI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	ew = Fn7003(m, ev)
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
	VJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	VK = m.G9
	VL = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(VL)+uint32(_consts[99])))
	if VJ != VK {
		goto iN
	}
	VM = m.Env.PyDict_SetItem(m, v, vm, ew)
	a = m.M
	vn = VM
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
	VN = m.Env.PyObject_SetItem(m, v, vm, ew)
	a = m.M
	vn = VN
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
	VO = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[100])))
	vr = 0
	VP = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[79])))
	VQ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[1])))
	VR = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[101])))
	ex = Fn6999(m, hI+738512, 1, VO, vr, VP, VQ, VR)
	a = m.M
	if ex == vr {
		goto cK
	}
	VS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ex)
	a = m.M
	VT = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(VT)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(ex)+64)) = nh
	vs = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < vs {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(nh))) = vs + 1
iQ:
	vt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vt
	VU = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	ey = Fn7000(m, VV, b+52, -2147483647, vt)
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
	VW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	VX = m.G9
	VY = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(VY)+uint32(_consts[104])))
	if VW != VX {
		goto iR
	}
	VZ = m.Env.PyDict_SetItem(m, v, vw, ey)
	a = m.M
	vx = VZ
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
	V0 = m.Env.PyObject_SetItem(m, v, vw, ey)
	a = m.M
	vx = V0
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
	V1 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[105])))
	V2 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[82])))
	V3 = m.Env.PyDict_SetItem(m, cT, V1, V2)
	a = m.M
	if V3 < vB {
		Pn = vB
		goto cN
	}
	ni = 0
	hJ = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[106])))
	V5 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[79])))
	V6 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[1])))
	V7 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[107])))
	ez = Fn6999(m, hJ+738528, 1, V4, ni, V5, V6, V7)
	a = m.M
	if ez == ni {
		Pn = ni
		goto cN
	}
	V8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ez)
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
	V9 = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	eA = Fn7000(m, Wa, b+52, -2147483647, nj)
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
	U = Pn
	V = kl
	W = v
	X = kl
	Y = 135
	Z = kl
	goto f
iU:
	Wb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Wc = m.G9
	Wd = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[108])))
	if Wb != Wc {
		goto iV
	}
	We = m.Env.PyDict_SetItem(m, v, vF, eA)
	a = m.M
	vG = We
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
	Wf = m.Env.PyObject_SetItem(m, v, vF, eA)
	a = m.M
	vG = Wf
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
	Wg = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[4])))
	Wh = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[91])))
	nk = 0
	Wi = m.G8
	eB = Fn7001(m, Wi, Wh, Wg, v, nk, nk)
	a = m.M
	if eB == 0 {
		bT = nk
		bU = v
		bV = 75
		goto q
	}
	Wj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eB)
	a = m.M
	vL = 0
	vM = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[1])))
	Wl = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[91])))
	Wm = m.Env.PyDict_SetItem(m, Wk, Wl, eB)
	a = m.M
	if !(vL <= Wm) {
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
	Wn = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[25])))
	cU = Fn7002(m, Wo)
	a = m.M
	if cU == 0 {
		e = 140
		f = 1
		goto a
	}
	Wp = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[109])))
	Wq = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	vS = *(*int32)(unsafe.Add(a, uint32(Wq)+72))
	if vS == 0 {
		goto iY
	}
	Wr = m.T0[vS].(func(*base.Module, int32, int32) int32)(m, cU, vR)
	a = m.M
	eC = Wr
iZ:
	if eC != 0 {
		goto i0
	}
	bT = 0
	bU = cU
	bV = 140
	goto q
iY:
	Ws = m.Env.PyObject_GetAttr(m, cU, vR)
	a = m.M
	eC = Ws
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
	O4 = 0
	O5 = cF
	O6 = O4
	O7 = O4
	O8 = cG
	O9 = cH
	Pa = cI
i3:
	l4 = O5
	l5 = O6
	l6 = O7
	l7 = O8
	l8 = 0
	l9 = O9
	ma = Pa
af:
	Pl = 0
	i = l4
	j = l5
	k = l6
	l = l7
	n = Pl
	o = Pl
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
	Pm = 0
	bc = Pm
	bd = ac
	be = ad
	bf = ae
	bg = af
	bh = Pm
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
	U = Pj
	V = l2
	W = Pk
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
	U = Pi
	V = ke
	W = ke
	X = d
	Y = 231
	Z = ke
	goto f
ah:
	Ph = 0
	ac = Ph
	ad = Ph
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
	Pg = 0
	md = Pg
	me = E
	mf = Pg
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
	ml = Pd
	mm = B
	mn = Pe
	mo = s
	mp = 0
	mq = Pf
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
	Z = Pc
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
	Z = Pb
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
	a6 = Fn6996(m, aF)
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
	bC = Fn6997(m, v0, a6)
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
	Wt = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[79])))
	bi = Fn6998(m, bC, a6, v2, v2, nl, Wt, nl)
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
	Wu = m.G1
	Wv = m.Env.PyDict_SetItemString(m, bi, Wu+76538, aF)
	a = m.M
	if Wv < 0 {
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
	Ww = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[111])))
	Wx = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[82])))
	Wy = m.Env.PyDict_SetItem(m, a7, Ww, Wx)
	a = m.M
	if Wy < 0 {
		ha = a7
		goto E
	}
	v6 = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[112])))
	WA = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[82])))
	WB = m.Env.PyDict_SetItem(m, a7, Wz, WA)
	a = m.M
	if WB < 0 {
		ha = a7
		goto E
	}
	v7 = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[113])))
	WD = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[82])))
	WE = m.Env.PyDict_SetItem(m, a7, WC, WD)
	a = m.M
	if WE < 0 {
		ha = a7
		goto E
	}
	WF = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	WG = m.G9
	WH = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[114])))
	if WF != WG {
		goto i8
	}
	WI = m.Env.PyDict_SetItem(m, bi, v8, a7)
	a = m.M
	v9 = WI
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
	WK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[110])))
	eD = Fn7001(m, bC, WL, a6, bi, lb, lb)
	a = m.M
	if eD == lb {
		ha = lb
		goto E
	}
	WM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eD)
	a = m.M
	wc = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[1])))
	WO = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[110])))
	WP = m.Env.PyDict_SetItem(m, WN, WO, eD)
	a = m.M
	if 0 <= WP {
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
	WJ = m.Env.PyObject_SetItem(m, bi, v8, a7)
	a = m.M
	v9 = WJ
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
	WQ = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[4])))
	wl = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[115])))
	WR = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[79])))
	WS = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[116])))
	d = Fn6998(m, nm, WQ, wl, wl, nm, WR, WS)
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
	WT = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[89])))
	WU = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[82])))
	WV = m.Env.PyDict_SetItem(m, bj, WT, WU)
	a = m.M
	if WV < wm {
		mb = wm
		goto N
	}
	wo = 0
	wp = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[117])))
	WX = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[82])))
	WY = m.Env.PyDict_SetItem(m, bj, WW, WX)
	a = m.M
	if WY < wo {
		mb = wo
		goto N
	}
	wq = 0
	wr = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[118])))
	W0 = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[82])))
	W1 = m.Env.PyDict_SetItem(m, bj, WZ, W0)
	a = m.M
	if W1 < wq {
		mb = wq
		goto N
	}
	ws = 0
	wt = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[119])))
	W3 = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[120])))
	W4 = m.Env.PyDict_SetItem(m, bj, W2, W3)
	a = m.M
	if W4 < ws {
		mb = ws
		goto N
	}
	W5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W6 = m.G9
	W7 = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[114])))
	if W5 != W6 {
		goto jb
	}
	W8 = m.Env.PyDict_SetItem(m, d, wu, bj)
	a = m.M
	wv = W8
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
	W9 = m.Env.PyObject_SetItem(m, d, wu, bj)
	a = m.M
	wv = W9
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
	Xa = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[22])))
	cV = Fn7002(m, Xb)
	a = m.M
	if cV == 0 {
		bR = 0
		bS = 187
		goto r
	}
	Xc = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[121])))
	Xd = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	wA = *(*int32)(unsafe.Add(a, uint32(Xd)+72))
	if wA == 0 {
		goto je
	}
	Xe = m.T0[wA].(func(*base.Module, int32, int32) int32)(m, cV, wz)
	a = m.M
	gF = Xe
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
	Xf = m.Env.PyObject_GetAttr(m, cV, wz)
	a = m.M
	gF = Xf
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
	Xg = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Xh
	eE = Fn7000(m, gF, b+52, -2147483647, nn)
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
	Xi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Xj = m.G9
	Xk = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[123])))
	if Xi != Xj {
		goto jh
	}
	Xl = m.Env.PyDict_SetItem(m, d, wF, eE)
	a = m.M
	wG = Xl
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
	Xm = m.Env.PyObject_SetItem(m, d, wF, eE)
	a = m.M
	wG = Xm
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
	Xn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Xo = m.G9
	Xp = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[119])))
	if Xn != Xo {
		goto jk
	}
	Xq = m.G5
	Xr = m.Env.PyDict_SetItem(m, d, wK, Xq)
	a = m.M
	wL = Xr
jl:
	no = 0
	if no <= wL {
		goto jm
	}
	bR = no
	bS = 212
	goto r
jk:
	Xs = m.G5
	Xt = m.Env.PyObject_SetItem(m, d, wK, Xs)
	a = m.M
	wL = Xt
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
	Xu = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[89])))
	Xv = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[82])))
	Xw = m.Env.PyDict_SetItem(m, bk, Xu, Xv)
	a = m.M
	if Xw < wM {
		l3 = wM
		goto O
	}
	wO = 0
	wP = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[117])))
	Xy = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[82])))
	Xz = m.Env.PyDict_SetItem(m, bk, Xx, Xy)
	a = m.M
	if Xz < wO {
		l3 = wO
		goto O
	}
	wQ = 0
	wR = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[118])))
	XB = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[82])))
	XC = m.Env.PyDict_SetItem(m, bk, XA, XB)
	a = m.M
	if XC < wQ {
		l3 = wQ
		goto O
	}
	wS = 0
	wT = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[81])))
	XE = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[124])))
	XF = m.Env.PyDict_SetItem(m, bk, XD, XE)
	a = m.M
	if XF < wS {
		l3 = wS
		goto O
	}
	np = 0
	hM = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[125])))
	XH = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[79])))
	XI = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[1])))
	XJ = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[126])))
	bZ = Fn6999(m, hM+738544, np, XG, np, XH, XI, XJ)
	a = m.M
	if bZ == 0 {
		p8 = bk
		p9 = np
		qa = 214
		goto ag
	}
	XK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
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
	XL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	XM = m.G9
	XN = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[127])))
	if XL != XM {
		goto jn
	}
	XO = m.Env.PyDict_SetItem(m, d, wU, bZ)
	a = m.M
	wV = XO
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
	XP = m.Env.PyObject_SetItem(m, d, wU, bZ)
	a = m.M
	wV = XP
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
	XQ = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[81])))
	XR = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[36])))
	XS = m.Env.PyDict_SetItem(m, cW, XQ, XR)
	a = m.M
	if !(w0 <= XS) {
		Pj = w0
		Pk = 0
		goto cT
	}
	nq = 0
	hO = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[128])))
	XU = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[79])))
	XV = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	XW = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[129])))
	b0 = Fn6999(m, hO+738560, nq, XT, nq, XU, XV, XW)
	a = m.M
	if b0 == 0 {
		Pj = 0
		Pk = nq
		goto cT
	}
	XX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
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
	XY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	XZ = m.G9
	X0 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[130])))
	if XY != XZ {
		goto jq
	}
	X1 = m.Env.PyDict_SetItem(m, d, w2, b0)
	a = m.M
	w3 = X1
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
	X2 = m.Env.PyObject_SetItem(m, d, w2, b0)
	a = m.M
	w3 = X2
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
	X3 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[81])))
	X4 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[82])))
	X5 = m.Env.PyDict_SetItem(m, cX, X3, X4)
	a = m.M
	if X5 < 0 {
		goto cU
	}
	hQ = m.G1
	nr = 0
	X6 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[131])))
	X7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[79])))
	X8 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[1])))
	X9 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[132])))
	eF = Fn6999(m, hQ+738576, nr, X6, nr, X7, X8, X9)
	a = m.M
	if eF == nr {
		goto cU
	}
	Ya = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eF)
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
	Yb = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eF
	eG = Fn7000(m, Yc, b+52, -2147483647, ns)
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
	Yd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ye = m.G9
	Yf = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[111])))
	if Yd != Ye {
		goto jt
	}
	Yg = m.Env.PyDict_SetItem(m, d, xa, eG)
	a = m.M
	xb = Yg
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
	Yh = m.Env.PyObject_SetItem(m, d, xa, eG)
	a = m.M
	xb = Yh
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
	Yi = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[81])))
	Yj = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[82])))
	Yk = m.Env.PyDict_SetItem(m, cY, Yi, Yj)
	a = m.M
	if Yk < xf {
		Pi = xf
		goto cV
	}
	le = 0
	hS = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[133])))
	Ym = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[79])))
	Yn = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	Yo = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[134])))
	eH = Fn6999(m, hS+738592, le, Yl, le, Ym, Yn, Yo)
	a = m.M
	if eH == le {
		Pi = le
		goto cV
	}
	Yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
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
	Yq = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eH
	eI = Fn7000(m, Yr, b+52, -2147483647, nt)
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
	Ys = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Yt = m.G9
	Yu = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[112])))
	if Ys != Yt {
		goto jw
	}
	Yv = m.Env.PyDict_SetItem(m, d, xj, eI)
	a = m.M
	xk = Yv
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
	Yw = m.Env.PyObject_SetItem(m, d, xj, eI)
	a = m.M
	xk = Yw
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
	Yx = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[81])))
	Yy = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[135])))
	Yz = m.Env.PyDict_SetItem(m, cZ, Yx, Yy)
	a = m.M
	if Yz < 0 {
		goto cW
	}
	hU = m.G1
	nu = 0
	YA = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[136])))
	YB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[79])))
	YC = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[1])))
	YD = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[137])))
	eJ = Fn6999(m, hU+738608, nu, YA, nu, YB, YC, YD)
	a = m.M
	if eJ == nu {
		goto cW
	}
	YE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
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
	YF = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	eK = Fn7000(m, YG, b+52, -2147483647, nv)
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
	YH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	YI = m.G9
	YJ = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[113])))
	if YH != YI {
		goto jz
	}
	YK = m.Env.PyDict_SetItem(m, d, xr, eK)
	a = m.M
	xs = YK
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
	YL = m.Env.PyObject_SetItem(m, d, xr, eK)
	a = m.M
	xs = YL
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
	YM = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[16])))
	c0 = Fn7002(m, YN)
	a = m.M
	if c0 == 0 {
		goto cX
	}
	YO = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[138])))
	YP = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	xx = *(*int32)(unsafe.Add(a, uint32(YP)+72))
	if xx == 0 {
		goto jC
	}
	YQ = m.T0[xx].(func(*base.Module, int32, int32) int32)(m, c0, xw)
	a = m.M
	c1 = YQ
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
	YR = m.Env.PyObject_GetAttr(m, c0, xw)
	a = m.M
	c1 = YR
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
	YS = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[81])))
	YT = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[110])))
	YU = m.Env.PyDict_SetItem(m, c2, YS, YT)
	a = m.M
	if YU < 0 {
		goto cY
	}
	hW = m.G1
	nw = 0
	YV = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[139])))
	YW = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[79])))
	YX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[1])))
	YY = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[140])))
	eL = Fn6999(m, hW+738624, nw, YV, nw, YW, YX, YY)
	a = m.M
	if eL == nw {
		goto cY
	}
	YZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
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
	eM = Fn7000(m, c1, b+52, -2147483647, xC)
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
	Y0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y1 = m.G9
	Y2 = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[141])))
	if Y0 != Y1 {
		goto jF
	}
	Y3 = m.Env.PyDict_SetItem(m, d, xH, eM)
	a = m.M
	xI = Y3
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
	Y4 = m.Env.PyObject_SetItem(m, d, xH, eM)
	a = m.M
	xI = Y4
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
	Y5 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[142])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[79])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[1])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[143])))
	c3 = Fn6999(m, hY+738640, nx, Y5, nx, Y6, Y7, Y8)
	a = m.M
	if c3 == 0 {
		ac = 0
		ad = nx
		ae = d
		af = 251
		goto g
	}
	Y9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	Za = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Zb = m.G9
	Zc = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[144])))
	if Za != Zb {
		goto jI
	}
	Zd = m.Env.PyDict_SetItem(m, d, xM, c3)
	a = m.M
	xN = Zd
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
	Ze = m.Env.PyObject_SetItem(m, d, xM, c3)
	a = m.M
	xN = Ze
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
	Zf = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[145])))
	Zg = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[79])))
	Zh = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[1])))
	Zi = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[146])))
	c4 = Fn6999(m, hZ+738656, ny, Zf, ny, Zg, Zh, Zi)
	a = m.M
	if c4 == 0 {
		ac = 0
		ad = ny
		ae = d
		af = 255
		goto g
	}
	Zj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	Zk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Zl = m.G9
	Zm = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[147])))
	if Zk != Zl {
		goto jL
	}
	Zn = m.Env.PyDict_SetItem(m, d, xR, c4)
	a = m.M
	xS = Zn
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
	Zo = m.Env.PyObject_SetItem(m, d, xR, c4)
	a = m.M
	xS = Zo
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
	Zp = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[148])))
	xW = 0
	Zq = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[79])))
	Zr = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	Zs = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[149])))
	gG = Fn6999(m, h0+738672, 1, Zp, xW, Zq, Zr, Zs)
	a = m.M
	if gG == xW {
		goto cZ
	}
	Zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gG
	xX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xX
	Zu = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[103])))
	eN = Fn7000(m, Zv, b+52, -2147483647, xX)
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
	Zw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Zx = m.G9
	Zy = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[150])))
	if Zw != Zx {
		goto jO
	}
	Zz = m.Env.PyDict_SetItem(m, d, x0, eN)
	a = m.M
	x1 = Zz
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
	ZA = m.Env.PyObject_SetItem(m, d, x0, eN)
	a = m.M
	x1 = ZA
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
	ZB = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[151])))
	ZC = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[79])))
	ZD = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[1])))
	ZE = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[152])))
	c5 = Fn6999(m, h1+738688, nz, ZB, nz, ZC, ZD, ZE)
	a = m.M
	if c5 == 0 {
		ac = 0
		ad = nz
		ae = d
		af = 295
		goto g
	}
	ZF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	ZG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZH = m.G9
	ZI = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[153])))
	if ZG != ZH {
		goto jR
	}
	ZJ = m.Env.PyDict_SetItem(m, d, x5, c5)
	a = m.M
	x6 = ZJ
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
	ZK = m.Env.PyObject_SetItem(m, d, x5, c5)
	a = m.M
	x6 = ZK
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
	ZL = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[154])))
	ZM = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[79])))
	ZN = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[1])))
	ZO = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[155])))
	c6 = Fn6999(m, h2+738704, nA, ZL, nA, ZM, ZN, ZO)
	a = m.M
	if c6 == 0 {
		ac = 0
		ad = nA
		ae = d
		af = 298
		goto g
	}
	ZP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	ZQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZR = m.G9
	ZS = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[156])))
	if ZQ != ZR {
		goto jU
	}
	ZT = m.Env.PyDict_SetItem(m, d, ya, c6)
	a = m.M
	yb = ZT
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
	ZU = m.Env.PyObject_SetItem(m, d, ya, c6)
	a = m.M
	yb = ZU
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
	ZV = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[157])))
	ZW = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[79])))
	ZX = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[1])))
	ZY = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[158])))
	c7 = Fn6999(m, h3+738720, nB, ZV, nB, ZW, ZX, ZY)
	a = m.M
	if c7 == 0 {
		ac = 0
		ad = nB
		ae = d
		af = 301
		goto g
	}
	ZZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	Z0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z1 = m.G9
	Z2 = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(Z2)+uint32(_consts[159])))
	if Z0 != Z1 {
		goto jX
	}
	Z3 = m.Env.PyDict_SetItem(m, d, yf, c7)
	a = m.M
	yg = Z3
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
	Z4 = m.Env.PyObject_SetItem(m, d, yf, c7)
	a = m.M
	yg = Z4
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
	Z5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[160])))
	Z6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[79])))
	Z7 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[1])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[161])))
	c8 = Fn6999(m, h4+738736, nC, Z5, nC, Z6, Z7, Z8)
	a = m.M
	if c8 == 0 {
		ac = 0
		ad = nC
		ae = d
		af = 304
		goto g
	}
	Z9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	aaa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aab = m.G9
	aac = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[162])))
	if aaa != aab {
		goto j0
	}
	aad = m.Env.PyDict_SetItem(m, d, yk, c8)
	a = m.M
	yl = aad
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
	aae = m.Env.PyObject_SetItem(m, d, yk, c8)
	a = m.M
	yl = aae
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
	aaf = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[163])))
	aag = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[79])))
	aah = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[1])))
	aai = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[164])))
	c9 = Fn6999(m, h5+738752, nD, aaf, nD, aag, aah, aai)
	a = m.M
	if c9 == 0 {
		ac = 0
		ad = nD
		ae = d
		af = 307
		goto g
	}
	aaj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	aak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aal = m.G9
	aam = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[165])))
	if aak != aal {
		goto j3
	}
	aan = m.Env.PyDict_SetItem(m, d, yp, c9)
	a = m.M
	yq = aan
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
	aao = m.Env.PyObject_SetItem(m, d, yp, c9)
	a = m.M
	yq = aao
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
	aap = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[81])))
	aaq = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[166])))
	aar = m.Env.PyDict_SetItem(m, b1, aap, aaq)
	a = m.M
	if !(yu <= aar) {
		kg = b1
		kh = yu
		ki = d
		kj = 313
		goto H
	}
	nE = 0
	h6 = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[167])))
	aat = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[79])))
	aau = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[1])))
	aav = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[168])))
	b2 = Fn6999(m, h6+738768, nE, aas, nE, aat, aau, aav)
	a = m.M
	if b2 == 0 {
		p8 = b1
		p9 = nE
		qa = 313
		goto ag
	}
	aaw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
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
	aax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aay = m.G9
	aaz = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[169])))
	if aax != aay {
		goto j6
	}
	aaA = m.Env.PyDict_SetItem(m, d, yw, b2)
	a = m.M
	yx = aaA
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
	aaB = m.Env.PyObject_SetItem(m, d, yw, b2)
	a = m.M
	yx = aaB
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
	aaC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[4])))
	aaD = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[115])))
	aaE = m.G8
	yC = 0
	eO = Fn7001(m, aaE, aaD, aaC, d, yC, yC)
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
	aaJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aaJ
	aG = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aG != 0 {
		goto kc
	}
	e = 317
	f = 1
	goto a
j9:
	aaF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eO)
	a = m.M
	nF = 0
	yE = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[1])))
	aaH = *(*int32)(unsafe.Add(a, uint32(yE)+uint32(_consts[115])))
	aaI = m.Env.PyDict_SetItem(m, aaG, aaH, eO)
	a = m.M
	if nF <= aaI {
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
	B = Fn6996(m, aG)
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
	E = Fn6997(m, yP, B)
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
	aaK = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[79])))
	aaL = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[171])))
	s = Fn6998(m, E, B, yQ, yQ, 0, aaK, aaL)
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
	aaM = m.G1
	aaN = m.Env.PyDict_SetItemString(m, s, aaM+76538, aG)
	a = m.M
	if 0 <= aaN {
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
	abv = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[81])))
	abw = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[172])))
	abx = m.Env.PyDict_SetItem(m, dc, abv, abw)
	a = m.M
	if abx < 0 {
		goto c3
	}
	id = m.G1
	nN = 0
	aby = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[173])))
	abz = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[79])))
	abA = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[1])))
	abB = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[174])))
	eP = Fn6999(m, id+738832, nN, aby, nN, abz, abA, abB)
	a = m.M
	if eP == nN {
		goto c3
	}
	abC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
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
	abD = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eP
	eQ = Fn7000(m, abE, b+52, -2147483647, zk)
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
	abF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	abG = m.G9
	abH = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[175])))
	if abF != abG {
		goto kg
	}
	abI = m.Env.PyDict_SetItem(m, s, zn, eQ)
	a = m.M
	zo = abI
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
	aaO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aaP = m.G9
	yT = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[4])))
	yV = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[176])))
	if aaO != aaP {
		goto kj
	}
	aaQ = m.Env.PyDict_SetItem(m, s, yV, yU)
	a = m.M
	yW = aaQ
kk:
	nI = 0
	if nI <= yW {
		goto kl
	}
	bP = 322
	bQ = nI
	goto s
kj:
	aaR = m.Env.PyObject_SetItem(m, s, yV, yU)
	a = m.M
	yW = aaR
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
	aaS = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[89])))
	aaT = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[82])))
	aaU = m.Env.PyDict_SetItem(m, b3, aaS, aaT)
	a = m.M
	if aaU < 0 {
		goto ai
	}
	yY = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[81])))
	aaW = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[115])))
	aaX = m.Env.PyDict_SetItem(m, b3, aaV, aaW)
	a = m.M
	if aaX < 0 {
		goto ai
	}
	h8 = m.G1
	nJ = 0
	aaY = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[177])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[79])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[178])))
	b4 = Fn6999(m, h8+738784, nJ, aaY, nJ, aaZ, aa0, aa1)
	a = m.M
	if b4 == nJ {
		goto ai
	}
	aa2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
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
	aa3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aa4 = m.G9
	aa5 = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[179])))
	if aa3 != aa4 {
		goto km
	}
	aa6 = m.Env.PyDict_SetItem(m, s, yZ, b4)
	a = m.M
	y0 = aa6
kn:
	y1 = 0
	if y1 <= y0 {
		goto ko
	}
	Pd = b4
	Pe = y1
	Pf = 324
	goto c0
km:
	aa7 = m.Env.PyObject_SetItem(m, s, yZ, b4)
	a = m.M
	y0 = aa7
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
	aa8 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[180])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[79])))
	aba = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[1])))
	abb = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[181])))
	da = Fn6999(m, ia+738800, nK, aa8, nK, aa9, aba, abb)
	a = m.M
	if da == 0 {
		bP = 333
		bQ = nK
		goto s
	}
	abc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	abd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	abe = m.G9
	abf = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[165])))
	if abd != abe {
		goto kp
	}
	abg = m.Env.PyDict_SetItem(m, s, y4, da)
	a = m.M
	y5 = abg
kq:
	y6 = 0
	if y6 <= y5 {
		goto kr
	}
	Pd = da
	Pe = y6
	Pf = 333
	goto c0
kp:
	abh = m.Env.PyObject_SetItem(m, s, y4, da)
	a = m.M
	y5 = abh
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
	abi = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[81])))
	abj = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[170])))
	abk = m.Env.PyDict_SetItem(m, db, abi, abj)
	a = m.M
	if abk < y9 {
		Pc = y9
		goto c1
	}
	lg = 0
	ib = m.G1
	abl = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[182])))
	abm = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[79])))
	abn = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[1])))
	abo = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[183])))
	b5 = Fn6999(m, ib+738816, lg, abl, lg, abm, abn, abo)
	a = m.M
	if b5 == lg {
		Pc = lg
		goto c1
	}
	abp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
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
	abq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	abr = m.G9
	abs = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[184])))
	if abq != abr {
		goto ks
	}
	abt = m.Env.PyDict_SetItem(m, s, zb, b5)
	a = m.M
	zc = abt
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
	abu = m.Env.PyObject_SetItem(m, s, zb, b5)
	a = m.M
	zc = abu
	goto kt
kg:
	abJ = m.Env.PyObject_SetItem(m, s, zn, eQ)
	a = m.M
	zo = abJ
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
	abK = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[81])))
	abL = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[172])))
	abM = m.Env.PyDict_SetItem(m, dd, abK, abL)
	a = m.M
	if abM < zr {
		Pb = zr
		goto c4
	}
	li = 0
	ig = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[185])))
	abO = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[79])))
	abP = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[1])))
	abQ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[186])))
	eR = Fn6999(m, ig+738848, li, abN, li, abO, abP, abQ)
	a = m.M
	if eR == li {
		Pb = li
		goto c4
	}
	abR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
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
	abS = m.G1
	abT = *(*int32)(unsafe.Add(a, uint32(abS)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	eS = Fn7000(m, abT, b+52, -2147483647, zt)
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
	abU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	abV = m.G9
	abW = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(abW)+uint32(_consts[187])))
	if abU != abV {
		goto ku
	}
	abX = m.Env.PyDict_SetItem(m, s, zw, eS)
	a = m.M
	zx = abX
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
	abY = m.Env.PyObject_SetItem(m, s, zw, eS)
	a = m.M
	zx = abY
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
	abZ = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[188])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[79])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[189])))
	eT = Fn6999(m, ii+738864, 2, abZ, 0, ab0, ab1, ab2)
	a = m.M
	if eT == 0 {
		bP = 361
		bQ = 0
		goto s
	}
	ab3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	eU = Fn7003(m, eT)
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
	ab4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ab5 = m.G9
	ab6 = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[190])))
	if ab4 != ab5 {
		goto kx
	}
	ab7 = m.Env.PyDict_SetItem(m, s, zC, eU)
	a = m.M
	zD = ab7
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
	ab8 = m.Env.PyObject_SetItem(m, s, zC, eU)
	a = m.M
	zD = ab8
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
	ab9 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[191])))
	zG = 0
	aca = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[79])))
	acb = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	acc = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[192])))
	gH = Fn6999(m, ij+738880, 1, ab9, zG, aca, acb, acc)
	a = m.M
	if gH == zG {
		goto c5
	}
	acd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gH
	zH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zH
	ace = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[103])))
	eV = Fn7000(m, acf, b+52, -2147483647, zH)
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
	acg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ach = m.G9
	aci = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[193])))
	if acg != ach {
		goto kA
	}
	acj = m.Env.PyDict_SetItem(m, s, zK, eV)
	a = m.M
	zL = acj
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
	ack = m.Env.PyObject_SetItem(m, s, zK, eV)
	a = m.M
	zL = ack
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
	acl = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(acl)+uint32(_consts[170])))
	zO = 0
	eW = Fn7001(m, E, acm, B, s, zO, zO)
	a = m.M
	if eW == 0 {
		bP = 317
		bQ = 0
		goto s
	}
	acn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eW)
	a = m.M
	zP = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[1])))
	acp = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[170])))
	acq = m.Env.PyDict_SetItem(m, aco, acp, eW)
	a = m.M
	if !(0 <= acq) {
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
	acr = m.G1
	acs = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[20])))
	de = Fn7002(m, acs)
	a = m.M
	if de == 0 {
		e = 373
		f = 1
		goto a
	}
	act = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[194])))
	acu = *(*int32)(unsafe.Add(a, uint32(de)+4))
	zZ = *(*int32)(unsafe.Add(a, uint32(acu)+72))
	if zZ == 0 {
		goto kD
	}
	acv = m.T0[zZ].(func(*base.Module, int32, int32) int32)(m, de, zY)
	a = m.M
	eX = acv
kE:
	if eX != 0 {
		goto i4
	}
	z0 = de
	z1 = 373
	z2 = 0
	goto i2
kD:
	acw = m.Env.PyObject_GetAttr(m, de, zY)
	a = m.M
	eX = acw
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
	ao = Fn6996(m, aH)
	a = m.M
	if ao == 0 {
		nP = 0
		O5 = nP
		O6 = aH
		O7 = nP
		O8 = aH
		O9 = lo
		Pa = nP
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
	aS = Fn6997(m, 0, ao)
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
	acx = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[79])))
	acy = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[195])))
	x = Fn6998(m, aS, ao, Aa, Aa, 0, acx, acy)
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
	acz = m.G1
	acA = m.Env.PyDict_SetItemString(m, x, acz+76538, aH)
	a = m.M
	if 0 <= acA {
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
	acB = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[196])))
	acC = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[197])))
	acD = m.Env.PyDict_SetItem(m, bp, acB, acC)
	a = m.M
	if acD < 0 {
		goto au
	}
	Ae = m.G1
	acE = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[198])))
	acF = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[166])))
	acG = m.Env.PyDict_SetItem(m, bp, acE, acF)
	a = m.M
	if acG < 0 {
		goto au
	}
	Af = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[119])))
	acI = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[65])))
	acJ = m.Env.PyDict_SetItem(m, bp, acH, acI)
	a = m.M
	if acJ < 0 {
		goto au
	}
	acK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	acL = m.G9
	acM = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[114])))
	if acK != acL {
		goto kG
	}
	acN = m.Env.PyDict_SetItem(m, x, Ag, bp)
	a = m.M
	Ah = acN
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
	acO = m.Env.PyObject_SetItem(m, x, Ag, bp)
	a = m.M
	Ah = acO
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
	acP = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[199])))
	acQ = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[82])))
	acR = m.Env.PyDict_SetItem(m, bD, acP, acQ)
	a = m.M
	if acR < 0 {
		goto d4
	}
	Al = m.G1
	acS = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[81])))
	acT = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[82])))
	acU = m.Env.PyDict_SetItem(m, bD, acS, acT)
	a = m.M
	if acU < 0 {
		goto d4
	}
	ik = m.G1
	Am = 0
	acV = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[200])))
	acW = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[79])))
	acX = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	acY = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[201])))
	bE = Fn6999(m, ik+738896, Am, acV, Am, acW, acX, acY)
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
	acZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	ac0 = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[202])))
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
	ac1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ac2 = m.G9
	ac3 = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[203])))
	if ac1 != ac2 {
		goto kL
	}
	ac4 = m.Env.PyDict_SetItem(m, x, Ao, bE)
	a = m.M
	Ap = ac4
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
	ac5 = m.Env.PyObject_SetItem(m, x, Ao, bE)
	a = m.M
	Ap = ac5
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
	ac6 = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[81])))
	ac7 = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[204])))
	ac8 = m.Env.PyDict_SetItem(m, b6, ac6, ac7)
	a = m.M
	if At <= ac8 {
		goto kO
	}
	Ou = b6
	Ov = aS
	Ow = At
	Ox = x
	Oy = ao
	Oz = 383
kP:
	OA = 0
	bn = Ou
	bs = Ov
	bt = OA
	bu = Ow
	bv = Ox
	bw = Oy
	bx = OA
	by = Oz
	goto t
d6:
	p2 = 0
	ag = p2
	ah = O1
	ai = p2
	aj = O2
	ak = aP
	al = O3
	am = 392
	an = p2
	goto i
d7:
	O0 = 0
	O1 = O0
	O2 = OZ
	O3 = O0
	goto d6
aw:
	OY = 0
	O1 = ca
	O2 = OY
	O3 = OY
	goto d6
d8:
	bT = df
	bU = aP
	bV = nY
	goto q
d9:
	p1 = 0
	ag = p1
	ah = OV
	ai = p1
	aj = OW
	ak = aP
	al = OX
	am = 391
	an = p1
	goto i
ea:
	OU = 0
	ag = OU
	ah = OQ
	ai = OR
	aj = OS
	ak = h
	al = OT
	am = 399
	an = OU
	goto i
ax:
	OQ = pY
	OR = 0
	OS = pZ
	OT = p0
	goto ea
eb:
	pX = 0
	ag = pX
	ah = c
	ai = pX
	aj = g
	ak = h
	al = OP
	am = 410
	an = pX
	goto i
ec:
	mk = c
	ml = di
	mm = OO
	mn = g
	mo = h
	mp = dj
	mq = Bo
	goto aa
ed:
	ON = 0
	ag = ON
	ah = c
	ai = OL
	aj = g
	ak = h
	al = OM
	am = 433
	an = ON
	goto i
ee:
	i = OG
	j = c
	k = OH
	l = OI
	n = g
	o = h
	p = 0
	q = OJ
	r = OK
	goto b
ef:
	OG = OC
	OH = 0
	OI = OD
	OJ = OE
	OK = OF
	goto ee
u:
	OC = 0
	OD = cC
	OE = cD
	OF = cE
	goto ef
ay:
	cC = pV
	cD = pW
	cE = 0
	goto u
az:
	OB = 0
	OG = OB
	OH = cd
	OI = dl
	OJ = BH
	OK = OB
	goto ee
kO:
	nT = 0
	im = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[205])))
	ada = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[79])))
	adb = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[1])))
	adc = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[206])))
	b7 = Fn6999(m, im+738912, nT, ac9, nT, ada, adb, adc)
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
	add = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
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
	ade = *(*int32)(unsafe.Add(a, uint32(x)+4))
	adf = m.G9
	adg = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[207])))
	if ade != adf {
		goto kQ
	}
	adh = m.Env.PyDict_SetItem(m, x, Av, b7)
	a = m.M
	Aw = adh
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
	adi = m.Env.PyObject_SetItem(m, x, Av, b7)
	a = m.M
	Aw = adi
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
	adj = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[81])))
	adk = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[60])))
	adl = m.Env.PyDict_SetItem(m, b8, adj, adk)
	a = m.M
	if !(0 <= adl) {
		ea = b8
		eb = 386
		ec = 0
		goto z
	}
	io = m.G1
	AB = 0
	adm = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[208])))
	adn = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[79])))
	ado = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[1])))
	adp = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[209])))
	b9 = Fn6999(m, io+738928, AB, adm, AB, adn, ado, adp)
	a = m.M
	if b9 == 0 {
		ea = b8
		eb = 386
		ec = 0
		goto z
	}
	adq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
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
	adr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ads = m.G9
	adt = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[210])))
	if adr != ads {
		goto kT
	}
	adu = m.Env.PyDict_SetItem(m, x, AC, b9)
	a = m.M
	AD = adu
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
	adv = m.Env.PyObject_SetItem(m, x, AC, b9)
	a = m.M
	AD = adv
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
	adw = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(adw)+uint32(_consts[67])))
	eY = Fn7001(m, aS, adx, ao, x, nU, nU)
	a = m.M
	if eY == 0 {
		G = aS
		H = x
		I = ao
		J = nU
		K = 373
		goto d
	}
	ady = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	AH = 0
	AI = m.G1
	adz = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[1])))
	adA = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[67])))
	adB = m.Env.PyDict_SetItem(m, adz, adA, eY)
	a = m.M
	if !(AH <= adB) {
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
	adC = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[4])))
	AR = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[211])))
	adD = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[79])))
	aP = Fn6998(m, nV, adC, AR, AR, nV, adD, nV)
	a = m.M
	if aP == 0 {
		e = 391
		f = 1
		goto a
	}
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		OZ = 0
		goto d7
	}
	AS = m.G1
	adE = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[212])))
	adF = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[82])))
	adG = m.Env.PyDict_SetItem(m, ca, adE, adF)
	a = m.M
	if adG < 0 {
		goto aw
	}
	AT = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[81])))
	adI = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[124])))
	adJ = m.Env.PyDict_SetItem(m, ca, adH, adI)
	a = m.M
	if adJ < 0 {
		goto aw
	}
	iq = m.G1
	nX = 0
	adK = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[213])))
	adL = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[79])))
	adM = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[1])))
	adN = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[214])))
	cb = Fn6999(m, iq+738944, nX, adK, nX, adL, adM, adN)
	a = m.M
	if cb == nX {
		goto aw
	}
	adO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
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
	adP = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	adQ = m.G9
	adR = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(adR)+uint32(_consts[127])))
	if adP != adQ {
		goto kW
	}
	adS = m.Env.PyDict_SetItem(m, aP, AU, cb)
	a = m.M
	AV = adS
kX:
	if 0 <= AV {
		goto kY
	}
	OZ = cb
	goto d7
kW:
	adT = m.Env.PyObject_SetItem(m, aP, AU, cb)
	a = m.M
	AV = adT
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
	adU = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[81])))
	adV = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[82])))
	adW = m.Env.PyDict_SetItem(m, df, adU, adV)
	a = m.M
	if adW < 0 {
		goto d8
	}
	is = m.G1
	nZ = 0
	adX = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[215])))
	adY = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[79])))
	adZ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[1])))
	ad0 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[216])))
	cc = Fn6999(m, is+738960, nZ, adX, nZ, adY, adZ, ad0)
	a = m.M
	if cc == nZ {
		goto d8
	}
	ad1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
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
	ad2 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ad3 = m.G9
	ad4 = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[165])))
	if ad2 != ad3 {
		goto kZ
	}
	ad5 = m.Env.PyDict_SetItem(m, aP, AZ, cc)
	a = m.M
	A0 = ad5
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
	ad6 = m.Env.PyObject_SetItem(m, aP, AZ, cc)
	a = m.M
	A0 = ad6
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
	ad7 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[4])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[211])))
	ad9 = m.G8
	A5 = 0
	eZ = Fn7001(m, ad9, ad8, ad7, aP, A5, A5)
	a = m.M
	if eZ == 0 {
		n0 = 0
		OV = n0
		OW = n0
		OX = n0
		goto d9
	}
	aea = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	A6 = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[1])))
	aec = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[211])))
	aed = m.Env.PyDict_SetItem(m, aeb, aec, eZ)
	a = m.M
	if !(0 <= aed) {
		A7 = 0
		OV = eZ
		OW = A7
		OX = A7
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
	aee = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[13])))
	dg = Fn7002(m, aef)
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
	aen = m.G1
	aeo = *(*int32)(unsafe.Add(a, uint32(aen)+uint32(_consts[13])))
	dh = Fn7002(m, aeo)
	a = m.M
	if dh != 0 {
		goto k5
	}
	OP = 0
	goto eb
k2:
	aeg = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[217])))
	aeh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	Bd = *(*int32)(unsafe.Add(a, uint32(aeh)+72))
	if Bd == 0 {
		goto k6
	}
	aei = m.T0[Bd].(func(*base.Module, int32, int32) int32)(m, dg, Bc)
	a = m.M
	g = aei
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
	aej = m.Env.PyObject_GetAttr(m, dg, Bc)
	a = m.M
	g = aej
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
	aek = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[4])))
	Bh = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[65])))
	ael = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[79])))
	aem = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[218])))
	c = Fn6998(m, g, aek, Bh, Bh, h, ael, aem)
	a = m.M
	if c != 0 {
		goto k4
	}
	Bi = g
	goto k3
k5:
	aep = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(aep)+uint32(_consts[219])))
	aeq = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(aeq)+72))
	if Bl == 0 {
		goto k9
	}
	aer = m.T0[Bl].(func(*base.Module, int32, int32) int32)(m, dh, Bk)
	a = m.M
	di = aer
la:
	if di != 0 {
		goto lb
	}
	OP = dh
	goto eb
k9:
	aes = m.Env.PyObject_GetAttr(m, dh, Bk)
	a = m.M
	di = aes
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
	aet = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[81])))
	aeu = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[220])))
	aev = m.Env.PyDict_SetItem(m, dj, aet, aeu)
	a = m.M
	if aev < Bq {
		OO = Bq
		goto ec
	}
	lq = 0
	iu = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[221])))
	aex = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[79])))
	aey = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[1])))
	aez = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[222])))
	e0 = Fn6999(m, iu+738976, lq, aew, lq, aex, aey, aez)
	a = m.M
	if e0 == lq {
		OO = lq
		goto ec
	}
	aeA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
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
	e1 = Fn7000(m, di, b+52, -2147483647, Bs)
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
	Ou = g7
	Ov = c
	Ow = g8
	Ox = g
	Oy = h
	Oz = g9
	goto kP
eu:
	g7 = bF
	g8 = Ot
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
	aeB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aeC = m.G9
	aeD = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[203])))
	if aeB != aeC {
		goto ld
	}
	aeE = m.Env.PyDict_SetItem(m, c, Bx, e1)
	a = m.M
	By = aeE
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
	aeF = m.Env.PyObject_SetItem(m, c, Bx, e1)
	a = m.M
	By = aeF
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
	aeG = m.G1
	aeH = *(*int32)(unsafe.Add(a, uint32(aeG)+uint32(_consts[13])))
	dk = Fn7002(m, aeH)
	a = m.M
	if dk == 0 {
		BC = 0
		OL = BC
		OM = BC
		goto ed
	}
	aeI = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(aeI)+uint32(_consts[219])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	BE = *(*int32)(unsafe.Add(a, uint32(aeJ)+72))
	if BE == 0 {
		goto lg
	}
	aeK = m.T0[BE].(func(*base.Module, int32, int32) int32)(m, dk, BD)
	a = m.M
	dl = aeK
lh:
	if dl != 0 {
		goto li
	}
	OL = dk
	OM = 0
	goto ed
lg:
	aeL = m.Env.PyObject_GetAttr(m, dk, BD)
	a = m.M
	dl = aeL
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
	aeM = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[223])))
	aeN = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[224])))
	aeO = m.Env.PyDict_SetItem(m, cd, aeM, aeN)
	a = m.M
	if aeO < 0 {
		goto az
	}
	BJ = m.G1
	aeP = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[81])))
	aeQ = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[60])))
	aeR = m.Env.PyDict_SetItem(m, cd, aeP, aeQ)
	a = m.M
	if aeR < 0 {
		goto az
	}
	iw = m.G1
	n1 = 0
	aeS = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[225])))
	aeT = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[79])))
	aeU = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[1])))
	aeV = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[226])))
	e2 = Fn6999(m, iw+738992, n1, aeS, n1, aeT, aeU, aeV)
	a = m.M
	if e2 == n1 {
		goto az
	}
	aeW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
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
	e3 = Fn7000(m, dl, b+52, -2147483647, BK)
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
	aeX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aeY = m.G9
	aeZ = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[227])))
	if aeX != aeY {
		goto lj
	}
	ae0 = m.Env.PyDict_SetItem(m, c, BP, e3)
	a = m.M
	BQ = ae0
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
	ae1 = m.Env.PyObject_SetItem(m, c, BP, e3)
	a = m.M
	BQ = ae1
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
	ae2 = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[89])))
	ae3 = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[82])))
	ae4 = m.Env.PyDict_SetItem(m, bF, ae2, ae3)
	a = m.M
	if ae4 < BU {
		Ot = BU
		goto eu
	}
	BW = 0
	BX = m.G1
	ae5 = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[81])))
	ae6 = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[65])))
	ae7 = m.Env.PyDict_SetItem(m, bF, ae5, ae6)
	a = m.M
	if ae7 < BW {
		Ot = BW
		goto eu
	}
	BY = 0
	iy = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[228])))
	ae9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[79])))
	afa = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	afb = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[229])))
	dm = Fn6999(m, iy+739008, 2, ae8, BY, ae9, afa, afb)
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
	afc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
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
	e4 = Fn7003(m, dm)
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
	afd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afe = m.G9
	aff = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[230])))
	if afd != afe {
		goto lm
	}
	afg = m.Env.PyDict_SetItem(m, c, B1, e4)
	a = m.M
	B2 = afg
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
	afh = m.Env.PyObject_SetItem(m, c, B1, e4)
	a = m.M
	B2 = afh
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
	afi = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[231])))
	afk = m.G5
	afl = m.Env.PyDict_SetItem(m, bG, afj, afk)
	a = m.M
	if afl < B6 {
		goto ev
	}
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		goto ev
	}
	B7 = 0
	B8 = m.G1
	afm = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[231])))
	afn = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[232])))
	afo = m.Env.PyDict_SetItem(m, bH, afm, afn)
	a = m.M
	if afo < B7 {
		pU = B7
		goto aF
	}
	B9 = 0
	Ca = m.G1
	afp = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[81])))
	afq = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[233])))
	afr = m.Env.PyDict_SetItem(m, bH, afp, afq)
	a = m.M
	if afr < B9 {
		pU = B9
		goto aF
	}
	n2 = 0
	iA = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[234])))
	aft = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[79])))
	afu = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[1])))
	afv = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[235])))
	ce = Fn6999(m, iA+739024, 2, afs, n2, aft, afu, afv)
	a = m.M
	if ce == n2 {
		pU = n2
		goto aF
	}
	afw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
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
	e5 = Fn7003(m, ce)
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
	afx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afy = m.G9
	afz = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[236])))
	if afx != afy {
		goto lr
	}
	afA = m.Env.PyDict_SetItem(m, c, Cj, e5)
	a = m.M
	Ck = afA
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
	afB = m.Env.PyObject_SetItem(m, c, Cj, e5)
	a = m.M
	Ck = afB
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
	afC = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[237])))
	afD = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[233])))
	afE = m.Env.PyDict_SetItem(m, cf, afC, afD)
	a = m.M
	if afE < Co {
		pT = Co
		goto aG
	}
	Cq = 0
	Cr = m.G1
	afF = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[81])))
	afG = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[233])))
	afH = m.Env.PyDict_SetItem(m, cf, afF, afG)
	a = m.M
	if afH < Cq {
		pT = Cq
		goto aG
	}
	n3 = 0
	iB = m.G1
	afI = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[238])))
	afJ = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[79])))
	afK = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	afL = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[239])))
	e6 = Fn6999(m, iB+739040, 1, afI, n3, afJ, afK, afL)
	a = m.M
	if e6 == n3 {
		pT = n3
		goto aG
	}
	afM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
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
	afN = m.G1
	afO = *(*int32)(unsafe.Add(a, uint32(afN)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e6
	e7 = Fn7000(m, afO, b+52, -2147483647, n4)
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
	afP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afQ = m.G9
	afR = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[240])))
	if afP != afQ {
		goto lu
	}
	afS = m.Env.PyDict_SetItem(m, c, Cu, e7)
	a = m.M
	Cv = afS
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
	afT = m.Env.PyObject_SetItem(m, c, Cu, e7)
	a = m.M
	Cv = afT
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
	afU = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[223])))
	afV = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[224])))
	afW = m.Env.PyDict_SetItem(m, cg, afU, afV)
	a = m.M
	if afW < 0 {
		goto aK
	}
	CA = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[81])))
	afY = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[65])))
	afZ = m.Env.PyDict_SetItem(m, cg, afX, afY)
	a = m.M
	if afZ < 0 {
		goto aK
	}
	iD = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[241])))
	CB = 0
	af1 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[79])))
	af2 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	af3 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[242])))
	e8 = Fn6999(m, iD+739056, 1, af0, CB, af1, af2, af3)
	a = m.M
	if e8 == CB {
		goto aK
	}
	af4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e8)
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
	af5 = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e8
	e9 = Fn7000(m, af6, b+52, -2147483647, CC)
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
	af7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af8 = m.G9
	af9 = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(af9)+uint32(_consts[243])))
	if af7 != af8 {
		goto lx
	}
	aga = m.Env.PyDict_SetItem(m, c, CF, e9)
	a = m.M
	CG = aga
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
	agb = m.Env.PyObject_SetItem(m, c, CF, e9)
	a = m.M
	CG = agb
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
	agc = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[244])))
	CK = 0
	agd = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[79])))
	age = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[1])))
	agf = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[245])))
	gI = Fn6999(m, iF+739072, 1, agc, CK, agd, age, agf)
	a = m.M
	if gI == CK {
		goto eL
	}
	agg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gI
	CL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CL
	agh = m.G1
	agi = *(*int32)(unsafe.Add(a, uint32(agh)+uint32(_consts[103])))
	fa = Fn7000(m, agi, b+52, -2147483647, CL)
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
	agj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agk = m.G9
	agl = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(agl)+uint32(_consts[246])))
	if agj != agk {
		goto lA
	}
	agm = m.Env.PyDict_SetItem(m, c, CO, fa)
	a = m.M
	CP = agm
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
	agn = m.Env.PyObject_SetItem(m, c, CO, fa)
	a = m.M
	CP = agn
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
	ago = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[81])))
	agp = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[247])))
	agq = m.Env.PyDict_SetItem(m, dn, ago, agp)
	a = m.M
	if agq < CT {
		Os = CT
		goto eO
	}
	lr = 0
	iG = m.G1
	agr = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[248])))
	ags = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[79])))
	agt = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[1])))
	agu = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[249])))
	fb = Fn6999(m, iG+739088, lr, agr, lr, ags, agt, agu)
	a = m.M
	if fb == lr {
		Os = lr
		goto eO
	}
	agv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fb)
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
	agw = m.G1
	agx = *(*int32)(unsafe.Add(a, uint32(agw)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fb
	fc = Fn7000(m, agx, b+52, -2147483647, n6)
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
	g8 = Os
	g9 = 521
	goto F
lD:
	agy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agz = m.G9
	agA = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[73])))
	if agy != agz {
		goto lE
	}
	agB = m.Env.PyDict_SetItem(m, c, CX, fc)
	a = m.M
	CY = agB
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
	agC = m.Env.PyObject_SetItem(m, c, CX, fc)
	a = m.M
	CY = agC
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
	agD = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[250])))
	agE = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[82])))
	agF = m.Env.PyDict_SetItem(m, ch, agD, agE)
	a = m.M
	if agF < C2 {
		pR = C2
		goto aN
	}
	C4 = 0
	C5 = m.G1
	agG = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[81])))
	agH = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[247])))
	agI = m.Env.PyDict_SetItem(m, ch, agG, agH)
	a = m.M
	if agI < C4 {
		pR = C4
		goto aN
	}
	n7 = 0
	iI = m.G1
	agJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[251])))
	agK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[79])))
	agL = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[1])))
	agM = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[252])))
	fd = Fn6999(m, iI+739104, 1, agJ, n7, agK, agL, agM)
	a = m.M
	if fd == n7 {
		pR = n7
		goto aN
	}
	agN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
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
	agO = m.G1
	agP = *(*int32)(unsafe.Add(a, uint32(agO)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fd
	fe = Fn7000(m, agP, b+52, -2147483647, n8)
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
	agQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	agR = m.G9
	agS = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[253])))
	if agQ != agR {
		goto lI
	}
	agT = m.Env.PyDict_SetItem(m, c, C8, fe)
	a = m.M
	C9 = agT
lJ:
	Da = 0
	if Da <= C9 {
		goto lK
	}
	OC = Da
	OD = fe
	OE = 545
	OF = 0
	goto ef
lI:
	agU = m.Env.PyObject_SetItem(m, c, C8, fe)
	a = m.M
	C9 = agU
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
	agV = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[250])))
	agW = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[220])))
	agX = m.Env.PyDict_SetItem(m, bI, agV, agW)
	a = m.M
	if agX < 0 {
		goto eT
	}
	De = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[81])))
	agZ = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[82])))
	ag0 = m.Env.PyDict_SetItem(m, bI, agY, agZ)
	a = m.M
	if ag0 < 0 {
		goto eT
	}
	iK = m.G1
	Df = 0
	ag1 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[254])))
	ag2 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[79])))
	ag3 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[1])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[255])))
	ci = Fn6999(m, iK+739120, Df, ag1, Df, ag2, ag3, ag4)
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
	ag5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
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
	ag6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag7 = m.G9
	ag8 = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(ag8)+uint32(_consts[256])))
	if ag6 != ag7 {
		goto lM
	}
	ag9 = m.Env.PyDict_SetItem(m, c, Dg, ci)
	a = m.M
	Dh = ag9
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
	aha = m.Env.PyObject_SetItem(m, c, Dg, ci)
	a = m.M
	Dh = aha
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
	ahb = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[81])))
	ahc = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[82])))
	ahd = m.Env.PyDict_SetItem(m, do, ahb, ahc)
	a = m.M
	if ahd < 0 {
		goto eV
	}
	iM = m.G1
	oa = 0
	ahe = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[257])))
	ahf = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[79])))
	ahg = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[1])))
	ahh = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[258])))
	ff = Fn6999(m, iM+739136, oa, ahe, oa, ahf, ahg, ahh)
	a = m.M
	if ff == oa {
		goto eV
	}
	ahi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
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
	ahj = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(ahj)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	fg = Fn7000(m, ahk, b+52, -2147483647, Dm)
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
	ahl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahm = m.G9
	ahn = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(ahn)+uint32(_consts[89])))
	if ahl != ahm {
		goto lP
	}
	aho = m.Env.PyDict_SetItem(m, c, Dp, fg)
	a = m.M
	Dq = aho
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
	ahp = m.Env.PyObject_SetItem(m, c, Dp, fg)
	a = m.M
	Dq = ahp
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
	ahq = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[259])))
	ahr = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[79])))
	ahs = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	aht = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[260])))
	gJ = Fn6999(m, iO+739152, ob, ahq, ob, ahr, ahs, aht)
	a = m.M
	if gJ == ob {
		goto eY
	}
	ahu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gJ
	Du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Du
	ahv = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[88])))
	fh = Fn7000(m, ahw, b+52, -2147483647, Du)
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
	ahx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahy = m.G9
	ahz = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(ahz)+uint32(_consts[261])))
	if ahx != ahy {
		goto lS
	}
	ahA = m.Env.PyDict_SetItem(m, c, Dx, fh)
	a = m.M
	Dy = ahA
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
	ahB = m.Env.PyObject_SetItem(m, c, Dx, fh)
	a = m.M
	Dy = ahB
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
	ahC = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[81])))
	ahD = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[82])))
	ahE = m.Env.PyDict_SetItem(m, dp, ahC, ahD)
	a = m.M
	if ahE < DC {
		Or = DC
		goto e1
	}
	ls = 0
	iP = m.G1
	ahF = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[262])))
	ahG = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[79])))
	ahH = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[1])))
	ahI = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[263])))
	fi = Fn6999(m, iP+739168, ls, ahF, ls, ahG, ahH, ahI)
	a = m.M
	if fi == ls {
		Or = ls
		goto e1
	}
	ahJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fi)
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
	ahK = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fi
	fj = Fn7000(m, ahL, b+52, -2147483647, oc)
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
	U = Or
	V = g
	W = h
	X = pQ
	Y = 568
	Z = pQ
	goto f
lV:
	ahM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahN = m.G9
	ahO = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[76])))
	if ahM != ahN {
		goto lW
	}
	ahP = m.Env.PyDict_SetItem(m, c, DG, fj)
	a = m.M
	DH = ahP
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
	ahQ = m.Env.PyObject_SetItem(m, c, DG, fj)
	a = m.M
	DH = ahQ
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
	ahR = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[81])))
	ahS = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[170])))
	ahT = m.Env.PyDict_SetItem(m, cj, ahR, ahS)
	a = m.M
	if !(0 <= ahT) {
		pV = cj
		pW = 573
		goto ay
	}
	iR = m.G1
	DM = 0
	ahU = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[264])))
	ahV = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[79])))
	ahW = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[1])))
	ahX = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[265])))
	fk = Fn6999(m, iR+739184, DM, ahU, DM, ahV, ahW, ahX)
	a = m.M
	if fk == 0 {
		cC = cj
		cD = 573
		cE = 0
		goto u
	}
	ahY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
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
	ahZ = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(ahZ)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	fl = Fn7000(m, ah0, b+52, -2147483647, od)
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
	ah1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah2 = m.G9
	ah3 = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(ah3)+uint32(_consts[71])))
	if ah1 != ah2 {
		goto lZ
	}
	ah4 = m.Env.PyDict_SetItem(m, c, DP, fl)
	a = m.M
	DQ = ah4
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
	ah5 = m.Env.PyObject_SetItem(m, c, DP, fl)
	a = m.M
	DQ = ah5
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
	ah6 = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[81])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[266])))
	ah8 = m.Env.PyDict_SetItem(m, dq, ah6, ah7)
	a = m.M
	if ah8 < 0 {
		goto e6
	}
	iT = m.G1
	of = 0
	ah9 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[267])))
	aia = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[79])))
	aib = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[1])))
	aic = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[268])))
	fm = Fn6999(m, iT+739200, of, ah9, of, aia, aib, aic)
	a = m.M
	if fm == of {
		goto e6
	}
	aid = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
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
	aie = m.G1
	aif = *(*int32)(unsafe.Add(a, uint32(aie)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	fn = Fn7000(m, aif, b+52, -2147483647, DV)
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
	aig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aih = m.G9
	aii = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(aii)+uint32(_consts[72])))
	if aig != aih {
		goto l2
	}
	aij = m.Env.PyDict_SetItem(m, c, DY, fn)
	a = m.M
	DZ = aij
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
	aik = m.Env.PyObject_SetItem(m, c, DY, fn)
	a = m.M
	DZ = aik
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
	ail = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[269])))
	aim = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[79])))
	ain = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[1])))
	aio = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[270])))
	dr = Fn6999(m, iV+739216, og, ail, og, aim, ain, aio)
	a = m.M
	if dr == 0 {
		G = c
		H = g
		I = h
		J = og
		K = 626
		goto d
	}
	aip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	aiq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	air = m.G9
	ais = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(ais)+uint32(_consts[271])))
	if aiq != air {
		goto l5
	}
	ait = m.Env.PyDict_SetItem(m, c, D3, dr)
	a = m.M
	D4 = ait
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
	aiu = m.Env.PyObject_SetItem(m, c, D3, dr)
	a = m.M
	D4 = aiu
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
	aiv = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[272])))
	aiw = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[79])))
	aix = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[1])))
	aiy = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[273])))
	ds = Fn6999(m, iW+739232, oh, aiv, oh, aiw, aix, aiy)
	a = m.M
	if ds == 0 {
		G = c
		H = g
		I = h
		J = oh
		K = 633
		goto d
	}
	aiz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	aiA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiB = m.G9
	aiC = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[274])))
	if aiA != aiB {
		goto l8
	}
	aiD = m.Env.PyDict_SetItem(m, c, D8, ds)
	a = m.M
	D9 = aiD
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
	aiE = m.Env.PyObject_SetItem(m, c, D8, ds)
	a = m.M
	D9 = aiE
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
	aiF = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[275])))
	aiG = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[79])))
	aiH = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1])))
	aiI = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[276])))
	dt = Fn6999(m, iX+739248, oi, aiF, oi, aiG, aiH, aiI)
	a = m.M
	if dt == 0 {
		G = c
		H = g
		I = h
		J = oi
		K = 661
		goto d
	}
	aiJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	aiK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiL = m.G9
	aiM = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[277])))
	if aiK != aiL {
		goto mb
	}
	aiN = m.Env.PyDict_SetItem(m, c, Ed, dt)
	a = m.M
	Ee = aiN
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
	aiO = m.Env.PyObject_SetItem(m, c, Ed, dt)
	a = m.M
	Ee = aiO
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
	aiP = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[81])))
	aiQ = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[278])))
	aiR = m.Env.PyDict_SetItem(m, du, aiP, aiQ)
	a = m.M
	if aiR < Ei {
		Oq = Ei
		goto fc
	}
	lt = 0
	iY = m.G1
	aiS = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[279])))
	aiT = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[79])))
	aiU = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[1])))
	aiV = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[280])))
	fo = Fn6999(m, iY+739264, lt, aiS, lt, aiT, aiU, aiV)
	a = m.M
	if fo == lt {
		Oq = lt
		goto fc
	}
	aiW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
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
	aiX = m.G1
	aiY = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	fp = Fn7000(m, aiY, b+52, -2147483647, oj)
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
	U = Oq
	V = g
	W = h
	X = pP
	Y = 676
	Z = pP
	goto f
me:
	aiZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai0 = m.G9
	ai1 = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(ai1)+uint32(_consts[75])))
	if aiZ != ai0 {
		goto mf
	}
	ai2 = m.Env.PyDict_SetItem(m, c, Em, fp)
	a = m.M
	En = ai2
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
	ai3 = m.Env.PyObject_SetItem(m, c, Em, fp)
	a = m.M
	En = ai3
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
	ai4 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[281])))
	ai5 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[79])))
	ai6 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[1])))
	ai7 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[282])))
	dv = Fn6999(m, i0+739280, ok, ai4, ok, ai5, ai6, ai7)
	a = m.M
	if dv == 0 {
		G = c
		H = g
		I = h
		J = ok
		K = 682
		goto d
	}
	ai8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	ai9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aja = m.G9
	ajb = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(ajb)+uint32(_consts[283])))
	if ai9 != aja {
		goto mi
	}
	ajc = m.Env.PyDict_SetItem(m, c, Er, dv)
	a = m.M
	Es = ajc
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
	ajd = m.Env.PyObject_SetItem(m, c, Er, dv)
	a = m.M
	Es = ajd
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
	aje = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[284])))
	ajf = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[79])))
	ajg = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[1])))
	ajh = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[285])))
	dw = Fn6999(m, i1+739296, ol, aje, ol, ajf, ajg, ajh)
	a = m.M
	if dw == 0 {
		G = c
		H = g
		I = h
		J = ol
		K = 685
		goto d
	}
	aji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	ajj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajk = m.G9
	ajl = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(ajl)+uint32(_consts[286])))
	if ajj != ajk {
		goto ml
	}
	ajm = m.Env.PyDict_SetItem(m, c, Ew, dw)
	a = m.M
	Ex = ajm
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
	ajn = m.Env.PyObject_SetItem(m, c, Ew, dw)
	a = m.M
	Ex = ajn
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
	ajo = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[287])))
	ajp = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[79])))
	ajq = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	ajr = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[288])))
	fq = Fn6999(m, i2+739312, 2, ajo, EB, ajp, ajq, ajr)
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
	ajs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	fr = Fn7003(m, fq)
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
	ajt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aju = m.G9
	ajv = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[289])))
	if ajt != aju {
		goto mo
	}
	ajw = m.Env.PyDict_SetItem(m, c, EE, fr)
	a = m.M
	EF = ajw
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
	ajx = m.Env.PyObject_SetItem(m, c, EE, fr)
	a = m.M
	EF = ajx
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
	ajy = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[290])))
	EJ = 0
	ajz = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[79])))
	ajA = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	ajB = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[291])))
	gK = Fn6999(m, i3+739328, 1, ajy, EJ, ajz, ajA, ajB)
	a = m.M
	if gK == EJ {
		goto fj
	}
	ajC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gK
	EK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EK
	ajD = m.G1
	ajE = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[103])))
	fs = Fn7000(m, ajE, b+52, -2147483647, EK)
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
	ajF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajG = m.G9
	ajH = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[292])))
	if ajF != ajG {
		goto mr
	}
	ajI = m.Env.PyDict_SetItem(m, c, EN, fs)
	a = m.M
	EO = ajI
ms:
	if 0 <= EO {
		goto mt
	}
	Op = fs
mu:
	pO = 0
	ag = pO
	ah = c
	ai = pO
	aj = g
	ak = h
	al = Op
	am = 693
	an = pO
	goto i
fj:
	Op = 0
	goto mu
mr:
	ajJ = m.Env.PyObject_SetItem(m, c, EN, fs)
	a = m.M
	EO = ajJ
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
	ajK = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[293])))
	ajL = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[79])))
	ajM = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[1])))
	ajN = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[294])))
	gL = Fn6999(m, i4+739344, om, ajK, om, ajL, ajM, ajN)
	a = m.M
	if gL == om {
		goto fm
	}
	ajO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gL
	ER = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ER
	ajP = m.G1
	ajQ = *(*int32)(unsafe.Add(a, uint32(ajP)+uint32(_consts[88])))
	ft = Fn7000(m, ajQ, b+52, -2147483647, ER)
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
	ajR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajS = m.G9
	ajT = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(ajT)+uint32(_consts[295])))
	if ajR != ajS {
		goto mv
	}
	ajU = m.Env.PyDict_SetItem(m, c, EU, ft)
	a = m.M
	EV = ajU
mw:
	if 0 <= EV {
		goto mx
	}
	Oo = ft
my:
	pN = 0
	ag = pN
	ah = c
	ai = pN
	aj = g
	ak = h
	al = Oo
	am = 728
	an = pN
	goto i
fm:
	Oo = 0
	goto my
mv:
	ajV = m.Env.PyObject_SetItem(m, c, EU, ft)
	a = m.M
	EV = ajV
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
	ajW = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[296])))
	ajX = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[79])))
	ajY = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[1])))
	ajZ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[297])))
	dx = Fn6999(m, i5+739360, EY, ajW, EY, ajX, ajY, ajZ)
	a = m.M
	if dx != 0 {
		goto mz
	}
	On = 0
mA:
	pM = 0
	ag = pM
	ah = c
	ai = pM
	aj = g
	ak = h
	al = On
	am = 732
	an = pM
	goto i
mz:
	aj0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	aj1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj2 = m.G9
	aj3 = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(aj3)+uint32(_consts[298])))
	if aj1 != aj2 {
		goto mB
	}
	aj4 = m.Env.PyDict_SetItem(m, c, EZ, dx)
	a = m.M
	E0 = aj4
mC:
	if 0 <= E0 {
		goto mD
	}
	On = dx
	goto mA
mB:
	aj5 = m.Env.PyObject_SetItem(m, c, EZ, dx)
	a = m.M
	E0 = aj5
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
	aj6 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[65])))
	aj7 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[4])))
	fu = Fn7001(m, g, aj6, aj7, c, h, 1)
	a = m.M
	if fu == 0 {
		E4 = 0
		OQ = c
		OR = E4
		OS = g
		OT = E4
		goto ea
	}
	aj8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	E5 = m.G1
	aj9 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[1])))
	aka = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[65])))
	akb = m.Env.PyDict_SetItem(m, aj9, aka, fu)
	a = m.M
	if !(0 <= akb) {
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
	akc = m.G1
	akd = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[33])))
	gM = Fn7002(m, akd)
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
	Og = 0
	Oh = gM
mF:
	Oi = 0
	Oj = Oi
	Ok = Og
	Ol = Oh
	Om = Oi
mG:
	pL = 0
	ag = pL
	ah = Oj
	ai = pL
	aj = Ok
	ak = Ol
	al = Om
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
	ab = Fn6996(m, aI)
	a = m.M
	if ab == 0 {
		Og = aI
		Oh = aI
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
	aQ = Fn6997(m, Fj, ab)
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
	ake = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[79])))
	akf = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[299])))
	y = Fn6998(m, aQ, ab, Fk, Fk, 0, ake, akf)
	a = m.M
	if y != 0 {
		goto mI
	}
	lS = aI
	lT = 0
aV:
	Oj = ab
	Ok = lS
	Ol = aQ
	Om = lT
	goto mG
mI:
	if ab == aI {
		goto mJ
	}
	akg = m.G1
	akh = m.Env.PyDict_SetItemString(m, y, akg+76538, aI)
	a = m.M
	if !(0 <= akh) {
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
	aki = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[4])))
	akj = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[300])))
	akk = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[301])))
	akl = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[79])))
	akm = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[302])))
	ap = Fn6998(m, Fn, aki, akj, akk, Fn, akl, akm)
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
	Of = 0
	S = ab
	T = Of
	D = dz
	U = Oe
	V = ap
	W = aQ
	X = y
	Y = 782
	Z = Of
	goto f
mM:
	akW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	akX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	akY = m.G9
	akZ = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[300])))
	if akX != akY {
		goto mN
	}
	ak0 = m.Env.PyDict_SetItem(m, y, FI, dA)
	a = m.M
	FJ = ak0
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
	akn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ako = m.G9
	akp = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(akp)+uint32(_consts[89])))
	if akn != ako {
		goto mQ
	}
	akq = m.G5
	akr = m.Env.PyDict_SetItem(m, ap, Fo, akq)
	a = m.M
	Fp = akr
mR:
	Fq = 0
	if Fq <= Fp {
		goto mS
	}
	lQ = Fq
	lR = 773
	goto Q
mQ:
	aks = m.G5
	akt = m.Env.PyObject_SetItem(m, ap, Fo, aks)
	a = m.M
	Fp = akt
	goto mR
mS:
	op = 0
	i7 = m.G1
	aku = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[303])))
	akv = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[79])))
	akw = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	akx = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[304])))
	dy = Fn6999(m, i7+739376, op, aku, op, akv, akw, akx)
	a = m.M
	if dy == 0 {
		lQ = op
		lR = 779
		goto Q
	}
	aky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	akz = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	akA = m.G9
	akB = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(akB)+uint32(_consts[127])))
	if akz != akA {
		goto mT
	}
	akC = m.Env.PyDict_SetItem(m, ap, Fr, dy)
	a = m.M
	Fs = akC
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
	akD = m.Env.PyObject_SetItem(m, ap, Fr, dy)
	a = m.M
	Fs = akD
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
	akE = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[81])))
	akF = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[135])))
	akG = m.Env.PyDict_SetItem(m, dz, akE, akF)
	a = m.M
	if akG < Fw {
		Oe = Fw
		goto fx
	}
	lu = 0
	i8 = m.G1
	akH = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[305])))
	akI = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[79])))
	akJ = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	akK = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[306])))
	fv = Fn6999(m, i8+739392, lu, akH, lu, akI, akJ, akK)
	a = m.M
	if fv == lu {
		Oe = lu
		goto fx
	}
	akL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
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
	akM = m.G1
	akN = *(*int32)(unsafe.Add(a, uint32(akM)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	fw = Fn7000(m, akN, b+52, -2147483647, oq)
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
	akO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	akP = m.G9
	akQ = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(akQ)+uint32(_consts[223])))
	if akO != akP {
		goto mW
	}
	akR = m.Env.PyDict_SetItem(m, ap, FA, fw)
	a = m.M
	FB = akR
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
	akS = m.Env.PyObject_SetItem(m, ap, FA, fw)
	a = m.M
	FB = akS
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
	akT = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[4])))
	akU = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[300])))
	akV = m.G8
	FG = 0
	dA = Fn7001(m, akV, akU, akT, ap, FG, FG)
	a = m.M
	if dA != 0 {
		goto mM
	}
	FH = ap
	goto mL
mN:
	ak1 = m.Env.PyObject_SetItem(m, y, FI, dA)
	a = m.M
	FJ = ak1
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
	ak2 = m.G1
	ak3 = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[13])))
	dB = Fn7002(m, ak3)
	a = m.M
	if dB != 0 {
		goto mZ
	}
	FP = 0
	Ob = FP
	Oc = FP
m0:
	Od = 0
	ag = Od
	ah = ab
	ai = Ob
	aj = Oc
	ak = aQ
	al = y
	am = 793
	an = Od
	goto i
mZ:
	ak4 = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(ak4)+uint32(_consts[219])))
	ak5 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	FR = *(*int32)(unsafe.Add(a, uint32(ak5)+72))
	if FR == 0 {
		goto m1
	}
	ak6 = m.T0[FR].(func(*base.Module, int32, int32) int32)(m, dB, FQ)
	a = m.M
	ck = ak6
m2:
	if ck != 0 {
		goto m3
	}
	Ob = dB
	Oc = 0
	goto m0
m1:
	ak7 = m.Env.PyObject_GetAttr(m, dB, FQ)
	a = m.M
	ck = ak7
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
	N8 = os
	N9 = os
	Oa = os
m5:
	i = N8
	j = ab
	k = N9
	l = ck
	n = 0
	o = aQ
	p = y
	q = 793
	r = Oa
	goto b
m4:
	FU = m.G1
	ak8 = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[81])))
	ak9 = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[233])))
	ala = m.Env.PyDict_SetItem(m, bJ, ak8, ak9)
	a = m.M
	if ala < 0 {
		goto fE
	}
	ja = m.G1
	ot = 0
	alb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[307])))
	alc = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[79])))
	ald = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	ale = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[308])))
	bl = Fn6999(m, ja+739408, ot, alb, ot, alc, ald, ale)
	a = m.M
	if bl == ot {
		goto fE
	}
	alf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	FV = 0
	alg = m.G1
	alh = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[309])))
	FW = m.Env.PyObject_CallObject(m, alh, FV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+56)) = FW
	if FW != 0 {
		goto m6
	}
	N6 = 793
m7:
	S = ab
	T = bJ
	D = bl
	U = ck
	V = FV
	W = aQ
	X = y
	Y = N6
	Z = 0
	goto f
fE:
	N7 = 0
	N8 = N7
	N9 = bJ
	Oa = N7
	goto m5
m6:
	ali = m.G1
	alj = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[300])))
	FX = m.Env.PyObject_GetItem(m, y, alj)
	a = m.M
	if FX != 0 {
		gN = FX
		goto fF
	}
	alk = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	all = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[300])))
	FY = Fn7002(m, all)
	a = m.M
	if FY != 0 {
		gN = FY
		goto fF
	}
	N6 = 794
	goto m7
fF:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	FZ = 0
	F0 = Fn7000(m, gN, b+48|4, -2147483648, FZ)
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
	alm = *(*int32)(unsafe.Add(a, uint32(bl)+56))
	*(*int32)(unsafe.Add(a, uint32(alm)+8)) = F0
	aln = m.G2
	*(*int32)(unsafe.Add(a, uint32(bl)+72)) = aln + 3744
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
	fx = Fn7000(m, ck, b+52, -2147483647, F3)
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
	N5 = 0
m9:
	G = ab
	H = N5
	I = aQ
	J = y
	K = 793
	goto d
m8:
	alo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	alp = m.G9
	alq = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(alq)+uint32(_consts[310])))
	if alo != alp {
		goto na
	}
	alr = m.Env.PyDict_SetItem(m, y, F8, fx)
	a = m.M
	F9 = alr
nb:
	if 0 <= F9 {
		goto nc
	}
	N5 = fx
	goto m9
na:
	als = m.Env.PyObject_SetItem(m, y, F8, fx)
	a = m.M
	F9 = als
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
	alt = m.G1
	alu = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[66])))
	Gc = 0
	fy = Fn7001(m, aQ, alu, ab, y, Gc, Gc)
	a = m.M
	if fy == 0 {
		lS = 0
		lT = y
		goto aV
	}
	alv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	Gd = m.G1
	alw = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[1])))
	alx = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[66])))
	aly = m.Env.PyDict_SetItem(m, alw, alx, fy)
	a = m.M
	if !(0 <= aly) {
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
	alz = m.G1
	alA = *(*int32)(unsafe.Add(a, uint32(alz)+uint32(_consts[51])))
	gO = Fn7002(m, alA)
	a = m.M
	if gO == 0 {
		goto fO
	}
	ou = 0
	jc = m.G1
	alB = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[311])))
	alC = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[79])))
	alD = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	alE = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[312])))
	gP = Fn6999(m, jc+739424, ou, alB, ou, alC, alD, alE)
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
	alF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP
	Gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gm
	gQ = Fn7000(m, gO, b+52, -2147483647, Gm)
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
	alG = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[1])))
	alH = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[311])))
	alI = m.Env.PyDict_SetItem(m, alG, alH, gQ)
	a = m.M
	if !(Gr <= alI) {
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
	alJ = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[4])))
	Gw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[313])))
	alK = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[79])))
	alL = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[314])))
	u = Fn6998(m, ov, alJ, Gw, Gw, ov, alK, alL)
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
	alM = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[311])))
	dC = Fn7002(m, alN)
	a = m.M
	if dC == 0 {
		goto fS
	}
	ow = 0
	Gy = 835
	alO = m.G1
	alP = *(*int32)(unsafe.Add(a, uint32(alO)+uint32(_consts[16])))
	dD = Fn7002(m, alP)
	a = m.M
	if dD == ow {
		NY = ow
		goto fT
	}
	alQ = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(alQ)+uint32(_consts[315])))
	alR = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	GA = *(*int32)(unsafe.Add(a, uint32(alR)+72))
	if GA == 0 {
		goto ne
	}
	alS = m.T0[GA].(func(*base.Module, int32, int32) int32)(m, dD, Gz)
	a = m.M
	gR = alS
nf:
	if gR != 0 {
		goto ng
	}
	N0 = dD
	N1 = ow
	N2 = 0
nh:
	N3 = 0
	i = N0
	j = u
	k = N3
	l = dC
	n = N3
	o = N1
	p = bq
	q = Gy
	r = N2
	goto b
A:
	ac = u
	ad = fR
	ae = bq
	af = fS
	goto g
fU:
	fR = 0
	fS = N4
	goto A
fS:
	N4 = 834
	goto fU
fT:
	NZ = 0
	N0 = NZ
	N1 = NY
	N2 = NZ
	goto nh
ne:
	alT = m.Env.PyObject_GetAttr(m, dD, Gz)
	a = m.M
	gR = alT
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
	gS = Fn7000(m, gR, b+52, -2147483648, GD)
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
		NY = GD
		goto fT
	}
	GG = 0
	jd = m.G1
	alU = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[316])))
	alV = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[79])))
	alW = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[1])))
	alX = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[317])))
	fz = Fn6999(m, jd+739440, 1, alU, GG, alV, alW, alX)
	a = m.M
	if fz != 0 {
		goto ni
	}
	NT = GG
	NU = gS
	NV = dC
	NW = 834
	NX = 0
nj:
	l4 = NT
	l5 = u
	l6 = NU
	l7 = NV
	l8 = bq
	l9 = NW
	ma = NX
	goto af
ni:
	alY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	alZ = m.Env.PyList_Append(m, bq, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fz
	GH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GH
	je = Fn7000(m, gS, b+52, -2147483647, GH)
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
	NP = 0
	NQ = dC
	NR = Gy
nl:
	NS = 0
	NT = NP
	NU = NS
	NV = NQ
	NW = NR
	NX = NS
	goto nj
nk:
	GM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = GM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = je
	gT = Fn7000(m, dC, b+52, -2147483647, GM)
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
	al0 = m.G1
	al1 = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[318])))
	al2 = Fn7005(m, u, al1, gT)
	a = m.M
	if GR <= al2 {
		goto nm
	}
	d7 = GR
	d8 = gT
	d9 = 834
B:
	NO = 0
	av = d7
	aw = u
	ax = NO
	ay = d8
	az = bq
	aA = d9
	aB = NO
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
	al3 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[319])))
	al4 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[79])))
	al5 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[1])))
	al6 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[320])))
	dE = Fn6999(m, jf+739456, ox, al3, ox, al4, al5, al6)
	a = m.M
	if dE == 0 {
		fR = ox
		fS = 839
		goto A
	}
	al7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
	a = m.M
	al8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al9 = m.G9
	ama = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(ama)+uint32(_consts[127])))
	if al8 != al9 {
		goto nn
	}
	amb = m.Env.PyDict_SetItem(m, u, GU, dE)
	a = m.M
	GV = amb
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
	amc = m.Env.PyObject_SetItem(m, u, GU, dE)
	a = m.M
	GV = amc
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
	amd = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[321])))
	ame = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[79])))
	amf = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[1])))
	amg = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[322])))
	dF = Fn6999(m, jg+739472, oy, amd, oy, ame, amf, amg)
	a = m.M
	if dF == 0 {
		fR = oy
		fS = 842
		goto A
	}
	amh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	ami = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amj = m.G9
	amk = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[323])))
	if ami != amj {
		goto nq
	}
	aml = m.Env.PyDict_SetItem(m, u, GZ, dF)
	a = m.M
	G4 = aml
nr:
	Ha = 0
	if Ha <= G4 {
		goto ns
	}
	d7 = Ha
	d8 = dF
	d9 = 842
	goto B
nq:
	amm = m.Env.PyObject_SetItem(m, u, GZ, dF)
	a = m.M
	G4 = amm
	goto nr
ns:
	Hb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Hb {
		goto f3
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Hc
	if Hc != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
f3:
	oz = 0
	jh = m.G1
	amn = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[324])))
	amo = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[79])))
	amp = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[1])))
	amq = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[325])))
	dG = Fn6999(m, jh+739488, oz, amn, oz, amo, amp, amq)
	a = m.M
	if dG == 0 {
		fR = oz
		fS = 845
		goto A
	}
	amr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	ams = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amt = m.G9
	amu = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(amu)+uint32(_consts[326])))
	if ams != amt {
		goto nt
	}
	amv = m.Env.PyDict_SetItem(m, u, Hd, dG)
	a = m.M
	He = amv
nu:
	Hf = 0
	if Hf <= He {
		goto nv
	}
	d7 = Hf
	d8 = dG
	d9 = 845
	goto B
nt:
	amw = m.Env.PyObject_SetItem(m, u, Hd, dG)
	a = m.M
	He = amw
	goto nu
nv:
	Hg = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Hg {
		goto f4
	}
	Hh = Hg + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Hh
	if Hh != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
f4:
	oA = 0
	ji = m.G1
	amx = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[327])))
	amy = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[79])))
	amz = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	amA = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[328])))
	dH = Fn6999(m, ji+739504, oA, amx, oA, amy, amz, amA)
	a = m.M
	if dH == 0 {
		fR = oA
		fS = 852
		goto A
	}
	amB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	amC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amD = m.G9
	amE = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(amE)+uint32(_consts[329])))
	if amC != amD {
		goto nw
	}
	amF = m.Env.PyDict_SetItem(m, u, Hi, dH)
	a = m.M
	Hj = amF
nx:
	Hk = 0
	if Hk <= Hj {
		goto ny
	}
	d7 = Hk
	d8 = dH
	d9 = 852
	goto B
nw:
	amG = m.Env.PyObject_SetItem(m, u, Hi, dH)
	a = m.M
	Hj = amG
	goto nx
ny:
	Hl = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < Hl {
		goto f5
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = Hm
	if Hm != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
f5:
	oB = 0
	jj = m.G1
	amH = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[330])))
	amI = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[79])))
	amJ = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[1])))
	amK = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[331])))
	dI = Fn6999(m, jj+739520, oB, amH, oB, amI, amJ, amK)
	a = m.M
	if dI == 0 {
		fR = oB
		fS = 862
		goto A
	}
	amL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	amM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amN = m.G9
	amO = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(amO)+uint32(_consts[332])))
	if amM != amN {
		goto nz
	}
	amP = m.Env.PyDict_SetItem(m, u, Hn, dI)
	a = m.M
	Ho = amP
nA:
	Hp = 0
	if Hp <= Ho {
		goto nB
	}
	d7 = Hp
	d8 = dI
	d9 = 862
	goto B
nz:
	amQ = m.Env.PyObject_SetItem(m, u, Hn, dI)
	a = m.M
	Ho = amQ
	goto nA
nB:
	Hq = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Hq {
		goto f6
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = Hr
	if Hr != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
f6:
	jk = m.G1
	oC = 0
	amR = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[333])))
	amS = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[79])))
	amT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[1])))
	amU = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[334])))
	gU = Fn6999(m, jk+739536, oC, amR, oC, amS, amT, amU)
	a = m.M
	if gU == oC {
		goto f7
	}
	amV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gU
	Hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Hs
	amW = m.G1
	amX = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[88])))
	fA = Fn7000(m, amX, b+52, -2147483647, Hs)
	a = m.M
	Ht = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Ht {
		goto f8
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Hu
	if Hu != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
f8:
	if fA == 0 {
		goto f7
	}
	amY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amZ = m.G9
	am0 = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(am0)+uint32(_consts[335])))
	if amY != amZ {
		goto nC
	}
	am1 = m.Env.PyDict_SetItem(m, u, Hv, fA)
	a = m.M
	Hw = am1
nD:
	Hx = 0
	if Hx <= Hw {
		goto nE
	}
	d7 = Hx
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
	am2 = m.Env.PyObject_SetItem(m, u, Hv, fA)
	a = m.M
	Hw = am2
	goto nD
nE:
	Hy = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < Hy {
		goto f9
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = Hz
	if Hz != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
f9:
	am3 = m.G1
	am4 = *(*int32)(unsafe.Add(a, uint32(am3)+uint32(_consts[48])))
	gV = Fn7002(m, am4)
	a = m.M
	if gV == 0 {
		goto ga
	}
	oD = 0
	jl = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[336])))
	am6 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[79])))
	am7 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	am8 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[337])))
	gW = Fn6999(m, jl+739552, oD, am5, oD, am6, am7, am8)
	a = m.M
	if gW != 0 {
		goto nF
	}
	NP = oD
	NQ = gV
	NR = 871
	goto nl
ga:
	N4 = 871
	goto fU
nF:
	am9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW
	HA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HA
	fB = Fn7000(m, gV, b+52, -2147483647, HA)
	a = m.M
	HB = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < HB {
		goto gb
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = HC
	if HC != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
gb:
	HD = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < HD {
		goto gc
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = HE
	if HE != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
gc:
	if fB == 0 {
		goto ga
	}
	ana = *(*int32)(unsafe.Add(a, uint32(u)+4))
	anb = m.G9
	anc = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(anc)+uint32(_consts[338])))
	if ana != anb {
		goto nG
	}
	and = m.Env.PyDict_SetItem(m, u, HF, fB)
	a = m.M
	HG = and
nH:
	HH = 0
	if HH <= HG {
		goto nI
	}
	d7 = HH
	d8 = fB
	d9 = 871
	goto B
nG:
	ane = m.Env.PyObject_SetItem(m, u, HF, fB)
	a = m.M
	HG = ane
	goto nH
nI:
	HI = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < HI {
		goto gd
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = HJ
	if HJ != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
gd:
	HK = m.G1
	anf = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[4])))
	ang = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[313])))
	oE = 0
	anh = m.G8
	dJ = Fn7001(m, anh, ang, anf, u, oE, oE)
	a = m.M
	if dJ == 0 {
		fR = oE
		fS = 818
		goto A
	}
	ani = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	Fn7006(m, bq, dJ)
	a = m.M
	HL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < HL {
		goto ge
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = HM
	if HM != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ge:
	HN = 0
	HO = m.G1
	anj = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[1])))
	ank = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[313])))
	anl = m.Env.PyDict_SetItem(m, anj, ank, dJ)
	a = m.M
	if !(HN <= anl) {
		oF = 0
		av = HN
		aw = u
		ax = oF
		ay = dJ
		az = oF
		aA = 818
		aB = oF
		goto k
	}
	HP = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < HP {
		goto gf
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = HQ
	if HQ != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
gf:
	HR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < HR {
		goto gg
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = HS
	if HS != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
gg:
	oG = 0
	lw = m.G1
	anm = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[4])))
	HT = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[339])))
	ann = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[79])))
	ano = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[340])))
	aR = Fn6998(m, oG, anm, HT, HT, oG, ann, ano)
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
	NN = 0
	cJ = pF
	cK = aR
	cL = NN
	cM = pG
	cN = NN
	goto C
nJ:
	HU = m.G1
	anp = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[223])))
	anq = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[313])))
	anr = m.Env.PyDict_SetItem(m, dK, anp, anq)
	a = m.M
	if anr < 0 {
		goto gi
	}
	jm = m.G1
	oH = 0
	ans = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[341])))
	ant = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[79])))
	anu = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[1])))
	anv = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[342])))
	cl = Fn6999(m, jm+739568, oH, ans, oH, ant, anu, anv)
	a = m.M
	if cl == oH {
		goto gi
	}
	anw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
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
	anx = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	anz = m.G9
	anA = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[127])))
	if anx != anz {
		goto nK
	}
	anB = m.Env.PyDict_SetItem(m, aR, HV, cl)
	a = m.M
	HW = anB
nL:
	HX = 0
	if HX <= HW {
		goto nM
	}
	ac = aR
	ad = HX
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
	anC = m.Env.PyObject_SetItem(m, aR, HV, cl)
	a = m.M
	HW = anC
	goto nL
nM:
	HY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < HY {
		goto gj
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = HZ
	if HZ != 0 {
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
	H0 = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[343])))
	anE = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[344])))
	anF = m.Env.PyDict_SetItem(m, dL, anD, anE)
	a = m.M
	if anF < 0 {
		goto gk
	}
	jo = m.G1
	oI = 0
	anG = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[345])))
	anH = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[79])))
	anI = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	anJ = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[346])))
	cm = Fn6999(m, jo+739584, oI, anG, oI, anH, anI, anJ)
	a = m.M
	if cm == oI {
		goto gk
	}
	anK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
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
	anL = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	anM = m.G9
	anN = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(anN)+uint32(_consts[332])))
	if anL != anM {
		goto nN
	}
	anO = m.Env.PyDict_SetItem(m, aR, H1, cm)
	a = m.M
	H2 = anO
nO:
	H3 = 0
	if H3 <= H2 {
		goto nP
	}
	NK = H3
	NL = cm
	NM = 910
nQ:
	pD = 0
	av = NK
	aw = aR
	ax = pD
	ay = NL
	az = pD
	aA = NM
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
	anP = m.Env.PyObject_SetItem(m, aR, H1, cm)
	a = m.M
	H2 = anP
	goto nO
nP:
	H4 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < H4 {
		goto gl
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = H5
	if H5 != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
gl:
	H6 = m.G1
	anQ = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[4])))
	anR = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[339])))
	oJ = 0
	anS = m.G8
	fC = Fn7001(m, anS, anR, anQ, aR, oJ, oJ)
	a = m.M
	if fC == 0 {
		pF = oJ
		pG = 876
		goto gh
	}
	anT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	H7 = 0
	H8 = m.G1
	anU = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[1])))
	anV = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[339])))
	anW = m.Env.PyDict_SetItem(m, anU, anV, fC)
	a = m.M
	if !(H7 <= anW) {
		NK = H7
		NL = fC
		NM = 876
		goto nQ
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < H9 {
		goto gm
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = Ia
	if Ia != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
gm:
	Ib = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Ib {
		goto gn
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Ic
	if Ic != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
gn:
	Id = 0
	lx = m.G1
	anX = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[4])))
	Ie = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[344])))
	anY = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[79])))
	anZ = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[347])))
	w = Fn6998(m, Id, anX, Ie, Ie, Id, anY, anZ)
	a = m.M
	if w == 0 {
		e = 927
		f = 1
		goto a
	}
	an0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an1 = m.G9
	an2 = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[348])))
	if an0 != an1 {
		goto nR
	}
	an3 = m.G5
	an4 = m.Env.PyDict_SetItem(m, w, If, an3)
	a = m.M
	Ig = an4
nS:
	Ih = 0
	if Ih <= Ig {
		goto nT
	}
	kb = Ih
	kc = 947
R:
	NH = kb
	NI = kc
	NJ = 0
nU:
	cJ = NH
	cK = w
	cL = 0
	cM = NI
	cN = NJ
	goto C
nR:
	an5 = m.G5
	an6 = m.Env.PyObject_SetItem(m, w, If, an5)
	a = m.M
	Ig = an6
	goto nS
nT:
	an7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an8 = m.G9
	an9 = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[349])))
	if an7 != an8 {
		goto nV
	}
	aoa = m.G5
	aob = m.Env.PyDict_SetItem(m, w, Ii, aoa)
	a = m.M
	Ij = aob
nW:
	oK = 0
	if oK <= Ij {
		goto nX
	}
	kb = oK
	kc = 948
	goto R
nV:
	aoc = m.G5
	aod = m.Env.PyObject_SetItem(m, w, Ii, aoc)
	a = m.M
	Ij = aod
	goto nW
nX:
	dM = m.Env.PyDict_New(m)
	a = m.M
	if dM == 0 {
		kb = oK
		kc = 950
		goto R
	}
	Ik = m.G1
	aoe = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[89])))
	aof = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[220])))
	aog = m.Env.PyDict_SetItem(m, dM, aoe, aof)
	a = m.M
	if aog < 0 {
		goto gp
	}
	jq = m.G1
	oL = 0
	aoh = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[350])))
	aoi = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[79])))
	aoj = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	aok = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[351])))
	cn = Fn6999(m, jq+739600, oL, aoh, oL, aoi, aoj, aok)
	a = m.M
	if cn == oL {
		goto gp
	}
	aol = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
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
	aom = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aon = m.G9
	aoo = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(aoo)+uint32(_consts[127])))
	if aom != aon {
		goto nY
	}
	aop = m.Env.PyDict_SetItem(m, w, Il, cn)
	a = m.M
	Im = aop
nZ:
	In = 0
	if In <= Im {
		goto n0
	}
	ac = w
	ad = In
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
	aoq = m.Env.PyObject_SetItem(m, w, Il, cn)
	a = m.M
	Im = aoq
	goto nZ
n0:
	Io = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Io {
		goto gq
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = Ip
	if Ip != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
gq:
	js = m.G1
	aor = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[352])))
	Iq = 0
	aos = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[79])))
	aot = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[1])))
	aou = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[353])))
	gX = Fn6999(m, js+739616, 1, aor, Iq, aos, aot, aou)
	a = m.M
	if gX == Iq {
		goto gr
	}
	aov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gX
	Ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ir
	aow = m.G1
	aox = *(*int32)(unsafe.Add(a, uint32(aow)+uint32(_consts[103])))
	fD = Fn7000(m, aox, b+52, -2147483647, Ir)
	a = m.M
	Is = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < Is {
		goto gs
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = It
	if It != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
gs:
	if fD == 0 {
		goto gr
	}
	aoy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aoz = m.G9
	aoA = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[354])))
	if aoy != aoz {
		goto n1
	}
	aoB = m.Env.PyDict_SetItem(m, w, Iu, fD)
	a = m.M
	Iv = aoB
n2:
	Iw = 0
	if Iw <= Iv {
		goto n3
	}
	ac = w
	ad = Iw
	ae = fD
	af = 957
	goto g
gt:
	NG = 0
	NH = NG
	NI = NF
	NJ = NG
	goto nU
gr:
	NF = 957
	goto gt
n1:
	aoC = m.Env.PyObject_SetItem(m, w, Iu, fD)
	a = m.M
	Iv = aoC
	goto n2
n3:
	Ix = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < Ix {
		goto gu
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = Iy
	if Iy != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
gu:
	jt = m.G1
	aoD = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[355])))
	Iz = 0
	aoE = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[79])))
	aoF = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	aoG = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[356])))
	gY = Fn6999(m, jt+739632, 1, aoD, Iz, aoE, aoF, aoG)
	a = m.M
	if gY == Iz {
		goto gv
	}
	aoH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gY
	IA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IA
	aoI = m.G1
	aoJ = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[103])))
	fE = Fn7000(m, aoJ, b+52, -2147483647, IA)
	a = m.M
	IB = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < IB {
		goto gw
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = IC
	if IC != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
gw:
	if fE == 0 {
		goto gv
	}
	aoK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aoL = m.G9
	aoM = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(aoM)+uint32(_consts[357])))
	if aoK != aoL {
		goto n4
	}
	aoN = m.Env.PyDict_SetItem(m, w, ID, fE)
	a = m.M
	IE = aoN
n5:
	IF = 0
	if IF <= IE {
		goto n6
	}
	ac = w
	ad = IF
	ae = fE
	af = 971
	goto g
gv:
	NF = 971
	goto gt
n4:
	aoO = m.Env.PyObject_SetItem(m, w, ID, fE)
	a = m.M
	IE = aoO
	goto n5
n6:
	IG = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < IG {
		goto gx
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = IH
	if IH != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
gx:
	oM = 0
	ju = m.G1
	aoP = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[358])))
	aoQ = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[79])))
	aoR = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[1])))
	aoS = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[359])))
	dN = Fn6999(m, ju+739648, oM, aoP, oM, aoQ, aoR, aoS)
	a = m.M
	if dN == 0 {
		kb = oM
		kc = 979
		goto R
	}
	aoT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	aoU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aoV = m.G9
	aoW = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[360])))
	if aoU != aoV {
		goto n7
	}
	aoX = m.Env.PyDict_SetItem(m, w, II, dN)
	a = m.M
	IJ = aoX
n8:
	IK = 0
	if IK <= IJ {
		goto n9
	}
	ac = w
	ad = IK
	ae = dN
	af = 979
	goto g
n7:
	aoY = m.Env.PyObject_SetItem(m, w, II, dN)
	a = m.M
	IJ = aoY
	goto n8
n9:
	IL = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < IL {
		goto gy
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = IM
	if IM != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
gy:
	IN = m.G1
	aoZ = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[4])))
	ao0 = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[344])))
	oN = 0
	ao1 = m.G8
	fF = Fn7001(m, ao1, ao0, aoZ, w, oN, oN)
	a = m.M
	if fF == 0 {
		kb = oN
		kc = 927
		goto R
	}
	ao2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	IO = 0
	IP = m.G1
	ao3 = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[1])))
	ao4 = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[344])))
	ao5 = m.Env.PyDict_SetItem(m, ao3, ao4, fF)
	a = m.M
	if IO <= ao5 {
		goto oa
	}
	pm = IO
	pn = w
	po = fF
	pp = 927
gz:
	M7 = 0
	bc = pm
	bd = pn
	be = M7
	bf = po
	bg = pp
	bh = M7
	goto p
gA:
	NE = 0
	i = Nx
	j = Ny
	k = Nz
	l = NA
	n = NB
	o = NE
	p = NE
	q = NC
	r = ND
	goto b
gB:
	pC = 0
	Nx = pC
	Ny = aK
	Nz = pC
	NA = z
	NB = F
	NC = Nw
	ND = pC
	goto gA
a2:
	Nv = 0
	i = Nv
	j = aK
	k = Nv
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
	Nu = 0
	i = pt
	j = aK
	k = Nu
	l = z
	n = F
	o = pu
	p = Nu
	q = pv
	r = pw
	goto b
S:
	Nt = 0
	pt = Nt
	pu = lM
	pv = lN
	pw = Nt
	goto a4
gC:
	Ns = 0
	i = Np
	j = aq
	k = Ns
	l = A
	n = C
	o = t
	p = Ns
	q = Nq
	r = Nr
	goto b
I:
	No = 0
	Np = No
	Nq = ka
	Nr = No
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
	D = Nk
	U = A
	V = C
	W = t
	X = Nl
	Y = Nm
	Z = Nn
	goto f
gF:
	Nk = Nh
	Nl = 0
	Nm = Ni
	Nn = Nj
	goto gE
gG:
	Np = Nf
	Nq = Ng
	Nr = 0
	goto gC
a5:
	Ne = 0
	S = aq
	T = Ne
	D = cr
	U = A
	V = C
	W = t
	X = Ne
	Y = 1020
	Z = pr
	goto f
a6:
	Nd = 0
	S = aq
	T = Nd
	D = cv
	U = A
	V = C
	W = t
	X = Nd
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
	as = Nc
	at = 1067
	au = 0
	goto h
gK:
	lL = 0
	av = M9
	aw = lL
	ax = lL
	ay = Na
	az = lL
	aA = Nb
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
	as = M8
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
	IQ = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < IQ {
		goto gN
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = IR
	if IR != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
gN:
	IS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < IS {
		goto gO
	}
	IT = IS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = IT
	if IT != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
gO:
	ao6 = m.G1
	ao7 = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[66])))
	gZ = Fn7002(m, ao7)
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
	IU = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < IU {
		goto gP
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = IV
	if IV != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
gP:
	IW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < IW {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = IW + 1
ob:
	F = Fn6996(m, aJ)
	a = m.M
	if F == 0 {
		pm = 0
		pn = aJ
		po = aJ
		pp = 983
		goto gz
	}
	IX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < IX {
		goto gQ
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = IY
	if IY != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
gQ:
	aK = Fn6997(m, 0, F)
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
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[361])))
	I1 = 0
	ao8 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[79])))
	z = Fn6998(m, aK, F, I0, I0, I1, ao8, I1)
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
	I2 = 0
	ao9 = m.G1
	apa = m.Env.PyDict_SetItemString(m, z, ao9+76538, aJ)
	a = m.M
	if !(I2 <= apa) {
		oQ = 0
		i = I2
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
	I3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < I3 {
		goto gR
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I4
	if I4 != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
gR:
	g0 = 984
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == 0 {
		Nw = g0
		goto gB
	}
	I5 = 0
	I6 = m.G1
	apb = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[81])))
	apc = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[362])))
	apd = m.Env.PyDict_SetItem(m, co, apb, apc)
	a = m.M
	if apd < I5 {
		px = I5
		py = g0
		goto a3
	}
	jv = m.G1
	ape = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[363])))
	apf = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[79])))
	apg = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	aph = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[364])))
	aT = Fn6999(m, jv+739664, 2, ape, 0, apf, apg, aph)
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
	api = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	apj = m.G1
	apk = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[309])))
	I7 = 0
	I8 = m.Env.PyObject_CallObject(m, apk, I7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+56)) = I8
	if I8 == I7 {
		px = aT
		py = g0
		goto a3
	}
	apl = m.G1
	apm = *(*int32)(unsafe.Add(a, uint32(apl)+uint32(_consts[66])))
	dO = Fn7002(m, apm)
	a = m.M
	if dO == 0 {
		px = aT
		py = 986
		goto a3
	}
	apn = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(apn)+uint32(_consts[300])))
	apo = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Ja = *(*int32)(unsafe.Add(a, uint32(apo)+72))
	if Ja == 0 {
		goto od
	}
	app = m.T0[Ja].(func(*base.Module, int32, int32) int32)(m, dO, I9)
	a = m.M
	g1 = app
oe:
	if g1 != 0 {
		goto of
	}
	pz = aT
	pA = 986
	pB = dO
	goto a2
od:
	apq = m.Env.PyObject_GetAttr(m, dO, I9)
	a = m.M
	g1 = apq
	goto oe
of:
	Jb = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Jb {
		goto gS
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Jc
	if Jc != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
gS:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Jd = Fn7000(m, g1, b+52, -2147483648, 0)
	a = m.M
	Je = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Je {
		goto gT
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = Jf
	if Jf != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
gT:
	if Jd == 0 {
		pz = aT
		pA = 986
		pB = 0
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = co
	apr = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	*(*int32)(unsafe.Add(a, uint32(apr)+8)) = Jd
	aps = m.G2
	*(*int32)(unsafe.Add(a, uint32(aT)+72)) = aps + 3745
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
	fG = Fn7003(m, aT)
	a = m.M
	if fG == 0 {
		Jg = 0
		pt = Jg
		pu = aT
		pv = g0
		pw = Jg
		goto a4
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Jh {
		goto gU
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Ji
	if Ji != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
gU:
	apt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	apu = m.G9
	apv = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[310])))
	if apt != apu {
		goto og
	}
	apw = m.Env.PyDict_SetItem(m, z, Jj, fG)
	a = m.M
	Jk = apw
oh:
	Jl = 0
	if Jl <= Jk {
		goto oi
	}
	oR = 0
	i = oR
	j = aK
	k = oR
	l = z
	n = F
	o = Jl
	p = fG
	q = g0
	r = oR
	goto b
og:
	apx = m.Env.PyObject_SetItem(m, z, Jj, fG)
	a = m.M
	Jk = apx
	goto oh
oi:
	Jm = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < Jm {
		goto gV
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = Jn
	if Jn != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
gV:
	oS = 0
	jx = m.G1
	apy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[365])))
	apz = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[79])))
	apA = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	apB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[366])))
	fH = Fn6999(m, jx+739680, 2, apy, oS, apz, apA, apB)
	a = m.M
	if fH == 0 {
		lM = oS
		lN = 999
		goto S
	}
	apC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	fI = Fn7003(m, fH)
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
	Jo = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < Jo {
		goto gW
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = Jp
	if Jp != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
gW:
	apD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	apE = m.G9
	apF = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(apF)+uint32(_consts[367])))
	if apD != apE {
		goto oj
	}
	apG = m.Env.PyDict_SetItem(m, z, Jq, fI)
	a = m.M
	Jr = apG
ok:
	if 0 <= Jr {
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
	apH = m.Env.PyObject_SetItem(m, z, Jq, fI)
	a = m.M
	Jr = apH
	goto ok
ol:
	Js = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < Js {
		goto gX
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = Jt
	if Jt != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
gX:
	jy = 1007
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		Nw = jy
		goto gB
	}
	Ju = m.G1
	apI = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[81])))
	apJ = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[124])))
	apK = m.Env.PyDict_SetItem(m, cp, apI, apJ)
	a = m.M
	if apK < 0 {
		lM = cp
		lN = jy
		goto S
	}
	jz = m.G1
	apL = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[368])))
	Jv = 0
	apM = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[79])))
	apN = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	apO = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[369])))
	dP = Fn6999(m, jz+739696, 2, apL, Jv, apM, apN, apO)
	a = m.M
	if dP == Jv {
		lM = cp
		lN = jy
		goto S
	}
	apP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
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
	fJ = Fn7003(m, dP)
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
	Jw = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Jw {
		goto gY
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Jx
	if Jx != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
gY:
	apQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	apR = m.G9
	apS = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[370])))
	if apQ != apR {
		goto om
	}
	apT = m.Env.PyDict_SetItem(m, z, Jy, fJ)
	a = m.M
	Jz = apT
on:
	if 0 <= Jz {
		goto oo
	}
	JA = 0
	pt = JA
	pu = fJ
	pv = jy
	pw = JA
	goto a4
om:
	apU = m.Env.PyObject_SetItem(m, z, Jy, fJ)
	a = m.M
	Jz = apU
	goto on
oo:
	JB = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < JB {
		goto gZ
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = JC
	if JC != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
gZ:
	oU = 0
	apV = m.G1
	apW = *(*int32)(unsafe.Add(a, uint32(apV)+uint32(_consts[361])))
	fK = Fn7001(m, aK, apW, F, z, oU, oU)
	a = m.M
	if fK == 0 {
		lM = oU
		lN = 983
		goto S
	}
	apX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	JD = m.G1
	apY = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[1])))
	apZ = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[361])))
	ap0 = m.Env.PyDict_SetItem(m, apY, apZ, fK)
	a = m.M
	if !(0 <= ap0) {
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
	JE = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < JE {
		goto g0
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = JF
	if JF != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
g0:
	JG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < JG {
		goto g1
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = JH
	if JH != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g1:
	JI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < JI {
		goto g2
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = JJ
	if JJ != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
g2:
	JK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < JK {
		goto g3
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = JL
	if JL != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g3:
	ap1 = m.G1
	ap2 = *(*int32)(unsafe.Add(a, uint32(ap1)+uint32(_consts[65])))
	g2 = Fn7002(m, ap2)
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
	JM = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < JM {
		goto g4
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = JN
	if JN != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
g4:
	JO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < JO {
		goto op
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = JO + 1
op:
	A = Fn6996(m, aL)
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
	JP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < JP {
		goto g5
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = JQ
	if JQ != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
g5:
	JR = 0
	C = Fn6997(m, JR, A)
	a = m.M
	if C == 0 {
		oV = 0
		md = oV
		me = aL
		mf = oV
		mg = A
		mh = JR
		mi = 1012
		mj = oV
		goto ad
	}
	JS = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[371])))
	JU = 0
	ap3 = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[79])))
	t = Fn6998(m, C, A, JT, JT, JU, ap3, JU)
	a = m.M
	if t == 0 {
		oW = 0
		Nx = oW
		Ny = aL
		Nz = oW
		NA = A
		NB = C
		NC = 1012
		ND = oW
		goto gA
	}
	if A == aL {
		goto oq
	}
	ap4 = m.G1
	ap5 = m.Env.PyDict_SetItemString(m, t, ap4+76538, aL)
	a = m.M
	if !(0 <= ap5) {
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
	JV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < JV {
		goto g6
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = JW
	if JW != 0 {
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
	JX = m.G1
	ap6 = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[223])))
	ap7 = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[60])))
	ap8 = m.Env.PyDict_SetItem(m, bK, ap6, ap7)
	a = m.M
	if ap8 < 0 {
		goto gD
	}
	JY = m.G1
	ap9 = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[81])))
	aqa = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[124])))
	aqb = m.Env.PyDict_SetItem(m, bK, ap9, aqa)
	a = m.M
	if aqb < 0 {
		goto gD
	}
	jD = m.G1
	JZ = 0
	aqc = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[372])))
	aqd = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[79])))
	aqe = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	aqf = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[373])))
	cq = Fn6999(m, jD+739712, JZ, aqc, JZ, aqd, aqe, aqf)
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
	aqg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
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
	aqh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aqi = m.G9
	aqj = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(aqj)+uint32(_consts[127])))
	if aqh != aqi {
		goto or
	}
	aqk = m.Env.PyDict_SetItem(m, t, J0, cq)
	a = m.M
	J1 = aqk
os:
	J2 = 0
	if J2 <= J1 {
		goto ot
	}
	Nh = cq
	Ni = 1013
	Nj = J2
	goto gF
or:
	aql = m.Env.PyObject_SetItem(m, t, J0, cq)
	a = m.M
	J1 = aql
	goto os
ot:
	J3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < J3 {
		goto g7
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = J4
	if J4 != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
g7:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		Nf = 0
		Ng = 1020
		goto gG
	}
	J5 = 0
	J6 = m.G1
	aqm = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[374])))
	aqn = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[224])))
	aqo = m.Env.PyDict_SetItem(m, cr, aqm, aqn)
	a = m.M
	if aqo < J5 {
		pr = J5
		goto a5
	}
	J7 = 0
	J8 = m.G1
	aqp = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[81])))
	aqq = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[220])))
	aqr = m.Env.PyDict_SetItem(m, cr, aqp, aqq)
	a = m.M
	if aqr < J7 {
		pr = J7
		goto a5
	}
	lF = 0
	jF = m.G1
	aqs = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[375])))
	aqt = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[79])))
	aqu = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	aqv = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[376])))
	cs = Fn6999(m, jF+739728, lF, aqs, lF, aqt, aqu, aqv)
	a = m.M
	if cs == lF {
		pr = lF
		goto a5
	}
	aqw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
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
	aqx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aqy = m.G9
	aqz = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[203])))
	if aqx != aqy {
		goto ou
	}
	aqA = m.Env.PyDict_SetItem(m, t, J9, cs)
	a = m.M
	Ka = aqA
ov:
	Kb = 0
	if Kb <= Ka {
		goto ow
	}
	Kc = 0
	i = Kb
	j = aq
	k = Kc
	l = A
	n = C
	o = t
	p = cs
	q = 1020
	r = Kc
	goto b
ou:
	aqB = m.Env.PyObject_SetItem(m, t, J9, cs)
	a = m.M
	Ka = aqB
	goto ov
ow:
	Kd = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < Kd {
		goto g8
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = Ke
	if Ke != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
g8:
	aqC = m.G1
	aqD = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[65])))
	dQ = Fn7002(m, aqD)
	a = m.M
	if dQ == 0 {
		ka = 1032
		goto I
	}
	aqE = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[203])))
	aqF = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	Kg = *(*int32)(unsafe.Add(a, uint32(aqF)+72))
	if Kg == 0 {
		goto ox
	}
	aqG = m.T0[Kg].(func(*base.Module, int32, int32) int32)(m, dQ, Kf)
	a = m.M
	ct = aqG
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
	aqH = m.Env.PyObject_GetAttr(m, dQ, Kf)
	a = m.M
	ct = aqH
	goto oy
oz:
	Kh = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < Kh {
		goto g9
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Ki
	if Ki != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
g9:
	aqI = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[377])))
	aqJ = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	Kk = *(*int32)(unsafe.Add(a, uint32(aqJ)+72))
	if Kk == 0 {
		goto oA
	}
	aqK = m.T0[Kk].(func(*base.Module, int32, int32) int32)(m, ct, Kj)
	a = m.M
	cu = aqK
oB:
	Kl = 1032
	if cu != 0 {
		goto oC
	}
	Nh = ct
	Ni = Kl
	Nj = 0
	goto gF
oA:
	aqL = m.Env.PyObject_GetAttr(m, ct, Kj)
	a = m.M
	cu = aqL
	goto oB
oC:
	Km = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < Km {
		goto ha
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = Kn
	if Kn != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ha:
	aqM = m.G1
	aqN = *(*int32)(unsafe.Add(a, uint32(aqM)+uint32(_consts[203])))
	Ko = m.Env.PyObject_GetItem(m, t, aqN)
	a = m.M
	if Ko != 0 {
		dR = Ko
		goto hb
	}
	aqO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aqP = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[203])))
	Kp = Fn7002(m, aqP)
	a = m.M
	if Kp != 0 {
		dR = Kp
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
	aqQ = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(aqQ)+uint32(_consts[377])))
	aqR = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	Kr = *(*int32)(unsafe.Add(a, uint32(aqR)+76))
	if Kr == 0 {
		goto oD
	}
	aqS = m.T0[Kr].(func(*base.Module, int32, int32, int32) int32)(m, dR, Kq, cu)
	a = m.M
	Ks = aqS
oE:
	Kt = 0
	if Kt <= Ks {
		goto oF
	}
	Nk = dR
	Nl = cu
	Nm = Kl
	Nn = Kt
	goto gE
oD:
	aqT = m.Env.PyObject_SetAttr(m, dR, Kq, cu)
	a = m.M
	Ks = aqT
	goto oE
oF:
	Ku = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < Ku {
		goto hc
	}
	Kv = Ku + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = Kv
	if Kv != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
hc:
	Kw = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Kw {
		goto hd
	}
	Kx = Kw + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Kx
	if Kx != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
hd:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		Nf = 0
		Ng = 1034
		goto gG
	}
	Ky = 0
	Kz = m.G1
	aqU = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[223])))
	aqV = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[224])))
	aqW = m.Env.PyDict_SetItem(m, cv, aqU, aqV)
	a = m.M
	if aqW < Ky {
		pq = Ky
		goto a6
	}
	KA = 0
	KB = m.G1
	aqX = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[81])))
	aqY = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[60])))
	aqZ = m.Env.PyDict_SetItem(m, cv, aqX, aqY)
	a = m.M
	if aqZ < KA {
		pq = KA
		goto a6
	}
	lG = 0
	jH = m.G1
	aq0 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[378])))
	aq1 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[79])))
	aq2 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	aq3 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[379])))
	cw = Fn6999(m, jH+739744, lG, aq0, lG, aq1, aq2, aq3)
	a = m.M
	if cw == lG {
		pq = lG
		goto a6
	}
	aq4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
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
	aq5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aq6 = m.G9
	aq7 = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(aq7)+uint32(_consts[227])))
	if aq5 != aq6 {
		goto oG
	}
	aq8 = m.Env.PyDict_SetItem(m, t, KC, cw)
	a = m.M
	KD = aq8
oH:
	KE = 0
	if KE <= KD {
		goto oI
	}
	KF = 0
	i = KE
	j = aq
	k = KF
	l = A
	n = C
	o = t
	p = cw
	q = 1034
	r = KF
	goto b
oG:
	aq9 = m.Env.PyObject_SetItem(m, t, KC, cw)
	a = m.M
	KD = aq9
	goto oH
oI:
	KG = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < KG {
		goto he
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = KH
	if KH != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
he:
	jJ = m.G1
	o0 = 0
	ara = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[380])))
	arb = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[79])))
	arc = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	ard = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[381])))
	fL = Fn6999(m, jJ+739760, o0, ara, o0, arb, arc, ard)
	a = m.M
	if fL == o0 {
		goto gH
	}
	are = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	arf = m.Env.PyList_Append(m, aq, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fL
	KI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KI
	arg = m.G1
	arh = *(*int32)(unsafe.Add(a, uint32(arg)+uint32(_consts[88])))
	fM = Fn7000(m, arh, b+52, -2147483647, KI)
	a = m.M
	KJ = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < KJ {
		goto hf
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = KK
	if KK != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
hf:
	if fM == 0 {
		goto gH
	}
	ari = *(*int32)(unsafe.Add(a, uint32(t)+4))
	arj = m.G9
	ark = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(ark)+uint32(_consts[261])))
	if ari != arj {
		goto oJ
	}
	arl = m.Env.PyDict_SetItem(m, t, KL, fM)
	a = m.M
	KM = arl
oK:
	if 0 <= KM {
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
	arm = m.Env.PyObject_SetItem(m, t, KL, fM)
	a = m.M
	KM = arm
	goto oK
oL:
	KN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < KN {
		goto hg
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = KO
	if KO != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
hg:
	jK = m.G1
	arn = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[382])))
	KP = 0
	aro = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[79])))
	arp = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	arq = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[383])))
	g3 = Fn6999(m, jK+739776, 1, arn, KP, aro, arp, arq)
	a = m.M
	if g3 == KP {
		goto gI
	}
	arr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g3
	KQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KQ
	ars = m.G1
	art = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[103])))
	fN = Fn7000(m, art, b+52, -2147483647, KQ)
	a = m.M
	KR = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < KR {
		goto hh
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = KS
	if KS != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
hh:
	if fN == 0 {
		goto gI
	}
	aru = *(*int32)(unsafe.Add(a, uint32(t)+4))
	arv = m.G9
	arw = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(arw)+uint32(_consts[384])))
	if aru != arv {
		goto oM
	}
	arx = m.Env.PyDict_SetItem(m, t, KT, fN)
	a = m.M
	KU = arx
oN:
	if 0 <= KU {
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
	ary = m.Env.PyObject_SetItem(m, t, KT, fN)
	a = m.M
	KU = ary
	goto oN
oO:
	KV = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < KV {
		goto hi
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = KW
	if KW != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
hi:
	arz = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(arz)+uint32(_consts[371])))
	KX = 0
	dS = Fn7001(m, C, arA, A, t, KX, KX)
	a = m.M
	if dS == 0 {
		ka = 1012
		goto I
	}
	arB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	Fn7006(m, aq, dS)
	a = m.M
	KY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < KY {
		goto hj
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = KZ
	if KZ != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
hj:
	K0 = m.G1
	arC = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[1])))
	arD = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[371])))
	arE = m.Env.PyDict_SetItem(m, arC, arD, dS)
	a = m.M
	if !(0 <= arE) {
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
	K1 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < K1 {
		goto hk
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = K2
	if K2 != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
hk:
	K3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K3 {
		goto hl
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = K4
	if K4 != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
hl:
	K5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K5 {
		goto hm
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = K6
	if K6 != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
hm:
	K7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K7 {
		goto hn
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = K8
	if K8 != 0 {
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
	K9 = 0
	La = m.G1
	arF = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[385])))
	arG = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[82])))
	arH = m.Env.PyDict_SetItem(m, bL, arF, arG)
	a = m.M
	if arH < K9 {
		Nc = K9
		goto gJ
	}
	Lb = 0
	Lc = m.G1
	arI = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[81])))
	arJ = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[65])))
	arK = m.Env.PyDict_SetItem(m, bL, arI, arJ)
	a = m.M
	if arK < Lb {
		Nc = Lb
		goto gJ
	}
	o3 = 0
	jL = m.G1
	arL = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[69])))
	arM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[79])))
	arN = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	arO = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[386])))
	dT = Fn6999(m, jL+739792, o3, arL, o3, arM, arN, arO)
	a = m.M
	if dT == 0 {
		ar = bL
		as = o3
		at = 1067
		au = 0
		goto h
	}
	arP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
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
	Ld = 0
	Le = m.G1
	arQ = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[1])))
	arR = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[69])))
	arS = m.Env.PyDict_SetItem(m, arQ, arR, dT)
	a = m.M
	if !(Ld <= arS) {
		M9 = Ld
		Na = dT
		Nb = 1067
		goto gK
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Lf {
		goto ho
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Lg
	if Lg != 0 {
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
	Lh = m.G1
	arT = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[81])))
	arU = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[233])))
	arV = m.Env.PyDict_SetItem(m, dU, arT, arU)
	a = m.M
	if arV < 0 {
		goto gL
	}
	jN = m.G1
	o4 = 0
	arW = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[70])))
	arX = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[79])))
	arY = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	arZ = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[387])))
	dV = Fn6999(m, jN+739808, o4, arW, o4, arX, arY, arZ)
	a = m.M
	if dV == o4 {
		goto gL
	}
	ar0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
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
	Li = 0
	Lj = m.G1
	ar1 = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[1])))
	ar2 = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[70])))
	ar3 = m.Env.PyDict_SetItem(m, ar1, ar2, dV)
	a = m.M
	if !(Li <= ar3) {
		cF = Li
		cG = dV
		cH = 1076
		cI = 0
		goto x
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Lk {
		goto hp
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = Ll
	if Ll != 0 {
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
	Lm = 0
	Ln = m.G1
	ar4 = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[385])))
	ar5 = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[82])))
	ar6 = m.Env.PyDict_SetItem(m, bM, ar4, ar5)
	a = m.M
	if ar6 < Lm {
		M8 = Lm
		goto gM
	}
	Lo = 0
	Lp = m.G1
	ar7 = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[81])))
	ar8 = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[247])))
	ar9 = m.Env.PyDict_SetItem(m, bM, ar7, ar8)
	a = m.M
	if ar9 < Lo {
		M8 = Lo
		goto gM
	}
	o5 = 0
	jP = m.G1
	asa = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[73])))
	asb = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[79])))
	asc = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	asd = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[388])))
	dW = Fn6999(m, jP+739824, o5, asa, o5, asb, asc, asd)
	a = m.M
	if dW == 0 {
		ar = bM
		as = o5
		at = 1084
		au = 0
		goto h
	}
	ase = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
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
	Lq = 0
	Lr = m.G1
	asf = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[1])))
	asg = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[73])))
	ash = m.Env.PyDict_SetItem(m, asf, asg, dW)
	a = m.M
	if !(Lq <= ash) {
		M9 = Lq
		Na = dW
		Nb = 1084
		goto gK
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Ls {
		goto hq
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Lt
	if Lt != 0 {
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
	Lu = m.G1
	asi = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[385])))
	asj = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[82])))
	ask = m.Env.PyDict_SetItem(m, cx, asi, asj)
	a = m.M
	if ask < 0 {
		goto a7
	}
	Lv = m.G1
	asl = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[81])))
	asm = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[82])))
	asn = m.Env.PyDict_SetItem(m, cx, asl, asm)
	a = m.M
	if asn < 0 {
		goto a7
	}
	jR = m.G1
	o6 = 0
	aso = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[76])))
	asp = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[79])))
	asq = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	asr = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[389])))
	dX = Fn6999(m, jR+739840, o6, aso, o6, asp, asq, asr)
	a = m.M
	if dX == o6 {
		goto a7
	}
	ass = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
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
	Lw = 0
	Lx = m.G1
	ast = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[1])))
	asu = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[76])))
	asv = m.Env.PyDict_SetItem(m, ast, asu, dX)
	a = m.M
	if !(Lw <= asv) {
		cF = Lw
		cG = dX
		cH = 1094
		cI = 0
		goto x
	}
	Ly = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Ly {
		goto hr
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = Lz
	if Lz != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
hr:
	asw = m.G1
	asx = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[16])))
	dY = Fn7002(m, asx)
	a = m.M
	if dY == 0 {
		e = 1104
		f = 1
		goto a
	}
	asy = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(asy)+uint32(_consts[390])))
	asz = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	LB = *(*int32)(unsafe.Add(a, uint32(asz)+72))
	if LB == 0 {
		goto oP
	}
	asA = m.T0[LB].(func(*base.Module, int32, int32) int32)(m, dY, LA)
	a = m.M
	br = asA
oQ:
	if br != 0 {
		goto oR
	}
	bT = 0
	bU = dY
	bV = 1104
	goto q
oP:
	asB = m.Env.PyObject_GetAttr(m, dY, LA)
	a = m.M
	br = asB
	goto oQ
oR:
	LC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < LC {
		goto hs
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = LD
	if LD != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
hs:
	asC = m.G1
	asD = *(*int32)(unsafe.Add(a, uint32(asC)+uint32(_consts[56])))
	cy = Fn7002(m, asD)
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
	asE = m.G1
	asF = *(*int32)(unsafe.Add(a, uint32(asE)+uint32(_consts[18])))
	dZ = Fn7002(m, asF)
	a = m.M
	if dZ == 0 {
		fT = 0
		fU = cy
		fV = br
		fW = 1106
		goto y
	}
	asG = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[391])))
	asH = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	LF = *(*int32)(unsafe.Add(a, uint32(asH)+72))
	if LF == 0 {
		goto oT
	}
	asI = m.T0[LF].(func(*base.Module, int32, int32) int32)(m, dZ, LE)
	a = m.M
	g4 = asI
oU:
	if g4 != 0 {
		goto oV
	}
	LG = 0
	L = dZ
	N = LG
	O = LG
	P = cy
	Q = br
	R = 1106
	goto e
oT:
	asJ = m.Env.PyObject_GetAttr(m, dZ, LE)
	a = m.M
	g4 = asJ
	goto oU
oV:
	LH = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < LH {
		goto hu
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = LI
	if LI != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
hu:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o7
	asK = m.G1
	asL = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = asL
	g5 = Fn7000(m, g4, b+52, -2147483647, o7)
	a = m.M
	LJ = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < LJ {
		goto hv
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = LK
	if LK != 0 {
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
	LL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LL
	asM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(asM)+uint32(_consts[392])))
	if fO != 0 {
		goto oW
	}
	LV = g5
	LW = cy
	LX = br
oX:
	o9 = 0
	hf = o9
	hg = LV
	hh = o9
	hi = o9
	hj = LW
	hk = LX
	hl = 1104
	hm = LL
	goto K
oY:
	LY = 0
	LZ = m.G1
	asN = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[1])))
	asO = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[393])))
	asP = m.Env.PyDict_SetItem(m, asN, asO, g6)
	a = m.M
	if LY <= asP {
		goto oZ
	}
	cF = LY
	cG = g6
	cH = 1104
	cI = 0
	goto x
oW:
	LM = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < LM {
		goto o0
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = LM + 1
o0:
	g6 = m.Env.PyObject_Vectorcall(m, br, b+52, int32(-2147483647), fO)
	a = m.M
	LN = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < LN {
		goto hw
	}
	LO = LN + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = LO
	if LO != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
hw:
	LP = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < LP {
		goto hx
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = LQ
	if LQ != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
hx:
	LR = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < LR {
		goto hy
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = LS
	if LS != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
hy:
	LT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < LT {
		goto hz
	}
	LU = LT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = LU
	if LU != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
hz:
	if g6 != 0 {
		goto oY
	}
	o8 = 0
	LV = o8
	LW = o8
	LX = o8
	goto oX
oZ:
	L0 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < L0 {
		goto hA
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = L3
	if L3 != 0 {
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
	L5 = 0
	L7 = m.G1
	asQ = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[81])))
	asR = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[170])))
	asS = m.Env.PyDict_SetItem(m, cz, asQ, asR)
	a = m.M
	if !(L5 <= asS) {
		ar = cz
		as = L5
		at = 1113
		au = 0
		goto h
	}
	pa = 0
	jT = m.G1
	asT = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[71])))
	asU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[79])))
	asV = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
	asW = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[394])))
	d0 = Fn6999(m, jT+739856, pa, asT, pa, asU, asV, asW)
	a = m.M
	if d0 == 0 {
		ar = cz
		as = pa
		at = 1113
		au = 0
		goto h
	}
	asX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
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
	Ma = 0
	Mb = m.G1
	asY = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[1])))
	asZ = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[71])))
	as0 = m.Env.PyDict_SetItem(m, asY, asZ, d0)
	a = m.M
	if !(Ma <= as0) {
		pj = Ma
		pk = d0
		pl = 1113
		goto ht
	}
	Mc = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Mc {
		goto hB
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Md
	if Md != 0 {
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
	Me = m.G1
	as1 = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[385])))
	as2 = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[82])))
	as3 = m.Env.PyDict_SetItem(m, cA, as1, as2)
	a = m.M
	if as3 < 0 {
		goto bi
	}
	Mf = m.G1
	as4 = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[81])))
	as5 = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[266])))
	as6 = m.Env.PyDict_SetItem(m, cA, as4, as5)
	a = m.M
	if as6 < 0 {
		goto bi
	}
	jV = m.G1
	pb = 0
	as7 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[72])))
	as8 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[79])))
	as9 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[1])))
	ata = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[395])))
	d1 = Fn6999(m, jV+739872, pb, as7, pb, as8, as9, ata)
	a = m.M
	if d1 == pb {
		goto bi
	}
	atb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d1)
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
	Mg = 0
	Mh = m.G1
	atc = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[1])))
	atd = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[72])))
	ate = m.Env.PyDict_SetItem(m, atc, atd, d1)
	a = m.M
	if Mg <= ate {
		goto o1
	}
	cF = Mg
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
	Mi = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Mi {
		goto hC
	}
	Mj = Mi + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Mj
	if Mj != 0 {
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
	Mk = 0
	Ml = m.G1
	atf = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[385])))
	atg = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[82])))
	ath = m.Env.PyDict_SetItem(m, bN, atf, atg)
	a = m.M
	if ath < Mk {
		M6 = Mk
		goto hD
	}
	Mm = 0
	Mn = m.G1
	ati = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[81])))
	atj = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[278])))
	atk = m.Env.PyDict_SetItem(m, bN, ati, atj)
	a = m.M
	if atk < Mm {
		M6 = Mm
		goto hD
	}
	pc = 0
	jX = m.G1
	atl = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[75])))
	atm = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[79])))
	atn = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	ato = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[396])))
	d2 = Fn6999(m, jX+739888, pc, atl, pc, atm, atn, ato)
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
	as = M6
	at = 1137
	au = 0
	goto h
o2:
	atp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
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
	Mo = 0
	Mp = m.G1
	atq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[1])))
	atr = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[75])))
	ats = m.Env.PyDict_SetItem(m, atq, atr, d2)
	a = m.M
	if !(Mo <= ats) {
		pj = Mo
		pk = d2
		pl = 1137
		goto ht
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Mq {
		goto hE
	}
	Mr = Mq + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Mr
	if Mr != 0 {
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
	Ms = m.G1
	att = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[81])))
	atu = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[397])))
	atv = m.Env.PyDict_SetItem(m, d3, att, atu)
	a = m.M
	if atv < 0 {
		goto hF
	}
	jZ = m.G1
	pd = 0
	atw = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[74])))
	atx = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[79])))
	aty = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	atz = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[398])))
	d4 = Fn6999(m, jZ+739904, pd, atw, pd, atx, aty, atz)
	a = m.M
	if d4 == pd {
		goto hF
	}
	atA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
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
	Mt = 0
	Mu = m.G1
	atB = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[1])))
	atC = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[74])))
	atD = m.Env.PyDict_SetItem(m, atB, atC, d4)
	a = m.M
	if Mt <= atD {
		goto o3
	}
	cF = Mt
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
	Mv = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Mv {
		goto hG
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Mw
	if Mw != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
hG:
	pe = 0
	j1 = m.G1
	atE = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[399])))
	atF = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[79])))
	atG = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	atH = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[400])))
	fP = Fn6999(m, j1+739920, pe, atE, pe, atF, atG, atH)
	a = m.M
	if fP == 0 {
		e = 1164
		f = 1
		goto a
	}
	atI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	Mx = m.G1
	atJ = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[1])))
	atK = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[399])))
	atL = m.Env.PyDict_SetItem(m, atJ, atK, fP)
	a = m.M
	if !(0 <= atL) {
		cF = pe
		cG = fP
		cH = 1164
		cI = 0
		goto x
	}
	My = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < My {
		goto hH
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = Mz
	if Mz != 0 {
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
	MA = 0
	MB = m.G1
	atM = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[89])))
	atN = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[67])))
	atO = m.Env.PyDict_SetItem(m, bO, atM, atN)
	a = m.M
	if atO < MA {
		M5 = MA
		goto hI
	}
	MC = 0
	MD = m.G1
	atP = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[81])))
	atQ = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[220])))
	atR = m.Env.PyDict_SetItem(m, bO, atP, atQ)
	a = m.M
	if atR < MC {
		M5 = MC
		goto hI
	}
	pf = 0
	j2 = m.G1
	atS = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[401])))
	atT = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[79])))
	atU = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[1])))
	atV = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[402])))
	d5 = Fn6999(m, j2+739936, pf, atS, pf, atT, atU, atV)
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
	as = M5
	at = 1168
	au = 0
	goto h
o4:
	atW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d5)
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
	ME = 0
	MF = m.G1
	atX = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[1])))
	atY = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[401])))
	atZ = m.Env.PyDict_SetItem(m, atX, atY, d5)
	a = m.M
	if !(ME <= atZ) {
		pg = 0
		bc = ME
		bd = pg
		be = pg
		bf = d5
		bg = 1168
		bh = pg
		goto p
	}
	MG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < MG {
		goto hJ
	}
	MH = MG + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = MH
	if MH != 0 {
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
	MI = m.G1
	at0 = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[89])))
	at1 = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[67])))
	at2 = m.Env.PyDict_SetItem(m, cB, at0, at1)
	a = m.M
	if at2 < 0 {
		goto bn
	}
	MJ = m.G1
	at3 = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[81])))
	at4 = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[82])))
	at5 = m.Env.PyDict_SetItem(m, cB, at3, at4)
	a = m.M
	if at5 < 0 {
		goto bn
	}
	j4 = m.G1
	ph = 0
	at6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[403])))
	at7 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[79])))
	at8 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	at9 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[404])))
	d6 = Fn6999(m, j4+739952, ph, at6, ph, at7, at8, at9)
	a = m.M
	if d6 == ph {
		goto bn
	}
	aua = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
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
	MK = 0
	ML = m.G1
	aub = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[1])))
	auc = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[403])))
	aud = m.Env.PyDict_SetItem(m, aub, auc, d6)
	a = m.M
	if MK <= aud {
		goto o5
	}
	cF = MK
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
	MM = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < MM {
		goto hK
	}
	MN = MM + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = MN
	if MN != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
hK:
	pi = 0
	j6 = m.G1
	aue = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[405])))
	auf = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[79])))
	aug = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	auh = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[406])))
	fQ = Fn6999(m, j6+739968, pi, aue, pi, auf, aug, auh)
	a = m.M
	if fQ == 0 {
		e = 1200
		f = 1
		goto a
	}
	aui = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fQ)
	a = m.M
	MO = m.G1
	auj = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[1])))
	auk = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[405])))
	aul = m.Env.PyDict_SetItem(m, auj, auk, fQ)
	a = m.M
	if !(0 <= aul) {
		cF = pi
		cG = fQ
		cH = 1200
		cI = 0
		goto x
	}
	MP = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < MP {
		goto hL
	}
	MQ = MP + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = MQ
	if MQ != 0 {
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
	MR = 0
	MS = m.G1
	aum = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[407])))
	aun = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[408])))
	auo = m.Env.PyDict_SetItem(m, bm, aum, aun)
	a = m.M
	if auo < MR {
		j7 = MR
		goto J
	}
	MT = 0
	MU = m.G1
	aup = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[409])))
	auq = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[410])))
	aur = m.Env.PyDict_SetItem(m, bm, aup, auq)
	a = m.M
	if aur < MT {
		j7 = MT
		goto J
	}
	MV = 0
	MW = m.G1
	aus = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[411])))
	aut = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[412])))
	auu = m.Env.PyDict_SetItem(m, bm, aus, aut)
	a = m.M
	if auu < MV {
		j7 = MV
		goto J
	}
	MX = 0
	MY = m.G1
	auv = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[413])))
	auw = *(*int32)(unsafe.Add(a, uint32(MY)+uint32(_consts[414])))
	aux = m.Env.PyDict_SetItem(m, bm, auv, auw)
	a = m.M
	if aux < MX {
		j7 = MX
		goto J
	}
	MZ = 0
	M0 = m.G1
	auy = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[415])))
	auz = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[416])))
	auA = m.Env.PyDict_SetItem(m, bm, auy, auz)
	a = m.M
	if auA < MZ {
		j7 = MZ
		goto J
	}
	M1 = 0
	M2 = m.G1
	auB = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[1])))
	auC = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[417])))
	auD = m.Env.PyDict_SetItem(m, auB, auC, bm)
	a = m.M
	if M1 <= auD {
		goto o6
	}
	ar = bm
	as = M1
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
	M3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < M3 {
		goto v
	}
	M4 = M3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = M4
	if M4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto v
hQ:
	auL = m.Env.PyErr_Occurred(m)
	a = m.M
	if auL != 0 {
		goto v
	}
	auM = m.G1
	auN = m.G3
	auO = *(*int32)(unsafe.Add(a, uint32(auN)))
	m.Env.PyErr_SetString(m, auO, auM+67183)
	a = m.M
	goto v
hS:
	Qf = 0
	goto hT
}
func Fn9185(m *base.Module) int32 {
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
	an = Fn9197(m, b+224, b+228, bp, bq, br, c)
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
	ao = Fn9197(m, b+220, b+228, bu, bv, bw, c)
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
	ap = Fn9197(m, b+216, b+228, bz, bA, bB, c)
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
	aq = Fn9197(m, b+212, b+228, bE, bF, bG, c)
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
	ar = Fn9197(m, b+208, b+228, bK, bL, bM, c)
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
	as = Fn9197(m, b+204, b+228, bQ, bR, bS, c)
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
	at = Fn9197(m, b+200, b+228, bV, bW, bX, c)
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
	au = Fn9197(m, b+196, b+228, b0, b1, b2, c)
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
	av = Fn9197(m, b+192, b+228, b6, b7, b8, c)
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
	aw = Fn9197(m, b+188, b+228, cc, cd, ce, c)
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
	ax = Fn9197(m, b+184, b+228, ci, cj, ck, c)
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
	ay = Fn9197(m, b+180, b+228, co, cp, cq, c)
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
	az = Fn9197(m, b+176, b+228, cu, cv, cw, c)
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
	aA = Fn9197(m, b+172, b+228, cA, cB, cC, c)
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
	aB = Fn9197(m, b+168, b+228, cG, cH, cI, c)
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
	aC = Fn9197(m, b+164, b+228, cM, cN, cO, c)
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
	aD = Fn9197(m, b+160, b+228, cR, cS, cT, c)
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
	aE = Fn9197(m, b+156, b+228, cW, cX, cY, c)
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
	aF = Fn9197(m, b+152, b+228, c2, c3, c4, c)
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
	aG = Fn9197(m, b+148, b+228, c7, c8, c9, c)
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
	aH = Fn9197(m, b+144, b+228, dc, dd, de, c)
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
	aI = Fn9197(m, b+140, b+228, dh, di, dj, c)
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
	aJ = Fn9197(m, b+136, b+228, dm, dn, do, c)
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
	aK = Fn9197(m, b+132, b+228, ds, dt, du, c)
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
	aL = Fn9197(m, b+128, b+228, dy, dz, dA, c)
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
	aM = Fn9197(m, b+124, b+228, dE, dF, dG, c)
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
	aN = Fn9197(m, b+120, b+228, dK, dL, dM, c)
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
	aO = Fn9197(m, b+116, b+228, dQ, dR, dS, c)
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
	aP = Fn9197(m, b+112, b+228, dW, dX, dY, c)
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
	aQ = Fn9197(m, b+108, b+228, d2, d3, d4, c)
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
	aR = Fn9197(m, b+104, b+228, d8, d9, ea, c)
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
	aS = Fn9197(m, b+100, b+228, ee, ef, eg, c)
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
	aT = Fn9197(m, b+96, b+228, ej, ek, el, c)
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
	aU = Fn9197(m, b+92, b+228, eo, ep, eq, c)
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
	aV = Fn9197(m, b+88, b+228, et, eu, ev, c)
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
	aW = Fn9197(m, b+84, b+228, ey, ez, eA, c)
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
	aX = Fn9197(m, b+80, b+228, eD, eE, eF, c)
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
	aY = Fn9197(m, b+76, b+228, eI, eJ, eK, c)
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
	aZ = Fn9197(m, b+72, b+228, eN, eO, eP, c)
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
	a0 = Fn9197(m, b+68, b+228, eS, eT, eU, c)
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
	a1 = Fn9197(m, b+64, b+228, eX, eY, eZ, c)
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
	a2 = Fn9197(m, b+60, b+228, e4, e5, e6, c)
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
	a3 = Fn9197(m, b+56, b+228, fa, fb, fc, c)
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
	a4 = Fn9197(m, b+52, b+228, fg, fh, fi, c)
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
	a5 = Fn9197(m, b+48, b+228, fm, fn, fo, c)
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
	a6 = Fn9197(m, b+44, b+228, fs, ft, fu, c)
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
	a7 = Fn9197(m, b+40, b+228, fy, fz, fA, c)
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
	a8 = Fn9197(m, b+36, b+228, fE, fF, fG, c)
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
	a9 = Fn9197(m, b+32, b+228, fK, fL, fM, c)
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
	ba = Fn9197(m, b+28, b+228, fQ, fR, fS, c)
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
	bb = Fn9197(m, b+24, b+228, fW, fX, fY, c)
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
	bc = Fn9197(m, b+20, b+228, f2, f3, f4, c)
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
	bd = Fn9197(m, b+16, b+228, f7, f8, f9, c)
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
	be = Fn9197(m, b+12, b+228, gc, gd, ge, c)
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
	bf = Fn9197(m, b+8, b+228, gh, gi, gj, c)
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
	bg = Fn9197(m, b+4, b+228, gm, gn, gp, c)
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
