//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p12"
	"unsafe"
)

func Fn925(m *base.Module, l0 int32) int32 {
	a := m.M
	var QX, b, QY, ot, QZ, Q0, Q1, ou, ov, j8, gD, ow, ox, oy, oz, oA int32
	var oB, lx, Q2, Q3, Q4, Q5, ly, oC, lz, oD, Q6, lA, Q7, lB, Q8, oE int32
	var lC, oF, oG, lD, oH, oI, lE, bY, hY, oJ, oK, lF, Q9, Ra, gE, j9 int32
	var fJ, Rb, Rc, oL, oM, Rd, oN, oO, lG, hZ, Re, Rf, lH, ka, lI, lJ int32
	var kb, kc, lK, lL, kd, lM, Rg, Rh, oP, oQ, ke, Ri, kf, oR, oS, Rj int32
	var oT, oU, lN, kg, oV, Rk, oW, oX, lO, oY, oZ, o0, o1, o2, o3, lP int32
	var kh, Rl, Rm, Rn, o4, Ro, o5, Rp, h0, h1, o6, o7, o8, o9, pa, Rq int32
	var pb, Rr, Rs, Rt, pc, h2, pd, pe, pf, pg, Ru, Rv, ph, Rw, Rx, lQ int32
	var pi, Ry, pj, Rz, RA, RB, pk, lR, RC, RD, RE, RF, lS, pl, pm, RG int32
	var RH, pn, po, RI, RJ, pp, RK, pq, RL, pr, RM, ps, RN, pt, RO, pu int32
	var RP, pv, RQ, pw, RR, px, RS, py, RT, pz, RU, pA, RV, pB, RW, pC int32
	var RX, pD, RY, ki, RZ, R0, gF, pE, pF, R1, R2, R3, ej, pG, pH, lT int32
	var R4, R5, gG, pI, pJ, R6, R7, R8, pK, pL, pM, R9, Sa, fK, pN, Sb int32
	var pO, gH, pP, Sc, Sd, Se, pQ, pR, pS, pT, pU, Sf, Sg, fL, pV, Sh int32
	var pW, gI, pX, Si, Sj, Sk, pY, pZ, p0, p1, lU, Sl, p2, bx, kj, p3 int32
	var p4, p5, eY, p6, gJ, p7, Sm, Sn, So, p8, p9, gK, qa, Sp, Sq, Sr int32
	var qb, qc, gL, qd, Ss, St, Su, qe, qf, gM, qg, Sv, Sw, Sx, qh, qi int32
	var qj, qk, ql, Sy, Sz, fM, qm, SA, qn, gN, qo, SB, SC, SD, qp, qq int32
	var qr, qs, qt, SE, SF, fN, qu, SG, qv, gO, qw, SH, SI, SJ, qx, qy int32
	var qz, qA, kk, SK, gP, lV, lW, qB, gQ, SL, SM, SN, qC, qD, qE, qF int32
	var qG, qH, SO, SP, fO, qI, SQ, qJ, gR, qK, SR, SS, ST, qL, qM, qN int32
	var qO, bL, SU, SV, SW, SX, SY, SZ, S0, S1, S2, S3, S4, gS, bZ, S5 int32
	var S6, S7, S8, S9, Ta, Tb, Tc, Td, Te, lX, qP, gT, Tf, Tg, Th, qQ int32
	var qR, qS, qT, qU, qV, Ti, Tj, fP, qW, Tk, qX, gU, qY, Tl, Tm, Tn int32
	var qZ, q0, q1, q2, lY, To, Tp, Tq, dH, q3, q4, kl, q5, gV, q6, Tr int32
	var Ts, Tt, q7, q8, gW, q9, Tu, Tv, Tw, ra, rb, rc, rd, ek, Tx, Ty int32
	var Tz, TA, gX, eZ, TB, TC, TD, lZ, re, gY, TE, TF, TG, rf, rg, rh int32
	var ri, rj, rk, TH, TI, fQ, rl, TJ, rm, gZ, rn, TK, TL, TM, ro, rp int32
	var rq, rr, l1, TN, TO, TP, dI, rs, rt, km, ru, g0, rv, TQ, TR, TS int32
	var rw, rx, g1, ry, TT, TU, TV, rz, rA, rB, rC, cv, TW, TX, TY, TZ int32
	var g2, cS, T0, T1, T2, l2, rD, g3, T3, T4, T5, rE, rF, rG, rH, rI int32
	var e0, T6, T7, T8, T9, Ua, Ub, g4, fR, Uc, Ud, Ue, Uf, Ug, l3, rJ int32
	var g5, Uh, Ui, Uj, rK, rL, rM, rN, rO, kn, Uk, Ul, Um, Un, cb, l4 int32
	var rP, rQ, g6, rR, g7, rS, Uo, Up, Uq, rT, rU, g8, rV, Ur, Us, Ut int32
	var rW, rX, g9, rY, Uu, Uv, Uw, rZ, r0, r1, r2, r3, Ux, Uy, dJ, Uz int32
	var UA, UB, UC, r4, r5, r6, r7, r8, r9, UD, UE, fS, sa, UF, sb, ha int32
	var sc, UG, UH, UI, sd, se, sf, sg, sh, UJ, UK, fT, si, UL, sj, hb int32
	var sk, UM, UN, UO, sl, sm, sn, so, sp, l5, UP, UQ, UR, US, l6, l7 int32
	var UT, UU, UV, UW, UX, UY, cw, e1, fU, UZ, U0, e2, sq, U1, U2, sr int32
	var U3, U4, U5, dK, ss, st, U6, U7, fV, ko, U8, U9, hc, ay, hd, aG int32
	var su, sv, sw, sx, he, kp, sy, sz, sA, sB, hf, kq, sC, sD, sE, sF int32
	var sG, sH, Va, Vb, Vc, cx, sI, sJ, l8, l9, Vd, Ve, fW, cy, Vf, Vg int32
	var hg, cz, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX int32
	var sY, sZ, fX, hh, cA, s0, s1, s2, s3, s4, s5, Vh, Vi, Vj, s6, s7 int32
	var bM, s8, h3, s9, Vk, Vl, Vm, ta, tb, Vn, Vo, Vp, tc, td, Vq, Vr int32
	var Vs, te, tf, Vt, Vu, Vv, tg, h4, Vw, Vx, Vy, Vz, e3, cT, VA, h5 int32
	var th, ti, VB, VC, VD, tj, tk, ma, bm, tl, tm, VE, VF, VG, cB, tn int32
	var to, VH, VI, VJ, tp, tq, VK, VL, VM, tr, ts, VN, VO, VP, tt, tu int32
	var VQ, VR, VS, tv, tw, VT, VU, VV, tx, ty, VW, VX, VY, mb, h6, VZ int32
	var V0, V1, V2, cc, V3, kr, V4, V5, tz, tA, V6, V7, tB, V8, V9, h7 int32
	var tC, tD, Wa, Wb, Wc, cC, tE, tF, aQ, tG, fY, tH, Wd, We, Wf, tI int32
	var tJ, Wg, Wh, Wi, tK, tL, Wj, Wk, Wl, tM, tN, Wm, Wn, Wo, tO, tP int32
	var Wp, Wq, Wr, mc, h8, Ws, Wt, Wu, Wv, cd, Ww, ks, Wx, Wy, tQ, Wz int32
	var WA, tR, WB, WC, h9, tS, tT, WD, WE, WF, tU, tV, ia, ce, tW, tX int32
	var WG, WH, WI, tY, tZ, WJ, WK, WL, t0, t1, WM, WN, WO, md, ib, WP int32
	var WQ, WR, WS, el, WT, WU, me, t2, ic, t3, t4, WV, WW, WX, t5, t6 int32
	var az, t7, fZ, t8, WY, WZ, W0, t9, ua, W1, W2, W3, ub, uc, W4, W5 int32
	var W6, ud, ue, W7, W8, W9, uf, ug, Xa, Xb, Xc, uh, ui, Xd, Xe, Xf int32
	var uj, uk, Xg, Xh, Xi, mf, id, Xj, Xk, Xl, Xm, cf, Xn, kt, Xo, Xp int32
	var ul, Xq, Xr, um, Xs, Xt, ie, un, uo, Xu, Xv, Xw, up, uq, ur, us int32
	var Xx, Xy, hi, b0, Xz, XA, hj, ut, uu, uv, uw, XB, XC, XD, ux, uy int32
	var XE, XF, hk, uz, XG, XH, uA, em, uB, uC, XI, XJ, hl, uD, XK, XL int32
	var f0, ku, uE, uF, XM, uG, XN, XO, hm, cg, hn, uH, uI, uJ, uK, uL int32
	var uM, uN, uO, XP, XQ, XR, uP, uQ, uR, uS, XS, XT, ho, bN, uT, XU int32
	var XV, b1, uU, uV, en, uW, XW, XX, hp, uX, uY, uZ, mg, u0, XY, XZ int32
	var cD, kv, u1, u2, u3, X0, X1, hq, aR, u4, X2, X3, dL, kw, u5, u6 int32
	var u7, X4, X5, hr, u8, u9, va, vb, vc, aS, vd, X6, X7, e4, bb, ve int32
	var vf, vg, X8, X9, hs, aH, vh, Ya, Yb, ht, aT, vi, vj, hu, aU, vk int32
	var vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, Yc, Yd, Ye, vw, vx int32
	var ig, cU, vy, vz, Yf, Yg, Yh, vA, vB, Yi, Yj, Yk, mh, ih, Yl, Ym int32
	var Yn, Yo, e5, Yp, ii, vC, vD, Yq, Yr, Ys, vE, vF, ij, cV, vG, vH int32
	var Yt, Yu, Yv, vI, vJ, Yw, Yx, Yy, mi, ik, Yz, YA, YB, YC, e6, YD int32
	var il, vK, vL, YE, YF, YG, vM, vN, hv, ch, vO, vP, YH, YI, YJ, vQ int32
	var vR, YK, YL, YM, vS, vT, YN, YO, YP, mj, im, YQ, YR, YS, YT, eo int32
	var YU, YV, mk, vU, in, vV, vW, YW, YX, YY, vX, vY, hw, ci, vZ, v0 int32
	var YZ, Y0, Y1, v1, v2, Y2, Y3, Y4, v3, v4, Y5, Y6, Y7, ml, io, Y8 int32
	var Y9, Za, Zb, e7, Zc, ip, v5, v6, Zd, Ze, Zf, v7, v8, hx, cj, v9 int32
	var wa, Zg, Zh, Zi, wb, wc, Zj, Zk, Zl, wd, we, Zm, Zn, Zo, mm, iq int32
	var Zp, Zq, Zr, Zs, e8, Zt, ir, wf, wg, Zu, Zv, Zw, wh, wi, mn, ep int32
	var wj, wk, Zx, Zy, Zz, wl, wm, ZA, ZB, ZC, mo, is, ZD, ZE, ZF, ZG int32
	var e9, ZH, it, wn, wo, ZI, ZJ, ZK, wp, wq, iu, cW, wr, ws, ZL, ZM int32
	var ZN, wt, wu, ZO, ZP, ZQ, wv, iv, ZR, ZS, ZT, ZU, fa, bc, ZV, iw int32
	var ww, wx, ZW, ZX, ZY, wy, wz, hy, ck, wA, ZZ, Z0, Z1, Z2, mp, Z3 int32
	var Z4, Z5, Z6, by, wB, wC, Z7, Z8, Z9, wD, wE, aaa, aab, aac, wF, wG int32
	var aad, aae, aaf, wH, wI, aag, aah, aai, wJ, wK, aaj, aak, aal, wL, wM, aam int32
	var aan, aao, wN, wO, aap, aaq, aar, wP, wQ, aas, aat, aau, mq, ix, aav, aaw int32
	var aax, aay, eq, aaz, wR, wS, wT, wU, wV, wW, wX, wY, aaA, aaB, aaC, aI int32
	var wZ, w0, kx, bn, w1, w2, aaD, aaE, aaF, w3, w4, aaG, aaH, aaI, w5, w6 int32
	var aaJ, aaK, aaL, w7, w8, aaM, aaN, aaO, w9, xa, aaP, aaQ, aaR, xb, xc, aaS int32
	var aaT, aaU, xd, xe, aaV, aaW, aaX, xf, xg, aaY, aaZ, aa0, mr, iy, aa1, aa2 int32
	var aa3, aa4, cl, aa5, ms, aa6, aa7, xh, hz, aa8, aa9, xi, aA, aba, abb, iz int32
	var xj, xk, abc, abd, abe, xl, xm, iA, cX, mt, abf, abg, abh, abi, bO, xn int32
	var xo, abj, abk, abl, xp, xq, abm, abn, abo, xr, xs, abp, abq, abr, xt, xu int32
	var abs, abt, abu, xv, xw, abv, abw, abx, xx, xy, aby, abz, abA, xz, xA, abB int32
	var abC, abD, mu, iB, abE, abF, abG, abH, er, abI, xB, xC, xD, xE, xF, xG int32
	var xH, xI, abJ, abK, abL, aJ, xJ, xK, iC, cY, xL, abM, abN, abO, abP, cE int32
	var xM, xN, abQ, abR, abS, xO, xP, abT, abU, abV, xQ, xR, abW, abX, abY, xS int32
	var iD, abZ, ab0, ab1, ab2, es, aV, ab3, xT, xU, xV, xW, xX, xY, xZ, x0 int32
	var ab4, ab5, ab6, X, x1, x2, ky, cZ, x3, ab7, ab8, ab9, aca, mv, acb, acc int32
	var acd, ace, bz, x4, acf, acg, ach, x5, aci, acj, ack, x6, acl, acm, acn, x7 int32
	var aco, acp, acq, x8, acr, acs, act, x9, acu, acv, acw, ya, acx, acy, acz, yb int32
	var acA, acB, acC, iE, acD, yc, acE, acF, acG, et, acH, yd, ye, yf, yg, yh int32
	var yi, yj, yk, acI, acJ, acK, aW, yl, ym, mw, kz, acL, acM, fb, eu, aX int32
	var yn, yo, acN, acO, acP, aB, yp, acQ, acR, acS, c, yq, yr, ys, yt, yu int32
	var acT, acU, hA, fc, aK, yv, acV, acW, acX, yw, acY, acZ, ac0, d, yx, yy int32
	var yz, yA, mx, ac1, ac2, f1, fd, aY, yB, ac3, ac4, ac5, yC, ac6, ac7, ac8 int32
	var e, yD, yE, yF, yG, my, ac9, ada, f2, aC, fe, aL, yH, adb, adc, add int32
	var yI, ade, adf, adg, f, yJ, yK, yL, yM, yN, kA, adh, adi, ff, bd, ev int32
	var aZ, yO, yP, adj, adk, adl, mz, yQ, adm, adn, ado, h, be, yR, yS, yT int32
	var yU, yV, kB, adp, adq, fg, bo, ew, bf, yW, yX, adr, ads, adt, mA, yY int32
	var adu, adv, adw, J, bp, yZ, y0, y1, y2, y3, kC, adx, ady, fh, bA, ex int32
	var bq, y4, y5, adz, adA, adB, mB, y6, adC, adD, adE, K, bB, y7, y8, y9 int32
	var za, zb, kD, adF, adG, fi, bP, ey, bC, zc, zd, adH, adI, adJ, mC, ze int32
	var adK, adL, adM, L, bQ, zf, zg, zh, zi, zj, kE, adN, adO, fj, b2, ez int32
	var bR, zk, zl, adP, adQ, adR, mD, zm, adS, adT, adU, N, b3, zn, zo, zp int32
	var zq, zr, kF, adV, adW, fk, cm, eA, b4, zs, zt, adX, adY, adZ, mE, zu int32
	var ad0, ad1, ad2, O, cn, zv, zw, zx, zy, zz, kG, ad3, ad4, fl, cF, eB int32
	var co, zA, zB, ad5, ad6, ad7, mF, zC, ad8, ad9, aea, P, cG, zD, zE, zF int32
	var zG, zH, kH, aeb, aec, fm, c0, eC, cH, zI, zJ, aed, aee, aef, mG, zK int32
	var aeg, aeh, aei, Q, c1, zL, zM, zN, zO, mH, fn, c2, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, zP, mI, zQ, aej, aek, ael, c3, aem, R, c4, zR, zS int32
	var mJ, eD, cI, zT, zU, aen, aeo, aep, mK, zV, aeq, aer, aes, aet, S, ea int32
	var zW, zX, mL, fo, c5, mM, zY, aeu, aev, aew, eE, aex, T, eF, zZ, z0 int32
	var mN, fp, eb, z1, aey, aez, aeA, eG, aeB, U, eH, z2, z3, mO, fq, eI int32
	var z4, aeC, aeD, aeE, fr, aeF, V, fs, z5, z6, kI, aeG, aeH, ft, f3, fu int32
	var f4, z7, aeI, aeJ, aeK, hB, aD, hC, z8, z9, Aa, Ab, Ac, kJ, aeL, aeM int32
	var fv, hD, eJ, iF, Ad, aeN, aeO, aeP, Ae, aeQ, aeR, aeS, br, iG, Af, Ag int32
	var Ah, Ai, mP, fw, hE, Aj, aeT, aeU, aeV, iH, aeW, b5, iI, Ak, Al, kK int32
	var ec, iJ, Am, aeX, aeY, aeZ, hF, ae0, ae1, ae2, mQ, An, Ao, ae3, b6, Ap int32
	var Aq, iK, c6, Ar, ae4, ae5, ae6, hG, ae7, ae8, ae9, As, At, Au, afa, eK int32
	var iL, iM, iN, mR, Av, Aw, mS, cp, Ax, afb, afc, afd, hH, afe, aff, afg int32
	var Ay, Az, afh, afi, afj, afk, afl, hI, AA, AB, AC, mT, cq, AD, afm, afn int32
	var afo, hJ, afp, afq, afr, AE, AF, afs, aft, afu, afv, afw, hK, AG, AH, hL int32
	var AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX int32
	var AY, AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd int32
	var Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt int32
	var Bu, Bv, afx, afy, afz, bS, Bw, Bx, By, fx, Bz, BA, afA, afB, afC, BB int32
	var BC, afD, afE, afF, BD, BE, afG, afH, afI, BF, BG, mU, ed, BH, BI, afJ int32
	var afK, afL, BJ, BK, afM, afN, afO, BL, BM, afP, afQ, afR, mV, iO, afS, afT int32
	var afU, afV, fy, afW, iP, BN, BO, afX, afY, afZ, BP, BQ, mW, cJ, BR, BS int32
	var af0, af1, af2, BT, BU, af3, af4, af5, BV, BW, af6, af7, af8, BX, BY, af9 int32
	var aga, agb, BZ, B0, agc, agd, age, mX, iQ, agf, agg, agh, agi, fz, agj, iR int32
	var B1, B2, agk, agl, agm, a0, B3, B4, kL, c7, B5, agn, ago, agp, agq, mY int32
	var agr, ags, agt, agu, bs, B6, B7, agv, agw, agx, B8, B9, agy, agz, agA, Ca int32
	var Cb, agB, agC, agD, Cc, Cd, agE, agF, agG, Ce, Cf, agH, agI, agJ, Cg, agK int32
	var agL, agM, Ch, agN, agO, agP, Ci, agQ, agR, agS, iS, agT, Cj, agU, agV, agW int32
	var eL, agX, Ck, Cl, Cm, Cn, Co, Cp, Cq, agY, agZ, ag0, Cr, Cs, mZ, ee int32
	var Ct, ag1, ag2, ag3, Cu, ag4, ag5, ag6, Cv, ag7, ag8, ag9, iT, aha, Cw, ahb int32
	var ahc, ahd, fA, ahe, iU, Cx, ahf, ahg, ahh, Cy, Cz, m0, eM, CA, ahi, ahj int32
	var ahk, CB, ahl, ahm, ahn, iV, aho, CC, ahp, ahq, ahr, fB, ahs, iW, CD, aht int32
	var ahu, ahv, CE, CF, f5, b7, ahw, ahx, hM, ahy, ahz, CG, CH, ahA, ahB, hN int32
	var CI, ahC, ahD, CJ, CK, ahE, ahF, f6, ahG, ahH, hO, ahI, bt, CL, CM, CN int32
	var CO, CP, ahJ, ahK, ahL, CQ, CR, m1, cK, CS, ahM, ahN, ahO, CT, ahP, ahQ int32
	var ahR, CU, ahS, ahT, ahU, CV, ahV, ahW, ahX, CW, ahY, ahZ, ah0, iX, ah1, CX int32
	var ah2, ah3, ah4, eN, ah5, ah6, m2, CY, iY, CZ, ah7, ah8, ah9, a1, C0, C1 int32
	var m3, ef, C2, aia, aib, aic, C3, aid, aie, aif, C4, aig, aih, aii, iZ, aij int32
	var C5, aik, ail, aim, fC, ain, i0, C6, aio, aip, aiq, C7, C8, m4, eO, C9 int32
	var air, ais, ait, Da, aiu, aiv, aiw, i1, aix, Db, aiy, aiz, aiA, fD, aiB, i2 int32
	var Dc, aiC, aiD, aiE, a2, Dd, De, aiF, aiG, kM, b8, Df, bD, Dg, Dh, cr int32
	var m5, Di, aiH, aiI, bT, aiJ, aiK, Dj, Dk, eP, Dl, aiL, aiM, aiN, Dm, aiO int32
	var aiP, aiQ, i3, aiR, Dn, aiS, aiT, aiU, eQ, aiV, i4, aiW, aiX, aiY, Do, aiZ int32
	var ai0, Dp, Dq, Dr, ai1, ai2, f7, ai3, Ds, ai4, ai5, ai6, Dt, Du, Dv, Dw int32
	var Dx, Dy, Dz, DA, hP, DB, DC, DD, DE, ai7, ai8, ai9, DF, DG, DH, DI int32
	var DJ, DK, DL, DM, DN, DO, DP, DQ, i5, DR, DS, bE, m6, m7, m8, DT int32
	var DU, DV, DW, bF, a3, DX, bg, i6, m9, DY, DZ, D0, bh, hQ, kN, a4 int32
	var na, a5, eR, nb, D1, D2, D3, D4, D5, i7, kO, kP, kQ, kR, kS, D6 int32
	var kT, i8, D7, eg, D8, c8, D9, cL, Ea, cs, Eb, b9, Ec, bU, Ed, bG int32
	var Ee, bu, Ef, bi, a6, aM, a7, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo int32
	var Ep, Eq, Er, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, Y, EC, ED int32
	var nc, nd, ne, nf, i9, Z, ng, f8, nh, aE, aN, fE, aF, kU, kV, kW int32
	var aO, EE, EF, EG, EH, EI, EJ, EK, EL, EM, EN, EO, EP, EQ, ER, ES int32
	var ET, EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8 int32
	var E9, Fa, Fb, Fc, Fd, ct, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn int32
	var Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, eS int32
	var aP, FD, FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, FP, FQ, FR int32
	var FS, FT, FU, FV, FW, FX, FY, FZ, F0, F1, eT, a8, kX, kY, kZ, bj int32
	var ni, nj, nk, bk, nl, bl, fF, f9, ja, jb, jc, bv, k0, k1, k2, bw int32
	var jd, je, jf, bH, k3, k4, k5, bI, F2, F3, F4, bV, F5, F6, F7, F8 int32
	var F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go int32
	var Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE int32
	var GF, GG, GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU int32
	var GV, GW, GX, GY, GZ, G4, Ha, Hb, k6, nm, nn, jg, k7, k8, k9, bW int32
	var Hc, Hd, He, jh, Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, Hn, eh, Ho, Hp int32
	var Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE, HF int32
	var HG, HH, HI, HJ, HK, HL, HM, HN, HO, HP, HQ, HR, HS, HT, HU, HV int32
	var HW, HX, HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, Ia, Ib int32
	var Ic, Id, Ie, If, Ig, Ih, Ii, Ij, Ik, Il, no, np, nq, nr, ns, nt int32
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, Im, In, Io, Ip, Iq, Ir, Is, It, Iu int32
	var Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, IG, IH, II, IJ, IK int32
	var IL, IM, IN, ji, nK, hR, jj, jk, jl, ca, c9, da, db, jm, hS, hT int32
	var hU, hV, nL, IO, IP, IQ, IR, IS, IT, IU, IV, IW, IX, IY, IZ, I0 int32
	var I1, I2, bJ, gy, cu, I3, I4, I5, I6, jn, I7, I8, I9, Ja, Jb, Jc int32
	var Jd, Je, Jf, gz, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq, Jr int32
	var Js, Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB, JC, JD, JE, JF, JG, JH int32
	var JI, JJ, JK, JL, JM, JN, JO, JP, JQ, JR, JS, JT, JU, JV, JW, JX int32
	var JY, JZ, J0, J1, J2, J3, J4, hW, J5, J6, J7, J8, J9, Ka, Kb, Kc int32
	var Kd, Ke, Kf, Kg, Kh, Ki, Kj, Kk, Kl, gA, Km, Kn, Ko, Kp, Kq, Kr int32
	var Ks, Kt, Ku, bX, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, bK, KD, KE, KF int32
	var KG, KH, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU, KV int32
	var KW, KX, KY, KZ, K0, K1, jo, jp, jq, la, gB, gC, lb, cM, cN, nM int32
	var lc, ld, jr, js, jt, K2, nN, nO, nP, nQ, le, lf, lg, lh, li, dc int32
	var ju, jv, jw, jx, nR, jy, jz, jA, jB, ei, dd, de, K3, jC, jD, jE int32
	var jF, nS, K4, K5, K6, K7, K8, K9, La, Lb, Lc, Ld, Le, Lf, Lg, Lh int32
	var Li, jG, lj, lk, ll, lm, eU, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr int32
	var Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH int32
	var LI, LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX int32
	var LY, df, jH, jI, LZ, L0, L3, L5, L7, Ma, Mb, Mc, Md, Me, Mf, Mg int32
	var Mh, Mi, Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw int32
	var Mx, My, Mz, MA, MB, MC, MD, ME, MF, MG, MH, MI, MJ, MK, nT, ML int32
	var MM, MN, MO, MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1 int32
	var M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh int32
	var Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, fG, Nu, Nv, Nw int32
	var Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG, NH, NI, NJ, NK, NL, NM int32
	var NN, NO, NP, NQ, NR, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, NS, g int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, NT, NU, ln, fH, fI, NV int32
	var dg, NW, hX, NX, aja, ajb, ajc, oj, NY, NZ, N0, ok, N1, eV, eW, dh int32
	var di, dj, cO, cP, cQ, cR, ol, om, on, oo, op, lo, lp, lq, lr, ls int32
	var lt, N2, N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of, Og int32
	var Oh, Oi, Oj, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, Ot, Ou, Ov, Ow int32
	var Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK, OL, OM int32
	var ON, OO, lu, OP, OQ, OR, OS, OT, OU, OV, OW, OX, OY, OZ, O0, O1 int32
	var O2, O3, O4, O5, O6, O7, O8, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph int32
	var Pi, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, Pr, Ps, Pt, Pu, Pv, Pw, Px int32
	var Py, Pz, PA, PB, PC, PD, PE, PF, PG, lv, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, PH, PI, PJ, PK, PL, PM, PN, PO, PP, PQ, PR, PS, PT, PU, PV int32
	var PW, PX, PY, PZ, P0, P1, P2, P3, P4, jJ, jK, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, P5, a9, W, aa, ba, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, P6, P7 int32
	var P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, Qn int32
	var Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz, QA, QB, QC, QD int32
	var QE, QF, QG, QH, QI, QJ, QK, QL, QM, QN, QO, QP, QQ, QR, ajd, QS int32
	var aje, ajf, oq, QT, lw, ajg, QU, QV, ajh, aji, ajj, ajk, eX, ajl, ajm, QW int32
	var or, os int32
	var ajn, ajo, ajp, ajq, ajr, ajs, ajt, aju, ajv, ajw, ajx, ajy, ajz, ajA, ajB, ajC int64
	var ajD, ajE, ajF, ajG, ajH, ajI, ajJ, ajK, ajL, ajM, ajN, ajO, ajP, ajQ, ajR, ajS int64
	var ajT, ajU, ajV, ajW, ajX, ajY, ajZ, aj0, aj1, aj2, aj3, aj4, aj5 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q6, VA, V3, Ww, WT, Xn, Yp, YD, YU, Zc, Zt, ZH, ZV, aaz, aa5, abI
	_, _, _, _, _, _, _, _, _, _, _, _ = ab3, acH, afW, agj, agX, ahe, ahs, ah5, ain, aiB, aiV, ai3
	QX = m.G0
	b = QX - 256
	m.G0 = b
	QY = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[0])))
	if ot == 0 {
		goto fr
	}
	if ot != l0 {
		goto fs
	}
	or = 0
	os = b
bi:
	m.G0 = os + 256
	return or
fr:
	ou = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ou {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ou + 1
ft:
	ov = m.G1
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[0]))) = l0
	j8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[1]))) = j8
	gD = 1
	if j8 == 0 {
		goto ac
	}
	ow = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < ow {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = ow + 1
fu:
	ox = m.G1
	oy = m.Env.PyImport_AddModuleRef(m, ox+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[2]))) = oy
	if oy == 0 {
		goto ac
	}
	oz = m.G1
	oA = m.Env.PyImport_AddModuleRef(m, oz+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[3]))) = oA
	if oA == 0 {
		goto ac
	}
	oB = 0
	lx = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[0])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[2])))
	Q4 = m.Env.PyObject_SetAttrString(m, Q2, lx+82552, Q3)
	a = m.M
	if Q4 < oB {
		eV = oB
		eW = gD
		goto o
	}
	Q5 = m.G7
	ly = *(*int32)(unsafe.Add(a, uint32(Q5)))
	if ly&-65536 == 51314688 {
		goto bj
	}
	oC = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ly) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ly)>>(uint(oC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	lz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lz + 71601
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lz + 45249
	oD = b + 48
	Q6 = m.Env.PyOS_snprintf(m, oD, int32(200), lz+66868, b+oC)
	a = m.M
	lA = 0
	Q7 = m.Env.PyErr_WarnEx(m, lA, oD, int32(1))
	a = m.M
	if lA <= Q7 {
		goto bj
	}
	eV = lA
	eW = 1
o:
	dh = eV
	di = 0
	dj = eW
h:
	cO = dh
	cP = di
	cQ = dj
	cR = 0
c:
	ol = cO
	om = cP
	on = cQ
	oo = 0
	op = cR
bk:
	lo = ol
	lp = om
	lq = on
	lr = oo
	ls = op
	lt = 0
ad:
	N2 = lo
	N3 = lp
	N4 = lq
	N5 = 0
	N6 = lr
	N7 = ls
	N8 = lt
fv:
	N9 = N2
	Oa = b
	Ob = N3
	Oc = N4
	Od = N5
	Oe = N6
	Of = N7
	Og = N8
	Oh = 0
fw:
	Oi = N9
	Oj = Oa
	Ok = Ob
	Ol = Oc
	Om = Od
	On = Oe
	Oo = Of
	Op = Og
	Oq = Oh
	Or = 0
fx:
	Os = Oi
	Ot = Oj
	Ou = Ok
	Ov = Ol
	Ow = Om
	Ox = On
	Oy = Oo
	Oz = Op
	OA = Oq
	OB = Or
	OC = 0
fy:
	OD = Os
	OE = Ot
	OF = Ou
	OG = Ov
	OH = Ow
	OI = Ox
	OJ = Oy
	OK = Oz
	OL = OA
	OM = OB
	ON = OC
	OO = 0
fz:
	lu = 0
	OP = OD
	OQ = OE
	OR = OF
	OS = OG
	OT = OH
	OU = OI
	OV = OJ
	OW = OK
	OX = lu
	OY = lu
	OZ = OL
	O0 = OM
	O1 = ON
	O2 = OO
	O3 = lu
	O4 = lu
fA:
	O5 = 0
	O6 = OP
	O7 = OQ
	O8 = OR
	O9 = OS
	Pa = OT
	Pb = OU
	Pc = OV
	Pd = OW
	Pe = OX
	Pf = OY
	Pg = OZ
	Ph = O0
	Pi = O1
	Pj = O2
	Pk = O3
	Pl = O4
	Pm = O5
	Pn = O5
fB:
	Po = O6
	Pp = O7
	Pq = O8
	Pr = O9
	Ps = Pa
	Pt = Pb
	Pu = Pc
	Pv = Pd
	Pw = Pe
	Px = Pf
	Py = Pg
	Pz = Ph
	PA = Pi
	PB = Pj
	PC = Pk
	PD = Pl
	PE = Pm
	PF = Pn
	PG = 0
fC:
	lv = 0
	dk = Po
	dl = Pp
	dm = Pq
	dn = Pr
	do = Ps
	dp = Pt
	dq = Pu
	dr = Pv
	ds = Pw
	dt = Px
	du = Py
	dv = Pz
	dw = PA
	dx = PB
	dy = PC
	dz = PD
	dA = PE
	dB = PF
	dC = PG
	dD = lv
	dE = lv
	dF = lv
	dG = lv
i:
	PH = dk
	PI = dl
	PJ = dm
	PK = dn
	PL = do
	PM = dp
	PN = dq
	PO = dr
	PP = ds
	PQ = dt
	PR = du
	PS = dv
	PT = dw
	PU = dx
	PV = dy
	PW = dz
	PX = dA
	PY = dB
	PZ = dC
	P0 = dD
	P1 = dE
	P2 = dF
	P3 = dG
	P4 = 0
fD:
	jJ = PH
	jK = PI
	jL = PJ
	jM = PK
	jN = PL
	jO = PM
	jP = PN
	jQ = PO
	jR = PP
	jS = PQ
	jT = PR
	jU = PS
	jV = PT
	jW = PU
	jX = PV
	jY = 0
	jZ = PW
	j0 = PX
	j1 = PY
	j2 = PZ
	j3 = P0
	j4 = P1
	j5 = P2
	j6 = P3
	j7 = P4
K:
	P5 = 0
	a9 = jJ
	W = jK
	aa = jL
	ba = jM
	ab = jN
	ac = jO
	ad = jP
	ae = jQ
	af = P5
	ag = jR
	ah = jS
	ai = jT
	aj = jU
	ak = jV
	al = jW
	am = jX
	an = P5
	ao = jY
	ap = jZ
	aq = j0
	ar = j1
	as = j2
	at = j3
	au = j4
	av = j5
	aw = j6
	ax = j7
b:
	if af == 0 {
		goto ae
	}
	P6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < P6 {
		goto ae
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = P7
	if P7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	if an == 0 {
		goto af
	}
	P8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < P8 {
		goto af
	}
	P9 = P8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = P9
	if P9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
af:
	if ao == 0 {
		goto ag
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Qa {
		goto ag
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Qb
	if Qb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	if ax == 0 {
		goto ah
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Qc {
		goto ah
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Qd
	if Qd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	if aw == 0 {
		goto ai
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Qe {
		goto ai
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Qf
	if Qf != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ai:
	if av == 0 {
		goto aj
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Qg {
		goto aj
	}
	Qh = Qg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Qh
	if Qh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	if au == 0 {
		goto ak
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < Qi {
		goto ak
	}
	Qj = Qi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = Qj
	if Qj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ak:
	if at == 0 {
		goto al
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < Qk {
		goto al
	}
	Ql = Qk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Ql
	if Ql != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
al:
	if as == 0 {
		goto am
	}
	Qm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Qm {
		goto am
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Qn
	if Qn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
am:
	if ar == 0 {
		goto an
	}
	Qo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Qo {
		goto an
	}
	Qp = Qo + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Qp
	if Qp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
an:
	if aq == 0 {
		goto ao
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Qq {
		goto ao
	}
	Qr = Qq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Qr
	if Qr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ao:
	if ap == 0 {
		goto ap
	}
	Qs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < Qs {
		goto ap
	}
	Qt = Qs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = Qt
	if Qt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	if am == 0 {
		goto aq
	}
	Qu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Qu {
		goto aq
	}
	Qv = Qu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Qv
	if Qv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	if ah == 0 {
		goto ar
	}
	Qw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Qw {
		goto ar
	}
	Qx = Qw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Qx
	if Qx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if ag == 0 {
		goto as
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < Qy {
		goto as
	}
	Qz = Qy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = Qz
	if Qz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
as:
	if al == 0 {
		goto at
	}
	QA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < QA {
		goto at
	}
	QB = QA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = QB
	if QB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
at:
	if ak == 0 {
		goto au
	}
	QC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < QC {
		goto au
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = QD
	if QD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if aj == 0 {
		goto av
	}
	QE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < QE {
		goto av
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = QF
	if QF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
av:
	if ai == 0 {
		goto aw
	}
	QG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < QG {
		goto aw
	}
	QH = QG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = QH
	if QH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	if ab == 0 {
		goto ax
	}
	QI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < QI {
		goto ax
	}
	QJ = QI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = QJ
	if QJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	if ae == 0 {
		goto ay
	}
	QK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < QK {
		goto ay
	}
	QL = QK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = QL
	if QL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ay:
	if ac == 0 {
		goto az
	}
	QM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < QM {
		goto az
	}
	QN = QM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = QN
	if QN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	if ad == 0 {
		goto aA
	}
	QO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < QO {
		goto aA
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = QP
	if QP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	if aa == 0 {
		goto aB
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < QQ {
		goto aB
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = QR
	if QR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	ajd = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[0])))
	if QS == 0 {
		goto fE
	}
	aje = m.G1
	ajf = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[1])))
	if a9^1|base.B2i32(ajf == 0) != 0 {
		lw = QS
		goto fF
	}
	oq = m.G1
	Fn956(m, oq+71596, ba, oq+2608)
	a = m.M
	QT = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[0])))
	if QT == 0 {
		eX = W
		goto p
	}
	lw = QT
fF:
	ajg = m.G1
	*(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[0]))) = 0
	QU = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < QU {
		eX = W
		goto p
	}
	QV = QU + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = QV
	if QV != 0 {
		eX = W
		goto p
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
	eX = W
p:
	ajl = m.G1
	ajm = *(*int32)(unsafe.Add(a, uint32(ajl)+uint32(_consts[0])))
	if ajm != 0 {
		goto fG
	}
	QW = -1
fH:
	or = QW
	os = eX
	goto bi
fs:
	QZ = m.G1
	Q0 = m.G6
	Q1 = *(*int32)(unsafe.Add(a, uint32(Q0)))
	m.Env.PyErr_SetString(m, Q1, QZ+102231)
	a = m.M
	or = -1
	os = b
	goto bi
ac:
	eV = 0
	eW = gD
	goto o
bj:
	lB = 0
	Q8 = m.G1
	oE = m.Env.PyTuple_New(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[4]))) = oE
	if oE == lB {
		eV = lB
		eW = gD
		goto o
	}
	lC = 0
	oF = m.G1
	oG = m.Env.PyBytes_FromStringAndSize(m, oF+102944, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[5]))) = oG
	if oG == lC {
		eV = lC
		eW = gD
		goto o
	}
	lD = 0
	oH = m.G1
	oI = m.Env.PyUnicode_FromStringAndSize(m, oH+102944, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[6]))) = oI
	if oI == lD {
		eV = lD
		eW = gD
		goto o
	}
	lE = 0
	bY = m.Env.PyBytes_FromStringAndSize(m, lE, int32(10939))
	a = m.M
	if bY == lE {
		eV = lE
		eW = gD
		goto o
	}
	hY = bY + 16
	oJ = 0
	oK = oJ
	lF = oJ
fI:
	Q9 = m.G1
	Ra = int32(*(*uint8)(unsafe.Add(a, uint32(Q9+130784+lF))))
	gE = oK
	j9 = Ra | 65280
	fJ = lF + 1
fJ:
	if j9&1 == 0 {
		goto fK
	}
	Rb = m.G1
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(Rb+130784+fJ))))
	*(*uint8)(unsafe.Add(a, uint32(hY+gE))) = uint8(Rc)
	oL = 1
	kb = gE + oL
	kc = fJ + oL
fL:
	if 10939 <= uint32(kb) {
		goto fM
	}
	if j9&512 == 0 {
		oK = kb
		lF = kc
		goto fI
	}
	gE = kb
	j9 = int32(uint32(j9) >> 1)
	fJ = kc
	goto fJ
fM:
	if kc != 7344 {
		goto fN
	}
	lK = 0
	lL = lK
	kd = lK
	lM = lK
fO:
	Rg = m.G1
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(Rg+129008+kd))))
	oP = Rh & 127
	oQ = 0
	ke = m.Env.PyUnicode_DecodeUTF8(m, hY+lL, oP, oQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ke
	if ke == oQ {
		kf = ke
		goto bl
	}
	if uint32(lM) < 42 {
		kf = ke
		goto bl
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Ri = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kf = Ri
bl:
	if kf != 0 {
		goto fP
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oR {
		goto bm
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = oS
	if oS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bm:
	eV = 0
	eW = 1
	goto o
fK:
	oM = fJ + 2
	Rd = m.G1
	oN = Rd + 130784 + fJ
	oO = int32(*(*int8)(unsafe.Add(a, uint32(oN))))
	lG = oO & 255
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(oN+1))))
	if oO <= -1 {
		goto fQ
	}
	lH = oM
	ka = hZ
	lI = lG
bn:
	lJ = ka + 3
	if lJ == 0 {
		goto fR
	}
	base.MemoryCopy(m, hY+gE, hY+(gE-(lI+ka))+-3, lJ)
fR:
	kb = lJ + gE
	kc = lH
	goto fL
fQ:
	if !(base.I32_extend8_s(hZ) < 0) {
		lH = oM
		ka = hZ & 31
		lI = hZ<<2&384 + lG
		goto bn
	}
	Re = m.G1
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(Re+130784+fJ+2))))
	lH = fJ + 3
	ka = Rf
	lI = hZ<<7&16256 + lG
	goto bn
fS:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	eV = 0
	eW = oj
	goto o
aC:
	N1 = 0
	dh = N1
	di = N1
	dj = ok
	goto h
fN:
	aja = m.G1
	ajb = m.G6
	ajc = *(*int32)(unsafe.Add(a, uint32(ajb)))
	m.Env.PyErr_SetString(m, ajc, aja+66037)
	a = m.M
	oj = 1
	NY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if NY <= 1073741823 {
		goto fT
	}
	NZ = 0
	dh = NZ
	di = NZ
	dj = oj
	goto h
fU:
	lN = oT
	kg = -144
fV:
	oV = m.G1
	Rk = int32(*(*uint16)(unsafe.Add(a, uint32(oV+130640+kg+144))))
	oW = Rk & 1023
	oX = m.Env.PyBytes_FromStringAndSize(m, hY+lN, oW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oV+866948+kg+2204))) = oX
	if oX != 0 {
		goto fW
	}
	lO = 1
	oY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oY {
		ok = lO
		goto aC
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = oZ
	if oZ != 0 {
		ok = lO
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	o0 = 0
	dh = o0
	di = o0
	dj = lO
	goto h
fP:
	Rj = m.G1
	*(*int32)(unsafe.Add(a, uint32(Rj+866948+kd+436))) = kf
	oT = lL + oP
	oU = lM + 1
	if oU != 406 {
		lL = oT
		kd = kd + 4
		lM = oU
		goto fO
	}
	goto fU
fX:
	o2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < o2 {
		goto bo
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = o3
	if o3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bo:
	lP = 436
fY:
	kh = 0
	Rl = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl+866948+lP)))
	Rn = m.Env.PyObject_Hash(m, Rm)
	a = m.M
	if Rn == -1 {
		goto fZ
	}
	o4 = lP + 4
	if o4 == 2204 {
		goto f0
	}
	lP = o4
	goto fY
fW:
	o1 = kg + 4
	if o1 != 0 {
		lN = lN + oW
		kg = o1
		goto fV
	}
	goto fX
f0:
	Ro = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ro != 0 {
		hX = kh
		goto w
	}
	o5 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if o5 == 0 {
		goto L
	}
	Rp = m.G1
	h0 = m.Env.PyUnicode_FromStringAndSize(m, Rp+92420, int32(9))
	a = m.M
	if h0 == 0 {
		goto L
	}
	h1 = m.Env.PyObject_GetItem(m, o5, h0)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < o6 {
		goto bp
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = o7
	if o7 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
bp:
	if h1 == 0 {
		goto L
	}
	o8 = m.Env.PyObject_IsTrue(m, h1)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < o9 {
		goto bq
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = pa
	if pa != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
bq:
	if o8 == -1 {
		goto L
	}
	Rq = m.G1
	*(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[7]))) = o8
f1:
	Rt = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Rt
	pc = 1
	h2 = m.Env.PyTuple_Pack(m, pc, b)
	a = m.M
	if h2 == 0 {
		goto f2
	}
	pd = m.G1
	pe = Fn926(m, 0, pd+682912, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[8]))) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < pf {
		ph = pe
		goto f3
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = pg
	if pg != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
f4:
	Ru = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[8])))
	ph = Rv
f3:
	if ph != 0 {
		goto f5
	}
f2:
	Rw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rw != 0 {
		pm = pc
		goto br
	}
f5:
	Rx = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rx != 0 {
		hX = kh
		goto w
	}
	lQ = m.G1
	pi = 0
	Ry = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[8])))
	pj = Fn926(m, Ry, lQ+683000, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[9]))) = pj
	if pj != 0 {
		goto f6
	}
	Rz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rz != 0 {
		hX = pi
		goto w
	}
f6:
	RA = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[10])))
	if RB == 0 {
		goto f7
	}
	pk = 0
	lR = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[0])))
	RD = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[11])))
	RE = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[12])))
	RF = m.Env.PyObject_SetAttr(m, RC, RD, RE)
	a = m.M
	if RF < pk {
		hX = pk
		goto w
	}
f7:
	lS = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if lS != 0 {
		goto f8
	}
	pl = 1
	dh = pl
	di = 0
	dj = pl
	goto h
fZ:
	dh = 0
	di = kh
	dj = 1
	goto h
w:
	NX = 1
	dh = NX
	di = hX
	dj = NX
	goto h
f8:
	RG = m.G1
	RH = m.Env.PyDict_GetItemString(m, lS, RG+71601)
	a = m.M
	if RH != 0 {
		goto f9
	}
	pn = 0
	po = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[0])))
	RJ = m.Env.PyDict_SetItemString(m, lS, po+71601, RI)
	a = m.M
	if RJ < pn {
		hX = pn
		goto w
	}
f9:
	pp = 0
	RK = Fn927(m)
	a = m.M
	if RK < pp {
		hX = pp
		goto w
	}
	pq = 0
	RL = Fn928(m)
	a = m.M
	if RL < pq {
		dg = pq
		goto d
	}
	pr = 0
	RM = Fn929(m)
	a = m.M
	if RM < pr {
		dg = pr
		goto d
	}
	ps = 0
	RN = Fn930(m)
	a = m.M
	if RN < ps {
		dg = ps
		goto d
	}
	pt = 0
	RO = Fn931(m)
	a = m.M
	if RO < pt {
		dg = pt
		goto d
	}
	pu = 0
	RP = Fn932(m)
	a = m.M
	if RP < pu {
		dg = pu
		goto d
	}
	pv = 0
	RQ = Fn933(m)
	a = m.M
	if RQ < pv {
		dg = pv
		goto d
	}
	pw = 0
	RR = Fn934(m)
	a = m.M
	if RR < pw {
		dg = pw
		goto d
	}
	px = 0
	RS = Fn935(m)
	a = m.M
	if RS < px {
		dg = px
		goto d
	}
	py = 0
	RT = Fn936(m)
	a = m.M
	if RT < py {
		dg = py
		goto d
	}
	pz = 0
	RU = Fn937(m)
	a = m.M
	if RU < pz {
		dg = pz
		goto d
	}
	pA = 0
	RV = Fn938(m)
	a = m.M
	if RV < pA {
		dg = pA
		goto d
	}
	pB = 0
	RW = Fn939(m)
	a = m.M
	if RW < pB {
		ln = pB
		goto M
	}
	pC = 0
	RX = Fn940(m)
	a = m.M
	if RX < pC {
		ln = pC
		goto M
	}
	pD = 0
	RY = Fn941(m)
	a = m.M
	if RY < pD {
		ln = pD
		goto M
	}
	ki = 0
	RZ = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[13])))
	gF = Fn942(m, R0, ki, ki)
	a = m.M
	if gF == ki {
		ln = ki
		goto M
	}
	pE = 0
	pF = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[1])))
	R2 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[13])))
	R3 = m.Env.PyDict_SetItem(m, R1, R2, gF)
	a = m.M
	if pE <= R3 {
		goto ga
	}
	ej = 0
	ML = gF
	MM = b
	MN = ej
	MO = 1
	MP = ej
	MQ = ej
	MR = ej
	MS = ej
	MT = pE
	MU = ej
	MV = ej
	MW = ej
	MX = ej
gb:
	MY = 0
	MZ = ML
	M0 = MM
	M1 = MN
	M2 = MO
	M3 = MP
	M4 = MQ
	M5 = MR
	M6 = MS
	M7 = MT
	M8 = MY
	M9 = MU
	Na = MV
	Nb = MW
	Nc = MX
	Nd = MY
gc:
	Ne = MZ
	Nf = M0
	Ng = M1
	Nh = M2
	Ni = M3
	Nj = M4
	Nk = M5
	Nl = M6
	Nm = M7
	Nn = M8
	No = M9
	Np = Na
	Nq = Nb
	Nr = Nc
	Ns = Nd
	Nt = 0
gd:
	fG = 0
	Nu = Ne
	Nv = Nf
	Nw = Ng
	Nx = Nh
	Ny = Ni
	Nz = Nj
	NA = Nk
	NB = Nl
	NC = Nm
	ND = Nn
	NE = No
	NF = Np
	NG = Nq
	NH = Nr
	NI = Ns
	NJ = Nt
	NK = fG
	NL = fG
	NM = fG
	NN = fG
	NO = fG
	NP = fG
	NQ = fG
	NR = fG
ge:
	nU = Nu
	nV = Nv
	nW = Nw
	nX = Nx
	nY = Ny
	nZ = Nz
	n0 = NA
	n1 = NB
	n2 = NC
	n3 = ND
	n4 = NE
	n5 = NF
	n6 = NG
	n7 = NH
	n8 = NI
	n9 = 0
	oa = NJ
	ob = NK
	oc = NL
	od = NM
	oe = NN
	of = NO
	og = NP
	oh = NQ
	oi = NR
bs:
	NS = 0
	g = nU
	i = nV
	j = nW
	k = nX
	l = nY
	n = nZ
	o = n0
	p = n1
	q = NS
	r = n2
	s = n3
	t = n4
	u = n5
	v = n6
	w = n7
	x = n8
	y = NS
	z = n9
	A = oa
	B = ob
	C = oc
	D = od
	E = oe
	F = of
	G = og
	H = oh
	I = oi
a:
	NT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < NT {
		goto bt
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = NU
	if NU != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a9 = 1
	W = i
	aa = j
	ba = k
	ab = l
	ac = n
	ad = o
	ae = p
	af = q
	ag = r
	ah = s
	ai = t
	aj = u
	ak = v
	al = w
	am = x
	an = y
	ao = z
	ap = A
	aq = B
	ar = C
	as = D
	at = E
	au = F
	av = G
	aw = H
	ax = I
	goto b
br:
	dh = 1
	di = kh
	dj = pm
	goto h
L:
	pb = 1
	Rr = m.G1
	*(*int32)(unsafe.Add(a, uint32(Rr)+uint32(_consts[7]))) = pb
	Rs = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rs != 0 {
		pm = pb
		goto br
	}
	goto f1
d:
	NW = 1
	cO = NW
	cP = 0
	cQ = NW
	cR = dg
	goto c
q:
	NV = 0
	ol = 1
	om = NV
	on = fH
	oo = fI
	op = NV
	goto bk
M:
	fH = 1
	fI = ln
	goto q
ga:
	pG = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < pG {
		goto bu
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = pH
	if pH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bu:
	lT = 0
	R4 = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)+uint32(_consts[14])))
	gG = Fn942(m, R5, lT, lT)
	a = m.M
	if gG == 0 {
		fH = 2
		fI = lT
		goto q
	}
	pI = 0
	pJ = m.G1
	R6 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[1])))
	R7 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[14])))
	R8 = m.Env.PyDict_SetItem(m, R6, R7, gG)
	a = m.M
	if pI <= R8 {
		goto gf
	}
	LZ = gG
	L0 = pI
	L3 = 2
gg:
	L5 = LZ
	L7 = L0
	Ma = L3
	Mb = 0
gh:
	Mc = L5
	Md = L7
	Me = Ma
	Mf = 0
	Mg = Mb
gi:
	Mh = Mc
	Mi = Md
	Mj = Me
	Mk = Mf
	Ml = Mg
	Mm = 0
gj:
	Mn = Mh
	Mo = Mi
	Mp = Mj
	Mq = 0
	Mr = Mk
	Ms = Ml
	Mt = Mm
gk:
	Mu = Mn
	Mv = Mo
	Mw = Mp
	Mx = Mq
	My = Mr
	Mz = Ms
	MA = Mt
	MB = 0
gl:
	MC = Mu
	MD = Mv
	ME = Mw
	MF = Mx
	MG = My
	MH = Mz
	MI = MA
	MJ = MB
	MK = 0
gm:
	nT = 0
	ML = MC
	MM = b
	MN = MD
	MO = ME
	MP = MF
	MQ = MG
	MR = MH
	MS = MI
	MT = nT
	MU = MJ
	MV = MK
	MW = nT
	MX = nT
	goto gb
gf:
	pK = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < pK {
		goto bv
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = pL
	if pL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
bv:
	pM = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R9
	Sa = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[16])))
	fK = Fn942(m, Sa, b+48, 1)
	a = m.M
	if fK == 0 {
		fH = 3
		fI = 0
		goto q
	}
	pN = 3
	Sb = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(Sb)+uint32(_consts[15])))
	gH = Fn943(m, fK, pO)
	a = m.M
	if gH == 0 {
		jH = fK
		jI = pN
		goto z
	}
	pP = 0
	Sc = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[1])))
	Se = m.Env.PyDict_SetItem(m, Sd, pO, gH)
	a = m.M
	if Se < pP {
		lj = fK
		lk = pN
		ll = gH
		lm = pP
		goto N
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < pQ {
		goto bw
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = pR
	if pR != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bw:
	pS = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < pS {
		goto bx
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = pT
	if pT != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bx:
	pU = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sf
	Sg = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[18])))
	fL = Fn942(m, Sg, b+48, 1)
	a = m.M
	if fL != 0 {
		goto gn
	}
	fH = 4
	fI = 0
	goto q
z:
	LZ = jH
	L0 = 0
	L3 = jI
	goto gg
by:
	df = 0
	g = LK
	i = b
	j = LL
	k = LM
	l = LN
	n = LO
	o = LP
	p = LQ
	q = LR
	r = LS
	s = LT
	t = LU
	u = LV
	v = LW
	w = LX
	x = LY
	y = df
	z = df
	A = df
	B = df
	C = df
	D = df
	E = df
	F = df
	G = df
	H = df
	I = df
	goto a
bz:
	LK = Lw
	LL = Lx
	LM = Ly
	LN = Lz
	LO = LA
	LP = LB
	LQ = LC
	LR = LD
	LS = LE
	LT = LF
	LU = LG
	LV = LH
	LW = LI
	LX = LJ
	LY = 0
	goto by
bA:
	Lw = Lj
	Lx = Lk
	Ly = Ll
	Lz = Lm
	LA = Ln
	LB = Lo
	LC = Lp
	LD = Lq
	LE = Lr
	LF = 0
	LG = Ls
	LH = Lt
	LI = Lu
	LJ = Lv
	goto bz
N:
	eU = 0
	Lj = lj
	Lk = eU
	Ll = lk
	Lm = eU
	Ln = eU
	Lo = eU
	Lp = eU
	Lq = ll
	Lr = lm
	Ls = eU
	Lt = eU
	Lu = eU
	Lv = eU
	goto bA
gn:
	pV = 4
	Sh = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[17])))
	gI = Fn943(m, fL, pW)
	a = m.M
	if gI == 0 {
		jH = fL
		jI = pV
		goto z
	}
	pX = 0
	Si = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[1])))
	Sk = m.Env.PyDict_SetItem(m, Sj, pW, gI)
	a = m.M
	if Sk < pX {
		lj = fL
		lk = pV
		ll = gI
		lm = pX
		goto N
	}
	pY = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < pY {
		goto bB
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = pZ
	if pZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
bB:
	p0 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < p0 {
		goto bC
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = p1
	if p1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bC:
	lU = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sl
	p2 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p2
	ajn = *(*int64)(unsafe.Add(a, uint32(lU)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ajn
	bx = Fn942(m, p2, b+48, 4)
	a = m.M
	if bx == 0 {
		fH = 5
		fI = 0
		goto q
	}
	kj = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[22])))
	p4 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[21])))
	p5 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[20])))
	eY = 5
	p6 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[19])))
	gJ = Fn943(m, bx, p6)
	a = m.M
	if gJ == 0 {
		jH = bx
		jI = eY
		goto z
	}
	p7 = 0
	Sm = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[1])))
	So = m.Env.PyDict_SetItem(m, Sn, p6, gJ)
	a = m.M
	if So < p7 {
		jC = bx
		jD = eY
		jE = p7
		jF = gJ
		goto A
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < p8 {
		goto bD
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = p9
	if p9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
bD:
	gK = Fn943(m, bx, p5)
	a = m.M
	if gK == 0 {
		jH = bx
		jI = eY
		goto z
	}
	qa = 0
	Sp = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[1])))
	Sr = m.Env.PyDict_SetItem(m, Sq, p5, gK)
	a = m.M
	if Sr < qa {
		jC = bx
		jD = eY
		jE = qa
		jF = gK
		goto A
	}
	qb = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < qb {
		goto bE
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = qc
	if qc != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
bE:
	gL = Fn943(m, bx, p4)
	a = m.M
	if gL == 0 {
		jH = bx
		jI = eY
		goto z
	}
	qd = 0
	Ss = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[1])))
	Su = m.Env.PyDict_SetItem(m, St, p4, gL)
	a = m.M
	if Su < qd {
		jC = bx
		jD = eY
		jE = qd
		jF = gL
		goto A
	}
	qe = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < qe {
		goto bF
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = qf
	if qf != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
bF:
	gM = Fn943(m, bx, p3)
	a = m.M
	if gM == 0 {
		dd = bx
		de = eY
		goto e
	}
	qg = 0
	Sv = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[1])))
	Sx = m.Env.PyDict_SetItem(m, Sw, p3, gM)
	a = m.M
	if Sx < qg {
		lj = bx
		lk = eY
		ll = gM
		lm = qg
		goto N
	}
	qh = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qh {
		goto bG
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qi
	if qi != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bG:
	qj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < qj {
		goto bH
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = qk
	if qk != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bH:
	ql = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sy
	Sz = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[24])))
	fM = Fn942(m, Sz, b+48, 1)
	a = m.M
	if fM != 0 {
		goto gp
	}
	fH = 6
	fI = 0
	goto q
bI:
	jG = 0
	Lj = Lb
	Lk = Lc
	Ll = Ld
	Lm = Le
	Ln = Lf
	Lo = Lg
	Lp = Lh
	Lq = Li
	Lr = jG
	Ls = jG
	Lt = jG
	Lu = jG
	Lv = jG
	goto bA
bJ:
	Lb = K4
	Lc = K5
	Ld = K6
	Le = 0
	Lf = K7
	Lg = K8
	Lh = K9
	Li = La
	goto bI
A:
	nS = 0
	K4 = jC
	K5 = nS
	K6 = jD
	K7 = nS
	K8 = nS
	K9 = jE
	La = jF
	goto bJ
e:
	K3 = 0
	L5 = dd
	L7 = K3
	Ma = de
	Mb = K3
	goto gh
gp:
	qm = 6
	SA = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[23])))
	gN = Fn943(m, fM, qn)
	a = m.M
	if gN == 0 {
		dd = fM
		de = qm
		goto e
	}
	qo = 0
	SB = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[1])))
	SD = m.Env.PyDict_SetItem(m, SC, qn, gN)
	a = m.M
	if SD < qo {
		lj = fM
		lk = qm
		ll = gN
		lm = qo
		goto N
	}
	qp = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < qp {
		goto bK
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = qq
	if qq != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bK:
	qr = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < qr {
		goto bL
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = qs
	if qs != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
bL:
	qt = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SE
	SF = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[26])))
	fN = Fn942(m, SF, b+48, 1)
	a = m.M
	if fN == 0 {
		fH = 7
		fI = 0
		goto q
	}
	qu = 7
	SG = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[25])))
	gO = Fn943(m, fN, qv)
	a = m.M
	if gO == 0 {
		dd = fN
		de = qu
		goto e
	}
	qw = 0
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[1])))
	SJ = m.Env.PyDict_SetItem(m, SI, qv, gO)
	a = m.M
	if SJ < qw {
		jy = fN
		jz = qu
		jA = gO
		jB = qw
		goto B
	}
	qx = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < qx {
		goto bM
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = qy
	if qy != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bM:
	qz = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < qz {
		goto bN
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = qA
	if qA != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bN:
	kk = m.G1
	ajo = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ajo
	ajp = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ajp
	ajq = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ajq
	SK = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[30])))
	gP = Fn942(m, SK, b+48, 6)
	a = m.M
	if gP != 0 {
		goto gq
	}
	fH = 8
	fI = 0
	goto q
B:
	ei = 0
	Lw = jy
	Lx = ei
	Ly = jz
	Lz = ei
	LA = ei
	LB = ei
	LC = ei
	LD = jA
	LE = ei
	LF = jB
	LG = ei
	LH = ei
	LI = ei
	LJ = ei
	goto bz
gq:
	lV = m.G1
	ajr = *(*int64)(unsafe.Add(a, uint32(lV)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ajr
	ajs = *(*int64)(unsafe.Add(a, uint32(lV)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ajs
	ajt = *(*int64)(unsafe.Add(a, uint32(lV)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ajt
	lW = 0
gr:
	qB = *(*int32)(unsafe.Add(a, uint32(b+48+lW)))
	gQ = Fn943(m, gP, qB)
	a = m.M
	if gQ == 0 {
		goto bO
	}
	SL = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[1])))
	SN = m.Env.PyDict_SetItem(m, SM, qB, gQ)
	a = m.M
	if SN < 0 {
		goto bO
	}
	qC = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < qC {
		goto bP
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = qD
	if qD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
bP:
	qE = lW + 4
	if qE != 24 {
		lW = qE
		goto gr
	}
	qF = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < qF {
		goto bQ
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = qG
	if qG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
bQ:
	qH = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SO
	SP = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[32])))
	fO = Fn942(m, SP, b+48, 1)
	a = m.M
	if fO != 0 {
		goto gs
	}
	cM = 9
	cN = 0
f:
	nM = 0
	lo = 1
	lp = nM
	lq = cM
	lr = nM
	ls = nM
	lt = cN
	goto ad
C:
	nR = 0
	K4 = ju
	K5 = jv
	K6 = jw
	K7 = nR
	K8 = nR
	K9 = nR
	La = jx
	goto bJ
O:
	dc = 0
	LK = lf
	LL = dc
	LM = lg
	LN = dc
	LO = dc
	LP = dc
	LQ = dc
	LR = lh
	LS = dc
	LT = dc
	LU = dc
	LV = dc
	LW = dc
	LX = dc
	LY = li
	goto by
aD:
	le = 0
	Lb = nN
	Lc = le
	Ld = nO
	Le = nP
	Lf = le
	Lg = le
	Lh = le
	Li = nQ
	goto bI
D:
	K2 = 0
	Mc = jr
	Md = K2
	Me = js
	Mf = jt
	Mg = K2
	goto gi
P:
	jr = lc
	js = ld
	jt = 0
	goto D
gs:
	qI = 9
	SQ = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[31])))
	gR = Fn943(m, fO, qJ)
	a = m.M
	if gR == 0 {
		dd = fO
		de = qI
		goto e
	}
	qK = 0
	SR = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[1])))
	ST = m.Env.PyDict_SetItem(m, SS, qJ, gR)
	a = m.M
	if ST < qK {
		jy = fO
		jz = qI
		jA = gR
		jB = qK
		goto B
	}
	qL = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < qL {
		goto bR
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = qM
	if qM != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
bR:
	qN = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < qN {
		goto bS
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = qO
	if qO != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
bS:
	bL = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SU
	SV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = SV
	SW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = SW
	SX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = SX
	SY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = SY
	aju = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aju
	ajv = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajv
	SZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = SZ
	S0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S0
	ajw = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ajw
	ajx = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ajx
	S1 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S1
	S2 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S2
	S3 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S3
	S4 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[47])))
	gS = Fn942(m, S4, b+48, 18)
	a = m.M
	if gS != 0 {
		goto gt
	}
	cM = 10
	cN = 0
	goto f
bO:
	ju = gP
	jv = 0
	jw = 8
	jx = gQ
	goto C
gt:
	bZ = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S5
	S6 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S6
	S7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S7
	S8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S8
	S9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S9
	ajy = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajy
	ajz = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajz
	Ta = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ta
	Tb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Tb
	ajA = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ajA
	ajB = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ajB
	Tc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Tc
	Td = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Td
	Te = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Te
	lX = 0
gu:
	qP = *(*int32)(unsafe.Add(a, uint32(b+48+lX)))
	gT = Fn943(m, gS, qP)
	a = m.M
	if gT == 0 {
		goto bT
	}
	Tf = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[1])))
	Th = m.Env.PyDict_SetItem(m, Tg, qP, gT)
	a = m.M
	if Th < 0 {
		goto bT
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < qQ {
		goto bU
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = qR
	if qR != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
bU:
	qS = lX + 4
	if qS != 72 {
		lX = qS
		goto gu
	}
	qT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < qT {
		goto bV
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = qU
	if qU != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
bV:
	qV = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ti
	Tj = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[49])))
	fP = Fn942(m, Tj, b+48, 1)
	a = m.M
	if fP != 0 {
		goto gv
	}
	cM = 30
	cN = 0
	goto f
bW:
	r7 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < r7 {
		goto bX
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = r8
	if r8 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bX:
	if r6 == 0 {
		goto Q
	}
	r9 = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UD
	UE = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[51])))
	fS = Fn942(m, UE, b+48, 1)
	a = m.M
	if fS != 0 {
		goto gw
	}
	cM = 86
	cN = r3
	goto f
bY:
	ju = g4
	jv = 0
	jw = 72
	jx = g5
	goto C
bZ:
	ju = g2
	jv = 0
	jw = 51
	jx = g3
	goto C
b0:
	ju = gX
	jv = 0
	jw = 34
	jx = gY
	goto C
bT:
	ju = gS
	jv = 0
	jw = 10
	jx = gT
	goto C
gv:
	qW = 30
	Tk = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[48])))
	gU = Fn943(m, fP, qX)
	a = m.M
	if gU == 0 {
		dd = fP
		de = qW
		goto e
	}
	qY = 0
	Tl = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(Tl)+uint32(_consts[1])))
	Tn = m.Env.PyDict_SetItem(m, Tm, qX, gU)
	a = m.M
	if Tn < qY {
		jy = fP
		jz = qW
		jA = gU
		jB = qY
		goto B
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < qZ {
		goto b1
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = q0
	if q0 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
b1:
	q1 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < q1 {
		goto b2
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = q2
	if q2 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
b2:
	lY = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = To
	Tp = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Tp
	Tq = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[54])))
	dH = Fn942(m, Tq, b+48, 2)
	a = m.M
	if dH == 0 {
		cM = 32
		cN = 0
		goto f
	}
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[53])))
	kl = 32
	q5 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[52])))
	gV = Fn943(m, dH, q5)
	a = m.M
	if gV == 0 {
		dd = dH
		de = kl
		goto e
	}
	q6 = 0
	Tr = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[1])))
	Tt = m.Env.PyDict_SetItem(m, Ts, q5, gV)
	a = m.M
	if Tt < q6 {
		jC = dH
		jD = kl
		jE = q6
		jF = gV
		goto A
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < q7 {
		goto b3
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = q8
	if q8 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
b3:
	gW = Fn943(m, dH, q4)
	a = m.M
	if gW == 0 {
		dd = dH
		de = kl
		goto e
	}
	q9 = 0
	Tu = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[1])))
	Tw = m.Env.PyDict_SetItem(m, Tv, q4, gW)
	a = m.M
	if Tw < q9 {
		jy = dH
		jz = kl
		jA = gW
		jB = q9
		goto B
	}
	ra = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ra {
		goto b4
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = rb
	if rb != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
b4:
	rc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < rc {
		goto b5
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = rd
	if rd != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
b5:
	ek = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Tx
	ajC = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ajC
	ajD = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ajD
	ajE = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajE
	ajF = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajF
	ajG = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ajG
	Ty = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ty
	Tz = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Tz
	TA = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[63])))
	gX = Fn942(m, TA, b+48, 13)
	a = m.M
	if gX == 0 {
		cM = 34
		cN = 0
		goto f
	}
	eZ = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TB
	ajH = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ajH
	ajI = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ajI
	ajJ = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajJ
	ajK = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajK
	ajL = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ajL
	TC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = TC
	TD = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = TD
	lZ = 0
gx:
	re = *(*int32)(unsafe.Add(a, uint32(b+48+lZ)))
	gY = Fn943(m, gX, re)
	a = m.M
	if gY == 0 {
		goto b0
	}
	TE = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[1])))
	TG = m.Env.PyDict_SetItem(m, TF, re, gY)
	a = m.M
	if TG < 0 {
		goto b0
	}
	rf = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < rf {
		goto b6
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = rg
	if rg != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
b6:
	rh = lZ + 4
	if rh != 52 {
		lZ = rh
		goto gx
	}
	ri = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < ri {
		goto b7
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = rj
	if rj != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
b7:
	rk = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TH
	TI = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[65])))
	fQ = Fn942(m, TI, b+48, 1)
	a = m.M
	if fQ == 0 {
		cM = 49
		cN = 0
		goto f
	}
	rl = 49
	TJ = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[64])))
	gZ = Fn943(m, fQ, rm)
	a = m.M
	if gZ == 0 {
		dd = fQ
		de = rl
		goto e
	}
	rn = 0
	TK = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[1])))
	TM = m.Env.PyDict_SetItem(m, TL, rm, gZ)
	a = m.M
	if TM < rn {
		jy = fQ
		jz = rl
		jA = gZ
		jB = rn
		goto B
	}
	ro = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < ro {
		goto b8
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = rp
	if rp != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
b8:
	rq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < rq {
		goto b9
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = rr
	if rr != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
b9:
	l1 = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TN
	TO = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TO
	TP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[68])))
	dI = Fn942(m, TP, b+48, 2)
	a = m.M
	if dI == 0 {
		cM = 50
		cN = 0
		goto f
	}
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[67])))
	km = 50
	ru = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[66])))
	g0 = Fn943(m, dI, ru)
	a = m.M
	if g0 == 0 {
		dd = dI
		de = km
		goto e
	}
	rv = 0
	TQ = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[1])))
	TS = m.Env.PyDict_SetItem(m, TR, ru, g0)
	a = m.M
	if TS < rv {
		jC = dI
		jD = km
		jE = rv
		jF = g0
		goto A
	}
	rw = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < rw {
		goto ca
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = rx
	if rx != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
ca:
	g1 = Fn943(m, dI, rt)
	a = m.M
	if g1 == 0 {
		dd = dI
		de = km
		goto e
	}
	ry = 0
	TT = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[1])))
	TV = m.Env.PyDict_SetItem(m, TU, rt, g1)
	a = m.M
	if TV < ry {
		lf = dI
		lg = km
		lh = g1
		li = ry
		goto O
	}
	rz = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < rz {
		goto cb
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = rA
	if rA != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
cb:
	rB = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < rB {
		goto cc
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = rC
	if rC != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cc:
	cv = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TW
	ajM = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ajM
	ajN = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ajN
	ajO = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajO
	ajP = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajP
	ajQ = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ajQ
	ajR = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ajR
	ajS = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ajS
	TX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = TX
	ajT = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ajT
	TY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = TY
	TZ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[80])))
	g2 = Fn942(m, TZ, b+48, 19)
	a = m.M
	if g2 == 0 {
		cM = 51
		cN = 0
		goto f
	}
	cS = m.G1
	T0 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T0
	ajU = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ajU
	ajV = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ajV
	ajW = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajW
	ajX = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajX
	ajY = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ajY
	ajZ = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ajZ
	aj0 = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aj0
	T1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T1
	aj1 = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj1
	T2 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T2
	l2 = 0
gy:
	rD = *(*int32)(unsafe.Add(a, uint32(b+48+l2)))
	g3 = Fn943(m, g2, rD)
	a = m.M
	if g3 == 0 {
		goto bZ
	}
	T3 = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[1])))
	T5 = m.Env.PyDict_SetItem(m, T4, rD, g3)
	a = m.M
	if T5 < 0 {
		goto bZ
	}
	rE = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < rE {
		goto cd
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = rF
	if rF != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
cd:
	rG = l2 + 4
	if rG != 76 {
		l2 = rG
		goto gy
	}
	rH = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < rH {
		goto ce
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = rI
	if rI != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
ce:
	e0 = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T6
	T7 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T7
	T8 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T8
	T9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T9
	Ua = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ua
	aj2 = *(*int64)(unsafe.Add(a, uint32(e0)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aj2
	aj3 = *(*int64)(unsafe.Add(a, uint32(e0)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aj3
	Ub = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[88])))
	g4 = Fn942(m, Ub, b+48, 9)
	a = m.M
	if g4 == 0 {
		cM = 72
		cN = 0
		goto f
	}
	fR = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Uc
	Ud = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ud
	Ue = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ue
	Uf = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Uf
	Ug = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ug
	aj4 = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aj4
	aj5 = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aj5
	l3 = 0
gz:
	rJ = *(*int32)(unsafe.Add(a, uint32(b+48+l3)))
	g5 = Fn943(m, g4, rJ)
	a = m.M
	if g5 == 0 {
		goto bY
	}
	Uh = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[1])))
	Uj = m.Env.PyDict_SetItem(m, Ui, rJ, g5)
	a = m.M
	if Uj < 0 {
		goto bY
	}
	rK = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < rK {
		goto cf
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = rL
	if rL != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
cf:
	rM = l3 + 4
	if rM != 36 {
		l3 = rM
		goto gz
	}
	rN = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < rN {
		goto cg
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = rO
	if rO != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
cg:
	kn = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Uk
	Ul = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ul
	Um = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Um
	Un = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[92])))
	cb = Fn942(m, Un, b+48, 3)
	a = m.M
	if cb == 0 {
		cM = 83
		cN = 0
		goto f
	}
	l4 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[91])))
	rQ = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[90])))
	g6 = 83
	rR = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[89])))
	g7 = Fn943(m, cb, rR)
	a = m.M
	if g7 == 0 {
		dd = cb
		de = g6
		goto e
	}
	rS = 0
	Uo = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[1])))
	Uq = m.Env.PyDict_SetItem(m, Up, rR, g7)
	a = m.M
	if Uq < rS {
		nN = cb
		nO = g6
		nP = rS
		nQ = g7
		goto aD
	}
	rT = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < rT {
		goto ch
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = rU
	if rU != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
ch:
	g8 = Fn943(m, cb, rQ)
	a = m.M
	if g8 == 0 {
		lc = cb
		ld = g6
		goto P
	}
	rV = 0
	Ur = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[1])))
	Ut = m.Env.PyDict_SetItem(m, Us, rQ, g8)
	a = m.M
	if Ut < rV {
		nN = cb
		nO = g6
		nP = rV
		nQ = g8
		goto aD
	}
	rW = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < rW {
		goto ci
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = rX
	if rX != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ci:
	g9 = Fn943(m, cb, rP)
	a = m.M
	if g9 == 0 {
		lc = cb
		ld = g6
		goto P
	}
	rY = 0
	Uu = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[1])))
	Uw = m.Env.PyDict_SetItem(m, Uv, rP, g9)
	a = m.M
	if Uw < rY {
		lf = cb
		lg = g6
		lh = g9
		li = rY
		goto O
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < rZ {
		goto cj
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = r0
	if r0 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cj:
	r1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < r1 {
		goto ck
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = r2
	if r2 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ck:
	r3 = 0
	Ux = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[33])))
	dJ = Fn944(m, Uy)
	a = m.M
	if dJ == 0 {
		cM = 85
		cN = r3
		goto f
	}
	Uz = m.G23
	if dJ == Uz {
		goto cl
	}
	UA = m.G24
	if dJ == UA {
		goto cl
	}
	UB = m.G5
	if dJ != UB {
		goto gA
	}
cl:
	UC = m.G23
	r6 = base.B2i32(dJ == UC)
	goto bW
gA:
	r4 = 0
	r5 = m.Env.PyObject_IsTrue(m, dJ)
	a = m.M
	if r4 <= r5 {
		r6 = r5
		goto bW
	}
	jr = dJ
	js = 85
	jt = r4
	goto D
t:
	lb = 0
	N2 = 1
	N3 = lb
	N4 = gB
	N5 = gC
	N6 = lb
	N7 = lb
	N8 = lb
	goto fv
Q:
	sp = 0
	l5 = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[1])))
	UQ = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[93])))
	UR = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[94])))
	US = m.Env.PyDict_SetItem(m, UP, UQ, UR)
	a = m.M
	if sp <= US {
		goto gB
	}
	gB = 89
	gC = sp
	goto t
gw:
	sa = 86
	UF = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[50])))
	ha = Fn943(m, fS, sb)
	a = m.M
	if ha == 0 {
		lc = fS
		ld = sa
		goto P
	}
	sc = 0
	UG = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[1])))
	UI = m.Env.PyDict_SetItem(m, UH, sb, ha)
	a = m.M
	if UI < sc {
		lf = fS
		lg = sa
		lh = ha
		li = sc
		goto O
	}
	sd = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < sd {
		goto cm
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = se
	if se != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
cm:
	sf = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < sf {
		goto cn
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = sg
	if sg != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cn:
	sh = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UJ
	UK = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[96])))
	fT = Fn942(m, UK, b+48, 1)
	a = m.M
	if fT == 0 {
		gB = 87
		gC = 0
		goto t
	}
	si = 87
	UL = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[95])))
	hb = Fn943(m, fT, sj)
	a = m.M
	if hb == 0 {
		lc = fT
		ld = si
		goto P
	}
	sk = 0
	UM = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[1])))
	UO = m.Env.PyDict_SetItem(m, UN, sj, hb)
	a = m.M
	if UO < sk {
		lf = fT
		lg = si
		lh = hb
		li = sk
		goto O
	}
	sl = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < sl {
		goto co
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = sm
	if sm != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
co:
	sn = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < sn {
		goto Q
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = so
	if so != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	goto Q
gB:
	l6 = 0
	l7 = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[1])))
	UU = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[97])))
	UV = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[98])))
	UW = m.Env.PyDict_SetItem(m, UT, UU, UV)
	a = m.M
	if !(l6 <= UW) {
		gB = 90
		gC = l6
		goto t
	}
	UX = m.G1
	UY = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[45])))
	cw = Fn944(m, UY)
	a = m.M
	if cw == 0 {
		gB = 92
		gC = l6
		goto t
	}
	e1 = 0
	fU = 92
	UZ = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[99])))
	e2 = Fn944(m, U0)
	a = m.M
	if e2 == e1 {
		jo = cw
		jp = fU
		jq = e1
		goto E
	}
	sq = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	U1 = m.G9
	U2 = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[95])))
	if sq == U1 {
		goto gC
	}
	U3 = m.G33
	if sq != U3 {
		goto gD
	}
gC:
	U4 = Fn945(m, e2, sr)
	a = m.M
	dK = U4
gE:
	if dK == 0 {
		nN = cw
		nO = fU
		nP = e1
		nQ = e2
		goto aD
	}
	ss = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ss {
		goto cp
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = st
	if st != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cp:
	U6 = m.G1
	U7 = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[99])))
	fV = Fn944(m, U7)
	a = m.M
	if fV != 0 {
		goto gF
	}
	ko = 0
	Kv = cw
	Kw = ko
	Kx = fU
	Ky = e1
	Kz = ko
	KA = ko
	KB = ko
	KC = dK
gG:
	bK = 0
	KD = Kv
	KE = Kw
	KF = Kx
	KG = Ky
	KH = Kz
	KI = KA
	KJ = KB
	KK = bK
	KL = bK
	KM = bK
	KN = bK
	KO = bK
	KP = bK
	KQ = bK
	KR = KC
	KS = bK
	KT = bK
	KU = bK
	KV = bK
	KW = bK
	KX = bK
	KY = bK
	KZ = bK
	K0 = bK
gH:
	K1 = 0
	g = KD
	i = b
	j = KE
	k = KF
	l = KG
	n = KH
	o = KI
	p = KJ
	q = K1
	r = KK
	s = KL
	t = KM
	u = KN
	v = KO
	w = KP
	x = KQ
	y = KR
	z = K1
	A = KS
	B = KT
	C = KU
	D = KV
	E = KW
	F = KX
	G = KY
	H = KZ
	I = K0
	goto a
E:
	la = 0
	Mn = jo
	Mo = la
	Mp = jp
	Mq = jq
	Mr = la
	Ms = la
	Mt = la
	goto gk
gD:
	U5 = m.Env.PyObject_GetItem(m, e2, sr)
	a = m.M
	dK = U5
	goto gE
gF:
	U8 = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[25])))
	hc = Fn944(m, U9)
	a = m.M
	if hc == 0 {
		ay = 0
		g = cw
		i = b
		j = ay
		k = fU
		l = e1
		n = ay
		o = ay
		p = ay
		q = fV
		r = ay
		s = ay
		t = ay
		u = ay
		v = ay
		w = ay
		x = ay
		y = dK
		z = ay
		A = ay
		B = ay
		C = ay
		D = ay
		E = ay
		F = ay
		G = ay
		H = ay
		I = ay
		goto a
	}
	hd = Fn946(m, fV, hc)
	a = m.M
	if hd == 0 {
		aG = 0
		g = cw
		i = b
		j = aG
		k = fU
		l = e1
		n = aG
		o = aG
		p = aG
		q = fV
		r = aG
		s = aG
		t = aG
		u = aG
		v = aG
		w = aG
		x = aG
		y = dK
		z = hc
		A = aG
		B = aG
		C = aG
		D = aG
		E = aG
		F = aG
		G = aG
		H = aG
		I = aG
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < su {
		goto cq
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = sv
	if sv != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cq:
	sw = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < sw {
		goto cr
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = sx
	if sx != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	he = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if he != 0 {
		goto gI
	}
	kp = 0
	Km = cw
	Kn = kp
	Ko = fU
	Kp = e1
	Kq = kp
	Kr = kp
	Ks = kp
	Kt = dK
	Ku = hd
gJ:
	bX = 0
	KD = Km
	KE = Kn
	KF = Ko
	KG = Kp
	KH = Kq
	KI = Kr
	KJ = Ks
	KK = bX
	KL = bX
	KM = bX
	KN = bX
	KO = bX
	KP = bX
	KQ = bX
	KR = Kt
	KS = bX
	KT = bX
	KU = bX
	KV = bX
	KW = bX
	KX = bX
	KY = bX
	KZ = bX
	K0 = Ku
	goto gH
gI:
	sy = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < sy {
		goto cs
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = sz
	if sz != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cs:
	sA = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < sA {
		goto ct
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = sB
	if sB != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
ct:
	hf = Fn946(m, cw, he)
	a = m.M
	if hf != 0 {
		goto gK
	}
	kq = 0
	IV = cw
	IW = kq
	IX = fU
	IY = e1
	IZ = kq
	I0 = kq
	I1 = kq
	I2 = he
gL:
	bJ = 0
	nU = IV
	nV = b
	nW = IW
	nX = IX
	nY = IY
	nZ = IZ
	n0 = I0
	n1 = I1
	n2 = bJ
	n3 = bJ
	n4 = bJ
	n5 = bJ
	n6 = bJ
	n7 = bJ
	n8 = bJ
	n9 = I2
	oa = bJ
	ob = bJ
	oc = bJ
	od = bJ
	oe = bJ
	of = bJ
	og = bJ
	oh = bJ
	oi = bJ
	goto bs
cu:
	gA = 0
	jJ = J5
	jK = b
	jL = J6
	jM = J7
	jN = J8
	jO = J9
	jP = Ka
	jQ = Kb
	jR = Kc
	jS = Kd
	jT = Ke
	jU = Kf
	jV = Kg
	jW = Kh
	jX = Ki
	jY = Kj
	jZ = Kk
	j0 = gA
	j1 = gA
	j2 = gA
	j3 = gA
	j4 = gA
	j5 = gA
	j6 = gA
	j7 = Kl
	goto K
cv:
	hW = 0
	jJ = JN
	jK = b
	jL = JO
	jM = JP
	jN = JQ
	jO = JR
	jP = JS
	jQ = JT
	jR = JU
	jS = JV
	jT = JW
	jU = JX
	jV = JY
	jW = JZ
	jX = J0
	jY = J1
	jZ = J2
	j0 = J3
	j1 = J4
	j2 = hW
	j3 = hW
	j4 = hW
	j5 = hW
	j6 = hW
	j7 = hW
	goto K
cw:
	JN = Jw
	JO = Jx
	JP = Jy
	JQ = Jz
	JR = JA
	JS = JB
	JT = JC
	JU = JD
	JV = JE
	JW = JF
	JX = JG
	JY = JH
	JZ = JI
	J0 = JJ
	J1 = JK
	J2 = JL
	J3 = JM
	J4 = 0
	goto cv
cx:
	Jw = Jg
	Jx = Jh
	Jy = Ji
	Jz = Jj
	JA = Jk
	JB = Jl
	JC = Jm
	JD = Jn
	JE = Jo
	JF = Jp
	JG = Jq
	JH = Jr
	JI = Js
	JJ = Jt
	JK = Ju
	JL = Jv
	JM = 0
	goto cw
cy:
	gz = 0
	Jg = I7
	Jh = I8
	Ji = I9
	Jj = Ja
	Jk = Jb
	Jl = Jc
	Jm = Jd
	Jn = gz
	Jo = gz
	Jp = Je
	Jq = gz
	Jr = gz
	Js = gz
	Jt = gz
	Ju = Jf
	Jv = gz
	goto cx
cz:
	jn = 0
	I7 = 1
	I8 = jn
	I9 = I4
	Ja = I5
	Jb = jn
	Jc = jn
	Jd = jn
	Je = jn
	Jf = I6
	goto cy
cA:
	gB = I3
	gC = 0
	goto t
u:
	cu = 0
	Jw = 1
	Jx = cu
	Jy = ma
	Jz = cu
	JA = cu
	JB = cu
	JC = cu
	JD = cu
	JE = cu
	JF = cu
	JG = cu
	JH = cu
	JI = cu
	JJ = cu
	JK = bm
	JL = cu
	JM = gy
	goto cw
gK:
	sC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < sC {
		goto cB
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = sD
	if sD != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cB:
	sE = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < sE {
		goto cC
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = sF
	if sF != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
cC:
	sG = 0
	sH = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[1])))
	Vb = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[100])))
	Vc = m.Env.PyDict_SetItem(m, Va, Vb, hf)
	a = m.M
	if sG <= Vc {
		goto gM
	}
	cx = 0
	sK = 1
	sL = cx
	sM = 92
	sN = sG
	sO = cx
	sP = cx
	sQ = cx
	sR = cx
	sS = cx
	sT = cx
	sU = cx
	sV = cx
	sW = cx
	sX = cx
	sY = cx
	sZ = hf
gN:
	fX = 0
	PH = sK
	PI = b
	PJ = sL
	PK = sM
	PL = sN
	PM = sO
	PN = sP
	PO = sQ
	PP = sR
	PQ = sS
	PR = sT
	PS = sU
	PT = sV
	PU = sW
	PV = sX
	PW = sY
	PX = fX
	PY = fX
	PZ = fX
	P0 = fX
	P1 = fX
	P2 = fX
	P3 = fX
	P4 = sZ
	goto fD
gO:
	hh = Fn946(m, fW, hg)
	a = m.M
	if hh != 0 {
		goto gP
	}
	cA = 0
	J5 = 1
	J6 = cA
	J7 = l9
	J8 = cA
	J9 = cA
	Ka = cA
	Kb = cA
	Kc = cA
	Kd = cA
	Ke = cA
	Kf = cA
	Kg = cA
	Kh = cA
	Ki = cA
	Kj = hg
	Kk = l8
	Kl = fW
	goto cu
gM:
	sI = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < sI {
		goto cD
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = sJ
	if sJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
cD:
	l8 = 0
	l9 = 93
	Vd = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[101])))
	fW = Fn944(m, Ve)
	a = m.M
	if fW == 0 {
		cy = 0
		OP = 1
		OQ = b
		OR = cy
		OS = l9
		OT = cy
		OU = cy
		OV = cy
		OW = cy
		OX = cy
		OY = cy
		OZ = cy
		O0 = cy
		O1 = cy
		O2 = cy
		O3 = cy
		O4 = l8
		goto fA
	}
	Vf = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[100])))
	hg = Fn944(m, Vg)
	a = m.M
	if hg != 0 {
		goto gO
	}
	cz = 0
	sK = 1
	sL = cz
	sM = l9
	sN = cz
	sO = cz
	sP = cz
	sQ = cz
	sR = cz
	sS = cz
	sT = cz
	sU = cz
	sV = cz
	sW = cz
	sX = cz
	sY = l8
	sZ = fW
	goto gN
gP:
	s0 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < s0 {
		goto cE
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = s1
	if s1 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
cE:
	s2 = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < s2 {
		goto cF
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = s3
	if s3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
cF:
	s4 = 0
	s5 = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[1])))
	Vi = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[102])))
	Vj = m.Env.PyDict_SetItem(m, Vh, Vi, hh)
	a = m.M
	if !(s4 <= Vj) {
		jr = hh
		js = 93
		jt = s4
		goto D
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < s6 {
		goto cG
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = s7
	if s7 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
cG:
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		gB = 96
		gC = 0
		goto t
	}
	s8 = 0
	h3 = 96
	s9 = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[103])))
	Vl = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[104])))
	Vm = m.Env.PyDict_SetItem(m, bM, Vk, Vl)
	a = m.M
	if Vm < s8 {
		jo = bM
		jp = h3
		jq = s8
		goto E
	}
	ta = 0
	tb = m.G1
	Vn = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[105])))
	Vo = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[106])))
	Vp = m.Env.PyDict_SetItem(m, bM, Vn, Vo)
	a = m.M
	if Vp < ta {
		jo = bM
		jp = h3
		jq = ta
		goto E
	}
	tc = 0
	td = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[107])))
	Vr = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[108])))
	Vs = m.Env.PyDict_SetItem(m, bM, Vq, Vr)
	a = m.M
	if Vs < tc {
		jo = bM
		jp = h3
		jq = tc
		goto E
	}
	te = 0
	tf = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[109])))
	Vu = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[110])))
	Vv = m.Env.PyDict_SetItem(m, bM, Vt, Vu)
	a = m.M
	if Vv < te {
		jo = bM
		jp = h3
		jq = te
		goto E
	}
	tg = 0
	h4 = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[111])))
	Vx = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[112])))
	Vy = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[1])))
	Vz = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[113])))
	e3 = Fn947(m, h4+682496, Vw, tg, Vx, Vy, Vz)
	a = m.M
	if e3 == 0 {
		cT = 0
		MZ = bM
		M0 = b
		M1 = cT
		M2 = h3
		M3 = cT
		M4 = cT
		M5 = cT
		M6 = cT
		M7 = cT
		M8 = cT
		M9 = cT
		Na = cT
		Nb = cT
		Nc = cT
		Nd = tg
		goto gc
	}
	VA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+76)) = bM
	h5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < h5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = h5 + 1
	if h5 == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = h5
	if h5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aE:
	th = 0
	ti = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[1])))
	VC = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[111])))
	VD = m.Env.PyDict_SetItem(m, VB, VC, e3)
	a = m.M
	if !(th <= VD) {
		I4 = 96
		I5 = th
		I6 = e3
		goto cz
	}
	tj = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < tj {
		goto cH
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = tk
	if tk != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
cH:
	ma = 109
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		I3 = ma
		goto cA
	}
	tl = 0
	tm = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[114])))
	VF = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[115])))
	VG = m.Env.PyDict_SetItem(m, bm, VE, VF)
	a = m.M
	if !(tl <= VG) {
		cB = 0
		Jg = 1
		Jh = cB
		Ji = ma
		Jj = cB
		Jk = cB
		Jl = cB
		Jm = cB
		Jn = cB
		Jo = cB
		Jp = cB
		Jq = cB
		Jr = cB
		Js = cB
		Jt = cB
		Ju = bm
		Jv = tl
		goto cx
	}
	tn = 0
	to = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[116])))
	VI = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[117])))
	VJ = m.Env.PyDict_SetItem(m, bm, VH, VI)
	a = m.M
	if VJ < tn {
		gy = tn
		goto u
	}
	tp = 0
	tq = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[118])))
	VL = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[119])))
	VM = m.Env.PyDict_SetItem(m, bm, VK, VL)
	a = m.M
	if VM < tp {
		gy = tp
		goto u
	}
	tr = 0
	ts = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[120])))
	VO = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[119])))
	VP = m.Env.PyDict_SetItem(m, bm, VN, VO)
	a = m.M
	if VP < tr {
		gy = tr
		goto u
	}
	tt = 0
	tu = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[121])))
	VR = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[119])))
	VS = m.Env.PyDict_SetItem(m, bm, VQ, VR)
	a = m.M
	if VS < tt {
		gy = tt
		goto u
	}
	tv = 0
	tw = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[122])))
	VU = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[123])))
	VV = m.Env.PyDict_SetItem(m, bm, VT, VU)
	a = m.M
	if VV < tv {
		gy = tv
		goto u
	}
	tx = 0
	ty = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[109])))
	VX = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[108])))
	VY = m.Env.PyDict_SetItem(m, bm, VW, VX)
	a = m.M
	if VY < tx {
		gy = tx
		goto u
	}
	mb = 0
	h6 = m.G1
	VZ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[124])))
	V0 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[112])))
	V1 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[1])))
	V2 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[125])))
	cc = Fn947(m, h6+682512, VZ, mb, V0, V1, V2)
	a = m.M
	if cc == mb {
		gy = mb
		goto u
	}
	V3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	kr = 0
	V4 = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[126])))
	tz = m.Env.PyObject_CallObject(m, V5, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+56)) = tz
	tA = 109
	if tz == kr {
		hS = cc
		hT = tA
		hU = kr
		hV = bm
		goto F
	}
	V6 = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(V6)+uint32(_consts[97])))
	tB = Fn944(m, V7)
	a = m.M
	if tB != 0 {
		goto gQ
	}
	hS = cc
	hT = 116
	hU = kr
	hV = bm
F:
	nL = 0
	IO = hS
	IP = nL
	IQ = hT
	IR = hU
	IS = nL
	IT = nL
	IU = hV
gR:
	IV = IO
	IW = IP
	IX = IQ
	IY = 0
	IZ = IR
	I0 = IS
	I1 = IT
	I2 = IU
	goto gL
gQ:
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = bm
	V8 = *(*int32)(unsafe.Add(a, uint32(cc)+56))
	*(*int32)(unsafe.Add(a, uint32(V8)+8)) = tB
	V9 = m.G2
	*(*int32)(unsafe.Add(a, uint32(cc)+72)) = V9 + 379
	h7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h7 + 1
	if h7 == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h7
	if h7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aF:
	tC = 0
	tD = m.G1
	Wa = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[1])))
	Wb = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[124])))
	Wc = m.Env.PyDict_SetItem(m, Wa, Wb, cc)
	a = m.M
	if !(tC <= Wc) {
		cC = 0
		Ne = cc
		Nf = b
		Ng = cC
		Nh = tA
		Ni = cC
		Nj = cC
		Nk = cC
		Nl = cC
		Nm = cC
		Nn = cC
		No = cC
		Np = cC
		Nq = cC
		Nr = cC
		Ns = cC
		Nt = tC
		goto gd
	}
	tE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < tE {
		goto cI
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = tF
	if tF != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cI:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		gB = 162
		gC = 0
		goto t
	}
	tG = 0
	fY = 162
	tH = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[127])))
	We = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[128])))
	Wf = m.Env.PyDict_SetItem(m, aQ, Wd, We)
	a = m.M
	if Wf < tG {
		c9 = aQ
		da = fY
		db = tG
		goto g
	}
	tI = 0
	tJ = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[116])))
	Wh = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[117])))
	Wi = m.Env.PyDict_SetItem(m, aQ, Wg, Wh)
	a = m.M
	if Wi < tI {
		c9 = aQ
		da = fY
		db = tI
		goto g
	}
	tK = 0
	tL = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[121])))
	Wk = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[119])))
	Wl = m.Env.PyDict_SetItem(m, aQ, Wj, Wk)
	a = m.M
	if Wl < tK {
		c9 = aQ
		da = fY
		db = tK
		goto g
	}
	tM = 0
	tN = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[122])))
	Wn = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[123])))
	Wo = m.Env.PyDict_SetItem(m, aQ, Wm, Wn)
	a = m.M
	if Wo < tM {
		c9 = aQ
		da = fY
		db = tM
		goto g
	}
	tO = 0
	tP = m.G1
	Wp = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[109])))
	Wq = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[108])))
	Wr = m.Env.PyDict_SetItem(m, aQ, Wp, Wq)
	a = m.M
	if Wr < tO {
		c9 = aQ
		da = fY
		db = tO
		goto g
	}
	mc = 0
	h8 = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[129])))
	Wt = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[112])))
	Wu = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	Wv = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[130])))
	cd = Fn947(m, h8+682528, Ws, mc, Wt, Wu, Wv)
	a = m.M
	if cd == mc {
		c9 = aQ
		da = fY
		db = mc
		goto g
	}
	Ww = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	ks = 0
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[126])))
	tQ = m.Env.PyObject_CallObject(m, Wy, ks)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+56)) = tQ
	if tQ == ks {
		hS = aQ
		hT = fY
		hU = ks
		hV = cd
		goto F
	}
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[97])))
	tR = Fn944(m, WA)
	a = m.M
	if tR != 0 {
		goto gS
	}
	hS = aQ
	hT = 166
	hU = ks
	hV = cd
	goto F
g:
	jm = 0
	Mu = c9
	Mv = jm
	Mw = da
	Mx = jm
	My = jm
	Mz = jm
	MA = jm
	MB = db
	goto gl
gS:
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = aQ
	WB = *(*int32)(unsafe.Add(a, uint32(cd)+56))
	*(*int32)(unsafe.Add(a, uint32(WB)+8)) = tR
	WC = m.G2
	*(*int32)(unsafe.Add(a, uint32(cd)+72)) = WC + 380
	h9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h9 + 1
	if h9 == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h9
	if h9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aG:
	tS = 0
	tT = m.G1
	WD = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[1])))
	WE = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[129])))
	WF = m.Env.PyDict_SetItem(m, WD, WE, cd)
	a = m.M
	if !(tS <= WF) {
		I4 = 162
		I5 = tS
		I6 = cd
		goto cz
	}
	tU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < tU {
		goto cJ
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = tV
	if tV != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cJ:
	ia = 200
	ce = m.Env.PyDict_New(m)
	a = m.M
	if ce == 0 {
		I3 = ia
		goto cA
	}
	tW = 0
	tX = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[105])))
	WH = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[62])))
	WI = m.Env.PyDict_SetItem(m, ce, WG, WH)
	a = m.M
	if WI < tW {
		jj = ia
		jk = ce
		jl = tW
		goto G
	}
	tY = 0
	tZ = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[131])))
	WK = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[117])))
	WL = m.Env.PyDict_SetItem(m, ce, WJ, WK)
	a = m.M
	if WL < tY {
		jj = ia
		jk = ce
		jl = tY
		goto G
	}
	t0 = 0
	t1 = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[109])))
	WN = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[132])))
	WO = m.Env.PyDict_SetItem(m, ce, WM, WN)
	a = m.M
	if WO < t0 {
		jj = ia
		jk = ce
		jl = t0
		goto G
	}
	md = 0
	ib = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[133])))
	WQ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[112])))
	WR = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[1])))
	WS = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[134])))
	el = Fn947(m, ib+682544, WP, md, WQ, WR, WS)
	a = m.M
	if el == md {
		jj = ia
		jk = ce
		jl = md
		goto G
	}
	WT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
	a = m.M
	WU = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(el)+64)) = me
	t2 = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < t2 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(me))) = t2 + 1
gT:
	*(*int32)(unsafe.Add(a, uint32(el)+76)) = ce
	ic = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ic {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ic + 1
	if ic == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ic
	if ic != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aH:
	t3 = 0
	t4 = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[1])))
	WW = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[133])))
	WX = m.Env.PyDict_SetItem(m, WV, WW, el)
	a = m.M
	if t3 <= WX {
		goto gU
	}
	jr = el
	js = 200
	jt = t3
	goto D
G:
	ca = 0
	JN = 1
	JO = ca
	JP = jj
	JQ = ca
	JR = ca
	JS = ca
	JT = ca
	JU = ca
	JV = ca
	JW = ca
	JX = ca
	JY = ca
	JZ = ca
	J0 = ca
	J1 = jk
	J2 = ca
	J3 = ca
	J4 = jl
	goto cv
gU:
	t5 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < t5 {
		goto cK
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = t6
	if t6 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cK:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az != 0 {
		goto gV
	}
	nm = 222
	nn = 0
cL:
	jg = 0
	N9 = 1
	Oa = b
	Ob = jg
	Oc = nm
	Od = jg
	Oe = jg
	Of = jg
	Og = jg
	Oh = nn
	goto fw
aI:
	hR = 0
	MC = az
	MD = hR
	ME = fZ
	MF = hR
	MG = hR
	MH = hR
	MI = hR
	MJ = hR
	MK = nK
	goto gm
cM:
	ji = 0
	I7 = 1
	I8 = ji
	I9 = IL
	Ja = ji
	Jb = ji
	Jc = ji
	Jd = ji
	Je = IM
	Jf = IN
	goto cy
cN:
	IK = 0
	a9 = Im
	W = b
	aa = In
	ba = Io
	ab = Ip
	ac = Iq
	ad = Ir
	ae = Is
	af = IK
	ag = It
	ah = Iu
	ai = Iv
	aj = Iw
	ak = Ix
	al = Iy
	am = Iz
	an = IA
	ao = IK
	ap = IB
	aq = IC
	ar = ID
	as = IE
	at = IF
	au = IG
	av = IH
	aw = II
	ax = IJ
	goto b
v:
	Im = ga
	In = gb
	Io = gc
	Ip = gd
	Iq = ge
	Ir = gf
	Is = gg
	It = gh
	Iu = gi
	Iv = gj
	Iw = gk
	Ix = gl
	Iy = gm
	Iz = gn
	IA = gp
	IB = gq
	IC = gr
	ID = gs
	IE = gt
	IF = gu
	IG = gv
	IH = gw
	II = gx
	IJ = 0
	goto cN
aJ:
	ga = no
	gb = np
	gc = nq
	gd = nr
	ge = ns
	gf = nt
	gg = nu
	gh = nv
	gi = nw
	gj = nx
	gk = ny
	gl = nz
	gm = nA
	gn = nB
	gp = nC
	gq = nD
	gr = nE
	gs = nF
	gt = nG
	gu = nH
	gv = nI
	gw = nJ
	gx = 0
	goto v
cO:
	no = H1
	np = H2
	nq = H3
	nr = H4
	ns = H5
	nt = H6
	nu = H7
	nv = H8
	nw = H9
	nx = Ia
	ny = Ib
	nz = Ic
	nA = Id
	nB = Ie
	nC = If
	nD = Ig
	nE = Ih
	nF = Ii
	nG = Ij
	nH = Ik
	nI = Il
	nJ = 0
	goto aJ
cP:
	H1 = HH
	H2 = HI
	H3 = HJ
	H4 = HK
	H5 = HL
	H6 = HM
	H7 = HN
	H8 = HO
	H9 = HP
	Ia = HQ
	Ib = HR
	Ic = HS
	Id = HT
	Ie = HU
	If = HV
	Ig = HW
	Ih = HX
	Ii = HY
	Ij = HZ
	Ik = H0
	Il = 0
	goto cO
cQ:
	HH = Ho
	HI = Hp
	HJ = Hq
	HK = Hr
	HL = Hs
	HM = Ht
	HN = Hu
	HO = Hv
	HP = Hw
	HQ = Hx
	HR = Hy
	HS = Hz
	HT = HA
	HU = HB
	HV = HC
	HW = HD
	HX = HE
	HY = HF
	HZ = HG
	H0 = 0
	goto cP
cR:
	eh = 0
	Ho = Hf
	Hp = Hg
	Hq = Hh
	Hr = Hi
	Hs = Hj
	Ht = Hk
	Hu = Hl
	Hv = eh
	Hw = eh
	Hx = Hm
	Hy = eh
	Hz = eh
	HA = eh
	HB = eh
	HC = Hn
	HD = eh
	HE = eh
	HF = eh
	HG = eh
	goto cQ
cS:
	jh = 0
	Hf = 1
	Hg = jh
	Hh = Hc
	Hi = jh
	Hj = jh
	Hk = jh
	Hl = jh
	Hm = Hd
	Hn = He
	goto cR
R:
	bW = 0
	Ho = 1
	Hp = bW
	Hq = k7
	Hr = bW
	Hs = bW
	Ht = bW
	Hu = bW
	Hv = bW
	Hw = bW
	Hx = bW
	Hy = bW
	Hz = bW
	HA = bW
	HB = bW
	HC = k8
	HD = bW
	HE = bW
	HF = bW
	HG = k9
	goto cQ
gV:
	t7 = 0
	fZ = 222
	t8 = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[105])))
	WZ = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[62])))
	W0 = m.Env.PyDict_SetItem(m, az, WY, WZ)
	a = m.M
	if W0 < t7 {
		c9 = az
		da = fZ
		db = t7
		goto g
	}
	t9 = 0
	ua = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[116])))
	W2 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[117])))
	W3 = m.Env.PyDict_SetItem(m, az, W1, W2)
	a = m.M
	if W3 < t9 {
		c9 = az
		da = fZ
		db = t9
		goto g
	}
	ub = 0
	uc = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[136])))
	W5 = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[137])))
	W6 = m.Env.PyDict_SetItem(m, az, W4, W5)
	a = m.M
	if W6 < ub {
		c9 = az
		da = fZ
		db = ub
		goto g
	}
	ud = 0
	ue = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[121])))
	W8 = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[119])))
	W9 = m.Env.PyDict_SetItem(m, az, W7, W8)
	a = m.M
	if W9 < ud {
		c9 = az
		da = fZ
		db = ud
		goto g
	}
	uf = 0
	ug = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[122])))
	Xb = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[123])))
	Xc = m.Env.PyDict_SetItem(m, az, Xa, Xb)
	a = m.M
	if Xc < uf {
		c9 = az
		da = fZ
		db = uf
		goto g
	}
	uh = 0
	ui = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[138])))
	Xe = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[139])))
	Xf = m.Env.PyDict_SetItem(m, az, Xd, Xe)
	a = m.M
	if Xf < uh {
		nK = uh
		goto aI
	}
	uj = 0
	uk = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[109])))
	Xh = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[140])))
	Xi = m.Env.PyDict_SetItem(m, az, Xg, Xh)
	a = m.M
	if Xi < uj {
		nK = uj
		goto aI
	}
	mf = 0
	id = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[107])))
	Xk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[112])))
	Xl = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[1])))
	Xm = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[141])))
	cf = Fn947(m, id+682560, Xj, mf, Xk, Xl, Xm)
	a = m.M
	if cf == mf {
		nK = mf
		goto aI
	}
	Xn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	kt = 0
	Xo = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[126])))
	ul = m.Env.PyObject_CallObject(m, Xp, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+56)) = ul
	if ul == kt {
		hS = az
		hT = fZ
		hU = kt
		hV = cf
		goto F
	}
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[97])))
	um = Fn944(m, Xr)
	a = m.M
	if um == 0 {
		hS = az
		hT = 228
		hU = kt
		hV = cf
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = az
	Xs = *(*int32)(unsafe.Add(a, uint32(cf)+56))
	*(*int32)(unsafe.Add(a, uint32(Xs)+8)) = um
	Xt = m.G2
	*(*int32)(unsafe.Add(a, uint32(cf)+72)) = Xt + 381
	ie = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ie {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ie + 1
	if ie == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ie
	if ie != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	un = 0
	uo = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[1])))
	Xv = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[107])))
	Xw = m.Env.PyDict_SetItem(m, Xu, Xv, cf)
	a = m.M
	if !(un <= Xw) {
		IL = 222
		IM = un
		IN = cf
		goto cM
	}
	up = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < up {
		goto cT
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = uq
	if uq != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cT:
	ur = 0
	us = 273
	Xx = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[23])))
	hi = Fn944(m, Xy)
	a = m.M
	if hi == 0 {
		b0 = 0
		O6 = 1
		O7 = b
		O8 = b0
		O9 = us
		Pa = b0
		Pb = b0
		Pc = b0
		Pd = b0
		Pe = b0
		Pf = b0
		Pg = b0
		Ph = b0
		Pi = b0
		Pj = b0
		Pk = b0
		Pl = b0
		Pm = b0
		Pn = ur
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hi
	Xz = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Xz
	XA = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XA
	hj = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if hj == 0 {
		jj = us
		jk = hi
		jl = ur
		goto G
	}
	ut = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < ut {
		goto cU
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = uu
	if uu != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
cU:
	uv = 0
	uw = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[1])))
	XC = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[142])))
	XD = m.Env.PyDict_SetItem(m, XB, XC, hj)
	a = m.M
	if !(uv <= XD) {
		jr = hj
		js = 273
		jt = uv
		goto D
	}
	ux = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ux {
		goto cV
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = uy
	if uy != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cV:
	XE = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[142])))
	hk = Fn944(m, XF)
	a = m.M
	if hk == 0 {
		nm = 275
		nn = 0
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hk
	uz = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XG
	XH = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XH
	uA = 275
	em = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if em != 0 {
		goto gW
	}
	uX = hk
	uY = uA
	uZ = 0
gX:
	mg = 0
	Mh = uX
	Mi = mg
	Mj = uY
	Mk = mg
	Ml = mg
	Mm = uZ
	goto gj
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hr
	vd = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X6
	X7 = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X7
	e4 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if e4 != 0 {
		goto gZ
	}
	bb = 0
	dM = b1
	dN = bb
	dO = u7
	dP = bb
	dQ = bb
	dR = bb
	dS = en
	dT = bb
	dU = bb
	dV = bb
	dW = bb
	dX = bb
	dY = bb
	dZ = bb
	d0 = hr
	d1 = dL
	d2 = bb
	d3 = bb
	d4 = bb
	d5 = bb
	d6 = bb
	d7 = bb
	d8 = bb
	d9 = cD
j:
	zP = 0
	g = dM
	i = b
	j = dN
	k = dO
	l = dP
	n = dQ
	o = dR
	p = dS
	q = zP
	r = dT
	s = dU
	t = dV
	u = dW
	v = dX
	w = dY
	x = dZ
	y = d0
	z = d1
	A = d2
	B = d3
	C = d4
	D = d5
	E = d6
	F = d7
	G = d8
	H = zP
	I = d9
	goto a
cW:
	aS = 0
	nU = u8
	nV = b
	nW = aS
	nX = u9
	nY = aS
	nZ = aS
	n0 = aS
	n1 = va
	n2 = aS
	n3 = aS
	n4 = aS
	n5 = aS
	n6 = aS
	n7 = aS
	n8 = aS
	n9 = vb
	oa = aS
	ob = aS
	oc = aS
	od = aS
	oe = aS
	of = aS
	og = aS
	oh = aS
	oi = vc
	goto bs
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hp
	u0 = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XY
	XZ = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XZ
	cD = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if cD != 0 {
		goto g1
	}
	kv = 0
	Kv = b1
	Kw = kv
	Kx = uW
	Ky = kv
	Kz = kv
	KA = kv
	KB = en
	KC = hp
	goto gG
gW:
	uB = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < uB {
		goto cX
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = uC
	if uC != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
cX:
	XI = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[142])))
	hl = Fn944(m, XJ)
	a = m.M
	if hl == 0 {
		IL = 276
		IM = 0
		IN = em
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hl
	uD = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XK
	XL = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XL
	f0 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if f0 == 0 {
		ku = 0
		IO = hl
		IP = ku
		IQ = 276
		IR = ku
		IS = ku
		IT = ku
		IU = em
		goto gR
	}
	uE = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < uE {
		goto cY
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = uF
	if uF != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
cY:
	XM = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = XM
	uG = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XN
	XO = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XO
	hm = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if hm == 0 {
		cg = 0
		J5 = 1
		J6 = cg
		J7 = 277
		J8 = cg
		J9 = cg
		Ka = cg
		Kb = cg
		Kc = cg
		Kd = cg
		Ke = cg
		Kf = cg
		Kg = cg
		Kh = cg
		Ki = cg
		Kj = em
		Kk = cg
		Kl = f0
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = em
	hn = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if hn == 0 {
		u8 = hm
		u9 = uA
		va = 0
		vb = em
		vc = f0
		goto cW
	}
	uH = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < uH {
		goto cZ
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = uI
	if uI != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cZ:
	uJ = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < uJ {
		goto c0
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = uK
	if uK != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
c0:
	uL = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < uL {
		goto c1
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = uM
	if uM != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
c1:
	uN = 0
	uO = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	XQ = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[153])))
	XR = m.Env.PyDict_SetItem(m, XP, XQ, hn)
	a = m.M
	if !(uN <= XR) {
		Hc = 274
		Hd = uN
		He = hn
		goto cS
	}
	uP = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < uP {
		goto c2
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = uQ
	if uQ != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
c2:
	uR = 0
	uS = 281
	XS = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[142])))
	ho = Fn944(m, XT)
	a = m.M
	if ho == 0 {
		bN = 0
		Po = 1
		Pp = b
		Pq = bN
		Pr = uS
		Ps = bN
		Pt = bN
		Pu = bN
		Pv = bN
		Pw = bN
		Px = bN
		Py = bN
		Pz = bN
		PA = bN
		PB = bN
		PC = bN
		PD = bN
		PE = bN
		PF = bN
		PG = uR
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho
	uT = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XU
	XV = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XV
	b1 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if b1 == 0 {
		k7 = uS
		k8 = ho
		k9 = uR
		goto R
	}
	uU = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < uU {
		goto c3
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = uV
	if uV != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
c3:
	en = 0
	uW = 282
	XW = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[142])))
	hp = Fn944(m, XX)
	a = m.M
	if hp != 0 {
		goto g0
	}
	uX = b1
	uY = uW
	uZ = en
	goto gX
g1:
	u1 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < u1 {
		goto c4
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = u2
	if u2 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
c4:
	u3 = 283
	X0 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[142])))
	hq = Fn944(m, X1)
	a = m.M
	if hq == 0 {
		aR = 0
		Nu = b1
		Nv = b
		Nw = aR
		Nx = u3
		Ny = aR
		Nz = aR
		NA = aR
		NB = en
		NC = aR
		ND = aR
		NE = aR
		NF = aR
		NG = aR
		NH = aR
		NI = aR
		NJ = aR
		NK = aR
		NL = aR
		NM = aR
		NN = aR
		NO = aR
		NP = aR
		NQ = aR
		NR = cD
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hq
	u4 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X2
	X3 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X3
	dL = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if dL == 0 {
		kw = 0
		Km = b1
		Kn = kw
		Ko = u3
		Kp = kw
		Kq = kw
		Kr = kw
		Ks = en
		Kt = hq
		Ku = cD
		goto gJ
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < u5 {
		goto c5
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = u6
	if u6 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
c5:
	u7 = 284
	X4 = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[142])))
	hr = Fn944(m, X5)
	a = m.M
	if hr != 0 {
		goto gY
	}
	u8 = b1
	u9 = u7
	va = en
	vb = dL
	vc = cD
	goto cW
S:
	nm = k6
	nn = 0
	goto cL
c6:
	dk = GI
	dl = b
	dm = GJ
	dn = GK
	do = GL
	dp = GM
	dq = GN
	dr = GO
	ds = GP
	dt = GQ
	du = GR
	dv = GS
	dw = GT
	dx = GU
	dy = GV
	dz = GW
	dA = GX
	dB = GY
	dC = GZ
	dD = G4
	dE = Ha
	dF = 0
	dG = Hb
	goto i
c7:
	GI = Go
	GJ = Gp
	GK = Gq
	GL = Gr
	GM = Gs
	GN = Gt
	GO = Gu
	GP = Gv
	GQ = Gw
	GR = Gx
	GS = Gy
	GT = Gz
	GU = GA
	GV = GB
	GW = GC
	GX = GD
	GY = GE
	GZ = GF
	G4 = GG
	Ha = 0
	Hb = GH
	goto c6
c8:
	Go = F5
	Gp = F6
	Gq = F7
	Gr = F8
	Gs = F9
	Gt = Ga
	Gu = Gb
	Gv = Gc
	Gw = Gd
	Gx = Ge
	Gy = Gf
	Gz = Gg
	GA = Gh
	GB = Gi
	GC = Gj
	GD = Gk
	GE = Gl
	GF = Gm
	GG = 0
	GH = Gn
	goto c7
c9:
	bV = 0
	F5 = 1
	F6 = bV
	F7 = F2
	F8 = bV
	F9 = bV
	Ga = bV
	Gb = bV
	Gc = bV
	Gd = bV
	Ge = bV
	Gf = bV
	Gg = bV
	Gh = bV
	Gi = bV
	Gj = bV
	Gk = bV
	Gl = bV
	Gm = F3
	Gn = F4
	goto c8
T:
	bI = 0
	Go = 1
	Gp = bI
	Gq = k3
	Gr = bI
	Gs = bI
	Gt = bI
	Gu = bI
	Gv = bI
	Gw = bI
	Gx = bI
	Gy = bI
	Gz = bI
	GA = bI
	GB = bI
	GC = bI
	GD = bI
	GE = bI
	GF = bI
	GG = k4
	GH = k5
	goto c7
H:
	bH = 0
	HH = 1
	HI = bH
	HJ = jd
	HK = bH
	HL = bH
	HM = bH
	HN = bH
	HO = bH
	HP = bH
	HQ = bH
	HR = bH
	HS = bH
	HT = bH
	HU = bH
	HV = je
	HW = bH
	HX = bH
	HY = bH
	HZ = bH
	H0 = jf
	goto cP
U:
	bw = 0
	GI = 1
	GJ = bw
	GK = k0
	GL = bw
	GM = bw
	GN = bw
	GO = bw
	GP = bw
	GQ = bw
	GR = bw
	GS = bw
	GT = bw
	GU = bw
	GV = bw
	GW = bw
	GX = bw
	GY = bw
	GZ = bw
	G4 = bw
	Ha = k1
	Hb = k2
	goto c6
I:
	bv = 0
	H1 = 1
	H2 = bv
	H3 = ja
	H4 = bv
	H5 = bv
	H6 = bv
	H7 = bv
	H8 = bv
	H9 = bv
	Ia = bv
	Ib = bv
	Ic = bv
	Id = bv
	Ie = bv
	If = jb
	Ig = bv
	Ih = bv
	Ii = bv
	Ij = bv
	Ik = bv
	Il = jc
	goto cO
r:
	f9 = 0
	Oi = 1
	Oj = b
	Ok = f9
	Ol = fF
	Om = f9
	On = f9
	Oo = f9
	Op = f9
	Oq = f9
	Or = f9
	goto fx
aL:
	bl = 0
	dk = 1
	dl = b
	dm = bl
	dn = mn
	do = bl
	dp = bl
	dq = bl
	dr = bl
	ds = bl
	dt = bl
	du = bl
	dv = bl
	dw = bl
	dx = bl
	dy = bl
	dz = bl
	dA = bl
	dB = bl
	dC = bl
	dD = bl
	dE = bl
	dF = nl
	dG = ep
	goto i
aM:
	bk = 0
	no = 1
	np = bk
	nq = ni
	nr = bk
	ns = bk
	nt = bk
	nu = bk
	nv = bk
	nw = bk
	nx = bk
	ny = bk
	nz = bk
	nA = bk
	nB = bk
	nC = nj
	nD = bk
	nE = bk
	nF = bk
	nG = bk
	nH = bk
	nI = bk
	nJ = nk
	goto aJ
V:
	bj = 0
	dk = 1
	dl = b
	dm = bj
	dn = kX
	do = bj
	dp = bj
	dq = bj
	dr = bj
	ds = bj
	dt = bj
	du = bj
	dv = bj
	dw = bj
	dx = bj
	dy = bj
	dz = bj
	dA = bj
	dB = bj
	dC = bj
	dD = bj
	dE = bj
	dF = kY
	dG = kZ
	goto i
k:
	a8 = 0
	Im = 1
	In = a8
	Io = hy
	Ip = a8
	Iq = a8
	Ir = a8
	Is = a8
	It = a8
	Iu = a8
	Iv = a8
	Iw = a8
	Ix = a8
	Iy = a8
	Iz = a8
	IA = by
	IB = a8
	IC = a8
	ID = a8
	IE = a8
	IF = a8
	IG = a8
	IH = a8
	II = ck
	IJ = eT
	goto cN
da:
	F1 = 0
	a9 = FD
	W = b
	aa = FE
	ba = FF
	ab = FG
	ac = FH
	ad = FI
	ae = FJ
	af = FK
	ag = FL
	ah = FM
	ai = FN
	aj = FO
	ak = FP
	al = FQ
	am = FR
	an = F1
	ao = F1
	ap = FS
	aq = FT
	ar = FU
	as = FV
	at = FW
	au = FX
	av = FY
	aw = FZ
	ax = F0
	goto b
l:
	aP = 0
	FD = 1
	FE = aP
	FF = kx
	FG = aP
	FH = aP
	FI = aP
	FJ = aP
	FK = bn
	FL = aP
	FM = aP
	FN = aP
	FO = aP
	FP = aP
	FQ = aP
	FR = aP
	FS = aP
	FT = aP
	FU = aP
	FV = aP
	FW = aP
	FX = aP
	FY = aP
	FZ = aP
	F0 = eS
	goto da
db:
	FC = 0
	a9 = Fe
	W = b
	aa = Ff
	ba = Fg
	ab = Fh
	ac = Fi
	ad = Fj
	ae = Fk
	af = Fl
	ag = Fm
	ah = Fn
	ai = Fo
	aj = Fp
	ak = Fq
	al = Fr
	am = Fs
	an = Ft
	ao = FC
	ap = Fu
	aq = Fv
	ar = Fw
	as = Fx
	at = Fy
	au = Fz
	av = FA
	aw = FB
	ax = FC
	goto b
dc:
	ct = 0
	Fe = E3
	Ff = E4
	Fg = E5
	Fh = E6
	Fi = E7
	Fj = E8
	Fk = E9
	Fl = Fa
	Fm = ct
	Fn = ct
	Fo = Fb
	Fp = Fc
	Fq = ct
	Fr = ct
	Fs = ct
	Ft = Fd
	Fu = ct
	Fv = ct
	Fw = ct
	Fx = ct
	Fy = ct
	Fz = ct
	FA = ct
	FB = ct
	goto db
dd:
	E2 = 0
	a9 = EE
	W = b
	aa = EF
	ba = EG
	ab = EH
	ac = EI
	ad = EJ
	ae = EK
	af = E2
	ag = EL
	ah = EM
	ai = EN
	aj = EO
	ak = EP
	al = EQ
	am = ER
	an = ES
	ao = ET
	ap = EU
	aq = EV
	ar = EW
	as = EX
	at = EY
	au = EZ
	av = E0
	aw = E1
	ax = E2
	goto b
W:
	aO = 0
	EE = 1
	EF = aO
	EG = kU
	EH = aO
	EI = aO
	EJ = aO
	EK = aO
	EL = aO
	EM = aO
	EN = aO
	EO = aO
	EP = aO
	EQ = aO
	ER = aO
	ES = kV
	ET = kW
	EU = aO
	EV = aO
	EW = aO
	EX = aO
	EY = aO
	EZ = aO
	E0 = aO
	E1 = aO
	goto dd
s:
	aF = 0
	a9 = 1
	W = b
	aa = aF
	ba = iA
	ab = aF
	ac = aF
	ad = aF
	ae = aF
	af = bO
	ag = aF
	ah = aF
	ai = aF
	aj = aF
	ak = aF
	al = aF
	am = aF
	an = cX
	ao = fE
	ap = aF
	aq = aF
	ar = aF
	as = aF
	at = aF
	au = aF
	av = aF
	aw = aF
	ax = aF
	goto b
de:
	aN = 0
	jJ = 1
	jK = b
	jL = aN
	jM = iC
	jN = aN
	jO = aN
	jP = aN
	jQ = aN
	jR = aN
	jS = aN
	jT = aN
	jU = aN
	jV = aN
	jW = aN
	jX = aN
	jY = xL
	jZ = aN
	j0 = aN
	j1 = aN
	j2 = aN
	j3 = aN
	j4 = aN
	j5 = aN
	j6 = cY
	j7 = aN
	goto K
aN:
	aE = 0
	a9 = 1
	W = b
	aa = aE
	ba = iC
	ab = aE
	ac = aE
	ad = aE
	ae = aE
	af = cE
	ag = aE
	ah = aE
	ai = aE
	aj = aE
	ak = aE
	al = aE
	am = aE
	an = aE
	ao = nh
	ap = aE
	aq = aE
	ar = aE
	as = aE
	at = aE
	au = aE
	av = aE
	aw = cY
	ax = aE
	goto b
aO:
	f8 = 0
	E3 = 1
	E4 = f8
	E5 = ky
	E6 = f8
	E7 = f8
	E8 = f8
	E9 = f8
	Fa = ng
	Fb = f8
	Fc = f8
	Fd = cZ
	goto dc
m:
	Z = 0
	a9 = 1
	W = b
	aa = Z
	ba = ky
	ab = Z
	ac = Z
	ad = Z
	ae = Z
	af = bz
	ag = Z
	ah = Z
	ai = Z
	aj = Z
	ak = Z
	al = Z
	am = Z
	an = cZ
	ao = Z
	ap = Z
	aq = Z
	ar = Z
	as = Z
	at = Z
	au = Z
	av = Z
	aw = Z
	ax = Z
	goto b
aP:
	i9 = 0
	Hf = nc
	Hg = nd
	Hh = ne
	Hi = i9
	Hj = i9
	Hk = i9
	Hl = i9
	Hm = i9
	Hn = nf
	goto cR
df:
	nc = 1
	nd = 0
	ne = EC
	nf = ED
	goto aP
dg:
	Y = 0
	a9 = 1
	W = b
	aa = Y
	ba = kz
	ab = Y
	ac = Y
	ad = Y
	ae = Y
	af = eu
	ag = Y
	ah = Y
	ai = Y
	aj = Y
	ak = Y
	al = Y
	am = Y
	an = Y
	ao = Y
	ap = Y
	aq = Y
	ar = Y
	as = Y
	at = Y
	au = Y
	av = Y
	aw = fb
	ax = Y
	goto b
dh:
	EB = 0
	a9 = Eg
	W = b
	aa = Eh
	ba = yu
	ab = Ei
	ac = Ej
	ad = Ek
	ae = El
	af = hA
	ag = Em
	ah = En
	ai = Eo
	aj = Ep
	ak = Eq
	al = Er
	am = Es
	an = c
	ao = EB
	ap = Et
	aq = Eu
	ar = Ev
	as = Ew
	at = Ex
	au = Ey
	av = Ez
	aw = EA
	ax = EB
	goto b
aQ:
	a7 = 0
	Eg = 1
	Eh = a7
	Ei = a7
	Ej = a7
	Ek = a7
	El = a7
	Em = a7
	En = a7
	Eo = a7
	Ep = a7
	Eq = a7
	Er = a7
	Es = a7
	Et = a7
	Eu = a7
	Ev = a7
	Ew = a7
	Ex = a7
	Ey = a7
	Ez = a7
	EA = fc
	goto dh
aR:
	aM = 0
	a9 = 1
	W = b
	aa = aM
	ba = mx
	ab = aM
	ac = aM
	ad = aM
	ae = aM
	af = fd
	ag = aM
	ah = aM
	ai = aM
	aj = aM
	ak = aM
	al = aM
	am = aM
	an = c
	ao = d
	ap = aM
	aq = aM
	ar = aM
	as = aM
	at = aM
	au = aM
	av = aM
	aw = f1
	ax = aM
	goto b
aS:
	a6 = 0
	a9 = 1
	W = b
	aa = a6
	ba = my
	ab = a6
	ac = a6
	ad = a6
	ae = a6
	af = f2
	ag = a6
	ah = a6
	ai = a6
	aj = a6
	ak = a6
	al = a6
	am = a6
	an = c
	ao = d
	ap = a6
	aq = a6
	ar = a6
	as = a6
	at = a6
	au = a6
	av = a6
	aw = fe
	ax = e
	goto b
di:
	bi = 0
	g = f
	i = b
	j = bi
	k = kA
	l = bi
	n = bi
	o = bi
	p = bi
	q = ev
	r = bi
	s = bi
	t = bi
	u = Ef
	v = bi
	w = bi
	x = bi
	y = c
	z = d
	A = bi
	B = bi
	C = bi
	D = bi
	E = bi
	F = bi
	G = bi
	H = ff
	I = e
	goto a
dj:
	bu = 0
	g = f
	i = b
	j = bu
	k = kB
	l = bu
	n = bu
	o = bu
	p = bu
	q = fg
	r = bu
	s = bu
	t = bu
	u = Ee
	v = bu
	w = bu
	x = bu
	y = c
	z = d
	A = bu
	B = bu
	C = bu
	D = bu
	E = bu
	F = bu
	G = h
	H = ew
	I = e
	goto a
dk:
	bG = 0
	g = f
	i = b
	j = bG
	k = kC
	l = bG
	n = bG
	o = bG
	p = bG
	q = ex
	r = bG
	s = bG
	t = bG
	u = bG
	v = Ed
	w = bG
	x = bG
	y = c
	z = d
	A = bG
	B = bG
	C = bG
	D = bG
	E = bG
	F = J
	G = h
	H = fh
	I = e
	goto a
dl:
	bU = 0
	g = f
	i = b
	j = bU
	k = kD
	l = bU
	n = bU
	o = bU
	p = bU
	q = fi
	r = bU
	s = bU
	t = bU
	u = bU
	v = Ec
	w = bU
	x = bU
	y = c
	z = d
	A = bU
	B = bU
	C = bU
	D = bU
	E = K
	F = J
	G = h
	H = ey
	I = e
	goto a
dm:
	b9 = 0
	g = f
	i = b
	j = b9
	k = kE
	l = b9
	n = b9
	o = b9
	p = b9
	q = ez
	r = b9
	s = b9
	t = b9
	u = b9
	v = Eb
	w = b9
	x = b9
	y = c
	z = d
	A = b9
	B = b9
	C = b9
	D = L
	E = K
	F = J
	G = h
	H = fj
	I = e
	goto a
dn:
	cs = 0
	g = f
	i = b
	j = cs
	k = kF
	l = cs
	n = cs
	o = cs
	p = cs
	q = fk
	r = cs
	s = cs
	t = cs
	u = cs
	v = Ea
	w = cs
	x = cs
	y = c
	z = d
	A = cs
	B = cs
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eA
	I = e
	goto a
do:
	cL = 0
	g = f
	i = b
	j = cL
	k = kG
	l = cL
	n = cL
	o = cL
	p = cL
	q = eB
	r = cL
	s = cL
	t = cL
	u = cL
	v = D9
	w = cL
	x = cL
	y = c
	z = d
	A = cL
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = fl
	I = e
	goto a
dp:
	c8 = 0
	g = f
	i = b
	j = c8
	k = kH
	l = c8
	n = c8
	o = c8
	p = c8
	q = fm
	r = c8
	s = c8
	t = c8
	u = c8
	v = D8
	w = c8
	x = c8
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eC
	I = e
	goto a
g2:
	mI = 0
	zQ = m.G1
	aej = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[158])))
	aek = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[159])))
	ael = m.Env.PyDict_SetItem(m, fn, aej, aek)
	a = m.M
	if mI <= ael {
		goto g3
	}
	c3 = 0
	g = f
	i = b
	j = c3
	k = mH
	l = c3
	n = c3
	o = c3
	p = c3
	q = c3
	r = c3
	s = c3
	t = c3
	u = c3
	v = mI
	w = c3
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = fn
	I = e
	goto a
gZ:
	ve = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < ve {
		goto dq
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = vf
	if vf != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
dq:
	vg = 285
	X8 = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[142])))
	hs = Fn944(m, X9)
	a = m.M
	if hs == 0 {
		aH = 0
		g = b1
		i = b
		j = aH
		k = vg
		l = aH
		n = aH
		o = aH
		p = en
		q = e4
		r = aH
		s = aH
		t = aH
		u = aH
		v = aH
		w = aH
		x = aH
		y = aH
		z = dL
		A = aH
		B = aH
		C = aH
		D = aH
		E = aH
		F = aH
		G = aH
		H = aH
		I = cD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hs
	vh = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ya
	Yb = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Yb
	ht = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if ht == 0 {
		aT = 0
		g = b1
		i = b
		j = aT
		k = vg
		l = aT
		n = aT
		o = aT
		p = en
		q = e4
		r = aT
		s = aT
		t = aT
		u = aT
		v = aT
		w = aT
		x = aT
		y = hs
		z = dL
		A = aT
		B = aT
		C = aT
		D = aT
		E = aT
		F = aT
		G = aT
		H = aT
		I = cD
		goto a
	}
	vi = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < vi {
		goto dr
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = vj
	if vj != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	hu = m.Env.PyTuple_FromArray(m, b+48, int32(5))
	a = m.M
	if hu == 0 {
		aU = 0
		g = b1
		i = b
		j = aU
		k = 281
		l = aU
		n = aU
		o = aU
		p = en
		q = e4
		r = aU
		s = aU
		t = aU
		u = aU
		v = aU
		w = aU
		x = aU
		y = aU
		z = dL
		A = aU
		B = aU
		C = aU
		D = aU
		E = aU
		F = aU
		G = aU
		H = ht
		I = cD
		goto a
	}
	vk = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vk {
		goto ds
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = vl
	if vl != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ds:
	vm = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < vm {
		goto dt
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = vn
	if vn != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dt:
	vo = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vo {
		goto du
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = vp
	if vp != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
du:
	vq = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < vq {
		goto dv
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = vr
	if vr != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
dv:
	vs = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < vs {
		goto dw
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = vt
	if vt != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
dw:
	vu = 0
	vv = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[1])))
	Yd = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[162])))
	Ye = m.Env.PyDict_SetItem(m, Yc, Yd, hu)
	a = m.M
	if !(vu <= Ye) {
		Hc = 280
		Hd = vu
		He = hu
		goto cS
	}
	vw = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < vw {
		goto dx
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = vx
	if vx != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
dx:
	ig = 289
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		k6 = ig
		goto S
	}
	vy = 0
	vz = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[105])))
	Yg = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[62])))
	Yh = m.Env.PyDict_SetItem(m, cU, Yf, Yg)
	a = m.M
	if Yh < vy {
		k7 = ig
		k8 = cU
		k9 = vy
		goto R
	}
	vA = 0
	vB = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[109])))
	Yj = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[108])))
	Yk = m.Env.PyDict_SetItem(m, cU, Yi, Yj)
	a = m.M
	if Yk < vA {
		k7 = ig
		k8 = cU
		k9 = vA
		goto R
	}
	mh = 0
	ih = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[163])))
	Ym = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[112])))
	Yn = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[1])))
	Yo = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[164])))
	e5 = Fn947(m, ih+682576, Yl, mh, Ym, Yn, Yo)
	a = m.M
	if e5 == mh {
		k7 = ig
		k8 = cU
		k9 = mh
		goto R
	}
	Yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+76)) = cU
	ii = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ii {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ii + 1
	if ii == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ii
	if ii != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aT:
	vC = 0
	vD = m.G1
	Yq = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[1])))
	Yr = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[163])))
	Ys = m.Env.PyDict_SetItem(m, Yq, Yr, e5)
	a = m.M
	if Ys < vC {
		F2 = ig
		F3 = vC
		F4 = e5
		goto c9
	}
	vE = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < vE {
		goto dy
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = vF
	if vF != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
dy:
	ij = 322
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV == 0 {
		k6 = ij
		goto S
	}
	vG = 0
	vH = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[165])))
	Yu = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[102])))
	Yv = m.Env.PyDict_SetItem(m, cV, Yt, Yu)
	a = m.M
	if Yv < vG {
		F2 = ij
		F3 = vG
		F4 = cV
		goto c9
	}
	vI = 0
	vJ = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[109])))
	Yx = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[137])))
	Yy = m.Env.PyDict_SetItem(m, cV, Yw, Yx)
	a = m.M
	if Yy < vI {
		k3 = ij
		k4 = vI
		k5 = cV
		goto T
	}
	mi = 0
	ik = m.G1
	Yz = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[166])))
	YA = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[112])))
	YB = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	YC = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[167])))
	e6 = Fn947(m, ik+682592, Yz, mi, YA, YB, YC)
	a = m.M
	if e6 == mi {
		k3 = ij
		k4 = mi
		k5 = cV
		goto T
	}
	YD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+76)) = cV
	il = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < il {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = il + 1
	if il == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = il
	if il != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aU:
	vK = 0
	vL = m.G1
	YE = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[1])))
	YF = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[166])))
	YG = m.Env.PyDict_SetItem(m, YE, YF, e6)
	a = m.M
	if YG < vK {
		jd = ij
		je = e6
		jf = vK
		goto H
	}
	vM = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < vM {
		goto dz
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = vN
	if vN != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
dz:
	hv = 349
	ch = m.Env.PyDict_New(m)
	a = m.M
	if ch == 0 {
		k6 = hv
		goto S
	}
	vO = 0
	vP = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[127])))
	YI = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[168])))
	YJ = m.Env.PyDict_SetItem(m, ch, YH, YI)
	a = m.M
	if YJ < vO {
		jd = hv
		je = ch
		jf = vO
		goto H
	}
	vQ = 0
	vR = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[138])))
	YL = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[139])))
	YM = m.Env.PyDict_SetItem(m, ch, YK, YL)
	a = m.M
	if YM < vQ {
		jd = hv
		je = ch
		jf = vQ
		goto H
	}
	vS = 0
	vT = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[109])))
	YO = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[102])))
	YP = m.Env.PyDict_SetItem(m, ch, YN, YO)
	a = m.M
	if YP < vS {
		jd = hv
		je = ch
		jf = vS
		goto H
	}
	mj = 0
	im = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[169])))
	YR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[112])))
	YS = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[1])))
	YT = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[170])))
	eo = Fn947(m, im+682608, YQ, mj, YR, YS, YT)
	a = m.M
	if eo == mj {
		jd = hv
		je = ch
		jf = mj
		goto H
	}
	YU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	YV = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(eo)+64)) = mk
	vU = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < vU {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(mk))) = vU + 1
g4:
	*(*int32)(unsafe.Add(a, uint32(eo)+76)) = ch
	in = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < in {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = in + 1
	if in == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aV:
	vV = 0
	vW = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[1])))
	YX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[169])))
	YY = m.Env.PyDict_SetItem(m, YW, YX, eo)
	a = m.M
	if YY < vV {
		k3 = hv
		k4 = vV
		k5 = eo
		goto T
	}
	vX = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < vX {
		goto dA
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = vY
	if vY != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
dA:
	hw = 369
	ci = m.Env.PyDict_New(m)
	a = m.M
	if ci == 0 {
		k6 = hw
		goto S
	}
	vZ = 0
	v0 = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[105])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[62])))
	Y1 = m.Env.PyDict_SetItem(m, ci, YZ, Y0)
	a = m.M
	if Y1 < vZ {
		k3 = hw
		k4 = vZ
		k5 = ci
		goto T
	}
	v1 = 0
	v2 = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[138])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[102])))
	Y4 = m.Env.PyDict_SetItem(m, ci, Y2, Y3)
	a = m.M
	if Y4 < v1 {
		k0 = hw
		k1 = v1
		k2 = ci
		goto U
	}
	v3 = 0
	v4 = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[109])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[102])))
	Y7 = m.Env.PyDict_SetItem(m, ci, Y5, Y6)
	a = m.M
	if Y7 < v3 {
		k0 = hw
		k1 = v3
		k2 = ci
		goto U
	}
	ml = 0
	io = m.G1
	Y8 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[172])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[112])))
	Za = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[1])))
	Zb = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[173])))
	e7 = Fn947(m, io+682624, Y8, ml, Y9, Za, Zb)
	a = m.M
	if e7 == ml {
		k0 = hw
		k1 = ml
		k2 = ci
		goto U
	}
	Zc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+76)) = ci
	ip = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ip {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip + 1
	if ip == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip
	if ip != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aW:
	v5 = 0
	v6 = m.G1
	Zd = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[1])))
	Ze = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[172])))
	Zf = m.Env.PyDict_SetItem(m, Zd, Ze, e7)
	a = m.M
	if Zf < v5 {
		ja = hw
		jb = e7
		jc = v5
		goto I
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < v7 {
		goto dB
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = v8
	if v8 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
dB:
	hx = 398
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		fF = hx
		goto r
	}
	v9 = 0
	wa = m.G1
	Zg = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[174])))
	Zh = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[175])))
	Zi = m.Env.PyDict_SetItem(m, cj, Zg, Zh)
	a = m.M
	if Zi < v9 {
		ja = hx
		jb = cj
		jc = v9
		goto I
	}
	wb = 0
	wc = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[138])))
	Zk = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[102])))
	Zl = m.Env.PyDict_SetItem(m, cj, Zj, Zk)
	a = m.M
	if Zl < wb {
		ja = hx
		jb = cj
		jc = wb
		goto I
	}
	wd = 0
	we = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[109])))
	Zn = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[102])))
	Zo = m.Env.PyDict_SetItem(m, cj, Zm, Zn)
	a = m.M
	if Zo < wd {
		ja = hx
		jb = cj
		jc = wd
		goto I
	}
	mm = 0
	iq = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[176])))
	Zq = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[112])))
	Zr = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[1])))
	Zs = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[177])))
	e8 = Fn947(m, iq+682640, Zp, mm, Zq, Zr, Zs)
	a = m.M
	if e8 == mm {
		ja = hx
		jb = cj
		jc = mm
		goto I
	}
	Zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+76)) = cj
	ir = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ir {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ir + 1
	if ir == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ir
	if ir != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aX:
	wf = 0
	wg = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[1])))
	Zv = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[176])))
	Zw = m.Env.PyDict_SetItem(m, Zu, Zv, e8)
	a = m.M
	if Zw < wf {
		k0 = hx
		k1 = wf
		k2 = e8
		goto U
	}
	wh = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < wh {
		goto dC
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = wi
	if wi != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
dC:
	mn = 416
	ep = m.Env.PyDict_New(m)
	a = m.M
	if ep == 0 {
		fF = mn
		goto r
	}
	wj = 0
	wk = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[114])))
	Zy = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[178])))
	Zz = m.Env.PyDict_SetItem(m, ep, Zx, Zy)
	a = m.M
	if Zz < wj {
		nl = wj
		goto aL
	}
	wl = 0
	wm = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[109])))
	ZB = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[102])))
	ZC = m.Env.PyDict_SetItem(m, ep, ZA, ZB)
	a = m.M
	if ZC < wl {
		nl = wl
		goto aL
	}
	mo = 0
	is = m.G1
	ZD = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[179])))
	ZE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[112])))
	ZF = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[1])))
	ZG = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[180])))
	e9 = Fn947(m, is+682656, ZD, mo, ZE, ZF, ZG)
	a = m.M
	if e9 == mo {
		nl = mo
		goto aL
	}
	ZH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+76)) = ep
	it = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < it {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = it + 1
	if it == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = it
	if it != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aY:
	wn = 0
	wo = m.G1
	ZI = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[1])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[179])))
	ZK = m.Env.PyDict_SetItem(m, ZI, ZJ, e9)
	a = m.M
	if ZK < wn {
		ni = mn
		nj = e9
		nk = wn
		goto aM
	}
	wp = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < wp {
		goto dD
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = wq
	if wq != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
dD:
	iu = 428
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW == 0 {
		fF = iu
		goto r
	}
	wr = 0
	ws = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[127])))
	ZM = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[100])))
	ZN = m.Env.PyDict_SetItem(m, cW, ZL, ZM)
	a = m.M
	if ZN < wr {
		ni = iu
		nj = cW
		nk = wr
		goto aM
	}
	wt = 0
	wu = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[109])))
	ZP = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[123])))
	ZQ = m.Env.PyDict_SetItem(m, cW, ZO, ZP)
	a = m.M
	if ZQ < wt {
		ni = iu
		nj = cW
		nk = wt
		goto aM
	}
	wv = 0
	iv = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[181])))
	ZS = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[112])))
	ZT = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1])))
	ZU = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[182])))
	fa = Fn947(m, iv+682672, ZR, wv, ZS, ZT, ZU)
	a = m.M
	if fa == 0 {
		bc = 0
		no = 1
		np = bc
		nq = iu
		nr = bc
		ns = bc
		nt = bc
		nu = bc
		nv = bc
		nw = bc
		nx = bc
		ny = bc
		nz = bc
		nA = bc
		nB = bc
		nC = cW
		nD = bc
		nE = bc
		nF = bc
		nG = bc
		nH = bc
		nI = bc
		nJ = wv
		goto aJ
	}
	ZV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+76)) = cW
	iw = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iw {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = iw + 1
	if iw == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = iw
	if iw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aZ:
	ww = 0
	wx = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[1])))
	ZX = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[181])))
	ZY = m.Env.PyDict_SetItem(m, ZW, ZX, fa)
	a = m.M
	if ZY < ww {
		kX = iu
		kY = ww
		kZ = fa
		goto V
	}
	wy = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < wy {
		goto dE
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = wz
	if wz != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
dE:
	hy = 432
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		fF = hy
		goto r
	}
	wA = 0
	ZZ = m.G1
	Z0 = *(*int32)(unsafe.Add(a, uint32(ZZ)+uint32(_consts[131])))
	Z1 = m.G24
	Z2 = m.Env.PyDict_SetItem(m, ck, Z0, Z1)
	a = m.M
	if Z2 < wA {
		kX = hy
		kY = wA
		kZ = ck
		goto V
	}
	mp = 0
	Z3 = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[121])))
	Z5 = m.G5
	Z6 = m.Env.PyDict_SetItem(m, ck, Z4, Z5)
	a = m.M
	if Z6 < mp {
		kX = hy
		kY = mp
		kZ = ck
		goto V
	}
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		kX = hy
		kY = mp
		kZ = ck
		goto V
	}
	wB = 0
	wC = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[105])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[62])))
	Z9 = m.Env.PyDict_SetItem(m, by, Z7, Z8)
	a = m.M
	if Z9 < wB {
		eT = wB
		goto k
	}
	wD = 0
	wE = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[116])))
	aab = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[117])))
	aac = m.Env.PyDict_SetItem(m, by, aaa, aab)
	a = m.M
	if aac < wD {
		eT = wD
		goto k
	}
	wF = 0
	wG = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[136])))
	aae = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[137])))
	aaf = m.Env.PyDict_SetItem(m, by, aad, aae)
	a = m.M
	if aaf < wF {
		eT = wF
		goto k
	}
	wH = 0
	wI = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[122])))
	aah = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[123])))
	aai = m.Env.PyDict_SetItem(m, by, aag, aah)
	a = m.M
	if aai < wH {
		eT = wH
		goto k
	}
	wJ = 0
	wK = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[131])))
	aak = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[117])))
	aal = m.Env.PyDict_SetItem(m, by, aaj, aak)
	a = m.M
	if aal < wJ {
		eT = wJ
		goto k
	}
	wL = 0
	wM = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[121])))
	aan = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[119])))
	aao = m.Env.PyDict_SetItem(m, by, aam, aan)
	a = m.M
	if aao < wL {
		eT = wL
		goto k
	}
	wN = 0
	wO = m.G1
	aap = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[138])))
	aaq = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[102])))
	aar = m.Env.PyDict_SetItem(m, by, aap, aaq)
	a = m.M
	if aar < wN {
		eT = wN
		goto k
	}
	wP = 0
	wQ = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[109])))
	aat = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[140])))
	aau = m.Env.PyDict_SetItem(m, by, aas, aat)
	a = m.M
	if aau < wP {
		eT = wP
		goto k
	}
	mq = 0
	ix = m.G1
	aav = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[183])))
	aaw = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[112])))
	aax = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[1])))
	aay = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[184])))
	eq = Fn947(m, ix+682688, aav, mq, aaw, aax, aay)
	a = m.M
	if eq == mq {
		eT = mq
		goto k
	}
	aaz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+68)) = ck
	wR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < wR {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = wR + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = by
	wS = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < wS {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = wS + 1
g6:
	wT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < wT {
		goto dF
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = wU
	if wU != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
dF:
	wV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < wV {
		goto dG
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = wW
	if wW != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dG:
	wX = 0
	wY = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[1])))
	aaB = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[183])))
	aaC = m.Env.PyDict_SetItem(m, aaA, aaB, eq)
	a = m.M
	if !(wX <= aaC) {
		aI = 0
		FD = 1
		FE = aI
		FF = hy
		FG = aI
		FH = aI
		FI = aI
		FJ = aI
		FK = eq
		FL = aI
		FM = aI
		FN = aI
		FO = aI
		FP = aI
		FQ = aI
		FR = aI
		FS = aI
		FT = aI
		FU = aI
		FV = aI
		FW = aI
		FX = aI
		FY = aI
		FZ = wX
		F0 = aI
		goto da
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < wZ {
		goto dH
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = w0
	if w0 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dH:
	kx = 551
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		fF = kx
		goto r
	}
	w1 = 0
	w2 = m.G1
	aaD = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[127])))
	aaE = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[100])))
	aaF = m.Env.PyDict_SetItem(m, bn, aaD, aaE)
	a = m.M
	if aaF < w1 {
		eS = w1
		goto l
	}
	w3 = 0
	w4 = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[116])))
	aaH = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[117])))
	aaI = m.Env.PyDict_SetItem(m, bn, aaG, aaH)
	a = m.M
	if aaI < w3 {
		eS = w3
		goto l
	}
	w5 = 0
	w6 = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[136])))
	aaK = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[137])))
	aaL = m.Env.PyDict_SetItem(m, bn, aaJ, aaK)
	a = m.M
	if aaL < w5 {
		eS = w5
		goto l
	}
	w7 = 0
	w8 = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[121])))
	aaN = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[119])))
	aaO = m.Env.PyDict_SetItem(m, bn, aaM, aaN)
	a = m.M
	if aaO < w7 {
		eS = w7
		goto l
	}
	w9 = 0
	xa = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[122])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[123])))
	aaR = m.Env.PyDict_SetItem(m, bn, aaP, aaQ)
	a = m.M
	if aaR < w9 {
		eS = w9
		goto l
	}
	xb = 0
	xc = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[138])))
	aaT = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[139])))
	aaU = m.Env.PyDict_SetItem(m, bn, aaS, aaT)
	a = m.M
	if aaU < xb {
		eS = xb
		goto l
	}
	xd = 0
	xe = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[105])))
	aaW = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[106])))
	aaX = m.Env.PyDict_SetItem(m, bn, aaV, aaW)
	a = m.M
	if aaX < xd {
		eS = xd
		goto l
	}
	xf = 0
	xg = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[109])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[140])))
	aa0 = m.Env.PyDict_SetItem(m, bn, aaY, aaZ)
	a = m.M
	if aa0 < xf {
		eS = xf
		goto l
	}
	mr = 0
	iy = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[185])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[112])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	aa4 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[186])))
	cl = Fn947(m, iy+682704, aa1, mr, aa2, aa3, aa4)
	a = m.M
	if cl == mr {
		eS = mr
		goto l
	}
	aa5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	ms = 0
	aa6 = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[126])))
	xh = m.Env.PyObject_CallObject(m, aa7, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+56)) = xh
	if xh == 0 {
		hz = 0
		E3 = 1
		E4 = hz
		E5 = kx
		E6 = hz
		E7 = hz
		E8 = hz
		E9 = hz
		Fa = bn
		Fb = hz
		Fc = ms
		Fd = cl
		goto dc
	}
	aa8 = m.G1
	aa9 = *(*int32)(unsafe.Add(a, uint32(aa8)+uint32(_consts[97])))
	xi = Fn944(m, aa9)
	a = m.M
	if xi == 0 {
		aA = 0
		a9 = 1
		W = b
		aa = aA
		ba = 557
		ab = aA
		ac = aA
		ad = aA
		ae = aA
		af = bn
		ag = aA
		ah = aA
		ai = aA
		aj = ms
		ak = aA
		al = aA
		am = aA
		an = cl
		ao = aA
		ap = aA
		aq = aA
		ar = aA
		as = aA
		at = aA
		au = aA
		av = aA
		aw = aA
		ax = aA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = bn
	aba = *(*int32)(unsafe.Add(a, uint32(cl)+56))
	*(*int32)(unsafe.Add(a, uint32(aba)+8)) = xi
	abb = m.G2
	*(*int32)(unsafe.Add(a, uint32(cl)+72)) = abb + 382
	iz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iz {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iz + 1
	if iz == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iz
	if iz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a0:
	xj = 0
	xk = m.G1
	abc = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[1])))
	abd = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[185])))
	abe = m.Env.PyDict_SetItem(m, abc, abd, cl)
	a = m.M
	if abe < xj {
		kU = kx
		kV = cl
		kW = xj
		goto W
	}
	xl = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < xl {
		goto dI
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = xm
	if xm != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
dI:
	iA = 601
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		fF = iA
		goto r
	}
	mt = 0
	abf = m.G1
	abg = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[121])))
	abh = m.G5
	abi = m.Env.PyDict_SetItem(m, cX, abg, abh)
	a = m.M
	if abi < mt {
		kU = iA
		kV = cX
		kW = mt
		goto W
	}
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		kU = iA
		kV = cX
		kW = mt
		goto W
	}
	xn = 0
	xo = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[127])))
	abk = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[168])))
	abl = m.Env.PyDict_SetItem(m, bO, abj, abk)
	a = m.M
	if abl < xn {
		fE = xn
		goto s
	}
	xp = 0
	xq = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[116])))
	abn = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[117])))
	abo = m.Env.PyDict_SetItem(m, bO, abm, abn)
	a = m.M
	if abo < xp {
		fE = xp
		goto s
	}
	xr = 0
	xs = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[136])))
	abq = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[137])))
	abr = m.Env.PyDict_SetItem(m, bO, abp, abq)
	a = m.M
	if abr < xr {
		fE = xr
		goto s
	}
	xt = 0
	xu = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[122])))
	abt = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[123])))
	abu = m.Env.PyDict_SetItem(m, bO, abs, abt)
	a = m.M
	if abu < xt {
		fE = xt
		goto s
	}
	xv = 0
	xw = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[121])))
	abw = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[119])))
	abx = m.Env.PyDict_SetItem(m, bO, abv, abw)
	a = m.M
	if abx < xv {
		fE = xv
		goto s
	}
	xx = 0
	xy = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[138])))
	abz = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[102])))
	abA = m.Env.PyDict_SetItem(m, bO, aby, abz)
	a = m.M
	if abA < xx {
		fE = xx
		goto s
	}
	xz = 0
	xA = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[109])))
	abC = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[140])))
	abD = m.Env.PyDict_SetItem(m, bO, abB, abC)
	a = m.M
	if abD < xz {
		fE = xz
		goto s
	}
	mu = 0
	iB = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[187])))
	abF = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[112])))
	abG = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	abH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[188])))
	er = Fn947(m, iB+682720, abE, mu, abF, abG, abH)
	a = m.M
	if er == mu {
		fE = mu
		goto s
	}
	abI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+68)) = cX
	xB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < xB {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = xB + 1
g7:
	*(*int32)(unsafe.Add(a, uint32(er)+76)) = bO
	xC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xC {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = xC + 1
g8:
	xD = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < xD {
		goto dJ
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = xE
	if xE != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dJ:
	xF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xF {
		goto dK
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = xG
	if xG != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dK:
	xH = 0
	xI = m.G1
	abJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[1])))
	abK = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[187])))
	abL = m.Env.PyDict_SetItem(m, abJ, abK, er)
	a = m.M
	if !(xH <= abL) {
		aJ = 0
		jJ = 1
		jK = b
		jL = aJ
		jM = iA
		jN = aJ
		jO = aJ
		jP = aJ
		jQ = aJ
		jR = aJ
		jS = aJ
		jT = aJ
		jU = aJ
		jV = aJ
		jW = aJ
		jX = aJ
		jY = xH
		jZ = aJ
		j0 = aJ
		j1 = aJ
		j2 = aJ
		j3 = aJ
		j4 = aJ
		j5 = aJ
		j6 = er
		j7 = aJ
		goto K
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < xJ {
		goto dL
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = xK
	if xK != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
dL:
	iC = 655
	cY = m.Env.PyDict_New(m)
	a = m.M
	if cY == 0 {
		fF = iC
		goto r
	}
	xL = 0
	abM = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[105])))
	abO = m.G5
	abP = m.Env.PyDict_SetItem(m, cY, abN, abO)
	a = m.M
	if abP < xL {
		goto de
	}
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		goto de
	}
	xM = 0
	xN = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[26])))
	abR = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[189])))
	abS = m.Env.PyDict_SetItem(m, cE, abQ, abR)
	a = m.M
	if abS < xM {
		nh = xM
		goto aN
	}
	xO = 0
	xP = m.G1
	abT = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[105])))
	abU = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[106])))
	abV = m.Env.PyDict_SetItem(m, cE, abT, abU)
	a = m.M
	if abV < xO {
		nh = xO
		goto aN
	}
	xQ = 0
	xR = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[109])))
	abX = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[108])))
	abY = m.Env.PyDict_SetItem(m, cE, abW, abX)
	a = m.M
	if abY < xQ {
		nh = xQ
		goto aN
	}
	xS = 0
	iD = m.G1
	abZ = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[190])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[112])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[191])))
	es = Fn947(m, iD+682736, abZ, xS, ab0, ab1, ab2)
	a = m.M
	if es == 0 {
		aV = 0
		Fe = 1
		Ff = aV
		Fg = iC
		Fh = aV
		Fi = aV
		Fj = aV
		Fk = aV
		Fl = cE
		Fm = aV
		Fn = aV
		Fo = aV
		Fp = aV
		Fq = aV
		Fr = aV
		Fs = aV
		Ft = xS
		Fu = aV
		Fv = aV
		Fw = aV
		Fx = aV
		Fy = aV
		Fz = aV
		FA = aV
		FB = cY
		goto db
	}
	ab3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+68)) = cY
	xT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < xT {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = xT + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(es)+76)) = cE
	xU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < xU {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = xU + 1
ha:
	xV = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < xV {
		goto dM
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = xW
	if xW != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dM:
	xX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < xX {
		goto dN
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = xY
	if xY != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dN:
	xZ = 0
	x0 = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[1])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[190])))
	ab6 = m.Env.PyDict_SetItem(m, ab4, ab5, es)
	a = m.M
	if !(xZ <= ab6) {
		X = 0
		a9 = 1
		W = b
		aa = X
		ba = iC
		ab = X
		ac = X
		ad = X
		ae = X
		af = xZ
		ag = X
		ah = X
		ai = X
		aj = X
		ak = X
		al = X
		am = X
		an = es
		ao = X
		ap = X
		aq = X
		ar = X
		as = X
		at = X
		au = X
		av = X
		aw = X
		ax = X
		goto b
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < x1 {
		goto dO
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = x2
	if x2 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
dO:
	ky = 681
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		fF = ky
		goto r
	}
	x3 = 0
	ab7 = m.G1
	ab8 = *(*int32)(unsafe.Add(a, uint32(ab7)+uint32(_consts[131])))
	ab9 = m.G24
	aca = m.Env.PyDict_SetItem(m, cZ, ab8, ab9)
	a = m.M
	if aca < x3 {
		ng = x3
		goto aO
	}
	mv = 0
	acb = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[121])))
	acd = m.G5
	ace = m.Env.PyDict_SetItem(m, cZ, acc, acd)
	a = m.M
	if ace < mv {
		ng = mv
		goto aO
	}
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		ng = mv
		goto aO
	}
	x4 = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[105])))
	acg = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[62])))
	ach = m.Env.PyDict_SetItem(m, bz, acf, acg)
	a = m.M
	if ach < 0 {
		goto m
	}
	x5 = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[116])))
	acj = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[117])))
	ack = m.Env.PyDict_SetItem(m, bz, aci, acj)
	a = m.M
	if ack < 0 {
		goto m
	}
	x6 = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[136])))
	acm = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[137])))
	acn = m.Env.PyDict_SetItem(m, bz, acl, acm)
	a = m.M
	if acn < 0 {
		goto m
	}
	x7 = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[122])))
	acp = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[123])))
	acq = m.Env.PyDict_SetItem(m, bz, aco, acp)
	a = m.M
	if acq < 0 {
		goto m
	}
	x8 = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[131])))
	acs = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[117])))
	act = m.Env.PyDict_SetItem(m, bz, acr, acs)
	a = m.M
	if act < 0 {
		goto m
	}
	x9 = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[121])))
	acv = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[119])))
	acw = m.Env.PyDict_SetItem(m, bz, acu, acv)
	a = m.M
	if acw < 0 {
		goto m
	}
	ya = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[138])))
	acy = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[102])))
	acz = m.Env.PyDict_SetItem(m, bz, acx, acy)
	a = m.M
	if acz < 0 {
		goto m
	}
	yb = m.G1
	acA = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[109])))
	acB = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[140])))
	acC = m.Env.PyDict_SetItem(m, bz, acA, acB)
	a = m.M
	if acC < 0 {
		goto m
	}
	iE = m.G1
	acD = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[192])))
	yc = 0
	acE = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[112])))
	acF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[1])))
	acG = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[193])))
	et = Fn947(m, iE+682752, acD, yc, acE, acF, acG)
	a = m.M
	if et == yc {
		goto m
	}
	acH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+68)) = cZ
	yd = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yd {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yd + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(et)+76)) = bz
	ye = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ye {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ye + 1
hc:
	yf = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yf {
		goto dP
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yg
	if yg != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dP:
	yh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < yh {
		goto dQ
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = yi
	if yi != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dQ:
	yj = 0
	yk = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[1])))
	acJ = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[192])))
	acK = m.Env.PyDict_SetItem(m, acI, acJ, et)
	a = m.M
	if !(yj <= acK) {
		aW = 0
		ga = 1
		gb = aW
		gc = ky
		gd = aW
		ge = aW
		gf = aW
		gg = aW
		gh = aW
		gi = aW
		gj = aW
		gk = aW
		gl = aW
		gm = aW
		gn = aW
		gp = yj
		gq = aW
		gr = aW
		gs = aW
		gt = aW
		gu = aW
		gv = aW
		gw = aW
		gx = et
		goto v
	}
	yl = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < yl {
		goto dR
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ym
	if ym != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
dR:
	mw = 0
	kz = 775
	acL = m.G1
	acM = *(*int32)(unsafe.Add(a, uint32(acL)+uint32(_consts[31])))
	fb = Fn944(m, acM)
	a = m.M
	if fb == mw {
		EC = kz
		ED = mw
		goto df
	}
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu == 0 {
		aX = 0
		ga = 1
		gb = aX
		gc = kz
		gd = aX
		ge = aX
		gf = aX
		gg = aX
		gh = aX
		gi = aX
		gj = aX
		gk = aX
		gl = aX
		gm = aX
		gn = aX
		gp = mw
		gq = aX
		gr = aX
		gs = aX
		gt = aX
		gu = aX
		gv = aX
		gw = aX
		gx = fb
		goto v
	}
	yn = 0
	yo = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[158])))
	acO = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[159])))
	acP = m.Env.PyDict_SetItem(m, eu, acN, acO)
	a = m.M
	if !(yn <= acP) {
		aB = 0
		a9 = 1
		W = b
		aa = aB
		ba = kz
		ab = aB
		ac = aB
		ad = aB
		ae = aB
		af = eu
		ag = aB
		ah = aB
		ai = aB
		aj = aB
		ak = aB
		al = aB
		am = aB
		an = yn
		ao = aB
		ap = aB
		aq = aB
		ar = aB
		as = aB
		at = aB
		au = aB
		av = aB
		aw = fb
		ax = aB
		goto b
	}
	yp = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[194])))
	acR = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[195])))
	acS = m.Env.PyDict_SetItem(m, eu, acQ, acR)
	a = m.M
	if acS < 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fb
	c = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if c == 0 {
		goto dg
	}
	yq = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < yq {
		goto dS
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = yr
	if yr != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
dS:
	ys = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ys {
		goto dT
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = yt
	if yt != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dT:
	yu = 776
	acT = m.G1
	acU = *(*int32)(unsafe.Add(a, uint32(acT)+uint32(_consts[20])))
	hA = Fn944(m, acU)
	a = m.M
	if hA == 0 {
		EC = yu
		ED = c
		goto df
	}
	fc = m.Env.PyDict_New(m)
	a = m.M
	if fc == 0 {
		aK = 0
		Eg = 1
		Eh = aK
		Ei = aK
		Ej = aK
		Ek = aK
		El = aK
		Em = aK
		En = aK
		Eo = aK
		Ep = aK
		Eq = aK
		Er = aK
		Es = aK
		Et = aK
		Eu = aK
		Ev = aK
		Ew = aK
		Ex = aK
		Ey = aK
		Ez = aK
		EA = aK
		goto dh
	}
	yv = m.G1
	acV = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[158])))
	acW = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[159])))
	acX = m.Env.PyDict_SetItem(m, fc, acV, acW)
	a = m.M
	if acX < 0 {
		goto aQ
	}
	yw = m.G1
	acY = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[194])))
	acZ = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[196])))
	ac0 = m.Env.PyDict_SetItem(m, fc, acY, acZ)
	a = m.M
	if ac0 < 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hA
	d = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if d == 0 {
		goto aQ
	}
	yx = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < yx {
		goto dU
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = yy
	if yy != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
dU:
	yz = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < yz {
		goto dV
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = yA
	if yA != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
dV:
	mx = 777
	ac1 = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[19])))
	f1 = Fn944(m, ac2)
	a = m.M
	if f1 == 0 {
		kU = mx
		kV = c
		kW = d
		goto W
	}
	fd = m.Env.PyDict_New(m)
	a = m.M
	if fd == 0 {
		aY = 0
		EE = 1
		EF = aY
		EG = mx
		EH = aY
		EI = aY
		EJ = aY
		EK = aY
		EL = aY
		EM = aY
		EN = aY
		EO = aY
		EP = aY
		EQ = aY
		ER = aY
		ES = c
		ET = d
		EU = aY
		EV = aY
		EW = aY
		EX = aY
		EY = aY
		EZ = aY
		E0 = aY
		E1 = f1
		goto dd
	}
	yB = m.G1
	ac3 = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[158])))
	ac4 = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[159])))
	ac5 = m.Env.PyDict_SetItem(m, fd, ac3, ac4)
	a = m.M
	if ac5 < 0 {
		goto aR
	}
	yC = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[194])))
	ac7 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[19])))
	ac8 = m.Env.PyDict_SetItem(m, fd, ac6, ac7)
	a = m.M
	if ac8 < 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	e = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if e == 0 {
		goto aR
	}
	yD = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < yD {
		goto dW
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = yE
	if yE != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
dW:
	yF = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < yF {
		goto dX
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = yG
	if yG != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dX:
	my = 778
	ac9 = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(ac9)+uint32(_consts[21])))
	f2 = Fn944(m, ada)
	a = m.M
	if f2 == 0 {
		aC = 0
		a9 = 1
		W = b
		aa = aC
		ba = my
		ab = aC
		ac = aC
		ad = aC
		ae = aC
		af = aC
		ag = aC
		ah = aC
		ai = aC
		aj = aC
		ak = aC
		al = aC
		am = aC
		an = c
		ao = d
		ap = aC
		aq = aC
		ar = aC
		as = aC
		at = aC
		au = aC
		av = aC
		aw = aC
		ax = e
		goto b
	}
	fe = m.Env.PyDict_New(m)
	a = m.M
	if fe == 0 {
		aL = 0
		a9 = 1
		W = b
		aa = aL
		ba = my
		ab = aL
		ac = aL
		ad = aL
		ae = aL
		af = f2
		ag = aL
		ah = aL
		ai = aL
		aj = aL
		ak = aL
		al = aL
		am = aL
		an = c
		ao = d
		ap = aL
		aq = aL
		ar = aL
		as = aL
		at = aL
		au = aL
		av = aL
		aw = aL
		ax = e
		goto b
	}
	yH = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[158])))
	adc = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[159])))
	add = m.Env.PyDict_SetItem(m, fe, adb, adc)
	a = m.M
	if add < 0 {
		goto aS
	}
	yI = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[194])))
	adf = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[21])))
	adg = m.Env.PyDict_SetItem(m, fe, ade, adf)
	a = m.M
	if adg < 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f2
	f = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if f == 0 {
		goto aS
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < yJ {
		goto dY
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = yK
	if yK != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
dY:
	yL = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < yL {
		goto dZ
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = yM
	if yM != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
dZ:
	yN = 0
	kA = 779
	adh = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[22])))
	ff = Fn944(m, adi)
	a = m.M
	if ff == 0 {
		bd = 0
		dM = f
		dN = bd
		dO = kA
		dP = bd
		dQ = bd
		dR = bd
		dS = bd
		dT = bd
		dU = bd
		dV = bd
		dW = yN
		dX = bd
		dY = bd
		dZ = bd
		d0 = c
		d1 = d
		d2 = bd
		d3 = bd
		d4 = bd
		d5 = bd
		d6 = bd
		d7 = bd
		d8 = bd
		d9 = e
		goto j
	}
	ev = m.Env.PyDict_New(m)
	a = m.M
	if ev == 0 {
		aZ = 0
		g = f
		i = b
		j = aZ
		k = kA
		l = aZ
		n = aZ
		o = aZ
		p = aZ
		q = aZ
		r = aZ
		s = aZ
		t = aZ
		u = yN
		v = aZ
		w = aZ
		x = aZ
		y = c
		z = d
		A = aZ
		B = aZ
		C = aZ
		D = aZ
		E = aZ
		F = aZ
		G = aZ
		H = ff
		I = e
		goto a
	}
	yO = 0
	yP = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[158])))
	adk = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[197])))
	adl = m.Env.PyDict_SetItem(m, ev, adj, adk)
	a = m.M
	if adl < yO {
		Ef = yO
		goto di
	}
	mz = 0
	yQ = m.G1
	adm = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[194])))
	adn = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[198])))
	ado = m.Env.PyDict_SetItem(m, ev, adm, adn)
	a = m.M
	if ado < mz {
		Ef = mz
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ff
	h = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if h == 0 {
		be = 0
		g = f
		i = b
		j = be
		k = kA
		l = be
		n = be
		o = be
		p = be
		q = ev
		r = be
		s = be
		t = be
		u = mz
		v = be
		w = be
		x = be
		y = c
		z = d
		A = be
		B = be
		C = be
		D = be
		E = be
		F = be
		G = be
		H = ff
		I = e
		goto a
	}
	yR = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < yR {
		goto d0
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = yS
	if yS != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
d0:
	yT = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < yT {
		goto d1
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = yU
	if yU != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
d1:
	yV = 0
	kB = 780
	adp = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[28])))
	fg = Fn944(m, adq)
	a = m.M
	if fg == 0 {
		bo = 0
		dM = f
		dN = bo
		dO = kB
		dP = bo
		dQ = bo
		dR = bo
		dS = bo
		dT = bo
		dU = bo
		dV = bo
		dW = yV
		dX = bo
		dY = bo
		dZ = bo
		d0 = c
		d1 = d
		d2 = bo
		d3 = bo
		d4 = bo
		d5 = bo
		d6 = bo
		d7 = bo
		d8 = h
		d9 = e
		goto j
	}
	ew = m.Env.PyDict_New(m)
	a = m.M
	if ew == 0 {
		bf = 0
		g = f
		i = b
		j = bf
		k = kB
		l = bf
		n = bf
		o = bf
		p = bf
		q = fg
		r = bf
		s = bf
		t = bf
		u = yV
		v = bf
		w = bf
		x = bf
		y = c
		z = d
		A = bf
		B = bf
		C = bf
		D = bf
		E = bf
		F = bf
		G = h
		H = bf
		I = e
		goto a
	}
	yW = 0
	yX = m.G1
	adr = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[158])))
	ads = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[159])))
	adt = m.Env.PyDict_SetItem(m, ew, adr, ads)
	a = m.M
	if adt < yW {
		Ee = yW
		goto dj
	}
	mA = 0
	yY = m.G1
	adu = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[194])))
	adv = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[199])))
	adw = m.Env.PyDict_SetItem(m, ew, adu, adv)
	a = m.M
	if adw < mA {
		Ee = mA
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fg
	J = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if J == 0 {
		bp = 0
		g = f
		i = b
		j = bp
		k = kB
		l = bp
		n = bp
		o = bp
		p = bp
		q = fg
		r = bp
		s = bp
		t = bp
		u = mA
		v = bp
		w = bp
		x = bp
		y = c
		z = d
		A = bp
		B = bp
		C = bp
		D = bp
		E = bp
		F = bp
		G = h
		H = ew
		I = e
		goto a
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < yZ {
		goto d2
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = y0
	if y0 != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
d2:
	y1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < y1 {
		goto d3
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = y2
	if y2 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
d3:
	y3 = 0
	kC = 781
	adx = m.G1
	ady = *(*int32)(unsafe.Add(a, uint32(adx)+uint32(_consts[200])))
	fh = Fn944(m, ady)
	a = m.M
	if fh == 0 {
		bA = 0
		dM = f
		dN = bA
		dO = kC
		dP = bA
		dQ = bA
		dR = bA
		dS = bA
		dT = bA
		dU = bA
		dV = bA
		dW = y3
		dX = bA
		dY = bA
		dZ = bA
		d0 = c
		d1 = d
		d2 = bA
		d3 = bA
		d4 = bA
		d5 = bA
		d6 = bA
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	ex = m.Env.PyDict_New(m)
	a = m.M
	if ex == 0 {
		bq = 0
		g = f
		i = b
		j = bq
		k = kC
		l = bq
		n = bq
		o = bq
		p = bq
		q = bq
		r = bq
		s = bq
		t = bq
		u = y3
		v = bq
		w = bq
		x = bq
		y = c
		z = d
		A = bq
		B = bq
		C = bq
		D = bq
		E = bq
		F = J
		G = h
		H = fh
		I = e
		goto a
	}
	y4 = 0
	y5 = m.G1
	adz = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[158])))
	adA = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[159])))
	adB = m.Env.PyDict_SetItem(m, ex, adz, adA)
	a = m.M
	if adB < y4 {
		Ed = y4
		goto dk
	}
	mB = 0
	y6 = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[194])))
	adD = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[201])))
	adE = m.Env.PyDict_SetItem(m, ex, adC, adD)
	a = m.M
	if adE < mB {
		Ed = mB
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fh
	K = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if K == 0 {
		bB = 0
		g = f
		i = b
		j = bB
		k = kC
		l = bB
		n = bB
		o = bB
		p = bB
		q = ex
		r = bB
		s = bB
		t = bB
		u = bB
		v = mB
		w = bB
		x = bB
		y = c
		z = d
		A = bB
		B = bB
		C = bB
		D = bB
		E = bB
		F = J
		G = h
		H = fh
		I = e
		goto a
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < y7 {
		goto d4
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = y8
	if y8 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
d4:
	y9 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < y9 {
		goto d5
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = za
	if za != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
d5:
	zb = 0
	kD = 782
	adF = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[202])))
	fi = Fn944(m, adG)
	a = m.M
	if fi == 0 {
		bP = 0
		dM = f
		dN = bP
		dO = kD
		dP = bP
		dQ = bP
		dR = bP
		dS = bP
		dT = bP
		dU = bP
		dV = bP
		dW = bP
		dX = zb
		dY = bP
		dZ = bP
		d0 = c
		d1 = d
		d2 = bP
		d3 = bP
		d4 = bP
		d5 = bP
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	ey = m.Env.PyDict_New(m)
	a = m.M
	if ey == 0 {
		bC = 0
		g = f
		i = b
		j = bC
		k = kD
		l = bC
		n = bC
		o = bC
		p = bC
		q = fi
		r = bC
		s = bC
		t = bC
		u = bC
		v = zb
		w = bC
		x = bC
		y = c
		z = d
		A = bC
		B = bC
		C = bC
		D = bC
		E = K
		F = J
		G = h
		H = bC
		I = e
		goto a
	}
	zc = 0
	zd = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[158])))
	adI = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[159])))
	adJ = m.Env.PyDict_SetItem(m, ey, adH, adI)
	a = m.M
	if adJ < zc {
		Ec = zc
		goto dl
	}
	mC = 0
	ze = m.G1
	adK = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[194])))
	adL = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[203])))
	adM = m.Env.PyDict_SetItem(m, ey, adK, adL)
	a = m.M
	if adM < mC {
		Ec = mC
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fi
	L = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if L == 0 {
		bQ = 0
		g = f
		i = b
		j = bQ
		k = kD
		l = bQ
		n = bQ
		o = bQ
		p = bQ
		q = fi
		r = bQ
		s = bQ
		t = bQ
		u = bQ
		v = mC
		w = bQ
		x = bQ
		y = c
		z = d
		A = bQ
		B = bQ
		C = bQ
		D = bQ
		E = K
		F = J
		G = h
		H = ey
		I = e
		goto a
	}
	zf = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < zf {
		goto d6
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = zg
	if zg != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
d6:
	zh = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < zh {
		goto d7
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = zi
	if zi != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
d7:
	zj = 0
	kE = 783
	adN = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(adN)+uint32(_consts[29])))
	fj = Fn944(m, adO)
	a = m.M
	if fj == 0 {
		b2 = 0
		dM = f
		dN = b2
		dO = kE
		dP = b2
		dQ = b2
		dR = b2
		dS = b2
		dT = b2
		dU = b2
		dV = b2
		dW = b2
		dX = zj
		dY = b2
		dZ = b2
		d0 = c
		d1 = d
		d2 = b2
		d3 = b2
		d4 = b2
		d5 = L
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	ez = m.Env.PyDict_New(m)
	a = m.M
	if ez == 0 {
		bR = 0
		g = f
		i = b
		j = bR
		k = kE
		l = bR
		n = bR
		o = bR
		p = bR
		q = bR
		r = bR
		s = bR
		t = bR
		u = bR
		v = zj
		w = bR
		x = bR
		y = c
		z = d
		A = bR
		B = bR
		C = bR
		D = L
		E = K
		F = J
		G = h
		H = fj
		I = e
		goto a
	}
	zk = 0
	zl = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[158])))
	adQ = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[159])))
	adR = m.Env.PyDict_SetItem(m, ez, adP, adQ)
	a = m.M
	if adR < zk {
		Eb = zk
		goto dm
	}
	mD = 0
	zm = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[194])))
	adT = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[204])))
	adU = m.Env.PyDict_SetItem(m, ez, adS, adT)
	a = m.M
	if adU < mD {
		Eb = mD
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fj
	N = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if N == 0 {
		b3 = 0
		g = f
		i = b
		j = b3
		k = kE
		l = b3
		n = b3
		o = b3
		p = b3
		q = ez
		r = b3
		s = b3
		t = b3
		u = b3
		v = mD
		w = b3
		x = b3
		y = c
		z = d
		A = b3
		B = b3
		C = b3
		D = L
		E = K
		F = J
		G = h
		H = fj
		I = e
		goto a
	}
	zn = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < zn {
		goto d8
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = zo
	if zo != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
d8:
	zp = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < zp {
		goto d9
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = zq
	if zq != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
d9:
	zr = 0
	kF = 784
	adV = m.G1
	adW = *(*int32)(unsafe.Add(a, uint32(adV)+uint32(_consts[27])))
	fk = Fn944(m, adW)
	a = m.M
	if fk == 0 {
		cm = 0
		dM = f
		dN = cm
		dO = kF
		dP = cm
		dQ = cm
		dR = cm
		dS = cm
		dT = cm
		dU = cm
		dV = cm
		dW = cm
		dX = zr
		dY = cm
		dZ = cm
		d0 = c
		d1 = d
		d2 = cm
		d3 = cm
		d4 = N
		d5 = L
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	eA = m.Env.PyDict_New(m)
	a = m.M
	if eA == 0 {
		b4 = 0
		g = f
		i = b
		j = b4
		k = kF
		l = b4
		n = b4
		o = b4
		p = b4
		q = fk
		r = b4
		s = b4
		t = b4
		u = b4
		v = zr
		w = b4
		x = b4
		y = c
		z = d
		A = b4
		B = b4
		C = N
		D = L
		E = K
		F = J
		G = h
		H = b4
		I = e
		goto a
	}
	zs = 0
	zt = m.G1
	adX = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[158])))
	adY = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[159])))
	adZ = m.Env.PyDict_SetItem(m, eA, adX, adY)
	a = m.M
	if adZ < zs {
		Ea = zs
		goto dn
	}
	mE = 0
	zu = m.G1
	ad0 = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[194])))
	ad1 = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[205])))
	ad2 = m.Env.PyDict_SetItem(m, eA, ad0, ad1)
	a = m.M
	if ad2 < mE {
		Ea = mE
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fk
	O = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if O == 0 {
		cn = 0
		g = f
		i = b
		j = cn
		k = kF
		l = cn
		n = cn
		o = cn
		p = cn
		q = fk
		r = cn
		s = cn
		t = cn
		u = cn
		v = mE
		w = cn
		x = cn
		y = c
		z = d
		A = cn
		B = cn
		C = N
		D = L
		E = K
		F = J
		G = h
		H = eA
		I = e
		goto a
	}
	zv = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < zv {
		goto ea
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = zw
	if zw != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
ea:
	zx = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < zx {
		goto eb
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = zy
	if zy != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
eb:
	zz = 0
	kG = 785
	ad3 = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[206])))
	fl = Fn944(m, ad4)
	a = m.M
	if fl == 0 {
		cF = 0
		dM = f
		dN = cF
		dO = kG
		dP = cF
		dQ = cF
		dR = cF
		dS = cF
		dT = cF
		dU = cF
		dV = cF
		dW = cF
		dX = zz
		dY = cF
		dZ = cF
		d0 = c
		d1 = d
		d2 = cF
		d3 = O
		d4 = N
		d5 = L
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	eB = m.Env.PyDict_New(m)
	a = m.M
	if eB == 0 {
		co = 0
		g = f
		i = b
		j = co
		k = kG
		l = co
		n = co
		o = co
		p = co
		q = co
		r = co
		s = co
		t = co
		u = co
		v = zz
		w = co
		x = co
		y = c
		z = d
		A = co
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fl
		I = e
		goto a
	}
	zA = 0
	zB = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[158])))
	ad6 = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[159])))
	ad7 = m.Env.PyDict_SetItem(m, eB, ad5, ad6)
	a = m.M
	if ad7 < zA {
		D9 = zA
		goto do
	}
	mF = 0
	zC = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[194])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[207])))
	aea = m.Env.PyDict_SetItem(m, eB, ad8, ad9)
	a = m.M
	if aea < mF {
		D9 = mF
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fl
	P = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if P == 0 {
		cG = 0
		g = f
		i = b
		j = cG
		k = kG
		l = cG
		n = cG
		o = cG
		p = cG
		q = eB
		r = cG
		s = cG
		t = cG
		u = cG
		v = mF
		w = cG
		x = cG
		y = c
		z = d
		A = cG
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fl
		I = e
		goto a
	}
	zD = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < zD {
		goto ec
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = zE
	if zE != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ec:
	zF = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < zF {
		goto ed
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = zG
	if zG != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
ed:
	zH = 0
	kH = 786
	aeb = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[41])))
	fm = Fn944(m, aec)
	a = m.M
	if fm == 0 {
		c0 = 0
		dM = f
		dN = c0
		dO = kH
		dP = c0
		dQ = c0
		dR = c0
		dS = c0
		dT = c0
		dU = c0
		dV = c0
		dW = c0
		dX = zH
		dY = c0
		dZ = c0
		d0 = c
		d1 = d
		d2 = P
		d3 = O
		d4 = N
		d5 = L
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	eC = m.Env.PyDict_New(m)
	a = m.M
	if eC == 0 {
		cH = 0
		g = f
		i = b
		j = cH
		k = kH
		l = cH
		n = cH
		o = cH
		p = cH
		q = fm
		r = cH
		s = cH
		t = cH
		u = cH
		v = zH
		w = cH
		x = cH
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = cH
		I = e
		goto a
	}
	zI = 0
	zJ = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[158])))
	aee = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[159])))
	aef = m.Env.PyDict_SetItem(m, eC, aed, aee)
	a = m.M
	if aef < zI {
		D8 = zI
		goto dp
	}
	mG = 0
	zK = m.G1
	aeg = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[194])))
	aeh = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[151])))
	aei = m.Env.PyDict_SetItem(m, eC, aeg, aeh)
	a = m.M
	if aei < mG {
		D8 = mG
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fm
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if Q == 0 {
		c1 = 0
		g = f
		i = b
		j = c1
		k = kH
		l = c1
		n = c1
		o = c1
		p = c1
		q = fm
		r = c1
		s = c1
		t = c1
		u = c1
		v = mG
		w = c1
		x = c1
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = eC
		I = e
		goto a
	}
	zL = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < zL {
		goto ee
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = zM
	if zM != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ee:
	zN = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < zN {
		goto ef
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = zO
	if zO != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
ef:
	mH = 787
	fn = m.Env.PyDict_New(m)
	a = m.M
	if fn != 0 {
		goto g2
	}
	c2 = 0
	dM = f
	dN = c2
	dO = mH
	dP = c2
	dQ = c2
	dR = c2
	dS = c2
	dT = c2
	dU = c2
	dV = c2
	dW = c2
	dX = c2
	dY = c2
	dZ = Q
	d0 = c
	d1 = d
	d2 = P
	d3 = O
	d4 = N
	d5 = L
	d6 = K
	d7 = J
	d8 = h
	d9 = e
	goto j
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fn
	aem = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aem
	R = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if R == 0 {
		c4 = 0
		g = f
		i = b
		j = c4
		k = mH
		l = c4
		n = c4
		o = c4
		p = c4
		q = c4
		r = c4
		s = c4
		t = c4
		u = c4
		v = mI
		w = c4
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fn
		I = e
		goto a
	}
	zR = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < zR {
		goto eg
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = zS
	if zS != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
eg:
	mJ = 788
	eD = m.Env.PyDict_New(m)
	a = m.M
	if eD == 0 {
		cI = 0
		g = f
		i = b
		j = cI
		k = mJ
		l = cI
		n = cI
		o = cI
		p = cI
		q = R
		r = cI
		s = cI
		t = cI
		u = cI
		v = cI
		w = cI
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = cI
		I = e
		goto a
	}
	zT = 0
	zU = m.G1
	aen = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[158])))
	aeo = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[159])))
	aep = m.Env.PyDict_SetItem(m, eD, aen, aeo)
	a = m.M
	if aep < zT {
		D7 = zT
		goto eh
	}
	mK = 0
	zV = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[194])))
	aer = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[208])))
	aes = m.Env.PyDict_SetItem(m, eD, aeq, aer)
	a = m.M
	if aes < mK {
		D7 = mK
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eD
	aet = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aet
	S = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if S != 0 {
		goto hd
	}
	ea = 0
	g = f
	i = b
	j = ea
	k = mJ
	l = ea
	n = ea
	o = ea
	p = ea
	q = R
	r = ea
	s = ea
	t = ea
	u = ea
	v = ea
	w = mK
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eD
	I = e
	goto a
eh:
	eg = 0
	g = f
	i = b
	j = eg
	k = mJ
	l = eg
	n = eg
	o = eg
	p = eg
	q = R
	r = eg
	s = eg
	t = eg
	u = eg
	v = eg
	w = D7
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eD
	I = e
	goto a
hd:
	zW = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < zW {
		goto ei
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = zX
	if zX != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
ei:
	mL = 789
	fo = m.Env.PyDict_New(m)
	a = m.M
	if fo == 0 {
		c5 = 0
		g = f
		i = b
		j = c5
		k = mL
		l = c5
		n = c5
		o = c5
		p = c5
		q = R
		r = c5
		s = S
		t = c5
		u = c5
		v = c5
		w = c5
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = c5
		I = e
		goto a
	}
	mM = 0
	zY = m.G1
	aeu = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[158])))
	aev = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[209])))
	aew = m.Env.PyDict_SetItem(m, fo, aeu, aev)
	a = m.M
	if !(mM <= aew) {
		eE = 0
		g = f
		i = b
		j = eE
		k = mL
		l = eE
		n = eE
		o = eE
		p = eE
		q = R
		r = eE
		s = S
		t = eE
		u = eE
		v = eE
		w = mM
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fo
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	aex = m.G48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aex
	T = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if T == 0 {
		eF = 0
		g = f
		i = b
		j = eF
		k = mL
		l = eF
		n = eF
		o = eF
		p = eF
		q = R
		r = eF
		s = S
		t = eF
		u = eF
		v = eF
		w = mM
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fo
		I = e
		goto a
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < zZ {
		goto ej
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = z0
	if z0 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ej:
	mN = 790
	fp = m.Env.PyDict_New(m)
	a = m.M
	if fp == 0 {
		eb = 0
		g = f
		i = b
		j = eb
		k = mN
		l = eb
		n = eb
		o = eb
		p = eb
		q = R
		r = T
		s = S
		t = eb
		u = eb
		v = eb
		w = eb
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = eb
		I = e
		goto a
	}
	z1 = m.G1
	aey = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[158])))
	aez = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[210])))
	aeA = m.Env.PyDict_SetItem(m, fp, aey, aez)
	a = m.M
	if !(0 <= aeA) {
		eG = 0
		g = f
		i = b
		j = eG
		k = mN
		l = eG
		n = eG
		o = eG
		p = eG
		q = R
		r = T
		s = S
		t = eG
		u = eG
		v = eG
		w = eG
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fp
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	aeB = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aeB
	U = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if U == 0 {
		eH = 0
		g = f
		i = b
		j = eH
		k = mN
		l = eH
		n = eH
		o = eH
		p = eH
		q = R
		r = T
		s = S
		t = eH
		u = eH
		v = eH
		w = eH
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fp
		I = e
		goto a
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < z2 {
		goto ek
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = z3
	if z3 != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
ek:
	mO = 791
	fq = m.Env.PyDict_New(m)
	a = m.M
	if fq == 0 {
		eI = 0
		g = f
		i = b
		j = eI
		k = mO
		l = eI
		n = eI
		o = eI
		p = eI
		q = R
		r = T
		s = S
		t = eI
		u = eI
		v = eI
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = eI
		I = e
		goto a
	}
	z4 = m.G1
	aeC = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[158])))
	aeD = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[197])))
	aeE = m.Env.PyDict_SetItem(m, fq, aeC, aeD)
	a = m.M
	if !(0 <= aeE) {
		fr = 0
		g = f
		i = b
		j = fr
		k = mO
		l = fr
		n = fr
		o = fr
		p = fr
		q = R
		r = T
		s = S
		t = fr
		u = fr
		v = fr
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fq
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fq
	aeF = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aeF
	V = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if V == 0 {
		fs = 0
		g = f
		i = b
		j = fs
		k = mO
		l = fs
		n = fs
		o = fs
		p = fs
		q = R
		r = T
		s = S
		t = fs
		u = fs
		v = fs
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fq
		I = e
		goto a
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < z5 {
		goto el
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = z6
	if z6 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
el:
	kI = 792
	aeG = m.G1
	aeH = *(*int32)(unsafe.Add(a, uint32(aeG)+uint32(_consts[23])))
	ft = Fn944(m, aeH)
	a = m.M
	if ft == 0 {
		f3 = 0
		g = f
		i = b
		j = f3
		k = kI
		l = f3
		n = f3
		o = f3
		p = f3
		q = R
		r = T
		s = S
		t = f3
		u = f3
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = 0
		I = e
		goto a
	}
	fu = m.Env.PyDict_New(m)
	a = m.M
	if fu == 0 {
		f4 = 0
		g = f
		i = b
		j = f4
		k = kI
		l = f4
		n = f4
		o = f4
		p = f4
		q = R
		r = T
		s = S
		t = f4
		u = f4
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = ft
		I = e
		goto a
	}
	z7 = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[158])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[197])))
	aeK = m.Env.PyDict_SetItem(m, fu, aeI, aeJ)
	a = m.M
	if !(0 <= aeK) {
		hB = 0
		g = f
		i = b
		j = hB
		k = kI
		l = hB
		n = hB
		o = hB
		p = hB
		q = R
		r = T
		s = S
		t = hB
		u = fu
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = ft
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ft
	aD = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aD == 0 {
		hC = 0
		g = f
		i = b
		j = hC
		k = kI
		l = hC
		n = hC
		o = hC
		p = hC
		q = R
		r = T
		s = S
		t = hC
		u = fu
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = ft
		I = e
		goto a
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < z8 {
		goto em
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = z9
	if z9 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
em:
	Aa = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < Aa {
		goto en
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = Ab
	if Ab != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
en:
	Ac = 0
	kJ = 793
	aeL = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[48])))
	fv = Fn944(m, aeM)
	a = m.M
	if fv == 0 {
		hD = 0
		g = f
		i = b
		j = hD
		k = kJ
		l = hD
		n = hD
		o = hD
		p = hD
		q = R
		r = T
		s = S
		t = aD
		u = hD
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = Ac
		I = e
		goto a
	}
	eJ = m.Env.PyDict_New(m)
	a = m.M
	if eJ == 0 {
		iF = 0
		g = f
		i = b
		j = iF
		k = kJ
		l = iF
		n = iF
		o = iF
		p = iF
		q = R
		r = T
		s = S
		t = aD
		u = fv
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = Ac
		I = e
		goto a
	}
	Ad = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[158])))
	aeO = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[159])))
	aeP = m.Env.PyDict_SetItem(m, eJ, aeN, aeO)
	a = m.M
	if aeP < 0 {
		goto eo
	}
	Ae = m.G1
	aeQ = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[194])))
	aeR = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[49])))
	aeS = m.Env.PyDict_SetItem(m, eJ, aeQ, aeR)
	a = m.M
	if aeS < 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	br = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if br != 0 {
		goto he
	}
	iG = 0
	g = f
	i = b
	j = iG
	k = kJ
	l = iG
	n = iG
	o = iG
	p = iG
	q = R
	r = T
	s = S
	t = aD
	u = fv
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eJ
	I = e
	goto a
eo:
	i8 = 0
	g = f
	i = b
	j = i8
	k = kJ
	l = i8
	n = i8
	o = i8
	p = i8
	q = R
	r = T
	s = S
	t = aD
	u = fv
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eJ
	I = e
	goto a
he:
	Af = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Af {
		goto ep
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = Ag
	if Ag != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
ep:
	Ah = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < Ah {
		goto eq
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Ai
	if Ai != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
eq:
	mP = 794
	fw = m.Env.PyDict_New(m)
	a = m.M
	if fw == 0 {
		hE = 0
		g = f
		i = b
		j = hE
		k = mP
		l = br
		n = hE
		o = hE
		p = hE
		q = R
		r = T
		s = S
		t = aD
		u = hE
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = hE
		I = e
		goto a
	}
	Aj = m.G1
	aeT = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[158])))
	aeU = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[211])))
	aeV = m.Env.PyDict_SetItem(m, fw, aeT, aeU)
	a = m.M
	if !(0 <= aeV) {
		iH = 0
		g = f
		i = b
		j = iH
		k = mP
		l = br
		n = iH
		o = iH
		p = iH
		q = R
		r = T
		s = S
		t = aD
		u = iH
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fw
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fw
	aeW = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aeW
	b5 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if b5 == 0 {
		iI = 0
		g = f
		i = b
		j = iI
		k = mP
		l = br
		n = iI
		o = iI
		p = iI
		q = R
		r = T
		s = S
		t = aD
		u = iI
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fw
		I = e
		goto a
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < Ak {
		goto er
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = Al
	if Al != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
er:
	kK = 795
	ec = m.Env.PyDict_New(m)
	a = m.M
	if ec == 0 {
		iJ = 0
		g = f
		i = b
		j = iJ
		k = kK
		l = br
		n = iJ
		o = iJ
		p = iJ
		q = R
		r = T
		s = S
		t = aD
		u = b5
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = iJ
		I = e
		goto a
	}
	Am = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[158])))
	aeY = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[212])))
	aeZ = m.Env.PyDict_SetItem(m, ec, aeX, aeY)
	a = m.M
	if aeZ < 0 {
		goto es
	}
	hF = m.Env.PyDict_New(m)
	a = m.M
	if hF == 0 {
		goto es
	}
	ae0 = m.G1
	ae1 = *(*int32)(unsafe.Add(a, uint32(ae0)+uint32(_consts[213])))
	ae2 = m.Env.PyDict_SetItem(m, ec, ae1, hF)
	a = m.M
	if 0 <= ae2 {
		goto hf
	}
	mQ = 0
	g = f
	i = b
	j = mQ
	k = kK
	l = br
	n = mQ
	o = mQ
	p = hF
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = ec
	I = e
	goto a
es:
	kT = 0
	g = f
	i = b
	j = kT
	k = kK
	l = br
	n = kT
	o = kT
	p = kT
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = ec
	I = e
	goto a
hf:
	An = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < An {
		goto et
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Ao
	if Ao != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	ae3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae3
	b6 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if b6 != 0 {
		goto hg
	}
	iL = kK
	iM = 0
	iN = ec
X:
	mR = 0
	g = f
	i = b
	j = mR
	k = iL
	l = br
	n = mR
	o = mR
	p = iM
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = iN
	I = e
	goto a
hh:
	Av = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Av {
		goto eu
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Aw
	if Aw != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
eu:
	mS = 797
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp != 0 {
		goto hi
	}
	kS = 0
a1:
	D6 = 0
	g = f
	i = b
	j = D6
	k = mS
	l = br
	n = eK
	o = D6
	p = b6
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = kS
	I = e
	goto a
hg:
	Ap = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Ap {
		goto ev
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Aq
	if Aq != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ev:
	iK = 796
	c6 = m.Env.PyDict_New(m)
	a = m.M
	if c6 == 0 {
		iL = iK
		iM = b6
		iN = 0
		goto X
	}
	Ar = m.G1
	ae4 = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[158])))
	ae5 = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[212])))
	ae6 = m.Env.PyDict_SetItem(m, c6, ae4, ae5)
	a = m.M
	if ae6 < 0 {
		iL = iK
		iM = b6
		iN = c6
		goto X
	}
	hG = m.Env.PyDict_New(m)
	a = m.M
	if hG == 0 {
		iL = iK
		iM = b6
		iN = c6
		goto X
	}
	ae7 = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(ae7)+uint32(_consts[213])))
	ae9 = m.Env.PyDict_SetItem(m, c6, ae8, hG)
	a = m.M
	if !(0 <= ae9) {
		As = 0
		g = f
		i = b
		j = As
		k = iK
		l = br
		n = hG
		o = As
		p = b6
		q = R
		r = T
		s = S
		t = aD
		u = b5
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = c6
		I = e
		goto a
	}
	At = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < At {
		goto ew
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Au
	if Au != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	afa = m.G29
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afa
	eK = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if eK != 0 {
		goto hh
	}
	iL = iK
	iM = b6
	iN = c6
	goto X
hi:
	Ax = m.G1
	afb = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[158])))
	afc = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[212])))
	afd = m.Env.PyDict_SetItem(m, cp, afb, afc)
	a = m.M
	if afd < 0 {
		kS = cp
		goto a1
	}
	hH = m.Env.PyDict_New(m)
	a = m.M
	if hH == 0 {
		kS = cp
		goto a1
	}
	afe = m.G1
	aff = *(*int32)(unsafe.Add(a, uint32(afe)+uint32(_consts[213])))
	afg = m.Env.PyDict_SetItem(m, cp, aff, hH)
	a = m.M
	if !(0 <= afg) {
		g = f
		i = b
		j = 0
		k = mS
		l = br
		n = eK
		o = hH
		p = b6
		q = R
		r = T
		s = S
		t = aD
		u = b5
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = cp
		I = e
		goto a
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Ay {
		goto ex
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Az
	if Az != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
ex:
	afh = m.G1
	afi = *(*int32)(unsafe.Add(a, uint32(afh)+uint32(_consts[214])))
	afj = m.G23
	afk = m.Env.PyDict_SetItem(m, cp, afi, afj)
	a = m.M
	if afk < 0 {
		kS = cp
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	afl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afl
	hI = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if hI == 0 {
		AA = 0
		g = f
		i = b
		j = AA
		k = mS
		l = br
		n = eK
		o = AA
		p = b6
		q = R
		r = T
		s = S
		t = aD
		u = b5
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = cp
		I = e
		goto a
	}
	AB = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < AB {
		goto ey
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = AC
	if AC != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ey:
	mT = 798
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq != 0 {
		goto hj
	}
	kO = 0
a2:
	kP = 0
	kQ = mT
	kR = kO
a3:
	g = f
	i = b
	j = kP
	k = kQ
	l = br
	n = eK
	o = hI
	p = b6
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = kR
	I = e
	goto a
hj:
	AD = m.G1
	afm = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[158])))
	afn = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[212])))
	afo = m.Env.PyDict_SetItem(m, cq, afm, afn)
	a = m.M
	if afo < 0 {
		kO = cq
		goto a2
	}
	hJ = m.Env.PyDict_New(m)
	a = m.M
	if hJ == 0 {
		kO = cq
		goto a2
	}
	afp = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[213])))
	afr = m.Env.PyDict_SetItem(m, cq, afq, hJ)
	a = m.M
	if !(0 <= afr) {
		kP = hJ
		kQ = mT
		kR = cq
		goto a3
	}
	AE = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < AE {
		goto ez
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = AF
	if AF != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
ez:
	afs = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(afs)+uint32(_consts[214])))
	afu = m.G23
	afv = m.Env.PyDict_SetItem(m, cq, aft, afu)
	a = m.M
	if afv < 0 {
		kO = cq
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	afw = m.G13
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afw
	hK = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if hK == 0 {
		kP = 0
		kQ = mT
		kR = cq
		goto a3
	}
	AG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < AG {
		goto eA
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = AH
	if AH != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	hL = m.Env.PyTuple_FromArray(m, b+48, int32(24))
	a = m.M
	if hL == 0 {
		kP = hK
		kQ = 775
		kR = 0
		goto a3
	}
	AI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < AI {
		goto eB
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = AJ
	if AJ != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
eB:
	AK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < AK {
		goto eC
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = AL
	if AL != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
eC:
	AM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < AM {
		goto eD
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = AN
	if AN != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eD:
	AO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < AO {
		goto eE
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = AP
	if AP != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
eE:
	AQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < AQ {
		goto eF
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = AR
	if AR != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
eF:
	AS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < AS {
		goto eG
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = AT
	if AT != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
eG:
	AU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < AU {
		goto eH
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = AV
	if AV != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
eH:
	AW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < AW {
		goto eI
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = AX
	if AX != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
eI:
	AY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < AY {
		goto eJ
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = AZ
	if AZ != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
eJ:
	A0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < A0 {
		goto eK
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = A1
	if A1 != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
eK:
	A2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < A2 {
		goto eL
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = A3
	if A3 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
eL:
	A4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < A4 {
		goto eM
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = A5
	if A5 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
eM:
	A6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < A6 {
		goto eN
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = A7
	if A7 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
eN:
	A8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < A8 {
		goto eO
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = A9
	if A9 != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
eO:
	Ba = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Ba {
		goto eP
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Bb
	if Bb != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
eP:
	Bc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Bc {
		goto eQ
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Bd
	if Bd != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
eQ:
	Be = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Be {
		goto eR
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Bf
	if Bf != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
eR:
	Bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Bg {
		goto eS
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Bh
	if Bh != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
eS:
	Bi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Bi {
		goto eT
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Bj
	if Bj != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
eT:
	Bk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Bk {
		goto eU
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = Bl
	if Bl != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
eU:
	Bm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Bm {
		goto eV
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Bn
	if Bn != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
eV:
	Bo = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < Bo {
		goto eW
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = Bp
	if Bp != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
eW:
	Bq = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Bq {
		goto eX
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Br
	if Br != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
eX:
	Bs = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Bs {
		goto eY
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = Bt
	if Bt != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
eY:
	Bu = 0
	Bv = m.G1
	afx = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[1])))
	afy = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[215])))
	afz = m.Env.PyDict_SetItem(m, afx, afy, hL)
	a = m.M
	if !(Bu <= afz) {
		bS = 0
		F5 = 1
		F6 = bS
		F7 = 774
		F8 = bS
		F9 = bS
		Ga = bS
		Gb = bS
		Gc = bS
		Gd = bS
		Ge = bS
		Gf = Bu
		Gg = bS
		Gh = bS
		Gi = bS
		Gj = bS
		Gk = bS
		Gl = bS
		Gm = bS
		Gn = hL
		goto c8
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Bw {
		goto eZ
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = Bx
	if Bx != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
eZ:
	By = 801
	fx = m.Env.PyDict_New(m)
	a = m.M
	if fx == 0 {
		eR = By
		goto n
	}
	Bz = 0
	BA = m.G1
	afA = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[158])))
	afB = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[159])))
	afC = m.Env.PyDict_SetItem(m, fx, afA, afB)
	a = m.M
	if afC < Bz {
		na = Bz
		goto a4
	}
	BB = 0
	BC = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[194])))
	afE = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[216])))
	afF = m.Env.PyDict_SetItem(m, fx, afD, afE)
	a = m.M
	if afF < BB {
		na = BB
		goto a4
	}
	BD = 0
	BE = m.G1
	afG = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[1])))
	afH = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[217])))
	afI = m.Env.PyDict_SetItem(m, afG, afH, fx)
	a = m.M
	if afI < BD {
		na = BD
		goto a4
	}
	BF = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < BF {
		goto e0
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = BG
	if BG != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
e0:
	mU = 804
	ed = m.Env.PyDict_New(m)
	a = m.M
	if ed == 0 {
		eR = mU
		goto n
	}
	BH = 0
	BI = m.G1
	afJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[218])))
	afK = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[34])))
	afL = m.Env.PyDict_SetItem(m, ed, afJ, afK)
	a = m.M
	if afL < BH {
		kN = BH
		goto Y
	}
	BJ = 0
	BK = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[219])))
	afN = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[108])))
	afO = m.Env.PyDict_SetItem(m, ed, afM, afN)
	a = m.M
	if afO < BJ {
		kN = BJ
		goto Y
	}
	BL = 0
	BM = m.G1
	afP = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[109])))
	afQ = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[110])))
	afR = m.Env.PyDict_SetItem(m, ed, afP, afQ)
	a = m.M
	if afR < BL {
		kN = BL
		goto Y
	}
	mV = 0
	iO = m.G1
	afS = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[220])))
	afT = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[112])))
	afU = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	afV = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[221])))
	fy = Fn947(m, iO+682768, afS, mV, afT, afU, afV)
	a = m.M
	if fy == mV {
		kN = mV
		goto Y
	}
	afW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+76)) = ed
	iP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iP {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iP + 1
	if iP == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iP
	if iP != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
a5:
	BN = 0
	BO = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[1])))
	afY = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[220])))
	afZ = m.Env.PyDict_SetItem(m, afX, afY, fy)
	a = m.M
	if BN <= afZ {
		goto hk
	}
	nc = 1
	nd = fy
	ne = mU
	nf = BN
	goto aP
e1:
	i7 = 0
	Os = D1
	Ot = b
	Ou = D2
	Ov = D3
	Ow = i7
	Ox = i7
	Oy = D4
	Oz = i7
	OA = i7
	OB = i7
	OC = D5
	goto fy
n:
	nb = 0
	D1 = 1
	D2 = nb
	D3 = eR
	D4 = nb
	D5 = nb
	goto e1
a4:
	a5 = 0
	ga = 1
	gb = a5
	gc = By
	gd = a5
	ge = a5
	gf = a5
	gg = a5
	gh = a5
	gi = a5
	gj = a5
	gk = a5
	gl = a5
	gm = a5
	gn = a5
	gp = na
	gq = a5
	gr = a5
	gs = a5
	gt = a5
	gu = a5
	gv = a5
	gw = a5
	gx = fx
	goto v
Y:
	a4 = 0
	ga = 1
	gb = a4
	gc = mU
	gd = a4
	ge = a4
	gf = a4
	gg = a4
	gh = a4
	gi = a4
	gj = a4
	gk = a4
	gl = a4
	gm = a4
	gn = a4
	gp = kN
	gq = a4
	gr = a4
	gs = a4
	gt = a4
	gu = a4
	gv = a4
	gw = a4
	gx = ed
	goto v
hk:
	BP = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < BP {
		goto e2
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = BQ
	if BQ != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
e2:
	mW = 818
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		eR = mW
		goto n
	}
	BR = 0
	BS = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[222])))
	af1 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[123])))
	af2 = m.Env.PyDict_SetItem(m, cJ, af0, af1)
	a = m.M
	if af2 < BR {
		hQ = BR
		goto x
	}
	BT = 0
	BU = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[121])))
	af4 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[119])))
	af5 = m.Env.PyDict_SetItem(m, cJ, af3, af4)
	a = m.M
	if af5 < BT {
		hQ = BT
		goto x
	}
	BV = 0
	BW = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[122])))
	af7 = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[123])))
	af8 = m.Env.PyDict_SetItem(m, cJ, af6, af7)
	a = m.M
	if af8 < BV {
		hQ = BV
		goto x
	}
	BX = 0
	BY = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[131])))
	aga = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[117])))
	agb = m.Env.PyDict_SetItem(m, cJ, af9, aga)
	a = m.M
	if agb < BX {
		hQ = BX
		goto x
	}
	BZ = 0
	B0 = m.G1
	agc = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[109])))
	agd = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[108])))
	age = m.Env.PyDict_SetItem(m, cJ, agc, agd)
	a = m.M
	if age < BZ {
		hQ = BZ
		goto x
	}
	mX = 0
	iQ = m.G1
	agf = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[223])))
	agg = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[112])))
	agh = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[1])))
	agi = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[224])))
	fz = Fn947(m, iQ+682784, agf, mX, agg, agh, agi)
	a = m.M
	if fz == mX {
		hQ = mX
		goto x
	}
	agj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+76)) = cJ
	iR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iR + 1
	if iR == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iR
	if iR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
a6:
	B1 = 0
	B2 = m.G1
	agk = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[1])))
	agl = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[223])))
	agm = m.Env.PyDict_SetItem(m, agk, agl, fz)
	a = m.M
	if B1 <= agm {
		goto hl
	}
	a0 = 0
	ga = 1
	gb = a0
	gc = mW
	gd = a0
	ge = a0
	gf = a0
	gg = a0
	gh = a0
	gi = a0
	gj = a0
	gk = a0
	gl = a0
	gm = a0
	gn = a0
	gp = B1
	gq = a0
	gr = a0
	gs = a0
	gt = a0
	gu = a0
	gv = a0
	gw = a0
	gx = fz
	goto v
x:
	nc = 1
	nd = cJ
	ne = mW
	nf = hQ
	goto aP
hl:
	B3 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < B3 {
		goto e3
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = B4
	if B4 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
e3:
	kL = 826
	c7 = m.Env.PyDict_New(m)
	a = m.M
	if c7 == 0 {
		eR = kL
		goto n
	}
	B5 = 0
	agn = m.G1
	ago = *(*int32)(unsafe.Add(a, uint32(agn)+uint32(_consts[131])))
	agp = m.G24
	agq = m.Env.PyDict_SetItem(m, c7, ago, agp)
	a = m.M
	if agq < B5 {
		m9 = B5
		goto a7
	}
	mY = 0
	agr = m.G1
	ags = *(*int32)(unsafe.Add(a, uint32(agr)+uint32(_consts[121])))
	agt = m.G5
	agu = m.Env.PyDict_SetItem(m, c7, ags, agt)
	a = m.M
	if agu < mY {
		m9 = mY
		goto a7
	}
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		m9 = mY
		goto a7
	}
	B6 = 0
	B7 = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[105])))
	agw = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[62])))
	agx = m.Env.PyDict_SetItem(m, bs, agv, agw)
	a = m.M
	if agx < B6 {
		i6 = B6
		goto J
	}
	B8 = 0
	B9 = m.G1
	agy = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[116])))
	agz = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[117])))
	agA = m.Env.PyDict_SetItem(m, bs, agy, agz)
	a = m.M
	if agA < B8 {
		i6 = B8
		goto J
	}
	Ca = 0
	Cb = m.G1
	agB = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[136])))
	agC = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[137])))
	agD = m.Env.PyDict_SetItem(m, bs, agB, agC)
	a = m.M
	if agD < Ca {
		i6 = Ca
		goto J
	}
	Cc = 0
	Cd = m.G1
	agE = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[122])))
	agF = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[123])))
	agG = m.Env.PyDict_SetItem(m, bs, agE, agF)
	a = m.M
	if agG < Cc {
		i6 = Cc
		goto J
	}
	Ce = 0
	Cf = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[131])))
	agI = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[117])))
	agJ = m.Env.PyDict_SetItem(m, bs, agH, agI)
	a = m.M
	if agJ < Ce {
		i6 = Ce
		goto J
	}
	Cg = m.G1
	agK = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[121])))
	agL = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[119])))
	agM = m.Env.PyDict_SetItem(m, bs, agK, agL)
	a = m.M
	if agM < 0 {
		goto Z
	}
	Ch = m.G1
	agN = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[138])))
	agO = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[102])))
	agP = m.Env.PyDict_SetItem(m, bs, agN, agO)
	a = m.M
	if agP < 0 {
		goto Z
	}
	Ci = m.G1
	agQ = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[109])))
	agR = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[140])))
	agS = m.Env.PyDict_SetItem(m, bs, agQ, agR)
	a = m.M
	if agS < 0 {
		goto Z
	}
	iS = m.G1
	agT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[225])))
	Cj = 0
	agU = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[112])))
	agV = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[1])))
	agW = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[226])))
	eL = Fn947(m, iS+682800, agT, Cj, agU, agV, agW)
	a = m.M
	if eL == Cj {
		goto Z
	}
	agX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+68)) = c7
	Ck = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Ck {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = Ck + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(eL)+76)) = bs
	Cl = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < Cl {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = Cl + 1
hn:
	Cm = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Cm {
		goto e4
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Cn
	if Cn != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
e4:
	Co = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < Co {
		goto e5
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = Cp
	if Cp != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
e5:
	Cq = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[1])))
	agZ = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[225])))
	ag0 = m.Env.PyDict_SetItem(m, agY, agZ, eL)
	a = m.M
	if 0 <= ag0 {
		goto ho
	}
	cO = 1
	cP = 0
	cQ = kL
	cR = eL
	goto c
e6:
	bh = 0
	ga = DY
	gb = DZ
	gc = kL
	gd = bh
	ge = bh
	gf = bh
	gg = bh
	gh = bh
	gi = bh
	gj = bh
	gk = bh
	gl = bh
	gm = bh
	gn = bh
	gp = D0
	gq = bh
	gr = bh
	gs = bh
	gt = bh
	gu = bh
	gv = bh
	gw = bh
	gx = c7
	goto v
a7:
	DY = 1
	DZ = 0
	D0 = m9
	goto e6
J:
	DY = 1
	DZ = bs
	D0 = i6
	goto e6
Z:
	bg = 0
	dk = 1
	dl = b
	dm = bs
	dn = kL
	do = bg
	dp = bg
	dq = bg
	dr = bg
	ds = bg
	dt = bg
	du = bg
	dv = bg
	dw = bg
	dx = bg
	dy = bg
	dz = bg
	dA = bg
	dB = bg
	dC = bg
	dD = bg
	dE = bg
	dF = bg
	dG = c7
	goto i
ho:
	Cr = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < Cr {
		goto e7
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = Cs
	if Cs != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
e7:
	mZ = 954
	ee = m.Env.PyDict_New(m)
	a = m.M
	if ee == 0 {
		eR = mZ
		goto n
	}
	Ct = m.G1
	ag1 = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[227])))
	ag2 = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[228])))
	ag3 = m.Env.PyDict_SetItem(m, ee, ag1, ag2)
	a = m.M
	if ag3 < 0 {
		goto aa
	}
	Cu = m.G1
	ag4 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[105])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[62])))
	ag6 = m.Env.PyDict_SetItem(m, ee, ag4, ag5)
	a = m.M
	if ag6 < 0 {
		goto aa
	}
	Cv = m.G1
	ag7 = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[109])))
	ag8 = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[62])))
	ag9 = m.Env.PyDict_SetItem(m, ee, ag7, ag8)
	a = m.M
	if ag9 < 0 {
		goto aa
	}
	iT = m.G1
	aha = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[229])))
	Cw = 0
	ahb = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[112])))
	ahc = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[1])))
	ahd = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[230])))
	fA = Fn947(m, iT+682816, aha, Cw, ahb, ahc, ahd)
	a = m.M
	if fA == Cw {
		goto aa
	}
	ahe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+76)) = ee
	iU = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iU {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iU + 1
	if iU == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iU
	if iU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
a8:
	Cx = m.G1
	ahf = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[1])))
	ahg = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[229])))
	ahh = m.Env.PyDict_SetItem(m, ahf, ahg, fA)
	a = m.M
	if 0 <= ahh {
		goto hp
	}
	dh = 1
	di = fA
	dj = mZ
	goto h
aa:
	cO = 1
	cP = 0
	cQ = mZ
	cR = ee
	goto c
hp:
	Cy = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < Cy {
		goto e8
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = Cz
	if Cz != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
e8:
	m0 = 976
	eM = m.Env.PyDict_New(m)
	a = m.M
	if eM == 0 {
		eR = m0
		goto n
	}
	CA = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[231])))
	ahj = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[34])))
	ahk = m.Env.PyDict_SetItem(m, eM, ahi, ahj)
	a = m.M
	if ahk < 0 {
		goto a9
	}
	CB = m.G1
	ahl = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[109])))
	ahm = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[34])))
	ahn = m.Env.PyDict_SetItem(m, eM, ahl, ahm)
	a = m.M
	if ahn < 0 {
		goto a9
	}
	iV = m.G1
	aho = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[232])))
	CC = 0
	ahp = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[112])))
	ahq = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[1])))
	ahr = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[233])))
	fB = Fn947(m, iV+682832, aho, CC, ahp, ahq, ahr)
	a = m.M
	if fB == CC {
		goto a9
	}
	ahs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+76)) = eM
	iW = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iW {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = iW + 1
	if iW == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = iW
	if iW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ba:
	CD = m.G1
	aht = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[1])))
	ahu = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[232])))
	ahv = m.Env.PyDict_SetItem(m, aht, ahu, fB)
	a = m.M
	if 0 <= ahv {
		goto hq
	}
	cO = 1
	cP = 0
	cQ = m0
	cR = fB
	goto c
a9:
	dh = 1
	di = eM
	dj = m0
	goto h
hq:
	CE = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < CE {
		goto e9
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = CF
	if CF != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
e9:
	f5 = 998
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		DX = f5
		goto fa
	}
	ahw = m.G1
	ahx = *(*int32)(unsafe.Add(a, uint32(ahw)+uint32(_consts[77])))
	hM = Fn944(m, ahx)
	a = m.M
	if hM == 0 {
		goto bb
	}
	ahy = m.G25
	ahz = m.Env.PyDict_SetItem(m, b7, ahy, hM)
	a = m.M
	if 0 <= ahz {
		goto hr
	}
	cO = 1
	cP = hM
	cQ = f5
	cR = b7
	goto c
fa:
	dh = 1
	di = 0
	dj = DX
	goto h
bb:
	cO = 1
	cP = 0
	cQ = f5
	cR = b7
	goto c
hr:
	CG = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < CG {
		goto fb
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = CH
	if CH != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
fb:
	ahA = m.G1
	ahB = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[76])))
	hN = Fn944(m, ahB)
	a = m.M
	if hN == 0 {
		CI = 0
		D1 = 1
		D2 = CI
		D3 = f5
		D4 = b7
		D5 = CI
		goto e1
	}
	ahC = m.G22
	ahD = m.Env.PyDict_SetItem(m, b7, ahC, hN)
	a = m.M
	if !(0 <= ahD) {
		cO = 1
		cP = hN
		cQ = f5
		cR = b7
		goto c
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < CJ {
		goto fc
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = CK
	if CK != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
fc:
	ahE = m.G1
	ahF = *(*int32)(unsafe.Add(a, uint32(ahE)+uint32(_consts[23])))
	f6 = Fn944(m, ahF)
	a = m.M
	if f6 == 0 {
		goto bb
	}
	ahG = m.G1
	ahH = *(*int32)(unsafe.Add(a, uint32(ahG)+uint32(_consts[234])))
	hO = Fn944(m, ahH)
	a = m.M
	if hO == 0 {
		cO = 1
		cP = f6
		cQ = f5
		cR = b7
		goto c
	}
	ahI = m.Env.PyDict_SetItem(m, b7, f6, hO)
	a = m.M
	if !(0 <= ahI) {
		bt = 0
		dk = 1
		dl = b
		dm = f6
		dn = f5
		do = bt
		dp = bt
		dq = b7
		dr = bt
		ds = bt
		dt = bt
		du = bt
		dv = bt
		dw = bt
		dx = bt
		dy = bt
		dz = bt
		dA = bt
		dB = bt
		dC = bt
		dD = bt
		dE = bt
		dF = bt
		dG = hO
		goto i
	}
	CL = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < CL {
		goto fd
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = CM
	if CM != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
fd:
	CN = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < CN {
		goto fe
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = CO
	if CO != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
fe:
	CP = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[1])))
	ahK = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[235])))
	ahL = m.Env.PyDict_SetItem(m, ahJ, ahK, b7)
	a = m.M
	if ahL < 0 {
		goto bb
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < CQ {
		goto ff
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = CR
	if CR != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ff:
	m1 = 1001
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		eR = m1
		goto n
	}
	CS = m.G1
	ahM = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[236])))
	ahN = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[34])))
	ahO = m.Env.PyDict_SetItem(m, cK, ahM, ahN)
	a = m.M
	if ahO < 0 {
		goto y
	}
	CT = m.G1
	ahP = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[237])))
	ahQ = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[61])))
	ahR = m.Env.PyDict_SetItem(m, cK, ahP, ahQ)
	a = m.M
	if ahR < 0 {
		goto y
	}
	CU = m.G1
	ahS = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[238])))
	ahT = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[123])))
	ahU = m.Env.PyDict_SetItem(m, cK, ahS, ahT)
	a = m.M
	if ahU < 0 {
		goto y
	}
	CV = m.G1
	ahV = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[239])))
	ahW = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[117])))
	ahX = m.Env.PyDict_SetItem(m, cK, ahV, ahW)
	a = m.M
	if ahX < 0 {
		goto y
	}
	CW = m.G1
	ahY = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[109])))
	ahZ = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[240])))
	ah0 = m.Env.PyDict_SetItem(m, cK, ahY, ahZ)
	a = m.M
	if ah0 < 0 {
		goto y
	}
	iX = m.G1
	ah1 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[241])))
	CX = 0
	ah2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[112])))
	ah3 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1])))
	ah4 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[242])))
	eN = Fn947(m, iX+682848, ah1, CX, ah2, ah3, ah4)
	a = m.M
	if eN == CX {
		goto y
	}
	ah5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
	a = m.M
	ah6 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(eN)+64)) = m2
	CY = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < CY {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(m2))) = CY + 1
hs:
	*(*int32)(unsafe.Add(a, uint32(eN)+76)) = cK
	iY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iY {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = iY + 1
	if iY == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = iY
	if iY != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bc:
	CZ = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[1])))
	ah8 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[241])))
	ah9 = m.Env.PyDict_SetItem(m, ah7, ah8, eN)
	a = m.M
	if 0 <= ah9 {
		goto ht
	}
	a1 = 0
	dk = 1
	dl = b
	dm = a1
	dn = m1
	do = a1
	dp = a1
	dq = a1
	dr = a1
	ds = a1
	dt = a1
	du = a1
	dv = a1
	dw = a1
	dx = a1
	dy = a1
	dz = a1
	dA = a1
	dB = a1
	dC = a1
	dD = a1
	dE = a1
	dF = a1
	dG = eN
	goto i
y:
	cO = 1
	cP = 0
	cQ = m1
	cR = cK
	goto c
ht:
	C0 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < C0 {
		goto fg
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = C1
	if C1 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
fg:
	m3 = 1030
	ef = m.Env.PyDict_New(m)
	a = m.M
	if ef == 0 {
		eR = m3
		goto n
	}
	C2 = m.G1
	aia = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[236])))
	aib = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[34])))
	aic = m.Env.PyDict_SetItem(m, ef, aia, aib)
	a = m.M
	if aic < 0 {
		goto ab
	}
	C3 = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[237])))
	aie = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[61])))
	aif = m.Env.PyDict_SetItem(m, ef, aid, aie)
	a = m.M
	if aif < 0 {
		goto ab
	}
	C4 = m.G1
	aig = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[109])))
	aih = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[243])))
	aii = m.Env.PyDict_SetItem(m, ef, aig, aih)
	a = m.M
	if aii < 0 {
		goto ab
	}
	iZ = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[244])))
	C5 = 0
	aik = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[112])))
	ail = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[1])))
	aim = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[245])))
	fC = Fn947(m, iZ+682864, aij, C5, aik, ail, aim)
	a = m.M
	if fC == C5 {
		goto ab
	}
	ain = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC)+76)) = ef
	i0 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < i0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = i0 + 1
	if i0 == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = i0
	if i0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bd:
	C6 = m.G1
	aio = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[1])))
	aip = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[244])))
	aiq = m.Env.PyDict_SetItem(m, aio, aip, fC)
	a = m.M
	if 0 <= aiq {
		goto hu
	}
	cO = 1
	cP = 0
	cQ = m3
	cR = fC
	goto c
ab:
	a3 = 0
	dk = 1
	dl = b
	dm = a3
	dn = m3
	do = a3
	dp = a3
	dq = a3
	dr = a3
	ds = a3
	dt = a3
	du = a3
	dv = a3
	dw = a3
	dx = a3
	dy = a3
	dz = a3
	dA = a3
	dB = a3
	dC = a3
	dD = a3
	dE = a3
	dF = a3
	dG = ef
	goto i
hu:
	C7 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < C7 {
		goto fh
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = C8
	if C8 != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
fh:
	m4 = 1150
	eO = m.Env.PyDict_New(m)
	a = m.M
	if eO == 0 {
		eR = m4
		goto n
	}
	C9 = m.G1
	air = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[222])))
	ais = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[123])))
	ait = m.Env.PyDict_SetItem(m, eO, air, ais)
	a = m.M
	if ait < 0 {
		goto be
	}
	Da = m.G1
	aiu = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[109])))
	aiv = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[123])))
	aiw = m.Env.PyDict_SetItem(m, eO, aiu, aiv)
	a = m.M
	if aiw < 0 {
		goto be
	}
	i1 = m.G1
	aix = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[246])))
	Db = 0
	aiy = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[112])))
	aiz = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[1])))
	aiA = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[247])))
	fD = Fn947(m, i1+682880, aix, Db, aiy, aiz, aiA)
	a = m.M
	if fD == Db {
		goto be
	}
	aiB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+76)) = eO
	i2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < i2 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = i2 + 1
	if i2 == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = i2
	if i2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bf:
	Dc = m.G1
	aiC = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[1])))
	aiD = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[246])))
	aiE = m.Env.PyDict_SetItem(m, aiC, aiD, fD)
	a = m.M
	if 0 <= aiE {
		goto hv
	}
	a2 = 0
	dk = 1
	dl = b
	dm = a2
	dn = m4
	do = a2
	dp = a2
	dq = a2
	dr = a2
	ds = a2
	dt = a2
	du = a2
	dv = a2
	dw = a2
	dx = a2
	dy = a2
	dz = a2
	dA = a2
	dB = a2
	dC = a2
	dD = a2
	dE = a2
	dF = a2
	dG = fD
	goto i
be:
	cO = 1
	cP = 0
	cQ = m4
	cR = eO
	goto c
hv:
	Dd = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < Dd {
		goto fi
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = De
	if De != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
fi:
	aiF = m.G17
	aiG = *(*int32)(unsafe.Add(a, uint32(aiF)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aiG
	kM = 1157
	b8 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b8 == 0 {
		DX = kM
		goto fa
	}
	Df = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Df {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = Df + 1
hw:
	bD = Fn952(m, b8)
	a = m.M
	if bD != 0 {
		goto hx
	}
	m6 = 1
	m7 = 0
	m8 = b8
fj:
	DT = m6
	DU = m7
	DV = 0
	DW = m8
hy:
	bF = 0
	dk = DT
	dl = b
	dm = DU
	dn = kM
	do = bF
	dp = DV
	dq = DW
	dr = bF
	ds = bF
	dt = bF
	du = bF
	dv = bF
	dw = bF
	dx = bF
	dy = bF
	dz = bF
	dA = bF
	dB = bF
	dC = bF
	dD = bF
	dE = bF
	dF = bF
	dG = b8
	goto i
hx:
	Dg = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Dg {
		goto fk
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Dh
	if Dh != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
fk:
	cr = Fn953(m, bD)
	a = m.M
	if cr == 0 {
		m6 = 1
		m7 = bD
		m8 = 0
		goto fj
	}
	m5 = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[248])))
	aiH = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[112])))
	aiI = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[249])))
	bT = Fn954(m, cr, bD, Di, Di, aiH, aiI)
	a = m.M
	if bT == 0 {
		m6 = 1
		m7 = bD
		m8 = cr
		goto fj
	}
	if bD == b8 {
		goto hz
	}
	aiJ = m.G1
	aiK = m.Env.PyDict_SetItemString(m, bT, aiJ+83084, b8)
	a = m.M
	if !(0 <= aiK) {
		DT = 1
		DU = bD
		DV = bT
		DW = cr
		goto hy
	}
hz:
	Dj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Dj {
		goto fl
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Dk
	if Dk != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
fl:
	eP = m.Env.PyDict_New(m)
	a = m.M
	if eP == 0 {
		ol = 1
		om = bD
		on = 1162
		oo = bT
		op = cr
		goto bk
	}
	Dl = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[250])))
	aiM = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[123])))
	aiN = m.Env.PyDict_SetItem(m, eP, aiL, aiM)
	a = m.M
	if aiN < 0 {
		goto bg
	}
	Dm = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[109])))
	aiP = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[110])))
	aiQ = m.Env.PyDict_SetItem(m, eP, aiO, aiP)
	a = m.M
	if aiQ < 0 {
		goto bg
	}
	i3 = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[251])))
	Dn = 0
	aiS = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[112])))
	aiT = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	aiU = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[252])))
	eQ = Fn947(m, i3+682896, aiR, Dn, aiS, aiT, aiU)
	a = m.M
	if eQ == Dn {
		goto bg
	}
	aiV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+76)) = eP
	i4 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < i4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = i4 + 1
	if i4 == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = i4
	if i4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bh:
	aiW = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aiX = m.G9
	aiY = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(aiY)+uint32(_consts[253])))
	if aiW != aiX {
		goto hA
	}
	aiZ = m.Env.PyDict_SetItem(m, bT, Do, eQ)
	a = m.M
	Dp = aiZ
hB:
	if 0 <= Dp {
		goto hC
	}
	lo = 1
	lp = bD
	lq = 1162
	lr = bT
	ls = cr
	lt = eQ
	goto ad
bg:
	bE = 0
	dk = 1
	dl = b
	dm = bD
	dn = 1162
	do = bE
	dp = bT
	dq = cr
	dr = bE
	ds = bE
	dt = bE
	du = bE
	dv = bE
	dw = bE
	dx = bE
	dy = bE
	dz = bE
	dA = bE
	dB = bE
	dC = bE
	dD = bE
	dE = bE
	dF = bE
	dG = eP
	goto i
hA:
	ai0 = m.Env.PyObject_SetItem(m, bT, Do, eQ)
	a = m.M
	Dp = ai0
	goto hB
hC:
	Dq = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < Dq {
		goto fm
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = Dr
	if Dr != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
fm:
	ai1 = m.G1
	ai2 = *(*int32)(unsafe.Add(a, uint32(ai1)+uint32(_consts[248])))
	f7 = Fn955(m, cr, ai2, bD, bT)
	a = m.M
	if f7 != 0 {
		goto hD
	}
	DL = 1
	DM = bD
	DN = kM
	DO = bT
	DP = cr
	DQ = 0
hE:
	i5 = 0
	OD = DL
	OE = b
	OF = DM
	OG = DN
	OH = i5
	OI = DO
	OJ = DP
	OK = i5
	OL = i5
	OM = i5
	ON = i5
	OO = DQ
	goto fz
hF:
	DR = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < DR {
		eX = b
		goto p
	}
	DS = DR + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = DS
	if DS != 0 {
		eX = b
		goto p
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
	eX = b
	goto p
hD:
	ai3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f7)
	a = m.M
	Ds = m.G1
	ai4 = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[1])))
	ai5 = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[248])))
	ai6 = m.Env.PyDict_SetItem(m, ai4, ai5, f7)
	a = m.M
	if !(0 <= ai6) {
		lo = 1
		lp = bD
		lq = kM
		lr = bT
		ls = cr
		lt = f7
		goto ad
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < Dt {
		goto fn
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = Du
	if Du != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
fn:
	Dv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Dv {
		goto fo
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Dw
	if Dw != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
fo:
	Dx = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < Dx {
		goto fp
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = Dy
	if Dy != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
fp:
	Dz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Dz {
		goto fq
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = DA
	if DA != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
fq:
	hP = m.Env.PyDict_New(m)
	a = m.M
	if hP != 0 {
		goto hG
	}
	DB = 0
	DC = 1
	DG = DC
	DH = DB
	DI = DC
	DJ = DB
hH:
	DK = 0
	DL = DG
	DM = DH
	DN = DI
	DO = DK
	DP = DK
	DQ = DJ
	goto hE
hG:
	DD = 0
	DE = m.G1
	ai7 = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[1])))
	ai8 = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[254])))
	ai9 = m.Env.PyDict_SetItem(m, ai7, ai8, hP)
	a = m.M
	if DD <= ai9 {
		goto hF
	}
	DF = 1
	DG = DF
	DH = hP
	DI = DF
	DJ = DD
	goto hH
bt:
	a9 = 1
	W = i
	aa = j
	ba = k
	ab = l
	ac = n
	ad = o
	ae = p
	af = q
	ag = r
	ah = s
	ai = t
	aj = u
	ak = v
	al = w
	am = x
	an = y
	ao = z
	ap = A
	aq = B
	ar = C
	as = D
	at = E
	au = F
	av = G
	aw = H
	ax = I
	goto b
fT:
	N0 = NY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = N0
	if N0 == 0 {
		goto fS
	}
	ok = oj
	goto aC
fE:
	ajh = m.Env.PyErr_Occurred(m)
	a = m.M
	if ajh != 0 {
		eX = W
		goto p
	}
	aji = m.G1
	ajj = m.G3
	ajk = *(*int32)(unsafe.Add(a, uint32(ajj)))
	m.Env.PyErr_SetString(m, ajk, aji+71596)
	a = m.M
	eX = W
	goto p
fG:
	QW = 0
	goto fH
}
func Fn4624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var P, sO, b, sP, hr, hs, sQ, ew, sR, b1, ht, hu, sS, sT, sU, hv int32
	var ab, sV, hw, sW, hx, sX, sY, ex, b2, hy, hz, ey, sZ, s0, ez, b3 int32
	var hA, hB, eA, eB, hC, hD, av, cM, cN, s1, hE, s2, hF, hG, eC, hH int32
	var hI, eD, s3, aW, hJ, hK, s4, s5, hL, hM, hN, cO, cP, eE, s6, hO int32
	var eF, A, cQ, Q, aX, s7, s8, hP, s9, eG, hQ, eH, hR, hS, eI, eJ int32
	var hT, hU, ta, tb, tc, hV, hW, hX, hY, td, te, tf, bk, b4, hZ, h0 int32
	var eK, h1, h2, aw, aY, cR, cS, tg, th, h3, eL, h4, h5, eM, h6, h7 int32
	var eN, h8, h9, ia, ib, eO, bl, ic, id, ie, ti, ig, tj, ih, tk, tl int32
	var ax, b5, tm, eP, tn, eQ, ii, ij, cT, ik, to, eR, il, tp, tq, B int32
	var im, tr, eS, ts, b6, in, io, tt, tu, tv, ip, eT, iq, cU, tw, ir int32
	var tx, is, ty, tz, eU, it, eV, iu, iv, iw, eW, tA, tB, eX, b7, ix int32
	var iy, eY, eZ, iz, iA, ac, cV, cW, tC, b8, iB, tD, iC, tE, b9, iD int32
	var iE, e0, iF, iG, iH, e1, iI, iJ, iK, iL, iM, iN, iO, g, iP, iQ int32
	var tF, e2, tG, ca, iR, iS, tH, tI, tJ, e3, cb, iT, iU, e4, iV, iW int32
	var tK, e5, tL, cc, iX, iY, tM, tN, tO, e6, cd, iZ, i0, tP, tQ, cX int32
	var i1, i2, e7, C, i3, i4, tR, tS, i5, i6, e8, i7, tT, i8, e9, cY int32
	var i9, bm, fa, fb, fc, ja, jb, jc, fd, jd, aZ, h, q, s, d, i int32
	var n, e, f, ay, tU, tV, je, tW, fe, jf, ff, jg, jh, fg, cZ, fh int32
	var ji, tX, tY, tZ, jj, jk, ce, t0, fi, a0, t1, jl, fj, jm, fk, jn int32
	var t2, a1, R, ad, jo, t3, fl, t4, cf, jp, jq, t5, t6, t7, fm, c0 int32
	var t8, t9, bn, fn, jr, js, fo, fp, jt, ju, az, c1, c2, ua, jv, cg int32
	var jw, jx, fq, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, fr int32
	var c3, jK, jL, jM, c4, jN, jO, fs, jP, ub, c5, a2, aA, uc, jQ, ud int32
	var ue, uf, ug, uh, ft, jR, fu, jS, ui, jT, fv, jU, uj, uk, fw, jV int32
	var fx, jW, ul, v, um, un, uo, up, fy, uq, jX, jY, jZ, c6, ur, fz int32
	var c7, j0, us, ut, uu, j1, j2, j3, ae, j4, j5, uv, uw, j6, j7, j8 int32
	var j9, c8, ka, kb, kc, c9, kd, ke, kf, da, kg, kh, ki, db, kj, kk int32
	var kl, km, kn, ko, kp, ux, fA, uy, uz, af, fB, uA, uB, fC, bo, kq int32
	var kr, fD, ks, kt, a3, dc, dd, uC, fE, bp, uD, ku, kv, kw, de, kx int32
	var ky, kz, df, dg, dh, kA, uE, kB, kC, uF, uG, uH, uI, uJ, uK, bq int32
	var ch, ci, cj, kD, c, ag, kE, kF, kG, uL, kH, uM, kI, uN, uO, di int32
	var kJ, br, kK, fF, kL, kM, kN, uP, fG, uQ, ck, kO, kP, uR, uS, uT int32
	var kQ, ah, uU, kR, uV, kS, uW, uX, bs, fH, kT, kU, kV, uY, kW, uZ int32
	var kX, u0, u1, bt, u2, u3, u4, kY, u5, dj, kZ, k0, k1, k2, fI, k3 int32
	var k4, bu, o, k5, k6, k7, k8, u6, fJ, u7, cl, k9, la, u8, u9, va int32
	var lb, ai, vb, lc, vc, ld, vd, ve, fK, fL, le, lf, fM, lg, vf, lh int32
	var vg, li, vh, vi, bv, cm, vj, vk, lj, vl, lk, ll, lm, ln, fN, lo int32
	var lp, fO, j, lq, lr, ls, lt, lu, lv, lw, lx, ly, fP, p, lz, lA int32
	var F, vm, fQ, a4, vn, lB, fR, lC, fS, lD, vo, t, aB, w, lE, vp int32
	var lF, fT, vq, vr, lG, dk, lH, lI, vs, r, aj, lJ, lK, vt, vu, vv int32
	var lL, lM, vw, lN, lO, lP, lQ, vx, fU, vy, cn, lR, lS, vz, vA, vB int32
	var lT, fV, dl, vC, lU, vD, lV, vE, vF, fW, fX, fY, lW, lX, vG, co int32
	var vH, bw, vI, fZ, vJ, vK, vL, ak, vM, vN, vO, vP, vQ, f0, lY, lZ int32
	var l8, vR, cp, f1, l9, ma, mb, mc, vS, md, vT, vU, a5, me, vV, vW int32
	var vX, dm, mf, mg, mh, mi, a6, mj, mk, ml, vY, mm, vZ, mn, v0, v1 int32
	var f2, mo, v2, f3, v3, cq, mp, mq, v4, v5, v6, mr, al, v7, ms, v8 int32
	var mt, v9, wa, f4, mu, mv, mw, wb, wc, mx, f5, my, mz, f6, mA, mB int32
	var dn, mC, mD, mE, wd, mF, we, mG, wf, mH, wg, wh, f7, x, y, mI int32
	var mJ, mK, wi, f8, wj, cr, mL, mM, wk, wl, wm, mN, am, wn, mO, wo int32
	var mP, wp, wq, S, mQ, mR, mS, wr, ws, f9, bx, mT, mU, ga, mV, mW int32
	var a7, do, dp, wt, mX, wu, dq, mY, mZ, m0, m1, k, m2, m3, m4, m5 int32
	var m6, m7, m8, wv, gb, ww, cs, m9, na, wx, wy, wz, gc, gd, nb, wA int32
	var ge, wB, ct, nc, nd, wC, wD, wE, ne, an, wF, nf, wG, ng, wH, wI int32
	var gf, dr, nh, ni, a8, nj, wJ, wK, wL, nk, nl, gg, nm, nn, gh, a9 int32
	var wM, wN, wO, wP, no, np, wQ, ds, nq, nr, ns, nt, nu, nv, nw, nx int32
	var wR, ny, gi, wS, wT, nz, dt, nA, nB, wU, aC, gj, nC, wV, wW, wX int32
	var wY, nD, nE, wZ, du, nF, nG, nH, nI, w0, w1, aD, w2, w3, gk, by int32
	var nJ, nK, gl, nL, nM, dv, ba, dw, w4, nN, w5, w6, nO, nP, dx, nQ int32
	var nR, nS, w7, w8, bz, gm, nT, nU, gn, gp, nV, nW, dy, dz, cu, w9 int32
	var nX, xa, gq, nY, nZ, n0, dA, n1, n2, n3, xb, n4, gr, xc, xd, n5 int32
	var dB, n6, n7, xe, aE, n8, n9, xf, xg, xh, xi, oa, ob, xj, dC, oc int32
	var od, oe, of, og, xk, gs, xl, cv, oh, oi, xm, xn, xo, gt, oj, xp int32
	var xq, bA, gu, ok, ol, gv, gw, om, on, aF, dD, dE, xr, oo, xs, op int32
	var oq, gx, or, os, ot, dF, ou, ov, aG, xt, xu, gy, bB, ow, ox, gz int32
	var oy, oz, dG, dH, dI, xv, oA, xw, dJ, oB, oC, gA, oD, oE, dK, oF int32
	var oG, cw, cx, dL, xx, oH, xy, oI, xz, xA, ao, oJ, gB, oK, oL, oM int32
	var xB, xC, bC, cy, oN, oO, gC, oP, oQ, dM, bb, dN, dO, oR, xD, dP int32
	var oS, oT, oU, oV, dQ, oW, oX, oY, oZ, o0, xE, gD, xF, cz, o1, o2 int32
	var xG, xH, xI, gE, aH, o3, o4, o5, xJ, xK, dR, o6, xL, xM, dS, gF int32
	var o7, o8, o9, pa, cA, pb, bc, pc, xN, xO, bd, pd, xP, pe, pf, gG int32
	var pg, ph, pi, pj, pk, pl, pm, dT, pn, G, H, I, po, pp, cB, cC int32
	var u, pq, pr, ps, pt, pu, pv, pw, be, bf, px, gH, gI, dU, dV, dW int32
	var dX, T, U, V, W, X, Y, dY, py, pz, pA, dZ, d0, d1, d2, d3 int32
	var d4, pB, pC, Z, ap, aI, aq, ar, d5, pD, pE, pF, pG, pH, d6, pI int32
	var pJ, d7, bD, gJ, pK, cD, pL, aJ, pM, xQ, gK, xR, cE, pN, pO, xS int32
	var xT, xU, pP, l, J, xV, xW, xX, xY, pQ, xZ, pR, gL, pS, gM, gN int32
	var pT, pU, gO, pV, x0, cF, pW, gP, gQ, pX, x1, pY, gR, bE, x2, x3 int32
	var x4, d8, gS, pZ, gT, p0, x5, p1, gU, p2, x6, p3, cG, gV, x7, d9 int32
	var p4, p5, ea, eb, x8, x9, ec, p6, p7, p8, p9, qa, qb, ed, qc, gW int32
	var qd, ya, K, bF, yb, yc, yd, ye, yf, ee, qe, yg, qf, qg, yh, yi int32
	var gX, qh, qi, yj, bg, aK, yk, qj, yl, ym, yn, yo, yp, gY, qk, gZ int32
	var ql, yq, qm, g0, qn, yr, ys, g1, qo, g2, qp, yt, z, yu, yv, qq int32
	var qr, ef, D, qs, qt, qu, eg, qv, yw, yx, qw, qx, qy, cH, bG, qz int32
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, eh, qM, qN, qO int32
	var ei, qP, qQ, qR, qS, ej, qT, qU, qV, bh, qW, bH, qX, qY, yy, g3 int32
	var g4, cI, bI, qZ, q0, q1, q2, q3, ek, q4, q5, q6, el, q7, q8, q9 int32
	var ra, em, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, bi int32
	var ro, rp, en, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC int32
	var rD, rE, bJ, bK, cJ, bL, bM, bN, bO, bP, yz, yA, yB, yC, yD, yE int32
	var bQ, bj, rF, eo, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int32
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, g5, g6, r2, g7, g8, g9 int32
	var ha, hb, hc, hd, he, hf, cK, cL, r3, as, r4, r5, aa, hg, hh, r6 int32
	var r7, r8, r9, sa, at, ep, eq, er, hi, hj, sb, sc, sd, se, hk, hl int32
	var hm, hn, ho, au, aL, L, E, N, aM, aN, aO, O, aP, aQ, aR, aS int32
	var aT, aU, aV, es, sf, sg, et, sh, si, sj, sk, eu, sl, sm, sn, so int32
	var sp, sq, ev, sr, ss, st, bR, hp, hq, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH int32
	var sI, sJ, sK, sL, sM, sN int32
	_ = x9
	P = 0
	sO = m.G0
	b = sO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	sP = m.G5
	if l4 == sP {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < hr {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = hr + 1
dk:
	hs = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[255])))
	ew = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[256])))
	sR = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, sQ, ew, sR)
	a = m.M
	if b1 == 0 {
		goto dl
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ht {
		ab = b1
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ht + 1
	ab = b1
bg:
	sV = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[257])))
	sW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(sW)+72))
	if hx == 0 {
		goto dm
	}
	sX = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, ab, hw)
	a = m.M
	ex = sX
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	b2 = 548
	if ex == 0 {
		hi = ab
		hj = b2
		goto E
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hy {
		goto bh
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hz
	if hz != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bh:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+64))
	sZ = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	s0 = m.G28
	if sZ == s0 {
		goto do
	}
	av = 0
	cM = b + 4
	cN = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hE = 0
	s2 = Fn4448(m, s1, cM, cN, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s2
	if av == hE {
		goto G
	}
	hF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hF {
		goto G
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hG
	if hG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
G:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hH = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < hH {
		goto bi
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = hI
	if hI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bi:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eD
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s3 == eD {
		hi = eD
		hj = b2
		goto E
	}
	aW = 0
	hJ = m.Env.PyList_New(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hJ
	if hJ == aW {
		ep = aW
		eq = aW
		er = aW
		goto r
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s4 = m.G12
	if hK == s4 {
		goto dp
	}
	s5 = m.G29
	if hK != s5 {
		goto dq
	}
dp:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hM {
		eF = hL
		A = l0
		cQ = hL
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hM + 1
	hN = 0
	eF = hN
	A = l0
	cQ = hN
bj:
	Q = 0
	aX = eF
dr:
	if cQ != 0 {
		goto ds
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	s8 = m.G12
	hP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if s7 != s8 {
		goto dt
	}
	if hP <= aX {
		goto s
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(s9+aX<<2)))
	hQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if hQ < 1073741824 {
		hS = hQ
		eI = eG
		goto bk
	}
	eJ = eG
bl:
	bl = eJ
	ic = aX + 1
du:
	if Q == 0 {
		goto H
	}
	id = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < id {
		goto H
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ie
	if ie != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	ti = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[258])))
	tj = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(tj)+72))
	if ih == 0 {
		goto dv
	}
	tk = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, bl, ig)
	a = m.M
	ax = tk
dw:
	if ax != 0 {
		goto dx
	}
	ik = 0
dy:
	Fn4405(m, bl)
	a = m.M
	hk = l4
	hl = ik
	hm = b2
	hn = aW
	ho = A
bm:
	au = 0
	aL = au
	L = hk
	E = b
	N = hl
	aM = au
	aN = hm
	aO = hn
	O = ho
	aP = au
	aQ = au
	aR = au
	aS = au
	aT = au
	aU = au
	aV = au
e:
	es = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if es == 0 {
		goto I
	}
	sf = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < sf {
		goto I
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = sg
	if sg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
I:
	et = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if et == 0 {
		goto J
	}
	sh = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < sh {
		goto J
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = si
	if si != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
J:
	if L == 0 {
		goto K
	}
	sj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < sj {
		goto K
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = sk
	if sk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	eu = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if eu == 0 {
		goto L
	}
	sl = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < sl {
		goto L
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sm
	if sm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
L:
	if O == 0 {
		goto M
	}
	sn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sn {
		goto M
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = so
	if so != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if N == 0 {
		goto N
	}
	sp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < sp {
		goto N
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = sq
	if sq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ev = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if ev == 0 {
		goto O
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < sr {
		goto O
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ss
	if ss != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
O:
	st = m.G1
	Fn4423(m, st+60834, aN, st+2220)
	a = m.M
	bR = aL
	hp = 0
	hq = E
	bS = aM
	bT = aO
	bU = aP
	bV = aQ
	bW = aR
	bX = aS
	bY = aT
	bZ = aU
	b0 = aV
bn:
	if bW == 0 {
		goto P
	}
	su = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < su {
		goto P
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = sv
	if sv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
P:
	if bX == 0 {
		goto Q
	}
	sw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < sw {
		goto Q
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = sx
	if sx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Q:
	if bY == 0 {
		goto R
	}
	sy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < sy {
		goto R
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = sz
	if sz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
R:
	if bS == 0 {
		goto S
	}
	sA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < sA {
		goto S
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = sB
	if sB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
S:
	if bV == 0 {
		goto T
	}
	sC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sC {
		goto T
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = sD
	if sD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
T:
	if bU == 0 {
		goto U
	}
	sE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < sE {
		goto U
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sF
	if sF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
U:
	if bR == 0 {
		goto V
	}
	sG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sG {
		goto V
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = sH
	if sH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
V:
	if b0 == 0 {
		goto W
	}
	sI = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sI {
		goto W
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = sJ
	if sJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	if bZ == 0 {
		goto X
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sK {
		goto X
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sL
	if sL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
X:
	if bT == 0 {
		goto Y
	}
	sM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < sM {
		goto Y
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = sN
	if sN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
Y:
	m.G0 = hq + 80
	return hp
bo:
	hk = sb
	hl = sc
	hm = sd
	hn = 0
	ho = se
	goto bm
E:
	sb = l4
	sc = hi
	sd = hj
	se = 0
	goto bo
bp:
	hi = 0
	hj = 548
	goto E
r:
	Fn4405(m, eq)
	a = m.M
	hk = l4
	hl = ep
	hm = b2
	hn = aW
	ho = er
	goto bm
Z:
	im = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[255])))
	eS = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[256])))
	ts = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, tr, eS, ts)
	a = m.M
	if b6 == 0 {
		goto dz
	}
	in = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < in {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = in + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	cU = b6
dB:
	tw = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[259])))
	tx = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	is = *(*int32)(unsafe.Add(a, uint32(tx)+72))
	if is == 0 {
		goto dC
	}
	ty = m.T0[is].(func(*base.Module, int32, int32) int32)(m, cU, ir)
	a = m.M
	eU = ty
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	it = 552
	if eU != 0 {
		goto dE
	}
	hg = 0
	hh = it
bq:
	r6 = 0
	r7 = r6
	r8 = hg
	r9 = hh
	sa = r6
dF:
	at = 0
	aL = at
	L = r7
	E = b
	N = r8
	aM = at
	aN = r9
	aO = at
	O = sa
	aP = at
	aQ = at
	aR = B
	aS = at
	aT = at
	aU = at
	aV = at
	goto e
dj:
	to = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[260])))
	il = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < il {
		B = eR
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = il + 1
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[260])))
	B = tq
	goto Z
dl:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto dG
	}
	sS = m.G17
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.Env.PyErr_GivenExceptionMatches(m, hu, sT)
	a = m.M
	if sU == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	hv = Fn4447(m, ew)
	a = m.M
	if hv == 0 {
		goto bp
	}
	ab = hv
	goto bg
dm:
	sY = m.Env.PyObject_GetAttr(m, ab, hw)
	a = m.M
	ex = sY
	goto dn
do:
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hA {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hA + 1
dH:
	hB = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hB {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = hB + 1
dI:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ez
	eB = 2
	hC = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < hC {
		av = b3
		cM = b
		cN = eB
		goto F
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = hD
	if hD != 0 {
		av = b3
		cM = b
		cN = eB
		goto F
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	av = b3
	cM = b
	cN = eB
	goto F
dq:
	cO = 0
	cP = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if cP == cO {
		ep = cO
		eq = cO
		er = cO
		goto r
	}
	eE = 0
	s6 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(s6)+112))
	if hO == eE {
		ep = eE
		eq = eE
		er = cP
		goto r
	}
	eF = -1
	A = cP
	cQ = hO
	goto bj
s:
	hV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hV {
		goto br
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hW
	if hW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
br:
	if Q == 0 {
		goto aa
	}
	hX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hX {
		goto aa
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hY
	if hY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	td = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	te = m.G28
	if td == te {
		goto dJ
	}
	tf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = tf
	aY = l4
	cR = -2147483646
	cS = b + 4
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	tg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tg
	th = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = th
	h3 = 0
	eL = Fn4448(m, aY, cS, cR, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eL
	if aw == h3 {
		goto ac
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < h4 {
		goto ac
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = h5
	if h5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h6 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < h6 {
		goto bs
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = h7
	if h7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h8 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h8 {
		goto bt
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = h9
	if h9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ia {
		goto bu
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ib
	if ib != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bu:
	if eL != 0 {
		goto dK
	}
	eO = 0
	sb = eO
	sc = eO
	sd = b2
	se = eO
	goto bo
ds:
	hT = m.T0[cQ].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if hT != 0 {
		bl = hT
		ic = aX
		goto du
	}
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto s
	}
	ta = m.G30
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = Fn4467(m, hU, tb)
	a = m.M
	if tc != 0 {
		goto dL
	}
	ep = 0
	eq = Q
	er = A
	goto r
bk:
	*(*int32)(unsafe.Add(a, uint32(eI))) = hS + 1
	eJ = eI
	goto bl
dt:
	if hP <= aX {
		goto s
	}
	eH = *(*int32)(unsafe.Add(a, uint32(A+16+aX<<2)))
	hR = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hR {
		eJ = eH
		goto bl
	}
	hS = hR
	eI = eH
	goto bk
dL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
dJ:
	bk = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hZ {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = hZ + 1
dM:
	h0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < h0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = h0 + 1
dN:
	eK = 3
	h1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < h1 {
		aw = bk
		aY = b4
		cR = eK
		cS = b
		goto ab
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = h2
	if h2 != 0 {
		aw = bk
		aY = b4
		cR = eK
		cS = b
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	aw = bk
	aY = b4
	cR = eK
	cS = b
	goto ab
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = eL
	goto Z
dv:
	tl = m.Env.PyObject_GetAttr(m, bl, ig)
	a = m.M
	ax = tl
	goto dw
dx:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	tm = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if tm <= eP {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = eP + 1
	tn = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	*(*int32)(unsafe.Add(a, uint32(tn+eP<<2))) = ax
	cT = 0
ad:
	if cT == 0 {
		Q = bl
		aX = ic
		goto dr
	}
	ik = ax
	goto dy
dO:
	eQ = m.Env.PyList_Append(m, b5, ax)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ii {
		cT = eQ
		goto ad
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ij
	if ij != 0 {
		cT = eQ
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	cT = eQ
	goto ad
dz:
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto bv
	}
	tt = m.G17
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	tv = m.Env.PyErr_GivenExceptionMatches(m, io, tu)
	a = m.M
	if tv != 0 {
		goto dP
	}
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ip
	iq = ip
dQ:
	hg = iq
	hh = 552
	goto bq
bv:
	eT = Fn4447(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eT
	if eT != 0 {
		cU = eT
		goto dB
	}
	iq = 0
	goto dQ
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
dC:
	tz = m.Env.PyObject_GetAttr(m, cU, ir)
	a = m.M
	eU = tz
	goto dD
dE:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iu = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < iu {
		goto bw
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = iv
	if iv != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bw:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iw
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tA = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	tB = m.G28
	if tA == tB {
		goto dR
	}
	ac = iw
	cV = b + 4
	cW = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	tC = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	if b8 == 0 {
		iK = ac
		goto dS
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iB {
		iC = b8
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = iB + 1
	tD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iC = tD
dT:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b9 = m.Env.PyObject_Vectorcall(m, tE, cV, cW, iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b9
	if ac == 0 {
		goto af
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iD {
		goto af
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iE
	if iE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iF = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < iF {
		goto bx
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = iG
	if iG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
bx:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iH
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iI = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < iI {
		goto by
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = iJ
	if iJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if b9 != 0 {
		goto dU
	}
	iK = iH
dS:
	iL = 0
	r7 = iK
	r8 = iL
	r9 = it
	sa = iL
	goto dF
dR:
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ix {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ix + 1
dV:
	iy = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < iy {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = iy + 1
dW:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eX
	eZ = 2
	iz = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iz {
		ac = b7
		cV = b
		cW = eZ
		goto ae
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = iA
	if iA != 0 {
		ac = b7
		cV = b
		cW = eZ
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	ac = b7
	cV = b
	cW = eZ
	goto ae
dU:
	iM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iM {
		goto bz
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iN
	if iN != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bz:
	iO = 0
	g = m.Env.PyList_New(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		hg = iO
		hh = 553
		goto bq
	}
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iP
	iQ = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[255])))
	e2 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[262])))
	tG = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, tF, e2, tG)
	a = m.M
	if ca == iP {
		goto dX
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iR {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iR + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	cb = ca
dZ:
	iT = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iT {
		goto bA
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iU
	if iU != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if l5 != cb {
		goto d0
	}
	e4 = m.G23
	iV = *(*int32)(unsafe.Add(a, uint32(e4)))
	if iV < 1073741824 {
		i2 = iV
		e7 = e4
		goto bB
	}
	C = e4
bC:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tR = m.G12
	if i4 == tR {
		goto d1
	}
	tS = m.G29
	if i4 != tS {
		goto d2
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i5 {
		e9 = 0
		cY = i3
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i5 + 1
	i6 = 0
	e9 = i6
	cY = i6
bD:
	i9 = 4
	bm = b + i9
	fa = b | i9
	fb = m.G24
	fc = m.G23
	ja = base.B2i32(C == fc)
	jb = base.B2i32(l6 == fc)
	jc = m.G5
	fd = base.B2i32(l3 == fc)
	jd = fd | (base.B2i32(l3 == fb) | base.B2i32(l3 == jc))
	aZ = 0
	h = aZ
	q = aZ
	s = e9
	d = aZ
	i = aZ
	n = aZ
	e = aZ
	f = aZ
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cY != 0 {
		goto d3
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	tV = m.G12
	je = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if tU != tV {
		goto d4
	}
	if je <= s {
		goto t
	}
	tW = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(tW+s<<2)))
	jf = *(*int32)(unsafe.Add(a, uint32(fe)))
	if jf < 1073741824 {
		jh = jf
		fg = fe
		goto bE
	}
	cZ = fe
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c = cZ
	ag = s + 1
d5:
	if q == 0 {
		goto ag
	}
	kE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kE {
		goto ag
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kF
	if kF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kG
	uL = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[258])))
	uM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(uM)+72))
	if kI == kG {
		goto d6
	}
	uN = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, c, kH)
	a = m.M
	di = uN
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	kJ = 557
	br = 0
	if di == br {
		cK = br
		cL = kJ
		goto j
	}
	kK = m.Env.PySequence_Contains(m, B, di)
	a = m.M
	if kK < 0 {
		cK = br
		cL = kJ
		goto j
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kL = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < kL {
		goto bG
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = kM
	if kM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if kK == 1 {
		q = c
		s = ag
		goto c
	}
	kN = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[255])))
	fG = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[256])))
	uQ = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, uP, fG, uQ)
	a = m.M
	if ck == 0 {
		goto d8
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kO {
		ah = ck
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kO + 1
	ah = ck
bH:
	uU = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[263])))
	uV = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(uV)+72))
	if kS == 0 {
		goto d9
	}
	uW = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, ah, kR)
	a = m.M
	bs = uW
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	fH = 559
	if bs != 0 {
		goto eb
	}
	aL = h
	L = ah
	E = b
	N = br
	aM = c
	aN = fH
	aO = d
	O = 0
	aP = i
	aQ = n
	aR = B
	aS = g
	aT = C
	aU = e
	aV = f
	goto e
bI:
	aa = 0
	aL = aa
	L = aa
	E = b
	N = r5
	aM = aa
	aN = 554
	aO = aa
	O = aa
	aP = aa
	aQ = aa
	aR = B
	aS = g
	aT = aa
	aU = aa
	aV = aa
	goto e
bJ:
	r4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r4
	r5 = r4
	goto bI
bK:
	r5 = 0
	goto bI
dX:
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto ec
	}
	tH = m.G17
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = m.Env.PyErr_GivenExceptionMatches(m, iS, tI)
	a = m.M
	if tJ == 0 {
		goto bJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	e3 = Fn4447(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e3
	if e3 == 0 {
		goto bK
	}
	cb = e3
	goto dZ
bB:
	*(*int32)(unsafe.Add(a, uint32(e7))) = i2 + 1
	C = e7
	goto bC
d0:
	iW = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[255])))
	e5 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[264])))
	tL = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, tK, e5, tL)
	a = m.M
	if cc == 0 {
		goto ed
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iX {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = iX + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	cd = cc
ef:
	iZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iZ {
		goto bL
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i0
	if i0 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bL:
	tP = m.G24
	tQ = m.G23
	if l5 == cd {
		goto eg
	}
	cX = tP
eh:
	i1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < i1 {
		C = cX
		goto bC
	}
	i2 = i1
	e7 = cX
	goto bB
ed:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto ei
	}
	tM = m.G17
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = m.Env.PyErr_GivenExceptionMatches(m, iY, tN)
	a = m.M
	if tO == 0 {
		goto bJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	e6 = Fn4447(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	if e6 == 0 {
		goto bK
	}
	cd = e6
	goto ef
eg:
	cX = tQ
	goto eh
bM:
	as = 0
	aL = as
	L = as
	E = b
	N = i7
	aM = as
	aN = 556
	aO = as
	O = as
	aP = as
	aQ = as
	aR = B
	aS = g
	aT = C
	aU = as
	aV = as
	goto e
d2:
	e8 = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e8
	i7 = 0
	if e8 == i7 {
		goto bM
	}
	tT = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(tT)+112))
	if i8 == 0 {
		goto bM
	}
	e9 = -1
	cY = i8
	goto bD
j:
	r3 = 0
	aL = h
	L = r3
	E = b
	N = cK
	aM = c
	aN = cL
	aO = d
	O = r3
	aP = i
	aQ = n
	aR = B
	aS = g
	aT = C
	aU = e
	aV = f
	goto e
bN:
	cK = br
	cL = 559
	goto j
ah:
	aL = g7
	L = g8
	E = b
	N = g9
	aM = c
	aN = ha
	aO = hb
	O = hc
	aP = hd
	aQ = o
	aR = B
	aS = g
	aT = C
	aU = he
	aV = hf
	goto e
ai:
	r2 = 0
	g7 = h
	g8 = r2
	g9 = g5
	ha = g6
	hb = d
	hc = r2
	hd = i
	he = e
	hf = f
	goto ah
bO:
	g5 = bu
	g6 = 560
	goto ai
ej:
	g7 = rU
	g8 = rV
	g9 = rW
	ha = rX
	hb = rY
	hc = rZ
	hd = j
	he = r0
	hf = r1
	goto ah
k:
	kD = 0
	aL = h
	L = kD
	E = b
	N = ci
	aM = q
	aN = cj
	aO = d
	O = kD
	aP = i
	aQ = n
	aR = B
	aS = g
	aT = C
	aU = e
	aV = f
	goto e
t:
	jj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jj {
		goto bP
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jk
	if jk != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	fi = t0
ek:
	a0 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if a0 == 0 {
		goto el
	}
	t1 = m.G5
	if a0 != t1 {
		goto em
	}
el:
	jl = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if jl != 0 {
		fi = jl
		goto ek
	}
	fj = 0
	a1 = fj
	R = fj
	ad = fj
en:
	jo = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[255])))
	fl = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[265])))
	t4 = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, t3, fl, t4)
	a = m.M
	if cf == 0 {
		goto eo
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jp {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = jp + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	c0 = cf
eq:
	t8 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	t9 = m.G28
	if t8 != t9 {
		az = 0
		c1 = -2147483646
		c2 = bm
		goto aj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	fn = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jr {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = jr + 1
er:
	js = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < js {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = js + 1
es:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fn
	fp = 3
	jt = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < jt {
		az = bn
		c1 = fp
		c2 = b
		goto aj
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = ju
	if ju != 0 {
		az = bn
		c1 = fp
		c2 = b
		goto aj
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	az = bn
	c1 = fp
	c2 = b
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	ua = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jv = 0
	cg = Fn4448(m, ua, c2, c1, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	if az == jv {
		goto ak
	}
	jw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jw {
		goto ak
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jx
	if jx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jy = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < jy {
		goto bQ
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = jz
	if jz != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bQ:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jA
	if cg == jA {
		goto al
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jB {
		goto bR
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jC
	if jC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bR:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jD
	if R == jD {
		goto am
	}
	jE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jE {
		goto am
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jF
	if jF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	if a1 == 0 {
		goto an
	}
	jG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jG {
		goto an
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jH
	if jH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if ad == 0 {
		goto h
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jI {
		goto h
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jJ
	if jJ == 0 {
		goto bS
	}
h:
	ux = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ux == 0 {
		goto et
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[266])))
	af = Fn4427(m, uz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	fB = 608
	if af == fA {
		ci = fA
		cj = fB
		goto k
	}
	uA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	uB = m.G28
	if uA == uB {
		goto eu
	}
	a3 = af
	dc = -2147483647
	dd = bm
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	uC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = uC
	fE = 0
	bp = Fn4448(m, a3, dd, dc, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	uD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4405(m, uD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fE
	ku = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ku {
		goto bT
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kv
	if kv != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bT:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kw
	if bp == kw {
		ci = fE
		cj = fB
		goto k
	}
	de = 0
	Fn4477(m, bp, de, de, de)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kx {
		goto bU
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ky
	if ky != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ci = de
	cj = fB
	goto k
d3:
	fh = m.T0[cY].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	if fh != 0 {
		c = fh
		ag = s
		goto d5
	}
	ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if ji == 0 {
		goto t
	}
	tX = m.G30
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = Fn4467(m, ji, tY)
	a = m.M
	if tZ != 0 {
		goto ev
	}
	ci = 0
	cj = 556
	goto k
bE:
	*(*int32)(unsafe.Add(a, uint32(fg))) = jh + 1
	cZ = fg
	goto bF
d4:
	if je <= s {
		goto t
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay+s<<2+16)))
	jg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < jg {
		cZ = ff
		goto bF
	}
	jh = jg
	fg = ff
	goto bE
ev:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
em:
	jm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jm {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jm + 1
ew:
	fk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jn {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jn + 1
ex:
	t2 = m.Env.PyException_GetTraceback(m, a0)
	a = m.M
	a1 = a0
	R = fk
	ad = t2
	goto en
l:
	Fn4425(m, ce, R, a1, ad)
	a = m.M
	ci = fs
	cj = ch
	goto k
u:
	dh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kA
	uE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4405(m, uE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kA
	Fn4405(m, dg)
	a = m.M
	Fn4572(m, dh, b+48, b+44, b+40)
	a = m.M
	Fn4424(m, dh, b+60, b+56, b+52)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kB {
		goto bV
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kC
	if kC != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bV:
	uF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4425(m, dh, uF, uG, uH)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4468(m, dh, uI, uJ, uK)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	ch = df
	goto l
bS:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto h
al:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fr
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c3 == fr {
		goto ap
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jK {
		goto ap
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jL
	if jL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ap:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jM
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c4 == jM {
		goto aq
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jN {
		goto aq
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jO
	if jO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aq:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fs
	jP = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	ub = m.G55
	c5 = 602
	if jP == fs {
		ch = c5
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ub)))
	if a2 == aA {
		goto ar
	}
	uc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(uc)+84))
	if jQ&67108864 == 0 {
		goto ey
	}
	ud = Fn4445(m, a2, aA)
	a = m.M
	fw = ud
bW:
	if fw == 0 {
		ch = c5
		goto l
	}
ar:
	jV = m.G1
	Fn4423(m, jV+60834, 602, jV+2220)
	a = m.M
	Fn4424(m, ce, b+76, b+64, b+72)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jW = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < jW {
		v = fx
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = jW + 1
	ul = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = ul
ez:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[267])))
	uo = m.Env.PyObject_GetOptionalAttr(m, v, un, b)
	a = m.M
	if uo != 0 {
		goto eA
	}
	up = m.G5
	fy = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < fy {
		jY = fy
		goto eB
	}
	uq = m.G5
	jX = fy + 1
	*(*int32)(unsafe.Add(a, uint32(uq))) = jX
	jY = jX
eB:
	jZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jZ
	fz = jY
	c7 = jZ
eC:
	if 1073741823 < fz {
		goto bX
	}
	j0 = fz + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = j0
	if j0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	us = m.G5
	if c7 != us {
		goto v
	}
	ut = *(*int32)(unsafe.Add(a, uint32(v)+4))
	uu = m.G11
	if ut != uu {
		goto eD
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j1 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = j1 + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
eF:
	j3 = 606
	ae = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ae != 0 {
		goto eG
	}
	df = j3
	dg = 0
	goto u
eo:
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq == 0 {
		goto bY
	}
	t5 = m.G17
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_GivenExceptionMatches(m, jq, t6)
	a = m.M
	if t7 != 0 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto al
bY:
	fm = Fn4447(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fm
	if fm == 0 {
		goto al
	}
	c0 = fm
	goto eq
eH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bY
ey:
	ue = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+84))
	if -1 < uf {
		goto w
	}
	if -1 < jQ {
		goto w
	}
	ug = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	if ug&1073741824 == 0 {
		goto w
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if uh&64 == 0 {
		goto w
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a2)+172))
	if ft == 0 {
		goto eI
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if jR < 1 {
		ch = c5
		goto l
	}
	fu = ft + 16
	jS = jR
eJ:
	ui = *(*int32)(unsafe.Add(a, uint32(fu)))
	if ui == aA {
		goto ar
	}
	jT = jS + -1
	if jT == 0 {
		ch = c5
		goto l
	}
	fu = fu + 4
	jS = jT
	goto eJ
w:
	uk = m.Env.PyErr_GivenExceptionMatches(m, a2, aA)
	a = m.M
	fw = uk
	goto bW
eI:
	fv = a2
eK:
	if fv == 0 {
		goto eL
	}
	jU = *(*int32)(unsafe.Add(a, uint32(fv)+128))
	if jU != aA {
		fv = jU
		goto eK
	}
	goto ar
eL:
	uj = m.G20
	fw = base.B2i32(aA == uj)
	goto bW
eA:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	if c6 == 0 {
		df = 605
		dg = 0
		goto u
	}
	ur = *(*int32)(unsafe.Add(a, uint32(c6)))
	fz = ur
	c7 = c6
	goto eC
v:
	j8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j8 {
		goto bZ
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = j9
	if j9 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bZ:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c8 == 0 {
		goto as
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ka {
		goto as
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kb
	if kb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
as:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kc
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c9 == kc {
		goto at
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kd {
		goto at
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ke
	if ke != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
at:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kf
	da = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if da == kf {
		goto au
	}
	kg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kg {
		goto au
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kh
	if kh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
au:
	ki = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	db = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = a1
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kj
	if db == kj {
		goto av
	}
	kk = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kk {
		goto av
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kl
	if kl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
av:
	if R == 0 {
		goto aw
	}
	km = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < km {
		goto aw
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kn
	if kn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	if ad == 0 {
		goto h
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ko {
		goto h
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kp
	if kp != 0 {
		goto h
	}
	goto bS
eD:
	j2 = m.Env.PyObject_Str(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j2
	if j2 != 0 {
		goto eF
	}
	df = 606
	dg = 0
	goto u
eG:
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j4 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j4 + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = l1
	j5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < j5 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j5 + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = l2
	uv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = uv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	uw = Fn4625(m, g, ae)
	a = m.M
	if uw == -1 {
		df = j3
		dg = ae
		goto u
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j6 {
		goto v
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = j7
	if j7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto v
et:
	kz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kz {
		bR = h
		hp = l2
		hq = b
		bS = q
		bT = d
		bU = i
		bV = n
		bW = B
		bX = g
		bY = C
		bZ = e
		b0 = f
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kz + 1
	bR = h
	hp = l2
	hq = b
	bS = q
	bT = d
	bU = i
	bV = n
	bW = B
	bX = g
	bY = C
	bZ = e
	b0 = f
	goto bn
eu:
	fC = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fC
	bo = *(*int32)(unsafe.Add(a, uint32(af)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < kq {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = kq + 1
eO:
	kr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kr {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = kr + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	fD = 2
	ks = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ks {
		a3 = bo
		dc = fD
		dd = b
		goto ao
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kt
	if kt != 0 {
		a3 = bo
		dc = fD
		dd = b
		goto ao
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	a3 = bo
	dc = fD
	dd = b
	goto ao
d6:
	uO = m.Env.PyObject_GetAttr(m, c, kH)
	a = m.M
	di = uO
	goto d7
d8:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP == 0 {
		goto eQ
	}
	uR = m.G17
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_GivenExceptionMatches(m, kP, uS)
	a = m.M
	if uT == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	kQ = Fn4447(m, fG)
	a = m.M
	if kQ == 0 {
		goto bN
	}
	ah = kQ
	goto bH
d9:
	uX = m.Env.PyObject_GetAttr(m, ah, kR)
	a = m.M
	bs = uX
	goto ea
eb:
	kT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kT {
		goto b0
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kU
	if kU != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	kV = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kV {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = kV + 1
eR:
	uY = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[258])))
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(uZ)+72))
	if kX == 0 {
		goto eS
	}
	u0 = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, c, kW)
	a = m.M
	bt = u0
eT:
	if bt == 0 {
		cK = br
		cL = fH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = u2
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[268])))
	kY = 0
	u5 = m.Env.PyObject_VectorcallMethod(m, u4, b, int32(-2147483645), kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u5
	dj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dj == kY {
		goto ax
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kZ {
		goto ax
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = k0
	if k0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < k1 {
		goto b1
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = k2
	if k2 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
b1:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k3 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < k3 {
		goto b2
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = k4
	if k4 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
b2:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == bu {
		cK = bu
		cL = fH
		goto j
	}
	if n == 0 {
		goto ay
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < k5 {
		goto ay
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = k6
	if k6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k7
	k8 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[255])))
	fJ = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[256])))
	u7 = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, u6, fJ, u7)
	a = m.M
	if cl == k7 {
		goto eU
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k9 {
		ai = cl
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = k9 + 1
	ai = cl
b3:
	vb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[263])))
	vc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(vc)+72))
	if ld == 0 {
		goto eV
	}
	vd = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, ai, lc)
	a = m.M
	fK = vd
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fK
	fL = 560
	if fK != 0 {
		goto eX
	}
	g7 = h
	g8 = ai
	g9 = bu
	ha = fL
	hb = d
	hc = 0
	hd = i
	he = e
	hf = f
	goto ah
eS:
	u1 = m.Env.PyObject_GetAttr(m, c, kW)
	a = m.M
	bt = u1
	goto eT
eU:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la == 0 {
		goto eY
	}
	u8 = m.G17
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = m.Env.PyErr_GivenExceptionMatches(m, la, u9)
	a = m.M
	if va == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	lb = Fn4447(m, fJ)
	a = m.M
	if lb == 0 {
		goto bO
	}
	ai = lb
	goto b3
eV:
	ve = m.Env.PyObject_GetAttr(m, ai, lc)
	a = m.M
	fK = ve
	goto eW
eX:
	le = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < le {
		goto b4
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lf
	if lf != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b4:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	lg = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < lg {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = lg + 1
eZ:
	vf = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[258])))
	vg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	li = *(*int32)(unsafe.Add(a, uint32(vg)+72))
	if li == 0 {
		goto e0
	}
	vh = m.T0[li].(func(*base.Module, int32, int32) int32)(m, c, lh)
	a = m.M
	bv = vh
e1:
	if bv == 0 {
		g5 = bu
		g6 = fL
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	cm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[268])))
	lj = 0
	vl = m.Env.PyObject_VectorcallMethod(m, vk, b, int32(-2147483645), lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vl
	if cm == lj {
		goto az
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lk {
		goto az
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ll
	if ll != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lm {
		goto b5
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ln
	if ln != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
b5:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lo = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < lo {
		goto b6
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = lp
	if lp != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
b6:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fO
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j == fO {
		g5 = fO
		g6 = fL
		goto ai
	}
	if i == 0 {
		goto aA
	}
	lq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lq {
		goto aA
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lr
	if lr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if ja|base.B2i32(C == fb) != 0 {
		lv = ja
		goto b7
	}
	ls = 0
	lt = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if ls <= lt {
		lv = lt
		goto b7
	}
	lu = 0
	rU = h
	rV = lu
	rW = ls
	rX = 561
	rY = d
	rZ = lu
	r0 = e
	r1 = f
e2:
	goto ej
e0:
	vi = m.Env.PyObject_GetAttr(m, c, lh)
	a = m.M
	bv = vi
	goto e1
b7:
	if lv == 0 {
		goto e3
	}
	lw = *(*int32)(unsafe.Add(a, uint32(c)))
	if lw < 1073741824 {
		ly = lw
		fP = c
		goto b8
	}
	p = c
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	if h == 0 {
		goto aB
	}
	lz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lz {
		goto aB
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lA
	if lA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(F)+92))
	fQ = vm
e4:
	a4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if a4 == 0 {
		goto e5
	}
	vn = m.G5
	if a4 != vn {
		goto e6
	}
e5:
	lB = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if lB != 0 {
		fQ = lB
		goto e4
	}
	fR = 0
	t = fR
	aB = fR
	w = fR
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	lE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lE {
		lF = c
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lE + 1
	vp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lF = vp
e8:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(b))) = lF
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[269])))
	lG = m.Env.PyObject_VectorcallMethod(m, vr, b, int32(-2147483647), fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lG
	dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dk == fT {
		r = lG
		goto e9
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lH {
		goto ca
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lI
	if lI != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ca:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = vs
e9:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	if r != 0 {
		goto fa
	}
	T = 563
	U = d
	V = aj
	W = 0
	X = e
	Y = f
d:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dY == 0 {
		goto aC
	}
	py = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < py {
		goto aC
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pz
	if pz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aC:
	pA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pA
	if V == pA {
		Z = T
		ap = U
		aI = W
		aq = X
		ar = Y
		goto x
	}
	dZ = T
	d0 = U
	d1 = V
	d2 = W
	d3 = X
	d4 = Y
fb:
	pB = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pB {
		Z = dZ
		ap = d0
		aI = d2
		aq = d3
		ar = d4
		goto x
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pC
	if pC != 0 {
		Z = dZ
		ap = d0
		aI = d2
		aq = d3
		ar = d4
		goto x
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	Z = dZ
	ap = d0
	aI = d2
	aq = d3
	ar = d4
x:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d5 == 0 {
		goto aD
	}
	pD = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < pD {
		goto aD
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = pE
	if pE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aD:
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pF
	if aI == pF {
		goto aE
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pG {
		goto aE
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pH
	if pH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d6 == 0 {
		goto aF
	}
	pI = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pI {
		goto aF
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pJ
	if pJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
aF:
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+88))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	if d7 == bD {
		aJ = bD
		goto cb
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gJ
	pK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < pK {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = pK + 1
fc:
	cD = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	if cD == 0 {
		aJ = bD
		goto cb
	}
	pL = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < pL {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = pL + 1
fd:
	aJ = cD
cb:
	pM = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[255])))
	gK = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[266])))
	xR = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, xQ, gK, xR)
	a = m.M
	if cE == 0 {
		goto fe
	}
	pN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < pN {
		l = cE
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = pN + 1
	l = cE
cc:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == l {
		d9 = 1
		goto aG
	}
	xV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+84))
	if -1 < xW {
		goto aH
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if xX&64 == 0 {
		goto aH
	}
	xY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(xY)+84))
	if -1 < pQ {
		goto cd
	}
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if xZ&64 == 0 {
		goto cd
	}
	pR = 1
	if J == l {
		cF = pR
		goto m
	}
	gL = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if gL == 0 {
		goto ff
	}
	pS = *(*int32)(unsafe.Add(a, uint32(gL)+8))
	if 1 <= pS {
		goto fg
	}
	pW = 0
fh:
	d9 = pW
aG:
	p4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p4 {
		goto ce
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = p5
	if p5 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ce:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eb == 0 {
		goto cf
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	if x8 == aJ {
		goto cf
	}
	x9 = m.Env.PyException_SetTraceback(m, eb, aJ)
	a = m.M
cf:
	ec = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = eb
	if ec == 0 {
		goto aI
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < p6 {
		goto aI
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = p7
	if p7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aI:
	if ea == 0 {
		goto aJ
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < p8 {
		goto aJ
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = p9
	if p9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aJ:
	if aJ == 0 {
		goto aK
	}
	qa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qa {
		goto aK
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qb
	if qb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aK:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	if d9 == ed {
		goto fi
	}
	qc = m.G1
	Fn4423(m, qc+60834, Z, qc+2220)
	a = m.M
	Fn4424(m, F, b+72, b+64, b+68)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	qd = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < qd {
		K = gW
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = qd + 1
	ya = *(*int32)(unsafe.Add(a, uint32(b)+64))
	K = ya
fj:
	bF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	yb = m.G64
	if bF == yb {
		goto y
	}
	yc = m.G65
	if bF == yc {
		goto y
	}
	yd = m.G40
	if bF == yd {
		goto y
	}
	ye = m.G66
	if bF == ye {
		goto y
	}
	yf = m.G17
	if bF != yf {
		goto fk
	}
y:
	ee = *(*int32)(unsafe.Add(a, uint32(K)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qe {
		bh = ee
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = qe + 1
	bh = ee
cg:
	qW = 0
	bH = Fn4626(m, bh, qW, qW)
	a = m.M
	if bH != 0 {
		goto fl
	}
	g3 = 0
	g4 = bh
ch:
	cI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	Fn4405(m, g3)
	a = m.M
	Fn4405(m, g4)
	a = m.M
	Fn4572(m, cI, b+48, b+44, b+40)
	a = m.M
	Fn4424(m, cI, b+60, b+56, b+52)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if qZ <= 1073741823 {
		goto fm
	}
	bJ = b + 40
	bK = b + 44
	cJ = 598
	bL = cI
	bM = b + 56
	bN = b + 52
	bO = b + 60
	bP = b + 48
z:
	yz = *(*int32)(unsafe.Add(a, uint32(bP)))
	yA = *(*int32)(unsafe.Add(a, uint32(bK)))
	yB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Fn4425(m, bL, yz, yA, yB)
	a = m.M
	yC = *(*int32)(unsafe.Add(a, uint32(bO)))
	yD = *(*int32)(unsafe.Add(a, uint32(bM)))
	yE = *(*int32)(unsafe.Add(a, uint32(bN)))
	Fn4468(m, bL, yC, yD, yE)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bN))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bK))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bQ
	bj = cJ
i:
	rF = *(*int32)(unsafe.Add(a, uint32(F)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = aB
	if eo == 0 {
		goto aL
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < rG {
		goto aL
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = rH
	if rH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
aL:
	if t == 0 {
		goto aM
	}
	rI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rI {
		goto aM
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rJ
	if rJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	rK = 0
	if w == rK {
		goto aN
	}
	rL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rL {
		goto aN
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rM
	if rM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aN:
	rN = 0
	rU = p
	rV = rN
	rW = rK
	rX = bj
	rY = ap
	rZ = rN
	r0 = aq
	r1 = ar
	goto e2
b8:
	*(*int32)(unsafe.Add(a, uint32(fP))) = ly + 1
	p = fP
	goto b9
e3:
	lx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lx {
		p = o
		goto b9
	}
	ly = lx
	fP = o
	goto b8
e6:
	lC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lC {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = lC + 1
fn:
	fS = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < lD {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = lD + 1
fo:
	vo = m.Env.PyException_GetTraceback(m, a4)
	a = m.M
	t = fS
	aB = a4
	w = vo
	goto e7
ci:
	h = p
	q = c
	s = ag
	d = rR
	i = j
	n = o
	e = rS
	f = rT
	goto c
cj:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	rR = rO
	rS = rP
	rT = rQ
	goto ci
fa:
	if f == 0 {
		goto aO
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lJ {
		goto aO
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lK
	if lK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vt = m.G5
	vu = m.G24
	vv = m.G23
	lL = base.B2i32(r == vv)
	lM = lL | (base.B2i32(r == vu) | base.B2i32(r == vt))
	if lM != 1 {
		goto fp
	}
	vw = m.G23
	lP = base.B2i32(r == vw)
fq:
	if lP == 0 {
		dn = e
		goto aP
	}
	lQ = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[255])))
	fU = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[256])))
	vy = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, vx, fU, vy)
	a = m.M
	if cn == 0 {
		goto fr
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lR {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = lR + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	dl = cn
ft:
	vC = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[258])))
	vD = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(vD)+72))
	if lV == 0 {
		goto fu
	}
	vE = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, dl, lU)
	a = m.M
	fW = vE
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fW
	fX = 564
	if fW == 0 {
		dX = fX
		goto aQ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lW = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < lW {
		goto ck
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = lX
	if lX != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vG = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[270])))
	vH = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if co != vH {
		goto fw
	}
	vI = m.G5
	if bw != vI {
		goto A
	}
	cp = 1
B:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l9 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < l9 {
		goto cl
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = ma
	if ma != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
cl:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mb
	if cp == mb {
		dn = e
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mc {
		md = c
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mc + 1
	vS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	md = vS
fx:
	vT = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = vT
	*(*int32)(unsafe.Add(a, uint32(b))) = md
	vU = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[271])))
	if a5 == 0 {
		goto fy
	}
	me = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < me {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = me + 1
fz:
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[272])))
	vX = m.Env.PyObject_VectorcallMethod(m, vW, b, int32(-2147483647), a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vX
	dm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dm == 0 {
		goto aR
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mf {
		goto aR
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = mg
	if mg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mh {
		goto cm
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mi
	if mi != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cm:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a6 != 0 {
		goto fA
	}
fy:
	dX = 567
aQ:
	T = dX
	U = d
	V = aj
	W = 0
	X = e
	Y = r
	goto d
C:
	T = dU
	U = d
	V = 0
	W = dV
	X = dW
	Y = r
	goto d
fp:
	lN = 0
	lO = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if lN <= lO {
		lP = lO
		goto fq
	}
	dU = 564
	dV = lN
	dW = e
	goto C
aS:
	T = 568
	U = d
	V = gH
	W = gI
	X = a6
	Y = r
	goto d
aT:
	gH = aj
	gI = 0
	goto aS
cn:
	T = 571
	U = d
	V = aj
	W = 0
	X = x
	Y = y
	goto d
f:
	px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = px
	Z = be
	ap = bf
	aI = px
	aq = x
	ar = y
	goto x
co:
	be = 577
	bf = k
	goto f
a:
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pq
	if t == pq {
		goto aU
	}
	pr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pr {
		goto aU
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ps
	if ps != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	if aB == 0 {
		goto aV
	}
	pt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pt {
		goto aV
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pu
	if pu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aV:
	if w == 0 {
		h = p
		q = c
		s = ag
		d = u
		i = j
		n = o
		e = x
		f = y
		goto c
	}
	pv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pv {
		h = p
		q = c
		s = ag
		d = u
		i = j
		n = o
		e = x
		f = y
		goto c
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pw
	if pw != 0 {
		h = p
		q = c
		s = ag
		d = u
		i = j
		n = o
		e = x
		f = y
		goto c
	}
	rO = u
	rP = x
	rQ = y
	goto cj
n:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	u = cB
	goto a
fB:
	po = *(*int32)(unsafe.Add(a, uint32(dT)))
	if po <= 1073741823 {
		goto fC
	}
	u = k
	goto a
b:
	T = G
	U = k
	V = H
	W = I
	X = x
	Y = y
	goto d
cp:
	xx = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[273])))
	xy = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(xy)+72))
	if oI == 0 {
		goto fD
	}
	xz = m.T0[oI].(func(*base.Module, int32, int32) int32)(m, dL, oH)
	a = m.M
	ao = xz
fE:
	oJ = 576
	if ao != 0 {
		goto fF
	}
	G = oJ
	H = aj
	I = 0
	goto b
cq:
	G = 580
	H = aj
	I = 0
	goto b
o:
	G = cw
	H = 0
	I = cx
	goto b
cr:
	xt = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	xu = m.G28
	if xt == xu {
		goto fG
	}
	dG = -2147483641
	dH = fa
	dI = aG
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	xv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = xv
	oA = 0
	xw = Fn4448(m, dI, dH, dG, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xw
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dJ == oA {
		goto aX
	}
	oB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < oB {
		goto aX
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = oC
	if oC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oD = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < oD {
		goto cs
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = oE
	if oE != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dK != 0 {
		goto fH
	}
	be = 590
	bf = d
	goto f
fI:
	dU = 570
	dV = mC
	dW = dn
	goto C
ct:
	if mI == 0 {
		goto fJ
	}
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mJ
	mK = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[255])))
	f8 = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[256])))
	wj = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, wi, f8, wj)
	a = m.M
	if cr == mJ {
		goto fK
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mL {
		am = cr
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = mL + 1
	am = cr
cu:
	wn = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[274])))
	wo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(wo)+72))
	if mP == 0 {
		goto fL
	}
	wp = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, am, mO)
	a = m.M
	S = wp
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	if S != 0 {
		goto fN
	}
	mQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mQ
	dZ = 571
	d0 = d
	d1 = am
	d2 = mQ
	d3 = x
	d4 = y
	goto fb
fO:
	wd = m.G24
	mF = *(*int32)(unsafe.Add(a, uint32(wd)))
	if 1073741823 < mF {
		goto fP
	}
	we = m.G24
	*(*int32)(unsafe.Add(a, uint32(we))) = mF + 1
fP:
	mG = *(*int32)(unsafe.Add(a, uint32(r)))
	wf = m.G24
	if 1073741823 < mG {
		f7 = wf
		goto cv
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mH
	wg = m.G24
	if mH != 0 {
		f7 = wg
		goto cv
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	wh = m.G24
	f7 = wh
cv:
	x = a6
	y = f7
	mI = 0
	goto ct
aP:
	if lM != 0 {
		mE = lL
		goto fQ
	}
	mC = 0
	mD = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if mD < mC {
		goto fI
	}
	mE = mD
fQ:
	x = dn
	y = r
	mI = mE
	goto ct
fr:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto cw
	}
	vz = m.G17
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = m.Env.PyErr_GivenExceptionMatches(m, lS, vA)
	a = m.M
	if vB != 0 {
		goto fR
	}
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lT
	dU = 564
	dV = lT
	dW = e
	goto C
cw:
	fV = Fn4447(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fV
	if fV != 0 {
		dl = fV
		goto ft
	}
	dX = 564
	goto aQ
fR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cw
fu:
	vF = m.Env.PyObject_GetAttr(m, dl, lU)
	a = m.M
	fW = vF
	goto fv
fS:
	vR = m.Env.PyUnicode_Equal(m, bw, co)
	a = m.M
	cp = base.B2i32(vR != 0)
	goto B
A:
	ak = m.Env.PyObject_RichCompare(m, bw, co, int32(2))
	a = m.M
	if ak == 0 {
		dX = fX
		goto aQ
	}
	vM = m.G23
	if ak == vM {
		goto cx
	}
	vN = m.G24
	if ak == vN {
		goto cx
	}
	vO = m.G5
	if ak != vO {
		goto fT
	}
cx:
	vP = m.G23
	f0 = base.B2i32(ak == vP)
fU:
	lY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lY {
		goto cy
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lZ
	if lZ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cy:
	l8 = 0
	if l8 <= f0 {
		cp = f0
		goto B
	}
	dU = fX
	dV = l8
	dW = e
	goto C
fw:
	fZ = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	vJ = m.G22
	if fZ == vJ {
		goto A
	}
	vK = m.G25
	if fZ != vK {
		goto fV
	}
	if bw != co {
		goto A
	}
	cp = 1
	goto B
fV:
	vL = m.G11
	if fZ != vL {
		goto A
	}
	if bw != co {
		goto fS
	}
	cp = 1
	goto B
fT:
	vQ = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	f0 = vQ
	goto fU
fA:
	if e == 0 {
		goto aY
	}
	mj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mj {
		goto aY
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mk
	if mk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aY:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ml
	vY = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[275])))
	vZ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(vZ)+72))
	if mn == ml {
		goto fW
	}
	v0 = m.T0[mn].(func(*base.Module, int32, int32) int32)(m, a6, mm)
	a = m.M
	f2 = v0
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f2
	if f2 == 0 {
		goto aT
	}
	mo = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[255])))
	f3 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[272])))
	v3 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, v2, f3, v3)
	a = m.M
	if cq == 0 {
		goto fY
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mp {
		al = cq
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = mp + 1
	al = cq
cz:
	v7 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[276])))
	v8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(v8)+72))
	if mt == 0 {
		goto fZ
	}
	v9 = m.T0[mt].(func(*base.Module, int32, int32) int32)(m, al, ms)
	a = m.M
	f4 = v9
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f4
	if f4 != 0 {
		goto f1
	}
	gH = al
	gI = 0
	goto aS
fW:
	v1 = m.Env.PyObject_GetAttr(m, a6, mm)
	a = m.M
	f2 = v1
	goto fX
fY:
	mq = m.Env.PyErr_Occurred(m)
	a = m.M
	if mq == 0 {
		goto f2
	}
	v4 = m.G17
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = m.Env.PyErr_GivenExceptionMatches(m, mq, v5)
	a = m.M
	if v6 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f2:
	mr = Fn4447(m, f3)
	a = m.M
	if mr == 0 {
		goto aT
	}
	al = mr
	goto cz
fZ:
	wa = m.Env.PyObject_GetAttr(m, al, ms)
	a = m.M
	f4 = wa
	goto f0
f1:
	mu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < mu {
		goto cA
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = mv
	if mv != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cA:
	mw = 0
	wb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	wc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mx = Fn4567(m, wb, wc)
	a = m.M
	if !(mw <= mx) {
		gH = 0
		gI = mw
		goto aS
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	my = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < my {
		goto cB
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = mz
	if mz != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mA = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < mA {
		goto cC
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = mB
	if mB != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if mx != 0 {
		goto fO
	}
	dn = a6
	goto aP
f3:
	Fn4425(m, F, t, aB, w)
	a = m.M
	rR = k
	rS = x
	rT = y
	goto ci
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n3 {
		n4 = c
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n3 + 1
	xb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n4 = xb
f4:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(b))) = n4
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[277])))
	n5 = m.Env.PyObject_VectorcallMethod(m, xd, b, int32(-2147483647), gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n5
	dB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dB == gr {
		aE = n5
		goto f5
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < n6 {
		goto cD
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = n7
	if n7 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cD:
	xe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aE = xe
f5:
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n8
	n9 = 589
	if aE != 0 {
		goto f6
	}
	T = n9
	U = d
	V = 0
	W = n8
	X = x
	Y = y
	goto d
fK:
	mM = m.Env.PyErr_Occurred(m)
	a = m.M
	if mM == 0 {
		goto f7
	}
	wk = m.G17
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	wm = m.Env.PyErr_GivenExceptionMatches(m, mM, wl)
	a = m.M
	if wm == 0 {
		goto cn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f7:
	mN = Fn4447(m, f8)
	a = m.M
	if mN == 0 {
		goto cn
	}
	am = mN
	goto cu
fL:
	wq = m.Env.PyObject_GetAttr(m, am, mO)
	a = m.M
	S = wq
	goto fM
fN:
	mR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mR {
		goto cE
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = mS
	if mS != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cE:
	wr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ws = m.G28
	if wr == ws {
		goto f8
	}
	a7 = S
	do = -2147483647
	dp = bm
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	wt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = wt
	mX = 0
	wu = Fn4448(m, a7, dp, do, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wu
	dq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dq == mX {
		goto a0
	}
	mY = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mY {
		goto a0
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mZ
	if mZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < m0 {
		goto cF
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = m1
	if m1 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k != 0 {
		goto f9
	}
	be = 571
	bf = d
	goto f
f8:
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f9
	bx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < mT {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = mT + 1
ga:
	mU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mU {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = mU + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ga = 2
	mV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mV {
		a7 = bx
		do = ga
		dp = b
		goto aZ
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mW
	if mW != 0 {
		a7 = bx
		do = ga
		dp = b
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	a7 = bx
	do = ga
	dp = b
	goto aZ
f9:
	if d == 0 {
		goto a1
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m2 {
		goto a1
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m3
	if m3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if jd != 0 {
		m6 = fd
		goto cG
	}
	m4 = 0
	m5 = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if m4 <= m5 {
		m6 = m5
		goto cG
	}
	G = 572
	H = 0
	I = m4
	goto b
cG:
	if m6 == 0 {
		goto gc
	}
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = m7
	m8 = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[255])))
	gb = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[256])))
	ww = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, wv, gb, ww)
	a = m.M
	if cs == m7 {
		goto gd
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < m9 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = m9 + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	dL = cs
	goto cp
gc:
	nb = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[255])))
	ge = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[256])))
	wB = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, wA, ge, wB)
	a = m.M
	if ct == 0 {
		goto gf
	}
	nc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nc {
		an = ct
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = nc + 1
	an = ct
cH:
	wF = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[263])))
	wG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if ng == 0 {
		goto gg
	}
	wH = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, an, nf)
	a = m.M
	gf = wH
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf
	dr = 580
	if gf == 0 {
		G = dr
		H = aj
		I = an
		goto b
	}
	nh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < nh {
		goto cI
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ni
	if ni != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cI:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	nj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nj {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = nj + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	wL = m.Env.PyObject_VectorcallMethod(m, wK, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wL
	nk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nk {
		goto cJ
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nl
	if nl != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nm = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < nm {
		goto cK
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = nn
	if nn != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cK:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gh
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a9 == gh {
		cw = dr
		cx = gh
		goto o
	}
	wM = m.G23
	if a9 == wM {
		goto cL
	}
	wN = m.G24
	if a9 == wN {
		goto cL
	}
	wO = m.G5
	if a9 != wO {
		goto gj
	}
cL:
	wP = m.G23
	ds = a9
	nq = base.B2i32(a9 != wP)
gk:
	nr = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < nr {
		goto cM
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = ns
	if ns != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cM:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nt
	if nq == nt {
		goto gl
	}
	if jb|(base.B2i32(l6 == fb)|base.B2i32(l6 == jc)) != 0 {
		nw = jb
		goto gm
	}
	nu = 0
	nv = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if nv < nu {
		cw = dr
		cx = nu
		goto o
	}
	nw = nv
gm:
	if nw != 0 {
		goto f3
	}
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	nx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nx {
		ny = c
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nx + 1
	wR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ny = wR
gn:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(b))) = ny
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[277])))
	nz = m.Env.PyObject_VectorcallMethod(m, wT, b, int32(-2147483647), gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nz
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dt == gi {
		aC = nz
		goto gp
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nA {
		goto cN
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nB
	if nB != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cN:
	wU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aC = wU
gp:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gj
	nC = 583
	if aC == gj {
		cw = nC
		cx = gj
		goto o
	}
	wV = m.G23
	if aC == wV {
		goto cO
	}
	wW = m.G24
	if aC == wW {
		goto cO
	}
	wX = m.G5
	if aC != wX {
		goto gq
	}
cO:
	wY = m.G23
	du = aC
	nF = base.B2i32(aC != wY)
gr:
	nG = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nG {
		goto cP
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nH
	if nH != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if nF != 0 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nI = 584
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[279])))
	aD = Fn4427(m, w1)
	a = m.M
	if aD != 0 {
		goto gt
	}
	be = nI
	bf = k
	goto f
gd:
	na = m.Env.PyErr_Occurred(m)
	a = m.M
	if na == 0 {
		goto cQ
	}
	wx = m.G17
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	wz = m.Env.PyErr_GivenExceptionMatches(m, na, wy)
	a = m.M
	if wz != 0 {
		goto gu
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gc
	G = 576
	H = gc
	I = gc
	goto b
cQ:
	gd = Fn4447(m, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gd
	if gd != 0 {
		dL = gd
		goto cp
	}
	G = 576
	H = aj
	I = 0
	goto b
gu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
gf:
	nd = m.Env.PyErr_Occurred(m)
	a = m.M
	if nd == 0 {
		goto gv
	}
	wC = m.G17
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_GivenExceptionMatches(m, nd, wD)
	a = m.M
	if wE == 0 {
		goto cq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gv:
	ne = Fn4447(m, ge)
	a = m.M
	if ne == 0 {
		goto cq
	}
	an = ne
	goto cH
gg:
	wI = m.Env.PyObject_GetAttr(m, an, nf)
	a = m.M
	gf = wI
	goto gh
gj:
	no = 0
	np = m.Env.PyObject_IsTrue(m, a9)
	a = m.M
	if np < no {
		cw = dr
		cx = no
		goto o
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ds = wQ
	nq = base.B2i32(np == 0)
	goto gk
gq:
	nD = 0
	nE = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	if nE < nD {
		cw = nC
		cx = nD
		goto o
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	du = wZ
	nF = base.B2i32(nE == 0)
	goto gr
gs:
	nS = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < nS {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = nS + 1
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	w7 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	w8 = m.G28
	if w7 == w8 {
		goto gx
	}
	dy = -2147483646
	dz = bm
	cu = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nX = 0
	xa = Fn4448(m, w9, dz, dy, nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xa
	Fn4405(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nX
	gq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nY = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < nY {
		goto cR
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = nZ
	if nZ != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
cR:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n0
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dA != 0 {
		goto gy
	}
	G = 588
	H = 0
	I = n0
	goto b
gt:
	w2 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	w3 = m.G28
	if w2 == w3 {
		goto gz
	}
	dv = -2147483641
	ba = aD
	dw = fa
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = w4
	nN = 0
	w5 = Fn4448(m, ba, dw, dv, nN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w5
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4405(m, w6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nO {
		goto cS
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nP
	if nP != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dx != 0 {
		goto gA
	}
	be = nI
	bf = k
	goto f
gz:
	gk = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gk
	by = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < nJ {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = nJ + 1
gB:
	nK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < nK {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = nK + 1
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	gl = 8
	nL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nL {
		dv = gl
		ba = by
		dw = b
		goto a3
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nM
	if nM != 0 {
		dv = gl
		ba = by
		dw = b
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	dv = gl
	ba = by
	dw = b
	goto a3
gA:
	nQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if !(nQ <= 1073741823) {
		u = k
		goto a
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = nR
	if nR == 0 {
		cB = k
		cC = dx
		goto n
	}
	u = k
	goto a
gx:
	bz = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	gm = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nT {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = nT + 1
gD:
	nU = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < nU {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = nU + 1
gE:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gm
	gp = 3
	nV = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < nV {
		dy = gp
		dz = b
		cu = bz
		goto a2
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = nW
	if nW != 0 {
		dy = gp
		dz = b
		cu = bz
		goto a2
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
	dy = gp
	dz = b
	cu = bz
	goto a2
gy:
	n1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if !(n1 <= 1073741823) {
		u = k
		goto a
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = n2
	if n2 == 0 {
		cB = k
		cC = dA
		goto n
	}
	u = k
	goto a
f6:
	xf = m.G23
	if aE == xf {
		goto cT
	}
	xg = m.G24
	if aE == xg {
		goto cT
	}
	xh = m.G5
	if aE != xh {
		goto gF
	}
cT:
	xi = m.G23
	dC = aE
	oc = base.B2i32(aE != xi)
gG:
	od = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < od {
		goto cU
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = oe
	if oe != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if oc != 0 {
		goto gH
	}
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = of
	og = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[255])))
	gs = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[279])))
	xl = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, xk, gs, xl)
	a = m.M
	if cv == of {
		goto gI
	}
	oh = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < oh {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = oh + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	aG = cv
	goto cr
gF:
	oa = 0
	ob = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if !(oa <= ob) {
		T = n9
		U = d
		V = oa
		W = 0
		X = x
		Y = y
		goto d
	}
	xj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dC = xj
	oc = base.B2i32(ob == 0)
	goto gG
gH:
	oj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < oj {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = oj + 1
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	xp = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	xq = m.G28
	if xp == xq {
		goto gL
	}
	aF = 0
	dD = bm
	dE = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	xr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oo = 0
	xs = Fn4448(m, xr, dD, dE, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xs
	if aF == oo {
		goto a5
	}
	op = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < op {
		goto a5
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oq
	if oq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	or = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < or {
		goto cV
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = os
	if os != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
cV:
	ot = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ot
	dF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dF != 0 {
		goto gM
	}
	T = 594
	U = d
	V = 0
	W = ot
	X = x
	Y = y
	goto d
gI:
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi == 0 {
		goto cW
	}
	xm = m.G17
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = m.Env.PyErr_GivenExceptionMatches(m, oi, xn)
	a = m.M
	if xo != 0 {
		goto gN
	}
	be = 590
	bf = d
	goto f
cW:
	gt = Fn4447(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	if gt != 0 {
		aG = gt
		goto cr
	}
	be = 590
	bf = d
	goto f
gN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cW
gL:
	bA = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	gu = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ok {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ok + 1
gO:
	ol = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < ol {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = ol + 1
gP:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gu
	gw = 3
	om = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < om {
		aF = bA
		dD = b
		dE = gw
		goto a4
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = on
	if on != 0 {
		aF = bA
		dD = b
		dE = gw
		goto a4
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	aF = bA
	dD = b
	dE = gw
	goto a4
gM:
	ou = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ou {
		u = d
		goto a
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = ov
	if ov != 0 {
		u = d
		goto a
	}
	cB = d
	cC = dF
	goto n
fG:
	gy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gy
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ow {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = ow + 1
gQ:
	ox = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ox {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ox + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	gz = 8
	oy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oy {
		dG = gz
		dH = b
		dI = bB
		goto aW
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oz
	if oz != 0 {
		dG = gz
		dH = b
		dI = bB
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	dG = gz
	dH = b
	dI = bB
	goto aW
fH:
	oF = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oF {
		u = d
		goto a
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = oG
	if oG == 0 {
		cB = d
		cC = dK
		goto n
	}
	u = d
	goto a
fD:
	xA = m.Env.PyObject_GetAttr(m, dL, oH)
	a = m.M
	ao = xA
	goto fE
fF:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oK = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < oK {
		goto cX
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = oL
	if oL != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
cX:
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oM
	xB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	xC = m.G28
	if xB == xC {
		goto gS
	}
	dM = oM
	bb = ao
	dN = -2147483646
	dO = bm
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	oR = 0
	xD = Fn4448(m, bb, dO, dN, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xD
	dP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dP == oR {
		goto a7
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oS {
		goto a7
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = oT
	if oT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	oU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oU {
		goto cY
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oV
	if oV != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cY:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dQ != 0 {
		goto gT
	}
	oW = 0
	G = oJ
	H = oW
	I = oW
	goto b
gS:
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	oN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oN {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = oN + 1
gU:
	oO = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < oO {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = oO + 1
gV:
	gC = 3
	oP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < oP {
		dM = bC
		bb = cy
		dN = gC
		dO = b
		goto a6
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = oQ
	if oQ != 0 {
		dM = bC
		bb = cy
		dN = gC
		dO = b
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	dM = bC
	bb = cy
	dN = gC
	dO = b
	goto a6
gT:
	oX = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oX {
		goto cZ
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oY
	if oY != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cZ:
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oZ
	o0 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[255])))
	gD = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[265])))
	xF = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, xE, gD, xF)
	a = m.M
	if cz == oZ {
		goto gW
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < o1 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = o1 + 1
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	aH = cz
gY:
	if jd != 0 {
		o5 = fd
		goto c0
	}
	o3 = 0
	o4 = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if o3 <= o4 {
		o5 = o4
		goto c0
	}
	G = 577
	H = 0
	I = o3
	goto b
gW:
	o2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o2 == 0 {
		goto gZ
	}
	xG = m.G17
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = m.Env.PyErr_GivenExceptionMatches(m, o2, xH)
	a = m.M
	if xI == 0 {
		goto co
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gZ:
	gE = Fn4447(m, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gE
	if gE == 0 {
		goto co
	}
	aH = gE
	goto gY
c0:
	xJ = m.G23
	xK = m.G24
	if o5 != 0 {
		goto g0
	}
	dR = xJ
g1:
	o6 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < o6 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = o6 + 1
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR
	xL = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	xM = m.G28
	if xL == xM {
		goto g3
	}
	cA = aH
	pb = -2147483646
	bc = 0
	pc = fa
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	xN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = xN
	xO = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[271])))
	if bd == 0 {
		pn = bc
		goto g5
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pd {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = pd + 1
g6:
	xP = m.Env.PyObject_Vectorcall(m, cA, pc, pb, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xP
	if bc == 0 {
		goto a8
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pe {
		goto a8
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pf
	if pf != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a8:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pg = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < pg {
		goto c1
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = ph
	if ph != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	pi = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pi {
		goto c2
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pj
	if pj != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
c2:
	pk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < pk {
		goto c3
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = pl
	if pl != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
c3:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pm
	dT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dT != 0 {
		goto fB
	}
	pn = pm
g5:
	G = 577
	H = pn
	I = 0
	goto b
g0:
	dR = xK
	goto g1
g3:
	dS = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	o7 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < o7 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = o7 + 1
g7:
	o8 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < o8 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = o8 + 1
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	o9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < o9 {
		goto c4
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pa
	if pa != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
c4:
	cA = dS
	pb = 3
	bc = gF
	pc = b
	goto g4
fC:
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pp
	if pp != 0 {
		u = k
		goto a
	}
	cB = k
	cC = dT
	goto n
fe:
	pO = m.Env.PyErr_Occurred(m)
	a = m.M
	if pO == 0 {
		goto c5
	}
	xS = m.G17
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	xU = m.Env.PyErr_GivenExceptionMatches(m, pO, xT)
	a = m.M
	if xU != 0 {
		goto g9
	}
	bj = 597
	goto i
c5:
	pP = Fn4447(m, gK)
	a = m.M
	if pP != 0 {
		l = pP
		goto cc
	}
	bj = 597
	goto i
g9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c5
aH:
	x7 = m.Env.PyErr_GivenExceptionMatches(m, J, l)
	a = m.M
	d9 = x7
	goto aG
cd:
	if pQ&67108864 == 0 {
		goto aH
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= gP {
		goto ha
	}
	gV = 0
c6:
	d9 = gV
	goto aG
m:
	pW = cF
	goto fh
ff:
	gO = J
hb:
	if gO == 0 {
		goto hc
	}
	pV = *(*int32)(unsafe.Add(a, uint32(gO)+128))
	if pV != l {
		gO = pV
		goto hb
	}
	cF = pR
	goto m
fg:
	gM = gL + 16
	gN = pS + -1
hd:
	pT = *(*int32)(unsafe.Add(a, uint32(gM)))
	pU = base.B2i32(pT == l)
	if pT == l {
		cF = pU
		goto m
	}
	if gN != 0 {
		gM = gM + 4
		gN = gN + -1
		goto hd
	}
	cF = pU
	goto m
hc:
	x0 = m.G20
	cF = base.B2i32(l == x0)
	goto m
ha:
	gQ = l + 16
	pX = gP
he:
	x1 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if J == x1 {
		goto hf
	}
	pY = pX + -1
	if pY != 0 {
		gQ = gQ + 4
		pX = pY
		goto he
	}
	gR = 0
hg:
	bE = *(*int32)(unsafe.Add(a, uint32(l+16+gR<<2)))
	x2 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+84))
	if -1 < x3 {
		goto p
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if x4&64 == 0 {
		goto p
	}
	d8 = 1
	if J == bE {
		cG = d8
		goto q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if gS == 0 {
		goto hh
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	if pZ < 1 {
		goto p
	}
	gT = gS + 16
	p0 = pZ
hi:
	x5 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if x5 == bE {
		cG = d8
		goto q
	}
	p1 = p0 + -1
	if p1 == 0 {
		goto p
	}
	gT = gT + 4
	p0 = p1
	goto hi
hf:
	gV = 1
	goto c6
q:
	gV = cG
	goto c6
hj:
	cG = 0
	goto q
p:
	p3 = gR + 1
	if p3 != gP {
		gR = p3
		goto hg
	}
	goto hj
hh:
	gU = J
hk:
	if gU == 0 {
		goto hl
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(gU)+128))
	if p2 != bE {
		gU = p2
		goto hk
	}
	cG = d8
	goto q
hl:
	x6 = m.G20
	if bE == x6 {
		cG = d8
		goto q
	}
	goto p
c7:
	m.Env.X_Py_Dealloc(m, ry)
	a = m.M
	bJ = rw
	bK = rx
	cJ = rz
	bL = rA
	bM = rB
	bN = rC
	bO = rD
	bP = rE
	goto z
g:
	ro = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(F)+92))
	en = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = aB
	if en == ro {
		goto a9
	}
	rq = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < rq {
		goto a9
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = rr
	if rr != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
a9:
	if t == 0 {
		goto ba
	}
	rs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rs {
		goto ba
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rt
	if rt != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	if w == 0 {
		h = p
		q = c
		s = ag
		d = ap
		i = j
		n = o
		e = aq
		f = ar
		goto c
	}
	ru = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ru {
		h = p
		q = c
		s = ag
		d = ap
		i = j
		n = o
		e = aq
		f = ar
		goto c
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rv
	if rv != 0 {
		h = p
		q = c
		s = ag
		d = ap
		i = j
		n = o
		e = aq
		f = ar
		goto c
	}
	rO = ap
	rP = aq
	rQ = ar
	goto cj
fm:
	rg = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rg
	rh = b + 52
	ri = b + 56
	rj = b + 60
	rk = b + 40
	rl = b + 44
	rm = b + 48
	rn = 598
	if rg == 0 {
		rw = rk
		rx = rl
		ry = K
		rz = rn
		rA = cI
		rB = ri
		rC = rh
		rD = rj
		rE = rm
		goto c7
	}
	bJ = rk
	bK = rl
	cJ = rn
	bL = cI
	bM = ri
	bN = rh
	bO = rj
	bP = rm
	goto z
c8:
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
	bi = re
	goto g
hm:
	q0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < q0 {
		goto c9
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = q1
	if q1 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
c9:
	q2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < q2 {
		goto da
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = q3
	if q3 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
da:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ek == 0 {
		goto bb
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < q4 {
		goto bb
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = q5
	if q5 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bb:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q6
	el = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if el == q6 {
		goto bc
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < q7 {
		goto bc
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = q8
	if q8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bc:
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q9
	ra = b + 68
	em = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if em == q9 {
		bi = ra
		goto g
	}
	rb = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < rb {
		bi = ra
		goto g
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = rc
	rd = b + 68
	if rc != 0 {
		bi = rd
		goto g
	}
	re = rd
	rf = em
	goto c8
fi:
	qi = *(*int32)(unsafe.Add(a, uint32(F)+88))
	yj = m.G55
	if qi == 0 {
		bj = Z
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(qi)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(yj)))
	if bg == aK {
		goto bd
	}
	yk = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(yk)+84))
	if qj&67108864 == 0 {
		goto hn
	}
	yl = Fn4445(m, bg, aK)
	a = m.M
	g1 = yl
db:
	if g1 == 0 {
		bj = Z
		goto i
	}
bd:
	qo = m.G1
	Fn4423(m, qo+60834, Z, qo+2220)
	a = m.M
	Fn4424(m, F, b+68, b+64, b+72)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	qp = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < qp {
		z = g2
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = qp + 1
	yt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	z = yt
ho:
	yu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	yv = m.G11
	if yu != yv {
		goto hp
	}
	qq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qq {
		ef = z
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = qq + 1
	ef = z
dc:
	D = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if D != 0 {
		goto hq
	}
	qx = ef
	qy = 0
hr:
	cH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	Fn4405(m, qx)
	a = m.M
	Fn4405(m, qy)
	a = m.M
	Fn4572(m, cH, b+52, b+56, b+60)
	a = m.M
	Fn4424(m, cH, b+40, b+44, b+48)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(z)))
	if qz <= 1073741823 {
		goto hs
	}
	bJ = b + 60
	bK = b + 56
	cJ = 600
	bL = cH
	bM = b + 44
	bN = b + 48
	bO = b + 40
	bP = b + 52
	goto z
fk:
	yg = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[280])))
	qg = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if qg == 0 {
		goto ht
	}
	yh = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, K, qf)
	a = m.M
	gX = yh
hu:
	if gX != 0 {
		bh = gX
		goto cg
	}
	qh = 0
	g3 = qh
	g4 = qh
	goto ch
ht:
	yi = m.Env.PyObject_GetAttr(m, K, qf)
	a = m.M
	gX = yi
	goto hu
hn:
	ym = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+84))
	if -1 < yn {
		goto D
	}
	if -1 < qj {
		goto D
	}
	yo = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if yo&1073741824 == 0 {
		goto D
	}
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+87)))
	if yp&64 == 0 {
		goto D
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bg)+172))
	if gY == 0 {
		goto hv
	}
	qk = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	if qk < 1 {
		bj = Z
		goto i
	}
	gZ = gY + 16
	ql = qk
hw:
	yq = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if yq == aK {
		goto bd
	}
	qm = ql + -1
	if qm == 0 {
		bj = Z
		goto i
	}
	gZ = gZ + 4
	ql = qm
	goto hw
D:
	ys = m.Env.PyErr_GivenExceptionMatches(m, bg, aK)
	a = m.M
	g1 = ys
	goto db
hv:
	g0 = bg
hx:
	if g0 == 0 {
		goto hy
	}
	qn = *(*int32)(unsafe.Add(a, uint32(g0)+128))
	if qn != aK {
		g0 = qn
		goto hx
	}
	goto bd
hy:
	yr = m.G20
	g1 = base.B2i32(aK == yr)
	goto db
dd:
	qI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < qI {
		goto de
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = qJ
	if qJ != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
de:
	qK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qK {
		goto df
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qL
	if qL != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
df:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eh == 0 {
		goto be
	}
	qM = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < qM {
		goto be
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = qN
	if qN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
be:
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qO
	ei = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ei == qO {
		goto bf
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < qP {
		goto bf
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = qQ
	if qQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bf:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qR
	qS = b + 72
	ej = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ej == qR {
		bi = qS
		goto g
	}
	qT = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qT {
		bi = qS
		goto g
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = qU
	qV = b + 72
	if qU == 0 {
		re = qV
		rf = ej
		goto c8
	}
	bi = qV
	goto g
dg:
	qx = 0
	qy = qw
	goto hr
hp:
	qr = m.Env.PyObject_Str(m, z)
	a = m.M
	if qr != 0 {
		ef = qr
		goto dc
	}
	qw = 0
	goto dg
hq:
	qs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qs {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = qs + 1
hz:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	qt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qt {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qt + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = ef
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	qu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qu <= eg {
		goto dh
	}
	if eg <= qu>>1 {
		goto dh
	}
	qv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < qv {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = qv + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eg + 1
	yw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(yw+eg<<2))) = D
	goto dd
dh:
	yx = m.Env.PyList_Append(m, g, D)
	a = m.M
	if yx != -1 {
		goto dd
	}
	qw = D
	goto dg
hs:
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qA
	qB = b + 48
	qC = b + 44
	qD = b + 40
	qE = b + 60
	qF = b + 56
	qG = b + 52
	qH = 600
	if qA != 0 {
		bJ = qE
		bK = qF
		cJ = qH
		bL = cH
		bM = qC
		bN = qB
		bO = qD
		bP = qG
		goto z
	}
	rw = qE
	rx = qF
	ry = z
	rz = qH
	rA = cH
	rB = qC
	rC = qB
	rD = qD
	rE = qG
	goto c7
fl:
	qX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qX {
		goto di
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qY
	if qY != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
di:
	yy = m.Env.PyList_Extend(m, g, bH)
	a = m.M
	if yy != -1 {
		goto hm
	}
	g3 = bH
	g4 = 0
	goto ch
}
func Fn9240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, u, g, v, d, j, k, w, x, y, l, c, b, n, o, h int32
	var z, p, q, r, s, e, f, t int32
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, u, g, v)
	a = m.M
	if d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	c = d
b:
	b = m.Env.PySequence_List(m, c)
	a = m.M
	if b != 0 {
		goto g
	}
	e = c
	f = 0
a:
	Fn9112(m, e)
	a = m.M
	Fn9112(m, f)
	a = m.M
	t = m.G1
	Fn9135(m, t+19876, 480, t+2760)
	a = m.M
	return 0
c:
	s = 0
	e = s
	f = s
	goto a
f:
	k = m.Env.PyErr_Occurred(m)
	a = m.M
	if k == 0 {
		goto h
	}
	w = m.G17
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_GivenExceptionMatches(m, k, x)
	a = m.M
	if y == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h:
	l = Fn9137(m, g)
	a = m.M
	if l == 0 {
		goto c
	}
	c = l
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	h = 0
	z = m.Env.PyList_Sort(m, b)
	a = m.M
	if z < h {
		e = h
		f = b
		goto a
	}
	p = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if p == 0 {
		e = h
		f = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	return p
}
