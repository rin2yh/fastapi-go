//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p9"
	"unsafe"
)

func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3439(m *base.Module, l0 int32) int32 {
	a := m.M
	var aI, Ow, b, Ox, pS, Oy, Oz, OA, pT, pU, dJ, al, pV, pW, pX, pY int32
	var pZ, p0, fq, OB, OC, OD, OE, fr, p1, fs, p2, OF, ft, OG, fu, fv int32
	var OH, p3, fw, p4, p5, fx, p6, p7, fy, A, bn, p8, p9, fz, OI, OJ int32
	var a6, dK, aJ, OK, OL, qa, qb, OM, qc, qd, fA, bo, ON, OO, fB, dL int32
	var fC, fD, dM, dN, fE, fF, dO, fG, OP, OQ, qe, qf, dP, OR, dQ, qg int32
	var qh, OS, qi, qj, fH, dR, qk, OT, ql, qm, fI, qn, qo, qp, qq, qr int32
	var fJ, fK, OU, OV, OW, qs, fL, OX, qt, OY, qu, aK, OZ, qv, O0, qw int32
	var O1, qx, O2, qy, O3, qz, O4, qA, fM, O5, O6, qB, bp, qC, qD, qE int32
	var qF, O7, O8, qG, O9, Pa, fN, qH, Pb, qI, Pc, Pd, Pe, qJ, fO, Pf int32
	var Pg, Ph, Pi, fP, Pj, Pk, qK, qL, Pl, Pm, qM, Pn, qN, Po, qO, Pp int32
	var qP, Pq, qQ, Pr, qR, Ps, qS, Pt, qT, Pu, qU, Pv, qV, Pw, qW, N int32
	var Px, qX, Py, Pz, fQ, dS, qY, PA, PB, PC, fR, qZ, q0, dT, PD, PE int32
	var dU, q1, PF, PG, PH, fS, q2, q3, dV, PI, PJ, dW, q4, PK, PL, PM int32
	var fT, q5, q6, fU, PN, PO, dX, fV, q7, PP, PQ, PR, fW, fX, q8, q9 int32
	var fY, PS, PT, dY, fZ, ra, PU, PV, PW, f0, f1, rb, rc, dZ, PX, PY int32
	var d0, rd, d1, re, PZ, P0, P1, f2, rf, rg, rh, ri, P2, f3, P3, d2 int32
	var rj, d3, P4, f4, rk, rl, d4, rm, P5, aL, P6, d5, f5, P7, rn, f6 int32
	var P8, P9, Qa, f7, ro, rp, f8, rq, rr, rs, am, Qb, Qc, Qd, Qe, Qf int32
	var Qg, Qh, f9, ga, aM, Qi, Qj, Qk, Ql, Qm, Qn, gb, Qo, rt, gc, Qp int32
	var Qq, Qr, gd, ru, rv, rw, ge, rx, ry, d6, rz, Qs, v, Qt, d7, gf int32
	var Qu, rA, gg, Qv, Qw, Qx, gh, rB, rC, gi, rD, rE, gj, Qy, Qz, d8 int32
	var gk, rF, QA, QB, QC, gl, gm, rG, rH, d9, gn, QD, QE, QF, ea, bq int32
	var rI, rJ, rK, gp, QG, QH, QI, gq, rL, rM, rN, QJ, gr, QK, QL, QM int32
	var gs, rO, rP, gt, rQ, rR, eb, br, QN, QO, gu, rS, QP, QQ, QR, gv int32
	var rT, rU, ec, QS, QT, QU, QV, gw, QW, QX, QY, QZ, ed, Q0, Q1, Q2 int32
	var Q3, rV, Q4, Q5, Q6, Q7, gx, Q8, Q9, Ra, Rb, Rc, bs, Rd, Re, gy int32
	var gz, rW, Rf, Rg, Rh, gA, rX, rY, gB, Ri, Rj, Rk, Rl, gC, Rm, Rn int32
	var Ro, Rp, Rq, ee, Rr, Rs, Rt, Ru, rZ, Rv, Rw, Rx, Ry, gD, Rz, RA int32
	var RB, RC, RD, ef, RE, gE, gF, gG, gH, RF, r0, gI, RG, RH, RI, gJ int32
	var r1, r2, r3, gK, r4, r5, r6, a7, RJ, RK, RL, RM, RN, gL, r7, r8 int32
	var RO, RP, RQ, gM, r9, sa, sb, RR, RS, sc, a8, sd, RT, se, sf, eg int32
	var eh, gN, sg, sh, ei, RU, gO, gP, RV, si, RW, RX, T, RY, gQ, sj int32
	var RZ, R0, R1, ej, sk, sl, sm, R2, R3, R4, R5, gR, R6, sn, so, sp int32
	var R7, R8, R9, Sa, gS, sq, sr, ss, st, gT, su, sv, ek, gU, sw, sx int32
	var sy, Sb, Sc, gV, el, em, sz, gW, sA, sB, en, sC, Sd, sD, p, gX int32
	var sE, sF, sG, gY, gZ, sH, Se, Sf, g0, g1, sI, Sg, Sh, Si, eo, sJ int32
	var sK, g2, Sj, Sk, sL, sM, sN, Sl, Sm, sO, sP, w, sQ, bt, Sn, So int32
	var Sp, Sq, g3, sR, Sr, g4, Ss, St, Su, sS, sT, Sv, Sw, sU, sV, g5 int32
	var sW, sX, g6, bu, Sx, Sy, Sz, SA, g7, sY, SB, g8, SC, SD, SE, sZ int32
	var s0, SF, SG, s1, s2, g9, s3, s4, ha, bv, SH, SI, SJ, SK, hb, s5 int32
	var SL, hc, SM, SN, SO, s6, s7, SP, SQ, s8, s9, hd, ta, tb, he, bw int32
	var SR, SS, ST, SU, hf, tc, SV, hg, SW, SX, SY, td, te, SZ, S0, tf int32
	var tg, hh, th, ti, tj, S1, S2, S3, S4, hi, tk, S5, tl, tm, S6, S7 int32
	var S8, S9, hj, tn, to, hk, tp, tq, hl, tr, ts, tt, tu, tv, ep, Ta int32
	var tw, Tb, Tc, d, Td, Te, tx, ty, tz, Tf, Tg, tA, hm, Th, Ti, bx int32
	var Tj, tB, Tk, tC, Tl, Tm, hn, ho, tD, tE, Tn, To, Tp, tF, tG, Tq int32
	var Tr, tH, tI, hp, tJ, tK, tL, tM, by, Ts, Tt, Tu, Tv, hq, Tw, tN int32
	var Tx, Ty, Tz, TA, hr, tO, tP, hs, bz, TB, TC, TD, TE, ht, TF, TG int32
	var TH, TI, tQ, tR, TJ, TK, tS, tT, hu, tU, tV, hv, bA, TL, TM, TN int32
	var TO, hw, TP, TQ, TR, TS, tW, tX, TT, TU, tY, tZ, hx, t0, t1, hy int32
	var bB, TV, TW, TX, TY, hz, TZ, T1, T2, T3, t2, t3, T4, T5, t4, t5 int32
	var hA, t6, t7, hB, bC, T6, T7, T8, T9, hC, Ua, Ub, Uc, Ud, t8, t9 int32
	var Ue, Uf, ua, ub, hD, uc, ud, hE, bD, Ug, Uh, Ui, Uj, hF, Uk, Ul int32
	var Um, Un, ue, uf, Uo, Up, ug, uh, hG, ui, uj, hH, bE, Uq, Ur, Us int32
	var Ut, hI, Uu, Uv, Uw, Ux, uk, ul, Uy, Uz, um, un, hJ, uo, up, hK int32
	var bF, UA, UB, UC, UD, hL, UE, UF, UG, UH, uq, ur, UI, UJ, us, ut int32
	var hM, uu, uv, hN, bG, UK, UL, UM, UN, hO, UO, UP, UQ, UR, uw, ux int32
	var US, UT, uy, uz, uA, hP, uB, uC, bH, bI, UU, UV, UW, UX, hQ, UY int32
	var UZ, U0, hR, U1, U2, U3, U4, hS, uD, uE, hT, U5, U6, U7, uF, U8 int32
	var U9, uG, uH, hU, uI, uJ, hV, bJ, Va, Vb, Vc, Vd, hW, Ve, Vf, Vg int32
	var Vh, uK, uL, Vi, Vj, uM, uN, hX, uO, uP, hY, bK, Vk, Vl, Vm, Vn int32
	var hZ, Vo, Vp, Vq, Vr, uQ, uR, Vs, Vt, uS, uT, uU, h0, uV, uW, bL int32
	var bM, Vu, Vv, Vw, Vx, h1, Vy, Vz, VA, h2, VB, VC, VD, VE, h3, uX int32
	var uY, h4, VF, VG, VH, uZ, VI, VJ, u0, u1, h5, u2, u3, h6, bN, VK int32
	var VL, VM, VN, h7, VO, VP, VQ, VR, u4, u5, VS, VT, u6, u7, h8, u8 int32
	var u9, h9, bO, VU, VV, VW, VX, ia, VY, VZ, V0, V1, va, vb, V2, V3 int32
	var vc, vd, ib, ve, vf, ic, bP, V4, V5, V6, V7, id, V8, V9, Wa, Wb int32
	var vg, vh, Wc, Wd, vi, vj, ie, vk, vl, ig, bQ, We, Wf, Wg, Wh, ih int32
	var Wi, Wj, Wk, Wl, vm, vn, Wm, Wn, vo, vp, ii, vq, vr, ij, bR, Wo int32
	var Wp, Wq, Wr, ik, Ws, Wt, Wu, Wv, vs, vt, Ww, Wx, vu, vv, il, im int32
	var vw, vx, vy, Wy, Wz, in, WA, WB, io, ip, WC, WD, WE, vz, WF, WG int32
	var vA, vB, iq, vC, vD, vE, WH, WI, ir, WJ, WK, is, it, WL, WM, WN int32
	var vF, WO, WP, vG, vH, iu, vI, vJ, vK, bS, WQ, WR, WS, WT, iv, WU int32
	var WV, vL, aN, vM, iw, vN, vO, WW, WX, WY, vP, vQ, WZ, W0, vR, vS int32
	var ix, vT, vU, iy, bT, W1, W2, W3, W4, iz, vV, W5, W6, W7, W8, vW int32
	var vX, W9, Xa, vY, vZ, iA, v0, v1, iB, bU, Xb, Xc, Xd, Xe, iC, v2 int32
	var Xf, Xg, Xh, Xi, v3, v4, Xj, Xk, v5, v6, iD, v7, v8, iE, bV, Xl int32
	var Xm, Xn, Xo, iF, Xp, Xq, v9, iG, wa, wb, Xr, Xs, Xt, wc, wd, Xu int32
	var Xv, we, wf, iH, wg, wh, wi, bW, Xw, Xx, Xy, Xz, iI, XA, XB, wj int32
	var aO, wk, iJ, wl, wm, XC, XD, XE, wn, wo, XF, XG, wp, wq, iK, wr int32
	var ws, iL, bX, XH, XI, XJ, XK, iM, wt, XL, XM, XN, XO, wu, wv, XP int32
	var XQ, ww, wx, iN, wy, wz, eq, bY, XR, XS, XT, XU, iO, iP, XV, XW int32
	var XX, iQ, XY, XZ, X0, X1, iR, wA, wB, iS, X2, X3, X4, wC, X5, X6 int32
	var wD, wE, iT, wF, wG, er, bZ, X7, X8, X9, Ya, iU, Yb, Yc, Yd, Ye int32
	var Yf, wH, Yg, Yh, iV, wI, wJ, wK, iW, Yi, Yj, Yk, wL, Yl, Ym, wM int32
	var wN, es, iX, wO, wP, et, b0, Yn, Yo, Yp, Yq, iY, iZ, Yr, Ys, Yt int32
	var i0, Yu, Yv, Yw, Yx, i1, wQ, wR, i2, Yy, Yz, YA, wS, YB, YC, wT int32
	var wU, i3, wV, wW, eu, b1, YD, YE, YF, YG, i4, YH, YI, YJ, YK, YL int32
	var wX, YM, YN, i5, wY, wZ, w0, i6, YO, YP, YQ, w1, YR, YS, w2, w3 int32
	var ev, i7, w4, w5, ew, b2, YT, YU, YV, YW, i8, i9, YX, YY, YZ, ja int32
	var Y0, Y1, Y2, Y3, jb, w6, w7, jc, Y4, Y5, Y6, w8, Y7, Y8, w9, xa int32
	var jd, xb, xc, ex, b3, Y9, Za, Zb, Zc, je, Zd, Ze, Zf, Zg, Zh, xd int32
	var Zi, Zj, jf, xe, xf, xg, jg, Zk, Zl, Zm, xh, Zn, Zo, xi, xj, ey int32
	var jh, xk, xl, ez, b4, Zp, Zq, Zr, Zs, ji, jj, Zt, Zu, Zv, jk, Zw int32
	var Zx, Zy, Zz, jl, xm, xn, jm, ZA, ZB, ZC, xo, ZD, ZE, xp, xq, jn int32
	var xr, xs, eA, b5, ZF, ZG, ZH, ZI, jo, ZJ, ZK, ZL, ZM, ZN, xt, ZO int32
	var ZP, jp, xu, xv, xw, jq, ZQ, ZR, ZS, xx, ZT, ZU, xy, xz, O, jr int32
	var xA, xB, eB, b6, ZV, ZW, ZX, ZY, js, jt, ZZ, Z0, Z1, ju, Z2, Z3 int32
	var Z4, Z5, jv, xC, xD, jw, Z6, Z7, Z8, xE, Z9, aaa, xF, xG, jx, xH int32
	var xI, jy, b7, aab, aac, aad, aae, jz, xJ, aaf, aag, aah, aai, xK, xL, aaj int32
	var aak, xM, xN, jA, xO, xP, jB, b8, aal, aam, aan, aao, jC, xQ, aap, aaq int32
	var aar, aas, xR, xS, aat, aau, xT, xU, jD, xV, xW, jE, b9, aav, aaw, aax int32
	var aay, jF, xX, aaz, aaA, aaB, aaC, xY, xZ, aaD, aaE, x0, x1, jG, x2, x3 int32
	var eC, ca, aaF, aaG, aaH, aaI, jH, aaJ, aaK, aaL, aaM, aaN, x4, aaO, aaP, jI int32
	var x5, x6, x7, jJ, aaQ, aaR, aaS, x8, aaT, aaU, x9, ya, eD, jK, yb, yc int32
	var eE, cb, aaV, aaW, aaX, aaY, jL, jM, aaZ, aa0, aa1, jN, aa2, aa3, aa4, aa5 int32
	var jO, yd, ye, jP, aa6, aa7, aa8, yf, aa9, aba, yg, yh, jQ, yi, yj, eF int32
	var cc, abb, abc, abd, abe, jR, abf, abg, abh, abi, abj, yk, abk, abl, jS, yl int32
	var ym, yn, jT, abm, abn, abo, yo, abp, abq, yp, yq, jU, jV, yr, ys, yt int32
	var jW, yu, yv, abr, abs, abt, abu, yw, cd, abv, abw, abx, aby, jX, abz, abA int32
	var jY, yx, jZ, yy, yz, abB, abC, abD, yA, yB, abE, abF, yC, yD, j0, yE int32
	var yF, j1, ce, abG, abH, abI, abJ, j2, abK, abL, abM, abN, yG, yH, abO, abP int32
	var yI, yJ, j3, yK, yL, j4, cf, abQ, abR, abS, abT, j5, abU, abV, abW, abX int32
	var yM, yN, abY, abZ, yO, yP, j6, yQ, yR, j7, cg, ab0, ab1, ab2, ab3, j8 int32
	var ab4, ab5, ab6, ab7, yS, yT, ab8, ab9, yU, yV, j9, yW, yX, yY, ka, yZ int32
	var ch, kb, aca, acb, acc, acd, y0, ci, ace, acf, acg, ach, kc, aci, acj, kd int32
	var y1, ke, y2, y3, ack, acl, acm, y4, y5, acn, aco, y6, y7, kf, y8, y9 int32
	var za, kg, zb, zc, acp, acq, acr, acs, zd, cj, act, acu, acv, acw, kh, acx int32
	var acy, ki, ze, kj, zf, zg, acz, acA, acB, zh, zi, acC, acD, zj, zk, kk int32
	var zl, zm, zn, zo, acE, acF, acG, kl, acH, zp, ck, zq, acI, acJ, acK, acL int32
	var km, zr, zs, kn, zt, zu, acM, acN, cl, eG, acO, zv, acP, zw, acQ, acR int32
	var ko, kp, zx, zy, kq, zz, acS, acT, kr, acU, acV, acW, zA, eH, acX, ks int32
	var zB, zC, kt, zD, zE, a9, zF, zG, eI, acY, acZ, ba, eJ, zH, zI, zJ int32
	var aP, zK, zL, zM, zN, ku, ac0, P, kv, ac1, zO, ac2, ac3, kw, zP, ac4 int32
	var kx, zQ, ac5, ac6, ac7, eK, zR, zS, ky, ac8, ac9, eL, eM, zT, kz, ada int32
	var adb, adc, zU, add, ade, zV, zW, kA, zX, zY, kB, adf, adg, zZ, z0, z1 int32
	var adh, adi, z2, kC, z3, z4, z5, adj, adk, adl, adm, kD, z6, adn, z7, z8 int32
	var ado, adp, adq, adr, kE, z9, Aa, kF, Ab, Ac, Ad, Ae, kG, Af, Ag, eN int32
	var ads, adt, kH, Ah, Ai, kI, I, kJ, Aj, Ak, Al, adu, Am, An, Ao, kK int32
	var Ap, Aq, eO, adv, kL, cm, kM, adw, Ar, adx, ady, kN, adz, As, adA, adB int32
	var At, Au, Av, adC, adD, aQ, kO, adE, adF, adG, Aw, adH, adI, Ax, Ay, Az int32
	var AA, kP, adJ, adK, AB, AC, AD, adL, adM, AE, kQ, adN, adO, adP, adQ, adR int32
	var aR, AF, adS, AG, AH, adT, adU, adV, AI, AJ, kR, AK, AL, kS, AM, AN int32
	var kT, AO, AP, kU, kV, AQ, AR, adW, adX, adY, kW, AS, AT, kX, eP, adZ int32
	var AU, ad0, ad1, cn, ad2, ad3, AV, AW, AX, ad4, ad5, AY, AZ, k, co, ad6 int32
	var ad7, ad8, ad9, kY, kZ, aea, aeb, aec, k0, A0, k1, aed, aee, aef, A1, A2 int32
	var aeg, aeh, A3, k2, k3, A4, A5, A6, cp, aei, aej, aek, ael, k4, k5, aem int32
	var k6, aen, aeo, aep, A7, A8, aeq, aer, A9, k7, k8, Ba, Bb, Bc, k9, aes int32
	var aet, aeu, aev, cq, Bd, aew, aex, aey, aez, la, aeA, aeB, lb, Be, lc, Bf int32
	var Bg, ld, aeC, aeD, aeE, Bh, Bi, aeF, aeG, Bj, le, lf, Bk, Bl, Bm, lg int32
	var aeH, aeI, aeJ, aeK, cr, Bn, aeL, aeM, aeN, aeO, lh, aeP, aeQ, li, Bo, lj int32
	var Bp, Bq, lk, aeR, aeS, aeT, Br, Bs, aeU, aeV, Bt, ll, lm, Bu, Bv, Bw int32
	var ln, aeW, aeX, aeY, aeZ, cs, Bx, ae0, ae1, ae2, ae3, lo, ae4, ae5, lp, By int32
	var lq, Bz, BA, lr, ae6, ae7, ae8, BB, BC, ae9, afa, BD, ls, lt, BE, BF int32
	var BG, lu, afb, afc, afd, afe, ct, BH, aff, afg, afh, afi, lv, afj, afk, lw int32
	var BI, lx, BJ, BK, ly, afl, afm, afn, BL, BM, afo, afp, BN, lz, lA, BO int32
	var BP, BQ, cu, afq, afr, afs, aft, lB, lC, afu, lD, afv, afw, afx, BR, BS int32
	var afy, afz, BT, lE, lF, BU, BV, BW, lG, afA, afB, afC, afD, cv, BX, afE int32
	var afF, afG, afH, lH, afI, afJ, lI, BY, lJ, BZ, B0, lK, afK, afL, afM, B1 int32
	var B2, afN, afO, B3, lL, lM, B4, B5, B6, lN, afP, afQ, afR, afS, cw, B7 int32
	var afT, afU, afV, afW, lO, afX, afY, lP, B8, lQ, B9, Ca, lR, afZ, af0, af1 int32
	var Cb, Cc, af2, af3, Cd, lS, lT, Ce, Cf, Cg, lU, af4, af5, af6, af7, cx int32
	var Ch, af8, af9, aga, agb, lV, agc, agd, lW, Ci, lX, Cj, Ck, lY, age, agf int32
	var agg, Cl, Cm, agh, agi, Cn, lZ, l1, Co, Cp, Cq, l2, agj, agk, agl, agm int32
	var cy, Cr, agn, ago, agp, agq, l3, agr, ags, l4, Cs, l5, Ct, Cu, l6, agt int32
	var agu, agv, Cv, Cw, agw, agx, Cx, l7, l8, Cy, Cz, eQ, agy, agz, cz, l9 int32
	var agA, CA, agB, CB, agC, agD, ma, mb, CC, CD, agE, agF, agG, CE, mc, CF int32
	var CG, cA, md, eR, agH, agI, agJ, agK, cB, CH, agL, agM, agN, agO, me, agP int32
	var agQ, mf, CI, mg, CJ, CK, mh, agR, agS, agT, CL, CM, agU, agV, CN, mi int32
	var CO, CP, agW, agX, mj, CQ, agY, agZ, CR, CS, mk, CT, CU, eS, ml, eT int32
	var ag0, ag1, ag2, ag3, cC, CV, ag4, ag5, ag6, ag7, mm, ag8, ag9, mn, CW, mo int32
	var CX, CY, mp, aha, ahb, ahc, CZ, C0, ahd, ahe, C1, mq, C2, C3, C4, ahf int32
	var ahg, ahh, ahi, mr, C5, ahj, eU, C6, ahk, ahl, ahm, ahn, ms, C7, C8, C9 int32
	var mt, Da, Db, Dc, cD, aho, ahp, ahq, ahr, mu, ahs, aht, Dd, mv, De, ahu int32
	var Df, Dg, Dh, ahv, ahw, ahx, mw, Di, Dj, mx, ahy, ahz, my, mz, Dk, Dl int32
	var mA, mB, Dm, Dn, eV, Do, ahA, Dp, Dq, mC, mD, Dr, Ds, mE, ahB, mF int32
	var mG, mH, eW, ahC, Dt, ahD, ahE, c, ahF, mI, Du, ahG, ahH, ahI, eX, Dv int32
	var Dw, ahJ, ahK, Dx, Dy, Dz, ahL, ahM, DA, mJ, j, cE, ahN, ahO, ahP, ahQ int32
	var mK, ahR, DB, ahS, ahT, ahU, ahV, mL, DC, DD, eY, cF, ahW, ahX, ahY, ahZ int32
	var bb, ah0, mM, ah1, ah2, DE, DF, DG, ah3, eZ, ah4, ah5, ah6, DH, ah7, ah8 int32
	var DI, DJ, mN, DK, DL, mO, mP, DM, ah9, aia, aib, aic, mQ, cG, aid, aie int32
	var aif, aig, U, aih, mR, DN, mS, DO, DP, aii, aij, aik, DQ, ail, aim, DR int32
	var DS, DT, DU, cH, ain, aio, aip, aiq, an, air, ais, ait, aiu, DV, aiv, aiw int32
	var DW, DX, DY, V, DZ, aix, aiy, aiz, aiA, cI, D0, aiB, aiC, aiD, aiE, mT int32
	var aiF, aiG, cJ, aiH, aiI, aiJ, D1, D2, aiK, aiL, D3, D4, mU, D5, D6, mV int32
	var mW, D7, aiM, aiN, aiO, aiP, mX, cK, aiQ, aiR, aiS, aiT, W, aiU, mY, D8 int32
	var mZ, D9, Ea, aiV, aiW, aiX, Eb, aiY, aiZ, Ec, Ed, Ee, X, Ef, ai0, ai1 int32
	var ai2, ai3, cL, Eg, ai4, ai5, ai6, ai7, m0, ai8, ai9, cM, aja, ajb, ajc, Eh int32
	var Ei, ajd, aje, Ej, Ek, m1, El, Em, e0, cN, ajf, ajg, ajh, aji, m2, ajj int32
	var ajk, ajl, ajm, En, Eo, ajn, ajo, Ep, Eq, m3, Er, Es, e1, cO, ajp, ajq int32
	var ajr, ajs, m4, ajt, aju, ajv, ajw, Et, Eu, ajx, ajy, Ev, Ew, m5, Ex, Ey int32
	var e2, cP, ajz, ajA, ajB, ajC, m6, ajD, ajE, ajF, ajG, Ez, EA, ajH, ajI, EB int32
	var EC, m7, ED, EE, e3, cQ, ajJ, ajK, ajL, ajM, m8, ajN, ajO, ajP, ajQ, EF int32
	var EG, ajR, ajS, EH, EI, m9, EJ, EK, e4, cR, ajT, ajU, ajV, ajW, na, ajX int32
	var ajY, ajZ, aj0, EL, EM, aj1, aj2, EN, EO, nb, EP, EQ, e5, cS, aj3, aj4 int32
	var aj5, aj6, nc, aj7, aj8, aj9, aka, ER, ES, akb, akc, ET, EU, nd, EV, EW int32
	var e6, cT, akd, ake, akf, akg, ne, akh, aki, akj, akk, EX, EY, akl, akm, EZ int32
	var E0, nf, E1, E2, e7, cU, akn, ako, akp, akq, ng, akr, aks, akt, aku, E3 int32
	var E4, akv, akw, E5, E6, nh, E7, E8, e8, cV, akx, aky, akz, akA, ni, akB int32
	var akC, akD, nj, E9, akE, akF, akG, Fa, Fb, akH, akI, Fc, Fd, nk, Fe, Ff int32
	var e9, cW, akJ, akK, akL, akM, nl, akN, akO, akP, akQ, Fg, Fh, akR, akS, Fi int32
	var Fj, nm, Fk, Fl, fa, cX, akT, akU, akV, akW, nn, akX, akY, akZ, no, Fm int32
	var ak0, ak1, ak2, Fn, Fo, ak3, ak4, Fp, Fq, np, Fr, Fs, fb, cY, ak5, ak6 int32
	var ak7, ak8, nq, ak9, ala, alb, alc, Ft, Fu, ald, ale, Fv, Fw, nr, Fx, Fy int32
	var fc, cZ, alf, alg, alh, ali, ns, alj, alk, all, nt, Fz, alm, aln, alo, FA int32
	var FB, alp, alq, FC, FD, nu, FE, FF, nv, alr, als, ao, alt, FG, alu, FH int32
	var alv, alw, bc, FI, FJ, FK, alx, aly, FL, FM, FN, alz, fd, alA, alB, alC int32
	var FO, alD, alE, FP, nw, FQ, FR, FS, alF, alG, ap, alH, FT, alI, FU, alJ int32
	var alK, bd, FV, FW, FX, alL, alM, FY, FZ, F0, alN, fe, alO, alP, alQ, F1 int32
	var alR, alS, F2, nx, F3, F4, ny, c0, alT, alU, alV, alW, nz, alX, alY, alZ int32
	var al0, F5, F6, al1, al2, F7, nA, F8, F9, nB, c1, al3, al4, al5, al6, nC int32
	var al7, al8, al9, ama, Ga, Gb, amb, amc, Gc, nD, Gd, Ge, nE, c2, amd, ame int32
	var amf, amg, nF, amh, ami, amj, amk, Gf, Gg, aml, amm, Gh, nG, Gi, Gj, Gk int32
	var nH, amn, amo, amp, amq, amr, ams, amt, amu, amv, c3, Gl, amw, amx, amy, amz int32
	var Y, amA, nI, Gm, nJ, Gn, Go, amB, amC, amD, Gp, amE, amF, Gq, Gr, Gs int32
	var Z, Gt, amG, amH, amI, amJ, amK, amL, amM, amN, c4, Gu, amO, amP, amQ, amR int32
	var nK, amS, amT, c5, amU, amV, amW, Gv, Gw, amX, amY, Gx, nL, Gy, Gz, nM int32
	var c6, amZ, am0, am1, am2, nN, am3, am4, am5, nO, GA, am6, am7, am8, GB, GC int32
	var am9, ana, GD, nP, GE, GF, nQ, c7, anb, anc, and, ane, nR, anf, ang, anh int32
	var ani, GG, GH, anj, ank, GI, nS, GJ, GK, GL, c8, anl, anm, ann, ano, nT int32
	var anp, anq, aS, nU, GM, GN, anr, ans, ant, GO, anu, anv, GP, GQ, GR, c9 int32
	var anw, anx, anz, anA, aa, anB, anC, nV, GS, anD, anE, anF, GT, anG, anH, GU int32
	var GV, GW, anI, anJ, Q, anK, anL, anM, anN, GX, GY, GZ, G2, J, anO, anP int32
	var anQ, anR, da, G4, anS, anT, anU, anV, nW, anW, anX, db, anY, anZ, an0, G9 int32
	var Ha, an1, an2, Hb, nX, Hc, Hd, an3, an4, an5, an6, dc, He, an7, an8, an9 int32
	var aoa, ab, aob, nY, Hf, nZ, Hg, Hh, aoc, aod, aoe, Hi, aof, aog, Hj, Hk int32
	var Hl, aoh, aoi, R, aoj, aok, aol, aom, Hm, Hn, Ho, Hp, K, aon, aoo, aop int32
	var aoq, dd, Hq, aor, aos, aot, aou, n0, aov, aow, de, aox, aoy, aoz, Hr, Hs int32
	var aoA, aoB, Ht, Hu, n1, Hv, Hw, aoC, aoD, aoE, aoF, df, Hx, aoG, aoH, aoI int32
	var aoJ, ac, aoK, n2, Hy, n3, Hz, HA, aoL, aoM, aoN, HB, aoO, aoP, HC, HD int32
	var HE, aoQ, aoR, be, aoS, aoT, HF, HG, HH, n4, HI, HJ, HK, HL, aoU, aq int32
	var aoV, aoW, aoX, aoY, HM, aoZ, ao0, HN, HO, HP, HQ, ao1, ar, ao2, ao3, ao4 int32
	var ao5, HR, ao6, ao7, HS, HT, HU, HV, dg, ao8, ao9, apa, apb, ad, apc, apd int32
	var n5, HW, ape, apf, apg, HX, aph, api, HY, HZ, H0, as, H1, apj, apk, apl int32
	var apm, dh, H2, apn, apo, app, apq, n6, apr, aps, H3, n7, H4, apt, H5, di int32
	var apu, apv, apw, H6, H7, apx, apy, H8, n8, H9, Ia, Ib, n9, apz, apA, apB int32
	var apC, dj, Ic, apD, apE, apF, apG, ae, apH, oa, Id, ob, Ie, If, apI, apJ int32
	var apK, Ig, apL, apM, Ih, Ii, Ij, dk, apN, apO, apP, apQ, at, apR, apS, apT int32
	var apU, Ik, apV, apW, Il, Im, In, dl, apX, apY, apZ, ap0, af, ap1, ap2, oc int32
	var Io, ap3, ap4, ap5, Ip, ap6, ap7, Iq, Ir, Is, dm, ap8, ap9, aqa, aqb, au int32
	var aqc, aqd, aqe, aqf, It, aqg, aqh, Iu, Iv, Iw, dn, aqi, aqj, aqk, aql, av int32
	var aqm, aqn, aqo, aqp, Ix, aqq, aqr, Iy, Iz, IA, do, aqs, aqt, aqu, aqv, aw int32
	var aqw, aqx, aqy, aqz, IB, aqA, aqB, IC, ID, IE, dp, aqC, aqD, aqE, aqF, ax int32
	var aqG, aqH, aqI, aqJ, IF, aqK, aqL, IG, IH, II, dq, aqM, aqN, aqO, aqP, ay int32
	var aqQ, aqR, aqS, aqT, IJ, aqU, aqV, IK, IL, IM, dr, aqW, aqX, aqY, aqZ, az int32
	var aq0, aq1, aq2, aq3, IN, aq4, aq5, IO, IP, IQ, ds, aq6, aq7, aq8, aq9, ag int32
	var ara, arb, od, IR, arc, ard, are, IS, arf, arg, IT, IU, IV, dt, arh, ari int32
	var arj, ark, ah, arl, arm, oe, IW, arn, aro, arp, IX, arq, arr, IY, IZ, I0 int32
	var ff, ars, art, S, aru, arv, arw, arx, I1, I2, I3, I4, ary, arz, I5, arA int32
	var arB, I6, aT, arC, arD, arE, I7, arF, arG, I8, I9, Ja, du, arH, arI, arJ int32
	var arK, ai, arL, arM, of, Jb, arN, arO, arP, Jc, arQ, arR, Jd, Je, Jf, arS int32
	var arT, aA, arU, Jg, arV, Jh, arW, arX, og, Ji, Jj, arY, arZ, ar0, Jk, Jl int32
	var oh, Jm, Jn, Jo, oi, Jp, Jq, Jr, Js, Jt, ar1, oj, ar2, ar3, ar4, ok int32
	var Ju, ar5, ar6, ar7, Jv, Jw, ar8, ar9, Jx, ol, Jy, Jz, JA, JB, asa, om int32
	var asb, asc, asd, on, JC, ase, asf, asg, JD, JE, ash, asi, JF, oo, JG, JH int32
	var JI, op, dv, asj, ask, asl, asm, oq, asn, aso, asp, asq, JJ, JK, asr, ass int32
	var JL, or, JM, JN, os, dw, ast, asu, asv, asw, ot, asx, asy, asz, asA, JO int32
	var JP, asB, asC, JQ, ou, JR, JS, JT, asD, asE, ov, asF, asG, JU, ow, JV int32
	var JW, JX, ox, JY, JZ, J0, J1, J2, asH, oy, asI, asJ, asK, oz, J3, asL int32
	var asM, asN, J4, J5, asO, asP, J6, oA, J7, J8, J9, Ka, asQ, oB, asR, asS int32
	var asT, oC, Kb, asU, asV, asW, Kc, Kd, asX, asY, Ke, oD, Kf, Kg, Kh, Ki int32
	var asZ, as0, oE, as1, as2, Kj, oF, Kk, Kl, Km, oG, Kn, Ko, Kp, Kq, Kr int32
	var as3, oH, as4, as5, as6, as7, Ks, Kt, as8, as9, Ku, oI, Kv, Kw, Kx, Ky int32
	var ata, oJ, atb, atc, atd, ate, Kz, KA, atf, atg, KB, oK, KC, KD, KE, oL int32
	var dx, ath, ati, atj, atk, oM, atl, atm, atn, ato, KF, KG, atp, atq, KH, oN int32
	var KI, KJ, KK, dy, atr, ats, att, atu, oO, atv, atw, aU, oP, KL, KM, atx int32
	var aty, atz, KN, atA, atB, KO, KP, KQ, dz, atC, atD, atE, atF, aB, atG, atH int32
	var atI, atJ, KR, atK, atL, KS, KT, KU, dA, atM, atN, atO, atP, aV, atQ, KV int32
	var KW, KX, atR, atS, atT, KY, KZ, atU, atV, K0, oQ, K1, K2, K3, atW, atX int32
	var atY, atZ, oR, at0, K4, at1, at2, at3, at4, oS, K5, K6, K7, K8, oT, K9 int32
	var La, Lb, oU, Lc, Ld, at5, at6, Le, at7, at8, oV, at9, Lf, Lg, x, oW int32
	var Lh, Li, oX, Lj, Lk, Ll, aua, Lm, Ln, oY, Lo, Lp, Lq, aub, oZ, o0 int32
	var auc, Lr, aud, aue, o1, aW, fg, auf, aug, auh, Ls, Lt, o2, aui, auj, Lu int32
	var Lv, Lw, auk, aul, Lx, fh, aum, aun, aC, auo, Ly, aup, Lz, auq, aur, aX int32
	var LA, LB, aus, aut, LC, LD, LE, dB, auu, auv, auw, aux, aY, o3, auy, auz int32
	var auA, auB, auC, LF, LG, LH, auD, auE, auF, auG, auH, aZ, auI, LI, auJ, auK int32
	var auL, LJ, LK, LL, o4, LM, LN, o5, LO, LP, o6, LQ, LR, LS, auM, auN int32
	var LT, auO, auP, o7, auQ, LU, LV, LW, o8, LX, LY, o9, LZ, L0, fi, L3 int32
	var auR, L4, L6, pa, Ma, Mb, Mc, auS, pb, pc, bf, fj, auT, Md, auU, auV int32
	var q, B, C, auW, pd, auX, auY, auZ, fk, Me, Mf, au0, au1, Mg, Mh, Mi int32
	var au2, au3, Mj, fl, au4, au5, dC, au6, Mk, au7, Ml, au8, au9, a0, pe, Mm int32
	var Mn, Mo, ava, avb, Mp, Mq, Mr, dD, avc, avd, ave, avf, a1, Ms, avg, avh int32
	var avi, avj, Mt, Mu, avk, avl, avm, avn, a2, bg, bh, bi, Mv, avo, Mw, avp int32
	var avq, avr, Mx, My, Mz, MA, pf, MB, MC, MD, pg, ME, MF, MG, ph, MH int32
	var MI, avs, avt, avu, pi, MJ, MK, pj, pk, pl, ML, MM, MN, MO, MP, MQ int32
	var MR, MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1, M2, M3, M4, M5, M6 int32
	var M7, M8, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm int32
	var Nn, No, Np, Nq, Nr, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC int32
	var ND, NE, NF, NG, NH, NI, NJ, pm, pn, po, pp, pq, NK, pr, ps, pt int32
	var pu, pv, pw, px, py, pz, NL, NM, NN, NO, NP, NQ, pA, pB, NR, NS int32
	var pC, pD, pE, NT, dE, dF, dG, NU, bj, bk, NV, NW, NX, r, s, t int32
	var NY, NZ, N0, N1, N2, N3, N4, l, n, o, pF, pG, pH, N5, aD, aE int32
	var N6, N7, N8, N9, bl, bm, pI, pJ, pK, pL, u, pM, pN, Oa, avv, avw int32
	var avx, pO, Ob, Oc, Od, y, z, a3, a4, a5, Oe, L, aj, ak, pP, e int32
	var f, g, h, i, fm, Of, Og, D, E, F, G, H, fn, Oh, Oi, aF int32
	var dH, aG, aH, dI, fo, Oj, Ok, Ol, Om, On, Oo, Op, Oq, avy, Or, avz int32
	var avA, pQ, Os, fp, avB, Ot, Ou, avC, avD, avE, avF, avG, avH, Ov, pR int32
	var avI, avJ, avK, avL, avM, avN, avO, avP, avQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = OF, R6, Sr, SB, SL, SV, S5, Tw, TF, TP, TZ, Ua, Uk, Uu, UE, UO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = UY, Ve, Vo, Vy, VO, VY, V8, Wi, Ws, WU, W5, Xf, Xp, XA, XL, XV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Yb, Yr, YH, YX, Zd, Zt, ZJ, ZZ, aaf, aap, aaz, aaJ, aaZ, abf, abz, abK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abU, ab4, aci, acx, acH, adn, adS, aea, aem, aeA, aeP, ae4, afj, afu, afI, afX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = agc, agr, agP, ag8, ahj, ahs, ahR, ah0, aih, air, aiF, aiU, ai8, ajj, ajt, ajD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ajN, ajX, aj7, akh, akr, akB, akN, akX, ak9, alj, alX, al7, amh, amA, amS, am3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = anf, anp, anB, anW, aob, aov, aoK, aoV, ao2, apc, apr, apH, apR, ap1, aqc, aqm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aqw, aqG, aqQ, aq0, ara, arl, arL, ar2, asb, asn, asx, asI, asR, as4, atb, atl
	_, _, _, _, _, _, _, _ = atv, atG, atQ, at0, auy, auI, avg, avo
	aI = 0
	Ow = m.G0
	b = Ow - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	Ox = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[0])))
	if pS == aI {
		goto gf
	}
	if pS == l0 {
		pR = aI
		goto aC
	}
	Oy = m.G1
	Oz = m.G6
	OA = *(*int32)(unsafe.Add(a, uint32(Oz)))
	m.Env.PyErr_SetString(m, OA, Oy+124299)
	a = m.M
	pR = -1
aC:
	m.G0 = b + 272
	return pR
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	pT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pT {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = pT + 1
gg:
	pU = m.G1
	*(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[0]))) = l0
	dJ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[1]))) = dJ
	al = 1
	if dJ == 0 {
		L = al
		goto g
	}
	pV = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < pV {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = pV + 1
gh:
	pW = m.G1
	pX = m.Env.PyImport_AddModuleRef(m, pW+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[2]))) = pX
	if pX == 0 {
		L = al
		goto g
	}
	pY = m.G1
	pZ = m.Env.PyImport_AddModuleRef(m, pY+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[3]))) = pZ
	if pZ == 0 {
		L = al
		goto g
	}
	p0 = 0
	fq = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[0])))
	OC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[2])))
	OD = m.Env.PyObject_SetAttrString(m, OB, fq+95811, OC)
	a = m.M
	if OD < p0 {
		aj = p0
		ak = al
		goto h
	}
	OE = m.G7
	fr = *(*int32)(unsafe.Add(a, uint32(OE)))
	if fr&-65536 == 51314688 {
		goto aD
	}
	p1 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(fr) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(fr)>>(uint(p1)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	fs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs + 74151
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fs + 54375
	p2 = b + 64
	OF = m.Env.PyOS_snprintf(m, p2, int32(200), fs+72655, b+p1)
	a = m.M
	ft = 0
	OG = m.Env.PyErr_WarnEx(m, ft, p2, int32(1))
	a = m.M
	if ft <= OG {
		goto aD
	}
	fu = 0
	e = ft
	f = 1
	g = fu
	h = fu
	i = fu
a:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fm == 0 {
		D = e
		E = f
		F = g
		G = h
		H = i
		goto i
	}
	Of = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Of {
		D = e
		E = f
		F = g
		G = h
		H = i
		goto i
	}
	Og = Of + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = Og
	if Og != 0 {
		D = e
		E = f
		F = g
		G = h
		H = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	D = e
	E = f
	F = g
	G = h
	H = i
i:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fn == 0 {
		aF = D
		dH = E
		aG = F
		aH = G
		dI = H
		goto r
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Oh {
		aF = D
		dH = E
		aG = F
		aH = G
		dI = H
		goto r
	}
	Oi = Oh + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Oi
	if Oi != 0 {
		aF = D
		dH = E
		aG = F
		aH = G
		dI = H
		goto r
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
	aF = D
	dH = E
	aG = F
	aH = G
	dI = H
r:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fo == 0 {
		goto A
	}
	Oj = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < Oj {
		goto A
	}
	Ok = Oj + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Ok
	if Ok != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	Ol = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Ol {
		goto B
	}
	Om = Ol + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = Om
	if Om != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	if aG == 0 {
		goto C
	}
	On = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < On {
		goto C
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Oo
	if Oo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	if aH == 0 {
		goto D
	}
	Op = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Op {
		goto D
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Oq
	if Oq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
D:
	avy = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(avy)+uint32(_consts[0])))
	if Or == 0 {
		goto gi
	}
	avz = m.G1
	avA = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[1])))
	if dI^1|base.B2i32(avA == 0) != 0 {
		fp = Or
		goto gj
	}
	pQ = m.G1
	Fn3457(m, pQ+74146, dH, pQ+4472)
	a = m.M
	Os = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[0])))
	if Os == 0 {
		goto j
	}
	fp = Os
gj:
	avB = m.G1
	*(*int32)(unsafe.Add(a, uint32(avB)+uint32(_consts[0]))) = 0
	Ot = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < Ot {
		goto j
	}
	Ou = Ot + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = Ou
	if Ou != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
j:
	avG = m.G1
	avH = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[0])))
	if avH != 0 {
		goto gk
	}
	Ov = -1
gl:
	pR = Ov
	goto aC
h:
	pP = 0
	e = aj
	f = ak
	g = pP
	h = pP
	i = pP
	goto a
g:
	aj = 0
	ak = L
	goto h
aD:
	fv = 0
	OH = m.G1
	p3 = m.Env.PyTuple_New(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[4]))) = p3
	if p3 == fv {
		aj = fv
		ak = al
		goto h
	}
	fw = 0
	p4 = m.G1
	p5 = m.Env.PyBytes_FromStringAndSize(m, p4+125320, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[5]))) = p5
	if p5 == fw {
		aj = fw
		ak = al
		goto h
	}
	fx = 0
	p6 = m.G1
	p7 = m.Env.PyUnicode_FromStringAndSize(m, p6+125320, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[6]))) = p7
	if p7 == fx {
		aj = fx
		ak = al
		goto h
	}
	fy = 0
	A = m.Env.PyBytes_FromStringAndSize(m, fy, int32(14889))
	a = m.M
	if A == fy {
		aj = fy
		ak = al
		goto h
	}
	bn = A + 16
	p8 = 0
	p9 = p8
	fz = p8
gm:
	OI = m.G1
	OJ = int32(*(*uint8)(unsafe.Add(a, uint32(OI+279728+fz))))
	a6 = p9
	dK = OJ | 65280
	aJ = fz + 1
gn:
	if dK&1 == 0 {
		goto gp
	}
	OK = m.G1
	OL = int32(*(*uint8)(unsafe.Add(a, uint32(OK+279728+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(bn+a6))) = uint8(OL)
	qa = 1
	dM = a6 + qa
	dN = aJ + qa
gq:
	if 14889 <= uint32(dM) {
		goto gr
	}
	if dK&512 == 0 {
		p9 = dM
		fz = dN
		goto gm
	}
	a6 = dM
	dK = int32(uint32(dK) >> 1)
	aJ = dN
	goto gn
gr:
	if dN != 9165 {
		goto gs
	}
	fE = 0
	fF = fE
	dO = fE
	fG = fE
gt:
	OP = m.G1
	OQ = int32(*(*uint16)(unsafe.Add(a, uint32(OP+276976+dO))))
	qe = OQ & 511
	qf = 0
	dP = m.Env.PyUnicode_DecodeUTF8(m, bn+fF, qe, qf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dP
	if dP == qf {
		dQ = dP
		goto aE
	}
	if uint32(fG) < 62 {
		dQ = dP
		goto aE
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	OR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dQ = OR
aE:
	if dQ != 0 {
		goto gu
	}
	qg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qg {
		goto aF
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qh
	if qh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	aj = 0
	ak = 1
	goto h
gp:
	qb = aJ + 2
	OM = m.G1
	qc = OM + 279728 + aJ
	qd = int32(*(*int8)(unsafe.Add(a, uint32(qc))))
	fA = qd & 255
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(qc+1))))
	if qd <= -1 {
		goto gv
	}
	fB = qb
	dL = bo
	fC = fA
aG:
	fD = dL + 3
	if fD == 0 {
		goto gw
	}
	base.MemoryCopy(m, bn+a6, bn+(a6-(fC+dL))+-3, fD)
gw:
	dM = fD + a6
	dN = fB
	goto gq
gv:
	if !(base.I32_extend8_s(bo) < 0) {
		fB = qb
		dL = bo & 31
		fC = bo<<2&384 + fA
		goto aG
	}
	ON = m.G1
	OO = int32(*(*uint8)(unsafe.Add(a, uint32(ON+279728+aJ+2))))
	fB = aJ + 3
	dL = OO
	fC = bo<<7&16256 + fA
	goto aG
l:
	Oe = 0
	e = a3
	f = a4
	g = Oe
	h = Oe
	i = a5
	goto a
e:
	a3 = 0
	a4 = y
	a5 = z
	goto l
aH:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aj = 0
	ak = Od
	goto h
gs:
	avv = m.G1
	avw = m.G6
	avx = *(*int32)(unsafe.Add(a, uint32(avw)))
	m.Env.PyErr_SetString(m, avx, avv+71636)
	a = m.M
	pO = 1
	Ob = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Ob {
		y = pO
		z = 0
		goto e
	}
	Oc = Ob + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Oc
	if Oc != 0 {
		y = pO
		z = 0
		goto e
	}
	Od = pO
	goto aH
gx:
	fH = qi
	dR = -480
gy:
	qk = m.G1
	OT = int32(*(*uint16)(unsafe.Add(a, uint32(qk+279248+dR+480))))
	ql = OT & 511
	qm = m.Env.PyBytes_FromStringAndSize(m, bn+fH, ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qk+977316+dR+3540))) = qm
	if qm != 0 {
		goto gz
	}
	fI = 1
	qn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qn {
		y = fI
		z = 0
		goto e
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qo
	if qo != 0 {
		y = fI
		z = 0
		goto e
	}
	Od = fI
	goto aH
gu:
	OS = m.G1
	*(*int32)(unsafe.Add(a, uint32(OS+977316+dO+788))) = dQ
	qi = fF + qe
	qj = fG + 1
	if qj != 568 {
		fF = qi
		dO = dO + 4
		fG = qj
		goto gt
	}
	goto gx
gA:
	qq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qq {
		goto aI
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qr
	if qr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	fJ = 788
gB:
	fK = 1
	OU = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(OU+977316+fJ)))
	OW = m.Env.PyObject_Hash(m, OV)
	a = m.M
	if OW == -1 {
		L = fK
		goto g
	}
	qs = fJ + 4
	if qs != 3540 {
		fJ = qs
		goto gB
	}
	fL = 0
	OX = m.G1
	qt = m.Env.PyLong_FromLong(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[7]))) = qt
	if qt == fL {
		aj = fL
		ak = fK
		goto h
	}
	OY = m.G1
	qu = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[8]))) = qu
	if qu == 0 {
		L = fK
		goto g
	}
	aK = 1
	OZ = m.G1
	qv = m.Env.PyLong_FromLong(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[9]))) = qv
	if qv == 0 {
		L = aK
		goto g
	}
	O0 = m.G1
	qw = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[10]))) = qw
	if qw == 0 {
		L = aK
		goto g
	}
	O1 = m.G1
	qx = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[11]))) = qx
	if qx == 0 {
		L = aK
		goto g
	}
	O2 = m.G1
	qy = m.Env.PyLong_FromLong(m, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[12]))) = qy
	if qy == 0 {
		L = aK
		goto g
	}
	O3 = m.G1
	qz = m.Env.PyLong_FromLong(m, int32(438))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[13]))) = qz
	if qz == 0 {
		L = aK
		goto g
	}
	O4 = m.G1
	qA = m.Env.PyLong_FromLong(m, int32(511))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[14]))) = qA
	if qA == 0 {
		L = aK
		goto g
	}
	fM = 0
	O5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if O5 != 0 {
		u = fM
		goto c
	}
	O6 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = O6
	qB = 1
	bp = m.Env.PyTuple_Pack(m, qB, b)
	a = m.M
	if bp == 0 {
		goto gC
	}
	qC = m.G1
	qD = Fn3440(m, 0, qC+820432, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[15]))) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qE {
		qG = qD
		goto gD
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qF
	if qF != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
gE:
	O7 = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[15])))
	qG = O8
gD:
	if qG != 0 {
		goto gF
	}
gC:
	O9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if O9 != 0 {
		pM = fM
		pN = qB
		goto aJ
	}
gF:
	Pa = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pa != 0 {
		u = fM
		goto c
	}
	fN = m.G1
	qH = 0
	Pb = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[15])))
	qI = Fn3440(m, Pb, fN+820520, qH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[16]))) = qI
	if qI != 0 {
		goto gG
	}
	Pc = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pc != 0 {
		u = qH
		goto c
	}
gG:
	Pd = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[17])))
	if Pe == 0 {
		goto gH
	}
	qJ = 0
	fO = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[0])))
	Pg = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[18])))
	Ph = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[19])))
	Pi = m.Env.PyObject_SetAttr(m, Pf, Pg, Ph)
	a = m.M
	if Pi < qJ {
		u = qJ
		goto c
	}
gH:
	fP = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fP != 0 {
		goto gI
	}
	pM = 0
	pN = 1
aJ:
	Oa = 0
	e = pM
	f = pN
	g = Oa
	h = Oa
	i = 1
	goto a
gz:
	qp = dR + 4
	if qp != 0 {
		fH = fH + ql
		dR = qp
		goto gy
	}
	goto gA
c:
	pM = u
	pN = 1
	goto aJ
gI:
	Pj = m.G1
	Pk = m.Env.PyDict_GetItemString(m, fP, Pj+74151)
	a = m.M
	if Pk != 0 {
		goto gJ
	}
	qK = 0
	qL = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[0])))
	Pm = m.Env.PyDict_SetItemString(m, fP, qL+74151, Pl)
	a = m.M
	if Pm < qK {
		u = qK
		goto c
	}
gJ:
	qM = 0
	Pn = Fn3441(m)
	a = m.M
	if Pn < qM {
		u = qM
		goto c
	}
	qN = 0
	Po = Fn3442(m)
	a = m.M
	if Po < qN {
		u = qN
		goto c
	}
	qO = 0
	Pp = Fn3443(m)
	a = m.M
	if Pp < qO {
		u = qO
		goto c
	}
	qP = 0
	Pq = Fn3444(m)
	a = m.M
	if Pq < qP {
		u = qP
		goto c
	}
	qQ = 0
	Pr = Fn3445(m)
	a = m.M
	if Pr < qQ {
		u = qQ
		goto c
	}
	qR = 0
	Ps = Fn3446(m)
	a = m.M
	if Ps < qR {
		u = qR
		goto c
	}
	qS = 0
	Pt = Fn3447(m)
	a = m.M
	if Pt < qS {
		u = qS
		goto c
	}
	qT = 0
	Pu = Fn3448(m)
	a = m.M
	if Pu < qT {
		u = qT
		goto c
	}
	qU = 0
	Pv = Fn3449(m)
	a = m.M
	if Pv < qU {
		u = qU
		goto c
	}
	qV = 0
	Pw = Fn3450(m)
	a = m.M
	if Pw < qV {
		u = qV
		goto c
	}
	qW = 0
	N = 1
	Px = Fn3451(m)
	a = m.M
	if !(qW <= Px) {
		qX = 0
		e = qW
		f = 1
		g = qX
		h = qX
		i = N
		goto a
	}
	Py = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[20])))
	fQ = 0
	dS = Fn3452(m, Pz, fQ, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dS
	if dS == fQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	qY = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[1])))
	PB = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[20])))
	PC = m.Env.PyDict_SetItem(m, PA, PB, dS)
	a = m.M
	if PC < 0 {
		goto aK
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qZ = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < qZ {
		goto aL
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = q0
	if q0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
aL:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[21])))
	dU = Fn3452(m, PE, dT, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dU
	if dU == dT {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dU
	q1 = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[1])))
	PG = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[21])))
	PH = m.Env.PyDict_SetItem(m, PF, PG, dU)
	a = m.M
	if PH < 0 {
		goto aM
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < q2 {
		goto aN
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = q3
	if q3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
aN:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dV
	PI = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[22])))
	dW = Fn3452(m, PJ, dV, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dW
	if dW == dV {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dW
	q4 = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[1])))
	PL = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[22])))
	PM = m.Env.PyDict_SetItem(m, PK, PL, dW)
	a = m.M
	if PM < 0 {
		goto aO
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q5 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < q5 {
		goto aP
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = q6
	if q6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
aP:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fU
	PN = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[23])))
	dX = Fn3452(m, PO, fU, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dX
	if dX != 0 {
		goto gK
	}
	fV = 0
	e = fV
	f = 11
	g = fV
	h = fV
	i = N
	goto a
aK:
	pL = 0
	e = pL
	f = 8
	g = pL
	h = pL
	i = N
	goto a
aM:
	pK = 0
	e = pK
	f = 9
	g = pK
	h = pK
	i = N
	goto a
aO:
	pJ = 0
	e = pJ
	f = 10
	g = pJ
	h = pJ
	i = N
	goto a
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dX
	q7 = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[1])))
	PQ = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[23])))
	PR = m.Env.PyDict_SetItem(m, PP, PQ, dX)
	a = m.M
	if !(0 <= PR) {
		fW = 0
		e = fW
		f = 11
		g = fW
		h = fW
		i = N
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q8 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < q8 {
		goto aQ
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = q9
	if q9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
aQ:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fY
	PS = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[24])))
	dY = Fn3452(m, PT, fY, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dY
	if dY == 0 {
		fZ = 0
		e = fZ
		f = 12
		g = fZ
		h = fZ
		i = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dY
	ra = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[1])))
	PV = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[24])))
	PW = m.Env.PyDict_SetItem(m, PU, PV, dY)
	a = m.M
	if !(0 <= PW) {
		f0 = 0
		e = f0
		f = 12
		g = f0
		h = f0
		i = N
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rb = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < rb {
		goto aR
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = rc
	if rc != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
aR:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	PX = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[25])))
	d0 = Fn3452(m, PY, dZ, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d0
	rd = 13
	if d0 == dZ {
		y = rd
		z = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d0
	d1 = 0
	re = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[1])))
	P0 = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[25])))
	P1 = m.Env.PyDict_SetItem(m, PZ, P0, d0)
	a = m.M
	if P1 < d1 {
		e = d1
		f = rd
		g = d1
		h = d1
		i = N
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rf = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < rf {
		goto aS
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = rg
	if rg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
aS:
	rh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rh
	ri = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P2
	f3 = 1
	P3 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[27])))
	d2 = Fn3452(m, P3, b+64, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d2
	rj = 14
	if d2 == rh {
		y = rj
		z = f3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = 0
	P4 = Fn3453(m, d2)
	a = m.M
	if P4 < d3 {
		e = d3
		f = rj
		g = d3
		h = d3
		i = f3
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rk = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < rk {
		goto aT
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = rl
	if rl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
aT:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	rm = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P5
	aL = 1
	P6 = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[29])))
	d5 = Fn3452(m, P6, b+64, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d5
	f5 = 15
	if d5 == d4 {
		r = d4
		s = f5
		t = aL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d5
	P7 = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[28])))
	f6 = Fn3454(m, d5, rn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f6
	if f6 == 0 {
		a3 = d4
		a4 = f5
		a5 = aL
		goto l
	}
	P8 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[1])))
	Qa = m.Env.PyDict_SetItem(m, P9, rn, f6)
	a = m.M
	if Qa < 0 {
		bl = f5
		bm = aL
		goto m
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ro = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < ro {
		goto aU
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = rp
	if rp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rq = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < rq {
		goto aV
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = rr
	if rr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
aV:
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rs
	am = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qb
	Qc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Qc
	Qd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Qd
	Qe = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Qe
	Qf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Qf
	avI = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = avI
	Qg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Qg
	Qh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	f9 = Fn3452(m, Qh, b+64, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f9
	ga = 16
	if f9 == rs {
		y = ga
		z = aL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f9
	aM = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qi
	Qj = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Qj
	Qk = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Qk
	Ql = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ql
	Qm = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Qm
	avJ = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = avJ
	Qn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Qn
	gb = 0
gL:
	Qo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rt = *(*int32)(unsafe.Add(a, uint32(b+64+gb)))
	gc = Fn3454(m, Qo, rt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gc
	if gc == 0 {
		B = ga
		C = aL
		goto f
	}
	Qp = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[1])))
	Qr = m.Env.PyDict_SetItem(m, Qq, rt, gc)
	a = m.M
	if Qr < 0 {
		B = ga
		C = aL
		goto f
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ru = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < ru {
		goto aW
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = rv
	if rv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	rw = gb + 4
	if rw != 32 {
		gb = rw
		goto gL
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rx = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < rx {
		goto aX
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = ry
	if ry != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
aX:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6
	rz = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qs
	v = 1
	Qt = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[39])))
	d7 = Fn3452(m, Qt, b+64, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d7
	gf = 19
	if d7 == d6 {
		r = d6
		s = gf
		t = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d7
	Qu = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(Qu)+uint32(_consts[38])))
	gg = Fn3454(m, d7, rA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gg
	if gg == 0 {
		a3 = d6
		a4 = gf
		a5 = v
		goto l
	}
	Qv = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[1])))
	Qx = m.Env.PyDict_SetItem(m, Qw, rA, gg)
	a = m.M
	if Qx < 0 {
		bl = gf
		bm = v
		goto m
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rB = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < rB {
		goto aY
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = rC
	if rC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rD = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < rD {
		goto aZ
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = rE
	if rE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
aZ:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gj
	Qy = m.G1
	Qz = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[40])))
	d8 = Fn3452(m, Qz, gj, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d8
	if d8 != 0 {
		goto gM
	}
	gk = 0
	e = gk
	f = 20
	g = gk
	h = gk
	i = v
	goto a
m:
	pI = 0
	e = pI
	f = bl
	g = pI
	h = pI
	i = bm
	goto a
a0:
	N9 = 0
	D = N9
	E = N6
	F = N9
	G = N7
	H = N8
	goto i
k:
	N6 = aD
	N7 = aE
	N8 = 1
	goto a0
E:
	N5 = 0
	e = N5
	f = pF
	g = pG
	h = N5
	i = pH
	goto a
b:
	D = l
	E = n
	F = 0
	G = o
	H = 1
	goto i
a1:
	e = d
	f = 126
	g = N3
	h = 0
	i = N4
	goto a
a2:
	e = d
	f = 198
	g = N1
	h = 0
	i = N2
	goto a
a3:
	e = d
	f = 222
	g = NZ
	h = 0
	i = N0
	goto a
d:
	NY = 0
	e = r
	f = s
	g = NY
	h = NY
	i = t
	goto a
a4:
	e = d
	f = 284
	g = NW
	h = 0
	i = NX
	goto a
n:
	NV = 0
	D = d
	E = bj
	F = NV
	G = NV
	H = bk
	goto i
a5:
	bj = 344
	bk = 1
	goto n
a6:
	bj = 362
	bk = 1
	goto n
a7:
	bj = 375
	bk = 1
	goto n
a8:
	bj = 394
	bk = 1
	goto n
a9:
	bj = 445
	bk = 1
	goto n
ba:
	bj = 470
	bk = 1
	goto n
p:
	NU = 0
	e = NU
	f = dE
	g = NU
	h = dF
	i = dG
	goto a
F:
	NT = 0
	e = NT
	f = pC
	g = NT
	h = pD
	i = pE
	goto a
bb:
	NS = 0
	e = NS
	f = NR
	g = a9
	h = NS
	i = ck
	goto a
G:
	e = P
	f = pA
	g = 0
	h = pB
	i = eM
	goto a
bc:
	NQ = 0
	e = NN
	f = NO
	g = NQ
	h = NQ
	i = NP
	goto a
bd:
	e = NL
	f = 605
	g = 0
	h = NM
	i = cm
	goto a
H:
	NL = I
	NM = pz
	goto bd
I:
	py = 0
	e = py
	f = 634
	g = py
	h = py
	i = k
	goto a
J:
	px = 0
	e = px
	f = 655
	g = px
	h = px
	i = k
	goto a
K:
	pw = 0
	e = pw
	f = 672
	g = pw
	h = pw
	i = k
	goto a
L:
	pv = 0
	e = pv
	f = 691
	g = pv
	h = pv
	i = k
	goto a
M:
	pu = 0
	e = pu
	f = 725
	g = pu
	h = pu
	i = k
	goto a
N:
	pt = 0
	e = pt
	f = 729
	g = pt
	h = pt
	i = k
	goto a
O:
	ps = 0
	e = ps
	f = 734
	g = ps
	h = ps
	i = k
	goto a
P:
	pr = 0
	e = pr
	f = 738
	g = pr
	h = pr
	i = k
	goto a
be:
	aD = 820
	aE = NK
	goto k
Q:
	e = c
	f = 836
	g = 0
	h = pq
	i = j
	goto a
R:
	e = c
	f = 848
	g = 0
	h = pp
	i = j
	goto a
S:
	e = c
	f = 862
	g = 0
	h = po
	i = j
	goto a
T:
	e = c
	f = 873
	g = 0
	h = pn
	i = j
	goto a
U:
	e = c
	f = 884
	g = 0
	h = pm
	i = j
	goto a
bf:
	e = c
	f = 896
	g = 0
	h = NJ
	i = j
	goto a
bg:
	e = c
	f = 902
	g = 0
	h = NI
	i = j
	goto a
bh:
	e = c
	f = 908
	g = 0
	h = NH
	i = j
	goto a
bi:
	e = c
	f = 914
	g = 0
	h = NG
	i = j
	goto a
bj:
	e = c
	f = 923
	g = 0
	h = NF
	i = j
	goto a
bk:
	e = c
	f = 932
	g = 0
	h = NE
	i = j
	goto a
bl:
	e = c
	f = 941
	g = 0
	h = ND
	i = j
	goto a
bm:
	e = c
	f = 950
	g = 0
	h = NC
	i = j
	goto a
bn:
	e = c
	f = 962
	g = 0
	h = NB
	i = j
	goto a
bo:
	e = c
	f = 972
	g = 0
	h = NA
	i = j
	goto a
bp:
	e = c
	f = 979
	g = 0
	h = Nz
	i = j
	goto a
bq:
	e = c
	f = 989
	g = 0
	h = Ny
	i = j
	goto a
br:
	e = c
	f = 998
	g = 0
	h = Nx
	i = j
	goto a
bs:
	Nw = 0
	e = c
	f = 1011
	g = Nw
	h = Nw
	i = j
	goto a
V:
	Nv = 0
	e = c
	f = 1012
	g = Nv
	h = Nv
	i = j
	goto a
bt:
	Nu = 0
	e = c
	f = 1014
	g = Nu
	h = Nu
	i = j
	goto a
bu:
	Nt = 0
	e = c
	f = 1022
	g = Nt
	h = Nt
	i = j
	goto a
bv:
	Ns = 0
	e = c
	f = 1028
	g = Ns
	h = Ns
	i = j
	goto a
bw:
	e = c
	f = 1042
	g = Nr
	h = 0
	i = j
	goto a
s:
	Nr = 0
	goto bw
bx:
	e = c
	f = 1072
	g = Nq
	h = 0
	i = j
	goto a
W:
	Nq = Z
	goto bx
by:
	Np = 0
	e = c
	f = 1081
	g = Np
	h = Np
	i = j
	goto a
bz:
	No = 0
	e = c
	f = 1093
	g = No
	h = No
	i = j
	goto a
bA:
	e = c
	f = 1123
	g = Nn
	h = 0
	i = j
	goto a
bB:
	Nn = 0
	goto bA
bC:
	e = c
	f = 1131
	g = Nm
	h = 0
	i = j
	goto a
bD:
	e = c
	f = 1139
	g = Nl
	h = 0
	i = j
	goto a
bE:
	e = c
	f = 1140
	g = Nk
	h = 0
	i = j
	goto a
bF:
	Nk = 0
	goto bE
bG:
	Nk = J
	goto bE
bH:
	e = c
	f = 1147
	g = Nj
	h = 0
	i = j
	goto a
X:
	Nj = 0
	goto bH
bI:
	e = c
	f = 1154
	g = Ni
	h = 0
	i = j
	goto a
bJ:
	e = c
	f = 1155
	g = Nh
	h = 0
	i = j
	goto a
bK:
	Nh = K
	goto bJ
bL:
	e = c
	f = 1162
	g = Ng
	h = 0
	i = j
	goto a
Y:
	Ng = 0
	goto bL
bM:
	e = c
	f = 1169
	g = Nf
	h = 0
	i = j
	goto a
bN:
	e = c
	f = 1170
	g = Ne
	h = 0
	i = j
	goto a
bO:
	e = c
	f = 1176
	g = Nd
	h = 0
	i = j
	goto a
bP:
	e = c
	f = 1183
	g = Nc
	h = 0
	i = j
	goto a
bQ:
	e = c
	f = 1205
	g = Nb
	h = 0
	i = j
	goto a
bR:
	Nb = as
	goto bQ
bS:
	e = c
	f = 1226
	g = Na
	h = 0
	i = j
	goto a
Z:
	Na = 0
	goto bS
bT:
	e = c
	f = 1232
	g = M9
	h = 0
	i = j
	goto a
bU:
	e = c
	f = 1239
	g = M8
	h = 0
	i = j
	goto a
bV:
	e = c
	f = 1250
	g = M7
	h = 0
	i = j
	goto a
bW:
	e = c
	f = 1256
	g = M6
	h = 0
	i = j
	goto a
bX:
	e = c
	f = 1267
	g = M5
	h = 0
	i = j
	goto a
bY:
	e = c
	f = 1282
	g = M4
	h = 0
	i = j
	goto a
bZ:
	e = c
	f = 1297
	g = M3
	h = 0
	i = j
	goto a
b0:
	e = c
	f = 1307
	g = M2
	h = 0
	i = j
	goto a
b1:
	e = c
	f = 1320
	g = M1
	h = 0
	i = j
	goto a
b2:
	e = c
	f = 1337
	g = M0
	h = 0
	i = j
	goto a
b3:
	e = c
	f = 1348
	g = MZ
	h = 0
	i = j
	goto a
b4:
	MY = 0
	e = c
	f = 1362
	g = MY
	h = MY
	i = j
	goto a
b5:
	MX = 0
	e = c
	f = 1367
	g = MX
	h = MX
	i = j
	goto a
b6:
	MW = 0
	e = c
	f = 1372
	g = MW
	h = MW
	i = j
	goto a
b7:
	MV = 0
	e = c
	f = 1395
	g = MV
	h = MV
	i = j
	goto a
b8:
	MU = 0
	e = c
	f = 1408
	g = MU
	h = MU
	i = j
	goto a
b9:
	MT = 0
	e = c
	f = 1409
	g = MT
	h = MT
	i = j
	goto a
ca:
	MS = 0
	e = c
	f = 1416
	g = MS
	h = MS
	i = j
	goto a
cb:
	MR = 0
	e = c
	f = 1424
	g = MR
	h = MR
	i = j
	goto a
cc:
	MQ = 0
	e = c
	f = 1425
	g = MQ
	h = MQ
	i = j
	goto a
cd:
	MP = 0
	e = c
	f = 1433
	g = MP
	h = MP
	i = j
	goto a
ce:
	MO = 0
	e = c
	f = 1442
	g = MO
	h = MO
	i = j
	goto a
cf:
	e = c
	f = 1456
	g = MN
	h = 0
	i = j
	goto a
cg:
	MN = 0
	goto cf
ch:
	e = c
	f = 1465
	g = MM
	h = 0
	i = j
	goto a
ci:
	e = c
	f = 1472
	g = ML
	h = 0
	i = j
	goto a
cj:
	ML = 0
	goto ci
aa:
	e = pk
	f = 1493
	g = pl
	h = 0
	i = aW
	goto a
ab:
	e = pj
	f = 1505
	g = q
	h = 0
	i = bf
	goto a
gN:
	avo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Mw = m.G1
	avp = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[1])))
	avq = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[41])))
	avr = m.Env.PyDict_SetItem(m, avp, avq, a2)
	a = m.M
	if 0 <= avr {
		goto gO
	}
	e = a2
	f = fj
	g = q
	h = 0
	i = bf
	goto a
o:
	Mv = 0
	e = Mv
	f = bg
	g = bh
	h = Mv
	i = bi
	goto a
gP:
	auW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if auW == pd {
		fk = pd
		goto gQ
	}
	auX = m.G1
	auY = m.Env.PyDict_SetItemString(m, q, auX+96764, pd)
	a = m.M
	if auY < 0 {
		pF = fj
		pG = q
		pH = bf
		goto E
	}
	auZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fk = auZ
gQ:
	Me = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Me {
		goto ck
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = Mf
	if Mf != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	au0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au1 = m.G16
	Mg = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[4])))
	Mi = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[42])))
	if au0 != au1 {
		goto gR
	}
	au2 = m.Env.PyDict_SetItem(m, q, Mi, Mh)
	a = m.M
	Mj = au2
gS:
	fl = 0
	if fl <= Mj {
		goto gT
	}
	e = fl
	f = 1503
	g = q
	h = 0
	i = bf
	goto a
f:
	r = 0
	s = B
	t = C
	goto d
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d8
	rF = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[1])))
	QB = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[40])))
	QC = m.Env.PyDict_SetItem(m, QA, QB, d8)
	a = m.M
	if !(0 <= QC) {
		gl = 0
		e = gl
		f = 20
		g = gl
		h = gl
		i = v
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rG = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < rG {
		goto cl
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = rH
	if rH != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
cl:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	gn = m.G1
	QD = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = QD
	QE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = QE
	QF = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[45])))
	ea = Fn3452(m, QF, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ea
	bq = 21
	if ea == d9 {
		r = d9
		s = bq
		t = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ea
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[44])))
	rK = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[43])))
	gp = Fn3454(m, ea, rK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gp
	if gp == 0 {
		a3 = d9
		a4 = bq
		a5 = v
		goto l
	}
	QG = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[1])))
	QI = m.Env.PyDict_SetItem(m, QH, rK, gp)
	a = m.M
	if QI < 0 {
		y = bq
		z = v
		goto e
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rL = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < rL {
		goto cm
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = rM
	if rM != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
cm:
	rN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rN
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gr = Fn3454(m, QJ, rJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gr
	if gr == rN {
		y = bq
		z = v
		goto e
	}
	QK = m.G1
	QL = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[1])))
	QM = m.Env.PyDict_SetItem(m, QL, rJ, gr)
	a = m.M
	if QM < 0 {
		bl = bq
		bm = v
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rO = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < rO {
		goto cn
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = rP
	if rP != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rQ = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < rQ {
		goto co
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = rR
	if rR != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
co:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eb
	br = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3455(m, br, b+60, b+48, b+44)
	a = m.M
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[46])))
	gu = Fn3452(m, QO, eb, eb)
	a = m.M
	if gu == eb {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	rS = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[1])))
	QQ = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[46])))
	QR = m.Env.PyDict_SetItem(m, QP, QQ, gu)
	a = m.M
	if QR < 0 {
		goto cp
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rT = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < rT {
		goto cq
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = rU
	if rU != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cq:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ec
	QS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3438(m, QS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ec
	QT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3438(m, QT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	QU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3438(m, QU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ec
gU:
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3455(m, bs, b+44, b+48, b+60)
	a = m.M
	Rd = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[47])))
	gy = 0
	gz = Fn3452(m, Re, gy, gy)
	a = m.M
	if gz == gy {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gz
	rW = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[1])))
	Rg = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[47])))
	Rh = m.Env.PyDict_SetItem(m, Rf, Rg, gz)
	a = m.M
	if Rh < 0 {
		goto cr
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rX = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < rX {
		goto cs
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = rY
	if rY != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
cs:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gB
	Ri = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3438(m, Ri)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gB
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3438(m, Rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gB
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3438(m, Rk)
	a = m.M
gV:
	ef = m.G1
	avK = *(*int64)(unsafe.Add(a, uint32(ef)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = avK
	avL = *(*int64)(unsafe.Add(a, uint32(ef)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = avL
	avM = *(*int64)(unsafe.Add(a, uint32(ef)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = avM
	RE = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[51])))
	gE = Fn3452(m, RE, b+64, 6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gE
	gF = 32
	if gE == 0 {
		B = gF
		C = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gE
	gG = m.G1
	avN = *(*int64)(unsafe.Add(a, uint32(gG)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = avN
	avO = *(*int64)(unsafe.Add(a, uint32(gG)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = avO
	avP = *(*int64)(unsafe.Add(a, uint32(gG)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = avP
	gH = 0
gW:
	RF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r0 = *(*int32)(unsafe.Add(a, uint32(b+64+gH)))
	gI = Fn3454(m, RF, r0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gI
	if gI == 0 {
		B = gF
		C = v
		goto f
	}
	RG = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[1])))
	RI = m.Env.PyDict_SetItem(m, RH, r0, gI)
	a = m.M
	if RI < 0 {
		B = gF
		C = v
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r1 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < r1 {
		goto ct
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = r2
	if r2 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	r3 = gH + 4
	if r3 != 24 {
		gH = r3
		goto gW
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r4 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < r4 {
		goto cu
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = r5
	if r5 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
cu:
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r6
	a7 = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = RJ
	RK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RK
	avQ = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = avQ
	RL = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = RL
	RM = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = RM
	RN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = RN
	gL = Fn3460(m, b+64, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gL
	if gL != 0 {
		goto gX
	}
	aD = 39
	aE = r6
	goto k
cp:
	QV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, QV)
	a = m.M
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	QW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, QW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gw
	QX = m.G3
	QY = *(*int32)(unsafe.Add(a, uint32(QX)))
	QZ = Fn3456(m, br, QY)
	a = m.M
	if QZ != 0 {
		goto gY
	}
	rV = 24
gZ:
	Q4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, br, Q4, Q5, Q6)
	a = m.M
	r = gw
	s = rV
	t = v
	goto d
g0:
	Q7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, Q7)
	a = m.M
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gx
	Q8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, Q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gx
	Q9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3438(m, Q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gx
	Ra = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Rc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, br, Ra, Rb, Rc)
	a = m.M
	goto gU
gY:
	ed = m.G1
	Fn3457(m, ed+74151, 24, ed+4472)
	a = m.M
	Fn3458(m, br, b+56, b+52, b+40)
	a = m.M
	Q0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[46])))
	Q2 = m.G5
	Q3 = m.Env.PyDict_SetItem(m, Q0, Q1, Q2)
	a = m.M
	if 0 <= Q3 {
		goto g0
	}
	rV = 26
	goto gZ
cr:
	Rl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, Rl)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gC
	Rm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, Rm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gC
	Rn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3438(m, Rn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gC
	Ro = m.G3
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)))
	Rq = Fn3456(m, bs, Rp)
	a = m.M
	if Rq != 0 {
		goto g1
	}
	rZ = 28
g2:
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3459(m, bs, Rv, Rw, Rx)
	a = m.M
	r = 0
	s = rZ
	t = v
	goto d
g3:
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3438(m, Ry)
	a = m.M
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gD
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, Rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gD
	RA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, RA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gD
	RB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	RC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	RD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3459(m, bs, RB, RC, RD)
	a = m.M
	goto gV
g1:
	ee = m.G1
	Fn3457(m, ee+74151, 28, ee+4472)
	a = m.M
	Fn3458(m, bs, b+40, b+52, b+56)
	a = m.M
	Rr = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	Rs = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[47])))
	Rt = m.G5
	Ru = m.Env.PyDict_SetItem(m, Rr, Rs, Rt)
	a = m.M
	if 0 <= Ru {
		goto g3
	}
	rZ = 30
	goto g2
gX:
	r7 = 0
	r8 = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[1])))
	RP = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[57])))
	RQ = m.Env.PyDict_SetItem(m, RO, RP, gL)
	a = m.M
	if !(r7 <= RQ) {
		r = r7
		s = 39
		t = 1
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r9 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < r9 {
		goto cv
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = sa
	if sa != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
cv:
	sb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sb
	RR = m.G44
	RS = *(*int32)(unsafe.Add(a, uint32(RR)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = RS
	sc = 1
	a8 = m.Env.PyTuple_FromArray(m, b+64, sc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	if a8 == 0 {
		N6 = 46
		N7 = sb
		N8 = sc
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	sd = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < sd {
		se = a8
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = sd + 1
	RT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	se = RT
g4:
	sf = Fn3461(m, se)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sf
	eg = 1
	eh = 46
	if sf == 0 {
		B = eh
		C = eg
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sg = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < sg {
		goto cw
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = sh
	if sh != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
cw:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	RU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gO = Fn3462(m, RU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gO
	if gO == ei {
		bg = eh
		bh = ei
		bi = eg
		goto o
	}
	gP = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	si = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[52])))
	RW = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[58])))
	RX = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[59])))
	T = Fn3463(m, gO, RV, si, si, RW, RX)
	a = m.M
	if T == 0 {
		pF = eh
		pG = ei
		pH = eg
		goto E
	}
	RY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if RY == gQ {
		ej = gQ
		goto cx
	}
	sj = 0
	RZ = m.G1
	R0 = m.Env.PyDict_SetItemString(m, T, RZ+96764, gQ)
	a = m.M
	if sj <= R0 {
		goto g5
	}
	e = T
	f = eh
	g = sj
	h = 0
	i = eg
	goto a
cx:
	sk = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < sk {
		goto cy
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = sl
	if sl != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cy:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sm
	R2 = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	R4 = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[52])))
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gR = Fn3464(m, R3, R4, R5, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gR
	if gR != 0 {
		goto g6
	}
	l = T
	n = 46
	o = sm
	goto b
g5:
	R1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ej = R1
	goto cx
g6:
	R6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gR)
	a = m.M
	sn = 0
	so = 1
	sp = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[1])))
	R8 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[52])))
	R9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sa = m.Env.PyDict_SetItem(m, R7, R8, R9)
	a = m.M
	if !(sn <= Sa) {
		e = T
		f = 46
		g = sn
		h = 0
		i = so
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sq = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < sq {
		goto cz
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = sr
	if sr != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ss = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ss {
		goto cA
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = st
	if st != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cA:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	su = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < su {
		goto cB
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = sv
	if sv != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
cB:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	gU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sw = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < sw {
		goto cC
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = sx
	if sx != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
cC:
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sy
	Sb = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(Sb)+uint32(_consts[38])))
	gV = Fn3465(m, Sc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gV
	el = 52
	if gV == sy {
		bg = el
		bh = ek
		bi = so
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gV
	em = 1
	sz = m.Env.PyTuple_FromArray(m, b+64, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sz
	if sz == 0 {
		bg = el
		bh = ek
		bi = em
		goto o
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sA = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < sA {
		goto cD
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = sB
	if sB != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
cD:
	en = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = en
	sC = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sC {
		sD = en
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = sC + 1
	Sd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sD = Sd
g7:
	p = Fn3461(m, sD)
	a = m.M
	if p == 0 {
		pF = el
		pG = ek
		pH = em
		goto E
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sE = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < sE {
		goto cE
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = sF
	if sF != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cE:
	sG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sG
	gY = Fn3462(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gY
	if gY == 0 {
		e = p
		f = el
		g = sG
		h = 0
		i = em
		goto a
	}
	gZ = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[60])))
	Se = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[58])))
	Sf = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[61])))
	g0 = Fn3463(m, gY, p, sH, sH, Se, Sf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g0
	if g0 == 0 {
		l = p
		n = 52
		o = 0
		goto b
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == g1 {
		eo = g1
		goto cF
	}
	sI = 0
	Sg = m.G1
	Sh = m.Env.PyDict_SetItemString(m, g0, Sg+96764, g1)
	a = m.M
	if sI <= Sh {
		goto g8
	}
	e = p
	f = 52
	g = sI
	h = 0
	i = 1
	goto a
cF:
	sJ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < sJ {
		goto cG
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = sK
	if sK != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sj = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	Sk = m.G16
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[62])))
	sN = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[42])))
	if Sj != Sk {
		goto g9
	}
	Sl = m.Env.PyDict_SetItem(m, g2, sN, sM)
	a = m.M
	sO = Sl
ha:
	sP = 0
	w = 1
	if sP <= sO {
		goto hb
	}
	e = p
	f = 55
	g = sP
	h = 0
	i = w
	goto a
g8:
	Si = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eo = Si
	goto cF
g9:
	Sm = m.Env.PyObject_SetItem(m, g2, sN, sM)
	a = m.M
	sO = Sm
	goto ha
hb:
	sQ = 0
	bt = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[63])))
	So = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[58])))
	Sp = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	Sq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[64])))
	g3 = Fn3466(m, bt+818416, sQ, Sn, So, Sp, Sq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g3
	sR = 57
	if g3 == 0 {
		e = p
		f = sR
		g = sQ
		h = 0
		i = w
		goto a
	}
	Sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ss = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	St = m.G16
	Su = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[65])))
	sT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Ss != St {
		goto hc
	}
	Sv = m.Env.PyDict_SetItem(m, g4, sS, sT)
	a = m.M
	sU = Sv
hd:
	sV = 0
	if sV <= sU {
		goto he
	}
	e = p
	f = sR
	g = sV
	h = 0
	i = w
	goto a
hc:
	Sw = m.Env.PyObject_SetItem(m, g4, sS, sT)
	a = m.M
	sU = Sw
	goto hd
he:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sW = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < sW {
		goto cH
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = sX
	if sX != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
cH:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g6
	bu = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[66])))
	Sy = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[58])))
	Sz = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	SA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[67])))
	g7 = Fn3466(m, bu+818432, g6, Sx, Sy, Sz, SA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g7
	sY = 63
	if g7 == 0 {
		e = p
		f = sY
		g = g6
		h = 0
		i = w
		goto a
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g7)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SC = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	SD = m.G16
	SE = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[68])))
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if SC != SD {
		goto hf
	}
	SF = m.Env.PyDict_SetItem(m, g8, sZ, s0)
	a = m.M
	s1 = SF
hg:
	s2 = 0
	if s2 <= s1 {
		goto hh
	}
	e = p
	f = sY
	g = s2
	h = 0
	i = w
	goto a
hf:
	SG = m.Env.PyObject_SetItem(m, g8, sZ, s0)
	a = m.M
	s1 = SG
	goto hg
hh:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s3 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < s3 {
		goto cI
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = s4
	if s4 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cI:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ha
	bv = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[69])))
	SI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[58])))
	SJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	SK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[70])))
	hb = Fn3466(m, bv+818448, ha, SH, SI, SJ, SK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	s5 = 66
	if hb == 0 {
		e = p
		f = s5
		g = ha
		h = 0
		i = w
		goto a
	}
	SL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SM = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	SN = m.G16
	SO = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[71])))
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if SM != SN {
		goto hi
	}
	SP = m.Env.PyDict_SetItem(m, hc, s6, s7)
	a = m.M
	s8 = SP
hj:
	s9 = 0
	if s9 <= s8 {
		goto hk
	}
	e = p
	f = s5
	g = s9
	h = 0
	i = w
	goto a
hi:
	SQ = m.Env.PyObject_SetItem(m, hc, s6, s7)
	a = m.M
	s8 = SQ
	goto hj
hk:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ta = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < ta {
		goto cJ
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = tb
	if tb != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
cJ:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = he
	bw = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[72])))
	SS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[58])))
	ST = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	SU = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[73])))
	hf = Fn3466(m, bw+818464, he, SR, SS, ST, SU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hf
	tc = 77
	if hf == 0 {
		e = p
		f = tc
		g = he
		h = 0
		i = w
		goto a
	}
	SV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SW = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	SX = m.G16
	SY = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[74])))
	te = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if SW != SX {
		goto hl
	}
	SZ = m.Env.PyDict_SetItem(m, hg, td, te)
	a = m.M
	tf = SZ
hm:
	tg = 0
	if tg <= tf {
		goto hn
	}
	e = p
	f = tc
	g = tg
	h = 0
	i = w
	goto a
hl:
	S0 = m.Env.PyObject_SetItem(m, hg, td, te)
	a = m.M
	tf = S0
	goto hm
hn:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	th = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < th {
		goto cK
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = ti
	if ti != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
cK:
	tj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tj
	S1 = m.G1
	S2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S3 = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[60])))
	S4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hi = Fn3464(m, S2, S3, p, S4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hi
	tk = 52
	if hi == 0 {
		e = p
		f = tk
		g = tj
		h = 0
		i = w
		goto a
	}
	S5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hi)
	a = m.M
	tl = 0
	tm = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[1])))
	S7 = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[60])))
	S8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S9 = m.Env.PyDict_SetItem(m, S6, S7, S8)
	a = m.M
	if !(tl <= S9) {
		e = p
		f = tk
		g = tl
		h = 0
		i = w
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	tn = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < tn {
		goto cL
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = to
	if to != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tp = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < tp {
		goto cM
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = tq
	if tq != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tr = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < tr {
		goto cN
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = ts
	if ts != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
cN:
	tt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tt
	tu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < tu {
		goto cO
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = tv
	if tv != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cO:
	ep = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[4])))
	tw = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[53])))
	Tb = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[58])))
	Tc = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[75])))
	d = Fn3463(m, 0, Ta, tw, tw, Tb, Tc)
	a = m.M
	if d == 0 {
		bg = 81
		bh = tt
		bi = w
		goto o
	}
	Td = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Te = m.G16
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[76])))
	tz = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[42])))
	if Td != Te {
		goto ho
	}
	Tf = m.Env.PyDict_SetItem(m, d, tz, ty)
	a = m.M
	tA = Tf
hp:
	hm = 0
	if hm <= tA {
		goto hq
	}
	e = d
	f = 91
	g = hm
	h = 0
	i = w
	goto a
ho:
	Tg = m.Env.PyObject_SetItem(m, d, tz, ty)
	a = m.M
	tA = Tg
	goto hp
hq:
	Th = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[23])))
	bx = Fn3465(m, Ti)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	if bx == 0 {
		N3 = hm
		N4 = w
		goto a1
	}
	Tj = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[77])))
	Tk = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(Tk)+72))
	if tC == 0 {
		goto hr
	}
	Tl = m.T0[tC].(func(*base.Module, int32, int32) int32)(m, bx, tB)
	a = m.M
	hn = Tl
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hn
	if hn != 0 {
		goto ht
	}
	l = d
	n = 126
	o = 0
	goto b
hr:
	Tm = m.Env.PyObject_GetAttr(m, bx, tB)
	a = m.M
	hn = Tm
	goto hs
ht:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tD = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < tD {
		goto cP
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = tE
	if tE != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Tn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	To = m.G16
	Tp = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(Tp)+uint32(_consts[78])))
	tG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Tn != To {
		goto hu
	}
	Tq = m.Env.PyDict_SetItem(m, d, tF, tG)
	a = m.M
	tH = Tq
hv:
	tI = 0
	if tI <= tH {
		goto hw
	}
	N3 = tI
	N4 = 1
	goto a1
hu:
	Tr = m.Env.PyObject_SetItem(m, d, tF, tG)
	a = m.M
	tH = Tr
	goto hv
hw:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tJ = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < tJ {
		goto cQ
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = tK
	if tK != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
cQ:
	tL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tL
	tM = 1
	by = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[79])))
	Tt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[58])))
	Tu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	Tv = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[80])))
	hq = Fn3466(m, by+818480, tM, Ts, Tt, Tu, Tv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hq
	if hq == 0 {
		D = d
		E = 128
		F = 0
		G = tL
		H = tM
		goto i
	}
	Tw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hq)
	a = m.M
	tN = 0
	Tx = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[81])))
	Tz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TA = Fn3467(m, d, Ty, Tz)
	a = m.M
	if !(tN <= TA) {
		e = d
		f = 128
		g = tN
		h = 0
		i = 1
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tO = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < tO {
		goto cR
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = tP
	if tP != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
cR:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hs
	bz = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[82])))
	TC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[58])))
	TD = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	TE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[83])))
	ht = Fn3466(m, bz+818496, hs, TB, TC, TD, TE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ht
	if ht == 0 {
		l = d
		n = 138
		o = hs
		goto b
	}
	TF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ht)
	a = m.M
	TG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	TH = m.G16
	TI = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[65])))
	tR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if TG != TH {
		goto hx
	}
	TJ = m.Env.PyDict_SetItem(m, d, tQ, tR)
	a = m.M
	tS = TJ
hy:
	tT = 0
	if tT <= tS {
		goto hz
	}
	e = d
	f = 138
	g = tT
	h = 0
	i = 1
	goto a
hx:
	TK = m.Env.PyObject_SetItem(m, d, tQ, tR)
	a = m.M
	tS = TK
	goto hy
hz:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tU = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < tU {
		goto cS
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = tV
	if tV != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
cS:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hv
	bA = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[84])))
	TM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[58])))
	TN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	TO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[85])))
	hw = Fn3466(m, bA+818512, hv, TL, TM, TN, TO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hw
	if hw == 0 {
		l = d
		n = 160
		o = hv
		goto b
	}
	TP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hw)
	a = m.M
	TQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	TR = m.G16
	TS = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[86])))
	tX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if TQ != TR {
		goto hA
	}
	TT = m.Env.PyDict_SetItem(m, d, tW, tX)
	a = m.M
	tY = TT
hB:
	tZ = 0
	if tZ <= tY {
		goto hC
	}
	e = d
	f = 160
	g = tZ
	h = 0
	i = 1
	goto a
hA:
	TU = m.Env.PyObject_SetItem(m, d, tW, tX)
	a = m.M
	tY = TU
	goto hB
hC:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t0 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < t0 {
		goto cT
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = t1
	if t1 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
cT:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hy
	bB = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[87])))
	TW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[58])))
	TX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	TY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[88])))
	hz = Fn3466(m, bB+818528, hy, TV, TW, TX, TY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hz
	if hz == 0 {
		l = d
		n = 167
		o = hy
		goto b
	}
	TZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hz)
	a = m.M
	T1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T2 = m.G16
	T3 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[89])))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T1 != T2 {
		goto hD
	}
	T4 = m.Env.PyDict_SetItem(m, d, t2, t3)
	a = m.M
	t4 = T4
hE:
	t5 = 0
	if t5 <= t4 {
		goto hF
	}
	e = d
	f = 167
	g = t5
	h = 0
	i = 1
	goto a
hD:
	T5 = m.Env.PyObject_SetItem(m, d, t2, t3)
	a = m.M
	t4 = T5
	goto hE
hF:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t6 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < t6 {
		goto cU
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = t7
	if t7 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
cU:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hB
	bC = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[90])))
	T7 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[58])))
	T8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	T9 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[91])))
	hC = Fn3466(m, bC+818544, hB, T6, T7, T8, T9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	if hC == 0 {
		l = d
		n = 175
		o = hB
		goto b
	}
	Ua = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	Ub = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Uc = m.G16
	Ud = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(Ud)+uint32(_consts[92])))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ub != Uc {
		goto hG
	}
	Ue = m.Env.PyDict_SetItem(m, d, t8, t9)
	a = m.M
	ua = Ue
hH:
	ub = 0
	if ub <= ua {
		goto hI
	}
	e = d
	f = 175
	g = ub
	h = 0
	i = 1
	goto a
hG:
	Uf = m.Env.PyObject_SetItem(m, d, t8, t9)
	a = m.M
	ua = Uf
	goto hH
hI:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uc = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < uc {
		goto cV
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = ud
	if ud != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
cV:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hE
	bD = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[93])))
	Uh = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[58])))
	Ui = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	Uj = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[94])))
	hF = Fn3466(m, bD+818560, hE, Ug, Uh, Ui, Uj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hF
	if hF == 0 {
		l = d
		n = 181
		o = hE
		goto b
	}
	Uk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hF)
	a = m.M
	Ul = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Um = m.G16
	Un = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[95])))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ul != Um {
		goto hJ
	}
	Uo = m.Env.PyDict_SetItem(m, d, ue, uf)
	a = m.M
	ug = Uo
hK:
	uh = 0
	if uh <= ug {
		goto hL
	}
	e = d
	f = 181
	g = uh
	h = 0
	i = 1
	goto a
hJ:
	Up = m.Env.PyObject_SetItem(m, d, ue, uf)
	a = m.M
	ug = Up
	goto hK
hL:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ui = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < ui {
		goto cW
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = uj
	if uj != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
cW:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hH
	bE = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[96])))
	Ur = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[58])))
	Us = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	Ut = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[97])))
	hI = Fn3466(m, bE+818576, hH, Uq, Ur, Us, Ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hI
	if hI == 0 {
		l = d
		n = 187
		o = hH
		goto b
	}
	Uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hI)
	a = m.M
	Uv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Uw = m.G16
	Ux = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[98])))
	ul = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Uv != Uw {
		goto hM
	}
	Uy = m.Env.PyDict_SetItem(m, d, uk, ul)
	a = m.M
	um = Uy
hN:
	un = 0
	if un <= um {
		goto hO
	}
	e = d
	f = 187
	g = un
	h = 0
	i = 1
	goto a
hM:
	Uz = m.Env.PyObject_SetItem(m, d, uk, ul)
	a = m.M
	um = Uz
	goto hN
hO:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uo = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < uo {
		goto cX
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = up
	if up != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
cX:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hK
	bF = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[99])))
	UB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[58])))
	UC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	UD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[100])))
	hL = Fn3466(m, bF+818592, hK, UA, UB, UC, UD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hL
	if hL == 0 {
		l = d
		n = 190
		o = hK
		goto b
	}
	UE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hL)
	a = m.M
	UF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	UG = m.G16
	UH = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[74])))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if UF != UG {
		goto hP
	}
	UI = m.Env.PyDict_SetItem(m, d, uq, ur)
	a = m.M
	us = UI
hQ:
	ut = 0
	if ut <= us {
		goto hR
	}
	e = d
	f = 190
	g = ut
	h = 0
	i = 1
	goto a
hP:
	UJ = m.Env.PyObject_SetItem(m, d, uq, ur)
	a = m.M
	us = UJ
	goto hQ
hR:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uu = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < uu {
		goto cY
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = uv
	if uv != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
cY:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hN
	bG = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[101])))
	UL = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[58])))
	UM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	UN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[102])))
	hO = Fn3466(m, bG+818608, hN, UK, UL, UM, UN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hO
	if hO == 0 {
		l = d
		n = 193
		o = hN
		goto b
	}
	UO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hO)
	a = m.M
	UP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	UQ = m.G16
	UR = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[103])))
	ux = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if UP != UQ {
		goto hS
	}
	US = m.Env.PyDict_SetItem(m, d, uw, ux)
	a = m.M
	uy = US
hT:
	uz = 0
	uA = 1
	if uz <= uy {
		goto hU
	}
	e = d
	f = 193
	g = uz
	h = 0
	i = uA
	goto a
hS:
	UT = m.Env.PyObject_SetItem(m, d, uw, ux)
	a = m.M
	uy = UT
	goto hT
hU:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uB = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < uB {
		goto cZ
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = uC
	if uC != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
cZ:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	bI = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[104])))
	UV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[58])))
	UW = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	UX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[105])))
	hQ = Fn3466(m, bI+818624, bH, UU, UV, UW, UX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hQ
	if hQ == bH {
		N1 = bH
		N2 = uA
		goto a2
	}
	UY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hQ)
	a = m.M
	UZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = UZ
	U0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U0
	hR = 0
	U1 = m.G1
	U2 = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[106])))
	U3 = Fn3468(m, U2, b+68, -2147483647, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U3
	U4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3438(m, U4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uD = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < uD {
		goto c0
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = uE
	if uE != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if hT == 0 {
		aF = d
		dH = 198
		aG = hR
		aH = 0
		dI = 1
		goto r
	}
	U5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U6 = m.G16
	U7 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[107])))
	if U5 != U6 {
		goto hV
	}
	U8 = m.Env.PyDict_SetItem(m, d, uF, hT)
	a = m.M
	uG = U8
hW:
	uH = 0
	if uH <= uG {
		goto hX
	}
	N1 = uH
	N2 = 1
	goto a2
hV:
	U9 = m.Env.PyObject_SetItem(m, d, uF, hT)
	a = m.M
	uG = U9
	goto hW
hX:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uI = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < uI {
		goto c1
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = uJ
	if uJ != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
c1:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	bJ = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[108])))
	Vb = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[58])))
	Vc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	Vd = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[109])))
	hW = Fn3466(m, bJ+818640, hV, Va, Vb, Vc, Vd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hW
	if hW == 0 {
		l = d
		n = 210
		o = hV
		goto b
	}
	Ve = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hW)
	a = m.M
	Vf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Vg = m.G16
	Vh = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[110])))
	uL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Vf != Vg {
		goto hY
	}
	Vi = m.Env.PyDict_SetItem(m, d, uK, uL)
	a = m.M
	uM = Vi
hZ:
	uN = 0
	if uN <= uM {
		goto h0
	}
	e = d
	f = 210
	g = uN
	h = 0
	i = 1
	goto a
hY:
	Vj = m.Env.PyObject_SetItem(m, d, uK, uL)
	a = m.M
	uM = Vj
	goto hZ
h0:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uO = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < uO {
		goto c2
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = uP
	if uP != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
c2:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	bK = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[111])))
	Vl = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[58])))
	Vm = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	Vn = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[112])))
	hZ = Fn3466(m, bK+818656, hY, Vk, Vl, Vm, Vn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	if hZ == 0 {
		l = d
		n = 217
		o = hY
		goto b
	}
	Vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hZ)
	a = m.M
	Vp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Vq = m.G16
	Vr = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[113])))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Vp != Vq {
		goto h1
	}
	Vs = m.Env.PyDict_SetItem(m, d, uQ, uR)
	a = m.M
	uS = Vs
h2:
	uT = 0
	uU = 1
	if uT <= uS {
		goto h3
	}
	e = d
	f = 217
	g = uT
	h = 0
	i = uU
	goto a
h1:
	Vt = m.Env.PyObject_SetItem(m, d, uQ, uR)
	a = m.M
	uS = Vt
	goto h2
h3:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uV = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < uV {
		goto c3
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = uW
	if uW != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
c3:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[114])))
	Vv = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[58])))
	Vw = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	Vx = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[115])))
	h1 = Fn3466(m, bM+818672, bL, Vu, Vv, Vw, Vx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h1
	if h1 == bL {
		NZ = bL
		N0 = uU
		goto a3
	}
	Vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	Vz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Vz
	VA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = VA
	h2 = 0
	VB = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(VB)+uint32(_consts[106])))
	VD = Fn3468(m, VC, b+68, -2147483647, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VD
	VE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, VE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uX = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < uX {
		goto c4
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = uY
	if uY != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h4 == 0 {
		l = d
		n = 222
		o = h2
		goto b
	}
	VF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	VG = m.G16
	VH = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[116])))
	if VF != VG {
		goto h4
	}
	VI = m.Env.PyDict_SetItem(m, d, uZ, h4)
	a = m.M
	u0 = VI
h5:
	u1 = 0
	if u1 <= u0 {
		goto h6
	}
	NZ = u1
	N0 = 1
	goto a3
h4:
	VJ = m.Env.PyObject_SetItem(m, d, uZ, h4)
	a = m.M
	u0 = VJ
	goto h5
h6:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u2 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < u2 {
		goto c5
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = u3
	if u3 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
c5:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h6
	bN = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[117])))
	VL = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[58])))
	VM = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	VN = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[118])))
	h7 = Fn3466(m, bN+818688, h6, VK, VL, VM, VN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	if h7 == 0 {
		l = d
		n = 231
		o = h6
		goto b
	}
	VO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h7)
	a = m.M
	VP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	VQ = m.G16
	VR = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(VR)+uint32(_consts[119])))
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if VP != VQ {
		goto h7
	}
	VS = m.Env.PyDict_SetItem(m, d, u4, u5)
	a = m.M
	u6 = VS
h8:
	u7 = 0
	if u7 <= u6 {
		goto h9
	}
	e = d
	f = 231
	g = u7
	h = 0
	i = 1
	goto a
h7:
	VT = m.Env.PyObject_SetItem(m, d, u4, u5)
	a = m.M
	u6 = VT
	goto h8
h9:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u8 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < u8 {
		goto c6
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = u9
	if u9 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
c6:
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h9
	bO = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[120])))
	VV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[58])))
	VW = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	VX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[121])))
	ia = Fn3466(m, bO+818704, h9, VU, VV, VW, VX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ia
	if ia == 0 {
		l = d
		n = 236
		o = h9
		goto b
	}
	VY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ia)
	a = m.M
	VZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V0 = m.G16
	V1 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[122])))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if VZ != V0 {
		goto ia
	}
	V2 = m.Env.PyDict_SetItem(m, d, va, vb)
	a = m.M
	vc = V2
ib:
	vd = 0
	if vd <= vc {
		goto ic
	}
	e = d
	f = 236
	g = vd
	h = 0
	i = 1
	goto a
ia:
	V3 = m.Env.PyObject_SetItem(m, d, va, vb)
	a = m.M
	vc = V3
	goto ib
ic:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ve = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < ve {
		goto c7
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = vf
	if vf != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
c7:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ic
	bP = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[123])))
	V5 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[58])))
	V6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	V7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[124])))
	id = Fn3466(m, bP+818720, ic, V4, V5, V6, V7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = id
	if id == 0 {
		l = d
		n = 241
		o = ic
		goto b
	}
	V8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	V9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Wa = m.G16
	Wb = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[125])))
	vh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V9 != Wa {
		goto id
	}
	Wc = m.Env.PyDict_SetItem(m, d, vg, vh)
	a = m.M
	vi = Wc
ie:
	vj = 0
	if vj <= vi {
		goto ig
	}
	e = d
	f = 241
	g = vj
	h = 0
	i = 1
	goto a
id:
	Wd = m.Env.PyObject_SetItem(m, d, vg, vh)
	a = m.M
	vi = Wd
	goto ie
ig:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vk = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < vk {
		goto c8
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = vl
	if vl != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
c8:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ig
	bQ = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[126])))
	Wf = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[58])))
	Wg = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	Wh = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[127])))
	ih = Fn3466(m, bQ+818736, ig, We, Wf, Wg, Wh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ih
	if ih == 0 {
		l = d
		n = 246
		o = ig
		goto b
	}
	Wi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ih)
	a = m.M
	Wj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Wk = m.G16
	Wl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[128])))
	vn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Wj != Wk {
		goto ih
	}
	Wm = m.Env.PyDict_SetItem(m, d, vm, vn)
	a = m.M
	vo = Wm
ii:
	vp = 0
	if vp <= vo {
		goto ij
	}
	e = d
	f = 246
	g = vp
	h = 0
	i = 1
	goto a
ih:
	Wn = m.Env.PyObject_SetItem(m, d, vm, vn)
	a = m.M
	vo = Wn
	goto ii
ij:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vq = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < vq {
		goto c9
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = vr
	if vr != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
c9:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ij
	bR = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[129])))
	Wp = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[58])))
	Wq = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	Wr = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[130])))
	ik = Fn3466(m, bR+818752, ij, Wo, Wp, Wq, Wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	if ik == 0 {
		l = d
		n = 251
		o = ij
		goto b
	}
	Ws = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ik)
	a = m.M
	Wt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Wu = m.G16
	Wv = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[131])))
	vt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Wt != Wu {
		goto ik
	}
	Ww = m.Env.PyDict_SetItem(m, d, vs, vt)
	a = m.M
	vu = Ww
il:
	vv = 0
	il = 1
	if vv <= vu {
		goto im
	}
	e = d
	f = 251
	g = vv
	h = 0
	i = il
	goto a
ik:
	Wx = m.Env.PyObject_SetItem(m, d, vs, vt)
	a = m.M
	vu = Wx
	goto il
im:
	im = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vw = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < vw {
		goto da
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = vx
	if vx != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
da:
	vy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vy
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[131])))
	in = m.Env.PyObject_GetItem(m, d, Wz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	if in != 0 {
		ip = in
		goto db
	}
	WA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	WB = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[131])))
	io = Fn3465(m, WB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = io
	if io != 0 {
		ip = io
		goto db
	}
	l = d
	n = 261
	o = vy
	goto b
db:
	WC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	WD = m.G16
	WE = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[132])))
	if WC != WD {
		goto in
	}
	WF = m.Env.PyDict_SetItem(m, d, vz, ip)
	a = m.M
	vA = WF
io:
	vB = 0
	if vB <= vA {
		goto ip
	}
	e = d
	f = 261
	g = vB
	h = 0
	i = il
	goto a
in:
	WG = m.Env.PyObject_SetItem(m, d, vz, ip)
	a = m.M
	vA = WG
	goto io
ip:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vC = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < vC {
		goto dc
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = vD
	if vD != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
dc:
	vE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vE
	WH = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[131])))
	ir = m.Env.PyObject_GetItem(m, d, WI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	if ir != 0 {
		it = ir
		goto dd
	}
	WJ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[131])))
	is = Fn3465(m, WK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = is
	if is != 0 {
		it = is
		goto dd
	}
	l = d
	n = 262
	o = vE
	goto b
dd:
	WL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	WM = m.G16
	WN = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[133])))
	if WL != WM {
		goto iq
	}
	WO = m.Env.PyDict_SetItem(m, d, vF, it)
	a = m.M
	vG = WO
ir:
	vH = 0
	if vH <= vG {
		goto is
	}
	e = d
	f = 262
	g = vH
	h = 0
	i = il
	goto a
iq:
	WP = m.Env.PyObject_SetItem(m, d, vF, it)
	a = m.M
	vG = WP
	goto ir
is:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vI = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < vI {
		goto de
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = vJ
	if vJ != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
de:
	vK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vK
	bS = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[134])))
	WR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[58])))
	WS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[1])))
	WT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[135])))
	iv = Fn3466(m, bS+818768, 2, WQ, WR, WS, WT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iv
	if iv == 0 {
		l = d
		n = 264
		o = vK
		goto b
	}
	WU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iv)
	a = m.M
	WV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vL = Fn3469(m, WV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vL
	aN = 1
	vM = 264
	if vL == 0 {
		r = d
		s = vM
		t = aN
		goto d
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vN = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < vN {
		goto df
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = vO
	if vO != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	WW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	WX = m.G16
	WY = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[136])))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if WW != WX {
		goto it
	}
	WZ = m.Env.PyDict_SetItem(m, d, vP, vQ)
	a = m.M
	vR = WZ
iu:
	vS = 0
	if vS <= vR {
		goto iv
	}
	e = d
	f = vM
	g = vS
	h = 0
	i = aN
	goto a
it:
	W0 = m.Env.PyObject_SetItem(m, d, vP, vQ)
	a = m.M
	vR = W0
	goto iu
iv:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vT = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < vT {
		goto dg
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = vU
	if vU != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
dg:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iy
	bT = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[137])))
	W2 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[58])))
	W3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	W4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[138])))
	iz = Fn3466(m, bT+818784, iy, W1, W2, W3, W4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iz
	vV = 272
	if iz == 0 {
		e = d
		f = vV
		g = iy
		h = 0
		i = aN
		goto a
	}
	W5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iz)
	a = m.M
	W6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W7 = m.G16
	W8 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[139])))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W6 != W7 {
		goto iw
	}
	W9 = m.Env.PyDict_SetItem(m, d, vW, vX)
	a = m.M
	vY = W9
ix:
	vZ = 0
	if vZ <= vY {
		goto iy
	}
	e = d
	f = vV
	g = vZ
	h = 0
	i = aN
	goto a
iw:
	Xa = m.Env.PyObject_SetItem(m, d, vW, vX)
	a = m.M
	vY = Xa
	goto ix
iy:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v0 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < v0 {
		goto dh
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = v1
	if v1 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
dh:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iB
	bU = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[140])))
	Xc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[58])))
	Xd = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	Xe = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[141])))
	iC = Fn3466(m, bU+818800, iB, Xb, Xc, Xd, Xe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iC
	v2 = 279
	if iC == 0 {
		e = d
		f = v2
		g = iB
		h = 0
		i = aN
		goto a
	}
	Xf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iC)
	a = m.M
	Xg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Xh = m.G16
	Xi = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[142])))
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Xg != Xh {
		goto iz
	}
	Xj = m.Env.PyDict_SetItem(m, d, v3, v4)
	a = m.M
	v5 = Xj
iA:
	v6 = 0
	if v6 <= v5 {
		goto iB
	}
	e = d
	f = v2
	g = v6
	h = 0
	i = aN
	goto a
iz:
	Xk = m.Env.PyObject_SetItem(m, d, v3, v4)
	a = m.M
	v5 = Xk
	goto iA
iB:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v7 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < v7 {
		goto di
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = v8
	if v8 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
di:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iE
	bV = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[143])))
	Xm = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[58])))
	Xn = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1])))
	Xo = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[144])))
	iF = Fn3466(m, bV+818816, 2, Xl, Xm, Xn, Xo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iF
	if iF == iE {
		NW = iE
		NX = aN
		goto a4
	}
	Xp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iF)
	a = m.M
	Xq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v9 = Fn3469(m, Xq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v9
	if v9 == 0 {
		l = d
		n = 284
		o = 0
		goto b
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wa = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < wa {
		goto dj
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = wb
	if wb != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Xr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Xs = m.G16
	Xt = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[145])))
	wd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Xr != Xs {
		goto iC
	}
	Xu = m.Env.PyDict_SetItem(m, d, wc, wd)
	a = m.M
	we = Xu
iD:
	wf = 0
	if wf <= we {
		goto iE
	}
	NW = wf
	NX = 1
	goto a4
iC:
	Xv = m.Env.PyObject_SetItem(m, d, wc, wd)
	a = m.M
	we = Xv
	goto iD
iE:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wg = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < wg {
		goto dk
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = wh
	if wh != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
dk:
	wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wi
	bW = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[146])))
	Xx = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[58])))
	Xy = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	Xz = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[147])))
	iI = Fn3466(m, bW+818832, 2, Xw, Xx, Xy, Xz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iI
	if iI == 0 {
		l = d
		n = 303
		o = wi
		goto b
	}
	XA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iI)
	a = m.M
	XB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wj = Fn3469(m, XB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wj
	aO = 1
	wk = 303
	if wj == 0 {
		r = d
		s = wk
		t = aO
		goto d
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wl = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < wl {
		goto dl
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = wm
	if wm != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	XC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	XD = m.G16
	XE = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[148])))
	wo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if XC != XD {
		goto iF
	}
	XF = m.Env.PyDict_SetItem(m, d, wn, wo)
	a = m.M
	wp = XF
iG:
	wq = 0
	if wq <= wp {
		goto iH
	}
	e = d
	f = wk
	g = wq
	h = 0
	i = aO
	goto a
iF:
	XG = m.Env.PyObject_SetItem(m, d, wn, wo)
	a = m.M
	wp = XG
	goto iG
iH:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wr = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < wr {
		goto dm
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = ws
	if ws != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
dm:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iL
	bX = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[149])))
	XI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[58])))
	XJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	XK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[150])))
	iM = Fn3466(m, bX+818848, iL, XH, XI, XJ, XK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iM
	wt = 328
	if iM == 0 {
		e = d
		f = wt
		g = iL
		h = 0
		i = aO
		goto a
	}
	XL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	XM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	XN = m.G16
	XO = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[151])))
	wv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if XM != XN {
		goto iI
	}
	XP = m.Env.PyDict_SetItem(m, d, wu, wv)
	a = m.M
	ww = XP
iJ:
	wx = 0
	if wx <= ww {
		goto iK
	}
	e = d
	f = wt
	g = wx
	h = 0
	i = aO
	goto a
iI:
	XQ = m.Env.PyObject_SetItem(m, d, wu, wv)
	a = m.M
	ww = XQ
	goto iJ
iK:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wy = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < wy {
		goto dn
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = wz
	if wz != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
dn:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eq
	bY = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[152])))
	XS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[58])))
	XT = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	XU = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[153])))
	iO = Fn3466(m, bY+818864, eq, XR, XS, XT, XU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iO
	iP = 333
	if iO == 0 {
		e = d
		f = iP
		g = eq
		h = 0
		i = aO
		goto a
	}
	XV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iO)
	a = m.M
	XW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XW
	XX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XX
	iQ = 0
	XY = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(XY)+uint32(_consts[106])))
	X0 = Fn3468(m, XZ, b+68, -2147483647, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X0
	X1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, X1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wA = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < wA {
		goto do
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = wB
	if wB != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if iS == 0 {
		e = d
		f = iP
		g = iQ
		h = 0
		i = aO
		goto a
	}
	X2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X3 = m.G16
	X4 = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[154])))
	if X2 != X3 {
		goto iL
	}
	X5 = m.Env.PyDict_SetItem(m, d, wC, iS)
	a = m.M
	wD = X5
iM:
	wE = 0
	if wE <= wD {
		goto iN
	}
	e = d
	f = iP
	g = wE
	h = 0
	i = aO
	goto a
iL:
	X6 = m.Env.PyObject_SetItem(m, d, wC, iS)
	a = m.M
	wD = X6
	goto iM
iN:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wF = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < wF {
		goto dp
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = wG
	if wG != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
dp:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = er
	bZ = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[155])))
	X8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[58])))
	X9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	Ya = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[156])))
	iU = Fn3466(m, bZ+818880, er, X7, X8, X9, Ya)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iU
	if iU == er {
		goto a5
	}
	Yb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iU)
	a = m.M
	Yc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Yc
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Yd
	Ye = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[106])))
	wH = 0
	Yg = Fn3468(m, Yf, b+68, -2147483647, wH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Yg
	Yh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, Yh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wH
	iV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wI = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < wI {
		goto dq
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = wJ
	if wJ != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
dq:
	wK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wK
	iW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if iW == wK {
		goto a5
	}
	Yi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Yj = m.G16
	Yk = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[157])))
	if Yi != Yj {
		goto iO
	}
	Yl = m.Env.PyDict_SetItem(m, d, wL, iW)
	a = m.M
	wM = Yl
iP:
	wN = 0
	es = 1
	if wN <= wM {
		goto iQ
	}
	e = d
	f = 344
	g = wN
	h = 0
	i = es
	goto a
iO:
	Ym = m.Env.PyObject_SetItem(m, d, wL, iW)
	a = m.M
	wM = Ym
	goto iP
iQ:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wO = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < wO {
		goto dr
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = wP
	if wP != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
dr:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = et
	b0 = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[158])))
	Yo = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[58])))
	Yp = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	Yq = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[159])))
	iY = Fn3466(m, b0+818896, et, Yn, Yo, Yp, Yq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iY
	iZ = 353
	if iY == 0 {
		e = d
		f = iZ
		g = et
		h = 0
		i = es
		goto a
	}
	Yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iY)
	a = m.M
	Ys = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ys
	Yt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Yt
	i0 = 0
	Yu = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[106])))
	Yw = Fn3468(m, Yv, b+68, -2147483647, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Yw
	Yx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, Yx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wQ = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < wQ {
		goto ds
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = wR
	if wR != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i2 == 0 {
		e = d
		f = iZ
		g = i0
		h = 0
		i = es
		goto a
	}
	Yy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Yz = m.G16
	YA = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[160])))
	if Yy != Yz {
		goto iR
	}
	YB = m.Env.PyDict_SetItem(m, d, wS, i2)
	a = m.M
	wT = YB
iS:
	wU = 0
	if wU <= wT {
		goto iT
	}
	e = d
	f = iZ
	g = wU
	h = 0
	i = es
	goto a
iR:
	YC = m.Env.PyObject_SetItem(m, d, wS, i2)
	a = m.M
	wT = YC
	goto iS
iT:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wV = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < wV {
		goto dt
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = wW
	if wW != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
dt:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eu
	b1 = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[161])))
	YE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[58])))
	YF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	YG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[162])))
	i4 = Fn3466(m, b1+818912, eu, YD, YE, YF, YG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4
	if i4 == eu {
		goto a6
	}
	YH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i4)
	a = m.M
	YI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = YI
	YJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = YJ
	YK = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[106])))
	wX = 0
	YM = Fn3468(m, YL, b+68, -2147483647, wX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = YM
	YN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, YN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wX
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wY = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < wY {
		goto du
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = wZ
	if wZ != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
du:
	w0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w0
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i6 == w0 {
		goto a6
	}
	YO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	YP = m.G16
	YQ = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(YQ)+uint32(_consts[163])))
	if YO != YP {
		goto iU
	}
	YR = m.Env.PyDict_SetItem(m, d, w1, i6)
	a = m.M
	w2 = YR
iV:
	w3 = 0
	ev = 1
	if w3 <= w2 {
		goto iW
	}
	e = d
	f = 362
	g = w3
	h = 0
	i = ev
	goto a
iU:
	YS = m.Env.PyObject_SetItem(m, d, w1, i6)
	a = m.M
	w2 = YS
	goto iV
iW:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w4 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < w4 {
		goto dv
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = w5
	if w5 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
dv:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ew
	b2 = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[164])))
	YU = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[58])))
	YV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	YW = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[165])))
	i8 = Fn3466(m, b2+818928, ew, YT, YU, YV, YW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	i9 = 370
	if i8 == 0 {
		e = d
		f = i9
		g = ew
		h = 0
		i = ev
		goto a
	}
	YX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	YY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = YY
	YZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = YZ
	ja = 0
	Y0 = m.G1
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[106])))
	Y2 = Fn3468(m, Y1, b+68, -2147483647, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y2
	Y3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, Y3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	w6 = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < w6 {
		goto dw
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = w7
	if w7 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jc == 0 {
		e = d
		f = i9
		g = ja
		h = 0
		i = ev
		goto a
	}
	Y4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y5 = m.G16
	Y6 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[166])))
	if Y4 != Y5 {
		goto iX
	}
	Y7 = m.Env.PyDict_SetItem(m, d, w8, jc)
	a = m.M
	w9 = Y7
iY:
	xa = 0
	if xa <= w9 {
		goto iZ
	}
	e = d
	f = i9
	g = xa
	h = 0
	i = ev
	goto a
iX:
	Y8 = m.Env.PyObject_SetItem(m, d, w8, jc)
	a = m.M
	w9 = Y8
	goto iY
iZ:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xb = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < xb {
		goto dx
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = xc
	if xc != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
dx:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ex
	b3 = m.G1
	Y9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[167])))
	Za = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[58])))
	Zb = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	Zc = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[168])))
	je = Fn3466(m, b3+818944, ex, Y9, Za, Zb, Zc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je
	if je == ex {
		goto a7
	}
	Zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	Ze = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ze
	Zf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Zf
	Zg = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[106])))
	xd = 0
	Zi = Fn3468(m, Zh, b+68, -2147483647, xd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Zi
	Zj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, Zj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xd
	jf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xe = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < xe {
		goto dy
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = xf
	if xf != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
dy:
	xg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xg
	jg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jg == xg {
		goto a7
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Zl = m.G16
	Zm = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[169])))
	if Zk != Zl {
		goto i0
	}
	Zn = m.Env.PyDict_SetItem(m, d, xh, jg)
	a = m.M
	xi = Zn
i1:
	xj = 0
	ey = 1
	if xj <= xi {
		goto i2
	}
	e = d
	f = 375
	g = xj
	h = 0
	i = ey
	goto a
i0:
	Zo = m.Env.PyObject_SetItem(m, d, xh, jg)
	a = m.M
	xi = Zo
	goto i1
i2:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xk = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < xk {
		goto dz
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = xl
	if xl != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
dz:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ez
	b4 = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[170])))
	Zq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[58])))
	Zr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	Zs = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[171])))
	ji = Fn3466(m, b4+818960, ez, Zp, Zq, Zr, Zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ji
	jj = 384
	if ji == 0 {
		e = d
		f = jj
		g = ez
		h = 0
		i = ey
		goto a
	}
	Zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ji)
	a = m.M
	Zu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Zu
	Zv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Zv
	jk = 0
	Zw = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[106])))
	Zy = Fn3468(m, Zx, b+68, -2147483647, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Zy
	Zz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, Zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	xm = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < xm {
		goto dA
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = xn
	if xn != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jm == 0 {
		e = d
		f = jj
		g = jk
		h = 0
		i = ey
		goto a
	}
	ZA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZB = m.G16
	ZC = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(ZC)+uint32(_consts[172])))
	if ZA != ZB {
		goto i3
	}
	ZD = m.Env.PyDict_SetItem(m, d, xo, jm)
	a = m.M
	xp = ZD
i4:
	xq = 0
	if xq <= xp {
		goto i5
	}
	e = d
	f = jj
	g = xq
	h = 0
	i = ey
	goto a
i3:
	ZE = m.Env.PyObject_SetItem(m, d, xo, jm)
	a = m.M
	xp = ZE
	goto i4
i5:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xr = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < xr {
		goto dB
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = xs
	if xs != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
dB:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eA
	b5 = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[173])))
	ZG = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[58])))
	ZH = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	ZI = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[174])))
	jo = Fn3466(m, b5+818976, eA, ZF, ZG, ZH, ZI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jo
	if jo == eA {
		goto a8
	}
	ZJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	ZK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ZK
	ZL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZL
	ZM = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(ZM)+uint32(_consts[106])))
	xt = 0
	ZO = Fn3468(m, ZN, b+68, -2147483647, xt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ZO
	ZP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, ZP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xt
	jp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xu = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < xu {
		goto dC
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = xv
	if xv != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
dC:
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xw
	jq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jq == xw {
		goto a8
	}
	ZQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZR = m.G16
	ZS = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[175])))
	if ZQ != ZR {
		goto i6
	}
	ZT = m.Env.PyDict_SetItem(m, d, xx, jq)
	a = m.M
	xy = ZT
i7:
	xz = 0
	O = 1
	if xz <= xy {
		goto i8
	}
	e = d
	f = 394
	g = xz
	h = 0
	i = O
	goto a
i6:
	ZU = m.Env.PyObject_SetItem(m, d, xx, jq)
	a = m.M
	xy = ZU
	goto i7
i8:
	jr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xA = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < xA {
		goto dD
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = xB
	if xB != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
dD:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eB
	b6 = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[176])))
	ZW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[58])))
	ZX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	ZY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[177])))
	js = Fn3466(m, b6+818992, eB, ZV, ZW, ZX, ZY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = js
	jt = 401
	if js == 0 {
		e = d
		f = jt
		g = 0
		h = eB
		i = O
		goto a
	}
	ZZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, js)
	a = m.M
	Z0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z0
	Z1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z1
	ju = 0
	Z2 = m.G1
	Z3 = *(*int32)(unsafe.Add(a, uint32(Z2)+uint32(_consts[106])))
	Z4 = Fn3468(m, Z3, b+68, -2147483647, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z4
	Z5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, Z5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	xC = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < xC {
		goto dE
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = xD
	if xD != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	jw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jw == 0 {
		e = d
		f = jt
		g = 0
		h = ju
		i = O
		goto a
	}
	Z6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z7 = m.G16
	Z8 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(Z8)+uint32(_consts[178])))
	if Z6 != Z7 {
		goto i9
	}
	Z9 = m.Env.PyDict_SetItem(m, d, xE, jw)
	a = m.M
	xF = Z9
ja:
	xG = 0
	if xG <= xF {
		goto jb
	}
	e = d
	f = jt
	g = 0
	h = xG
	i = O
	goto a
i9:
	aaa = m.Env.PyObject_SetItem(m, d, xE, jw)
	a = m.M
	xF = aaa
	goto ja
jb:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xH = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < xH {
		goto dF
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = xI
	if xI != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
dF:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jy
	b7 = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[179])))
	aac = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[58])))
	aad = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	aae = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[180])))
	jz = Fn3466(m, b7+819008, jy, aab, aac, aad, aae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jz
	xJ = 409
	if jz == 0 {
		e = d
		f = xJ
		g = 0
		h = jy
		i = O
		goto a
	}
	aaf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jz)
	a = m.M
	aag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aah = m.G16
	aai = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[181])))
	xL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aag != aah {
		goto jc
	}
	aaj = m.Env.PyDict_SetItem(m, d, xK, xL)
	a = m.M
	xM = aaj
jd:
	xN = 0
	if xN <= xM {
		goto je
	}
	e = d
	f = xJ
	g = 0
	h = xN
	i = O
	goto a
jc:
	aak = m.Env.PyObject_SetItem(m, d, xK, xL)
	a = m.M
	xM = aak
	goto jd
je:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xO = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < xO {
		goto dG
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = xP
	if xP != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
dG:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jB
	b8 = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[182])))
	aam = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[58])))
	aan = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	aao = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[183])))
	jC = Fn3466(m, b8+819024, jB, aal, aam, aan, aao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jC
	xQ = 420
	if jC == 0 {
		e = d
		f = xQ
		g = 0
		h = jB
		i = O
		goto a
	}
	aap = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jC)
	a = m.M
	aaq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aar = m.G16
	aas = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(aas)+uint32(_consts[184])))
	xS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aaq != aar {
		goto jf
	}
	aat = m.Env.PyDict_SetItem(m, d, xR, xS)
	a = m.M
	xT = aat
jg:
	xU = 0
	if xU <= xT {
		goto jh
	}
	e = d
	f = xQ
	g = 0
	h = xU
	i = O
	goto a
jf:
	aau = m.Env.PyObject_SetItem(m, d, xR, xS)
	a = m.M
	xT = aau
	goto jg
jh:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	xV = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < xV {
		goto dH
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = xW
	if xW != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
dH:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jE
	b9 = m.G1
	aav = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[185])))
	aaw = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[58])))
	aax = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	aay = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[186])))
	jF = Fn3466(m, b9+819040, jE, aav, aaw, aax, aay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jF
	xX = 431
	if jF == 0 {
		e = d
		f = xX
		g = 0
		h = jE
		i = O
		goto a
	}
	aaz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	aaA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaB = m.G16
	aaC = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(aaC)+uint32(_consts[187])))
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aaA != aaB {
		goto ji
	}
	aaD = m.Env.PyDict_SetItem(m, d, xY, xZ)
	a = m.M
	x0 = aaD
jj:
	x1 = 0
	if x1 <= x0 {
		goto jk
	}
	e = d
	f = xX
	g = 0
	h = x1
	i = O
	goto a
ji:
	aaE = m.Env.PyObject_SetItem(m, d, xY, xZ)
	a = m.M
	x0 = aaE
	goto jj
jk:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x2 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < x2 {
		goto dI
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = x3
	if x3 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
dI:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eC
	ca = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[188])))
	aaG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[58])))
	aaH = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	aaI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[189])))
	jH = Fn3466(m, ca+819056, eC, aaF, aaG, aaH, aaI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH
	if jH == eC {
		goto a9
	}
	aaJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jH)
	a = m.M
	aaK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aaK
	aaL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aaL
	aaM = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(aaM)+uint32(_consts[106])))
	x4 = 0
	aaO = Fn3468(m, aaN, b+68, -2147483647, x4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aaO
	aaP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, aaP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x4
	jI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x5 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < x5 {
		goto dJ
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = x6
	if x6 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
dJ:
	x7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x7
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jJ == x7 {
		goto a9
	}
	aaQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaR = m.G16
	aaS = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[190])))
	if aaQ != aaR {
		goto jl
	}
	aaT = m.Env.PyDict_SetItem(m, d, x8, jJ)
	a = m.M
	x9 = aaT
jm:
	ya = 0
	eD = 1
	if ya <= x9 {
		goto jn
	}
	e = d
	f = 445
	g = ya
	h = 0
	i = eD
	goto a
jl:
	aaU = m.Env.PyObject_SetItem(m, d, x8, jJ)
	a = m.M
	x9 = aaU
	goto jm
jn:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yb = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < yb {
		goto dK
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = yc
	if yc != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
dK:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eE
	cb = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[191])))
	aaW = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[58])))
	aaX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	aaY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[192])))
	jL = Fn3466(m, cb+819072, eE, aaV, aaW, aaX, aaY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jL
	jM = 457
	if jL == 0 {
		e = d
		f = jM
		g = 0
		h = eE
		i = eD
		goto a
	}
	aaZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jL)
	a = m.M
	aa0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa0
	aa1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa1
	jN = 0
	aa2 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[106])))
	aa4 = Fn3468(m, aa3, b+68, -2147483647, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa4
	aa5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, aa5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	yd = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < yd {
		goto dL
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = ye
	if ye != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	jP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jP == 0 {
		e = d
		f = jM
		g = 0
		h = jN
		i = eD
		goto a
	}
	aa6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa7 = m.G16
	aa8 = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(aa8)+uint32(_consts[193])))
	if aa6 != aa7 {
		goto jo
	}
	aa9 = m.Env.PyDict_SetItem(m, d, yf, jP)
	a = m.M
	yg = aa9
jp:
	yh = 0
	if yh <= yg {
		goto jq
	}
	e = d
	f = jM
	g = 0
	h = yh
	i = eD
	goto a
jo:
	aba = m.Env.PyObject_SetItem(m, d, yf, jP)
	a = m.M
	yg = aba
	goto jp
jq:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yi = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < yi {
		goto dM
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = yj
	if yj != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
dM:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eF
	cc = m.G1
	abb = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[194])))
	abc = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[58])))
	abd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	abe = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[195])))
	jR = Fn3466(m, cc+819088, eF, abb, abc, abd, abe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jR
	if jR == eF {
		goto ba
	}
	abf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jR)
	a = m.M
	abg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = abg
	abh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abh
	abi = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[106])))
	yk = 0
	abk = Fn3468(m, abj, b+68, -2147483647, yk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = abk
	abl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3438(m, abl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yk
	jS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yl = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < yl {
		goto dN
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = ym
	if ym != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
dN:
	yn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yn
	jT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jT == yn {
		goto ba
	}
	abm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abn = m.G16
	abo = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[196])))
	if abm != abn {
		goto jr
	}
	abp = m.Env.PyDict_SetItem(m, d, yo, jT)
	a = m.M
	yp = abp
js:
	yq = 0
	jU = 1
	if yq <= yp {
		goto jt
	}
	e = d
	f = 470
	g = yq
	h = 0
	i = jU
	goto a
jr:
	abq = m.Env.PyObject_SetItem(m, d, yo, jT)
	a = m.M
	yp = abq
	goto js
jt:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yr = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < yr {
		goto dO
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = ys
	if ys != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
dO:
	yt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = yt
	jW = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jW
	yu = 479
	if jW == 0 {
		e = d
		f = yu
		g = 0
		h = yt
		i = jU
		goto a
	}
	yv = 0
	abr = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[197])))
	abt = m.G17
	abu = m.Env.PyDict_SetItem(m, jW, abs, abt)
	a = m.M
	if !(yv <= abu) {
		e = d
		f = yu
		g = 0
		h = yv
		i = jU
		goto a
	}
	yw = 0
	cd = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[198])))
	abw = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[58])))
	abx = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	aby = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[199])))
	jX = Fn3466(m, cd+819104, yw, abv, abw, abx, aby)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jX
	if jX == 0 {
		l = d
		n = 479
		o = yw
		goto b
	}
	abz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jX)
	a = m.M
	abA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(abA)+68)) = jY
	yx = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < yx {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = yx + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yy = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < yy {
		goto ac
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = yz
	if yz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	abB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abC = m.G16
	abD = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[200])))
	yB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if abB != abC {
		goto ju
	}
	abE = m.Env.PyDict_SetItem(m, d, yA, yB)
	a = m.M
	yC = abE
jv:
	yD = 0
	if yD <= yC {
		goto jw
	}
	e = d
	f = 479
	g = yD
	h = 0
	i = 1
	goto a
ju:
	abF = m.Env.PyObject_SetItem(m, d, yA, yB)
	a = m.M
	yC = abF
	goto jv
jw:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yE = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < yE {
		goto dP
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = yF
	if yF != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
dP:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j1
	ce = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[201])))
	abH = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[58])))
	abI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	abJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[202])))
	j2 = Fn3466(m, ce+819120, j1, abG, abH, abI, abJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j2
	if j2 == 0 {
		l = d
		n = 504
		o = j1
		goto b
	}
	abK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j2)
	a = m.M
	abL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abM = m.G16
	abN = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(abN)+uint32(_consts[203])))
	yH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if abL != abM {
		goto jx
	}
	abO = m.Env.PyDict_SetItem(m, d, yG, yH)
	a = m.M
	yI = abO
jy:
	yJ = 0
	if yJ <= yI {
		goto jz
	}
	e = d
	f = 504
	g = yJ
	h = 0
	i = 1
	goto a
jx:
	abP = m.Env.PyObject_SetItem(m, d, yG, yH)
	a = m.M
	yI = abP
	goto jy
jz:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yK = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < yK {
		goto dQ
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = yL
	if yL != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
dQ:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j4
	cf = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[204])))
	abR = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[58])))
	abS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	abT = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[205])))
	j5 = Fn3466(m, cf+819136, j4, abQ, abR, abS, abT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j5
	if j5 == 0 {
		l = d
		n = 511
		o = j4
		goto b
	}
	abU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j5)
	a = m.M
	abV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abW = m.G16
	abX = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(abX)+uint32(_consts[206])))
	yN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if abV != abW {
		goto jA
	}
	abY = m.Env.PyDict_SetItem(m, d, yM, yN)
	a = m.M
	yO = abY
jB:
	yP = 0
	if yP <= yO {
		goto jC
	}
	e = d
	f = 511
	g = yP
	h = 0
	i = 1
	goto a
jA:
	abZ = m.Env.PyObject_SetItem(m, d, yM, yN)
	a = m.M
	yO = abZ
	goto jB
jC:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yQ = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < yQ {
		goto dR
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = yR
	if yR != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
dR:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j7
	cg = m.G1
	ab0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[207])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[58])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[208])))
	j8 = Fn3466(m, cg+819152, j7, ab0, ab1, ab2, ab3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j8
	if j8 == 0 {
		l = d
		n = 522
		o = j7
		goto b
	}
	ab4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j8)
	a = m.M
	ab5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab6 = m.G16
	ab7 = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(ab7)+uint32(_consts[209])))
	yT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab5 != ab6 {
		goto jD
	}
	ab8 = m.Env.PyDict_SetItem(m, d, yS, yT)
	a = m.M
	yU = ab8
jE:
	yV = 0
	if yV <= yU {
		goto jF
	}
	e = d
	f = 522
	g = yV
	h = 0
	i = 1
	goto a
jD:
	ab9 = m.Env.PyObject_SetItem(m, d, yS, yT)
	a = m.M
	yU = ab9
	goto jE
jF:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yW = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < yW {
		goto dS
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = yX
	if yX != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
dS:
	yY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yY
	ka = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ka
	if ka == 0 {
		l = d
		n = 547
		o = yY
		goto b
	}
	yZ = 0
	ch = 1
	kb = 547
	aca = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[210])))
	acc = m.G5
	acd = m.Env.PyDict_SetItem(m, ka, acb, acc)
	a = m.M
	if !(yZ <= acd) {
		e = d
		f = kb
		g = 0
		h = yZ
		i = ch
		goto a
	}
	y0 = 0
	ci = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[211])))
	acf = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[58])))
	acg = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[1])))
	ach = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[212])))
	kc = Fn3466(m, ci+819168, y0, ace, acf, acg, ach)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kc
	if kc == 0 {
		e = d
		f = kb
		g = 0
		h = y0
		i = ch
		goto a
	}
	aci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kc)
	a = m.M
	acj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(acj)+68)) = kd
	y1 = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < y1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(kd))) = y1 + 1
	ke = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y2 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < y2 {
		goto ad
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = y3
	if y3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ack = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acl = m.G16
	acm = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(acm)+uint32(_consts[213])))
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ack != acl {
		goto jG
	}
	acn = m.Env.PyDict_SetItem(m, d, y4, y5)
	a = m.M
	y6 = acn
jH:
	y7 = 0
	if y7 <= y6 {
		goto jI
	}
	e = d
	f = kb
	g = 0
	h = y7
	i = ch
	goto a
jG:
	aco = m.Env.PyObject_SetItem(m, d, y4, y5)
	a = m.M
	y6 = aco
	goto jH
jI:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y8 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < y8 {
		goto dT
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = y9
	if y9 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
dT:
	za = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = za
	kg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kg
	zb = 564
	if kg == 0 {
		e = d
		f = zb
		g = 0
		h = za
		i = ch
		goto a
	}
	zc = 0
	acp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[210])))
	acr = m.G5
	acs = m.Env.PyDict_SetItem(m, kg, acq, acr)
	a = m.M
	if !(zc <= acs) {
		e = d
		f = zb
		g = 0
		h = zc
		i = ch
		goto a
	}
	zd = 0
	cj = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[214])))
	acu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[58])))
	acv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	acw = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[215])))
	kh = Fn3466(m, cj+819184, zd, act, acu, acv, acw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kh
	if kh == 0 {
		l = d
		n = 564
		o = zd
		goto b
	}
	acx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kh)
	a = m.M
	acy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(acy)+68)) = ki
	ze = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < ze {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ki))) = ze + 1
	kj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zf = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < zf {
		goto ae
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = zg
	if zg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	acz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acA = m.G16
	acB = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[216])))
	zi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if acz != acA {
		goto jJ
	}
	acC = m.Env.PyDict_SetItem(m, d, zh, zi)
	a = m.M
	zj = acC
jK:
	zk = 0
	if zk <= zj {
		goto jL
	}
	e = d
	f = 564
	g = zk
	h = 0
	i = 1
	goto a
jJ:
	acD = m.Env.PyObject_SetItem(m, d, zh, zi)
	a = m.M
	zj = acD
	goto jK
jL:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zl = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < zl {
		goto dU
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = zm
	if zm != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
dU:
	zn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zn
	zo = m.G1
	acE = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[53])))
	acF = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[4])))
	acG = m.G8
	kl = Fn3464(m, acG, acE, acF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kl
	if kl == 0 {
		l = d
		n = 81
		o = zn
		goto b
	}
	acH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kl)
	a = m.M
	zp = 0
	ck = 1
	zq = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[1])))
	acJ = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[53])))
	acK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acL = m.Env.PyDict_SetItem(m, acI, acJ, acK)
	a = m.M
	if !(zp <= acL) {
		e = d
		f = 81
		g = zp
		h = 0
		i = ck
		goto a
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zr = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < zr {
		goto dV
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = zs
	if zs != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
dV:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kn
	zt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < zt {
		goto dW
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = zu
	if zu != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
dW:
	acM = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[23])))
	cl = Fn3465(m, acN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	eG = 592
	if cl == 0 {
		dE = eG
		dF = kn
		dG = ck
		goto p
	}
	acO = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[217])))
	acP = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	zw = *(*int32)(unsafe.Add(a, uint32(acP)+72))
	if zw == 0 {
		goto jM
	}
	acQ = m.T0[zw].(func(*base.Module, int32, int32) int32)(m, cl, zv)
	a = m.M
	ko = acQ
jN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ko
	if ko == 0 {
		pC = eG
		pD = kn
		pE = ck
		goto F
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zx = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < zx {
		goto dX
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = zy
	if zy != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kq
	zz = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < zz {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = zz + 1
jO:
	acS = m.G1
	acT = *(*int32)(unsafe.Add(a, uint32(acS)+uint32(_consts[53])))
	kr = Fn3465(m, acT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kr
	if kr == 0 {
		y = eG
		z = ck
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kr
	acU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = acU
	acV = m.G1
	acW = *(*int32)(unsafe.Add(a, uint32(acV)+uint32(_consts[218])))
	zA = 0
	eH = m.Env.PyObject_VectorcallMethod(m, acW, b+64, int32(-2147483646), zA)
	a = m.M
	acX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3438(m, acX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zA
	ks = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zB = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < zB {
		goto dY
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = zC
	if zC != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zD = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < zD {
		goto dZ
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = zE
	if zE != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
dZ:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	if eH == a9 {
		NR = eG
		goto bb
	}
	zF = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < zF {
		goto d0
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = zG
	if zG != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
d0:
	eI = 595
	acY = m.G1
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[53])))
	ba = Fn3465(m, acZ)
	a = m.M
	if ba == 0 {
		NR = eI
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	eJ = 1
	zH = m.Env.PyTuple_FromArray(m, b+64, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zH
	if zH != 0 {
		goto jP
	}
	e = ba
	f = eI
	g = a9
	h = 0
	i = eJ
	goto a
jM:
	acR = m.Env.PyObject_GetAttr(m, cl, zv)
	a = m.M
	ko = acR
	goto jN
jP:
	zI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < zI {
		goto d1
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = zJ
	if zJ != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
d1:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < zK {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = zK + 1
jQ:
	zL = Fn3461(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = zL
	if zL == 0 {
		e = aP
		f = eI
		g = a9
		h = 0
		i = eJ
		goto a
	}
	zM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < zM {
		goto d2
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = zN
	if zN != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
d2:
	ku = 0
	ac0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = Fn3462(m, ac0)
	a = m.M
	if P == ku {
		e = ku
		f = eI
		g = a9
		h = ku
		i = eJ
		goto a
	}
	kv = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zO = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[54])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[58])))
	ac3 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[219])))
	kw = Fn3463(m, P, ac1, zO, zO, ac2, ac3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kw
	if kw == 0 {
		zP = 0
		D = P
		E = 595
		F = zP
		G = zP
		H = 1
		goto i
	}
	ac4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac4 == kx {
		eK = kx
		goto d3
	}
	zQ = 0
	ac5 = m.G1
	ac6 = m.Env.PyDict_SetItemString(m, kw, ac5+96764, kx)
	a = m.M
	if zQ <= ac6 {
		goto jR
	}
	z3 = 595
	z4 = zQ
	z5 = 1
jS:
	e = P
	f = z3
	g = z4
	h = 0
	i = z5
	goto a
jT:
	adj = m.G1
	adk = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[54])))
	adl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kD = Fn3464(m, P, adk, adl, adm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kD
	z6 = 595
	if kD != 0 {
		goto jU
	}
	e = P
	f = z6
	g = kC
	h = 0
	i = eM
	goto a
d3:
	zR = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < zR {
		goto d4
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = zS
	if zS != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
d4:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ky
	ac8 = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(ac8)+uint32(_consts[24])))
	eL = Fn3465(m, ac9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = 1
	zT = 601
	if eL == ky {
		pA = zT
		pB = ky
		goto G
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ada = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	adb = m.G16
	adc = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(adc)+uint32(_consts[78])))
	if ada != adb {
		goto jV
	}
	add = m.Env.PyDict_SetItem(m, kz, zU, eL)
	a = m.M
	zV = add
jW:
	zW = 0
	if zV < zW {
		pA = zT
		pB = zW
		goto G
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zX = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < zX {
		goto d5
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = zY
	if zY != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adf = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	adg = m.G16
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[4])))
	z1 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[42])))
	if adf != adg {
		goto jX
	}
	adh = m.Env.PyDict_SetItem(m, kB, z1, z0)
	a = m.M
	z2 = adh
jY:
	kC = 0
	if kC <= z2 {
		goto jT
	}
	z3 = 602
	z4 = kC
	z5 = eM
	goto jS
jR:
	ac7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eK = ac7
	goto d3
jV:
	ade = m.Env.PyObject_SetItem(m, kz, zU, eL)
	a = m.M
	zV = ade
	goto jW
jX:
	adi = m.Env.PyObject_SetItem(m, kB, z1, z0)
	a = m.M
	z2 = adi
	goto jY
jU:
	adn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	z7 = 0
	z8 = m.G1
	ado = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[1])))
	adp = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[54])))
	adq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	adr = m.Env.PyDict_SetItem(m, ado, adp, adq)
	a = m.M
	if adr < z7 {
		pA = z6
		pB = z7
		goto G
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z9 = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < z9 {
		goto d6
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = Aa
	if Aa != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ab = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < Ab {
		goto d7
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = Ac
	if Ac != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Ad {
		goto d8
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Ae
	if Ae != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
d8:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Af = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < Af {
		goto d9
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = Ag
	if Ag != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
d9:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	ads = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[53])))
	kH = Fn3465(m, adt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kH
	Ah = 605
	if kH == eN {
		NN = eN
		NO = Ah
		NP = eM
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kH
	Ai = 1
	kI = 0
	I = m.Env.PyTuple_FromArray(m, b+64, Ai)
	a = m.M
	if I == kI {
		e = eN
		f = Ah
		g = kI
		h = kI
		i = Ai
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Aj = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < Aj {
		goto ea
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = Ak
	if Ak != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	Al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Al {
		Am = I
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Al + 1
	adu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Am = adu
jZ:
	An = Fn3461(m, Am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = An
	if An == 0 {
		Ao = 0
		D = I
		E = 605
		F = Ao
		G = Ao
		H = 1
		goto i
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ap = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < Ap {
		goto eb
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = Aq
	if Aq != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
eb:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eO
	adv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kL = Fn3462(m, adv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kL
	cm = 1
	if kL == eO {
		pz = eO
		goto H
	}
	kM = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ar = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[220])))
	adx = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[58])))
	ady = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[221])))
	kN = Fn3463(m, kL, adw, Ar, Ar, adx, ady)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kN
	if kN == 0 {
		pz = eO
		goto H
	}
	adz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if adz == I {
		goto j0
	}
	As = 0
	adA = m.G1
	adB = m.Env.PyDict_SetItemString(m, kN, adA+96764, I)
	a = m.M
	if adB < As {
		pz = As
		goto H
	}
j0:
	At = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < At {
		goto ec
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Au
	if Au != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ec:
	Av = 611
	adC = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[21])))
	aQ = Fn3465(m, adD)
	a = m.M
	if aQ == 0 {
		B = Av
		C = cm
		goto f
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	adE = *(*int32)(unsafe.Add(a, uint32(kO)+4))
	adF = m.G16
	adG = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[78])))
	if adE != adF {
		goto j1
	}
	adH = m.Env.PyDict_SetItem(m, kO, Aw, aQ)
	a = m.M
	Ax = adH
j2:
	Ay = 0
	if Ay <= Ax {
		goto j3
	}
	e = aQ
	f = Av
	g = 0
	h = Ay
	i = cm
	goto a
j1:
	adI = m.Env.PyObject_SetItem(m, kO, Aw, aQ)
	a = m.M
	Ax = adI
	goto j2
j3:
	Az = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Az {
		goto ed
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = AA
	if AA != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ed:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	adJ = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	adK = m.G16
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[4])))
	AD = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[42])))
	if adJ != adK {
		goto j4
	}
	adL = m.Env.PyDict_SetItem(m, kP, AD, AC)
	a = m.M
	AE = adL
j5:
	kQ = 0
	if kQ <= AE {
		goto j6
	}
	r = kQ
	s = 612
	t = cm
	goto d
j4:
	adM = m.Env.PyObject_SetItem(m, kP, AD, AC)
	a = m.M
	AE = adM
	goto j5
j6:
	adN = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adP = *(*int32)(unsafe.Add(a, uint32(adN)+uint32(_consts[220])))
	adQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR = Fn3464(m, adO, adP, adQ, adR)
	a = m.M
	if aR == 0 {
		AF = 0
		e = kQ
		f = 605
		g = AF
		h = AF
		i = cm
		goto a
	}
	adS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	AG = 0
	AH = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[1])))
	adU = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[220])))
	adV = m.Env.PyDict_SetItem(m, adT, adU, aR)
	a = m.M
	if !(AG <= adV) {
		NL = aR
		NM = AG
		goto bd
	}
	AI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < AI {
		goto ee
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = AJ
	if AJ != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ee:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	AK = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < AK {
		goto ef
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = AL
	if AL != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	AM = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < AM {
		goto eg
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = AN
	if AN != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AO = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < AO {
		goto eh
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = AP
	if AP != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
eh:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kU
	kV = m.Env.PyList_New(m, kU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kV
	if kV == 0 {
		aD = 615
		aE = kU
		goto k
	}
	AQ = 0
	AR = m.G1
	adW = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[1])))
	adX = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[222])))
	adY = m.Env.PyDict_SetItem(m, adW, adX, kV)
	a = m.M
	if !(AQ <= adY) {
		r = AQ
		s = 615
		t = 1
		goto d
	}
	kW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AS = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < AS {
		goto ei
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = AT
	if AT != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
ei:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kX
	eP = m.G1
	adZ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[4])))
	AU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[223])))
	ad0 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[58])))
	ad1 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[224])))
	cn = Fn3463(m, kX, adZ, AU, AU, ad0, ad1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	if cn == 0 {
		aD = 618
		aE = kX
		goto k
	}
	ad2 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ad3 = m.G16
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[225])))
	AX = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[42])))
	if ad2 != ad3 {
		goto j7
	}
	ad4 = m.Env.PyDict_SetItem(m, cn, AX, AW)
	a = m.M
	AY = ad4
j8:
	AZ = 0
	k = 1
	if AZ <= AY {
		goto j9
	}
	r = AZ
	s = 622
	t = k
	goto d
j7:
	ad5 = m.Env.PyObject_SetItem(m, cn, AX, AW)
	a = m.M
	AY = ad5
	goto j8
j9:
	co = m.G1
	ad6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[226])))
	ad7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[58])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[227])))
	kY = Fn3466(m, co+819200, 0, ad6, ad7, ad8, ad9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kY
	if kY == 0 {
		kZ = 0
		e = kZ
		f = 624
		g = kZ
		h = kZ
		i = k
		goto a
	}
	aea = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kY)
	a = m.M
	aeb = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k0 = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(aec)+64)) = k0
	A0 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < A0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(k0))) = A0 + 1
ka:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aed = *(*int32)(unsafe.Add(a, uint32(k1)+4))
	aee = m.G16
	aef = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[65])))
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aed != aee {
		goto kb
	}
	aeg = m.Env.PyDict_SetItem(m, k1, A1, A2)
	a = m.M
	A3 = aeg
kc:
	if 0 <= A3 {
		goto kd
	}
	k2 = 0
	e = k2
	f = 624
	g = k2
	h = k2
	i = k
	goto a
kb:
	aeh = m.Env.PyObject_SetItem(m, k1, A1, A2)
	a = m.M
	A3 = aeh
	goto kc
kd:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < A4 {
		goto ej
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = A5
	if A5 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
ej:
	A6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A6
	cp = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[229])))
	aej = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[58])))
	aek = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	ael = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[230])))
	k4 = Fn3466(m, cp+819216, A6, aei, aej, aek, ael)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k4
	if k4 == 0 {
		k5 = 0
		e = k5
		f = 630
		g = k5
		h = k5
		i = k
		goto a
	}
	aem = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k4)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aen = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	aeo = m.G16
	aep = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(aep)+uint32(_consts[74])))
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aen != aeo {
		goto ke
	}
	aeq = m.Env.PyDict_SetItem(m, k6, A7, A8)
	a = m.M
	A9 = aeq
kf:
	if 0 <= A9 {
		goto kg
	}
	k7 = 0
	e = k7
	f = 630
	g = k7
	h = k7
	i = k
	goto a
ke:
	aer = m.Env.PyObject_SetItem(m, k6, A7, A8)
	a = m.M
	A9 = aer
	goto kf
kg:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ba = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < Ba {
		goto ek
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = Bb
	if Bb != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
ek:
	Bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Bc
	k9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k9
	if k9 == Bc {
		goto I
	}
	aes = m.G1
	aet = *(*int32)(unsafe.Add(a, uint32(aes)+uint32(_consts[231])))
	aeu = m.G18
	aev = m.Env.PyDict_SetItem(m, k9, aet, aeu)
	a = m.M
	if aev < 0 {
		goto I
	}
	cq = m.G1
	Bd = 0
	aew = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[232])))
	aex = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[58])))
	aey = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	aez = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[233])))
	la = Fn3466(m, cq+819232, Bd, aew, aex, aey, aez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = la
	if la == Bd {
		goto I
	}
	aeA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, la)
	a = m.M
	aeB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aeB)+68)) = lb
	Be = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < Be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(lb))) = Be + 1
	lc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Bf = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < Bf {
		goto af
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = Bg
	if Bg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ld = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeC = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	aeD = m.G16
	aeE = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(aeE)+uint32(_consts[234])))
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aeC != aeD {
		goto kh
	}
	aeF = m.Env.PyDict_SetItem(m, ld, Bh, Bi)
	a = m.M
	Bj = aeF
ki:
	if 0 <= Bj {
		goto kj
	}
	le = 0
	e = le
	f = 634
	g = le
	h = le
	i = k
	goto a
kh:
	aeG = m.Env.PyObject_SetItem(m, ld, Bh, Bi)
	a = m.M
	Bj = aeG
	goto ki
kj:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bk = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < Bk {
		goto el
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = Bl
	if Bl != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
el:
	Bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bm
	lg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lg
	if lg == Bm {
		goto J
	}
	aeH = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(aeH)+uint32(_consts[231])))
	aeJ = m.G18
	aeK = m.Env.PyDict_SetItem(m, lg, aeI, aeJ)
	a = m.M
	if aeK < 0 {
		goto J
	}
	cr = m.G1
	Bn = 0
	aeL = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[235])))
	aeM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[58])))
	aeN = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	aeO = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[236])))
	lh = Fn3466(m, cr+819248, Bn, aeL, aeM, aeN, aeO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lh
	if lh == Bn {
		goto J
	}
	aeP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lh)
	a = m.M
	aeQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	li = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aeQ)+68)) = li
	Bo = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < Bo {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(li))) = Bo + 1
	lj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bp = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < Bp {
		goto ag
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = Bq
	if Bq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	lk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeR = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	aeS = m.G16
	aeT = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[237])))
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aeR != aeS {
		goto kk
	}
	aeU = m.Env.PyDict_SetItem(m, lk, Br, Bs)
	a = m.M
	Bt = aeU
kl:
	if 0 <= Bt {
		goto km
	}
	ll = 0
	e = ll
	f = 655
	g = ll
	h = ll
	i = k
	goto a
kk:
	aeV = m.Env.PyObject_SetItem(m, lk, Br, Bs)
	a = m.M
	Bt = aeV
	goto kl
km:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Bu = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Bu {
		goto em
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Bv
	if Bv != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
em:
	Bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Bw
	ln = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ln
	if ln == Bw {
		goto K
	}
	aeW = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[231])))
	aeY = m.G18
	aeZ = m.Env.PyDict_SetItem(m, ln, aeX, aeY)
	a = m.M
	if aeZ < 0 {
		goto K
	}
	cs = m.G1
	Bx = 0
	ae0 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[238])))
	ae1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[58])))
	ae2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	ae3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[239])))
	lo = Fn3466(m, cs+819264, Bx, ae0, ae1, ae2, ae3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lo
	if lo == Bx {
		goto K
	}
	ae4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lo)
	a = m.M
	ae5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ae5)+68)) = lp
	By = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < By {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(lp))) = By + 1
	lq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Bz = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < Bz {
		goto ah
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = BA
	if BA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae6 = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	ae7 = m.G16
	ae8 = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(ae8)+uint32(_consts[240])))
	BC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae6 != ae7 {
		goto kn
	}
	ae9 = m.Env.PyDict_SetItem(m, lr, BB, BC)
	a = m.M
	BD = ae9
ko:
	if 0 <= BD {
		goto kp
	}
	ls = 0
	e = ls
	f = 672
	g = ls
	h = ls
	i = k
	goto a
kn:
	afa = m.Env.PyObject_SetItem(m, lr, BB, BC)
	a = m.M
	BD = afa
	goto ko
kp:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	BE = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < BE {
		goto en
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = BF
	if BF != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
en:
	BG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BG
	lu = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lu
	if lu == BG {
		goto L
	}
	afb = m.G1
	afc = *(*int32)(unsafe.Add(a, uint32(afb)+uint32(_consts[231])))
	afd = m.G18
	afe = m.Env.PyDict_SetItem(m, lu, afc, afd)
	a = m.M
	if afe < 0 {
		goto L
	}
	ct = m.G1
	BH = 0
	aff = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[241])))
	afg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[58])))
	afh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	afi = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[242])))
	lv = Fn3466(m, ct+819280, BH, aff, afg, afh, afi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lv
	if lv == BH {
		goto L
	}
	afj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lv)
	a = m.M
	afk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(afk)+68)) = lw
	BI = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < BI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = BI + 1
	lx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	BJ = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < BJ {
		goto ai
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = BK
	if BK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ly = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afl = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	afm = m.G16
	afn = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[243])))
	BM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afl != afm {
		goto kq
	}
	afo = m.Env.PyDict_SetItem(m, ly, BL, BM)
	a = m.M
	BN = afo
kr:
	if 0 <= BN {
		goto ks
	}
	lz = 0
	e = lz
	f = 691
	g = lz
	h = lz
	i = k
	goto a
kq:
	afp = m.Env.PyObject_SetItem(m, ly, BL, BM)
	a = m.M
	BN = afp
	goto kr
ks:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BO = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < BO {
		goto eo
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = BP
	if BP != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
eo:
	BQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = BQ
	cu = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[244])))
	afr = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[58])))
	afs = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	aft = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[245])))
	lB = Fn3466(m, cu+819296, BQ, afq, afr, afs, aft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lB
	if lB == 0 {
		lC = 0
		e = lC
		f = 710
		g = lC
		h = lC
		i = k
		goto a
	}
	afu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lB)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afv = *(*int32)(unsafe.Add(a, uint32(lD)+4))
	afw = m.G16
	afx = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[246])))
	BS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afv != afw {
		goto kt
	}
	afy = m.Env.PyDict_SetItem(m, lD, BR, BS)
	a = m.M
	BT = afy
ku:
	if 0 <= BT {
		goto kv
	}
	lE = 0
	e = lE
	f = 710
	g = lE
	h = lE
	i = k
	goto a
kt:
	afz = m.Env.PyObject_SetItem(m, lD, BR, BS)
	a = m.M
	BT = afz
	goto ku
kv:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BU = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < BU {
		goto ep
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = BV
	if BV != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
ep:
	BW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = BW
	lG = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lG
	if lG == BW {
		goto M
	}
	afA = m.G1
	afB = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[231])))
	afC = m.G18
	afD = m.Env.PyDict_SetItem(m, lG, afB, afC)
	a = m.M
	if afD < 0 {
		goto M
	}
	cv = m.G1
	BX = 0
	afE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[247])))
	afF = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[58])))
	afG = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	afH = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[248])))
	lH = Fn3466(m, cv+819312, BX, afE, afF, afG, afH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lH
	if lH == BX {
		goto M
	}
	afI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lH)
	a = m.M
	afJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(afJ)+68)) = lI
	BY = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < BY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(lI))) = BY + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BZ = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < BZ {
		goto aj
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = B0
	if B0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afK = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	afL = m.G16
	afM = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(afM)+uint32(_consts[249])))
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if afK != afL {
		goto kw
	}
	afN = m.Env.PyDict_SetItem(m, lK, B1, B2)
	a = m.M
	B3 = afN
kx:
	if 0 <= B3 {
		goto ky
	}
	lL = 0
	e = lL
	f = 725
	g = lL
	h = lL
	i = k
	goto a
kw:
	afO = m.Env.PyObject_SetItem(m, lK, B1, B2)
	a = m.M
	B3 = afO
	goto kx
ky:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B4 = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < B4 {
		goto eq
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = B5
	if B5 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
eq:
	B6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B6
	lN = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lN
	if lN == B6 {
		goto N
	}
	afP = m.G1
	afQ = *(*int32)(unsafe.Add(a, uint32(afP)+uint32(_consts[231])))
	afR = m.G18
	afS = m.Env.PyDict_SetItem(m, lN, afQ, afR)
	a = m.M
	if afS < 0 {
		goto N
	}
	cw = m.G1
	B7 = 0
	afT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[250])))
	afU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[58])))
	afV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	afW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[251])))
	lO = Fn3466(m, cw+819328, B7, afT, afU, afV, afW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lO
	if lO == B7 {
		goto N
	}
	afX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lO)
	a = m.M
	afY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(afY)+68)) = lP
	B8 = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < B8 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(lP))) = B8 + 1
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B9 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < B9 {
		goto ak
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = Ca
	if Ca != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afZ = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	af0 = m.G16
	af1 = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[252])))
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afZ != af0 {
		goto kz
	}
	af2 = m.Env.PyDict_SetItem(m, lR, Cb, Cc)
	a = m.M
	Cd = af2
kA:
	if 0 <= Cd {
		goto kB
	}
	lS = 0
	e = lS
	f = 729
	g = lS
	h = lS
	i = k
	goto a
kz:
	af3 = m.Env.PyObject_SetItem(m, lR, Cb, Cc)
	a = m.M
	Cd = af3
	goto kA
kB:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ce = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < Ce {
		goto er
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = Cf
	if Cf != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
er:
	Cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Cg
	lU = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lU
	if lU == Cg {
		goto O
	}
	af4 = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[231])))
	af6 = m.G18
	af7 = m.Env.PyDict_SetItem(m, lU, af5, af6)
	a = m.M
	if af7 < 0 {
		goto O
	}
	cx = m.G1
	Ch = 0
	af8 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[253])))
	af9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[58])))
	aga = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[1])))
	agb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[254])))
	lV = Fn3466(m, cx+819344, Ch, af8, af9, aga, agb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lV
	if lV == Ch {
		goto O
	}
	agc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lV)
	a = m.M
	agd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(agd)+68)) = lW
	Ci = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < Ci {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(lW))) = Ci + 1
	lX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Cj = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < Cj {
		goto al
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = Ck
	if Ck != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	age = *(*int32)(unsafe.Add(a, uint32(lY)+4))
	agf = m.G16
	agg = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(agg)+uint32(_consts[255])))
	Cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if age != agf {
		goto kC
	}
	agh = m.Env.PyDict_SetItem(m, lY, Cl, Cm)
	a = m.M
	Cn = agh
kD:
	if 0 <= Cn {
		goto kE
	}
	lZ = 0
	e = lZ
	f = 734
	g = lZ
	h = lZ
	i = k
	goto a
kC:
	agi = m.Env.PyObject_SetItem(m, lY, Cl, Cm)
	a = m.M
	Cn = agi
	goto kD
kE:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Co = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Co {
		goto es
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Cp
	if Cp != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
es:
	Cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Cq
	l2 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	if l2 == Cq {
		goto P
	}
	agj = m.G1
	agk = *(*int32)(unsafe.Add(a, uint32(agj)+uint32(_consts[231])))
	agl = m.G18
	agm = m.Env.PyDict_SetItem(m, l2, agk, agl)
	a = m.M
	if agm < 0 {
		goto P
	}
	cy = m.G1
	Cr = 0
	agn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[256])))
	ago = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[58])))
	agp = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	agq = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[257])))
	l3 = Fn3466(m, cy+819360, Cr, agn, ago, agp, agq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	if l3 == Cr {
		goto P
	}
	agr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l3)
	a = m.M
	ags = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ags)+68)) = l4
	Cs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < Cs {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Cs + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ct = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < Ct {
		goto am
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = Cu
	if Cu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agt = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	agu = m.G16
	agv = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(agv)+uint32(_consts[258])))
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if agt != agu {
		goto kF
	}
	agw = m.Env.PyDict_SetItem(m, l6, Cv, Cw)
	a = m.M
	Cx = agw
kG:
	if 0 <= Cx {
		goto kH
	}
	l7 = 0
	e = l7
	f = 738
	g = l7
	h = l7
	i = k
	goto a
kF:
	agx = m.Env.PyObject_SetItem(m, l6, Cv, Cw)
	a = m.M
	Cx = agx
	goto kG
kH:
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Cy = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < Cy {
		goto et
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = Cz
	if Cz != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
et:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	agy = m.G1
	agz = *(*int32)(unsafe.Add(a, uint32(agy)+uint32(_consts[23])))
	cz = Fn3465(m, agz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cz
	l9 = 742
	if cz == eQ {
		dE = l9
		dF = eQ
		dG = k
		goto p
	}
	agA = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[259])))
	agB = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	CB = *(*int32)(unsafe.Add(a, uint32(agB)+72))
	if CB == 0 {
		goto kI
	}
	agC = m.T0[CB].(func(*base.Module, int32, int32) int32)(m, cz, CA)
	a = m.M
	ma = agC
kJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ma
	if ma == 0 {
		pC = l9
		pD = eQ
		pE = k
		goto F
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	CC = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < CC {
		goto eu
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = CD
	if CD != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, mb)
	a = m.M
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	agE = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	agG = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[260])))
	CE = m.Env.PyObject_HasAttrWithError(m, agF, agG)
	a = m.M
	if CE == -1 {
		bl = l9
		bm = k
		goto m
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CF = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < CF {
		goto ev
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = CG
	if CG != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
ev:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	if CE == cA {
		goto kK
	}
	md = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = md
	eR = 743
	if md == 0 {
		dE = eR
		dF = cA
		dG = k
		goto p
	}
	agH = m.G1
	agI = *(*int32)(unsafe.Add(a, uint32(agH)+uint32(_consts[231])))
	agJ = m.G18
	agK = m.Env.PyDict_SetItem(m, md, agI, agJ)
	a = m.M
	if agK < 0 {
		y = eR
		z = k
		goto e
	}
	cB = m.G1
	CH = 0
	agL = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[261])))
	agM = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[58])))
	agN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	agO = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[262])))
	me = Fn3466(m, cB+819376, CH, agL, agM, agN, agO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = me
	if me == CH {
		y = eR
		z = k
		goto e
	}
	agP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, me)
	a = m.M
	agQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(agQ)+68)) = mf
	CI = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < CI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(mf))) = CI + 1
	mg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CJ = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < CJ {
		goto an
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = CK
	if CK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	mh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agR = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	agS = m.G16
	agT = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(agT)+uint32(_consts[263])))
	CM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if agR != agS {
		goto kL
	}
	agU = m.Env.PyDict_SetItem(m, mh, CL, CM)
	a = m.M
	CN = agU
kM:
	if CN < 0 {
		bl = eR
		bm = k
		goto m
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	CO = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < CO {
		goto ew
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = CP
	if CP != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
kK:
	agW = m.G1
	agX = *(*int32)(unsafe.Add(a, uint32(agW)+uint32(_consts[23])))
	mj = Fn3465(m, agX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mj
	CQ = 747
	if mj == 0 {
		dE = CQ
		dF = cA
		dG = k
		goto p
	}
	agY = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(agY)+uint32(_consts[264])))
	CR = m.Env.PyObject_HasAttrWithError(m, mj, agZ)
	a = m.M
	if CR != -1 {
		goto kN
	}
	CS = 0
	e = CS
	f = CQ
	g = CS
	h = cA
	i = k
	goto a
kI:
	agD = m.Env.PyObject_GetAttr(m, cz, CA)
	a = m.M
	ma = agD
	goto kJ
kL:
	agV = m.Env.PyObject_SetItem(m, mh, CL, CM)
	a = m.M
	CN = agV
	goto kM
kN:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	CT = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < CT {
		goto ex
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = CU
	if CU != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
ex:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eS
	if CR == eS {
		goto kO
	}
	ml = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ml
	eT = 748
	if ml == 0 {
		dE = eT
		dF = eS
		dG = k
		goto p
	}
	ag0 = m.G1
	ag1 = *(*int32)(unsafe.Add(a, uint32(ag0)+uint32(_consts[231])))
	ag2 = m.G18
	ag3 = m.Env.PyDict_SetItem(m, ml, ag1, ag2)
	a = m.M
	if ag3 < 0 {
		y = eT
		z = k
		goto e
	}
	cC = m.G1
	CV = 0
	ag4 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[265])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[58])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[1])))
	ag7 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[266])))
	mm = Fn3466(m, cC+819392, CV, ag4, ag5, ag6, ag7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mm
	if mm == CV {
		y = eT
		z = k
		goto e
	}
	ag8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mm)
	a = m.M
	ag9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ag9)+68)) = mn
	CW = *(*int32)(unsafe.Add(a, uint32(mn)))
	if 1073741823 < CW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(mn))) = CW + 1
	mo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	CX = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < CX {
		goto ao
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(mo))) = CY
	if CY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	mp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aha = *(*int32)(unsafe.Add(a, uint32(mp)+4))
	ahb = m.G16
	ahc = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(ahc)+uint32(_consts[267])))
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aha != ahb {
		goto kP
	}
	ahd = m.Env.PyDict_SetItem(m, mp, CZ, C0)
	a = m.M
	C1 = ahd
kQ:
	if C1 < 0 {
		bl = eT
		bm = k
		goto m
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C2 = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < C2 {
		goto ey
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = C3
	if C3 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
kO:
	C4 = m.G1
	ahf = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[4])))
	ahg = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[223])))
	ahh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahi = m.G8
	mr = Fn3464(m, ahi, ahg, ahf, ahh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mr
	C5 = 618
	if mr == 0 {
		pC = C5
		pD = eS
		pE = k
		goto F
	}
	ahj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mr)
	a = m.M
	eU = 0
	C6 = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[1])))
	ahl = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[223])))
	ahm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ahn = m.Env.PyDict_SetItem(m, ahk, ahl, ahm)
	a = m.M
	if ahn < eU {
		e = eU
		f = C5
		g = eU
		h = eU
		i = k
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C7 = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < C7 {
		goto ez
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(ms))) = C8
	if C8 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
ez:
	C9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C9
	mt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Da = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < Da {
		goto eA
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = Db
	if Db != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
eA:
	Dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Dc
	cD = m.G1
	aho = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[268])))
	ahp = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[58])))
	ahq = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	ahr = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[269])))
	mu = Fn3466(m, cD+819408, Dc, aho, ahp, ahq, ahr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mu
	if mu != 0 {
		goto kR
	}
	aD = 761
	aE = C9
	goto k
kP:
	ahe = m.Env.PyObject_SetItem(m, mp, CZ, C0)
	a = m.M
	C1 = ahe
	goto kQ
kR:
	ahs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mu)
	a = m.M
	aht = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mv = *(*int32)(unsafe.Add(a, uint32(aht)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(Dd)+64)) = mv
	De = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < De {
		Df = Dd
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = De + 1
	ahu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Df = ahu
kS:
	Dg = 0
	Dh = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[1])))
	ahw = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[268])))
	ahx = m.Env.PyDict_SetItem(m, ahv, ahw, Df)
	a = m.M
	if !(Dg <= ahx) {
		r = Dg
		s = 761
		t = 1
		goto d
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Di = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < Di {
		goto eB
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = Dj
	if Dj != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
eB:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mx
	ahy = m.G1
	ahz = *(*int32)(unsafe.Add(a, uint32(ahy)+uint32(_consts[53])))
	my = Fn3465(m, ahz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = my
	if my == mx {
		NK = mx
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = my
	mz = 1
	Dk = m.Env.PyTuple_FromArray(m, b+64, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Dk
	Dl = 820
	mA = 0
	if Dk == mA {
		NN = mA
		NO = Dl
		NP = mz
		goto bc
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dm = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < Dm {
		goto eC
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = Dn
	if Dn != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
eC:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eV
	Do = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Do {
		Dp = eV
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = Do + 1
	ahA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dp = ahA
kT:
	Dq = Fn3461(m, Dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Dq
	mC = 0
	if Dq == mC {
		e = mA
		f = Dl
		g = mC
		h = mC
		i = mz
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dr = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < Dr {
		goto eD
	}
	Ds = Dr + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = Ds
	if Ds != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
eD:
	mE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mE
	ahB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mF = Fn3462(m, ahB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	if mF == mE {
		NK = mE
		goto be
	}
	mG = m.G1
	mH = 1
	eW = 820
	ahC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Dt = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[55])))
	ahD = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[58])))
	ahE = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[271])))
	c = Fn3463(m, mF, ahC, Dt, Dt, ahD, ahE)
	a = m.M
	if c == 0 {
		B = eW
		C = mH
		goto f
	}
	ahF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ahF == mI {
		eX = mI
		goto eE
	}
	Du = 0
	ahG = m.G1
	ahH = m.Env.PyDict_SetItemString(m, c, ahG+96764, mI)
	a = m.M
	if Du <= ahH {
		goto kU
	}
	e = c
	f = eW
	g = 0
	h = Du
	i = mH
	goto a
eE:
	Dv = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Dv {
		goto eF
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Dw
	if Dw != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ahJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahK = m.G16
	Dx = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[272])))
	Dz = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[42])))
	if ahJ != ahK {
		goto kV
	}
	ahL = m.Env.PyDict_SetItem(m, c, Dz, Dy)
	a = m.M
	DA = ahL
kW:
	mJ = 0
	if mJ <= DA {
		goto kX
	}
	e = c
	f = 829
	g = mJ
	h = 0
	i = mH
	goto a
kU:
	ahI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eX = ahI
	goto eE
kV:
	ahM = m.Env.PyObject_SetItem(m, c, Dz, Dy)
	a = m.M
	DA = ahM
	goto kW
kX:
	j = 1
	cE = m.G1
	ahN = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[273])))
	ahO = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[58])))
	ahP = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	ahQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[274])))
	mK = Fn3466(m, cE+819424, j, ahN, ahO, ahP, ahQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mK
	if mK == 0 {
		e = c
		f = 831
		g = mJ
		h = 0
		i = j
		goto a
	}
	ahR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mK)
	a = m.M
	DB = 0
	ahS = m.G1
	ahT = *(*int32)(unsafe.Add(a, uint32(ahS)+uint32(_consts[81])))
	ahU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ahV = Fn3467(m, c, ahT, ahU)
	a = m.M
	if !(DB <= ahV) {
		e = c
		f = 831
		g = 0
		h = DB
		i = j
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DC = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < DC {
		goto eG
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = DD
	if DD != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
eG:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eY
	cF = m.G1
	ahW = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[275])))
	ahX = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[58])))
	ahY = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	ahZ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[276])))
	bb = Fn3466(m, cF+819440, eY, ahW, ahX, ahY, ahZ)
	a = m.M
	if bb == eY {
		pq = eY
		goto Q
	}
	ah0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mM
	ah1 = m.G1
	ah2 = *(*int32)(unsafe.Add(a, uint32(ah1)+uint32(_consts[106])))
	DE = Fn3468(m, ah2, b+68, -2147483647, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DE
	DF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < DF {
		eZ = DE
		goto kY
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = DG
	if DG != 0 {
		goto kZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
kZ:
	ah3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eZ = ah3
kY:
	if eZ == 0 {
		pq = mM
		goto Q
	}
	ah4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah5 = m.G16
	ah6 = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[277])))
	if ah4 != ah5 {
		goto k0
	}
	ah7 = m.Env.PyDict_SetItem(m, c, DH, eZ)
	a = m.M
	DI = ah7
k1:
	DJ = 0
	if DI < DJ {
		pq = DJ
		goto Q
	}
	mN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DK = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < DK {
		goto eH
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = DL
	if DL != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
eH:
	mO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mO
	mP = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mP
	if mP == mO {
		pp = mO
		goto R
	}
	DM = 0
	ah9 = m.G1
	aia = *(*int32)(unsafe.Add(a, uint32(ah9)+uint32(_consts[231])))
	aib = m.G18
	aic = m.Env.PyDict_SetItem(m, mP, aia, aib)
	a = m.M
	if aic < DM {
		pp = DM
		goto R
	}
	mQ = 0
	cG = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[278])))
	aie = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[58])))
	aif = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[1])))
	aig = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[279])))
	U = Fn3466(m, cG+819456, mQ, aid, aie, aif, aig)
	a = m.M
	if U == mQ {
		pp = mQ
		goto R
	}
	aih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(U)+68)) = mR
	DN = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < DN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(mR))) = DN + 1
	mS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DO = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < DO {
		goto ap
	}
	DP = DO + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = DP
	if DP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aij = m.G16
	aik = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(aik)+uint32(_consts[37])))
	if aii != aij {
		goto k2
	}
	ail = m.Env.PyDict_SetItem(m, c, DQ, U)
	a = m.M
	DR = ail
k3:
	if 0 <= DR {
		goto k4
	}
	e = c
	f = 848
	g = 0
	h = U
	i = j
	goto a
k0:
	ah8 = m.Env.PyObject_SetItem(m, c, DH, eZ)
	a = m.M
	DI = ah8
	goto k1
k2:
	aim = m.Env.PyObject_SetItem(m, c, DQ, U)
	a = m.M
	DR = aim
	goto k3
k4:
	DS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < DS {
		goto eI
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = DT
	if DT != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
eI:
	DU = 0
	cH = m.G1
	ain = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[280])))
	aio = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[58])))
	aip = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	aiq = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[281])))
	an = Fn3466(m, cH+819472, DU, ain, aio, aip, aiq)
	a = m.M
	if an == 0 {
		e = c
		f = 855
		g = 0
		h = DU
		i = j
		goto a
	}
	air = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	ais = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ait = m.G16
	aiu = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[282])))
	if ais != ait {
		goto k5
	}
	aiv = m.Env.PyDict_SetItem(m, c, DV, an)
	a = m.M
	DW = aiv
k6:
	if 0 <= DW {
		goto k7
	}
	e = c
	f = 855
	g = 0
	h = an
	i = j
	goto a
k5:
	aiw = m.Env.PyObject_SetItem(m, c, DV, an)
	a = m.M
	DW = aiw
	goto k6
k7:
	DX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < DX {
		goto eJ
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = DY
	if DY != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
eJ:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		DZ = 0
		e = c
		f = 862
		g = DZ
		h = DZ
		i = j
		goto a
	}
	aix = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[231])))
	aiz = m.G18
	aiA = m.Env.PyDict_SetItem(m, V, aiy, aiz)
	a = m.M
	if aiA < 0 {
		po = V
		goto S
	}
	cI = m.G1
	D0 = 0
	aiB = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[283])))
	aiC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[58])))
	aiD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	aiE = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[284])))
	mT = Fn3466(m, cI+819488, D0, aiB, aiC, aiD, aiE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mT
	if mT == D0 {
		po = V
		goto S
	}
	aiF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mT)
	a = m.M
	aiG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aiG)+68)) = V
	cJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cJ + 1
	if cJ == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cJ
	if cJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	aiH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiI = m.G16
	aiJ = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(aiJ)+uint32(_consts[237])))
	D2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aiH != aiI {
		goto k8
	}
	aiK = m.Env.PyDict_SetItem(m, c, D1, D2)
	a = m.M
	D3 = aiK
k9:
	D4 = 0
	if D3 < D4 {
		po = D4
		goto S
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D5 = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < D5 {
		goto eK
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = D6
	if D6 != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
eK:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mV
	mW = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mW
	if mW == mV {
		pn = mV
		goto T
	}
	D7 = 0
	aiM = m.G1
	aiN = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[231])))
	aiO = m.G18
	aiP = m.Env.PyDict_SetItem(m, mW, aiN, aiO)
	a = m.M
	if aiP < D7 {
		pn = D7
		goto T
	}
	mX = 0
	cK = m.G1
	aiQ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[285])))
	aiR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[58])))
	aiS = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[1])))
	aiT = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[286])))
	W = Fn3466(m, cK+819504, mX, aiQ, aiR, aiS, aiT)
	a = m.M
	if W == mX {
		pn = mX
		goto T
	}
	aiU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = mY
	D8 = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < D8 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(mY))) = D8 + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D9 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < D9 {
		goto ar
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = Ea
	if Ea != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, mZ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aiV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiW = m.G16
	aiX = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[240])))
	if aiV != aiW {
		goto la
	}
	aiY = m.Env.PyDict_SetItem(m, c, Eb, W)
	a = m.M
	Ec = aiY
lb:
	if 0 <= Ec {
		goto lc
	}
	e = c
	f = 873
	g = 0
	h = W
	i = j
	goto a
k8:
	aiL = m.Env.PyObject_SetItem(m, c, D1, D2)
	a = m.M
	D3 = aiL
	goto k9
la:
	aiZ = m.Env.PyObject_SetItem(m, c, Eb, W)
	a = m.M
	Ec = aiZ
	goto lb
lc:
	Ed = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Ed {
		goto eL
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Ee
	if Ee != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
eL:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		Ef = 0
		e = c
		f = 884
		g = Ef
		h = Ef
		i = j
		goto a
	}
	ai0 = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[231])))
	ai2 = m.G18
	ai3 = m.Env.PyDict_SetItem(m, X, ai1, ai2)
	a = m.M
	if ai3 < 0 {
		pm = X
		goto U
	}
	cL = m.G1
	Eg = 0
	ai4 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[287])))
	ai5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[58])))
	ai6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	ai7 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[288])))
	m0 = Fn3466(m, cL+819520, Eg, ai4, ai5, ai6, ai7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m0
	if m0 == Eg {
		pm = X
		goto U
	}
	ai8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m0)
	a = m.M
	ai9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ai9)+68)) = X
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cM + 1
	if cM == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
as:
	aja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajb = m.G16
	ajc = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(ajc)+uint32(_consts[243])))
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aja != ajb {
		goto ld
	}
	ajd = m.Env.PyDict_SetItem(m, c, Eh, Ei)
	a = m.M
	Ej = ajd
le:
	Ek = 0
	if Ej < Ek {
		pm = Ek
		goto U
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	El = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < El {
		goto eM
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = Em
	if Em != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
eM:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e0
	cN = m.G1
	ajf = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[289])))
	ajg = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[58])))
	ajh = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[1])))
	aji = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[290])))
	m2 = Fn3466(m, cN+819536, e0, ajf, ajg, ajh, aji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m2
	if m2 == e0 {
		NJ = e0
		goto bf
	}
	ajj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m2)
	a = m.M
	ajk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajl = m.G16
	ajm = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(ajm)+uint32(_consts[291])))
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajk != ajl {
		goto lf
	}
	ajn = m.Env.PyDict_SetItem(m, c, En, Eo)
	a = m.M
	Ep = ajn
lg:
	Eq = 0
	if Ep < Eq {
		NJ = Eq
		goto bf
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Er = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < Er {
		goto eN
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = Es
	if Es != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
eN:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	cO = m.G1
	ajp = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[292])))
	ajq = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[58])))
	ajr = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	ajs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[293])))
	m4 = Fn3466(m, cO+819552, e1, ajp, ajq, ajr, ajs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m4
	if m4 == e1 {
		NI = e1
		goto bg
	}
	ajt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m4)
	a = m.M
	aju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajv = m.G16
	ajw = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[246])))
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aju != ajv {
		goto lh
	}
	ajx = m.Env.PyDict_SetItem(m, c, Et, Eu)
	a = m.M
	Ev = ajx
li:
	Ew = 0
	if Ev < Ew {
		NI = Ew
		goto bg
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ex = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < Ex {
		goto eO
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = Ey
	if Ey != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, m5)
	a = m.M
eO:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e2
	cP = m.G1
	ajz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[294])))
	ajA = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[58])))
	ajB = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	ajC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[295])))
	m6 = Fn3466(m, cP+819568, e2, ajz, ajA, ajB, ajC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m6
	if m6 == e2 {
		NH = e2
		goto bh
	}
	ajD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m6)
	a = m.M
	ajE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajF = m.G16
	ajG = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[296])))
	EA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajE != ajF {
		goto lj
	}
	ajH = m.Env.PyDict_SetItem(m, c, Ez, EA)
	a = m.M
	EB = ajH
lk:
	EC = 0
	if EB < EC {
		NH = EC
		goto bh
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ED = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < ED {
		goto eP
	}
	EE = ED + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = EE
	if EE != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
eP:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	cQ = m.G1
	ajJ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[297])))
	ajK = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[58])))
	ajL = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	ajM = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[298])))
	m8 = Fn3466(m, cQ+819584, e3, ajJ, ajK, ajL, ajM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m8
	if m8 == e3 {
		NG = e3
		goto bi
	}
	ajN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m8)
	a = m.M
	ajO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajP = m.G16
	ajQ = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[299])))
	EG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajO != ajP {
		goto ll
	}
	ajR = m.Env.PyDict_SetItem(m, c, EF, EG)
	a = m.M
	EH = ajR
lm:
	EI = 0
	if EH < EI {
		NG = EI
		goto bi
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EJ = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < EJ {
		goto eQ
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = EK
	if EK != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
eQ:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e4
	cR = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[300])))
	ajU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[58])))
	ajV = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	ajW = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[301])))
	na = Fn3466(m, cR+819600, e4, ajT, ajU, ajV, ajW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = na
	if na == e4 {
		NF = e4
		goto bj
	}
	ajX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, na)
	a = m.M
	ajY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajZ = m.G16
	aj0 = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(aj0)+uint32(_consts[302])))
	EM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajY != ajZ {
		goto ln
	}
	aj1 = m.Env.PyDict_SetItem(m, c, EL, EM)
	a = m.M
	EN = aj1
lo:
	EO = 0
	if EN < EO {
		NF = EO
		goto bj
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EP = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < EP {
		goto eR
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = EQ
	if EQ != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
eR:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e5
	cS = m.G1
	aj3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[303])))
	aj4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[58])))
	aj5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	aj6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[304])))
	nc = Fn3466(m, cS+819616, e5, aj3, aj4, aj5, aj6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nc
	if nc == e5 {
		NE = e5
		goto bk
	}
	aj7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nc)
	a = m.M
	aj8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj9 = m.G16
	aka = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[305])))
	ES = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj8 != aj9 {
		goto lp
	}
	akb = m.Env.PyDict_SetItem(m, c, ER, ES)
	a = m.M
	ET = akb
lq:
	EU = 0
	if ET < EU {
		NE = EU
		goto bk
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EV = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < EV {
		goto eS
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(nd))) = EW
	if EW != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
eS:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e6
	cT = m.G1
	akd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[306])))
	ake = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[58])))
	akf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	akg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[307])))
	ne = Fn3466(m, cT+819632, e6, akd, ake, akf, akg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ne
	if ne == e6 {
		ND = e6
		goto bl
	}
	akh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ne)
	a = m.M
	aki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	akj = m.G16
	akk = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(akk)+uint32(_consts[308])))
	EY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aki != akj {
		goto lr
	}
	akl = m.Env.PyDict_SetItem(m, c, EX, EY)
	a = m.M
	EZ = akl
ls:
	E0 = 0
	if EZ < E0 {
		ND = E0
		goto bl
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E1 = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < E1 {
		goto eT
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = E2
	if E2 != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
eT:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	cU = m.G1
	akn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[309])))
	ako = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[58])))
	akp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	akq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[310])))
	ng = Fn3466(m, cU+819648, e7, akn, ako, akp, akq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	if ng == e7 {
		NC = e7
		goto bm
	}
	akr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ng)
	a = m.M
	aks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	akt = m.G16
	aku = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(aku)+uint32(_consts[311])))
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aks != akt {
		goto lt
	}
	akv = m.Env.PyDict_SetItem(m, c, E3, E4)
	a = m.M
	E5 = akv
lu:
	E6 = 0
	if E5 < E6 {
		NC = E6
		goto bm
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E7 = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < E7 {
		goto eU
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(nh))) = E8
	if E8 != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, nh)
	a = m.M
eU:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e8
	cV = m.G1
	akx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[312])))
	aky = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[58])))
	akz = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	akA = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[313])))
	ni = Fn3466(m, cV+819664, e8, akx, aky, akz, akA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ni
	if ni == e8 {
		NB = e8
		goto bn
	}
	akB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ni)
	a = m.M
	akC = m.G1
	akD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nj = *(*int32)(unsafe.Add(a, uint32(akC)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(akD)+64)) = nj
	E9 = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < E9 {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(nj))) = E9 + 1
lv:
	akE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	akF = m.G16
	akG = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(akG)+uint32(_consts[315])))
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if akE != akF {
		goto lw
	}
	akH = m.Env.PyDict_SetItem(m, c, Fa, Fb)
	a = m.M
	Fc = akH
lx:
	Fd = 0
	if Fc < Fd {
		NB = Fd
		goto bn
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fe = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < Fe {
		goto eV
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(nk))) = Ff
	if Ff != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
eV:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	cW = m.G1
	akJ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[316])))
	akK = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[58])))
	akL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	akM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[317])))
	nl = Fn3466(m, cW+819680, e9, akJ, akK, akL, akM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nl
	if nl == e9 {
		NA = e9
		goto bo
	}
	akN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nl)
	a = m.M
	akO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	akP = m.G16
	akQ = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(akQ)+uint32(_consts[318])))
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if akO != akP {
		goto ly
	}
	akR = m.Env.PyDict_SetItem(m, c, Fg, Fh)
	a = m.M
	Fi = akR
lz:
	Fj = 0
	if Fi < Fj {
		NA = Fj
		goto bo
	}
	nm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fk = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < Fk {
		goto eW
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = Fl
	if Fl != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
eW:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fa
	cX = m.G1
	akT = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[319])))
	akU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[58])))
	akV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	akW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[320])))
	nn = Fn3466(m, cX+819696, fa, akT, akU, akV, akW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nn
	if nn == fa {
		Nz = fa
		goto bp
	}
	akX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nn)
	a = m.M
	akY = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	no = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(akZ)+64)) = no
	Fm = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < Fm {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(no))) = Fm + 1
lA:
	ak0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak1 = m.G16
	ak2 = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[322])))
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak0 != ak1 {
		goto lB
	}
	ak3 = m.Env.PyDict_SetItem(m, c, Fn, Fo)
	a = m.M
	Fp = ak3
lC:
	Fq = 0
	if Fp < Fq {
		Nz = Fq
		goto bp
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fr = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < Fr {
		goto eX
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = Fs
	if Fs != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
eX:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fb
	cY = m.G1
	ak5 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[323])))
	ak6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[58])))
	ak7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	ak8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[324])))
	nq = Fn3466(m, cY+819712, fb, ak5, ak6, ak7, ak8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nq
	if nq == fb {
		Ny = fb
		goto bq
	}
	ak9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nq)
	a = m.M
	ala = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alb = m.G16
	alc = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(alc)+uint32(_consts[325])))
	Fu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ala != alb {
		goto lD
	}
	ald = m.Env.PyDict_SetItem(m, c, Ft, Fu)
	a = m.M
	Fv = ald
lE:
	Fw = 0
	if Fv < Fw {
		Ny = Fw
		goto bq
	}
	nr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fx = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < Fx {
		goto eY
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = Fy
	if Fy != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
eY:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc
	cZ = m.G1
	alf = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[326])))
	alg = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[58])))
	alh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	ali = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[327])))
	ns = Fn3466(m, cZ+819728, fc, alf, alg, alh, ali)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ns
	if ns == fc {
		Nx = fc
		goto br
	}
	alj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ns)
	a = m.M
	alk = m.G1
	all = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nt = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(all)+64)) = nt
	Fz = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < Fz {
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = Fz + 1
lF:
	alm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aln = m.G16
	alo = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[328])))
	FB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if alm != aln {
		goto lG
	}
	alp = m.Env.PyDict_SetItem(m, c, FA, FB)
	a = m.M
	FC = alp
lH:
	FD = 0
	if FC < FD {
		Nx = FD
		goto br
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FE = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < FE {
		goto eZ
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = FF
	if FF != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
eZ:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nv
	alr = m.G1
	als = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[22])))
	ao = Fn3465(m, als)
	a = m.M
	if ao != 0 {
		goto lI
	}
	e = c
	f = 1011
	g = 0
	h = nv
	i = j
	goto a
ld:
	aje = m.Env.PyObject_SetItem(m, c, Eh, Ei)
	a = m.M
	Ej = aje
	goto le
lf:
	ajo = m.Env.PyObject_SetItem(m, c, En, Eo)
	a = m.M
	Ep = ajo
	goto lg
lh:
	ajy = m.Env.PyObject_SetItem(m, c, Et, Eu)
	a = m.M
	Ev = ajy
	goto li
lj:
	ajI = m.Env.PyObject_SetItem(m, c, Ez, EA)
	a = m.M
	EB = ajI
	goto lk
ll:
	ajS = m.Env.PyObject_SetItem(m, c, EF, EG)
	a = m.M
	EH = ajS
	goto lm
ln:
	aj2 = m.Env.PyObject_SetItem(m, c, EL, EM)
	a = m.M
	EN = aj2
	goto lo
lp:
	akc = m.Env.PyObject_SetItem(m, c, ER, ES)
	a = m.M
	ET = akc
	goto lq
lr:
	akm = m.Env.PyObject_SetItem(m, c, EX, EY)
	a = m.M
	EZ = akm
	goto ls
lt:
	akw = m.Env.PyObject_SetItem(m, c, E3, E4)
	a = m.M
	E5 = akw
	goto lu
lw:
	akI = m.Env.PyObject_SetItem(m, c, Fa, Fb)
	a = m.M
	Fc = akI
	goto lx
ly:
	akS = m.Env.PyObject_SetItem(m, c, Fg, Fh)
	a = m.M
	Fi = akS
	goto lz
lB:
	ak4 = m.Env.PyObject_SetItem(m, c, Fn, Fo)
	a = m.M
	Fp = ak4
	goto lC
lD:
	ale = m.Env.PyObject_SetItem(m, c, Ft, Fu)
	a = m.M
	Fv = ale
	goto lE
lG:
	alq = m.Env.PyObject_SetItem(m, c, FA, FB)
	a = m.M
	FC = alq
	goto lH
lI:
	alt = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[329])))
	alu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	FH = *(*int32)(unsafe.Add(a, uint32(alu)+72))
	if FH == 0 {
		goto lJ
	}
	alv = m.T0[FH].(func(*base.Module, int32, int32) int32)(m, ao, FG)
	a = m.M
	bc = alv
lK:
	if bc != 0 {
		goto lL
	}
	e = c
	f = 1011
	g = ao
	h = nv
	i = j
	goto a
lJ:
	alw = m.Env.PyObject_GetAttr(m, ao, FG)
	a = m.M
	bc = alw
	goto lK
lL:
	FI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < FI {
		goto e0
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = FJ
	if FJ != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
e0:
	FK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FK
	alx = m.G1
	aly = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aly
	FL = Fn3468(m, bc, b+68, -2147483647, FK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FL
	FM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < FM {
		fd = FL
		goto lM
	}
	FN = FM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = FN
	if FN != 0 {
		goto lN
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
lN:
	alz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fd = alz
lM:
	if fd == 0 {
		goto bs
	}
	alA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alB = m.G16
	alC = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[331])))
	if alA != alB {
		goto lO
	}
	alD = m.Env.PyDict_SetItem(m, c, FO, fd)
	a = m.M
	FP = alD
lP:
	if FP < 0 {
		goto bs
	}
	nw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FQ = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < FQ {
		goto e1
	}
	FR = FQ + -1
	*(*int32)(unsafe.Add(a, uint32(nw))) = FR
	if FR != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
e1:
	FS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FS
	alF = m.G1
	alG = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[22])))
	ap = Fn3465(m, alG)
	a = m.M
	if ap == FS {
		goto V
	}
	alH = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(alH)+uint32(_consts[329])))
	alI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	FU = *(*int32)(unsafe.Add(a, uint32(alI)+72))
	if FU == 0 {
		goto lQ
	}
	alJ = m.T0[FU].(func(*base.Module, int32, int32) int32)(m, ap, FT)
	a = m.M
	bd = alJ
lR:
	if bd != 0 {
		goto lS
	}
	e = c
	f = 1012
	g = 0
	h = ap
	i = j
	goto a
lO:
	alE = m.Env.PyObject_SetItem(m, c, FO, fd)
	a = m.M
	FP = alE
	goto lP
lQ:
	alK = m.Env.PyObject_GetAttr(m, ap, FT)
	a = m.M
	bd = alK
	goto lR
lS:
	FV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < FV {
		goto e2
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = FW
	if FW != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
e2:
	FX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = FX
	alL = m.G1
	alM = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = alM
	FY = Fn3468(m, bd, b+68, -2147483647, FX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FY
	FZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < FZ {
		fe = FY
		goto lT
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = F0
	if F0 != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
lU:
	alN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fe = alN
lT:
	if fe == 0 {
		goto V
	}
	alO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alP = m.G16
	alQ = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(alQ)+uint32(_consts[333])))
	if alO != alP {
		goto lV
	}
	alR = m.Env.PyDict_SetItem(m, c, F1, fe)
	a = m.M
	F2 = alR
lW:
	if F2 < 0 {
		goto V
	}
	nx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F3 = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < F3 {
		goto e3
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = F4
	if F4 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
e3:
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ny
	c0 = m.G1
	alT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[334])))
	alU = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[58])))
	alV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	alW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[335])))
	nz = Fn3466(m, c0+819744, ny, alT, alU, alV, alW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nz
	if nz == ny {
		goto bt
	}
	alX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nz)
	a = m.M
	alY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alZ = m.G16
	al0 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[336])))
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if alY != alZ {
		goto lX
	}
	al1 = m.Env.PyDict_SetItem(m, c, F5, F6)
	a = m.M
	F7 = al1
lY:
	if F7 < 0 {
		goto bt
	}
	nA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F8 = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < F8 {
		goto e4
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = F9
	if F9 != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
e4:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nB
	c1 = m.G1
	al3 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[337])))
	al4 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[58])))
	al5 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	al6 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[338])))
	nC = Fn3466(m, c1+819760, nB, al3, al4, al5, al6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nC
	if nC == nB {
		goto bu
	}
	al7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nC)
	a = m.M
	al8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al9 = m.G16
	ama = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(ama)+uint32(_consts[339])))
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al8 != al9 {
		goto lZ
	}
	amb = m.Env.PyDict_SetItem(m, c, Ga, Gb)
	a = m.M
	Gc = amb
l0:
	if Gc < 0 {
		goto bu
	}
	nD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gd = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < Gd {
		goto e5
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = Ge
	if Ge != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
e5:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nE
	c2 = m.G1
	amd = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[340])))
	ame = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[58])))
	amf = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	amg = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[341])))
	nF = Fn3466(m, c2+819776, nE, amd, ame, amf, amg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nF
	if nF == nE {
		goto bv
	}
	amh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nF)
	a = m.M
	ami = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amj = m.G16
	amk = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[342])))
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ami != amj {
		goto l1
	}
	aml = m.Env.PyDict_SetItem(m, c, Gf, Gg)
	a = m.M
	Gh = aml
l2:
	if Gh < 0 {
		goto bv
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gi = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Gi {
		goto e6
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = Gj
	if Gj != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
e6:
	Gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Gk
	nH = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nH
	if nH == Gk {
		goto s
	}
	amn = m.G1
	amo = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[210])))
	amp = m.G5
	amq = m.Env.PyDict_SetItem(m, nH, amo, amp)
	a = m.M
	if amq < 0 {
		goto s
	}
	amr = m.G1
	ams = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amt = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[343])))
	amu = m.G17
	amv = m.Env.PyDict_SetItem(m, ams, amt, amu)
	a = m.M
	if amv < 0 {
		goto s
	}
	c3 = m.G1
	Gl = 0
	amw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[344])))
	amx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[58])))
	amy = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	amz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[345])))
	Y = Fn3466(m, c3+819792, Gl, amw, amx, amy, amz)
	a = m.M
	if Y == Gl {
		goto s
	}
	amA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(Y)+68)) = nI
	Gm = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < Gm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(nI))) = Gm + 1
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gn = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < Gn {
		goto at
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = Go
	if Go != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	amB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amC = m.G16
	amD = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(amD)+uint32(_consts[45])))
	if amB != amC {
		goto l3
	}
	amE = m.Env.PyDict_SetItem(m, c, Gp, Y)
	a = m.M
	Gq = amE
l4:
	if 0 <= Gq {
		goto l5
	}
	Nr = Y
	goto bw
lV:
	alS = m.Env.PyObject_SetItem(m, c, F1, fe)
	a = m.M
	F2 = alS
	goto lW
lX:
	al2 = m.Env.PyObject_SetItem(m, c, F5, F6)
	a = m.M
	F7 = al2
	goto lY
lZ:
	amc = m.Env.PyObject_SetItem(m, c, Ga, Gb)
	a = m.M
	Gc = amc
	goto l0
l1:
	amm = m.Env.PyObject_SetItem(m, c, Gf, Gg)
	a = m.M
	Gh = amm
	goto l2
l3:
	amF = m.Env.PyObject_SetItem(m, c, Gp, Y)
	a = m.M
	Gq = amF
	goto l4
l5:
	Gr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Gr {
		goto e7
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Gs
	if Gs != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
e7:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		Gt = 0
		e = c
		f = 1072
		g = Gt
		h = Gt
		i = j
		goto a
	}
	amG = m.G1
	amH = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[210])))
	amI = m.G5
	amJ = m.Env.PyDict_SetItem(m, Z, amH, amI)
	a = m.M
	if amJ < 0 {
		goto W
	}
	amK = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[343])))
	amM = m.G17
	amN = m.Env.PyDict_SetItem(m, Z, amL, amM)
	a = m.M
	if amN < 0 {
		goto W
	}
	c4 = m.G1
	Gu = 0
	amO = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[346])))
	amP = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[58])))
	amQ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	amR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[347])))
	nK = Fn3466(m, c4+819808, Gu, amO, amP, amQ, amR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nK
	if nK == Gu {
		goto W
	}
	amS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nK)
	a = m.M
	amT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(amT)+68)) = Z
	c5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c5 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5 + 1
	if c5 == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	amU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amV = m.G16
	amW = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[348])))
	Gw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if amU != amV {
		goto l6
	}
	amX = m.Env.PyDict_SetItem(m, c, Gv, Gw)
	a = m.M
	Gx = amX
l7:
	if 0 <= Gx {
		goto l8
	}
	Nq = 0
	goto bx
l6:
	amY = m.Env.PyObject_SetItem(m, c, Gv, Gw)
	a = m.M
	Gx = amY
	goto l7
l8:
	nL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gy = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < Gy {
		goto e8
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(nL))) = Gz
	if Gz != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, nL)
	a = m.M
e8:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nM
	c6 = m.G1
	amZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[349])))
	am0 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[58])))
	am1 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	am2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[350])))
	nN = Fn3466(m, c6+819824, nM, amZ, am0, am1, am2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nN
	if nN == nM {
		goto by
	}
	am3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nN)
	a = m.M
	am4 = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nO = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(am5)+64)) = nO
	GA = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < GA {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(nO))) = GA + 1
l9:
	am6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am7 = m.G16
	am8 = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(am8)+uint32(_consts[352])))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am6 != am7 {
		goto ma
	}
	am9 = m.Env.PyDict_SetItem(m, c, GB, GC)
	a = m.M
	GD = am9
mb:
	if GD < 0 {
		goto by
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GE = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < GE {
		goto e9
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = GF
	if GF != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
e9:
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nQ
	c7 = m.G1
	anb = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[353])))
	anc = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[58])))
	and = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	ane = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[354])))
	nR = Fn3466(m, c7+819840, nQ, anb, anc, and, ane)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	if nR == nQ {
		goto bz
	}
	anf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nR)
	a = m.M
	ang = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anh = m.G16
	ani = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(ani)+uint32(_consts[355])))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ang != anh {
		goto mc
	}
	anj = m.Env.PyDict_SetItem(m, c, GG, GH)
	a = m.M
	GI = anj
md:
	if GI < 0 {
		goto bz
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GJ = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < GJ {
		goto fa
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(nS))) = GK
	if GK != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
fa:
	GL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GL
	c8 = m.G1
	anl = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[356])))
	anm = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[58])))
	ann = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	ano = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[357])))
	nT = Fn3466(m, c8+819856, 2, anl, anm, ann, ano)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nT
	if nT == GL {
		goto bB
	}
	anp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nT)
	a = m.M
	anq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aS = Fn3469(m, anq)
	a = m.M
	if aS == 0 {
		goto bB
	}
	nU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GM = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < GM {
		goto fb
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = GN
	if GN != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	anr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ans = m.G16
	ant = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(ant)+uint32(_consts[358])))
	if anr != ans {
		goto me
	}
	anu = m.Env.PyDict_SetItem(m, c, GO, aS)
	a = m.M
	GP = anu
mf:
	if 0 <= GP {
		goto mg
	}
	Nn = aS
	goto bA
ma:
	ana = m.Env.PyObject_SetItem(m, c, GB, GC)
	a = m.M
	GD = ana
	goto mb
mc:
	ank = m.Env.PyObject_SetItem(m, c, GG, GH)
	a = m.M
	GI = ank
	goto md
me:
	anv = m.Env.PyObject_SetItem(m, c, GO, aS)
	a = m.M
	GP = anv
	goto mf
mg:
	GQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < GQ {
		goto fc
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = GR
	if GR != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
fc:
	c9 = m.G1
	anw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[359])))
	anx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[58])))
	anz = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	anA = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[360])))
	aa = Fn3466(m, c9+819872, 0, anw, anx, anz, anA)
	a = m.M
	if aa == 0 {
		Nm = 0
		goto bC
	}
	anB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	anC = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = nV
	GS = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < GS {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(nV))) = GS + 1
mh:
	anD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anE = m.G16
	anF = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(anF)+uint32(_consts[362])))
	if anD != anE {
		goto mi
	}
	anG = m.Env.PyDict_SetItem(m, c, GT, aa)
	a = m.M
	GU = anG
mj:
	if 0 <= GU {
		goto mk
	}
	Nm = aa
	goto bC
mi:
	anH = m.Env.PyObject_SetItem(m, c, GT, aa)
	a = m.M
	GU = anH
	goto mj
mk:
	GV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < GV {
		goto fd
	}
	GW = GV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = GW
	if GW != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
fd:
	anI = m.G1
	anJ = *(*int32)(unsafe.Add(a, uint32(anI)+uint32(_consts[46])))
	Q = Fn3465(m, anJ)
	a = m.M
	if Q == 0 {
		Nl = 0
		goto bD
	}
	anK = m.G18
	if Q == anK {
		goto fe
	}
	anL = m.G17
	if Q == anL {
		goto fe
	}
	anM = m.G5
	if Q != anM {
		goto ml
	}
fe:
	anN = m.G18
	GY = base.B2i32(Q == anN)
mm:
	GZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < GZ {
		goto ff
	}
	G2 = GZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = G2
	if G2 != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ff:
	J = m.Env.PyDict_New(m)
	a = m.M
	if GY == 0 {
		goto mn
	}
	if J == 0 {
		goto bF
	}
	anO = m.G1
	anP = *(*int32)(unsafe.Add(a, uint32(anO)+uint32(_consts[231])))
	anQ = m.G18
	anR = m.Env.PyDict_SetItem(m, J, anP, anQ)
	a = m.M
	if anR < 0 {
		goto bG
	}
	da = m.G1
	G4 = 0
	anS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[363])))
	anT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[58])))
	anU = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	anV = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[364])))
	nW = Fn3466(m, da+819888, G4, anS, anT, anU, anV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nW
	if nW == G4 {
		goto bG
	}
	anW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nW)
	a = m.M
	anX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(anX)+68)) = J
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < db {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = db + 1
	if db == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	anY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anZ = m.G16
	an0 = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(an0)+uint32(_consts[365])))
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if anY != anZ {
		goto mo
	}
	an1 = m.Env.PyDict_SetItem(m, c, G9, Ha)
	a = m.M
	Hb = an1
mp:
	if Hb < 0 {
		goto bF
	}
	nX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hc = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < Hc {
		goto fg
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = Hd
	if Hd != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
aw:
	aoh = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[47])))
	R = Fn3465(m, aoi)
	a = m.M
	if R != 0 {
		goto mq
	}
	Ni = 0
	goto bI
ml:
	GX = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if 0 <= GX {
		GY = GX
		goto mm
	}
	Nl = Q
	goto bD
mn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		goto X
	}
	an3 = m.G1
	an4 = *(*int32)(unsafe.Add(a, uint32(an3)+uint32(_consts[231])))
	an5 = m.G18
	an6 = m.Env.PyDict_SetItem(m, J, an4, an5)
	a = m.M
	if an6 < 0 {
		goto X
	}
	dc = m.G1
	He = 0
	an7 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[363])))
	an8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58])))
	an9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	aoa = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[366])))
	ab = Fn3466(m, dc+819904, He, an7, an8, an9, aoa)
	a = m.M
	if ab == He {
		goto X
	}
	aob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = nY
	Hf = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < Hf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(nY))) = Hf + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hg = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < Hg {
		goto ax
	}
	Hh = Hg + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = Hh
	if Hh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aoc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aod = m.G16
	aoe = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(aoe)+uint32(_consts[365])))
	if aoc != aod {
		goto mr
	}
	aof = m.Env.PyDict_SetItem(m, c, Hi, ab)
	a = m.M
	Hj = aof
ms:
	if 0 <= Hj {
		goto mt
	}
	Nj = ab
	goto bH
mo:
	an2 = m.Env.PyObject_SetItem(m, c, G9, Ha)
	a = m.M
	Hb = an2
	goto mp
mr:
	aog = m.Env.PyObject_SetItem(m, c, Hi, ab)
	a = m.M
	Hj = aog
	goto ms
mt:
	Hk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < Hk {
		goto aw
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Hl
	if Hl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto aw
mq:
	aoj = m.G18
	if R == aoj {
		goto fh
	}
	aok = m.G17
	if R == aok {
		goto fh
	}
	aol = m.G5
	if R != aol {
		goto mu
	}
fh:
	aom = m.G18
	Hn = base.B2i32(R == aom)
mv:
	Ho = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Ho {
		goto fi
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Hp
	if Hp != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
fi:
	K = m.Env.PyDict_New(m)
	a = m.M
	if Hn == 0 {
		goto mw
	}
	if K != 0 {
		goto mx
	}
	Nh = 0
	goto bJ
mu:
	Hm = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= Hm {
		Hn = Hm
		goto mv
	}
	Ni = R
	goto bI
t:
	aoQ = m.G1
	aoR = *(*int32)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[23])))
	be = Fn3465(m, aoR)
	a = m.M
	if be != 0 {
		goto my
	}
	Nf = 0
	goto bM
mw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	if K == 0 {
		goto Y
	}
	aoC = m.G1
	aoD = *(*int32)(unsafe.Add(a, uint32(aoC)+uint32(_consts[231])))
	aoE = m.G18
	aoF = m.Env.PyDict_SetItem(m, K, aoD, aoE)
	a = m.M
	if aoF < 0 {
		goto Y
	}
	df = m.G1
	Hx = 0
	aoG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[367])))
	aoH = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[58])))
	aoI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	aoJ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[368])))
	ac = Fn3466(m, df+819936, Hx, aoG, aoH, aoI, aoJ)
	a = m.M
	if ac == Hx {
		goto Y
	}
	aoK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ac)+68)) = n2
	Hy = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < Hy {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n2))) = Hy + 1
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hz = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < Hz {
		goto ay
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = HA
	if HA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aoL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoM = m.G16
	aoN = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(aoN)+uint32(_consts[369])))
	if aoL != aoM {
		goto mz
	}
	aoO = m.Env.PyDict_SetItem(m, c, HB, ac)
	a = m.M
	HC = aoO
mA:
	if 0 <= HC {
		goto mB
	}
	Ng = ac
	goto bL
mx:
	aon = m.G1
	aoo = *(*int32)(unsafe.Add(a, uint32(aon)+uint32(_consts[231])))
	aop = m.G18
	aoq = m.Env.PyDict_SetItem(m, K, aoo, aop)
	a = m.M
	if aoq < 0 {
		goto bK
	}
	dd = m.G1
	Hq = 0
	aor = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[367])))
	aos = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[58])))
	aot = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	aou = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[370])))
	n0 = Fn3466(m, dd+819920, Hq, aor, aos, aot, aou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n0
	if n0 == Hq {
		goto bK
	}
	aov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n0)
	a = m.M
	aow = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aow)+68)) = K
	de = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < de {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = de + 1
	if de == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = de
	if de != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	aox = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoy = m.G16
	aoz = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(aoz)+uint32(_consts[369])))
	Hs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aox != aoy {
		goto mC
	}
	aoA = m.Env.PyDict_SetItem(m, c, Hr, Hs)
	a = m.M
	Ht = aoA
mD:
	if 0 <= Ht {
		goto mE
	}
	Hu = 0
	e = c
	f = 1155
	g = Hu
	h = Hu
	i = j
	goto a
mC:
	aoB = m.Env.PyObject_SetItem(m, c, Hr, Hs)
	a = m.M
	Ht = aoB
	goto mD
mE:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hv = *(*int32)(unsafe.Add(a, uint32(n1)))
	if 1073741823 < Hv {
		goto fj
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(n1))) = Hw
	if Hw != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, n1)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto t
mz:
	aoP = m.Env.PyObject_SetItem(m, c, HB, ac)
	a = m.M
	HC = aoP
	goto mA
mB:
	HD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < HD {
		goto t
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = HE
	if HE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto t
my:
	aoS = m.G1
	aoT = *(*int32)(unsafe.Add(a, uint32(aoS)+uint32(_consts[371])))
	HF = m.Env.PyObject_HasAttrWithError(m, be, aoT)
	a = m.M
	if HF == -1 {
		Nf = be
		goto bM
	}
	HG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < HG {
		goto fk
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = HH
	if HH != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
fk:
	n4 = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	HJ = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[58])))
	HK = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[372])))
	if HF == 0 {
		goto mF
	}
	HL = m.G1
	aoU = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[373])))
	aq = Fn3466(m, HL+819952, 0, HK, HJ, HI, aoU)
	a = m.M
	if aq != 0 {
		goto mG
	}
	Ne = 0
	goto bN
q:
	dg = m.G1
	ao8 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[374])))
	ao9 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[58])))
	apa = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	apb = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[375])))
	ad = Fn3466(m, dg+819984, 0, ao8, ao9, apa, apb)
	a = m.M
	if ad != 0 {
		goto mH
	}
	Nc = 0
	goto bP
fl:
	m.Env.X_Py_Dealloc(m, HV)
	a = m.M
	goto q
mF:
	HQ = m.G1
	ao1 = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[376])))
	ar = Fn3466(m, HQ+819968, 0, HK, HJ, HI, ao1)
	a = m.M
	if ar != 0 {
		goto mI
	}
	Nd = 0
	goto bO
mG:
	aoV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	aoW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoX = m.G16
	aoY = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(aoY)+uint32(_consts[371])))
	if aoW != aoX {
		goto mJ
	}
	aoZ = m.Env.PyDict_SetItem(m, c, HM, aq)
	a = m.M
	HN = aoZ
mK:
	if 0 <= HN {
		goto mL
	}
	Ne = aq
	goto bN
mJ:
	ao0 = m.Env.PyObject_SetItem(m, c, HM, aq)
	a = m.M
	HN = ao0
	goto mK
mL:
	HO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < HO {
		goto q
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = HP
	if HP == 0 {
		HV = aq
		goto fl
	}
	goto q
mI:
	ao2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	ao3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao4 = m.G16
	ao5 = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(ao5)+uint32(_consts[371])))
	if ao3 != ao4 {
		goto mM
	}
	ao6 = m.Env.PyDict_SetItem(m, c, HR, ar)
	a = m.M
	HS = ao6
mN:
	if 0 <= HS {
		goto mO
	}
	Nd = ar
	goto bO
mM:
	ao7 = m.Env.PyObject_SetItem(m, c, HR, ar)
	a = m.M
	HS = ao7
	goto mN
mO:
	HT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < HT {
		goto q
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = HU
	if HU != 0 {
		goto q
	}
	HV = ar
	goto fl
mH:
	apc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	apd = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(apd)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = n5
	HW = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < HW {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(n5))) = HW + 1
mP:
	ape = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apf = m.G16
	apg = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[378])))
	if ape != apf {
		goto mQ
	}
	aph = m.Env.PyDict_SetItem(m, c, HX, ad)
	a = m.M
	HY = aph
mR:
	if 0 <= HY {
		goto mS
	}
	Nc = ad
	goto bP
mQ:
	api = m.Env.PyObject_SetItem(m, c, HX, ad)
	a = m.M
	HY = api
	goto mR
mS:
	HZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < HZ {
		goto fm
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = H0
	if H0 != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
fm:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		H1 = 0
		e = c
		f = 1205
		g = H1
		h = H1
		i = j
		goto a
	}
	apj = m.G1
	apk = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[379])))
	apl = m.G5
	apm = m.Env.PyDict_SetItem(m, as, apk, apl)
	a = m.M
	if apm < 0 {
		goto bR
	}
	dh = m.G1
	H2 = 0
	apn = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[380])))
	apo = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[58])))
	app = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	apq = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[381])))
	n6 = Fn3466(m, dh+820000, H2, apn, apo, app, apq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n6
	if n6 == H2 {
		goto bR
	}
	apr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n6)
	a = m.M
	aps = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n7 = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(H3)+64)) = n7
	H4 = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < H4 {
		H5 = H3
		goto mT
	}
	*(*int32)(unsafe.Add(a, uint32(n7))) = H4 + 1
	apt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H5 = apt
mT:
	*(*int32)(unsafe.Add(a, uint32(H5)+68)) = as
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < di {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = di + 1
	if di == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = di
	if di != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	apu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apv = m.G16
	apw = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[383])))
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if apu != apv {
		goto mU
	}
	apx = m.Env.PyDict_SetItem(m, c, H6, H7)
	a = m.M
	H8 = apx
mV:
	if 0 <= H8 {
		goto mW
	}
	Nb = 0
	goto bQ
mU:
	apy = m.Env.PyObject_SetItem(m, c, H6, H7)
	a = m.M
	H8 = apy
	goto mV
mW:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < H9 {
		goto fn
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = Ia
	if Ia != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
fn:
	Ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ib
	n9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n9
	if n9 == Ib {
		goto Z
	}
	apz = m.G1
	apA = *(*int32)(unsafe.Add(a, uint32(apz)+uint32(_consts[231])))
	apB = m.G18
	apC = m.Env.PyDict_SetItem(m, n9, apA, apB)
	a = m.M
	if apC < 0 {
		goto Z
	}
	dj = m.G1
	Ic = 0
	apD = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[384])))
	apE = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[58])))
	apF = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	apG = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[385])))
	ae = Fn3466(m, dj+820016, Ic, apD, apE, apF, apG)
	a = m.M
	if ae == Ic {
		goto Z
	}
	apH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = oa
	Id = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Id {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(oa))) = Id + 1
	ob = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ie = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < Ie {
		goto aB
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = If
	if If != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	apI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apJ = m.G16
	apK = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[386])))
	if apI != apJ {
		goto mX
	}
	apL = m.Env.PyDict_SetItem(m, c, Ig, ae)
	a = m.M
	Ih = apL
mY:
	if 0 <= Ih {
		goto mZ
	}
	Na = ae
	goto bS
mX:
	apM = m.Env.PyObject_SetItem(m, c, Ig, ae)
	a = m.M
	Ih = apM
	goto mY
mZ:
	Ii = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Ii {
		goto fo
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Ij
	if Ij != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
fo:
	dk = m.G1
	apN = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[387])))
	apO = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	apP = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	apQ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[388])))
	at = Fn3466(m, dk+820032, 0, apN, apO, apP, apQ)
	a = m.M
	if at == 0 {
		M9 = 0
		goto bT
	}
	apR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	apS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apT = m.G16
	apU = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(apU)+uint32(_consts[389])))
	if apS != apT {
		goto m0
	}
	apV = m.Env.PyDict_SetItem(m, c, Ik, at)
	a = m.M
	Il = apV
m1:
	if 0 <= Il {
		goto m2
	}
	M9 = at
	goto bT
m0:
	apW = m.Env.PyObject_SetItem(m, c, Ik, at)
	a = m.M
	Il = apW
	goto m1
m2:
	Im = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < Im {
		goto fp
	}
	In = Im + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = In
	if In != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
fp:
	dl = m.G1
	apX = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[390])))
	apY = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[58])))
	apZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	ap0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[391])))
	af = Fn3466(m, dl+820048, 0, apX, apY, apZ, ap0)
	a = m.M
	if af == 0 {
		M8 = 0
		goto bU
	}
	ap1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ap2 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ap2)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = oc
	Io = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < Io {
		goto m3
	}
	*(*int32)(unsafe.Add(a, uint32(oc))) = Io + 1
m3:
	ap3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap4 = m.G16
	ap5 = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[392])))
	if ap3 != ap4 {
		goto m4
	}
	ap6 = m.Env.PyDict_SetItem(m, c, Ip, af)
	a = m.M
	Iq = ap6
m5:
	if 0 <= Iq {
		goto m6
	}
	M8 = af
	goto bU
m4:
	ap7 = m.Env.PyObject_SetItem(m, c, Ip, af)
	a = m.M
	Iq = ap7
	goto m5
m6:
	Ir = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Ir {
		goto fq
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Is
	if Is != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
fq:
	dm = m.G1
	ap8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[393])))
	ap9 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[58])))
	aqa = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	aqb = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[394])))
	au = Fn3466(m, dm+820064, 0, ap8, ap9, aqa, aqb)
	a = m.M
	if au == 0 {
		M7 = 0
		goto bV
	}
	aqc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	aqd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqe = m.G16
	aqf = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(aqf)+uint32(_consts[395])))
	if aqd != aqe {
		goto m7
	}
	aqg = m.Env.PyDict_SetItem(m, c, It, au)
	a = m.M
	Iu = aqg
m8:
	if 0 <= Iu {
		goto m9
	}
	M7 = au
	goto bV
m7:
	aqh = m.Env.PyObject_SetItem(m, c, It, au)
	a = m.M
	Iu = aqh
	goto m8
m9:
	Iv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < Iv {
		goto fr
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = Iw
	if Iw != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
fr:
	dn = m.G1
	aqi = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[396])))
	aqj = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[58])))
	aqk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	aql = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[397])))
	av = Fn3466(m, dn+820080, 0, aqi, aqj, aqk, aql)
	a = m.M
	if av == 0 {
		M6 = 0
		goto bW
	}
	aqm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	aqn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqo = m.G16
	aqp = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[398])))
	if aqn != aqo {
		goto na
	}
	aqq = m.Env.PyDict_SetItem(m, c, Ix, av)
	a = m.M
	Iy = aqq
nb:
	if 0 <= Iy {
		goto nc
	}
	M6 = av
	goto bW
na:
	aqr = m.Env.PyObject_SetItem(m, c, Ix, av)
	a = m.M
	Iy = aqr
	goto nb
nc:
	Iz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Iz {
		goto fs
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = IA
	if IA != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
fs:
	do = m.G1
	aqs = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[399])))
	aqt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[58])))
	aqu = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	aqv = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[400])))
	aw = Fn3466(m, do+820096, 0, aqs, aqt, aqu, aqv)
	a = m.M
	if aw == 0 {
		M5 = 0
		goto bX
	}
	aqw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	aqx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqy = m.G16
	aqz = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[401])))
	if aqx != aqy {
		goto nd
	}
	aqA = m.Env.PyDict_SetItem(m, c, IB, aw)
	a = m.M
	IC = aqA
ne:
	if 0 <= IC {
		goto nf
	}
	M5 = aw
	goto bX
nd:
	aqB = m.Env.PyObject_SetItem(m, c, IB, aw)
	a = m.M
	IC = aqB
	goto ne
nf:
	ID = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ID {
		goto ft
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = IE
	if IE != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ft:
	dp = m.G1
	aqC = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[402])))
	aqD = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[58])))
	aqE = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	aqF = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[403])))
	ax = Fn3466(m, dp+820112, 0, aqC, aqD, aqE, aqF)
	a = m.M
	if ax == 0 {
		M4 = 0
		goto bY
	}
	aqG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	aqH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqI = m.G16
	aqJ = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[404])))
	if aqH != aqI {
		goto ng
	}
	aqK = m.Env.PyDict_SetItem(m, c, IF, ax)
	a = m.M
	IG = aqK
nh:
	if 0 <= IG {
		goto ni
	}
	M4 = ax
	goto bY
ng:
	aqL = m.Env.PyObject_SetItem(m, c, IF, ax)
	a = m.M
	IG = aqL
	goto nh
ni:
	IH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < IH {
		goto fu
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = II
	if II != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
fu:
	dq = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[405])))
	aqN = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[58])))
	aqO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	aqP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[406])))
	ay = Fn3466(m, dq+820128, 0, aqM, aqN, aqO, aqP)
	a = m.M
	if ay == 0 {
		M3 = 0
		goto bZ
	}
	aqQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	aqR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqS = m.G16
	aqT = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(aqT)+uint32(_consts[407])))
	if aqR != aqS {
		goto nj
	}
	aqU = m.Env.PyDict_SetItem(m, c, IJ, ay)
	a = m.M
	IK = aqU
nk:
	if 0 <= IK {
		goto nl
	}
	M3 = ay
	goto bZ
nj:
	aqV = m.Env.PyObject_SetItem(m, c, IJ, ay)
	a = m.M
	IK = aqV
	goto nk
nl:
	IL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < IL {
		goto fv
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = IM
	if IM != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
fv:
	dr = m.G1
	aqW = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[408])))
	aqX = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[58])))
	aqY = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[409])))
	az = Fn3466(m, dr+820144, 0, aqW, aqX, aqY, aqZ)
	a = m.M
	if az == 0 {
		M2 = 0
		goto b0
	}
	aq0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	aq1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq2 = m.G16
	aq3 = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(aq3)+uint32(_consts[410])))
	if aq1 != aq2 {
		goto nm
	}
	aq4 = m.Env.PyDict_SetItem(m, c, IN, az)
	a = m.M
	IO = aq4
nn:
	if 0 <= IO {
		goto no
	}
	M2 = az
	goto b0
nm:
	aq5 = m.Env.PyObject_SetItem(m, c, IN, az)
	a = m.M
	IO = aq5
	goto nn
no:
	IP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < IP {
		goto fw
	}
	IQ = IP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = IQ
	if IQ != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
fw:
	ds = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[411])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[58])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[412])))
	ag = Fn3466(m, ds+820160, 0, aq6, aq7, aq8, aq9)
	a = m.M
	if ag == 0 {
		M1 = 0
		goto b1
	}
	ara = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	arb = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(arb)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = od
	IR = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < IR {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(od))) = IR + 1
np:
	arc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ard = m.G16
	are = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(are)+uint32(_consts[414])))
	if arc != ard {
		goto nq
	}
	arf = m.Env.PyDict_SetItem(m, c, IS, ag)
	a = m.M
	IT = arf
nr:
	if 0 <= IT {
		goto ns
	}
	M1 = ag
	goto b1
nq:
	arg = m.Env.PyObject_SetItem(m, c, IS, ag)
	a = m.M
	IT = arg
	goto nr
ns:
	IU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < IU {
		goto fx
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = IV
	if IV != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
fx:
	dt = m.G1
	arh = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[415])))
	ari = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[58])))
	arj = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	ark = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[416])))
	ah = Fn3466(m, dt+820176, 0, arh, ari, arj, ark)
	a = m.M
	if ah == 0 {
		M0 = 0
		goto b2
	}
	arl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	arm = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = oe
	IW = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < IW {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(oe))) = IW + 1
nt:
	arn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aro = m.G16
	arp = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(arp)+uint32(_consts[417])))
	if arn != aro {
		goto nu
	}
	arq = m.Env.PyDict_SetItem(m, c, IX, ah)
	a = m.M
	IY = arq
nv:
	if 0 <= IY {
		goto nw
	}
	M0 = ah
	goto b2
nu:
	arr = m.Env.PyObject_SetItem(m, c, IX, ah)
	a = m.M
	IY = arr
	goto nv
nw:
	IZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < IZ {
		goto fy
	}
	I0 = IZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = I0
	if I0 != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
fy:
	ff = 0
	ars = m.G1
	art = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[50])))
	S = Fn3465(m, art)
	a = m.M
	if S == 0 {
		e = c
		f = 1345
		g = 0
		h = ff
		i = j
		goto a
	}
	aru = m.G18
	if S == aru {
		goto fz
	}
	arv = m.G17
	if S == arv {
		goto fz
	}
	arw = m.G5
	if S != arw {
		goto nx
	}
fz:
	arx = m.G18
	I2 = base.B2i32(S == arx)
ny:
	I3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < I3 {
		goto fA
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = I4
	if I4 != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
fA:
	if I2 == 0 {
		goto u
	}
	ary = m.G1
	arz = *(*int32)(unsafe.Add(a, uint32(ary)+uint32(_consts[417])))
	I5 = m.Env.PyObject_GetItem(m, c, arz)
	a = m.M
	if I5 != 0 {
		aT = I5
		goto fB
	}
	arA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	arB = *(*int32)(unsafe.Add(a, uint32(arA)+uint32(_consts[417])))
	I6 = Fn3465(m, arB)
	a = m.M
	if I6 != 0 {
		aT = I6
		goto fB
	}
	e = c
	f = 1347
	g = 0
	h = ff
	i = j
	goto a
nx:
	I1 = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if 0 <= I1 {
		I2 = I1
		goto ny
	}
	e = c
	f = 1345
	g = S
	h = 0
	i = j
	goto a
u:
	arS = m.G1
	arT = *(*int32)(unsafe.Add(a, uint32(arS)+uint32(_consts[23])))
	aA = Fn3465(m, arT)
	a = m.M
	if aA != 0 {
		goto nz
	}
	e = c
	f = 1358
	g = 0
	h = ff
	i = j
	goto a
fB:
	arC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	arD = m.G16
	arE = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[418])))
	if arC != arD {
		goto nA
	}
	arF = m.Env.PyDict_SetItem(m, c, I7, aT)
	a = m.M
	I8 = arF
nB:
	if 0 <= I8 {
		goto nC
	}
	e = c
	f = 1347
	g = aT
	h = 0
	i = j
	goto a
nA:
	arG = m.Env.PyObject_SetItem(m, c, I7, aT)
	a = m.M
	I8 = arG
	goto nB
nC:
	I9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < I9 {
		goto fC
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Ja
	if Ja != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
fC:
	du = m.G1
	arH = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[415])))
	arI = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[58])))
	arJ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	arK = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[419])))
	ai = Fn3466(m, du+820192, 0, arH, arI, arJ, arK)
	a = m.M
	if ai == 0 {
		MZ = 0
		goto b3
	}
	arL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	arM = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(arM)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = of
	Jb = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < Jb {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(of))) = Jb + 1
nD:
	arN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	arO = m.G16
	arP = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(arP)+uint32(_consts[417])))
	if arN != arO {
		goto nE
	}
	arQ = m.Env.PyDict_SetItem(m, c, Jc, ai)
	a = m.M
	Jd = arQ
nF:
	if 0 <= Jd {
		goto nG
	}
	MZ = ai
	goto b3
nE:
	arR = m.Env.PyObject_SetItem(m, c, Jc, ai)
	a = m.M
	Jd = arR
	goto nF
nG:
	Je = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Je {
		goto u
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Jf
	if Jf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto u
nz:
	arU = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(arU)+uint32(_consts[178])))
	arV = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Jh = *(*int32)(unsafe.Add(a, uint32(arV)+72))
	if Jh == 0 {
		goto nH
	}
	arW = m.T0[Jh].(func(*base.Module, int32, int32) int32)(m, aA, Jg)
	a = m.M
	og = arW
nI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = og
	if og != 0 {
		goto nJ
	}
	e = c
	f = 1358
	g = aA
	h = ff
	i = j
	goto a
nH:
	arX = m.Env.PyObject_GetAttr(m, aA, Jg)
	a = m.M
	og = arX
	goto nI
nJ:
	Ji = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Ji {
		goto fD
	}
	Jj = Ji + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Jj
	if Jj != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
fD:
	arY = m.G1
	arZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ar0 = *(*int32)(unsafe.Add(a, uint32(arY)+uint32(_consts[420])))
	Jk = Fn3470(m, arZ, ar0)
	a = m.M
	if !(0 <= Jk) {
		Jl = 0
		e = c
		f = 1358
		g = Jl
		h = Jl
		i = j
		goto a
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jm = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < Jm {
		goto fE
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = Jn
	if Jn != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
fE:
	Jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jo
	oi = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[1])))
	Jq = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[58])))
	Jr = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[421])))
	if Jk == Jo {
		goto nK
	}
	Js = m.G1
	Jt = 0
	ar1 = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[422])))
	oj = Fn3466(m, Js+820208, Jt, Jr, Jq, Jp, ar1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oj
	if oj == Jt {
		goto b4
	}
	ar2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oj)
	a = m.M
	ar3 = m.G1
	ar4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ok = *(*int32)(unsafe.Add(a, uint32(ar3)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(ar4)+64)) = ok
	Ju = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < Ju {
		goto nL
	}
	*(*int32)(unsafe.Add(a, uint32(ok))) = Ju + 1
nL:
	ar5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar6 = m.G16
	ar7 = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(ar7)+uint32(_consts[423])))
	Jw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar5 != ar6 {
		goto nM
	}
	ar8 = m.Env.PyDict_SetItem(m, c, Jv, Jw)
	a = m.M
	Jx = ar8
nN:
	if Jx < 0 {
		goto b4
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jy = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < Jy {
		goto v
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(ol))) = Jz
	if Jz == 0 {
		JI = ol
		goto fF
	}
v:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = op
	dv = m.G1
	asj = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[424])))
	ask = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[58])))
	asl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	asm = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[425])))
	oq = Fn3466(m, dv+820240, op, asj, ask, asl, asm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oq
	if oq == op {
		goto b6
	}
	asn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oq)
	a = m.M
	aso = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asp = m.G16
	asq = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[426])))
	JK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aso != asp {
		goto nO
	}
	asr = m.Env.PyDict_SetItem(m, c, JJ, JK)
	a = m.M
	JL = asr
nP:
	if JL < 0 {
		goto b6
	}
	or = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JM = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < JM {
		goto fG
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = JN
	if JN != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
fG:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = os
	dw = m.G1
	ast = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[427])))
	asu = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[58])))
	asv = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	asw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[428])))
	ot = Fn3466(m, dw+820256, os, ast, asu, asv, asw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ot
	if ot == os {
		goto b7
	}
	asx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ot)
	a = m.M
	asy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asz = m.G16
	asA = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(asA)+uint32(_consts[429])))
	JP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if asy != asz {
		goto nQ
	}
	asB = m.Env.PyDict_SetItem(m, c, JO, JP)
	a = m.M
	JQ = asB
nR:
	if JQ < 0 {
		goto b7
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JR = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < JR {
		goto fH
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(ou))) = JS
	if JS != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, ou)
	a = m.M
fH:
	JT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JT
	asD = m.G1
	asE = *(*int32)(unsafe.Add(a, uint32(asD)+uint32(_consts[23])))
	ov = Fn3465(m, asE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ov
	if ov == JT {
		goto b8
	}
	asF = m.G1
	asG = *(*int32)(unsafe.Add(a, uint32(asF)+uint32(_consts[430])))
	JU = m.Env.PyObject_HasAttrWithError(m, ov, asG)
	a = m.M
	if JU == -1 {
		goto b8
	}
	ow = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JV = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < JV {
		goto fI
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = JW
	if JW != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
fI:
	JX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JX
	ox = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[1])))
	JZ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[58])))
	J0 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[431])))
	if JU == JX {
		goto nS
	}
	J1 = m.G1
	J2 = 0
	asH = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[432])))
	oy = Fn3466(m, J1+820272, J2, J0, JZ, JY, asH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oy
	if oy == J2 {
		goto b9
	}
	asI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oy)
	a = m.M
	asJ = m.G1
	asK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oz = *(*int32)(unsafe.Add(a, uint32(asJ)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(asK)+64)) = oz
	J3 = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < J3 {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(oz))) = J3 + 1
nT:
	asL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asM = m.G16
	asN = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(asN)+uint32(_consts[433])))
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if asL != asM {
		goto nU
	}
	asO = m.Env.PyDict_SetItem(m, c, J4, J5)
	a = m.M
	J6 = asO
nV:
	if J6 < 0 {
		goto b9
	}
	oA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J7 = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < J7 {
		goto w
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = J8
	if J8 == 0 {
		Kh = oA
		goto fJ
	}
w:
	Ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ki
	asZ = m.G1
	as0 = *(*int32)(unsafe.Add(a, uint32(asZ)+uint32(_consts[23])))
	oE = Fn3465(m, as0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oE
	if oE == Ki {
		goto cb
	}
	as1 = m.G1
	as2 = *(*int32)(unsafe.Add(a, uint32(as1)+uint32(_consts[434])))
	Kj = m.Env.PyObject_HasAttrWithError(m, oE, as2)
	a = m.M
	if Kj == -1 {
		goto cb
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kk = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < Kk {
		goto fK
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = Kl
	if Kl != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
fK:
	Km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Km
	oG = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	Ko = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[58])))
	Kp = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[435])))
	if Kj == Km {
		goto nW
	}
	Kq = m.G1
	Kr = 0
	as3 = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[436])))
	oH = Fn3466(m, Kq+820304, Kr, Kp, Ko, Kn, as3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oH
	if oH == Kr {
		goto cc
	}
	as4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oH)
	a = m.M
	as5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as6 = m.G16
	as7 = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(as7)+uint32(_consts[437])))
	Kt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as5 != as6 {
		goto nX
	}
	as8 = m.Env.PyDict_SetItem(m, c, Ks, Kt)
	a = m.M
	Ku = as8
nY:
	if Ku < 0 {
		goto cc
	}
	oI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kv = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < Kv {
		goto x
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = Kw
	if Kw == 0 {
		KE = oI
		goto fL
	}
x:
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oL
	dx = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[438])))
	ati = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[58])))
	atj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	atk = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[439])))
	oM = Fn3466(m, dx+820336, oL, ath, ati, atj, atk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oM
	if oM == oL {
		goto ce
	}
	atl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oM)
	a = m.M
	atm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	atn = m.G16
	ato = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(ato)+uint32(_consts[440])))
	KG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if atm != atn {
		goto nZ
	}
	atp = m.Env.PyDict_SetItem(m, c, KF, KG)
	a = m.M
	KH = atp
n0:
	if KH < 0 {
		goto ce
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KI = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < KI {
		goto fM
	}
	KJ = KI + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = KJ
	if KJ != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
fM:
	KK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KK
	dy = m.G1
	atr = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[441])))
	ats = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[58])))
	att = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	atu = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[442])))
	oO = Fn3466(m, dy+820352, 2, atr, ats, att, atu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oO
	if oO == KK {
		goto cg
	}
	atv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oO)
	a = m.M
	atw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU = Fn3469(m, atw)
	a = m.M
	if aU == 0 {
		goto cg
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KL = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < KL {
		goto fN
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = KM
	if KM != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	atx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aty = m.G16
	atz = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(atz)+uint32(_consts[443])))
	if atx != aty {
		goto n1
	}
	atA = m.Env.PyDict_SetItem(m, c, KN, aU)
	a = m.M
	KO = atA
n2:
	if 0 <= KO {
		goto n3
	}
	MN = aU
	goto cf
fF:
	m.Env.X_Py_Dealloc(m, JI)
	a = m.M
	goto v
nK:
	JA = m.G1
	JB = 0
	asa = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[444])))
	om = Fn3466(m, JA+820224, JB, Jr, Jq, Jp, asa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = om
	if om == JB {
		goto b5
	}
	asb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, om)
	a = m.M
	asc = m.G1
	asd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	on = *(*int32)(unsafe.Add(a, uint32(asc)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(asd)+64)) = on
	JC = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < JC {
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(on))) = JC + 1
n4:
	ase = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asf = m.G16
	asg = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(asg)+uint32(_consts[423])))
	JE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ase != asf {
		goto n5
	}
	ash = m.Env.PyDict_SetItem(m, c, JD, JE)
	a = m.M
	JF = ash
n6:
	if JF < 0 {
		goto b5
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JG = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < JG {
		goto v
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = JH
	if JH != 0 {
		goto v
	}
	JI = oo
	goto fF
nM:
	ar9 = m.Env.PyObject_SetItem(m, c, Jv, Jw)
	a = m.M
	Jx = ar9
	goto nN
n5:
	asi = m.Env.PyObject_SetItem(m, c, JD, JE)
	a = m.M
	JF = asi
	goto n6
nO:
	ass = m.Env.PyObject_SetItem(m, c, JJ, JK)
	a = m.M
	JL = ass
	goto nP
nQ:
	asC = m.Env.PyObject_SetItem(m, c, JO, JP)
	a = m.M
	JQ = asC
	goto nR
fJ:
	m.Env.X_Py_Dealloc(m, Kh)
	a = m.M
	goto w
nS:
	J9 = m.G1
	Ka = 0
	asQ = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[445])))
	oB = Fn3466(m, J9+820288, Ka, J0, JZ, JY, asQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oB
	if oB == Ka {
		goto ca
	}
	asR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oB)
	a = m.M
	asS = m.G1
	asT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oC = *(*int32)(unsafe.Add(a, uint32(asS)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(asT)+64)) = oC
	Kb = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < Kb {
		goto n7
	}
	*(*int32)(unsafe.Add(a, uint32(oC))) = Kb + 1
n7:
	asU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asV = m.G16
	asW = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(asW)+uint32(_consts[433])))
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if asU != asV {
		goto n8
	}
	asX = m.Env.PyDict_SetItem(m, c, Kc, Kd)
	a = m.M
	Ke = asX
n9:
	if Ke < 0 {
		goto ca
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kf = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Kf {
		goto w
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = Kg
	if Kg != 0 {
		goto w
	}
	Kh = oD
	goto fJ
nU:
	asP = m.Env.PyObject_SetItem(m, c, J4, J5)
	a = m.M
	J6 = asP
	goto nV
n8:
	asY = m.Env.PyObject_SetItem(m, c, Kc, Kd)
	a = m.M
	Ke = asY
	goto n9
fL:
	m.Env.X_Py_Dealloc(m, KE)
	a = m.M
	goto x
nW:
	Kx = m.G1
	Ky = 0
	ata = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[446])))
	oJ = Fn3466(m, Kx+820320, Ky, Kp, Ko, Kn, ata)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oJ
	if oJ == Ky {
		goto cd
	}
	atb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oJ)
	a = m.M
	atc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	atd = m.G16
	ate = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(ate)+uint32(_consts[437])))
	KA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if atc != atd {
		goto oa
	}
	atf = m.Env.PyDict_SetItem(m, c, Kz, KA)
	a = m.M
	KB = atf
ob:
	if KB < 0 {
		goto cd
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KC = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < KC {
		goto x
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = KD
	if KD != 0 {
		goto x
	}
	KE = oK
	goto fL
nX:
	as9 = m.Env.PyObject_SetItem(m, c, Ks, Kt)
	a = m.M
	Ku = as9
	goto nY
oa:
	atg = m.Env.PyObject_SetItem(m, c, Kz, KA)
	a = m.M
	KB = atg
	goto ob
nZ:
	atq = m.Env.PyObject_SetItem(m, c, KF, KG)
	a = m.M
	KH = atq
	goto n0
n1:
	atB = m.Env.PyObject_SetItem(m, c, KN, aU)
	a = m.M
	KO = atB
	goto n2
n3:
	KP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < KP {
		goto fO
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = KQ
	if KQ != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
fO:
	dz = m.G1
	atC = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[447])))
	atD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[58])))
	atE = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	atF = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[448])))
	aB = Fn3466(m, dz+820368, 0, atC, atD, atE, atF)
	a = m.M
	if aB == 0 {
		MM = 0
		goto ch
	}
	atG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	atH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	atI = m.G16
	atJ = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(atJ)+uint32(_consts[209])))
	if atH != atI {
		goto oc
	}
	atK = m.Env.PyDict_SetItem(m, c, KR, aB)
	a = m.M
	KS = atK
od:
	if 0 <= KS {
		goto oe
	}
	MM = aB
	goto ch
oc:
	atL = m.Env.PyObject_SetItem(m, c, KR, aB)
	a = m.M
	KS = atL
	goto od
oe:
	KT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < KT {
		goto fP
	}
	KU = KT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = KU
	if KU != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
fP:
	dA = m.G1
	atM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[449])))
	atN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[58])))
	atO = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	atP = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[450])))
	aV = Fn3466(m, dA+820384, 2, atM, atN, atO, atP)
	a = m.M
	if aV == 0 {
		goto cj
	}
	atQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	KV = Fn3469(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KV
	if KV == 0 {
		ML = aV
		goto ci
	}
	KW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < KW {
		goto fQ
	}
	KX = KW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = KX
	if KX != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
fQ:
	atR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	atS = m.G16
	atT = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(atT)+uint32(_consts[451])))
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if atR != atS {
		goto of
	}
	atU = m.Env.PyDict_SetItem(m, c, KY, KZ)
	a = m.M
	K0 = atU
og:
	if K0 < 0 {
		goto cj
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K1 = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < K1 {
		goto fR
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(oQ))) = K2
	if K2 != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, oQ)
	a = m.M
fR:
	K3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K3
	atW = m.G1
	atX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atY = *(*int32)(unsafe.Add(a, uint32(atW)+uint32(_consts[55])))
	atZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oR = Fn3464(m, atX, atY, atZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oR
	if oR == K3 {
		a3 = c
		a4 = eW
		a5 = j
		goto l
	}
	at0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oR)
	a = m.M
	K4 = m.G1
	at1 = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[1])))
	at2 = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[55])))
	at3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	at4 = m.Env.PyDict_SetItem(m, at1, at2, at3)
	a = m.M
	if at4 < 0 {
		a3 = c
		a4 = eW
		a5 = j
		goto l
	}
	oS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K5 = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < K5 {
		goto fS
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = K6
	if K6 != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	K7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K7 {
		goto fT
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K8
	if K8 != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fT:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K9 = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < K9 {
		goto fU
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = La
	if La != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
fU:
	Lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lb
	oU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Lc = *(*int32)(unsafe.Add(a, uint32(oU)))
	if 1073741823 < Lc {
		goto fV
	}
	Ld = Lc + -1
	*(*int32)(unsafe.Add(a, uint32(oU))) = Ld
	if Ld != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	at5 = m.G1
	at6 = *(*int32)(unsafe.Add(a, uint32(at5)+uint32(_consts[55])))
	Le = Fn3465(m, at6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Le
	if Le != 0 {
		goto oh
	}
	r = Lb
	s = 1486
	t = j
	goto d
of:
	atV = m.Env.PyObject_SetItem(m, c, KY, KZ)
	a = m.M
	K0 = atV
	goto og
oh:
	at7 = m.G1
	at8 = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[54])))
	oV = Fn3465(m, at8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oV
	if oV == 0 {
		aD = 1486
		aE = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oV
	at9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at9
	Lf = 1
	Lg = 1486
	x = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if x == 0 {
		B = Lg
		C = Lf
		goto f
	}
	oW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Lh = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < Lh {
		goto fW
	}
	Li = Lh + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = Li
	if Li != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lj = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < Lj {
		goto fX
	}
	Lk = Lj + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = Lk
	if Lk != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	Ll = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Ll {
		Lm = x
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Ll + 1
	aua = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lm = aua
oi:
	Ln = Fn3461(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ln
	if Ln == 0 {
		r = x
		s = Lg
		t = Lf
		goto d
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lo = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < Lo {
		goto fY
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = Lp
	if Lp != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
fY:
	Lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lq
	aub = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oZ = Fn3462(m, aub)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oZ
	if oZ == 0 {
		l = x
		n = 1486
		o = Lq
		goto b
	}
	o0 = m.G1
	auc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Lr = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[56])))
	aud = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[58])))
	aue = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[452])))
	o1 = Fn3463(m, oZ, auc, Lr, Lr, aud, aue)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o1
	aW = 1
	fg = 1486
	if o1 == 0 {
		r = x
		s = fg
		t = aW
		goto d
	}
	auf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if auf == x {
		goto oj
	}
	aug = m.G1
	auh = m.Env.PyDict_SetItemString(m, o1, aug+96764, x)
	a = m.M
	if auh < 0 {
		a3 = x
		a4 = fg
		a5 = aW
		goto l
	}
oj:
	Ls = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Ls {
		goto fZ
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Lt
	if Lt != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
fZ:
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aui = *(*int32)(unsafe.Add(a, uint32(o2)+4))
	auj = m.G16
	Lu = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[4])))
	Lw = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[42])))
	if aui != auj {
		goto ok
	}
	auk = m.Env.PyDict_SetItem(m, o2, Lw, Lv)
	a = m.M
	Lx = auk
ol:
	fh = 0
	if fh <= Lx {
		goto om
	}
	bg = 1491
	bh = fh
	bi = aW
	goto o
ok:
	aul = m.Env.PyObject_SetItem(m, o2, Lw, Lv)
	a = m.M
	Lx = aul
	goto ol
om:
	aum = m.G1
	aun = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[23])))
	aC = Fn3465(m, aun)
	a = m.M
	if aC == 0 {
		pk = 0
		pl = fh
		goto aa
	}
	auo = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(auo)+uint32(_consts[178])))
	aup = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Lz = *(*int32)(unsafe.Add(a, uint32(aup)+72))
	if Lz == 0 {
		goto on
	}
	auq = m.T0[Lz].(func(*base.Module, int32, int32) int32)(m, aC, Ly)
	a = m.M
	aX = auq
oo:
	if aX != 0 {
		goto op
	}
	pk = aC
	pl = fh
	goto aa
on:
	aur = m.Env.PyObject_GetAttr(m, aC, Ly)
	a = m.M
	aX = aur
	goto oo
op:
	LA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < LA {
		goto f0
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = LB
	if LB != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
f0:
	aus = m.G1
	aut = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[420])))
	LC = Fn3470(m, aX, aut)
	a = m.M
	if !(0 <= LC) {
		pk = 0
		pl = aX
		goto aa
	}
	LD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < LD {
		goto f1
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = LE
	if LE != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
f1:
	if LC == 0 {
		goto y
	}
	dB = m.G1
	auu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[453])))
	auv = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[58])))
	auw = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	aux = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[454])))
	aY = Fn3466(m, dB+820400, 1, auu, auv, auw, aux)
	a = m.M
	if aY != 0 {
		goto oq
	}
	o3 = 0
	e = o3
	f = 1494
	g = o3
	h = o3
	i = 1
	goto a
y:
	auD = m.G1
	auE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auF = *(*int32)(unsafe.Add(a, uint32(auD)+uint32(_consts[56])))
	auG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	auH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZ = Fn3464(m, auE, auF, auG, auH)
	a = m.M
	if aZ == 0 {
		B = fg
		C = aW
		goto f
	}
	auI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	LI = m.G1
	auJ = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[1])))
	auK = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[56])))
	auL = m.Env.PyDict_SetItem(m, auJ, auK, aZ)
	a = m.M
	if 0 <= auL {
		goto or
	}
	LJ = 0
	e = LJ
	f = fg
	g = aZ
	h = LJ
	i = aW
	goto a
oq:
	auy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	auz = m.G1
	auA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	auB = *(*int32)(unsafe.Add(a, uint32(auz)+uint32(_consts[81])))
	auC = Fn3467(m, auA, auB, aY)
	a = m.M
	if !(0 <= auC) {
		LF = 0
		e = LF
		f = 1494
		g = aY
		h = LF
		i = 1
		goto a
	}
	LG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < LG {
		goto y
	}
	LH = LG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = LH
	if LH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto y
or:
	LK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < LK {
		goto f2
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = LL
	if LL != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
f2:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	LM = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < LM {
		goto f3
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = LN
	if LN != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LO = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 1073741823 < LO {
		goto f4
	}
	LP = LO + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = LP
	if LP != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	LQ = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < LQ {
		goto f5
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = LR
	if LR != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
f5:
	LS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = LS
	auM = m.G1
	auN = *(*int32)(unsafe.Add(a, uint32(auM)+uint32(_consts[55])))
	LT = Fn3465(m, auN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = LT
	if LT == 0 {
		r = LS
		s = 1498
		t = aW
		goto d
	}
	auO = m.G1
	auP = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[220])))
	o7 = Fn3465(m, auP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o7
	if o7 == 0 {
		aD = 1498
		aE = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o7
	auQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = auQ
	LU = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = LU
	LV = 1
	LW = 1498
	if LU == 0 {
		B = LW
		C = LV
		goto f
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	LX = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < LX {
		goto f6
	}
	LY = LX + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = LY
	if LY != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, o8)
	a = m.M
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LZ = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < LZ {
		goto f7
	}
	L0 = LZ + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = L0
	if L0 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
f7:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fi
	L3 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < L3 {
		L4 = fi
		goto os
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = L3 + 1
	auR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L4 = auR
os:
	L6 = Fn3461(m, L4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L6
	if L6 == 0 {
		B = LW
		C = LV
		goto f
	}
	pa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ma = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < Ma {
		goto f8
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = Mb
	if Mb != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
f8:
	Mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Mc
	auS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pb = Fn3462(m, auS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pb
	if pb == 0 {
		aD = 1498
		aE = Mc
		goto k
	}
	pc = m.G1
	bf = 1
	fj = 1498
	auT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Md = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[41])))
	auU = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[58])))
	auV = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[455])))
	q = Fn3463(m, pb, auT, Md, Md, auU, auV)
	a = m.M
	if q != 0 {
		goto gP
	}
	B = fj
	C = bf
	goto f
gR:
	au3 = m.Env.PyObject_SetItem(m, q, Mi, Mh)
	a = m.M
	Mj = au3
	goto gS
gT:
	au4 = m.G1
	au5 = *(*int32)(unsafe.Add(a, uint32(au4)+uint32(_consts[23])))
	dC = Fn3465(m, au5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	if dC == 0 {
		pj = fl
		goto ab
	}
	au6 = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(au6)+uint32(_consts[178])))
	au7 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	Ml = *(*int32)(unsafe.Add(a, uint32(au7)+72))
	if Ml == 0 {
		goto ot
	}
	au8 = m.T0[Ml].(func(*base.Module, int32, int32) int32)(m, dC, Mk)
	a = m.M
	a0 = au8
ou:
	if a0 == 0 {
		pj = fl
		goto ab
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Mm = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < Mm {
		goto f9
	}
	Mn = Mm + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = Mn
	if Mn != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
f9:
	Mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mo
	ava = m.G1
	avb = *(*int32)(unsafe.Add(a, uint32(ava)+uint32(_consts[420])))
	Mp = Fn3471(m, a0, avb)
	a = m.M
	if Mo <= Mp {
		goto ov
	}
	pj = a0
	goto ab
ot:
	au9 = m.Env.PyObject_GetAttr(m, dC, Mk)
	a = m.M
	a0 = au9
	goto ou
ov:
	Mq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Mq {
		goto ga
	}
	Mr = Mq + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = Mr
	if Mr != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ga:
	if Mp == 0 {
		goto z
	}
	dD = m.G1
	avc = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[456])))
	avd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[58])))
	ave = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	avf = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[457])))
	a1 = Fn3466(m, dD+820416, 1, avc, avd, ave, avf)
	a = m.M
	if a1 != 0 {
		goto ow
	}
	Ms = 0
	e = Ms
	f = 1506
	g = q
	h = Ms
	i = 1
	goto a
z:
	avk = m.G1
	avl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	avm = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[41])))
	avn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2 = Fn3464(m, avl, avm, avn, q)
	a = m.M
	if a2 != 0 {
		goto gN
	}
	bg = fj
	bh = q
	bi = bf
	goto o
ow:
	avg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	avh = m.G1
	avi = *(*int32)(unsafe.Add(a, uint32(avh)+uint32(_consts[81])))
	avj = Fn3467(m, q, avi, a1)
	a = m.M
	if !(0 <= avj) {
		e = a1
		f = 1506
		g = q
		h = 0
		i = 1
		goto a
	}
	Mt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Mt {
		goto z
	}
	Mu = Mt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Mu
	if Mu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto z
gO:
	Mx = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Mx {
		goto gb
	}
	My = Mx + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = My
	if My != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
gb:
	Mz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Mz {
		goto gc
	}
	MA = Mz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = MA
	if MA != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
gc:
	pf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MB = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < MB {
		goto gd
	}
	MC = MB + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = MC
	if MC != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
gd:
	MD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = MD
	pg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ME = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < ME {
		goto ge
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = MF
	if MF != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, pg)
	a = m.M
ge:
	MG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = MG
	ph = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ph
	if ph == MG {
		u = MD
		goto c
	}
	MH = 0
	MI = m.G1
	avs = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[1])))
	avt = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[458])))
	avu = m.Env.PyDict_SetItem(m, avs, avt, ph)
	a = m.M
	if avu < MH {
		u = MH
		goto c
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	MJ = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < MJ {
		goto j
	}
	MK = MJ + -1
	*(*int32)(unsafe.Add(a, uint32(pi))) = MK
	if MK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, pi)
	a = m.M
	goto j
gi:
	avC = m.Env.PyErr_Occurred(m)
	a = m.M
	if avC != 0 {
		goto j
	}
	avD = m.G1
	avE = m.G3
	avF = *(*int32)(unsafe.Add(a, uint32(avE)))
	m.Env.PyErr_SetString(m, avF, avD+74146)
	a = m.M
	goto j
gk:
	Ov = 0
	goto gl
}
func Fn9020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fH, b, bS, fI, ap, bT, a1, bU, a2, bV, fJ, fK, a3, bW, a4, bX int32
	var aq, fL, fM, fN, fO, fP, bY, a5, a6, bZ, fQ, b0, b1, a7, O, P int32
	var fR, fS, fT, fU, b2, fV, c, H, l, a8, b3, fW, a9, fX, ab, b4 int32
	var b5, fY, fZ, f0, b6, ba, I, f1, b7, f2, b8, f3, f4, v, b9, ca int32
	var cb, f5, f6, ar, bb, cc, cd, ce, cf, ac, cg, ch, ci, f7, as, cj int32
	var ck, cl, cm, cn, t, co, f8, f9, cp, cq, cr, cs, ct, at, ga, cu int32
	var gb, bc, au, av, aw, cv, ax, p, ad, cw, d, j, gc, gd, cx, ge int32
	var bd, cy, be, cz, cA, bf, ay, bg, cB, gf, gg, gh, cC, cD, gi, gj int32
	var az, cE, cF, gk, gl, cG, cH, cI, cJ, q, s, cK, cL, n, gm, bh int32
	var J, gn, cM, bi, cN, bj, cO, gp, C, g, k, cP, gq, gr, r, cQ int32
	var cR, cS, cT, aA, cU, gs, gt, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, aB, c6, c7, D, bk, c8, Q, c9, R, da, w, e, db, gu int32
	var bl, gv, ae, dc, dd, gw, gx, gy, de, h, gz, gA, gB, gC, df, gD int32
	var dg, bm, dh, bn, bo, di, dj, bp, dk, gE, af, dl, bq, br, dm, gF int32
	var dn, bs, S, gG, gH, gI, aC, bt, do, bu, dp, gJ, dq, bv, dr, gK int32
	var ds, ag, bw, gL, aD, dt, du, gM, gN, aE, dv, dw, dx, dy, dz, dA int32
	var dB, dC, bx, dD, dE, by, dF, dG, dH, aF, dI, dJ, dK, aG, dL, dM int32
	var dN, dO, dP, dQ, dR, E, dS, dT, T, dU, U, dV, x, f, dW, gO int32
	var bz, gP, ah, dX, dY, gQ, gR, gS, dZ, i, gT, gU, gV, gW, d0, gX int32
	var d1, bA, d2, bB, bC, d3, d4, bD, d5, gY, ai, d6, bE, bF, d7, gZ int32
	var d8, bG, V, g0, g1, g2, aH, bH, d9, bI, ea, g3, eb, bJ, ec, g4 int32
	var ed, aj, bK, g5, aI, ee, ef, g6, g7, aJ, eg, eh, ei, ej, ek, el int32
	var bL, em, o, en, eo, g8, ep, g9, eq, ha, hb, W, er, hc, hd, aK int32
	var es, et, eu, ev, he, ew, ex, ey, ez, aL, eA, eB, eC, eD, eE, aM int32
	var eF, eG, eH, aN, eI, eJ, eK, eL, eM, eN, eO, bM, eP, eQ, F, eR int32
	var y, bN, hf, eS, eT, bO, eU, ak, eV, bP, eW, al, am, eX, eY, eZ int32
	var e0, aO, e1, e2, e3, e4, e5, e6, X, aP, aQ, hg, hh, aR, e7, e8 int32
	var e9, fa, fb, fc, bQ, Y, fd, aS, fe, ff, fg, fh, fi, fj, fk, z int32
	var A, B, aT, fl, fm, G, K, u, aU, fn, fo, aV, fp, fq, fr, fs int32
	var ft, bR, Z, aa, fu, fv, L, N, fw, fx, aW, fy, fz, aX, fA, fB int32
	var an, aY, hi, hj, hk, aZ, fC, fD, a0, fE, fF, fG, ao int32
	var hl int64
	_, _, _, _, _ = fN, gN, g7, hh, hk
	fH = m.G0
	b = fH - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bS = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fI
	hl = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hl
	if l3 == 0 {
		goto aj
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto l
	}
	if ap == 0 {
		goto aj
	}
	bT = l1 + l2<<2
	switch l2 {
	case 0:
		goto aX
	case 1:
		goto ak
	case 2:
		goto aY
	default:
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 80183
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 27635
	fL = m.G15
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aq+124861, b)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a0 == 0 {
		goto r
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fE {
		goto r
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fF
	if fF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
r:
	fG = m.G1
	Fn8765(m, fG+80143, 1409, fG+3787)
	a = m.M
	ao = 0
n:
	m.G0 = b + 112
	return ao
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aZ == 0 {
		goto m
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		goto m
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fD
	if fD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 80183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 27635
	hi = m.G15
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, aY+124861, b+32)
	a = m.M
	goto l
a0:
	an = O + 2
	goto e
a1:
	an = O + 3
	goto e
o:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	l = m.Env.PyList_New(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	if l != 0 {
		goto a2
	}
	G = H
	K = 1418
	u = 0
b:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU == 0 {
		goto s
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fn {
		goto s
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fo
	if fo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto t
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto t
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if u == 0 {
		goto u
	}
	fr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fr {
		goto u
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fs
	if fs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	ft = m.G1
	Fn8765(m, ft+80143, K, ft+3787)
	a = m.M
	bR = 0
	if l == bR {
		L = bR
		N = G
		goto v
	}
	Z = bR
	aa = G
w:
	fu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fu {
		L = Z
		N = aa
		goto v
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fv
	if fv != 0 {
		L = Z
		N = aa
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = Z
	N = aa
v:
	if N == 0 {
		goto x
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto x
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		goto y
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fy {
		goto y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fz
	if fz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aX == 0 {
		ao = L
		goto n
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fA {
		ao = L
		goto n
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fB
	if fB != 0 {
		ao = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ao = L
	goto n
al:
	bY = (2 - l2) & 3
	if bY == 0 {
		a7 = l2
		goto a3
	}
	a5 = l2
	a6 = b + 64 + l2<<2
	bZ = bY
a4:
	fQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fQ == 0 {
		an = a5
		goto e
	}
	b0 = a5 + 1
	b1 = bZ + -1
	if b1 != 0 {
		a5 = b0
		a6 = a6 + 4
		bZ = b1
		goto a4
	}
	a7 = b0
a3:
	if uint32(l2+1) < 3 {
		goto o
	}
	O = a7
	P = b + 64 + a7<<2
a5:
	fR = *(*int32)(unsafe.Add(a, uint32(P)))
	if fR == 0 {
		an = O
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if fS != 0 {
		goto a6
	}
	an = O + 1
	goto e
aX:
	fO = m.G1
	fP = Fn8903(m, l3, bT, b+72, b+64, l2, ap, fO+80183)
	a = m.M
	if fP < 0 {
		goto l
	}
	goto al
aj:
	if l2 != 2 {
		goto aZ
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bW {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bW + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bX {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bX + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	goto o
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bV + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	fJ = m.G1
	fK = Fn8903(m, l3, bT, b+72, b+64, l2, ap, fJ+80183)
	a = m.M
	if fK < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto al
aY:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bU + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	goto ak
a6:
	fT = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if fT == 0 {
		goto a0
	}
	fU = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if fU == 0 {
		goto a1
	}
	b2 = O + 4
	if b2 != 2 {
		O = b2
		P = P + 16
		goto a5
	}
	goto o
a2:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	b3 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[461])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[462])))
	fX = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a9, fX)
	a = m.M
	if ab == a8 {
		goto bb
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b4 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b4 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	I = ab
bd:
	f1 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[463])))
	f2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if b8 == 0 {
		goto be
	}
	f3 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, I, b7)
	a = m.M
	v = f3
bf:
	if v == 0 {
		goto am
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto an
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	f5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f6 = m.G12
	if f5 == f6 {
		goto bg
	}
	ac = v
	cg = cb
	ch = b + 76
	ci = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	f7 = Fn8758(m, ac, ch, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f7
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto z
	}
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cj {
		goto z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto ao
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t != 0 {
		goto bi
	}
	G = cl
	K = 1420
	u = 0
	goto b
c:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		G = z
		K = A
		u = B
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fl {
		G = z
		K = A
		u = B
		goto b
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fm
	if fm != 0 {
		G = z
		K = A
		u = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	G = z
	K = A
	u = B
	goto b
ap:
	z = 0
	A = 1420
	B = fk
	goto c
am:
	fk = 0
	goto ap
bb:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aq
	}
	fY = m.G22
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, b5, fZ)
	a = m.M
	if f0 != 0 {
		goto bj
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	fk = b6
	goto ap
aq:
	ba = Fn8768(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	if ba == 0 {
		goto am
	}
	I = ba
	goto bd
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
be:
	f4 = m.Env.PyObject_GetAttr(m, I, b7)
	a = m.M
	v = f4
	goto bf
bg:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	bb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cc + 1
bk:
	cd = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cd {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cd + 1
bl:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto ar
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	ac = bb
	cg = ar
	ch = b + 72
	ci = 2
	goto bh
bi:
	co = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f8 = m.G14
	if co == f8 {
		goto bm
	}
	f9 = m.G13
	if co != f9 {
		goto bn
	}
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if cp <= 1073741823 {
		goto bo
	}
	ax = 0
	p = t
	ad = 0
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	d = cw
	j = ax
a:
	if ad != 0 {
		goto bp
	}
	gc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gd = m.G14
	cx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gc != gd {
		goto bq
	}
	if cx <= j {
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ge+j<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cy < 1073741824 {
		cA = cy
		bf = bd
		goto as
	}
	ay = bd
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	q = ay
	s = j + 1
br:
	if d == 0 {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(n)+92))
	bh = gm
bs:
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	if J == 0 {
		goto bt
	}
	gn = m.G5
	if J != gn {
		goto bu
	}
bt:
	cM = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if cM != 0 {
		bh = cM
		goto bs
	}
	bi = 0
	C = bi
	g = bi
	k = bi
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	r = m.Env.PyObject_VectorcallMethod(m, gr, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto au
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	if r == cS {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cT <= aA {
		goto av
	}
	if aA <= cT>>1 {
		goto av
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cU + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA + 1
	gs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(gs+aA<<2))) = r
by:
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cV {
		goto aw
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cW
	if cW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cX
	if g == cX {
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto C
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if C == 0 {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	if k == 0 {
		d = q
		j = s
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		d = q
		j = s
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		d = q
		j = s
		goto a
	}
ax:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = q
	j = s
	goto a
ay:
	if 1073741823 < bc {
		ax = au
		p = av
		ad = aw
		goto A
	}
	cv = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv != 0 {
		ax = au
		p = av
		ad = aw
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ax = au
	p = av
	ad = aw
	goto A
bn:
	cs = 0
	ct = 1420
	at = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if at != 0 {
		goto bz
	}
	z = cs
	A = ct
	B = 0
	goto c
bo:
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	cr = 0
	bc = cq
	au = cr
	av = t
	aw = cr
	goto ay
bz:
	ga = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ga)+112))
	if cu == 0 {
		z = cs
		A = ct
		B = at
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = gb
	au = -1
	av = at
	aw = cu
	goto ay
p:
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto az
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	gi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	switch gi + 1 {
	case 0:
		z = d
		A = 1427
		B = 0
		goto c
	default:
	case 2:
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cG = 0
	cH = m.Env.PyObject_VectorcallMethod(m, gl, b+72, int32(-2147483646), cG)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto aA
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	if cJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cH != 0 {
		Z = cH
		aa = d
		goto w
	}
	G = d
	K = 1429
	u = cG
	goto b
bp:
	bg = m.T0[ad].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	if bg != 0 {
		q = bg
		s = j
		goto br
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto p
	}
	gf = m.G25
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = Fn8789(m, cB, gg)
	a = m.M
	if gh != 0 {
		goto bC
	}
	z = d
	A = 1420
	B = p
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cA + 1
	ay = bf
	goto at
bq:
	if cx <= j {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+16+j<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cz {
		ay = be
		goto at
	}
	cA = cz
	bf = be
	goto as
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bA:
	gj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	az = *(*int32)(unsafe.Add(a, uint32(gj)))
	cE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cE {
		Z = az
		aa = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cE + 1
	Z = az
	aa = d
	goto w
bu:
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cN + 1
bD:
	bj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cO {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cO + 1
bE:
	gp = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	C = J
	g = bj
	k = gp
	goto bv
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB == 0 {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
E:
	D = *(*int32)(unsafe.Add(a, uint32(n)+88))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	if D != 0 {
		goto bF
	}
	c8 = 0
	w = c8
	e = c8
F:
	db = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[461])))
	bl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[466])))
	gv = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bl, gv)
	a = m.M
	if ae == 0 {
		goto bG
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		h = ae
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc + 1
	h = ae
aB:
	if e == h {
		aD = 1
		goto G
	}
	gz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+84))
	if -1 < gA {
		goto H
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if gB&64 == 0 {
		goto H
	}
	gC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gC)+84))
	if -1 < df {
		goto aC
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if gD&64 == 0 {
		goto aC
	}
	dg = 1
	if e == h {
		af = dg
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bm == 0 {
		goto bH
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if 1 <= dh {
		goto bI
	}
	dl = 0
bJ:
	aD = dl
G:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto aD
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	if D == 0 {
		goto aE
	}
	gM = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if gM == w {
		goto aE
	}
	gN = m.Env.PyException_SetTraceback(m, D, w)
	a = m.M
aE:
	aE = *(*int32)(unsafe.Add(a, uint32(n)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = D
	if aE == 0 {
		goto I
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dv {
		goto I
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dw
	if dw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	if e == 0 {
		goto J
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if w == 0 {
		goto K
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dB
	if aD == dB {
		goto bK
	}
	dC = m.G1
	Fn8765(m, dC+80143, 1422, dC+3787)
	a = m.M
	Fn8918(m, n, b+100, b+104, b+108)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dD {
		goto aF
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dE
	if dE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dF {
		goto aG
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dG
	if dG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aG:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dH
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aF == dH {
		goto L
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = C
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dL
	if aG == dL {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dM {
		goto M
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dN
	if dN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dO {
		goto N
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	if dP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if k == 0 {
		d = q
		j = s
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dQ {
		d = q
		j = s
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dR
	if dR != 0 {
		d = q
		j = s
		goto a
	}
	goto ax
bL:
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c4 {
		goto q
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto q
av:
	gt = m.Env.PyList_Append(m, l, r)
	a = m.M
	if gt == -1 {
		goto bL
	}
	goto by
bF:
	Q = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9 + 1
bM:
	R = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	if R == 0 {
		w = 0
		e = Q
		goto F
	}
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		w = R
		e = Q
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = da + 1
	w = R
	e = Q
	goto F
d:
	fd = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = C
	if aS == 0 {
		goto O
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		goto O
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ff
	if ff != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
O:
	if g == 0 {
		goto P
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fg {
		goto P
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fh
	if fh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if k == 0 {
		goto Q
	}
	fi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fi {
		goto Q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fj
	if fj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	z = q
	A = Y
	B = p
	goto c
bG:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto aH
	}
	gw = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, dd, gx)
	a = m.M
	if gy != 0 {
		goto bN
	}
	Y = 1423
	goto d
aH:
	de = Fn8768(m, bl)
	a = m.M
	if de != 0 {
		h = de
		goto aB
	}
	Y = 1423
	goto d
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
H:
	gL = m.Env.PyErr_GivenExceptionMatches(m, e, h)
	a = m.M
	aD = gL
	goto G
aC:
	if df&67108864 == 0 {
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bq {
		goto bO
	}
	bw = 0
aI:
	aD = bw
	goto G
f:
	dl = af
	goto bJ
bH:
	bp = e
bP:
	if bp == 0 {
		goto bQ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if dk != h {
		bp = dk
		goto bP
	}
	af = dg
	goto f
bI:
	bn = bm + 16
	bo = dh + -1
bR:
	di = *(*int32)(unsafe.Add(a, uint32(bn)))
	dj = base.B2i32(di == h)
	if di == h {
		af = dj
		goto f
	}
	if bo != 0 {
		bn = bn + 4
		bo = bo + -1
		goto bR
	}
	af = dj
	goto f
bQ:
	gE = m.G24
	af = base.B2i32(h == gE)
	goto f
bO:
	br = h + 16
	dm = bq
bS:
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if e == gF {
		goto bT
	}
	dn = dm + -1
	if dn != 0 {
		br = br + 4
		dm = dn
		goto bS
	}
	bs = 0
bU:
	S = *(*int32)(unsafe.Add(a, uint32(h+16+bs<<2)))
	gG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+84))
	if -1 < gH {
		goto g
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if gI&64 == 0 {
		goto g
	}
	aC = 1
	if e == S {
		ag = aC
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bt == 0 {
		goto bV
	}
	do = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if do < 1 {
		goto g
	}
	bu = bt + 16
	dp = do
bW:
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if gJ == S {
		ag = aC
		goto h
	}
	dq = dp + -1
	if dq == 0 {
		goto g
	}
	bu = bu + 4
	dp = dq
	goto bW
bT:
	bw = 1
	goto aI
h:
	bw = ag
	goto aI
bX:
	ag = 0
	goto h
g:
	ds = bs + 1
	if ds != bq {
		bs = ds
		goto bU
	}
	goto bX
bV:
	bv = e
bY:
	if bv == 0 {
		goto bZ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bv)+128))
	if dr != S {
		bv = dr
		goto bY
	}
	ag = aC
	goto h
bZ:
	gK = m.G24
	if S == gK {
		ag = aC
		goto h
	}
	goto g
bK:
	E = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if E != 0 {
		goto b0
	}
	dT = 0
	x = dT
	f = dT
R:
	dW = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[461])))
	bz = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[467])))
	gP = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bz, gP)
	a = m.M
	if ah == 0 {
		goto b1
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dX {
		i = ah
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX + 1
	i = ah
aJ:
	if f == i {
		aI = 1
		goto S
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+84))
	if -1 < gU {
		goto T
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gV&64 == 0 {
		goto T
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gW)+84))
	if -1 < d0 {
		goto aK
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if gX&64 == 0 {
		goto aK
	}
	d1 = 1
	if f == i {
		ai = d1
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bA == 0 {
		goto b2
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if 1 <= d2 {
		goto b3
	}
	d6 = 0
b4:
	aI = d6
S:
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ee {
		goto aL
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ef
	if ef != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aL:
	if E == 0 {
		goto aM
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if g6 == x {
		goto aM
	}
	g7 = m.Env.PyException_SetTraceback(m, E, x)
	a = m.M
aM:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = E
	if aJ == 0 {
		goto U
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
U:
	if f == 0 {
		goto V
	}
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ei {
		goto V
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ej
	if ej != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if x == 0 {
		goto W
	}
	ek = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ek {
		goto W
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = el
	if el != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	if aI != 0 {
		goto b5
	}
	Y = 1422
	goto d
b0:
	T = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	dU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dU {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dU + 1
b6:
	U = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	if U == 0 {
		x = 0
		f = T
		goto R
	}
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dV {
		x = U
		f = T
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dV + 1
	x = U
	f = T
	goto R
b1:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aN
	}
	gQ = m.G22
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, dY, gR)
	a = m.M
	if gS != 0 {
		goto b7
	}
	Y = 1425
	goto d
aN:
	dZ = Fn8768(m, bz)
	a = m.M
	if dZ != 0 {
		i = dZ
		goto aJ
	}
	Y = 1425
	goto d
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
T:
	g5 = m.Env.PyErr_GivenExceptionMatches(m, f, i)
	a = m.M
	aI = g5
	goto S
aK:
	if d0&67108864 == 0 {
		goto T
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= bE {
		goto b8
	}
	bK = 0
aO:
	aI = bK
	goto S
i:
	d6 = ai
	goto b4
b2:
	bD = f
b9:
	if bD == 0 {
		goto ca
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if d5 != i {
		bD = d5
		goto b9
	}
	ai = d1
	goto i
b3:
	bB = bA + 16
	bC = d2 + -1
cb:
	d3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	d4 = base.B2i32(d3 == i)
	if d3 == i {
		ai = d4
		goto i
	}
	if bC != 0 {
		bB = bB + 4
		bC = bC + -1
		goto cb
	}
	ai = d4
	goto i
ca:
	gY = m.G24
	ai = base.B2i32(i == gY)
	goto i
b8:
	bF = i + 16
	d7 = bE
cc:
	gZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if f == gZ {
		goto cd
	}
	d8 = d7 + -1
	if d8 != 0 {
		bF = bF + 4
		d7 = d8
		goto cc
	}
	bG = 0
ce:
	V = *(*int32)(unsafe.Add(a, uint32(i+16+bG<<2)))
	g0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+84))
	if -1 < g1 {
		goto j
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if g2&64 == 0 {
		goto j
	}
	aH = 1
	if f == V {
		aj = aH
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bH == 0 {
		goto cf
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if d9 < 1 {
		goto j
	}
	bI = bH + 16
	ea = d9
cg:
	g3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if g3 == V {
		aj = aH
		goto k
	}
	eb = ea + -1
	if eb == 0 {
		goto j
	}
	bI = bI + 4
	ea = eb
	goto cg
cd:
	bK = 1
	goto aO
k:
	bK = aj
	goto aO
ch:
	aj = 0
	goto k
j:
	ed = bG + 1
	if ed != bE {
		bG = ed
		goto ce
	}
	goto ch
cf:
	bJ = f
ci:
	if bJ == 0 {
		goto cj
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if ec != V {
		bJ = ec
		goto ci
	}
	aj = aH
	goto k
cj:
	g4 = m.G24
	if V == g4 {
		aj = aH
		goto k
	}
	goto j
b5:
	em = m.G1
	Fn8765(m, em+80143, 1422, em+3787)
	a = m.M
	Fn8918(m, n, b+100, b+104, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	en = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < en {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = en + 1
ck:
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eo {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eo + 1
cl:
	g8 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[468])))
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if eq == 0 {
		goto cm
	}
	ha = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, o, ep)
	a = m.M
	W = ha
cn:
	if W == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	er = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, hd, b+72, int32(-2147483645), int32(0))
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < es {
		goto aP
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = et
	if et != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	eu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eu {
		goto aQ
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ev
	if ev != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aQ:
	if aK != 0 {
		goto cp
	}
	he = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	F = he
X:
	eR = *(*int32)(unsafe.Add(a, uint32(F)+92))
	y = *(*int32)(unsafe.Add(a, uint32(eR)))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(eR))) = bN
	if y == bN {
		goto cq
	}
	hf = m.G5
	if y != hf {
		goto cr
	}
cq:
	if y == 0 {
		goto Y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto Y
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	eW = 0
	al = eW
	am = eW
	eX = bN
cs:
	Fn8918(m, F, b+96, b+92, b+88)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eY {
		goto aR
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eZ
	if eZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aR:
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = eX
	if aO == 0 {
		goto Z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e1 {
		goto Z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e2
	if e2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	if am == 0 {
		goto aa
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e3 {
		goto aa
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e4
	if e4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	if al == 0 {
		goto ab
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e5 {
		goto ab
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e6
	if e6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ab:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aQ == 0 {
		goto aS
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if hg == X {
		goto aS
	}
	hh = m.Env.PyException_SetTraceback(m, aQ, X)
	a = m.M
aS:
	aR = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = aQ
	if aR == 0 {
		goto ac
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e7 {
		goto ac
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8
	if e8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ac:
	if aP == 0 {
		goto ad
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e9 {
		goto ad
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fa
	if fa != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ad:
	if X == 0 {
		goto ae
	}
	fb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	Y = 1426
	goto d
cm:
	hb = m.Env.PyObject_GetAttr(m, o, ep)
	a = m.M
	W = hb
	goto cn
co:
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		F = bM
		goto X
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		F = bM
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	F = bM
	goto X
cp:
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto aT
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex
	if ex != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aT:
	ey = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ey {
		goto aU
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ez
	if ez != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aU:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aL == 0 {
		goto af
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eA {
		goto af
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eB
	if eB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eC {
		goto aV
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	if eD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aV:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eE
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM == eE {
		goto ag
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto ag
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eG
	if eG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	eH = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = C
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eI
	if aN == eI {
		goto ah
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eJ {
		goto ah
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eK
	if eK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	if g == 0 {
		goto ai
	}
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eL {
		goto ai
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eM
	if eM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if k == 0 {
		d = q
		j = s
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		d = q
		j = s
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		d = q
		j = s
		goto a
	}
	goto ax
cr:
	bO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eU + 1
ct:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ak != 0 {
		goto cu
	}
	bP = 0
aW:
	al = bP
	am = bO
	eX = y
	goto cs
cu:
	eV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eV {
		bP = ak
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eV + 1
	bP = ak
	goto aW
}
