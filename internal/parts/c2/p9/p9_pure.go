//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p8"
	"unsafe"
)

func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn2691(m *base.Module, l0 int32) int32 {
	a := m.M
	var aI, Ox, b, Oy, pS, Oz, OA, OB, pT, pU, dJ, al, pV, pW, pX, pY int32
	var pZ, p0, fq, OC, OD, OE, OF, fr, p1, fs, p2, OG, ft, OH, fu, fv int32
	var OI, p3, fw, p4, p5, fx, p6, p7, fy, A, bn, p8, p9, fz, OJ, OK int32
	var a6, dK, aJ, OL, OM, qa, qb, ON, qc, qd, fA, bo, OO, OP, fB, dL int32
	var fC, fD, dM, dN, fE, fF, dO, fG, OQ, OR, qe, qf, dP, OS, dQ, qg int32
	var qh, OT, qi, qj, fH, dR, qk, OU, ql, qm, fI, qn, qo, qp, qq, qr int32
	var fJ, fK, OV, OW, OX, qs, fL, OY, qt, OZ, qu, aK, O0, qv, O1, qw int32
	var O2, qx, O3, qy, O4, qz, O5, qA, fM, O6, O7, qB, bp, qC, qD, qE int32
	var qF, O8, O9, qG, Pa, Pb, fN, qH, Pc, qI, Pd, Pe, Pf, qJ, fO, Pg int32
	var Ph, Pi, Pj, fP, Pk, Pl, qK, qL, Pm, Pn, qM, Po, qN, Pp, qO, Pq int32
	var qP, Pr, qQ, Ps, qR, Pt, qS, Pu, qT, Pv, qU, Pw, qV, Px, qW, N int32
	var Py, qX, Pz, PA, fQ, dS, qY, PB, PC, PD, fR, qZ, q0, dT, PE, PF int32
	var dU, q1, PG, PH, PI, fS, q2, q3, dV, PJ, PK, dW, q4, PL, PM, PN int32
	var fT, q5, q6, fU, PO, PP, dX, fV, q7, PQ, PR, PS, fW, fX, q8, q9 int32
	var fY, PT, PU, dY, fZ, ra, PV, PW, PX, f0, f1, rb, rc, dZ, PY, PZ int32
	var d0, rd, d1, re, P0, P1, P2, f2, rf, rg, rh, ri, P3, f3, P4, d2 int32
	var rj, d3, P5, f4, rk, rl, d4, rm, P6, aL, P7, d5, f5, P8, rn, f6 int32
	var P9, Qa, Qb, f7, ro, rp, f8, rq, rr, rs, am, Qc, Qd, Qe, Qf, Qg int32
	var Qh, Qi, f9, ga, aM, Qj, Qk, Ql, Qm, Qn, Qo, gb, Qp, rt, gc, Qq int32
	var Qr, Qs, gd, ru, rv, rw, ge, rx, ry, d6, rz, Qt, v, Qu, d7, gf int32
	var Qv, rA, gg, Qw, Qx, Qy, gh, rB, rC, gi, rD, rE, gj, Qz, QA, d8 int32
	var gk, rF, QB, QC, QD, gl, gm, rG, rH, d9, gn, QE, QF, QG, ea, bq int32
	var rI, rJ, rK, gp, QH, QI, QJ, gq, rL, rM, rN, QK, gr, QL, QM, QN int32
	var gs, rO, rP, gt, rQ, rR, eb, br, QO, QP, gu, rS, QQ, QR, QS, gv int32
	var rT, rU, ec, QT, QU, QV, QW, gw, QX, QY, QZ, Q0, ed, Q1, Q2, Q3 int32
	var Q4, rV, Q5, Q6, Q7, Q8, gx, Q9, Ra, Rb, Rc, Rd, bs, Re, Rf, gy int32
	var gz, rW, Rg, Rh, Ri, gA, rX, rY, gB, Rj, Rk, Rl, Rm, gC, Rn, Ro int32
	var Rp, Rq, Rr, ee, Rs, Rt, Ru, Rv, rZ, Rw, Rx, Ry, Rz, gD, RA, RB int32
	var RC, RD, RE, ef, RF, gE, gF, gG, gH, RG, r0, gI, RH, RI, RJ, gJ int32
	var r1, r2, r3, gK, r4, r5, r6, a7, RK, RL, RM, RN, RO, gL, r7, r8 int32
	var RP, RQ, RR, gM, r9, sa, sb, RS, RT, sc, a8, sd, RU, se, sf, eg int32
	var eh, gN, sg, sh, ei, RV, gO, gP, RW, si, RX, RY, T, RZ, gQ, sj int32
	var R0, R1, R2, ej, sk, sl, sm, R3, R4, R5, R6, gR, R7, sn, so, sp int32
	var R8, R9, Sa, Sb, gS, sq, sr, ss, st, gT, su, sv, ek, gU, sw, sx int32
	var sy, Sc, Sd, gV, el, em, sz, gW, sA, sB, en, sC, Se, sD, p, gX int32
	var sE, sF, sG, gY, gZ, sH, Sf, Sg, g0, g1, sI, Sh, Si, Sj, eo, sJ int32
	var sK, g2, Sk, Sl, sL, sM, sN, Sm, Sn, sO, sP, w, sQ, bt, So, Sp int32
	var Sq, Sr, g3, sR, Ss, g4, St, Su, Sv, sS, sT, Sw, Sx, sU, sV, g5 int32
	var sW, sX, g6, bu, Sy, Sz, SA, SB, g7, sY, SC, g8, SD, SE, SF, sZ int32
	var s0, SG, SH, s1, s2, g9, s3, s4, ha, bv, SI, SJ, SK, SL, hb, s5 int32
	var SM, hc, SN, SO, SP, s6, s7, SQ, SR, s8, s9, hd, ta, tb, he, bw int32
	var SS, ST, SU, SV, hf, tc, SW, hg, SX, SY, SZ, td, te, S0, S1, tf int32
	var tg, hh, th, ti, tj, S2, S3, S4, S5, hi, tk, S6, tl, tm, S7, S8 int32
	var S9, Ta, hj, tn, to, hk, tp, tq, hl, tr, ts, tt, tu, tv, ep, Tb int32
	var tw, Tc, Td, d, Te, Tf, tx, ty, tz, Tg, Th, tA, hm, Ti, Tj, bx int32
	var Tk, tB, Tl, tC, Tm, Tn, hn, ho, tD, tE, To, Tp, Tq, tF, tG, Tr int32
	var Ts, tH, tI, hp, tJ, tK, tL, tM, by, Tt, Tu, Tv, Tw, hq, Tx, tN int32
	var Ty, Tz, TA, TB, hr, tO, tP, hs, bz, TC, TD, TE, TF, ht, TG, TH int32
	var TI, TJ, tQ, tR, TK, TL, tS, tT, hu, tU, tV, hv, bA, TM, TN, TO int32
	var TP, hw, TQ, TR, TS, TT, tW, tX, TU, TV, tY, tZ, hx, t0, t1, hy int32
	var bB, TW, TX, TY, TZ, hz, T1, T2, T3, T4, t2, t3, T5, T6, t4, t5 int32
	var hA, t6, t7, hB, bC, T7, T8, T9, Ua, hC, Ub, Uc, Ud, Ue, t8, t9 int32
	var Uf, Ug, ua, ub, hD, uc, ud, hE, bD, Uh, Ui, Uj, Uk, hF, Ul, Um int32
	var Un, Uo, ue, uf, Up, Uq, ug, uh, hG, ui, uj, hH, bE, Ur, Us, Ut int32
	var Uu, hI, Uv, Uw, Ux, Uy, uk, ul, Uz, UA, um, un, hJ, uo, up, hK int32
	var bF, UB, UC, UD, UE, hL, UF, UG, UH, UI, uq, ur, UJ, UK, us, ut int32
	var hM, uu, uv, hN, bG, UL, UM, UN, UO, hO, UP, UQ, UR, US, uw, ux int32
	var UT, UU, uy, uz, uA, hP, uB, uC, bH, bI, UV, UW, UX, UY, hQ, UZ int32
	var U0, U1, hR, U2, U3, U4, U5, hS, uD, uE, hT, U6, U7, U8, uF, U9 int32
	var Va, uG, uH, hU, uI, uJ, hV, bJ, Vb, Vc, Vd, Ve, hW, Vf, Vg, Vh int32
	var Vi, uK, uL, Vj, Vk, uM, uN, hX, uO, uP, hY, bK, Vl, Vm, Vn, Vo int32
	var hZ, Vp, Vq, Vr, Vs, uQ, uR, Vt, Vu, uS, uT, uU, h0, uV, uW, bL int32
	var bM, Vv, Vw, Vx, Vy, h1, Vz, VA, VB, h2, VC, VD, VE, VF, h3, uX int32
	var uY, h4, VG, VH, VI, uZ, VJ, VK, u0, u1, h5, u2, u3, h6, bN, VL int32
	var VM, VN, VO, h7, VP, VQ, VR, VS, u4, u5, VT, VU, u6, u7, h8, u8 int32
	var u9, h9, bO, VV, VW, VX, VY, ia, VZ, V0, V1, V2, va, vb, V3, V4 int32
	var vc, vd, ib, ve, vf, ic, bP, V5, V6, V7, V8, id, V9, Wa, Wb, Wc int32
	var vg, vh, Wd, We, vi, vj, ie, vk, vl, ig, bQ, Wf, Wg, Wh, Wi, ih int32
	var Wj, Wk, Wl, Wm, vm, vn, Wn, Wo, vo, vp, ii, vq, vr, ij, bR, Wp int32
	var Wq, Wr, Ws, ik, Wt, Wu, Wv, Ww, vs, vt, Wx, Wy, vu, vv, il, im int32
	var vw, vx, vy, Wz, WA, in, WB, WC, io, ip, WD, WE, WF, vz, WG, WH int32
	var vA, vB, iq, vC, vD, vE, WI, WJ, ir, WK, WL, is, it, WM, WN, WO int32
	var vF, WP, WQ, vG, vH, iu, vI, vJ, vK, bS, WR, WS, WT, WU, iv, WV int32
	var WW, vL, aN, vM, iw, vN, vO, WX, WY, WZ, vP, vQ, W0, W1, vR, vS int32
	var ix, vT, vU, iy, bT, W2, W3, W4, W5, iz, vV, W6, W7, W8, W9, vW int32
	var vX, Xa, Xb, vY, vZ, iA, v0, v1, iB, bU, Xc, Xd, Xe, Xf, iC, v2 int32
	var Xg, Xh, Xi, Xj, v3, v4, Xk, Xl, v5, v6, iD, v7, v8, iE, bV, Xm int32
	var Xn, Xo, Xp, iF, Xq, Xr, v9, iG, wa, wb, Xs, Xt, Xu, wc, wd, Xv int32
	var Xw, we, wf, iH, wg, wh, wi, bW, Xx, Xy, Xz, XA, iI, XB, XC, wj int32
	var aO, wk, iJ, wl, wm, XD, XE, XF, wn, wo, XG, XH, wp, wq, iK, wr int32
	var ws, iL, bX, XI, XJ, XK, XL, iM, wt, XM, XN, XO, XP, wu, wv, XQ int32
	var XR, ww, wx, iN, wy, wz, eq, bY, XS, XT, XU, XV, iO, iP, XW, XX int32
	var XY, iQ, XZ, X0, X1, X2, iR, wA, wB, iS, X3, X4, X5, wC, X6, X7 int32
	var wD, wE, iT, wF, wG, er, bZ, X8, X9, Ya, Yb, iU, Yc, Yd, Ye, Yf int32
	var Yg, wH, Yh, Yi, iV, wI, wJ, wK, iW, Yj, Yk, Yl, wL, Ym, Yn, wM int32
	var wN, es, iX, wO, wP, et, b0, Yo, Yp, Yq, Yr, iY, iZ, Ys, Yt, Yu int32
	var i0, Yv, Yw, Yx, Yy, i1, wQ, wR, i2, Yz, YA, YB, wS, YC, YD, wT int32
	var wU, i3, wV, wW, eu, b1, YE, YF, YG, YH, i4, YI, YJ, YK, YL, YM int32
	var wX, YN, YO, i5, wY, wZ, w0, i6, YP, YQ, YR, w1, YS, YT, w2, w3 int32
	var ev, i7, w4, w5, ew, b2, YU, YV, YW, YX, i8, i9, YY, YZ, Y0, ja int32
	var Y1, Y2, Y3, Y4, jb, w6, w7, jc, Y5, Y6, Y7, w8, Y8, Y9, w9, xa int32
	var jd, xb, xc, ex, b3, Za, Zb, Zc, Zd, je, Ze, Zf, Zg, Zh, Zi, xd int32
	var Zj, Zk, jf, xe, xf, xg, jg, Zl, Zm, Zn, xh, Zo, Zp, xi, xj, ey int32
	var jh, xk, xl, ez, b4, Zq, Zr, Zs, Zt, ji, jj, Zu, Zv, Zw, jk, Zx int32
	var Zy, Zz, ZA, jl, xm, xn, jm, ZB, ZC, ZD, xo, ZE, ZF, xp, xq, jn int32
	var xr, xs, eA, b5, ZG, ZH, ZI, ZJ, jo, ZK, ZL, ZM, ZN, ZO, xt, ZP int32
	var ZQ, jp, xu, xv, xw, jq, ZR, ZS, ZT, xx, ZU, ZV, xy, xz, O, jr int32
	var xA, xB, eB, b6, ZW, ZX, ZY, ZZ, js, jt, Z0, Z1, Z2, ju, Z3, Z4 int32
	var Z5, Z6, jv, xC, xD, jw, Z7, Z8, Z9, xE, aaa, aab, xF, xG, jx, xH int32
	var xI, jy, b7, aac, aad, aae, aaf, jz, xJ, aag, aah, aai, aaj, xK, xL, aak int32
	var aal, xM, xN, jA, xO, xP, jB, b8, aam, aan, aao, aap, jC, xQ, aaq, aar int32
	var aas, aat, xR, xS, aau, aav, xT, xU, jD, xV, xW, jE, b9, aaw, aax, aay int32
	var aaz, jF, xX, aaA, aaB, aaC, aaD, xY, xZ, aaE, aaF, x0, x1, jG, x2, x3 int32
	var eC, ca, aaG, aaH, aaI, aaJ, jH, aaK, aaL, aaM, aaN, aaO, x4, aaP, aaQ, jI int32
	var x5, x6, x7, jJ, aaR, aaS, aaT, x8, aaU, aaV, x9, ya, eD, jK, yb, yc int32
	var eE, cb, aaW, aaX, aaY, aaZ, jL, jM, aa0, aa1, aa2, jN, aa3, aa4, aa5, aa6 int32
	var jO, yd, ye, jP, aa7, aa8, aa9, yf, aba, abb, yg, yh, jQ, yi, yj, eF int32
	var cc, abc, abd, abe, abf, jR, abg, abh, abi, abj, abk, yk, abl, abm, jS, yl int32
	var ym, yn, jT, abn, abo, abp, yo, abq, abr, yp, yq, jU, jV, yr, ys, yt int32
	var jW, yu, yv, abs, abt, abu, abv, yw, cd, abw, abx, aby, abz, jX, abA, abB int32
	var jY, yx, jZ, yy, yz, abC, abD, abE, yA, yB, abF, abG, yC, yD, j0, yE int32
	var yF, j1, ce, abH, abI, abJ, abK, j2, abL, abM, abN, abO, yG, yH, abP, abQ int32
	var yI, yJ, j3, yK, yL, j4, cf, abR, abS, abT, abU, j5, abV, abW, abX, abY int32
	var yM, yN, abZ, ab0, yO, yP, j6, yQ, yR, j7, cg, ab1, ab2, ab3, ab4, j8 int32
	var ab5, ab6, ab7, ab8, yS, yT, ab9, aca, yU, yV, j9, yW, yX, yY, ka, yZ int32
	var ch, kb, acb, acc, acd, ace, y0, ci, acf, acg, ach, aci, kc, acj, ack, kd int32
	var y1, ke, y2, y3, acl, acm, acn, y4, y5, aco, acp, y6, y7, kf, y8, y9 int32
	var za, kg, zb, zc, acq, acr, acs, act, zd, cj, acu, acv, acw, acx, kh, acy int32
	var acz, ki, ze, kj, zf, zg, acA, acB, acC, zh, zi, acD, acE, zj, zk, kk int32
	var zl, zm, zn, zo, acF, acG, acH, kl, acI, zp, ck, zq, acJ, acK, acL, acM int32
	var km, zr, zs, kn, zt, zu, acN, acO, cl, eG, acP, zv, acQ, zw, acR, acS int32
	var ko, kp, zx, zy, kq, zz, acT, acU, kr, acV, acW, acX, zA, eH, acY, ks int32
	var zB, zC, kt, zD, zE, a9, zF, zG, eI, acZ, ac0, ba, eJ, zH, zI, zJ int32
	var aP, zK, zL, zM, zN, ku, ac1, P, kv, ac2, zO, ac3, ac4, kw, zP, ac5 int32
	var kx, zQ, ac6, ac7, ac8, eK, zR, zS, ky, ac9, ada, eL, eM, zT, kz, adb int32
	var adc, add, zU, ade, adf, zV, zW, kA, zX, zY, kB, adg, adh, zZ, z0, z1 int32
	var adi, adj, z2, kC, z3, z4, z5, adk, adl, adm, adn, kD, z6, ado, z7, z8 int32
	var adp, adq, adr, ads, kE, z9, Aa, kF, Ab, Ac, Ad, Ae, kG, Af, Ag, eN int32
	var adt, adu, kH, Ah, Ai, kI, I, kJ, Aj, Ak, Al, adv, Am, An, Ao, kK int32
	var Ap, Aq, eO, adw, kL, cm, kM, adx, Ar, ady, adz, kN, adA, As, adB, adC int32
	var At, Au, Av, adD, adE, aQ, kO, adF, adG, adH, Aw, adI, adJ, Ax, Ay, Az int32
	var AA, kP, adK, adL, AB, AC, AD, adM, adN, AE, kQ, adO, adP, adQ, adR, adS int32
	var aR, AF, adT, AG, AH, adU, adV, adW, AI, AJ, kR, AK, AL, kS, AM, AN int32
	var kT, AO, AP, kU, kV, AQ, AR, adX, adY, adZ, kW, AS, AT, kX, eP, ad0 int32
	var AU, ad1, ad2, cn, ad3, ad4, AV, AW, AX, ad5, ad6, AY, AZ, k, co, ad7 int32
	var ad8, ad9, aea, kY, kZ, aeb, aec, aed, k0, A0, k1, aee, aef, aeg, A1, A2 int32
	var aeh, aei, A3, k2, k3, A4, A5, A6, cp, aej, aek, ael, aem, k4, k5, aen int32
	var k6, aeo, aep, aeq, A7, A8, aer, aes, A9, k7, k8, Ba, Bb, Bc, k9, aet int32
	var aeu, aev, aew, cq, Bd, aex, aey, aez, aeA, la, aeB, aeC, lb, Be, lc, Bf int32
	var Bg, ld, aeD, aeE, aeF, Bh, Bi, aeG, aeH, Bj, le, lf, Bk, Bl, Bm, lg int32
	var aeI, aeJ, aeK, aeL, cr, Bn, aeM, aeN, aeO, aeP, lh, aeQ, aeR, li, Bo, lj int32
	var Bp, Bq, lk, aeS, aeT, aeU, Br, Bs, aeV, aeW, Bt, ll, lm, Bu, Bv, Bw int32
	var ln, aeX, aeY, aeZ, ae0, cs, Bx, ae1, ae2, ae3, ae4, lo, ae5, ae6, lp, By int32
	var lq, Bz, BA, lr, ae7, ae8, ae9, BB, BC, afa, afb, BD, ls, lt, BE, BF int32
	var BG, lu, afc, afd, afe, aff, ct, BH, afg, afh, afi, afj, lv, afk, afl, lw int32
	var BI, lx, BJ, BK, ly, afm, afn, afo, BL, BM, afp, afq, BN, lz, lA, BO int32
	var BP, BQ, cu, afr, afs, aft, afu, lB, lC, afv, lD, afw, afx, afy, BR, BS int32
	var afz, afA, BT, lE, lF, BU, BV, BW, lG, afB, afC, afD, afE, cv, BX, afF int32
	var afG, afH, afI, lH, afJ, afK, lI, BY, lJ, BZ, B0, lK, afL, afM, afN, B1 int32
	var B2, afO, afP, B3, lL, lM, B4, B5, B6, lN, afQ, afR, afS, afT, cw, B7 int32
	var afU, afV, afW, afX, lO, afY, afZ, lP, B8, lQ, B9, Ca, lR, af0, af1, af2 int32
	var Cb, Cc, af3, af4, Cd, lS, lT, Ce, Cf, Cg, lU, af5, af6, af7, af8, cx int32
	var Ch, af9, aga, agb, agc, lV, agd, age, lW, Ci, lX, Cj, Ck, lY, agf, agg int32
	var agh, Cl, Cm, agi, agj, Cn, lZ, l1, Co, Cp, Cq, l2, agk, agl, agm, agn int32
	var cy, Cr, ago, agp, agq, agr, l3, ags, agt, l4, Cs, l5, Ct, Cu, l6, agu int32
	var agv, agw, Cv, Cw, agx, agy, Cx, l7, l8, Cy, Cz, eQ, agz, agA, cz, l9 int32
	var agB, CA, agC, CB, agD, agE, ma, mb, CC, CD, agF, agG, agH, CE, mc, CF int32
	var CG, cA, md, eR, agI, agJ, agK, agL, cB, CH, agM, agN, agO, agP, me, agQ int32
	var agR, mf, CI, mg, CJ, CK, mh, agS, agT, agU, CL, CM, agV, agW, CN, mi int32
	var CO, CP, agX, agY, mj, CQ, agZ, ag0, CR, CS, mk, CT, CU, eS, ml, eT int32
	var ag1, ag2, ag3, ag4, cC, CV, ag5, ag6, ag7, ag8, mm, ag9, aha, mn, CW, mo int32
	var CX, CY, mp, ahb, ahc, ahd, CZ, C0, ahe, ahf, C1, mq, C2, C3, C4, ahg int32
	var ahh, ahi, ahj, mr, C5, ahk, eU, C6, ahl, ahm, ahn, aho, ms, C7, C8, C9 int32
	var mt, Da, Db, Dc, cD, ahp, ahq, ahr, ahs, mu, aht, ahu, Dd, mv, De, ahv int32
	var Df, Dg, Dh, ahw, ahx, ahy, mw, Di, Dj, mx, ahz, ahA, my, mz, Dk, Dl int32
	var mA, mB, Dm, Dn, eV, Do, ahB, Dp, Dq, mC, mD, Dr, Ds, mE, ahC, mF int32
	var mG, mH, eW, ahD, Dt, ahE, ahF, c, ahG, mI, Du, ahH, ahI, ahJ, eX, Dv int32
	var Dw, ahK, ahL, Dx, Dy, Dz, ahM, ahN, DA, mJ, j, cE, ahO, ahP, ahQ, ahR int32
	var mK, ahS, DB, ahT, ahU, ahV, ahW, mL, DC, DD, eY, cF, ahX, ahY, ahZ, ah0 int32
	var bb, ah1, mM, ah2, ah3, DE, DF, DG, ah4, eZ, ah5, ah6, ah7, DH, ah8, ah9 int32
	var DI, DJ, mN, DK, DL, mO, mP, DM, aia, aib, aic, aid, mQ, cG, aie, aif int32
	var aig, aih, U, aii, mR, DN, mS, DO, DP, aij, aik, ail, DQ, aim, ain, DR int32
	var DS, DT, DU, cH, aio, aip, aiq, air, an, ais, ait, aiu, aiv, DV, aiw, aix int32
	var DW, DX, DY, V, DZ, aiy, aiz, aiA, aiB, cI, D0, aiC, aiD, aiE, aiF, mT int32
	var aiG, aiH, cJ, aiI, aiJ, aiK, D1, D2, aiL, aiM, D3, D4, mU, D5, D6, mV int32
	var mW, D7, aiN, aiO, aiP, aiQ, mX, cK, aiR, aiS, aiT, aiU, W, aiV, mY, D8 int32
	var mZ, D9, Ea, aiW, aiX, aiY, Eb, aiZ, ai0, Ec, Ed, Ee, X, Ef, ai1, ai2 int32
	var ai3, ai4, cL, Eg, ai5, ai6, ai7, ai8, m0, ai9, aja, cM, ajb, ajc, ajd, Eh int32
	var Ei, aje, ajf, Ej, Ek, m1, El, Em, e0, cN, ajg, ajh, aji, ajj, m2, ajk int32
	var ajl, ajm, ajn, En, Eo, ajo, ajp, Ep, Eq, m3, Er, Es, e1, cO, ajq, ajr int32
	var ajs, ajt, m4, aju, ajv, ajw, ajx, Et, Eu, ajy, ajz, Ev, Ew, m5, Ex, Ey int32
	var e2, cP, ajA, ajB, ajC, ajD, m6, ajE, ajF, ajG, ajH, Ez, EA, ajI, ajJ, EB int32
	var EC, m7, ED, EE, e3, cQ, ajK, ajL, ajM, ajN, m8, ajO, ajP, ajQ, ajR, EF int32
	var EG, ajS, ajT, EH, EI, m9, EJ, EK, e4, cR, ajU, ajV, ajW, ajX, na, ajY int32
	var ajZ, aj0, aj1, EL, EM, aj2, aj3, EN, EO, nb, EP, EQ, e5, cS, aj4, aj5 int32
	var aj6, aj7, nc, aj8, aj9, aka, akb, ER, ES, akc, akd, ET, EU, nd, EV, EW int32
	var e6, cT, ake, akf, akg, akh, ne, aki, akj, akk, akl, EX, EY, akm, akn, EZ int32
	var E0, nf, E1, E2, e7, cU, ako, akp, akq, akr, ng, aks, akt, aku, akv, E3 int32
	var E4, akw, akx, E5, E6, nh, E7, E8, e8, cV, aky, akz, akA, akB, ni, akC int32
	var akD, akE, nj, E9, akF, akG, akH, Fa, Fb, akI, akJ, Fc, Fd, nk, Fe, Ff int32
	var e9, cW, akK, akL, akM, akN, nl, akO, akP, akQ, akR, Fg, Fh, akS, akT, Fi int32
	var Fj, nm, Fk, Fl, fa, cX, akU, akV, akW, akX, nn, akY, akZ, ak0, no, Fm int32
	var ak1, ak2, ak3, Fn, Fo, ak4, ak5, Fp, Fq, np, Fr, Fs, fb, cY, ak6, ak7 int32
	var ak8, ak9, nq, ala, alb, alc, ald, Ft, Fu, ale, alf, Fv, Fw, nr, Fx, Fy int32
	var fc, cZ, alg, alh, ali, alj, ns, alk, all, alm, nt, Fz, aln, alo, alp, FA int32
	var FB, alq, alr, FC, FD, nu, FE, FF, nv, als, alt, ao, alu, FG, alv, FH int32
	var alw, alx, bc, FI, FJ, FK, aly, alz, FL, FM, FN, alA, fd, alB, alC, alD int32
	var FO, alE, alF, FP, nw, FQ, FR, FS, alG, alH, ap, alI, FT, alJ, FU, alK int32
	var alL, bd, FV, FW, FX, alM, alN, FY, FZ, F0, alO, fe, alP, alQ, alR, F1 int32
	var alS, alT, F2, nx, F3, F4, ny, c0, alU, alV, alW, alX, nz, alY, alZ, al0 int32
	var al1, F5, F6, al2, al3, F7, nA, F8, F9, nB, c1, al4, al5, al6, al7, nC int32
	var al8, al9, ama, amb, Ga, Gb, amc, amd, Gc, nD, Gd, Ge, nE, c2, ame, amf int32
	var amg, amh, nF, ami, amj, amk, aml, Gf, Gg, amm, amn, Gh, nG, Gi, Gj, Gk int32
	var nH, amo, amp, amq, amr, ams, amt, amu, amv, amw, c3, Gl, amx, amy, amz, amA int32
	var Y, amB, nI, Gm, nJ, Gn, Go, amC, amD, amE, Gp, amF, amG, Gq, Gr, Gs int32
	var Z, Gt, amH, amI, amJ, amK, amL, amM, amN, amO, c4, Gu, amP, amQ, amR, amS int32
	var nK, amT, amU, c5, amV, amW, amX, Gv, Gw, amY, amZ, Gx, nL, Gy, Gz, nM int32
	var c6, am0, am1, am2, am3, nN, am4, am5, am6, nO, GA, am7, am8, am9, GB, GC int32
	var ana, anb, GD, nP, GE, GF, nQ, c7, anc, and, ane, anf, nR, ang, anh, ani int32
	var anj, GG, GH, ank, anl, GI, nS, GJ, GK, GL, c8, anm, ann, ano, anp, nT int32
	var anq, anr, aS, nU, GM, GN, ans, ant, anu, GO, anv, anw, GP, GQ, GR, c9 int32
	var anx, anz, anA, anB, aa, anC, anD, nV, GS, anE, anF, anG, GT, anH, anI, GU int32
	var GV, GW, anJ, anK, Q, anL, anM, anN, anO, GX, GY, GZ, G2, J, anP, anQ int32
	var anR, anS, da, G4, anT, anU, anV, anW, nW, anX, anY, db, anZ, an0, an1, Ha int32
	var Hb, an2, an3, Hc, nX, Hd, He, an4, an5, an6, an7, dc, Hf, an8, an9, aoa int32
	var aob, ab, aoc, nY, Hg, nZ, Hh, Hi, aod, aoe, aof, Hj, aog, aoh, Hk, Hl int32
	var Hm, aoi, aoj, R, aok, aol, aom, aon, Hn, Ho, Hp, Hq, K, aoo, aop, aoq int32
	var aor, dd, Hr, aos, aot, aou, aov, n0, aow, aox, de, aoy, aoz, aoA, Hs, Ht int32
	var aoB, aoC, Hu, Hv, n1, Hw, Hx, aoD, aoE, aoF, aoG, df, Hy, aoH, aoI, aoJ int32
	var aoK, ac, aoL, n2, Hz, n3, HA, HB, aoM, aoN, aoO, HC, aoP, aoQ, HD, HE int32
	var HF, aoR, aoS, be, aoT, aoU, HG, HH, HI, n4, HJ, HK, HL, HM, aoV, aq int32
	var aoW, aoX, aoY, aoZ, HN, ao0, ao1, HO, HP, HQ, HR, ao2, ar, ao3, ao4, ao5 int32
	var ao6, HS, ao7, ao8, HT, HU, HV, HW, dg, ao9, apa, apb, apc, ad, apd, ape int32
	var n5, HX, apf, apg, aph, HY, api, apj, HZ, H0, H1, as, H2, apk, apl, apm int32
	var apn, dh, H3, apo, app, apq, apr, n6, aps, apt, H4, n7, H5, apu, H6, di int32
	var apv, apw, apx, H7, H8, apy, apz, H9, n8, Ia, Ib, Ic, n9, apA, apB, apC int32
	var apD, dj, Id, apE, apF, apG, apH, ae, apI, oa, Ie, ob, If, Ig, apJ, apK int32
	var apL, Ih, apM, apN, Ii, Ij, Ik, dk, apO, apP, apQ, apR, at, apS, apT, apU int32
	var apV, Il, apW, apX, Im, In, Io, dl, apY, apZ, ap0, ap1, af, ap2, ap3, oc int32
	var Ip, ap4, ap5, ap6, Iq, ap7, ap8, Ir, Is, It, dm, ap9, aqa, aqb, aqc, au int32
	var aqd, aqe, aqf, aqg, Iu, aqh, aqi, Iv, Iw, Ix, dn, aqj, aqk, aql, aqm, av int32
	var aqn, aqo, aqp, aqq, Iy, aqr, aqs, Iz, IA, IB, do, aqt, aqu, aqv, aqw, aw int32
	var aqx, aqy, aqz, aqA, IC, aqB, aqC, ID, IE, IF, dp, aqD, aqE, aqF, aqG, ax int32
	var aqH, aqI, aqJ, aqK, IG, aqL, aqM, IH, II, IJ, dq, aqN, aqO, aqP, aqQ, ay int32
	var aqR, aqS, aqT, aqU, IK, aqV, aqW, IL, IM, IN, dr, aqX, aqY, aqZ, aq0, az int32
	var aq1, aq2, aq3, aq4, IO, aq5, aq6, IP, IQ, IR, ds, aq7, aq8, aq9, ara, ag int32
	var arb, arc, od, IS, ard, are, arf, IT, arg, arh, IU, IV, IW, dt, ari, arj int32
	var ark, arl, ah, arm, arn, oe, IX, aro, arp, arq, IY, arr, ars, IZ, I0, I1 int32
	var ff, art, aru, S, arv, arw, arx, ary, I2, I3, I4, I5, arz, arA, I6, arB int32
	var arC, I7, aT, arD, arE, arF, I8, arG, arH, I9, Ja, Jb, du, arI, arJ, arK int32
	var arL, ai, arM, arN, of, Jc, arO, arP, arQ, Jd, arR, arS, Je, Jf, Jg, arT int32
	var arU, aA, arV, Jh, arW, Ji, arX, arY, og, Jj, Jk, arZ, ar0, ar1, Jl, Jm int32
	var oh, Jn, Jo, Jp, oi, Jq, Jr, Js, Jt, Ju, ar2, oj, ar3, ar4, ar5, ok int32
	var Jv, ar6, ar7, ar8, Jw, Jx, ar9, asa, Jy, ol, Jz, JA, JB, JC, asb, om int32
	var asc, asd, ase, on, JD, asf, asg, ash, JE, JF, asi, asj, JG, oo, JH, JI int32
	var JJ, op, dv, ask, asl, asm, asn, oq, aso, asp, asq, asr, JK, JL, ass, ast int32
	var JM, or, JN, JO, os, dw, asu, asv, asw, asx, ot, asy, asz, asA, asB, JP int32
	var JQ, asC, asD, JR, ou, JS, JT, JU, asE, asF, ov, asG, asH, JV, ow, JW int32
	var JX, JY, ox, JZ, J0, J1, J2, J3, asI, oy, asJ, asK, asL, oz, J4, asM int32
	var asN, asO, J5, J6, asP, asQ, J7, oA, J8, J9, Ka, Kb, asR, oB, asS, asT int32
	var asU, oC, Kc, asV, asW, asX, Kd, Ke, asY, asZ, Kf, oD, Kg, Kh, Ki, Kj int32
	var as0, as1, oE, as2, as3, Kk, oF, Kl, Km, Kn, oG, Ko, Kp, Kq, Kr, Ks int32
	var as4, oH, as5, as6, as7, as8, Kt, Ku, as9, ata, Kv, oI, Kw, Kx, Ky, Kz int32
	var atb, oJ, atc, atd, ate, atf, KA, KB, atg, ath, KC, oK, KD, KE, KF, oL int32
	var dx, ati, atj, atk, atl, oM, atm, atn, ato, atp, KG, KH, atq, atr, KI, oN int32
	var KJ, KK, KL, dy, ats, att, atu, atv, oO, atw, atx, aU, oP, KM, KN, aty int32
	var atz, atA, KO, atB, atC, KP, KQ, KR, dz, atD, atE, atF, atG, aB, atH, atI int32
	var atJ, atK, KS, atL, atM, KT, KU, KV, dA, atN, atO, atP, atQ, aV, atR, KW int32
	var KX, KY, atS, atT, atU, KZ, K0, atV, atW, K1, oQ, K2, K3, K4, atX, atY int32
	var atZ, at0, oR, at1, K5, at2, at3, at4, at5, oS, K6, K7, K8, K9, oT, La int32
	var Lb, Lc, oU, Ld, Le, at6, at7, Lf, at8, at9, oV, aua, Lg, Lh, x, oW int32
	var Li, Lj, oX, Lk, Ll, Lm, aub, Ln, Lo, oY, Lp, Lq, Lr, auc, oZ, o0 int32
	var aud, Ls, aue, auf, o1, aW, fg, aug, auh, aui, Lt, Lu, o2, auj, auk, Lv int32
	var Lw, Lx, aul, aum, Ly, fh, aun, auo, aC, aup, Lz, auq, LA, aur, aus, aX int32
	var LB, LC, aut, auu, LD, LE, LF, dB, auv, auw, aux, auy, aY, o3, auz, auA int32
	var auB, auC, auD, LG, LH, LI, auE, auF, auG, auH, auI, aZ, auJ, LJ, auK, auL int32
	var auM, LK, LL, LM, o4, LN, LO, o5, LP, LQ, o6, LR, LS, LT, auN, auO int32
	var LU, auP, auQ, o7, auR, LV, LW, LX, o8, LY, LZ, o9, L0, L3, fi, L4 int32
	var auS, L6, Ma, pa, Mb, Mc, Md, auT, pb, pc, bf, fj, auU, Me, auV, auW int32
	var q, B, C, auX, pd, auY, auZ, au0, fk, Mf, Mg, au1, au2, Mh, Mi, Mj int32
	var au3, au4, Mk, fl, au5, au6, dC, au7, Ml, au8, Mm, au9, ava, a0, pe, Mn int32
	var Mo, Mp, avb, avc, Mq, Mr, Ms, dD, avd, ave, avf, avg, a1, Mt, avh, avi int32
	var avj, avk, Mu, Mv, avl, avm, avn, avo, a2, bg, bh, bi, Mw, avp, Mx, avq int32
	var avr, avs, My, Mz, MA, MB, pf, MC, MD, ME, pg, MF, MG, MH, ph, MI int32
	var MJ, avt, avu, avv, pi, MK, ML, pj, pk, pl, MM, MN, MO, MP, MQ, MR int32
	var MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1, M2, M3, M4, M5, M6, M7 int32
	var M8, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn int32
	var No, Np, Nq, Nr, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND int32
	var NE, NF, NG, NH, NI, NJ, NK, pm, pn, po, pp, pq, NL, pr, ps, pt int32
	var pu, pv, pw, px, py, pz, NM, NN, NO, NP, NQ, NR, pA, pB, NS, NT int32
	var pC, pD, pE, NU, dE, dF, dG, NV, bj, bk, NW, NX, NY, r, s, t int32
	var NZ, N0, N1, N2, N3, N4, N5, l, n, o, pF, pG, pH, N6, aD, aE int32
	var N7, N8, N9, Oa, bl, bm, pI, pJ, pK, pL, u, pM, pN, Ob, avw, avx int32
	var avy, pO, Oc, Od, Oe, y, z, a3, a4, a5, Of, L, aj, ak, pP, e int32
	var f, g, h, i, fm, Og, Oh, D, E, F, G, H, fn, Oi, Oj, aF int32
	var dH, aG, aH, dI, fo, Ok, Ol, Om, On, Oo, Op, Oq, Or, avz, Os, avA int32
	var avB, pQ, Ot, fp, avC, Ou, Ov, avD, avE, avF, avG, avH, avI, Ow, pR int32
	var avJ, avK, avL, avM, avN, avO, avP, avQ, avR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = OG, R7, Ss, SC, SM, SW, S6, Tx, TG, TQ, T1, Ub, Ul, Uv, UF, UP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = UZ, Vf, Vp, Vz, VP, VZ, V9, Wj, Wt, WV, W6, Xg, Xq, XB, XM, XW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Yc, Ys, YI, YY, Ze, Zu, ZK, Z0, aag, aaq, aaA, aaK, aa0, abg, abA, abL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abV, ab5, acj, acy, acI, ado, adT, aeb, aen, aeB, aeQ, ae5, afk, afv, afJ, afY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = agd, ags, agQ, ag9, ahk, aht, ahS, ah1, aii, ais, aiG, aiV, ai9, ajk, aju, ajE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ajO, ajY, aj8, aki, aks, akC, akO, akY, ala, alk, alY, al8, ami, amB, amT, am4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ang, anq, anC, anX, aoc, aow, aoL, aoW, ao3, apd, aps, apI, apS, ap2, aqd, aqn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aqx, aqH, aqR, aq1, arb, arm, arM, ar3, asc, aso, asy, asJ, asS, as5, atc, atm
	_, _, _, _, _, _, _, _ = atw, atH, atR, at1, auz, auJ, avh, avp
	aI = 0
	Ox = m.G0
	b = Ox - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	Oy = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[0])))
	if pS == aI {
		goto gf
	}
	if pS == l0 {
		pR = aI
		goto aC
	}
	Oz = m.G1
	OA = m.G6
	OB = *(*int32)(unsafe.Add(a, uint32(OA)))
	m.Env.PyErr_SetString(m, OB, Oz+121683)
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
	pX = m.Env.PyImport_AddModuleRef(m, pW+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[2]))) = pX
	if pX == 0 {
		L = al
		goto g
	}
	pY = m.G1
	pZ = m.Env.PyImport_AddModuleRef(m, pY+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[3]))) = pZ
	if pZ == 0 {
		L = al
		goto g
	}
	p0 = 0
	fq = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[0])))
	OD = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[2])))
	OE = m.Env.PyObject_SetAttrString(m, OC, fq+93996, OD)
	a = m.M
	if OE < p0 {
		aj = p0
		ak = al
		goto h
	}
	OF = m.G7
	fr = *(*int32)(unsafe.Add(a, uint32(OF)))
	if fr&-65536 == 51314688 {
		goto aD
	}
	p1 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(fr) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(fr)>>(uint(p1)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	fs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs + 72806
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fs + 53884
	p2 = b + 64
	OG = m.Env.PyOS_snprintf(m, p2, int32(200), fs+71310, b+p1)
	a = m.M
	ft = 0
	OH = m.Env.PyErr_WarnEx(m, ft, p2, int32(1))
	a = m.M
	if ft <= OH {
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
	Og = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Og {
		D = e
		E = f
		F = g
		G = h
		H = i
		goto i
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = Oh
	if Oh != 0 {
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
	Oi = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Oi {
		aF = D
		dH = E
		aG = F
		aH = G
		dI = H
		goto r
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Oj
	if Oj != 0 {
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
	Ok = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < Ok {
		goto A
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Ol
	if Ol != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	Om = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Om {
		goto B
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = On
	if On != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	if aG == 0 {
		goto C
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Oo {
		goto C
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Op
	if Op != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	if aH == 0 {
		goto D
	}
	Oq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Oq {
		goto D
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Or
	if Or != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
D:
	avz = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[0])))
	if Os == 0 {
		goto gi
	}
	avA = m.G1
	avB = *(*int32)(unsafe.Add(a, uint32(avA)+uint32(_consts[1])))
	if dI^1|base.B2i32(avB == 0) != 0 {
		fp = Os
		goto gj
	}
	pQ = m.G1
	Fn2709(m, pQ+72801, dH, pQ+4148)
	a = m.M
	Ot = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[0])))
	if Ot == 0 {
		goto j
	}
	fp = Ot
gj:
	avC = m.G1
	*(*int32)(unsafe.Add(a, uint32(avC)+uint32(_consts[0]))) = 0
	Ou = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < Ou {
		goto j
	}
	Ov = Ou + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = Ov
	if Ov != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
j:
	avH = m.G1
	avI = *(*int32)(unsafe.Add(a, uint32(avH)+uint32(_consts[0])))
	if avI != 0 {
		goto gk
	}
	Ow = -1
gl:
	pR = Ow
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
	OI = m.G1
	p3 = m.Env.PyTuple_New(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[4]))) = p3
	if p3 == fv {
		aj = fv
		ak = al
		goto h
	}
	fw = 0
	p4 = m.G1
	p5 = m.Env.PyBytes_FromStringAndSize(m, p4+122704, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[5]))) = p5
	if p5 == fw {
		aj = fw
		ak = al
		goto h
	}
	fx = 0
	p6 = m.G1
	p7 = m.Env.PyUnicode_FromStringAndSize(m, p6+122704, fx)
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
	OJ = m.G1
	OK = int32(*(*uint8)(unsafe.Add(a, uint32(OJ+225872+fz))))
	a6 = p9
	dK = OK | 65280
	aJ = fz + 1
gn:
	if dK&1 == 0 {
		goto gp
	}
	OL = m.G1
	OM = int32(*(*uint8)(unsafe.Add(a, uint32(OL+225872+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(bn+a6))) = uint8(OM)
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
	OQ = m.G1
	OR = int32(*(*uint16)(unsafe.Add(a, uint32(OQ+223120+dO))))
	qe = OR & 511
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
	OS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dQ = OS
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
	ON = m.G1
	qc = ON + 225872 + aJ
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
	OO = m.G1
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(OO+225872+aJ+2))))
	fB = aJ + 3
	dL = OP
	fC = bo<<7&16256 + fA
	goto aG
l:
	Of = 0
	e = a3
	f = a4
	g = Of
	h = Of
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
	ak = Oe
	goto h
gs:
	avw = m.G1
	avx = m.G6
	avy = *(*int32)(unsafe.Add(a, uint32(avx)))
	m.Env.PyErr_SetString(m, avy, avw+70322)
	a = m.M
	pO = 1
	Oc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Oc {
		y = pO
		z = 0
		goto e
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Od
	if Od != 0 {
		y = pO
		z = 0
		goto e
	}
	Oe = pO
	goto aH
gx:
	fH = qi
	dR = -480
gy:
	qk = m.G1
	OU = int32(*(*uint16)(unsafe.Add(a, uint32(qk+225392+dR+480))))
	ql = OU & 511
	qm = m.Env.PyBytes_FromStringAndSize(m, bn+fH, ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qk+917572+dR+3540))) = qm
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
	Oe = fI
	goto aH
gu:
	OT = m.G1
	*(*int32)(unsafe.Add(a, uint32(OT+917572+dO+788))) = dQ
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
	OV = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(OV+917572+fJ)))
	OX = m.Env.PyObject_Hash(m, OW)
	a = m.M
	if OX == -1 {
		L = fK
		goto g
	}
	qs = fJ + 4
	if qs != 3540 {
		fJ = qs
		goto gB
	}
	fL = 0
	OY = m.G1
	qt = m.Env.PyLong_FromLong(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[7]))) = qt
	if qt == fL {
		aj = fL
		ak = fK
		goto h
	}
	OZ = m.G1
	qu = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[8]))) = qu
	if qu == 0 {
		L = fK
		goto g
	}
	aK = 1
	O0 = m.G1
	qv = m.Env.PyLong_FromLong(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[9]))) = qv
	if qv == 0 {
		L = aK
		goto g
	}
	O1 = m.G1
	qw = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[10]))) = qw
	if qw == 0 {
		L = aK
		goto g
	}
	O2 = m.G1
	qx = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[11]))) = qx
	if qx == 0 {
		L = aK
		goto g
	}
	O3 = m.G1
	qy = m.Env.PyLong_FromLong(m, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[12]))) = qy
	if qy == 0 {
		L = aK
		goto g
	}
	O4 = m.G1
	qz = m.Env.PyLong_FromLong(m, int32(438))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[13]))) = qz
	if qz == 0 {
		L = aK
		goto g
	}
	O5 = m.G1
	qA = m.Env.PyLong_FromLong(m, int32(511))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O5)+uint32(_consts[14]))) = qA
	if qA == 0 {
		L = aK
		goto g
	}
	fM = 0
	O6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if O6 != 0 {
		u = fM
		goto c
	}
	O7 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = O7
	qB = 1
	bp = m.Env.PyTuple_Pack(m, qB, b)
	a = m.M
	if bp == 0 {
		goto gC
	}
	qC = m.G1
	qD = Fn2692(m, 0, qC+771136, bp)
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
	O8 = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[15])))
	qG = O9
gD:
	if qG != 0 {
		goto gF
	}
gC:
	Pa = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pa != 0 {
		pM = fM
		pN = qB
		goto aJ
	}
gF:
	Pb = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pb != 0 {
		u = fM
		goto c
	}
	fN = m.G1
	qH = 0
	Pc = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[15])))
	qI = Fn2692(m, Pc, fN+771224, qH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[16]))) = qI
	if qI != 0 {
		goto gG
	}
	Pd = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pd != 0 {
		u = qH
		goto c
	}
gG:
	Pe = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[17])))
	if Pf == 0 {
		goto gH
	}
	qJ = 0
	fO = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[0])))
	Ph = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[18])))
	Pi = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[19])))
	Pj = m.Env.PyObject_SetAttr(m, Pg, Ph, Pi)
	a = m.M
	if Pj < qJ {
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
	Ob = 0
	e = pM
	f = pN
	g = Ob
	h = Ob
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
	Pk = m.G1
	Pl = m.Env.PyDict_GetItemString(m, fP, Pk+72806)
	a = m.M
	if Pl != 0 {
		goto gJ
	}
	qK = 0
	qL = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[0])))
	Pn = m.Env.PyDict_SetItemString(m, fP, qL+72806, Pm)
	a = m.M
	if Pn < qK {
		u = qK
		goto c
	}
gJ:
	qM = 0
	Po = Fn2693(m)
	a = m.M
	if Po < qM {
		u = qM
		goto c
	}
	qN = 0
	Pp = Fn2694(m)
	a = m.M
	if Pp < qN {
		u = qN
		goto c
	}
	qO = 0
	Pq = Fn2695(m)
	a = m.M
	if Pq < qO {
		u = qO
		goto c
	}
	qP = 0
	Pr = Fn2696(m)
	a = m.M
	if Pr < qP {
		u = qP
		goto c
	}
	qQ = 0
	Ps = Fn2697(m)
	a = m.M
	if Ps < qQ {
		u = qQ
		goto c
	}
	qR = 0
	Pt = Fn2698(m)
	a = m.M
	if Pt < qR {
		u = qR
		goto c
	}
	qS = 0
	Pu = Fn2699(m)
	a = m.M
	if Pu < qS {
		u = qS
		goto c
	}
	qT = 0
	Pv = Fn2700(m)
	a = m.M
	if Pv < qT {
		u = qT
		goto c
	}
	qU = 0
	Pw = Fn2701(m)
	a = m.M
	if Pw < qU {
		u = qU
		goto c
	}
	qV = 0
	Px = Fn2702(m)
	a = m.M
	if Px < qV {
		u = qV
		goto c
	}
	qW = 0
	N = 1
	Py = Fn2703(m)
	a = m.M
	if !(qW <= Py) {
		qX = 0
		e = qW
		f = 1
		g = qX
		h = qX
		i = N
		goto a
	}
	Pz = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[20])))
	fQ = 0
	dS = Fn2704(m, PA, fQ, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dS
	if dS == fQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	qY = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[1])))
	PC = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[20])))
	PD = m.Env.PyDict_SetItem(m, PB, PC, dS)
	a = m.M
	if PD < 0 {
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
	PE = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[21])))
	dU = Fn2704(m, PF, dT, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dU
	if dU == dT {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dU
	q1 = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[1])))
	PH = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[21])))
	PI = m.Env.PyDict_SetItem(m, PG, PH, dU)
	a = m.M
	if PI < 0 {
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
	PJ = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[22])))
	dW = Fn2704(m, PK, dV, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dW
	if dW == dV {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dW
	q4 = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[1])))
	PM = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[22])))
	PN = m.Env.PyDict_SetItem(m, PL, PM, dW)
	a = m.M
	if PN < 0 {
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
	PO = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[23])))
	dX = Fn2704(m, PP, fU, fU)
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
	PQ = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[1])))
	PR = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[23])))
	PS = m.Env.PyDict_SetItem(m, PQ, PR, dX)
	a = m.M
	if !(0 <= PS) {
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
	PT = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[24])))
	dY = Fn2704(m, PU, fY, fY)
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
	PV = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[1])))
	PW = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[24])))
	PX = m.Env.PyDict_SetItem(m, PV, PW, dY)
	a = m.M
	if !(0 <= PX) {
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
	PY = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[25])))
	d0 = Fn2704(m, PZ, dZ, dZ)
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
	P0 = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[1])))
	P1 = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[25])))
	P2 = m.Env.PyDict_SetItem(m, P0, P1, d0)
	a = m.M
	if P2 < d1 {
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
	P3 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P3
	f3 = 1
	P4 = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[27])))
	d2 = Fn2704(m, P4, b+64, f3)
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
	P5 = Fn2705(m, d2)
	a = m.M
	if P5 < d3 {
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
	P6 = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P6
	aL = 1
	P7 = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[29])))
	d5 = Fn2704(m, P7, b+64, aL)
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
	P8 = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[28])))
	f6 = Fn2706(m, d5, rn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f6
	if f6 == 0 {
		a3 = d4
		a4 = f5
		a5 = aL
		goto l
	}
	P9 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[1])))
	Qb = m.Env.PyDict_SetItem(m, Qa, rn, f6)
	a = m.M
	if Qb < 0 {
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
	Qc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qc
	Qd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Qd
	Qe = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Qe
	Qf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Qf
	Qg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Qg
	avJ = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = avJ
	Qh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Qh
	Qi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	f9 = Fn2704(m, Qi, b+64, 8)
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
	Qj = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qj
	Qk = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Qk
	Ql = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ql
	Qm = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Qm
	Qn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Qn
	avK = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = avK
	Qo = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Qo
	gb = 0
gL:
	Qp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rt = *(*int32)(unsafe.Add(a, uint32(b+64+gb)))
	gc = Fn2706(m, Qp, rt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gc
	if gc == 0 {
		B = ga
		C = aL
		goto f
	}
	Qq = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[1])))
	Qs = m.Env.PyDict_SetItem(m, Qr, rt, gc)
	a = m.M
	if Qs < 0 {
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
	Qt = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Qt
	v = 1
	Qu = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[39])))
	d7 = Fn2704(m, Qu, b+64, v)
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
	Qv = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[38])))
	gg = Fn2706(m, d7, rA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gg
	if gg == 0 {
		a3 = d6
		a4 = gf
		a5 = v
		goto l
	}
	Qw = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(Qw)+uint32(_consts[1])))
	Qy = m.Env.PyDict_SetItem(m, Qx, rA, gg)
	a = m.M
	if Qy < 0 {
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
	Qz = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[40])))
	d8 = Fn2704(m, QA, gj, gj)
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
	Oa = 0
	D = Oa
	E = N7
	F = Oa
	G = N8
	H = N9
	goto i
k:
	N7 = aD
	N8 = aE
	N9 = 1
	goto a0
E:
	N6 = 0
	e = N6
	f = pF
	g = pG
	h = N6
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
	g = N4
	h = 0
	i = N5
	goto a
a2:
	e = d
	f = 198
	g = N2
	h = 0
	i = N3
	goto a
a3:
	e = d
	f = 222
	g = N0
	h = 0
	i = N1
	goto a
d:
	NZ = 0
	e = r
	f = s
	g = NZ
	h = NZ
	i = t
	goto a
a4:
	e = d
	f = 284
	g = NX
	h = 0
	i = NY
	goto a
n:
	NW = 0
	D = d
	E = bj
	F = NW
	G = NW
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
	NV = 0
	e = NV
	f = dE
	g = NV
	h = dF
	i = dG
	goto a
F:
	NU = 0
	e = NU
	f = pC
	g = NU
	h = pD
	i = pE
	goto a
bb:
	NT = 0
	e = NT
	f = NS
	g = a9
	h = NT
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
	NR = 0
	e = NO
	f = NP
	g = NR
	h = NR
	i = NQ
	goto a
bd:
	e = NM
	f = 605
	g = 0
	h = NN
	i = cm
	goto a
H:
	NM = I
	NN = pz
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
	aE = NL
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
	h = NK
	i = j
	goto a
bg:
	e = c
	f = 902
	g = 0
	h = NJ
	i = j
	goto a
bh:
	e = c
	f = 908
	g = 0
	h = NI
	i = j
	goto a
bi:
	e = c
	f = 914
	g = 0
	h = NH
	i = j
	goto a
bj:
	e = c
	f = 923
	g = 0
	h = NG
	i = j
	goto a
bk:
	e = c
	f = 932
	g = 0
	h = NF
	i = j
	goto a
bl:
	e = c
	f = 941
	g = 0
	h = NE
	i = j
	goto a
bm:
	e = c
	f = 950
	g = 0
	h = ND
	i = j
	goto a
bn:
	e = c
	f = 962
	g = 0
	h = NC
	i = j
	goto a
bo:
	e = c
	f = 972
	g = 0
	h = NB
	i = j
	goto a
bp:
	e = c
	f = 979
	g = 0
	h = NA
	i = j
	goto a
bq:
	e = c
	f = 989
	g = 0
	h = Nz
	i = j
	goto a
br:
	e = c
	f = 998
	g = 0
	h = Ny
	i = j
	goto a
bs:
	Nx = 0
	e = c
	f = 1011
	g = Nx
	h = Nx
	i = j
	goto a
V:
	Nw = 0
	e = c
	f = 1012
	g = Nw
	h = Nw
	i = j
	goto a
bt:
	Nv = 0
	e = c
	f = 1014
	g = Nv
	h = Nv
	i = j
	goto a
bu:
	Nu = 0
	e = c
	f = 1022
	g = Nu
	h = Nu
	i = j
	goto a
bv:
	Nt = 0
	e = c
	f = 1028
	g = Nt
	h = Nt
	i = j
	goto a
bw:
	e = c
	f = 1042
	g = Ns
	h = 0
	i = j
	goto a
s:
	Ns = 0
	goto bw
bx:
	e = c
	f = 1072
	g = Nr
	h = 0
	i = j
	goto a
W:
	Nr = Z
	goto bx
by:
	Nq = 0
	e = c
	f = 1081
	g = Nq
	h = Nq
	i = j
	goto a
bz:
	Np = 0
	e = c
	f = 1093
	g = Np
	h = Np
	i = j
	goto a
bA:
	e = c
	f = 1123
	g = No
	h = 0
	i = j
	goto a
bB:
	No = 0
	goto bA
bC:
	e = c
	f = 1131
	g = Nn
	h = 0
	i = j
	goto a
bD:
	e = c
	f = 1139
	g = Nm
	h = 0
	i = j
	goto a
bE:
	e = c
	f = 1140
	g = Nl
	h = 0
	i = j
	goto a
bF:
	Nl = 0
	goto bE
bG:
	Nl = J
	goto bE
bH:
	e = c
	f = 1147
	g = Nk
	h = 0
	i = j
	goto a
X:
	Nk = 0
	goto bH
bI:
	e = c
	f = 1154
	g = Nj
	h = 0
	i = j
	goto a
bJ:
	e = c
	f = 1155
	g = Ni
	h = 0
	i = j
	goto a
bK:
	Ni = K
	goto bJ
bL:
	e = c
	f = 1162
	g = Nh
	h = 0
	i = j
	goto a
Y:
	Nh = 0
	goto bL
bM:
	e = c
	f = 1169
	g = Ng
	h = 0
	i = j
	goto a
bN:
	e = c
	f = 1170
	g = Nf
	h = 0
	i = j
	goto a
bO:
	e = c
	f = 1176
	g = Ne
	h = 0
	i = j
	goto a
bP:
	e = c
	f = 1183
	g = Nd
	h = 0
	i = j
	goto a
bQ:
	e = c
	f = 1205
	g = Nc
	h = 0
	i = j
	goto a
bR:
	Nc = as
	goto bQ
bS:
	e = c
	f = 1226
	g = Nb
	h = 0
	i = j
	goto a
Z:
	Nb = 0
	goto bS
bT:
	e = c
	f = 1232
	g = Na
	h = 0
	i = j
	goto a
bU:
	e = c
	f = 1239
	g = M9
	h = 0
	i = j
	goto a
bV:
	e = c
	f = 1250
	g = M8
	h = 0
	i = j
	goto a
bW:
	e = c
	f = 1256
	g = M7
	h = 0
	i = j
	goto a
bX:
	e = c
	f = 1267
	g = M6
	h = 0
	i = j
	goto a
bY:
	e = c
	f = 1282
	g = M5
	h = 0
	i = j
	goto a
bZ:
	e = c
	f = 1297
	g = M4
	h = 0
	i = j
	goto a
b0:
	e = c
	f = 1307
	g = M3
	h = 0
	i = j
	goto a
b1:
	e = c
	f = 1320
	g = M2
	h = 0
	i = j
	goto a
b2:
	e = c
	f = 1337
	g = M1
	h = 0
	i = j
	goto a
b3:
	e = c
	f = 1348
	g = M0
	h = 0
	i = j
	goto a
b4:
	MZ = 0
	e = c
	f = 1362
	g = MZ
	h = MZ
	i = j
	goto a
b5:
	MY = 0
	e = c
	f = 1367
	g = MY
	h = MY
	i = j
	goto a
b6:
	MX = 0
	e = c
	f = 1372
	g = MX
	h = MX
	i = j
	goto a
b7:
	MW = 0
	e = c
	f = 1395
	g = MW
	h = MW
	i = j
	goto a
b8:
	MV = 0
	e = c
	f = 1408
	g = MV
	h = MV
	i = j
	goto a
b9:
	MU = 0
	e = c
	f = 1409
	g = MU
	h = MU
	i = j
	goto a
ca:
	MT = 0
	e = c
	f = 1416
	g = MT
	h = MT
	i = j
	goto a
cb:
	MS = 0
	e = c
	f = 1424
	g = MS
	h = MS
	i = j
	goto a
cc:
	MR = 0
	e = c
	f = 1425
	g = MR
	h = MR
	i = j
	goto a
cd:
	MQ = 0
	e = c
	f = 1433
	g = MQ
	h = MQ
	i = j
	goto a
ce:
	MP = 0
	e = c
	f = 1442
	g = MP
	h = MP
	i = j
	goto a
cf:
	e = c
	f = 1456
	g = MO
	h = 0
	i = j
	goto a
cg:
	MO = 0
	goto cf
ch:
	e = c
	f = 1465
	g = MN
	h = 0
	i = j
	goto a
ci:
	e = c
	f = 1472
	g = MM
	h = 0
	i = j
	goto a
cj:
	MM = 0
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
	avp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	Mx = m.G1
	avq = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[1])))
	avr = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[41])))
	avs = m.Env.PyDict_SetItem(m, avq, avr, a2)
	a = m.M
	if 0 <= avs {
		goto gO
	}
	e = a2
	f = fj
	g = q
	h = 0
	i = bf
	goto a
o:
	Mw = 0
	e = Mw
	f = bg
	g = bh
	h = Mw
	i = bi
	goto a
gP:
	auX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if auX == pd {
		fk = pd
		goto gQ
	}
	auY = m.G1
	auZ = m.Env.PyDict_SetItemString(m, q, auY+95045, pd)
	a = m.M
	if auZ < 0 {
		pF = fj
		pG = q
		pH = bf
		goto E
	}
	au0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fk = au0
gQ:
	Mf = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Mf {
		goto ck
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = Mg
	if Mg != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	au1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au2 = m.G9
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[4])))
	Mj = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[42])))
	if au1 != au2 {
		goto gR
	}
	au3 = m.Env.PyDict_SetItem(m, q, Mj, Mi)
	a = m.M
	Mk = au3
gS:
	fl = 0
	if fl <= Mk {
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
	QB = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[1])))
	QC = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[40])))
	QD = m.Env.PyDict_SetItem(m, QB, QC, d8)
	a = m.M
	if !(0 <= QD) {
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
	QE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = QE
	QF = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = QF
	QG = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[45])))
	ea = Fn2704(m, QG, b+64, 2)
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
	gp = Fn2706(m, ea, rK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gp
	if gp == 0 {
		a3 = d9
		a4 = bq
		a5 = v
		goto l
	}
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[1])))
	QJ = m.Env.PyDict_SetItem(m, QI, rK, gp)
	a = m.M
	if QJ < 0 {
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
	QK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gr = Fn2706(m, QK, rJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gr
	if gr == rN {
		y = bq
		z = v
		goto e
	}
	QL = m.G1
	QM = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[1])))
	QN = m.Env.PyDict_SetItem(m, QM, rJ, gr)
	a = m.M
	if QN < 0 {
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
	Fn2707(m, br, b+60, b+48, b+44)
	a = m.M
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[46])))
	gu = Fn2704(m, QP, eb, eb)
	a = m.M
	if gu == eb {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	rS = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[1])))
	QR = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[46])))
	QS = m.Env.PyDict_SetItem(m, QQ, QR, gu)
	a = m.M
	if QS < 0 {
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
	QT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2690(m, QT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ec
	QU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn2690(m, QU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	QV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2690(m, QV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ec
gU:
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2707(m, bs, b+44, b+48, b+60)
	a = m.M
	Re = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[47])))
	gy = 0
	gz = Fn2704(m, Rf, gy, gy)
	a = m.M
	if gz == gy {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gz
	rW = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[1])))
	Rh = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[47])))
	Ri = m.Env.PyDict_SetItem(m, Rg, Rh, gz)
	a = m.M
	if Ri < 0 {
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
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2690(m, Rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gB
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn2690(m, Rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gB
	Rl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2690(m, Rl)
	a = m.M
gV:
	ef = m.G1
	avL = *(*int64)(unsafe.Add(a, uint32(ef)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = avL
	avM = *(*int64)(unsafe.Add(a, uint32(ef)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = avM
	avN = *(*int64)(unsafe.Add(a, uint32(ef)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = avN
	RF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[51])))
	gE = Fn2704(m, RF, b+64, 6)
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
	avO = *(*int64)(unsafe.Add(a, uint32(gG)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = avO
	avP = *(*int64)(unsafe.Add(a, uint32(gG)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = avP
	avQ = *(*int64)(unsafe.Add(a, uint32(gG)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = avQ
	gH = 0
gW:
	RG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r0 = *(*int32)(unsafe.Add(a, uint32(b+64+gH)))
	gI = Fn2706(m, RG, r0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gI
	if gI == 0 {
		B = gF
		C = v
		goto f
	}
	RH = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[1])))
	RJ = m.Env.PyDict_SetItem(m, RI, r0, gI)
	a = m.M
	if RJ < 0 {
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
	RK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = RK
	RL = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RL
	avR = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = avR
	RM = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = RM
	RN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = RN
	RO = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = RO
	gL = Fn2712(m, b+64, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gL
	if gL != 0 {
		goto gX
	}
	aD = 39
	aE = r6
	goto k
cp:
	QW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, QW)
	a = m.M
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	QX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, QX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gw
	QY = m.G3
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)))
	Q0 = Fn2708(m, br, QZ)
	a = m.M
	if Q0 != 0 {
		goto gY
	}
	rV = 24
gZ:
	Q5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2711(m, br, Q5, Q6, Q7)
	a = m.M
	r = gw
	s = rV
	t = v
	goto d
g0:
	Q8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, Q8)
	a = m.M
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gx
	Q9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, Q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gx
	Ra = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2690(m, Ra)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gx
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Rc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Rd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2711(m, br, Rb, Rc, Rd)
	a = m.M
	goto gU
gY:
	ed = m.G1
	Fn2709(m, ed+72806, 24, ed+4148)
	a = m.M
	Fn2710(m, br, b+56, b+52, b+40)
	a = m.M
	Q1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[46])))
	Q3 = m.G5
	Q4 = m.Env.PyDict_SetItem(m, Q1, Q2, Q3)
	a = m.M
	if 0 <= Q4 {
		goto g0
	}
	rV = 26
	goto gZ
cr:
	Rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, Rm)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gC
	Rn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, Rn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gC
	Ro = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2690(m, Ro)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gC
	Rp = m.G3
	Rq = *(*int32)(unsafe.Add(a, uint32(Rp)))
	Rr = Fn2708(m, bs, Rq)
	a = m.M
	if Rr != 0 {
		goto g1
	}
	rZ = 28
g2:
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2711(m, bs, Rw, Rx, Ry)
	a = m.M
	r = 0
	s = rZ
	t = v
	goto d
g3:
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2690(m, Rz)
	a = m.M
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gD
	RA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, RA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gD
	RB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, RB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gD
	RC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	RD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	RE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2711(m, bs, RC, RD, RE)
	a = m.M
	goto gV
g1:
	ee = m.G1
	Fn2709(m, ee+72806, 28, ee+4148)
	a = m.M
	Fn2710(m, bs, b+40, b+52, b+56)
	a = m.M
	Rs = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	Rt = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[47])))
	Ru = m.G5
	Rv = m.Env.PyDict_SetItem(m, Rs, Rt, Ru)
	a = m.M
	if 0 <= Rv {
		goto g3
	}
	rZ = 30
	goto g2
gX:
	r7 = 0
	r8 = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[1])))
	RQ = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[57])))
	RR = m.Env.PyDict_SetItem(m, RP, RQ, gL)
	a = m.M
	if !(r7 <= RR) {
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
	RS = m.G48
	RT = *(*int32)(unsafe.Add(a, uint32(RS)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = RT
	sc = 1
	a8 = m.Env.PyTuple_FromArray(m, b+64, sc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	if a8 == 0 {
		N7 = 46
		N8 = sb
		N9 = sc
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	sd = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < sd {
		se = a8
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = sd + 1
	RU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	se = RU
g4:
	sf = Fn2713(m, se)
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
	RV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gO = Fn2714(m, RV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gO
	if gO == ei {
		bg = eh
		bh = ei
		bi = eg
		goto o
	}
	gP = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	si = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[52])))
	RX = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[58])))
	RY = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[59])))
	T = Fn2715(m, gO, RW, si, si, RX, RY)
	a = m.M
	if T == 0 {
		pF = eh
		pG = ei
		pH = eg
		goto E
	}
	RZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if RZ == gQ {
		ej = gQ
		goto cx
	}
	sj = 0
	R0 = m.G1
	R1 = m.Env.PyDict_SetItemString(m, T, R0+95045, gQ)
	a = m.M
	if sj <= R1 {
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
	R3 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	R5 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[52])))
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gR = Fn2716(m, R4, R5, R6, T)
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
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ej = R2
	goto cx
g6:
	R7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gR)
	a = m.M
	sn = 0
	so = 1
	sp = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[1])))
	R9 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[52])))
	Sa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sb = m.Env.PyDict_SetItem(m, R8, R9, Sa)
	a = m.M
	if !(sn <= Sb) {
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
	Sc = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[38])))
	gV = Fn2717(m, Sd)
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
	Se = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sD = Se
g7:
	p = Fn2713(m, sD)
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
	gY = Fn2714(m, p)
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
	Sf = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[58])))
	Sg = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[61])))
	g0 = Fn2715(m, gY, p, sH, sH, Sf, Sg)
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
	Sh = m.G1
	Si = m.Env.PyDict_SetItemString(m, g0, Sh+95045, g1)
	a = m.M
	if sI <= Si {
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
	Sk = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	Sl = m.G9
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[62])))
	sN = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[42])))
	if Sk != Sl {
		goto g9
	}
	Sm = m.Env.PyDict_SetItem(m, g2, sN, sM)
	a = m.M
	sO = Sm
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
	Sj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eo = Sj
	goto cF
g9:
	Sn = m.Env.PyObject_SetItem(m, g2, sN, sM)
	a = m.M
	sO = Sn
	goto ha
hb:
	sQ = 0
	bt = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[63])))
	Sp = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[58])))
	Sq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	Sr = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[64])))
	g3 = Fn2718(m, bt+769120, sQ, So, Sp, Sq, Sr)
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
	Ss = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g3)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	St = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	Su = m.G9
	Sv = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[65])))
	sT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if St != Su {
		goto hc
	}
	Sw = m.Env.PyDict_SetItem(m, g4, sS, sT)
	a = m.M
	sU = Sw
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
	Sx = m.Env.PyObject_SetItem(m, g4, sS, sT)
	a = m.M
	sU = Sx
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
	Sy = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[66])))
	Sz = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[58])))
	SA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	SB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[67])))
	g7 = Fn2718(m, bu+769136, g6, Sy, Sz, SA, SB)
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
	SC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g7)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SD = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	SE = m.G9
	SF = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[68])))
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if SD != SE {
		goto hf
	}
	SG = m.Env.PyDict_SetItem(m, g8, sZ, s0)
	a = m.M
	s1 = SG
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
	SH = m.Env.PyObject_SetItem(m, g8, sZ, s0)
	a = m.M
	s1 = SH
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
	SI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[69])))
	SJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[58])))
	SK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	SL = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[70])))
	hb = Fn2718(m, bv+769152, ha, SI, SJ, SK, SL)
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
	SM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SN = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	SO = m.G9
	SP = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[71])))
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if SN != SO {
		goto hi
	}
	SQ = m.Env.PyDict_SetItem(m, hc, s6, s7)
	a = m.M
	s8 = SQ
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
	SR = m.Env.PyObject_SetItem(m, hc, s6, s7)
	a = m.M
	s8 = SR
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
	SS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[72])))
	ST = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[58])))
	SU = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	SV = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[73])))
	hf = Fn2718(m, bw+769168, he, SS, ST, SU, SV)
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
	SW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SX = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	SY = m.G9
	SZ = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[74])))
	te = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if SX != SY {
		goto hl
	}
	S0 = m.Env.PyDict_SetItem(m, hg, td, te)
	a = m.M
	tf = S0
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
	S1 = m.Env.PyObject_SetItem(m, hg, td, te)
	a = m.M
	tf = S1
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
	S2 = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S4 = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[60])))
	S5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hi = Fn2716(m, S3, S4, p, S5)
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
	S6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hi)
	a = m.M
	tl = 0
	tm = m.G1
	S7 = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[1])))
	S8 = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[60])))
	S9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ta = m.Env.PyDict_SetItem(m, S7, S8, S9)
	a = m.M
	if !(tl <= Ta) {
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
	Tb = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[4])))
	tw = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[53])))
	Tc = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[58])))
	Td = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[75])))
	d = Fn2715(m, 0, Tb, tw, tw, Tc, Td)
	a = m.M
	if d == 0 {
		bg = 81
		bh = tt
		bi = w
		goto o
	}
	Te = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Tf = m.G9
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[76])))
	tz = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[42])))
	if Te != Tf {
		goto ho
	}
	Tg = m.Env.PyDict_SetItem(m, d, tz, ty)
	a = m.M
	tA = Tg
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
	Th = m.Env.PyObject_SetItem(m, d, tz, ty)
	a = m.M
	tA = Th
	goto hp
hq:
	Ti = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[23])))
	bx = Fn2717(m, Tj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	if bx == 0 {
		N4 = hm
		N5 = w
		goto a1
	}
	Tk = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[77])))
	Tl = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(Tl)+72))
	if tC == 0 {
		goto hr
	}
	Tm = m.T0[tC].(func(*base.Module, int32, int32) int32)(m, bx, tB)
	a = m.M
	hn = Tm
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
	Tn = m.Env.PyObject_GetAttr(m, bx, tB)
	a = m.M
	hn = Tn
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
	To = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Tp = m.G9
	Tq = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[78])))
	tG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if To != Tp {
		goto hu
	}
	Tr = m.Env.PyDict_SetItem(m, d, tF, tG)
	a = m.M
	tH = Tr
hv:
	tI = 0
	if tI <= tH {
		goto hw
	}
	N4 = tI
	N5 = 1
	goto a1
hu:
	Ts = m.Env.PyObject_SetItem(m, d, tF, tG)
	a = m.M
	tH = Ts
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
	Tt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[79])))
	Tu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[58])))
	Tv = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	Tw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[80])))
	hq = Fn2718(m, by+769184, tM, Tt, Tu, Tv, Tw)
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
	Tx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hq)
	a = m.M
	tN = 0
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[81])))
	TA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TB = Fn2719(m, d, Tz, TA)
	a = m.M
	if !(tN <= TB) {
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
	TC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[82])))
	TD = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[58])))
	TE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	TF = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[83])))
	ht = Fn2718(m, bz+769200, hs, TC, TD, TE, TF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ht
	if ht == 0 {
		l = d
		n = 138
		o = hs
		goto b
	}
	TG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ht)
	a = m.M
	TH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	TI = m.G9
	TJ = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[65])))
	tR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if TH != TI {
		goto hx
	}
	TK = m.Env.PyDict_SetItem(m, d, tQ, tR)
	a = m.M
	tS = TK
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
	TL = m.Env.PyObject_SetItem(m, d, tQ, tR)
	a = m.M
	tS = TL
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
	TM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[84])))
	TN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[58])))
	TO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	TP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[85])))
	hw = Fn2718(m, bA+769216, hv, TM, TN, TO, TP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hw
	if hw == 0 {
		l = d
		n = 160
		o = hv
		goto b
	}
	TQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hw)
	a = m.M
	TR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	TS = m.G9
	TT = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[86])))
	tX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if TR != TS {
		goto hA
	}
	TU = m.Env.PyDict_SetItem(m, d, tW, tX)
	a = m.M
	tY = TU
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
	TV = m.Env.PyObject_SetItem(m, d, tW, tX)
	a = m.M
	tY = TV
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
	TW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[87])))
	TX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[58])))
	TY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	TZ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[88])))
	hz = Fn2718(m, bB+769232, hy, TW, TX, TY, TZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hz
	if hz == 0 {
		l = d
		n = 167
		o = hy
		goto b
	}
	T1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hz)
	a = m.M
	T2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T3 = m.G9
	T4 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[89])))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T2 != T3 {
		goto hD
	}
	T5 = m.Env.PyDict_SetItem(m, d, t2, t3)
	a = m.M
	t4 = T5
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
	T6 = m.Env.PyObject_SetItem(m, d, t2, t3)
	a = m.M
	t4 = T6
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
	T7 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[90])))
	T8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[58])))
	T9 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	Ua = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[91])))
	hC = Fn2718(m, bC+769248, hB, T7, T8, T9, Ua)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	if hC == 0 {
		l = d
		n = 175
		o = hB
		goto b
	}
	Ub = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	Uc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ud = m.G9
	Ue = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[92])))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Uc != Ud {
		goto hG
	}
	Uf = m.Env.PyDict_SetItem(m, d, t8, t9)
	a = m.M
	ua = Uf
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
	Ug = m.Env.PyObject_SetItem(m, d, t8, t9)
	a = m.M
	ua = Ug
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
	Uh = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[93])))
	Ui = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[58])))
	Uj = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	Uk = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[94])))
	hF = Fn2718(m, bD+769264, hE, Uh, Ui, Uj, Uk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hF
	if hF == 0 {
		l = d
		n = 181
		o = hE
		goto b
	}
	Ul = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hF)
	a = m.M
	Um = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Un = m.G9
	Uo = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[95])))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Um != Un {
		goto hJ
	}
	Up = m.Env.PyDict_SetItem(m, d, ue, uf)
	a = m.M
	ug = Up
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
	Uq = m.Env.PyObject_SetItem(m, d, ue, uf)
	a = m.M
	ug = Uq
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
	Ur = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[96])))
	Us = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[58])))
	Ut = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	Uu = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[97])))
	hI = Fn2718(m, bE+769280, hH, Ur, Us, Ut, Uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hI
	if hI == 0 {
		l = d
		n = 187
		o = hH
		goto b
	}
	Uv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hI)
	a = m.M
	Uw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ux = m.G9
	Uy = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[98])))
	ul = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Uw != Ux {
		goto hM
	}
	Uz = m.Env.PyDict_SetItem(m, d, uk, ul)
	a = m.M
	um = Uz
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
	UA = m.Env.PyObject_SetItem(m, d, uk, ul)
	a = m.M
	um = UA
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
	UB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[99])))
	UC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[58])))
	UD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	UE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[100])))
	hL = Fn2718(m, bF+769296, hK, UB, UC, UD, UE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hL
	if hL == 0 {
		l = d
		n = 190
		o = hK
		goto b
	}
	UF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hL)
	a = m.M
	UG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	UH = m.G9
	UI = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[74])))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if UG != UH {
		goto hP
	}
	UJ = m.Env.PyDict_SetItem(m, d, uq, ur)
	a = m.M
	us = UJ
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
	UK = m.Env.PyObject_SetItem(m, d, uq, ur)
	a = m.M
	us = UK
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
	UL = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[101])))
	UM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[58])))
	UN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	UO = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[102])))
	hO = Fn2718(m, bG+769312, hN, UL, UM, UN, UO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hO
	if hO == 0 {
		l = d
		n = 193
		o = hN
		goto b
	}
	UP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hO)
	a = m.M
	UQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	UR = m.G9
	US = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[103])))
	ux = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if UQ != UR {
		goto hS
	}
	UT = m.Env.PyDict_SetItem(m, d, uw, ux)
	a = m.M
	uy = UT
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
	UU = m.Env.PyObject_SetItem(m, d, uw, ux)
	a = m.M
	uy = UU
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
	UV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[104])))
	UW = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[58])))
	UX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	UY = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[105])))
	hQ = Fn2718(m, bI+769328, bH, UV, UW, UX, UY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hQ
	if hQ == bH {
		N2 = bH
		N3 = uA
		goto a2
	}
	UZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hQ)
	a = m.M
	U0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U0
	U1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U1
	hR = 0
	U2 = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[106])))
	U4 = Fn2720(m, U3, b+68, -2147483647, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U4
	U5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2690(m, U5)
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
	U6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U7 = m.G9
	U8 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[107])))
	if U6 != U7 {
		goto hV
	}
	U9 = m.Env.PyDict_SetItem(m, d, uF, hT)
	a = m.M
	uG = U9
hW:
	uH = 0
	if uH <= uG {
		goto hX
	}
	N2 = uH
	N3 = 1
	goto a2
hV:
	Va = m.Env.PyObject_SetItem(m, d, uF, hT)
	a = m.M
	uG = Va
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
	Vb = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[108])))
	Vc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[58])))
	Vd = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	Ve = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[109])))
	hW = Fn2718(m, bJ+769344, hV, Vb, Vc, Vd, Ve)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hW
	if hW == 0 {
		l = d
		n = 210
		o = hV
		goto b
	}
	Vf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hW)
	a = m.M
	Vg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Vh = m.G9
	Vi = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[110])))
	uL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Vg != Vh {
		goto hY
	}
	Vj = m.Env.PyDict_SetItem(m, d, uK, uL)
	a = m.M
	uM = Vj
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
	Vk = m.Env.PyObject_SetItem(m, d, uK, uL)
	a = m.M
	uM = Vk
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
	Vl = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[111])))
	Vm = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[58])))
	Vn = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	Vo = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[112])))
	hZ = Fn2718(m, bK+769360, hY, Vl, Vm, Vn, Vo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	if hZ == 0 {
		l = d
		n = 217
		o = hY
		goto b
	}
	Vp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hZ)
	a = m.M
	Vq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Vr = m.G9
	Vs = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[113])))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Vq != Vr {
		goto h1
	}
	Vt = m.Env.PyDict_SetItem(m, d, uQ, uR)
	a = m.M
	uS = Vt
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
	Vu = m.Env.PyObject_SetItem(m, d, uQ, uR)
	a = m.M
	uS = Vu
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
	Vv = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[114])))
	Vw = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[58])))
	Vx = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	Vy = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[115])))
	h1 = Fn2718(m, bM+769376, bL, Vv, Vw, Vx, Vy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h1
	if h1 == bL {
		N0 = bL
		N1 = uU
		goto a3
	}
	Vz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	VA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = VA
	VB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = VB
	h2 = 0
	VC = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[106])))
	VE = Fn2720(m, VD, b+68, -2147483647, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VE
	VF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, VF)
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
	VG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	VH = m.G9
	VI = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[116])))
	if VG != VH {
		goto h4
	}
	VJ = m.Env.PyDict_SetItem(m, d, uZ, h4)
	a = m.M
	u0 = VJ
h5:
	u1 = 0
	if u1 <= u0 {
		goto h6
	}
	N0 = u1
	N1 = 1
	goto a3
h4:
	VK = m.Env.PyObject_SetItem(m, d, uZ, h4)
	a = m.M
	u0 = VK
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
	VL = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[117])))
	VM = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[58])))
	VN = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	VO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[118])))
	h7 = Fn2718(m, bN+769392, h6, VL, VM, VN, VO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	if h7 == 0 {
		l = d
		n = 231
		o = h6
		goto b
	}
	VP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h7)
	a = m.M
	VQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	VR = m.G9
	VS = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[119])))
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if VQ != VR {
		goto h7
	}
	VT = m.Env.PyDict_SetItem(m, d, u4, u5)
	a = m.M
	u6 = VT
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
	VU = m.Env.PyObject_SetItem(m, d, u4, u5)
	a = m.M
	u6 = VU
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
	VV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[120])))
	VW = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[58])))
	VX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	VY = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[121])))
	ia = Fn2718(m, bO+769408, h9, VV, VW, VX, VY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ia
	if ia == 0 {
		l = d
		n = 236
		o = h9
		goto b
	}
	VZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ia)
	a = m.M
	V0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V1 = m.G9
	V2 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[122])))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V0 != V1 {
		goto ia
	}
	V3 = m.Env.PyDict_SetItem(m, d, va, vb)
	a = m.M
	vc = V3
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
	V4 = m.Env.PyObject_SetItem(m, d, va, vb)
	a = m.M
	vc = V4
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
	V5 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[123])))
	V6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[58])))
	V7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	V8 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[124])))
	id = Fn2718(m, bP+769424, ic, V5, V6, V7, V8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = id
	if id == 0 {
		l = d
		n = 241
		o = ic
		goto b
	}
	V9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	Wa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Wb = m.G9
	Wc = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[125])))
	vh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Wa != Wb {
		goto id
	}
	Wd = m.Env.PyDict_SetItem(m, d, vg, vh)
	a = m.M
	vi = Wd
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
	We = m.Env.PyObject_SetItem(m, d, vg, vh)
	a = m.M
	vi = We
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
	Wf = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[126])))
	Wg = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[58])))
	Wh = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	Wi = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[127])))
	ih = Fn2718(m, bQ+769440, ig, Wf, Wg, Wh, Wi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ih
	if ih == 0 {
		l = d
		n = 246
		o = ig
		goto b
	}
	Wj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ih)
	a = m.M
	Wk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Wl = m.G9
	Wm = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[128])))
	vn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Wk != Wl {
		goto ih
	}
	Wn = m.Env.PyDict_SetItem(m, d, vm, vn)
	a = m.M
	vo = Wn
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
	Wo = m.Env.PyObject_SetItem(m, d, vm, vn)
	a = m.M
	vo = Wo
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
	Wp = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[129])))
	Wq = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[58])))
	Wr = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	Ws = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[130])))
	ik = Fn2718(m, bR+769456, ij, Wp, Wq, Wr, Ws)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	if ik == 0 {
		l = d
		n = 251
		o = ij
		goto b
	}
	Wt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ik)
	a = m.M
	Wu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Wv = m.G9
	Ww = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[131])))
	vt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Wu != Wv {
		goto ik
	}
	Wx = m.Env.PyDict_SetItem(m, d, vs, vt)
	a = m.M
	vu = Wx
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
	Wy = m.Env.PyObject_SetItem(m, d, vs, vt)
	a = m.M
	vu = Wy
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
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[131])))
	in = m.Env.PyObject_GetItem(m, d, WA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	if in != 0 {
		ip = in
		goto db
	}
	WB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	WC = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[131])))
	io = Fn2717(m, WC)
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
	WD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	WE = m.G9
	WF = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[132])))
	if WD != WE {
		goto in
	}
	WG = m.Env.PyDict_SetItem(m, d, vz, ip)
	a = m.M
	vA = WG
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
	WH = m.Env.PyObject_SetItem(m, d, vz, ip)
	a = m.M
	vA = WH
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
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[131])))
	ir = m.Env.PyObject_GetItem(m, d, WJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	if ir != 0 {
		it = ir
		goto dd
	}
	WK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	WL = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[131])))
	is = Fn2717(m, WL)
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
	WM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	WN = m.G9
	WO = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[133])))
	if WM != WN {
		goto iq
	}
	WP = m.Env.PyDict_SetItem(m, d, vF, it)
	a = m.M
	vG = WP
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
	WQ = m.Env.PyObject_SetItem(m, d, vF, it)
	a = m.M
	vG = WQ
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
	WR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[134])))
	WS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[58])))
	WT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[1])))
	WU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[135])))
	iv = Fn2718(m, bS+769472, 2, WR, WS, WT, WU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iv
	if iv == 0 {
		l = d
		n = 264
		o = vK
		goto b
	}
	WV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iv)
	a = m.M
	WW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vL = Fn2721(m, WW)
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
	WX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	WY = m.G9
	WZ = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[136])))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if WX != WY {
		goto it
	}
	W0 = m.Env.PyDict_SetItem(m, d, vP, vQ)
	a = m.M
	vR = W0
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
	W1 = m.Env.PyObject_SetItem(m, d, vP, vQ)
	a = m.M
	vR = W1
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
	W2 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[137])))
	W3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[58])))
	W4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	W5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[138])))
	iz = Fn2718(m, bT+769488, iy, W2, W3, W4, W5)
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
	W6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iz)
	a = m.M
	W7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W8 = m.G9
	W9 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[139])))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W7 != W8 {
		goto iw
	}
	Xa = m.Env.PyDict_SetItem(m, d, vW, vX)
	a = m.M
	vY = Xa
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
	Xb = m.Env.PyObject_SetItem(m, d, vW, vX)
	a = m.M
	vY = Xb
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
	Xc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[140])))
	Xd = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[58])))
	Xe = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	Xf = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[141])))
	iC = Fn2718(m, bU+769504, iB, Xc, Xd, Xe, Xf)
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
	Xg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iC)
	a = m.M
	Xh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Xi = m.G9
	Xj = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[142])))
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Xh != Xi {
		goto iz
	}
	Xk = m.Env.PyDict_SetItem(m, d, v3, v4)
	a = m.M
	v5 = Xk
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
	Xl = m.Env.PyObject_SetItem(m, d, v3, v4)
	a = m.M
	v5 = Xl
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
	Xm = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[143])))
	Xn = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[58])))
	Xo = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1])))
	Xp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[144])))
	iF = Fn2718(m, bV+769520, 2, Xm, Xn, Xo, Xp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iF
	if iF == iE {
		NX = iE
		NY = aN
		goto a4
	}
	Xq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iF)
	a = m.M
	Xr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v9 = Fn2721(m, Xr)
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
	Xs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Xt = m.G9
	Xu = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[145])))
	wd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Xs != Xt {
		goto iC
	}
	Xv = m.Env.PyDict_SetItem(m, d, wc, wd)
	a = m.M
	we = Xv
iD:
	wf = 0
	if wf <= we {
		goto iE
	}
	NX = wf
	NY = 1
	goto a4
iC:
	Xw = m.Env.PyObject_SetItem(m, d, wc, wd)
	a = m.M
	we = Xw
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
	Xx = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[146])))
	Xy = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[58])))
	Xz = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	XA = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[147])))
	iI = Fn2718(m, bW+769536, 2, Xx, Xy, Xz, XA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iI
	if iI == 0 {
		l = d
		n = 303
		o = wi
		goto b
	}
	XB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iI)
	a = m.M
	XC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wj = Fn2721(m, XC)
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
	XD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	XE = m.G9
	XF = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[148])))
	wo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if XD != XE {
		goto iF
	}
	XG = m.Env.PyDict_SetItem(m, d, wn, wo)
	a = m.M
	wp = XG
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
	XH = m.Env.PyObject_SetItem(m, d, wn, wo)
	a = m.M
	wp = XH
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
	XI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[149])))
	XJ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[58])))
	XK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	XL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[150])))
	iM = Fn2718(m, bX+769552, iL, XI, XJ, XK, XL)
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
	XM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	XN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	XO = m.G9
	XP = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[151])))
	wv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if XN != XO {
		goto iI
	}
	XQ = m.Env.PyDict_SetItem(m, d, wu, wv)
	a = m.M
	ww = XQ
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
	XR = m.Env.PyObject_SetItem(m, d, wu, wv)
	a = m.M
	ww = XR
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
	XS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[152])))
	XT = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[58])))
	XU = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	XV = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[153])))
	iO = Fn2718(m, bY+769568, eq, XS, XT, XU, XV)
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
	XW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iO)
	a = m.M
	XX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XX
	XY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XY
	iQ = 0
	XZ = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[106])))
	X1 = Fn2720(m, X0, b+68, -2147483647, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X1
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, X2)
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
	X3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X4 = m.G9
	X5 = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[154])))
	if X3 != X4 {
		goto iL
	}
	X6 = m.Env.PyDict_SetItem(m, d, wC, iS)
	a = m.M
	wD = X6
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
	X7 = m.Env.PyObject_SetItem(m, d, wC, iS)
	a = m.M
	wD = X7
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
	X8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[155])))
	X9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[58])))
	Ya = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	Yb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[156])))
	iU = Fn2718(m, bZ+769584, er, X8, X9, Ya, Yb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iU
	if iU == er {
		goto a5
	}
	Yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iU)
	a = m.M
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Yd
	Ye = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ye
	Yf = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[106])))
	wH = 0
	Yh = Fn2720(m, Yg, b+68, -2147483647, wH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Yh
	Yi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, Yi)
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
	Yj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Yk = m.G9
	Yl = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[157])))
	if Yj != Yk {
		goto iO
	}
	Ym = m.Env.PyDict_SetItem(m, d, wL, iW)
	a = m.M
	wM = Ym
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
	Yn = m.Env.PyObject_SetItem(m, d, wL, iW)
	a = m.M
	wM = Yn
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
	Yo = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[158])))
	Yp = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[58])))
	Yq = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	Yr = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[159])))
	iY = Fn2718(m, b0+769600, et, Yo, Yp, Yq, Yr)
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
	Ys = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iY)
	a = m.M
	Yt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Yt
	Yu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Yu
	i0 = 0
	Yv = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[106])))
	Yx = Fn2720(m, Yw, b+68, -2147483647, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Yx
	Yy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, Yy)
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
	Yz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	YA = m.G9
	YB = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[160])))
	if Yz != YA {
		goto iR
	}
	YC = m.Env.PyDict_SetItem(m, d, wS, i2)
	a = m.M
	wT = YC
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
	YD = m.Env.PyObject_SetItem(m, d, wS, i2)
	a = m.M
	wT = YD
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
	YE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[161])))
	YF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[58])))
	YG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	YH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[162])))
	i4 = Fn2718(m, b1+769616, eu, YE, YF, YG, YH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4
	if i4 == eu {
		goto a6
	}
	YI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i4)
	a = m.M
	YJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = YJ
	YK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = YK
	YL = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[106])))
	wX = 0
	YN = Fn2720(m, YM, b+68, -2147483647, wX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = YN
	YO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, YO)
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
	YP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	YQ = m.G9
	YR = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[163])))
	if YP != YQ {
		goto iU
	}
	YS = m.Env.PyDict_SetItem(m, d, w1, i6)
	a = m.M
	w2 = YS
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
	YT = m.Env.PyObject_SetItem(m, d, w1, i6)
	a = m.M
	w2 = YT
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
	YU = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[164])))
	YV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[58])))
	YW = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	YX = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[165])))
	i8 = Fn2718(m, b2+769632, ew, YU, YV, YW, YX)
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
	YY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	YZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = YZ
	Y0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y0
	ja = 0
	Y1 = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[106])))
	Y3 = Fn2720(m, Y2, b+68, -2147483647, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y3
	Y4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, Y4)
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
	Y5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y6 = m.G9
	Y7 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[166])))
	if Y5 != Y6 {
		goto iX
	}
	Y8 = m.Env.PyDict_SetItem(m, d, w8, jc)
	a = m.M
	w9 = Y8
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
	Y9 = m.Env.PyObject_SetItem(m, d, w8, jc)
	a = m.M
	w9 = Y9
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
	Za = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[167])))
	Zb = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[58])))
	Zc = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[1])))
	Zd = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[168])))
	je = Fn2718(m, b3+769648, ex, Za, Zb, Zc, Zd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je
	if je == ex {
		goto a7
	}
	Ze = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	Zf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Zf
	Zg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Zg
	Zh = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(Zh)+uint32(_consts[106])))
	xd = 0
	Zj = Fn2720(m, Zi, b+68, -2147483647, xd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Zj
	Zk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, Zk)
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
	Zl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Zm = m.G9
	Zn = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(Zn)+uint32(_consts[169])))
	if Zl != Zm {
		goto i0
	}
	Zo = m.Env.PyDict_SetItem(m, d, xh, jg)
	a = m.M
	xi = Zo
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
	Zp = m.Env.PyObject_SetItem(m, d, xh, jg)
	a = m.M
	xi = Zp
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
	Zq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[170])))
	Zr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[58])))
	Zs = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	Zt = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[171])))
	ji = Fn2718(m, b4+769664, ez, Zq, Zr, Zs, Zt)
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
	Zu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ji)
	a = m.M
	Zv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Zv
	Zw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Zw
	jk = 0
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[106])))
	Zz = Fn2720(m, Zy, b+68, -2147483647, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Zz
	ZA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, ZA)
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
	ZB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZC = m.G9
	ZD = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[172])))
	if ZB != ZC {
		goto i3
	}
	ZE = m.Env.PyDict_SetItem(m, d, xo, jm)
	a = m.M
	xp = ZE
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
	ZF = m.Env.PyObject_SetItem(m, d, xo, jm)
	a = m.M
	xp = ZF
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
	ZG = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[173])))
	ZH = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[58])))
	ZI = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[174])))
	jo = Fn2718(m, b5+769680, eA, ZG, ZH, ZI, ZJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jo
	if jo == eA {
		goto a8
	}
	ZK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	ZL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ZL
	ZM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZM
	ZN = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[106])))
	xt = 0
	ZP = Fn2720(m, ZO, b+68, -2147483647, xt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ZP
	ZQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, ZQ)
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
	ZR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ZS = m.G9
	ZT = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[175])))
	if ZR != ZS {
		goto i6
	}
	ZU = m.Env.PyDict_SetItem(m, d, xx, jq)
	a = m.M
	xy = ZU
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
	ZV = m.Env.PyObject_SetItem(m, d, xx, jq)
	a = m.M
	xy = ZV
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
	ZW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[176])))
	ZX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[58])))
	ZY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[177])))
	js = Fn2718(m, b6+769696, eB, ZW, ZX, ZY, ZZ)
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
	Z0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, js)
	a = m.M
	Z1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z1
	Z2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z2
	ju = 0
	Z3 = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[106])))
	Z5 = Fn2720(m, Z4, b+68, -2147483647, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z5
	Z6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, Z6)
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
	Z7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z8 = m.G9
	Z9 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(Z9)+uint32(_consts[178])))
	if Z7 != Z8 {
		goto i9
	}
	aaa = m.Env.PyDict_SetItem(m, d, xE, jw)
	a = m.M
	xF = aaa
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
	aab = m.Env.PyObject_SetItem(m, d, xE, jw)
	a = m.M
	xF = aab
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
	aac = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[179])))
	aad = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[58])))
	aae = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	aaf = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[180])))
	jz = Fn2718(m, b7+769712, jy, aac, aad, aae, aaf)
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
	aag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jz)
	a = m.M
	aah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aai = m.G9
	aaj = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[181])))
	xL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aah != aai {
		goto jc
	}
	aak = m.Env.PyDict_SetItem(m, d, xK, xL)
	a = m.M
	xM = aak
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
	aal = m.Env.PyObject_SetItem(m, d, xK, xL)
	a = m.M
	xM = aal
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
	aam = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[182])))
	aan = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[58])))
	aao = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	aap = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[183])))
	jC = Fn2718(m, b8+769728, jB, aam, aan, aao, aap)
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
	aaq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jC)
	a = m.M
	aar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aas = m.G9
	aat = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(aat)+uint32(_consts[184])))
	xS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aar != aas {
		goto jf
	}
	aau = m.Env.PyDict_SetItem(m, d, xR, xS)
	a = m.M
	xT = aau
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
	aav = m.Env.PyObject_SetItem(m, d, xR, xS)
	a = m.M
	xT = aav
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
	aaw = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[185])))
	aax = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[58])))
	aay = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	aaz = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[186])))
	jF = Fn2718(m, b9+769744, jE, aaw, aax, aay, aaz)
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
	aaA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	aaB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaC = m.G9
	aaD = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(aaD)+uint32(_consts[187])))
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aaB != aaC {
		goto ji
	}
	aaE = m.Env.PyDict_SetItem(m, d, xY, xZ)
	a = m.M
	x0 = aaE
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
	aaF = m.Env.PyObject_SetItem(m, d, xY, xZ)
	a = m.M
	x0 = aaF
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
	aaG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[188])))
	aaH = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[58])))
	aaI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[189])))
	jH = Fn2718(m, ca+769760, eC, aaG, aaH, aaI, aaJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH
	if jH == eC {
		goto a9
	}
	aaK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jH)
	a = m.M
	aaL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aaL
	aaM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aaM
	aaN = m.G1
	aaO = *(*int32)(unsafe.Add(a, uint32(aaN)+uint32(_consts[106])))
	x4 = 0
	aaP = Fn2720(m, aaO, b+68, -2147483647, x4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aaP
	aaQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, aaQ)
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
	aaR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aaS = m.G9
	aaT = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[190])))
	if aaR != aaS {
		goto jl
	}
	aaU = m.Env.PyDict_SetItem(m, d, x8, jJ)
	a = m.M
	x9 = aaU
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
	aaV = m.Env.PyObject_SetItem(m, d, x8, jJ)
	a = m.M
	x9 = aaV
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
	aaW = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[191])))
	aaX = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[58])))
	aaY = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[192])))
	jL = Fn2718(m, cb+769776, eE, aaW, aaX, aaY, aaZ)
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
	aa0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jL)
	a = m.M
	aa1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa1
	aa2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa2
	jN = 0
	aa3 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[106])))
	aa5 = Fn2720(m, aa4, b+68, -2147483647, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa5
	aa6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, aa6)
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
	aa7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa8 = m.G9
	aa9 = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(aa9)+uint32(_consts[193])))
	if aa7 != aa8 {
		goto jo
	}
	aba = m.Env.PyDict_SetItem(m, d, yf, jP)
	a = m.M
	yg = aba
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
	abb = m.Env.PyObject_SetItem(m, d, yf, jP)
	a = m.M
	yg = abb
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
	abc = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[194])))
	abd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[58])))
	abe = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	abf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[195])))
	jR = Fn2718(m, cc+769792, eF, abc, abd, abe, abf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jR
	if jR == eF {
		goto ba
	}
	abg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jR)
	a = m.M
	abh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = abh
	abi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abi
	abj = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[106])))
	yk = 0
	abl = Fn2720(m, abk, b+68, -2147483647, yk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = abl
	abm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2690(m, abm)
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
	abn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abo = m.G9
	abp = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[196])))
	if abn != abo {
		goto jr
	}
	abq = m.Env.PyDict_SetItem(m, d, yo, jT)
	a = m.M
	yp = abq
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
	abr = m.Env.PyObject_SetItem(m, d, yo, jT)
	a = m.M
	yp = abr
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
	abs = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[197])))
	abu = m.G21
	abv = m.Env.PyDict_SetItem(m, jW, abt, abu)
	a = m.M
	if !(yv <= abv) {
		e = d
		f = yu
		g = 0
		h = yv
		i = jU
		goto a
	}
	yw = 0
	cd = m.G1
	abw = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[198])))
	abx = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[58])))
	aby = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	abz = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[199])))
	jX = Fn2718(m, cd+769808, yw, abw, abx, aby, abz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jX
	if jX == 0 {
		l = d
		n = 479
		o = yw
		goto b
	}
	abA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jX)
	a = m.M
	abB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(abB)+68)) = jY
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
	abC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abD = m.G9
	abE = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[200])))
	yB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if abC != abD {
		goto ju
	}
	abF = m.Env.PyDict_SetItem(m, d, yA, yB)
	a = m.M
	yC = abF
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
	abG = m.Env.PyObject_SetItem(m, d, yA, yB)
	a = m.M
	yC = abG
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
	abH = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[201])))
	abI = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[58])))
	abJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	abK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[202])))
	j2 = Fn2718(m, ce+769824, j1, abH, abI, abJ, abK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j2
	if j2 == 0 {
		l = d
		n = 504
		o = j1
		goto b
	}
	abL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j2)
	a = m.M
	abM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abN = m.G9
	abO = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(abO)+uint32(_consts[203])))
	yH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if abM != abN {
		goto jx
	}
	abP = m.Env.PyDict_SetItem(m, d, yG, yH)
	a = m.M
	yI = abP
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
	abQ = m.Env.PyObject_SetItem(m, d, yG, yH)
	a = m.M
	yI = abQ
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
	abR = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[204])))
	abS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[58])))
	abT = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	abU = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[205])))
	j5 = Fn2718(m, cf+769840, j4, abR, abS, abT, abU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j5
	if j5 == 0 {
		l = d
		n = 511
		o = j4
		goto b
	}
	abV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j5)
	a = m.M
	abW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abX = m.G9
	abY = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[206])))
	yN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if abW != abX {
		goto jA
	}
	abZ = m.Env.PyDict_SetItem(m, d, yM, yN)
	a = m.M
	yO = abZ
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
	ab0 = m.Env.PyObject_SetItem(m, d, yM, yN)
	a = m.M
	yO = ab0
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
	ab1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[207])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[58])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[208])))
	j8 = Fn2718(m, cg+769856, j7, ab1, ab2, ab3, ab4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j8
	if j8 == 0 {
		l = d
		n = 522
		o = j7
		goto b
	}
	ab5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j8)
	a = m.M
	ab6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab7 = m.G9
	ab8 = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[209])))
	yT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab6 != ab7 {
		goto jD
	}
	ab9 = m.Env.PyDict_SetItem(m, d, yS, yT)
	a = m.M
	yU = ab9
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
	aca = m.Env.PyObject_SetItem(m, d, yS, yT)
	a = m.M
	yU = aca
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
	acb = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[210])))
	acd = m.G5
	ace = m.Env.PyDict_SetItem(m, ka, acc, acd)
	a = m.M
	if !(yZ <= ace) {
		e = d
		f = kb
		g = 0
		h = yZ
		i = ch
		goto a
	}
	y0 = 0
	ci = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[211])))
	acg = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[58])))
	ach = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[1])))
	aci = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[212])))
	kc = Fn2718(m, ci+769872, y0, acf, acg, ach, aci)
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
	acj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kc)
	a = m.M
	ack = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ack)+68)) = kd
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
	acl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acm = m.G9
	acn = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(acn)+uint32(_consts[213])))
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if acl != acm {
		goto jG
	}
	aco = m.Env.PyDict_SetItem(m, d, y4, y5)
	a = m.M
	y6 = aco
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
	acp = m.Env.PyObject_SetItem(m, d, y4, y5)
	a = m.M
	y6 = acp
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
	acq = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[210])))
	acs = m.G5
	act = m.Env.PyDict_SetItem(m, kg, acr, acs)
	a = m.M
	if !(zc <= act) {
		e = d
		f = zb
		g = 0
		h = zc
		i = ch
		goto a
	}
	zd = 0
	cj = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[214])))
	acv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[58])))
	acw = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	acx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[215])))
	kh = Fn2718(m, cj+769888, zd, acu, acv, acw, acx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kh
	if kh == 0 {
		l = d
		n = 564
		o = zd
		goto b
	}
	acy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kh)
	a = m.M
	acz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(acz)+68)) = ki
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
	acA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acB = m.G9
	acC = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(acC)+uint32(_consts[216])))
	zi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if acA != acB {
		goto jJ
	}
	acD = m.Env.PyDict_SetItem(m, d, zh, zi)
	a = m.M
	zj = acD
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
	acE = m.Env.PyObject_SetItem(m, d, zh, zi)
	a = m.M
	zj = acE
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
	acF = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[53])))
	acG = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[4])))
	acH = m.G8
	kl = Fn2716(m, acH, acF, acG, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kl
	if kl == 0 {
		l = d
		n = 81
		o = zn
		goto b
	}
	acI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kl)
	a = m.M
	zp = 0
	ck = 1
	zq = m.G1
	acJ = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[1])))
	acK = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[53])))
	acL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acM = m.Env.PyDict_SetItem(m, acJ, acK, acL)
	a = m.M
	if !(zp <= acM) {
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
	acN = m.G1
	acO = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[23])))
	cl = Fn2717(m, acO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	eG = 592
	if cl == 0 {
		dE = eG
		dF = kn
		dG = ck
		goto p
	}
	acP = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[217])))
	acQ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	zw = *(*int32)(unsafe.Add(a, uint32(acQ)+72))
	if zw == 0 {
		goto jM
	}
	acR = m.T0[zw].(func(*base.Module, int32, int32) int32)(m, cl, zv)
	a = m.M
	ko = acR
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
	acT = m.G1
	acU = *(*int32)(unsafe.Add(a, uint32(acT)+uint32(_consts[53])))
	kr = Fn2717(m, acU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kr
	if kr == 0 {
		y = eG
		z = ck
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kr
	acV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = acV
	acW = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[218])))
	zA = 0
	eH = m.Env.PyObject_VectorcallMethod(m, acX, b+64, int32(-2147483646), zA)
	a = m.M
	acY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2690(m, acY)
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
		NS = eG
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
	acZ = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(acZ)+uint32(_consts[53])))
	ba = Fn2717(m, ac0)
	a = m.M
	if ba == 0 {
		NS = eI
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
	acS = m.Env.PyObject_GetAttr(m, cl, zv)
	a = m.M
	ko = acS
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
	zL = Fn2713(m, aP)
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
	ac1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = Fn2714(m, ac1)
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
	ac2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	zO = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[54])))
	ac3 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[58])))
	ac4 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[219])))
	kw = Fn2715(m, P, ac2, zO, zO, ac3, ac4)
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
	ac5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac5 == kx {
		eK = kx
		goto d3
	}
	zQ = 0
	ac6 = m.G1
	ac7 = m.Env.PyDict_SetItemString(m, kw, ac6+95045, kx)
	a = m.M
	if zQ <= ac7 {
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
	adk = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[54])))
	adm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kD = Fn2716(m, P, adl, adm, adn)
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
	ac9 = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(ac9)+uint32(_consts[24])))
	eL = Fn2717(m, ada)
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
	adb = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	adc = m.G9
	add = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[78])))
	if adb != adc {
		goto jV
	}
	ade = m.Env.PyDict_SetItem(m, kz, zU, eL)
	a = m.M
	zV = ade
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
	adg = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	adh = m.G9
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[4])))
	z1 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[42])))
	if adg != adh {
		goto jX
	}
	adi = m.Env.PyDict_SetItem(m, kB, z1, z0)
	a = m.M
	z2 = adi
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
	ac8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eK = ac8
	goto d3
jV:
	adf = m.Env.PyObject_SetItem(m, kz, zU, eL)
	a = m.M
	zV = adf
	goto jW
jX:
	adj = m.Env.PyObject_SetItem(m, kB, z1, z0)
	a = m.M
	z2 = adj
	goto jY
jU:
	ado = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	z7 = 0
	z8 = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[1])))
	adq = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[54])))
	adr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ads = m.Env.PyDict_SetItem(m, adp, adq, adr)
	a = m.M
	if ads < z7 {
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
	adt = m.G1
	adu = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[53])))
	kH = Fn2717(m, adu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kH
	Ah = 605
	if kH == eN {
		NO = eN
		NP = Ah
		NQ = eM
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
	adv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Am = adv
jZ:
	An = Fn2713(m, Am)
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
	adw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kL = Fn2714(m, adw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kL
	cm = 1
	if kL == eO {
		pz = eO
		goto H
	}
	kM = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ar = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[220])))
	ady = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[58])))
	adz = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[221])))
	kN = Fn2715(m, kL, adx, Ar, Ar, ady, adz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kN
	if kN == 0 {
		pz = eO
		goto H
	}
	adA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if adA == I {
		goto j0
	}
	As = 0
	adB = m.G1
	adC = m.Env.PyDict_SetItemString(m, kN, adB+95045, I)
	a = m.M
	if adC < As {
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
	adD = m.G1
	adE = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[21])))
	aQ = Fn2717(m, adE)
	a = m.M
	if aQ == 0 {
		B = Av
		C = cm
		goto f
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	adF = *(*int32)(unsafe.Add(a, uint32(kO)+4))
	adG = m.G9
	adH = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[78])))
	if adF != adG {
		goto j1
	}
	adI = m.Env.PyDict_SetItem(m, kO, Aw, aQ)
	a = m.M
	Ax = adI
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
	adJ = m.Env.PyObject_SetItem(m, kO, Aw, aQ)
	a = m.M
	Ax = adJ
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
	adK = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	adL = m.G9
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[4])))
	AD = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[42])))
	if adK != adL {
		goto j4
	}
	adM = m.Env.PyDict_SetItem(m, kP, AD, AC)
	a = m.M
	AE = adM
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
	adN = m.Env.PyObject_SetItem(m, kP, AD, AC)
	a = m.M
	AE = adN
	goto j5
j6:
	adO = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adQ = *(*int32)(unsafe.Add(a, uint32(adO)+uint32(_consts[220])))
	adR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR = Fn2716(m, adP, adQ, adR, adS)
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
	adT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	AG = 0
	AH = m.G1
	adU = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[1])))
	adV = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[220])))
	adW = m.Env.PyDict_SetItem(m, adU, adV, aR)
	a = m.M
	if !(AG <= adW) {
		NM = aR
		NN = AG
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
	adX = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[1])))
	adY = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[222])))
	adZ = m.Env.PyDict_SetItem(m, adX, adY, kV)
	a = m.M
	if !(AQ <= adZ) {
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
	ad0 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[4])))
	AU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[223])))
	ad1 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[58])))
	ad2 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[224])))
	cn = Fn2715(m, kX, ad0, AU, AU, ad1, ad2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	if cn == 0 {
		aD = 618
		aE = kX
		goto k
	}
	ad3 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ad4 = m.G9
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[225])))
	AX = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[42])))
	if ad3 != ad4 {
		goto j7
	}
	ad5 = m.Env.PyDict_SetItem(m, cn, AX, AW)
	a = m.M
	AY = ad5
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
	ad6 = m.Env.PyObject_SetItem(m, cn, AX, AW)
	a = m.M
	AY = ad6
	goto j8
j9:
	co = m.G1
	ad7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[226])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[58])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	aea = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[227])))
	kY = Fn2718(m, co+769904, 0, ad7, ad8, ad9, aea)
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
	aeb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kY)
	a = m.M
	aec = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k0 = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(aed)+64)) = k0
	A0 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < A0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(k0))) = A0 + 1
ka:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aee = *(*int32)(unsafe.Add(a, uint32(k1)+4))
	aef = m.G9
	aeg = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[65])))
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aee != aef {
		goto kb
	}
	aeh = m.Env.PyDict_SetItem(m, k1, A1, A2)
	a = m.M
	A3 = aeh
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
	aei = m.Env.PyObject_SetItem(m, k1, A1, A2)
	a = m.M
	A3 = aei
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
	aej = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[229])))
	aek = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[58])))
	ael = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	aem = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[230])))
	k4 = Fn2718(m, cp+769920, A6, aej, aek, ael, aem)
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
	aen = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k4)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeo = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	aep = m.G9
	aeq = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[74])))
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aeo != aep {
		goto ke
	}
	aer = m.Env.PyDict_SetItem(m, k6, A7, A8)
	a = m.M
	A9 = aer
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
	aes = m.Env.PyObject_SetItem(m, k6, A7, A8)
	a = m.M
	A9 = aes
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
	aet = m.G1
	aeu = *(*int32)(unsafe.Add(a, uint32(aet)+uint32(_consts[231])))
	aev = m.G22
	aew = m.Env.PyDict_SetItem(m, k9, aeu, aev)
	a = m.M
	if aew < 0 {
		goto I
	}
	cq = m.G1
	Bd = 0
	aex = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[232])))
	aey = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[58])))
	aez = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	aeA = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[233])))
	la = Fn2718(m, cq+769936, Bd, aex, aey, aez, aeA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = la
	if la == Bd {
		goto I
	}
	aeB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, la)
	a = m.M
	aeC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aeC)+68)) = lb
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
	aeD = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	aeE = m.G9
	aeF = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(aeF)+uint32(_consts[234])))
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aeD != aeE {
		goto kh
	}
	aeG = m.Env.PyDict_SetItem(m, ld, Bh, Bi)
	a = m.M
	Bj = aeG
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
	aeH = m.Env.PyObject_SetItem(m, ld, Bh, Bi)
	a = m.M
	Bj = aeH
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
	aeI = m.G1
	aeJ = *(*int32)(unsafe.Add(a, uint32(aeI)+uint32(_consts[231])))
	aeK = m.G22
	aeL = m.Env.PyDict_SetItem(m, lg, aeJ, aeK)
	a = m.M
	if aeL < 0 {
		goto J
	}
	cr = m.G1
	Bn = 0
	aeM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[235])))
	aeN = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[58])))
	aeO = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	aeP = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[236])))
	lh = Fn2718(m, cr+769952, Bn, aeM, aeN, aeO, aeP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lh
	if lh == Bn {
		goto J
	}
	aeQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lh)
	a = m.M
	aeR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	li = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aeR)+68)) = li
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
	aeS = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	aeT = m.G9
	aeU = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[237])))
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aeS != aeT {
		goto kk
	}
	aeV = m.Env.PyDict_SetItem(m, lk, Br, Bs)
	a = m.M
	Bt = aeV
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
	aeW = m.Env.PyObject_SetItem(m, lk, Br, Bs)
	a = m.M
	Bt = aeW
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
	aeX = m.G1
	aeY = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[231])))
	aeZ = m.G22
	ae0 = m.Env.PyDict_SetItem(m, ln, aeY, aeZ)
	a = m.M
	if ae0 < 0 {
		goto K
	}
	cs = m.G1
	Bx = 0
	ae1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[238])))
	ae2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[58])))
	ae3 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	ae4 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[239])))
	lo = Fn2718(m, cs+769968, Bx, ae1, ae2, ae3, ae4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lo
	if lo == Bx {
		goto K
	}
	ae5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lo)
	a = m.M
	ae6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ae6)+68)) = lp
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
	ae7 = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	ae8 = m.G9
	ae9 = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(ae9)+uint32(_consts[240])))
	BC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae7 != ae8 {
		goto kn
	}
	afa = m.Env.PyDict_SetItem(m, lr, BB, BC)
	a = m.M
	BD = afa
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
	afb = m.Env.PyObject_SetItem(m, lr, BB, BC)
	a = m.M
	BD = afb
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
	afc = m.G1
	afd = *(*int32)(unsafe.Add(a, uint32(afc)+uint32(_consts[231])))
	afe = m.G22
	aff = m.Env.PyDict_SetItem(m, lu, afd, afe)
	a = m.M
	if aff < 0 {
		goto L
	}
	ct = m.G1
	BH = 0
	afg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[241])))
	afh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[58])))
	afi = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	afj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[242])))
	lv = Fn2718(m, ct+769984, BH, afg, afh, afi, afj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lv
	if lv == BH {
		goto L
	}
	afk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lv)
	a = m.M
	afl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(afl)+68)) = lw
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
	afm = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	afn = m.G9
	afo = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[243])))
	BM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afm != afn {
		goto kq
	}
	afp = m.Env.PyDict_SetItem(m, ly, BL, BM)
	a = m.M
	BN = afp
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
	afq = m.Env.PyObject_SetItem(m, ly, BL, BM)
	a = m.M
	BN = afq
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
	afr = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[244])))
	afs = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[58])))
	aft = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	afu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[245])))
	lB = Fn2718(m, cu+770000, BQ, afr, afs, aft, afu)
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
	afv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lB)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afw = *(*int32)(unsafe.Add(a, uint32(lD)+4))
	afx = m.G9
	afy = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[246])))
	BS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if afw != afx {
		goto kt
	}
	afz = m.Env.PyDict_SetItem(m, lD, BR, BS)
	a = m.M
	BT = afz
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
	afA = m.Env.PyObject_SetItem(m, lD, BR, BS)
	a = m.M
	BT = afA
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
	afB = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(afB)+uint32(_consts[231])))
	afD = m.G22
	afE = m.Env.PyDict_SetItem(m, lG, afC, afD)
	a = m.M
	if afE < 0 {
		goto M
	}
	cv = m.G1
	BX = 0
	afF = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[247])))
	afG = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[58])))
	afH = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	afI = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[248])))
	lH = Fn2718(m, cv+770016, BX, afF, afG, afH, afI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lH
	if lH == BX {
		goto M
	}
	afJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lH)
	a = m.M
	afK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(afK)+68)) = lI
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
	afL = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	afM = m.G9
	afN = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(afN)+uint32(_consts[249])))
	B2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if afL != afM {
		goto kw
	}
	afO = m.Env.PyDict_SetItem(m, lK, B1, B2)
	a = m.M
	B3 = afO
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
	afP = m.Env.PyObject_SetItem(m, lK, B1, B2)
	a = m.M
	B3 = afP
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
	afQ = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[231])))
	afS = m.G22
	afT = m.Env.PyDict_SetItem(m, lN, afR, afS)
	a = m.M
	if afT < 0 {
		goto N
	}
	cw = m.G1
	B7 = 0
	afU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[250])))
	afV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[58])))
	afW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	afX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[251])))
	lO = Fn2718(m, cw+770032, B7, afU, afV, afW, afX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lO
	if lO == B7 {
		goto N
	}
	afY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lO)
	a = m.M
	afZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(afZ)+68)) = lP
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
	af0 = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	af1 = m.G9
	af2 = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(af2)+uint32(_consts[252])))
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af0 != af1 {
		goto kz
	}
	af3 = m.Env.PyDict_SetItem(m, lR, Cb, Cc)
	a = m.M
	Cd = af3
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
	af4 = m.Env.PyObject_SetItem(m, lR, Cb, Cc)
	a = m.M
	Cd = af4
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
	af5 = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[231])))
	af7 = m.G22
	af8 = m.Env.PyDict_SetItem(m, lU, af6, af7)
	a = m.M
	if af8 < 0 {
		goto O
	}
	cx = m.G1
	Ch = 0
	af9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[253])))
	aga = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[58])))
	agb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[1])))
	agc = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[254])))
	lV = Fn2718(m, cx+770048, Ch, af9, aga, agb, agc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lV
	if lV == Ch {
		goto O
	}
	agd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lV)
	a = m.M
	age = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(age)+68)) = lW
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
	agf = *(*int32)(unsafe.Add(a, uint32(lY)+4))
	agg = m.G9
	agh = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(agh)+uint32(_consts[255])))
	Cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if agf != agg {
		goto kC
	}
	agi = m.Env.PyDict_SetItem(m, lY, Cl, Cm)
	a = m.M
	Cn = agi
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
	agj = m.Env.PyObject_SetItem(m, lY, Cl, Cm)
	a = m.M
	Cn = agj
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
	agk = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(agk)+uint32(_consts[231])))
	agm = m.G22
	agn = m.Env.PyDict_SetItem(m, l2, agl, agm)
	a = m.M
	if agn < 0 {
		goto P
	}
	cy = m.G1
	Cr = 0
	ago = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[256])))
	agp = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[58])))
	agq = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	agr = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[257])))
	l3 = Fn2718(m, cy+770064, Cr, ago, agp, agq, agr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	if l3 == Cr {
		goto P
	}
	ags = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l3)
	a = m.M
	agt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(agt)+68)) = l4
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
	agu = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	agv = m.G9
	agw = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(agw)+uint32(_consts[258])))
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if agu != agv {
		goto kF
	}
	agx = m.Env.PyDict_SetItem(m, l6, Cv, Cw)
	a = m.M
	Cx = agx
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
	agy = m.Env.PyObject_SetItem(m, l6, Cv, Cw)
	a = m.M
	Cx = agy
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
	agz = m.G1
	agA = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[23])))
	cz = Fn2717(m, agA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cz
	l9 = 742
	if cz == eQ {
		dE = l9
		dF = eQ
		dG = k
		goto p
	}
	agB = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(agB)+uint32(_consts[259])))
	agC = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	CB = *(*int32)(unsafe.Add(a, uint32(agC)+72))
	if CB == 0 {
		goto kI
	}
	agD = m.T0[CB].(func(*base.Module, int32, int32) int32)(m, cz, CA)
	a = m.M
	ma = agD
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
	agF = m.G1
	agG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	agH = *(*int32)(unsafe.Add(a, uint32(agF)+uint32(_consts[260])))
	CE = m.Env.PyObject_HasAttrWithError(m, agG, agH)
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
	agI = m.G1
	agJ = *(*int32)(unsafe.Add(a, uint32(agI)+uint32(_consts[231])))
	agK = m.G22
	agL = m.Env.PyDict_SetItem(m, md, agJ, agK)
	a = m.M
	if agL < 0 {
		y = eR
		z = k
		goto e
	}
	cB = m.G1
	CH = 0
	agM = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[261])))
	agN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[58])))
	agO = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	agP = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[262])))
	me = Fn2718(m, cB+770080, CH, agM, agN, agO, agP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = me
	if me == CH {
		y = eR
		z = k
		goto e
	}
	agQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, me)
	a = m.M
	agR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(agR)+68)) = mf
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
	agS = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	agT = m.G9
	agU = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(agU)+uint32(_consts[263])))
	CM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if agS != agT {
		goto kL
	}
	agV = m.Env.PyDict_SetItem(m, mh, CL, CM)
	a = m.M
	CN = agV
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
	agX = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[23])))
	mj = Fn2717(m, agY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mj
	CQ = 747
	if mj == 0 {
		dE = CQ
		dF = cA
		dG = k
		goto p
	}
	agZ = m.G1
	ag0 = *(*int32)(unsafe.Add(a, uint32(agZ)+uint32(_consts[264])))
	CR = m.Env.PyObject_HasAttrWithError(m, mj, ag0)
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
	agE = m.Env.PyObject_GetAttr(m, cz, CA)
	a = m.M
	ma = agE
	goto kJ
kL:
	agW = m.Env.PyObject_SetItem(m, mh, CL, CM)
	a = m.M
	CN = agW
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
	ag1 = m.G1
	ag2 = *(*int32)(unsafe.Add(a, uint32(ag1)+uint32(_consts[231])))
	ag3 = m.G22
	ag4 = m.Env.PyDict_SetItem(m, ml, ag2, ag3)
	a = m.M
	if ag4 < 0 {
		y = eT
		z = k
		goto e
	}
	cC = m.G1
	CV = 0
	ag5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[265])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[58])))
	ag7 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[1])))
	ag8 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[266])))
	mm = Fn2718(m, cC+770096, CV, ag5, ag6, ag7, ag8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mm
	if mm == CV {
		y = eT
		z = k
		goto e
	}
	ag9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mm)
	a = m.M
	aha = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aha)+68)) = mn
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
	ahb = *(*int32)(unsafe.Add(a, uint32(mp)+4))
	ahc = m.G9
	ahd = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[267])))
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ahb != ahc {
		goto kP
	}
	ahe = m.Env.PyDict_SetItem(m, mp, CZ, C0)
	a = m.M
	C1 = ahe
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
	ahg = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[4])))
	ahh = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[223])))
	ahi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahj = m.G8
	mr = Fn2716(m, ahj, ahh, ahg, ahi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mr
	C5 = 618
	if mr == 0 {
		pC = C5
		pD = eS
		pE = k
		goto F
	}
	ahk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mr)
	a = m.M
	eU = 0
	C6 = m.G1
	ahl = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[1])))
	ahm = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[223])))
	ahn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aho = m.Env.PyDict_SetItem(m, ahl, ahm, ahn)
	a = m.M
	if aho < eU {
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
	ahp = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[268])))
	ahq = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[58])))
	ahr = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	ahs = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[269])))
	mu = Fn2718(m, cD+770112, Dc, ahp, ahq, ahr, ahs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mu
	if mu != 0 {
		goto kR
	}
	aD = 761
	aE = C9
	goto k
kP:
	ahf = m.Env.PyObject_SetItem(m, mp, CZ, C0)
	a = m.M
	C1 = ahf
	goto kQ
kR:
	aht = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mu)
	a = m.M
	ahu = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mv = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(Dd)+64)) = mv
	De = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < De {
		Df = Dd
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = De + 1
	ahv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Df = ahv
kS:
	Dg = 0
	Dh = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[1])))
	ahx = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[268])))
	ahy = m.Env.PyDict_SetItem(m, ahw, ahx, Df)
	a = m.M
	if !(Dg <= ahy) {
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
	ahz = m.G1
	ahA = *(*int32)(unsafe.Add(a, uint32(ahz)+uint32(_consts[53])))
	my = Fn2717(m, ahA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = my
	if my == mx {
		NL = mx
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
		NO = mA
		NP = Dl
		NQ = mz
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
	ahB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dp = ahB
kT:
	Dq = Fn2713(m, Dp)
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
	ahC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mF = Fn2714(m, ahC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	if mF == mE {
		NL = mE
		goto be
	}
	mG = m.G1
	mH = 1
	eW = 820
	ahD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Dt = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[55])))
	ahE = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[58])))
	ahF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[271])))
	c = Fn2715(m, mF, ahD, Dt, Dt, ahE, ahF)
	a = m.M
	if c == 0 {
		B = eW
		C = mH
		goto f
	}
	ahG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ahG == mI {
		eX = mI
		goto eE
	}
	Du = 0
	ahH = m.G1
	ahI = m.Env.PyDict_SetItemString(m, c, ahH+95045, mI)
	a = m.M
	if Du <= ahI {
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
	ahK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahL = m.G9
	Dx = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[272])))
	Dz = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[42])))
	if ahK != ahL {
		goto kV
	}
	ahM = m.Env.PyDict_SetItem(m, c, Dz, Dy)
	a = m.M
	DA = ahM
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
	ahJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eX = ahJ
	goto eE
kV:
	ahN = m.Env.PyObject_SetItem(m, c, Dz, Dy)
	a = m.M
	DA = ahN
	goto kW
kX:
	j = 1
	cE = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[273])))
	ahP = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[58])))
	ahQ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	ahR = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[274])))
	mK = Fn2718(m, cE+770128, j, ahO, ahP, ahQ, ahR)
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
	ahS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mK)
	a = m.M
	DB = 0
	ahT = m.G1
	ahU = *(*int32)(unsafe.Add(a, uint32(ahT)+uint32(_consts[81])))
	ahV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ahW = Fn2719(m, c, ahU, ahV)
	a = m.M
	if !(DB <= ahW) {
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
	ahX = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[275])))
	ahY = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[58])))
	ahZ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	ah0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[276])))
	bb = Fn2718(m, cF+770144, eY, ahX, ahY, ahZ, ah0)
	a = m.M
	if bb == eY {
		pq = eY
		goto Q
	}
	ah1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mM
	ah2 = m.G1
	ah3 = *(*int32)(unsafe.Add(a, uint32(ah2)+uint32(_consts[106])))
	DE = Fn2720(m, ah3, b+68, -2147483647, mM)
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
	ah4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eZ = ah4
kY:
	if eZ == 0 {
		pq = mM
		goto Q
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah6 = m.G9
	ah7 = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(ah7)+uint32(_consts[277])))
	if ah5 != ah6 {
		goto k0
	}
	ah8 = m.Env.PyDict_SetItem(m, c, DH, eZ)
	a = m.M
	DI = ah8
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
	aia = m.G1
	aib = *(*int32)(unsafe.Add(a, uint32(aia)+uint32(_consts[231])))
	aic = m.G22
	aid = m.Env.PyDict_SetItem(m, mP, aib, aic)
	a = m.M
	if aid < DM {
		pp = DM
		goto R
	}
	mQ = 0
	cG = m.G1
	aie = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[278])))
	aif = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[58])))
	aig = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[1])))
	aih = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[279])))
	U = Fn2718(m, cG+770160, mQ, aie, aif, aig, aih)
	a = m.M
	if U == mQ {
		pp = mQ
		goto R
	}
	aii = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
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
	aij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aik = m.G9
	ail = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(ail)+uint32(_consts[37])))
	if aij != aik {
		goto k2
	}
	aim = m.Env.PyDict_SetItem(m, c, DQ, U)
	a = m.M
	DR = aim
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
	ah9 = m.Env.PyObject_SetItem(m, c, DH, eZ)
	a = m.M
	DI = ah9
	goto k1
k2:
	ain = m.Env.PyObject_SetItem(m, c, DQ, U)
	a = m.M
	DR = ain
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
	aio = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[280])))
	aip = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[58])))
	aiq = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	air = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[281])))
	an = Fn2718(m, cH+770176, DU, aio, aip, aiq, air)
	a = m.M
	if an == 0 {
		e = c
		f = 855
		g = 0
		h = DU
		i = j
		goto a
	}
	ais = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	ait = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiu = m.G9
	aiv = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(aiv)+uint32(_consts[282])))
	if ait != aiu {
		goto k5
	}
	aiw = m.Env.PyDict_SetItem(m, c, DV, an)
	a = m.M
	DW = aiw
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
	aix = m.Env.PyObject_SetItem(m, c, DV, an)
	a = m.M
	DW = aix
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
	aiy = m.G1
	aiz = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[231])))
	aiA = m.G22
	aiB = m.Env.PyDict_SetItem(m, V, aiz, aiA)
	a = m.M
	if aiB < 0 {
		po = V
		goto S
	}
	cI = m.G1
	D0 = 0
	aiC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[283])))
	aiD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[58])))
	aiE = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	aiF = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[284])))
	mT = Fn2718(m, cI+770192, D0, aiC, aiD, aiE, aiF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mT
	if mT == D0 {
		po = V
		goto S
	}
	aiG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mT)
	a = m.M
	aiH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aiH)+68)) = V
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
	aiI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiJ = m.G9
	aiK = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[237])))
	D2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aiI != aiJ {
		goto k8
	}
	aiL = m.Env.PyDict_SetItem(m, c, D1, D2)
	a = m.M
	D3 = aiL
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
	aiN = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(aiN)+uint32(_consts[231])))
	aiP = m.G22
	aiQ = m.Env.PyDict_SetItem(m, mW, aiO, aiP)
	a = m.M
	if aiQ < D7 {
		pn = D7
		goto T
	}
	mX = 0
	cK = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[285])))
	aiS = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[58])))
	aiT = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[1])))
	aiU = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[286])))
	W = Fn2718(m, cK+770208, mX, aiR, aiS, aiT, aiU)
	a = m.M
	if W == mX {
		pn = mX
		goto T
	}
	aiV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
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
	aiW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aiX = m.G9
	aiY = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(aiY)+uint32(_consts[240])))
	if aiW != aiX {
		goto la
	}
	aiZ = m.Env.PyDict_SetItem(m, c, Eb, W)
	a = m.M
	Ec = aiZ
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
	aiM = m.Env.PyObject_SetItem(m, c, D1, D2)
	a = m.M
	D3 = aiM
	goto k9
la:
	ai0 = m.Env.PyObject_SetItem(m, c, Eb, W)
	a = m.M
	Ec = ai0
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
	ai1 = m.G1
	ai2 = *(*int32)(unsafe.Add(a, uint32(ai1)+uint32(_consts[231])))
	ai3 = m.G22
	ai4 = m.Env.PyDict_SetItem(m, X, ai2, ai3)
	a = m.M
	if ai4 < 0 {
		pm = X
		goto U
	}
	cL = m.G1
	Eg = 0
	ai5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[287])))
	ai6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[58])))
	ai7 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	ai8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[288])))
	m0 = Fn2718(m, cL+770224, Eg, ai5, ai6, ai7, ai8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m0
	if m0 == Eg {
		pm = X
		goto U
	}
	ai9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m0)
	a = m.M
	aja = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aja)+68)) = X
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
	ajb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajc = m.G9
	ajd = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[243])))
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajb != ajc {
		goto ld
	}
	aje = m.Env.PyDict_SetItem(m, c, Eh, Ei)
	a = m.M
	Ej = aje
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
	ajg = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[289])))
	ajh = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[58])))
	aji = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[1])))
	ajj = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[290])))
	m2 = Fn2718(m, cN+770240, e0, ajg, ajh, aji, ajj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m2
	if m2 == e0 {
		NK = e0
		goto bf
	}
	ajk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m2)
	a = m.M
	ajl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajm = m.G9
	ajn = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(ajn)+uint32(_consts[291])))
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajl != ajm {
		goto lf
	}
	ajo = m.Env.PyDict_SetItem(m, c, En, Eo)
	a = m.M
	Ep = ajo
lg:
	Eq = 0
	if Ep < Eq {
		NK = Eq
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
	ajq = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[292])))
	ajr = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[58])))
	ajs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	ajt = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[293])))
	m4 = Fn2718(m, cO+770256, e1, ajq, ajr, ajs, ajt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m4
	if m4 == e1 {
		NJ = e1
		goto bg
	}
	aju = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m4)
	a = m.M
	ajv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajw = m.G9
	ajx = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(ajx)+uint32(_consts[246])))
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajv != ajw {
		goto lh
	}
	ajy = m.Env.PyDict_SetItem(m, c, Et, Eu)
	a = m.M
	Ev = ajy
li:
	Ew = 0
	if Ev < Ew {
		NJ = Ew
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
	ajA = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[294])))
	ajB = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[58])))
	ajC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	ajD = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[295])))
	m6 = Fn2718(m, cP+770272, e2, ajA, ajB, ajC, ajD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m6
	if m6 == e2 {
		NI = e2
		goto bh
	}
	ajE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m6)
	a = m.M
	ajF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajG = m.G9
	ajH = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[296])))
	EA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajF != ajG {
		goto lj
	}
	ajI = m.Env.PyDict_SetItem(m, c, Ez, EA)
	a = m.M
	EB = ajI
lk:
	EC = 0
	if EB < EC {
		NI = EC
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
	ajK = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[297])))
	ajL = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[58])))
	ajM = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	ajN = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[298])))
	m8 = Fn2718(m, cQ+770288, e3, ajK, ajL, ajM, ajN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m8
	if m8 == e3 {
		NH = e3
		goto bi
	}
	ajO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m8)
	a = m.M
	ajP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ajQ = m.G9
	ajR = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[299])))
	EG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajP != ajQ {
		goto ll
	}
	ajS = m.Env.PyDict_SetItem(m, c, EF, EG)
	a = m.M
	EH = ajS
lm:
	EI = 0
	if EH < EI {
		NH = EI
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
	ajU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[300])))
	ajV = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[58])))
	ajW = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	ajX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[301])))
	na = Fn2718(m, cR+770304, e4, ajU, ajV, ajW, ajX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = na
	if na == e4 {
		NG = e4
		goto bj
	}
	ajY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, na)
	a = m.M
	ajZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj0 = m.G9
	aj1 = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(aj1)+uint32(_consts[302])))
	EM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ajZ != aj0 {
		goto ln
	}
	aj2 = m.Env.PyDict_SetItem(m, c, EL, EM)
	a = m.M
	EN = aj2
lo:
	EO = 0
	if EN < EO {
		NG = EO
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
	aj4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[303])))
	aj5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[58])))
	aj6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	aj7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[304])))
	nc = Fn2718(m, cS+770320, e5, aj4, aj5, aj6, aj7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nc
	if nc == e5 {
		NF = e5
		goto bk
	}
	aj8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nc)
	a = m.M
	aj9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aka = m.G9
	akb = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[305])))
	ES = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj9 != aka {
		goto lp
	}
	akc = m.Env.PyDict_SetItem(m, c, ER, ES)
	a = m.M
	ET = akc
lq:
	EU = 0
	if ET < EU {
		NF = EU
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
	ake = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[306])))
	akf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[58])))
	akg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	akh = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[307])))
	ne = Fn2718(m, cT+770336, e6, ake, akf, akg, akh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ne
	if ne == e6 {
		NE = e6
		goto bl
	}
	aki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ne)
	a = m.M
	akj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	akk = m.G9
	akl = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[308])))
	EY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if akj != akk {
		goto lr
	}
	akm = m.Env.PyDict_SetItem(m, c, EX, EY)
	a = m.M
	EZ = akm
ls:
	E0 = 0
	if EZ < E0 {
		NE = E0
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
	ako = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[309])))
	akp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[58])))
	akq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	akr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[310])))
	ng = Fn2718(m, cU+770352, e7, ako, akp, akq, akr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	if ng == e7 {
		ND = e7
		goto bm
	}
	aks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ng)
	a = m.M
	akt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aku = m.G9
	akv = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(akv)+uint32(_consts[311])))
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if akt != aku {
		goto lt
	}
	akw = m.Env.PyDict_SetItem(m, c, E3, E4)
	a = m.M
	E5 = akw
lu:
	E6 = 0
	if E5 < E6 {
		ND = E6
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
	aky = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[312])))
	akz = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[58])))
	akA = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	akB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[313])))
	ni = Fn2718(m, cV+770368, e8, aky, akz, akA, akB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ni
	if ni == e8 {
		NC = e8
		goto bn
	}
	akC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ni)
	a = m.M
	akD = m.G1
	akE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nj = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(akE)+64)) = nj
	E9 = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < E9 {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(nj))) = E9 + 1
lv:
	akF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	akG = m.G9
	akH = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(akH)+uint32(_consts[315])))
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if akF != akG {
		goto lw
	}
	akI = m.Env.PyDict_SetItem(m, c, Fa, Fb)
	a = m.M
	Fc = akI
lx:
	Fd = 0
	if Fc < Fd {
		NC = Fd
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
	akK = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[316])))
	akL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[58])))
	akM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	akN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[317])))
	nl = Fn2718(m, cW+770384, e9, akK, akL, akM, akN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nl
	if nl == e9 {
		NB = e9
		goto bo
	}
	akO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nl)
	a = m.M
	akP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	akQ = m.G9
	akR = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(akR)+uint32(_consts[318])))
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if akP != akQ {
		goto ly
	}
	akS = m.Env.PyDict_SetItem(m, c, Fg, Fh)
	a = m.M
	Fi = akS
lz:
	Fj = 0
	if Fi < Fj {
		NB = Fj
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
	akU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[319])))
	akV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[58])))
	akW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	akX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[320])))
	nn = Fn2718(m, cX+770400, fa, akU, akV, akW, akX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nn
	if nn == fa {
		NA = fa
		goto bp
	}
	akY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nn)
	a = m.M
	akZ = m.G1
	ak0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	no = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(ak0)+64)) = no
	Fm = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < Fm {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(no))) = Fm + 1
lA:
	ak1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak2 = m.G9
	ak3 = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(ak3)+uint32(_consts[322])))
	Fo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak1 != ak2 {
		goto lB
	}
	ak4 = m.Env.PyDict_SetItem(m, c, Fn, Fo)
	a = m.M
	Fp = ak4
lC:
	Fq = 0
	if Fp < Fq {
		NA = Fq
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
	ak6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[323])))
	ak7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[58])))
	ak8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	ak9 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[324])))
	nq = Fn2718(m, cY+770416, fb, ak6, ak7, ak8, ak9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nq
	if nq == fb {
		Nz = fb
		goto bq
	}
	ala = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nq)
	a = m.M
	alb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alc = m.G9
	ald = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(ald)+uint32(_consts[325])))
	Fu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if alb != alc {
		goto lD
	}
	ale = m.Env.PyDict_SetItem(m, c, Ft, Fu)
	a = m.M
	Fv = ale
lE:
	Fw = 0
	if Fv < Fw {
		Nz = Fw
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
	alg = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[326])))
	alh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[58])))
	ali = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	alj = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[327])))
	ns = Fn2718(m, cZ+770432, fc, alg, alh, ali, alj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ns
	if ns == fc {
		Ny = fc
		goto br
	}
	alk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ns)
	a = m.M
	all = m.G1
	alm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nt = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(alm)+64)) = nt
	Fz = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < Fz {
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = Fz + 1
lF:
	aln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alo = m.G9
	alp = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[328])))
	FB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aln != alo {
		goto lG
	}
	alq = m.Env.PyDict_SetItem(m, c, FA, FB)
	a = m.M
	FC = alq
lH:
	FD = 0
	if FC < FD {
		Ny = FD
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
	als = m.G1
	alt = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[22])))
	ao = Fn2717(m, alt)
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
	ajf = m.Env.PyObject_SetItem(m, c, Eh, Ei)
	a = m.M
	Ej = ajf
	goto le
lf:
	ajp = m.Env.PyObject_SetItem(m, c, En, Eo)
	a = m.M
	Ep = ajp
	goto lg
lh:
	ajz = m.Env.PyObject_SetItem(m, c, Et, Eu)
	a = m.M
	Ev = ajz
	goto li
lj:
	ajJ = m.Env.PyObject_SetItem(m, c, Ez, EA)
	a = m.M
	EB = ajJ
	goto lk
ll:
	ajT = m.Env.PyObject_SetItem(m, c, EF, EG)
	a = m.M
	EH = ajT
	goto lm
ln:
	aj3 = m.Env.PyObject_SetItem(m, c, EL, EM)
	a = m.M
	EN = aj3
	goto lo
lp:
	akd = m.Env.PyObject_SetItem(m, c, ER, ES)
	a = m.M
	ET = akd
	goto lq
lr:
	akn = m.Env.PyObject_SetItem(m, c, EX, EY)
	a = m.M
	EZ = akn
	goto ls
lt:
	akx = m.Env.PyObject_SetItem(m, c, E3, E4)
	a = m.M
	E5 = akx
	goto lu
lw:
	akJ = m.Env.PyObject_SetItem(m, c, Fa, Fb)
	a = m.M
	Fc = akJ
	goto lx
ly:
	akT = m.Env.PyObject_SetItem(m, c, Fg, Fh)
	a = m.M
	Fi = akT
	goto lz
lB:
	ak5 = m.Env.PyObject_SetItem(m, c, Fn, Fo)
	a = m.M
	Fp = ak5
	goto lC
lD:
	alf = m.Env.PyObject_SetItem(m, c, Ft, Fu)
	a = m.M
	Fv = alf
	goto lE
lG:
	alr = m.Env.PyObject_SetItem(m, c, FA, FB)
	a = m.M
	FC = alr
	goto lH
lI:
	alu = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(alu)+uint32(_consts[329])))
	alv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	FH = *(*int32)(unsafe.Add(a, uint32(alv)+72))
	if FH == 0 {
		goto lJ
	}
	alw = m.T0[FH].(func(*base.Module, int32, int32) int32)(m, ao, FG)
	a = m.M
	bc = alw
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
	alx = m.Env.PyObject_GetAttr(m, ao, FG)
	a = m.M
	bc = alx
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
	aly = m.G1
	alz = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = alz
	FL = Fn2720(m, bc, b+68, -2147483647, FK)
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
	alA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fd = alA
lM:
	if fd == 0 {
		goto bs
	}
	alB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alC = m.G9
	alD = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[331])))
	if alB != alC {
		goto lO
	}
	alE = m.Env.PyDict_SetItem(m, c, FO, fd)
	a = m.M
	FP = alE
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
	alG = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(alG)+uint32(_consts[22])))
	ap = Fn2717(m, alH)
	a = m.M
	if ap == FS {
		goto V
	}
	alI = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[329])))
	alJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	FU = *(*int32)(unsafe.Add(a, uint32(alJ)+72))
	if FU == 0 {
		goto lQ
	}
	alK = m.T0[FU].(func(*base.Module, int32, int32) int32)(m, ap, FT)
	a = m.M
	bd = alK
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
	alF = m.Env.PyObject_SetItem(m, c, FO, fd)
	a = m.M
	FP = alF
	goto lP
lQ:
	alL = m.Env.PyObject_GetAttr(m, ap, FT)
	a = m.M
	bd = alL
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
	alM = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = alN
	FY = Fn2720(m, bd, b+68, -2147483647, FX)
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
	alO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fe = alO
lT:
	if fe == 0 {
		goto V
	}
	alP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alQ = m.G9
	alR = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[333])))
	if alP != alQ {
		goto lV
	}
	alS = m.Env.PyDict_SetItem(m, c, F1, fe)
	a = m.M
	F2 = alS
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
	alU = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[334])))
	alV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[58])))
	alW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	alX = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[335])))
	nz = Fn2718(m, c0+770448, ny, alU, alV, alW, alX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nz
	if nz == ny {
		goto bt
	}
	alY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nz)
	a = m.M
	alZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al0 = m.G9
	al1 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[336])))
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if alZ != al0 {
		goto lX
	}
	al2 = m.Env.PyDict_SetItem(m, c, F5, F6)
	a = m.M
	F7 = al2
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
	al4 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[337])))
	al5 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[58])))
	al6 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	al7 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[338])))
	nC = Fn2718(m, c1+770464, nB, al4, al5, al6, al7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nC
	if nC == nB {
		goto bu
	}
	al8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nC)
	a = m.M
	al9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ama = m.G9
	amb = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[339])))
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al9 != ama {
		goto lZ
	}
	amc = m.Env.PyDict_SetItem(m, c, Ga, Gb)
	a = m.M
	Gc = amc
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
	ame = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[340])))
	amf = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[58])))
	amg = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	amh = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[341])))
	nF = Fn2718(m, c2+770480, nE, ame, amf, amg, amh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nF
	if nF == nE {
		goto bv
	}
	ami = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nF)
	a = m.M
	amj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amk = m.G9
	aml = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[342])))
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if amj != amk {
		goto l1
	}
	amm = m.Env.PyDict_SetItem(m, c, Gf, Gg)
	a = m.M
	Gh = amm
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
	amo = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[210])))
	amq = m.G5
	amr = m.Env.PyDict_SetItem(m, nH, amp, amq)
	a = m.M
	if amr < 0 {
		goto s
	}
	ams = m.G1
	amt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amu = *(*int32)(unsafe.Add(a, uint32(ams)+uint32(_consts[343])))
	amv = m.G21
	amw = m.Env.PyDict_SetItem(m, amt, amu, amv)
	a = m.M
	if amw < 0 {
		goto s
	}
	c3 = m.G1
	Gl = 0
	amx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[344])))
	amy = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[58])))
	amz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	amA = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[345])))
	Y = Fn2718(m, c3+770496, Gl, amx, amy, amz, amA)
	a = m.M
	if Y == Gl {
		goto s
	}
	amB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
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
	amC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amD = m.G9
	amE = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(amE)+uint32(_consts[45])))
	if amC != amD {
		goto l3
	}
	amF = m.Env.PyDict_SetItem(m, c, Gp, Y)
	a = m.M
	Gq = amF
l4:
	if 0 <= Gq {
		goto l5
	}
	Ns = Y
	goto bw
lV:
	alT = m.Env.PyObject_SetItem(m, c, F1, fe)
	a = m.M
	F2 = alT
	goto lW
lX:
	al3 = m.Env.PyObject_SetItem(m, c, F5, F6)
	a = m.M
	F7 = al3
	goto lY
lZ:
	amd = m.Env.PyObject_SetItem(m, c, Ga, Gb)
	a = m.M
	Gc = amd
	goto l0
l1:
	amn = m.Env.PyObject_SetItem(m, c, Gf, Gg)
	a = m.M
	Gh = amn
	goto l2
l3:
	amG = m.Env.PyObject_SetItem(m, c, Gp, Y)
	a = m.M
	Gq = amG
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
	amH = m.G1
	amI = *(*int32)(unsafe.Add(a, uint32(amH)+uint32(_consts[210])))
	amJ = m.G5
	amK = m.Env.PyDict_SetItem(m, Z, amI, amJ)
	a = m.M
	if amK < 0 {
		goto W
	}
	amL = m.G1
	amM = *(*int32)(unsafe.Add(a, uint32(amL)+uint32(_consts[343])))
	amN = m.G21
	amO = m.Env.PyDict_SetItem(m, Z, amM, amN)
	a = m.M
	if amO < 0 {
		goto W
	}
	c4 = m.G1
	Gu = 0
	amP = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[346])))
	amQ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[58])))
	amR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	amS = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[347])))
	nK = Fn2718(m, c4+770512, Gu, amP, amQ, amR, amS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nK
	if nK == Gu {
		goto W
	}
	amT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nK)
	a = m.M
	amU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(amU)+68)) = Z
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
	amV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amW = m.G9
	amX = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[348])))
	Gw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if amV != amW {
		goto l6
	}
	amY = m.Env.PyDict_SetItem(m, c, Gv, Gw)
	a = m.M
	Gx = amY
l7:
	if 0 <= Gx {
		goto l8
	}
	Nr = 0
	goto bx
l6:
	amZ = m.Env.PyObject_SetItem(m, c, Gv, Gw)
	a = m.M
	Gx = amZ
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
	am0 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[349])))
	am1 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[58])))
	am2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	am3 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[350])))
	nN = Fn2718(m, c6+770528, nM, am0, am1, am2, am3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nN
	if nN == nM {
		goto by
	}
	am4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nN)
	a = m.M
	am5 = m.G1
	am6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nO = *(*int32)(unsafe.Add(a, uint32(am5)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(am6)+64)) = nO
	GA = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < GA {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(nO))) = GA + 1
l9:
	am7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am8 = m.G9
	am9 = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[352])))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am7 != am8 {
		goto ma
	}
	ana = m.Env.PyDict_SetItem(m, c, GB, GC)
	a = m.M
	GD = ana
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
	anc = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[353])))
	and = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[58])))
	ane = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	anf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[354])))
	nR = Fn2718(m, c7+770544, nQ, anc, and, ane, anf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	if nR == nQ {
		goto bz
	}
	ang = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nR)
	a = m.M
	anh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ani = m.G9
	anj = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(anj)+uint32(_consts[355])))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if anh != ani {
		goto mc
	}
	ank = m.Env.PyDict_SetItem(m, c, GG, GH)
	a = m.M
	GI = ank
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
	anm = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[356])))
	ann = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[58])))
	ano = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	anp = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[357])))
	nT = Fn2718(m, c8+770560, 2, anm, ann, ano, anp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nT
	if nT == GL {
		goto bB
	}
	anq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nT)
	a = m.M
	anr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aS = Fn2721(m, anr)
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
	ans = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ant = m.G9
	anu = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(anu)+uint32(_consts[358])))
	if ans != ant {
		goto me
	}
	anv = m.Env.PyDict_SetItem(m, c, GO, aS)
	a = m.M
	GP = anv
mf:
	if 0 <= GP {
		goto mg
	}
	No = aS
	goto bA
ma:
	anb = m.Env.PyObject_SetItem(m, c, GB, GC)
	a = m.M
	GD = anb
	goto mb
mc:
	anl = m.Env.PyObject_SetItem(m, c, GG, GH)
	a = m.M
	GI = anl
	goto md
me:
	anw = m.Env.PyObject_SetItem(m, c, GO, aS)
	a = m.M
	GP = anw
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
	anx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[359])))
	anz = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[58])))
	anA = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	anB = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[360])))
	aa = Fn2718(m, c9+770576, 0, anx, anz, anA, anB)
	a = m.M
	if aa == 0 {
		Nn = 0
		goto bC
	}
	anC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	anD = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(anD)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = nV
	GS = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < GS {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(nV))) = GS + 1
mh:
	anE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anF = m.G9
	anG = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(anG)+uint32(_consts[362])))
	if anE != anF {
		goto mi
	}
	anH = m.Env.PyDict_SetItem(m, c, GT, aa)
	a = m.M
	GU = anH
mj:
	if 0 <= GU {
		goto mk
	}
	Nn = aa
	goto bC
mi:
	anI = m.Env.PyObject_SetItem(m, c, GT, aa)
	a = m.M
	GU = anI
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
	anJ = m.G1
	anK = *(*int32)(unsafe.Add(a, uint32(anJ)+uint32(_consts[46])))
	Q = Fn2717(m, anK)
	a = m.M
	if Q == 0 {
		Nm = 0
		goto bD
	}
	anL = m.G22
	if Q == anL {
		goto fe
	}
	anM = m.G21
	if Q == anM {
		goto fe
	}
	anN = m.G5
	if Q != anN {
		goto ml
	}
fe:
	anO = m.G22
	GY = base.B2i32(Q == anO)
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
	anP = m.G1
	anQ = *(*int32)(unsafe.Add(a, uint32(anP)+uint32(_consts[231])))
	anR = m.G22
	anS = m.Env.PyDict_SetItem(m, J, anQ, anR)
	a = m.M
	if anS < 0 {
		goto bG
	}
	da = m.G1
	G4 = 0
	anT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[363])))
	anU = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[58])))
	anV = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	anW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[364])))
	nW = Fn2718(m, da+770592, G4, anT, anU, anV, anW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nW
	if nW == G4 {
		goto bG
	}
	anX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nW)
	a = m.M
	anY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(anY)+68)) = J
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
	anZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an0 = m.G9
	an1 = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[365])))
	Hb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if anZ != an0 {
		goto mo
	}
	an2 = m.Env.PyDict_SetItem(m, c, Ha, Hb)
	a = m.M
	Hc = an2
mp:
	if Hc < 0 {
		goto bF
	}
	nX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hd = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < Hd {
		goto fg
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = He
	if He != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
aw:
	aoi = m.G1
	aoj = *(*int32)(unsafe.Add(a, uint32(aoi)+uint32(_consts[47])))
	R = Fn2717(m, aoj)
	a = m.M
	if R != 0 {
		goto mq
	}
	Nj = 0
	goto bI
ml:
	GX = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if 0 <= GX {
		GY = GX
		goto mm
	}
	Nm = Q
	goto bD
mn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		goto X
	}
	an4 = m.G1
	an5 = *(*int32)(unsafe.Add(a, uint32(an4)+uint32(_consts[231])))
	an6 = m.G22
	an7 = m.Env.PyDict_SetItem(m, J, an5, an6)
	a = m.M
	if an7 < 0 {
		goto X
	}
	dc = m.G1
	Hf = 0
	an8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[363])))
	an9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58])))
	aoa = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	aob = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[366])))
	ab = Fn2718(m, dc+770608, Hf, an8, an9, aoa, aob)
	a = m.M
	if ab == Hf {
		goto X
	}
	aoc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = nY
	Hg = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < Hg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(nY))) = Hg + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hh = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < Hh {
		goto ax
	}
	Hi = Hh + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = Hi
	if Hi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aod = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoe = m.G9
	aof = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(aof)+uint32(_consts[365])))
	if aod != aoe {
		goto mr
	}
	aog = m.Env.PyDict_SetItem(m, c, Hj, ab)
	a = m.M
	Hk = aog
ms:
	if 0 <= Hk {
		goto mt
	}
	Nk = ab
	goto bH
mo:
	an3 = m.Env.PyObject_SetItem(m, c, Ha, Hb)
	a = m.M
	Hc = an3
	goto mp
mr:
	aoh = m.Env.PyObject_SetItem(m, c, Hj, ab)
	a = m.M
	Hk = aoh
	goto ms
mt:
	Hl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < Hl {
		goto aw
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Hm
	if Hm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto aw
mq:
	aok = m.G22
	if R == aok {
		goto fh
	}
	aol = m.G21
	if R == aol {
		goto fh
	}
	aom = m.G5
	if R != aom {
		goto mu
	}
fh:
	aon = m.G22
	Ho = base.B2i32(R == aon)
mv:
	Hp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Hp {
		goto fi
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Hq
	if Hq != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
fi:
	K = m.Env.PyDict_New(m)
	a = m.M
	if Ho == 0 {
		goto mw
	}
	if K != 0 {
		goto mx
	}
	Ni = 0
	goto bJ
mu:
	Hn = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= Hn {
		Ho = Hn
		goto mv
	}
	Nj = R
	goto bI
t:
	aoR = m.G1
	aoS = *(*int32)(unsafe.Add(a, uint32(aoR)+uint32(_consts[23])))
	be = Fn2717(m, aoS)
	a = m.M
	if be != 0 {
		goto my
	}
	Ng = 0
	goto bM
mw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	if K == 0 {
		goto Y
	}
	aoD = m.G1
	aoE = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[231])))
	aoF = m.G22
	aoG = m.Env.PyDict_SetItem(m, K, aoE, aoF)
	a = m.M
	if aoG < 0 {
		goto Y
	}
	df = m.G1
	Hy = 0
	aoH = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[367])))
	aoI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[58])))
	aoJ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	aoK = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[368])))
	ac = Fn2718(m, df+770640, Hy, aoH, aoI, aoJ, aoK)
	a = m.M
	if ac == Hy {
		goto Y
	}
	aoL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ac)+68)) = n2
	Hz = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < Hz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n2))) = Hz + 1
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HA = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < HA {
		goto ay
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = HB
	if HB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aoM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoN = m.G9
	aoO = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(aoO)+uint32(_consts[369])))
	if aoM != aoN {
		goto mz
	}
	aoP = m.Env.PyDict_SetItem(m, c, HC, ac)
	a = m.M
	HD = aoP
mA:
	if 0 <= HD {
		goto mB
	}
	Nh = ac
	goto bL
mx:
	aoo = m.G1
	aop = *(*int32)(unsafe.Add(a, uint32(aoo)+uint32(_consts[231])))
	aoq = m.G22
	aor = m.Env.PyDict_SetItem(m, K, aop, aoq)
	a = m.M
	if aor < 0 {
		goto bK
	}
	dd = m.G1
	Hr = 0
	aos = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[367])))
	aot = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[58])))
	aou = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	aov = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[370])))
	n0 = Fn2718(m, dd+770624, Hr, aos, aot, aou, aov)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n0
	if n0 == Hr {
		goto bK
	}
	aow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n0)
	a = m.M
	aox = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aox)+68)) = K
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
	aoy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoz = m.G9
	aoA = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[369])))
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aoy != aoz {
		goto mC
	}
	aoB = m.Env.PyDict_SetItem(m, c, Hs, Ht)
	a = m.M
	Hu = aoB
mD:
	if 0 <= Hu {
		goto mE
	}
	Hv = 0
	e = c
	f = 1155
	g = Hv
	h = Hv
	i = j
	goto a
mC:
	aoC = m.Env.PyObject_SetItem(m, c, Hs, Ht)
	a = m.M
	Hu = aoC
	goto mD
mE:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hw = *(*int32)(unsafe.Add(a, uint32(n1)))
	if 1073741823 < Hw {
		goto fj
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(n1))) = Hx
	if Hx != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, n1)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto t
mz:
	aoQ = m.Env.PyObject_SetItem(m, c, HC, ac)
	a = m.M
	HD = aoQ
	goto mA
mB:
	HE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < HE {
		goto t
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = HF
	if HF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto t
my:
	aoT = m.G1
	aoU = *(*int32)(unsafe.Add(a, uint32(aoT)+uint32(_consts[371])))
	HG = m.Env.PyObject_HasAttrWithError(m, be, aoU)
	a = m.M
	if HG == -1 {
		Ng = be
		goto bM
	}
	HH = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < HH {
		goto fk
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = HI
	if HI != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
fk:
	n4 = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	HK = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[58])))
	HL = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[372])))
	if HG == 0 {
		goto mF
	}
	HM = m.G1
	aoV = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[373])))
	aq = Fn2718(m, HM+770656, 0, HL, HK, HJ, aoV)
	a = m.M
	if aq != 0 {
		goto mG
	}
	Nf = 0
	goto bN
q:
	dg = m.G1
	ao9 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[374])))
	apa = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[58])))
	apb = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	apc = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[375])))
	ad = Fn2718(m, dg+770688, 0, ao9, apa, apb, apc)
	a = m.M
	if ad != 0 {
		goto mH
	}
	Nd = 0
	goto bP
fl:
	m.Env.X_Py_Dealloc(m, HW)
	a = m.M
	goto q
mF:
	HR = m.G1
	ao2 = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[376])))
	ar = Fn2718(m, HR+770672, 0, HL, HK, HJ, ao2)
	a = m.M
	if ar != 0 {
		goto mI
	}
	Ne = 0
	goto bO
mG:
	aoW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	aoX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoY = m.G9
	aoZ = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(aoZ)+uint32(_consts[371])))
	if aoX != aoY {
		goto mJ
	}
	ao0 = m.Env.PyDict_SetItem(m, c, HN, aq)
	a = m.M
	HO = ao0
mK:
	if 0 <= HO {
		goto mL
	}
	Nf = aq
	goto bN
mJ:
	ao1 = m.Env.PyObject_SetItem(m, c, HN, aq)
	a = m.M
	HO = ao1
	goto mK
mL:
	HP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < HP {
		goto q
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = HQ
	if HQ == 0 {
		HW = aq
		goto fl
	}
	goto q
mI:
	ao3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	ao4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao5 = m.G9
	ao6 = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[371])))
	if ao4 != ao5 {
		goto mM
	}
	ao7 = m.Env.PyDict_SetItem(m, c, HS, ar)
	a = m.M
	HT = ao7
mN:
	if 0 <= HT {
		goto mO
	}
	Ne = ar
	goto bO
mM:
	ao8 = m.Env.PyObject_SetItem(m, c, HS, ar)
	a = m.M
	HT = ao8
	goto mN
mO:
	HU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < HU {
		goto q
	}
	HV = HU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = HV
	if HV != 0 {
		goto q
	}
	HW = ar
	goto fl
mH:
	apd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	ape = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = n5
	HX = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < HX {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(n5))) = HX + 1
mP:
	apf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apg = m.G9
	aph = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(aph)+uint32(_consts[378])))
	if apf != apg {
		goto mQ
	}
	api = m.Env.PyDict_SetItem(m, c, HY, ad)
	a = m.M
	HZ = api
mR:
	if 0 <= HZ {
		goto mS
	}
	Nd = ad
	goto bP
mQ:
	apj = m.Env.PyObject_SetItem(m, c, HY, ad)
	a = m.M
	HZ = apj
	goto mR
mS:
	H0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < H0 {
		goto fm
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = H1
	if H1 != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
fm:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		H2 = 0
		e = c
		f = 1205
		g = H2
		h = H2
		i = j
		goto a
	}
	apk = m.G1
	apl = *(*int32)(unsafe.Add(a, uint32(apk)+uint32(_consts[379])))
	apm = m.G5
	apn = m.Env.PyDict_SetItem(m, as, apl, apm)
	a = m.M
	if apn < 0 {
		goto bR
	}
	dh = m.G1
	H3 = 0
	apo = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[380])))
	app = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[58])))
	apq = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	apr = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[381])))
	n6 = Fn2718(m, dh+770704, H3, apo, app, apq, apr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n6
	if n6 == H3 {
		goto bR
	}
	aps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n6)
	a = m.M
	apt = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n7 = *(*int32)(unsafe.Add(a, uint32(apt)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(H4)+64)) = n7
	H5 = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < H5 {
		H6 = H4
		goto mT
	}
	*(*int32)(unsafe.Add(a, uint32(n7))) = H5 + 1
	apu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H6 = apu
mT:
	*(*int32)(unsafe.Add(a, uint32(H6)+68)) = as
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
	apv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apw = m.G9
	apx = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[383])))
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if apv != apw {
		goto mU
	}
	apy = m.Env.PyDict_SetItem(m, c, H7, H8)
	a = m.M
	H9 = apy
mV:
	if 0 <= H9 {
		goto mW
	}
	Nc = 0
	goto bQ
mU:
	apz = m.Env.PyObject_SetItem(m, c, H7, H8)
	a = m.M
	H9 = apz
	goto mV
mW:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ia = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < Ia {
		goto fn
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = Ib
	if Ib != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
fn:
	Ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ic
	n9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n9
	if n9 == Ic {
		goto Z
	}
	apA = m.G1
	apB = *(*int32)(unsafe.Add(a, uint32(apA)+uint32(_consts[231])))
	apC = m.G22
	apD = m.Env.PyDict_SetItem(m, n9, apB, apC)
	a = m.M
	if apD < 0 {
		goto Z
	}
	dj = m.G1
	Id = 0
	apE = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[384])))
	apF = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[58])))
	apG = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	apH = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[385])))
	ae = Fn2718(m, dj+770720, Id, apE, apF, apG, apH)
	a = m.M
	if ae == Id {
		goto Z
	}
	apI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = oa
	Ie = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Ie {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(oa))) = Ie + 1
	ob = *(*int32)(unsafe.Add(a, uint32(b)+52))
	If = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < If {
		goto aB
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = Ig
	if Ig != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	apJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apK = m.G9
	apL = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[386])))
	if apJ != apK {
		goto mX
	}
	apM = m.Env.PyDict_SetItem(m, c, Ih, ae)
	a = m.M
	Ii = apM
mY:
	if 0 <= Ii {
		goto mZ
	}
	Nb = ae
	goto bS
mX:
	apN = m.Env.PyObject_SetItem(m, c, Ih, ae)
	a = m.M
	Ii = apN
	goto mY
mZ:
	Ij = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Ij {
		goto fo
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Ik
	if Ik != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
fo:
	dk = m.G1
	apO = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[387])))
	apP = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	apQ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	apR = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[388])))
	at = Fn2718(m, dk+770736, 0, apO, apP, apQ, apR)
	a = m.M
	if at == 0 {
		Na = 0
		goto bT
	}
	apS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	apT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apU = m.G9
	apV = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(apV)+uint32(_consts[389])))
	if apT != apU {
		goto m0
	}
	apW = m.Env.PyDict_SetItem(m, c, Il, at)
	a = m.M
	Im = apW
m1:
	if 0 <= Im {
		goto m2
	}
	Na = at
	goto bT
m0:
	apX = m.Env.PyObject_SetItem(m, c, Il, at)
	a = m.M
	Im = apX
	goto m1
m2:
	In = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < In {
		goto fp
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Io
	if Io != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
fp:
	dl = m.G1
	apY = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[390])))
	apZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[58])))
	ap0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	ap1 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[391])))
	af = Fn2718(m, dl+770752, 0, apY, apZ, ap0, ap1)
	a = m.M
	if af == 0 {
		M9 = 0
		goto bU
	}
	ap2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ap3 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ap3)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = oc
	Ip = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < Ip {
		goto m3
	}
	*(*int32)(unsafe.Add(a, uint32(oc))) = Ip + 1
m3:
	ap4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap5 = m.G9
	ap6 = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(ap6)+uint32(_consts[392])))
	if ap4 != ap5 {
		goto m4
	}
	ap7 = m.Env.PyDict_SetItem(m, c, Iq, af)
	a = m.M
	Ir = ap7
m5:
	if 0 <= Ir {
		goto m6
	}
	M9 = af
	goto bU
m4:
	ap8 = m.Env.PyObject_SetItem(m, c, Iq, af)
	a = m.M
	Ir = ap8
	goto m5
m6:
	Is = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Is {
		goto fq
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = It
	if It != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
fq:
	dm = m.G1
	ap9 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[393])))
	aqa = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[58])))
	aqb = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	aqc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[394])))
	au = Fn2718(m, dm+770768, 0, ap9, aqa, aqb, aqc)
	a = m.M
	if au == 0 {
		M8 = 0
		goto bV
	}
	aqd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	aqe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqf = m.G9
	aqg = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[395])))
	if aqe != aqf {
		goto m7
	}
	aqh = m.Env.PyDict_SetItem(m, c, Iu, au)
	a = m.M
	Iv = aqh
m8:
	if 0 <= Iv {
		goto m9
	}
	M8 = au
	goto bV
m7:
	aqi = m.Env.PyObject_SetItem(m, c, Iu, au)
	a = m.M
	Iv = aqi
	goto m8
m9:
	Iw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < Iw {
		goto fr
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = Ix
	if Ix != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
fr:
	dn = m.G1
	aqj = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[396])))
	aqk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[58])))
	aql = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	aqm = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[397])))
	av = Fn2718(m, dn+770784, 0, aqj, aqk, aql, aqm)
	a = m.M
	if av == 0 {
		M7 = 0
		goto bW
	}
	aqn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	aqo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqp = m.G9
	aqq = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[398])))
	if aqo != aqp {
		goto na
	}
	aqr = m.Env.PyDict_SetItem(m, c, Iy, av)
	a = m.M
	Iz = aqr
nb:
	if 0 <= Iz {
		goto nc
	}
	M7 = av
	goto bW
na:
	aqs = m.Env.PyObject_SetItem(m, c, Iy, av)
	a = m.M
	Iz = aqs
	goto nb
nc:
	IA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < IA {
		goto fs
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = IB
	if IB != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
fs:
	do = m.G1
	aqt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[399])))
	aqu = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[58])))
	aqv = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	aqw = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[400])))
	aw = Fn2718(m, do+770800, 0, aqt, aqu, aqv, aqw)
	a = m.M
	if aw == 0 {
		M6 = 0
		goto bX
	}
	aqx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	aqy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqz = m.G9
	aqA = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[401])))
	if aqy != aqz {
		goto nd
	}
	aqB = m.Env.PyDict_SetItem(m, c, IC, aw)
	a = m.M
	ID = aqB
ne:
	if 0 <= ID {
		goto nf
	}
	M6 = aw
	goto bX
nd:
	aqC = m.Env.PyObject_SetItem(m, c, IC, aw)
	a = m.M
	ID = aqC
	goto ne
nf:
	IE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < IE {
		goto ft
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = IF
	if IF != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ft:
	dp = m.G1
	aqD = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[402])))
	aqE = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[58])))
	aqF = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	aqG = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[403])))
	ax = Fn2718(m, dp+770816, 0, aqD, aqE, aqF, aqG)
	a = m.M
	if ax == 0 {
		M5 = 0
		goto bY
	}
	aqH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	aqI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqJ = m.G9
	aqK = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(aqK)+uint32(_consts[404])))
	if aqI != aqJ {
		goto ng
	}
	aqL = m.Env.PyDict_SetItem(m, c, IG, ax)
	a = m.M
	IH = aqL
nh:
	if 0 <= IH {
		goto ni
	}
	M5 = ax
	goto bY
ng:
	aqM = m.Env.PyObject_SetItem(m, c, IG, ax)
	a = m.M
	IH = aqM
	goto nh
ni:
	II = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < II {
		goto fu
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = IJ
	if IJ != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
fu:
	dq = m.G1
	aqN = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[405])))
	aqO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[58])))
	aqP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[406])))
	ay = Fn2718(m, dq+770832, 0, aqN, aqO, aqP, aqQ)
	a = m.M
	if ay == 0 {
		M4 = 0
		goto bZ
	}
	aqR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	aqS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqT = m.G9
	aqU = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[407])))
	if aqS != aqT {
		goto nj
	}
	aqV = m.Env.PyDict_SetItem(m, c, IK, ay)
	a = m.M
	IL = aqV
nk:
	if 0 <= IL {
		goto nl
	}
	M4 = ay
	goto bZ
nj:
	aqW = m.Env.PyObject_SetItem(m, c, IK, ay)
	a = m.M
	IL = aqW
	goto nk
nl:
	IM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < IM {
		goto fv
	}
	IN = IM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = IN
	if IN != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
fv:
	dr = m.G1
	aqX = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[408])))
	aqY = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[58])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[409])))
	az = Fn2718(m, dr+770848, 0, aqX, aqY, aqZ, aq0)
	a = m.M
	if az == 0 {
		M3 = 0
		goto b0
	}
	aq1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	aq2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq3 = m.G9
	aq4 = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(aq4)+uint32(_consts[410])))
	if aq2 != aq3 {
		goto nm
	}
	aq5 = m.Env.PyDict_SetItem(m, c, IO, az)
	a = m.M
	IP = aq5
nn:
	if 0 <= IP {
		goto no
	}
	M3 = az
	goto b0
nm:
	aq6 = m.Env.PyObject_SetItem(m, c, IO, az)
	a = m.M
	IP = aq6
	goto nn
no:
	IQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < IQ {
		goto fw
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = IR
	if IR != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
fw:
	ds = m.G1
	aq7 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[411])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[58])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	ara = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[412])))
	ag = Fn2718(m, ds+770864, 0, aq7, aq8, aq9, ara)
	a = m.M
	if ag == 0 {
		M2 = 0
		goto b1
	}
	arb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	arc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(arc)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = od
	IS = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < IS {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(od))) = IS + 1
np:
	ard = *(*int32)(unsafe.Add(a, uint32(c)+4))
	are = m.G9
	arf = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(arf)+uint32(_consts[414])))
	if ard != are {
		goto nq
	}
	arg = m.Env.PyDict_SetItem(m, c, IT, ag)
	a = m.M
	IU = arg
nr:
	if 0 <= IU {
		goto ns
	}
	M2 = ag
	goto b1
nq:
	arh = m.Env.PyObject_SetItem(m, c, IT, ag)
	a = m.M
	IU = arh
	goto nr
ns:
	IV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < IV {
		goto fx
	}
	IW = IV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = IW
	if IW != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
fx:
	dt = m.G1
	ari = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[415])))
	arj = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[58])))
	ark = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	arl = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[416])))
	ah = Fn2718(m, dt+770880, 0, ari, arj, ark, arl)
	a = m.M
	if ah == 0 {
		M1 = 0
		goto b2
	}
	arm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	arn = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = oe
	IX = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < IX {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(oe))) = IX + 1
nt:
	aro = *(*int32)(unsafe.Add(a, uint32(c)+4))
	arp = m.G9
	arq = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(arq)+uint32(_consts[417])))
	if aro != arp {
		goto nu
	}
	arr = m.Env.PyDict_SetItem(m, c, IY, ah)
	a = m.M
	IZ = arr
nv:
	if 0 <= IZ {
		goto nw
	}
	M1 = ah
	goto b2
nu:
	ars = m.Env.PyObject_SetItem(m, c, IY, ah)
	a = m.M
	IZ = ars
	goto nv
nw:
	I0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I0 {
		goto fy
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = I1
	if I1 != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
fy:
	ff = 0
	art = m.G1
	aru = *(*int32)(unsafe.Add(a, uint32(art)+uint32(_consts[50])))
	S = Fn2717(m, aru)
	a = m.M
	if S == 0 {
		e = c
		f = 1345
		g = 0
		h = ff
		i = j
		goto a
	}
	arv = m.G22
	if S == arv {
		goto fz
	}
	arw = m.G21
	if S == arw {
		goto fz
	}
	arx = m.G5
	if S != arx {
		goto nx
	}
fz:
	ary = m.G22
	I3 = base.B2i32(S == ary)
ny:
	I4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < I4 {
		goto fA
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = I5
	if I5 != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
fA:
	if I3 == 0 {
		goto u
	}
	arz = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(arz)+uint32(_consts[417])))
	I6 = m.Env.PyObject_GetItem(m, c, arA)
	a = m.M
	if I6 != 0 {
		aT = I6
		goto fB
	}
	arB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	arC = *(*int32)(unsafe.Add(a, uint32(arB)+uint32(_consts[417])))
	I7 = Fn2717(m, arC)
	a = m.M
	if I7 != 0 {
		aT = I7
		goto fB
	}
	e = c
	f = 1347
	g = 0
	h = ff
	i = j
	goto a
nx:
	I2 = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if 0 <= I2 {
		I3 = I2
		goto ny
	}
	e = c
	f = 1345
	g = S
	h = 0
	i = j
	goto a
u:
	arT = m.G1
	arU = *(*int32)(unsafe.Add(a, uint32(arT)+uint32(_consts[23])))
	aA = Fn2717(m, arU)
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
	arD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	arE = m.G9
	arF = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(arF)+uint32(_consts[418])))
	if arD != arE {
		goto nA
	}
	arG = m.Env.PyDict_SetItem(m, c, I8, aT)
	a = m.M
	I9 = arG
nB:
	if 0 <= I9 {
		goto nC
	}
	e = c
	f = 1347
	g = aT
	h = 0
	i = j
	goto a
nA:
	arH = m.Env.PyObject_SetItem(m, c, I8, aT)
	a = m.M
	I9 = arH
	goto nB
nC:
	Ja = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Ja {
		goto fC
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Jb
	if Jb != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
fC:
	du = m.G1
	arI = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[415])))
	arJ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[58])))
	arK = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	arL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[419])))
	ai = Fn2718(m, du+770896, 0, arI, arJ, arK, arL)
	a = m.M
	if ai == 0 {
		M0 = 0
		goto b3
	}
	arM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	arN = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(arN)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = of
	Jc = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < Jc {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(of))) = Jc + 1
nD:
	arO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	arP = m.G9
	arQ = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[417])))
	if arO != arP {
		goto nE
	}
	arR = m.Env.PyDict_SetItem(m, c, Jd, ai)
	a = m.M
	Je = arR
nF:
	if 0 <= Je {
		goto nG
	}
	M0 = ai
	goto b3
nE:
	arS = m.Env.PyObject_SetItem(m, c, Jd, ai)
	a = m.M
	Je = arS
	goto nF
nG:
	Jf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Jf {
		goto u
	}
	Jg = Jf + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Jg
	if Jg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto u
nz:
	arV = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(arV)+uint32(_consts[178])))
	arW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Ji = *(*int32)(unsafe.Add(a, uint32(arW)+72))
	if Ji == 0 {
		goto nH
	}
	arX = m.T0[Ji].(func(*base.Module, int32, int32) int32)(m, aA, Jh)
	a = m.M
	og = arX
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
	arY = m.Env.PyObject_GetAttr(m, aA, Jh)
	a = m.M
	og = arY
	goto nI
nJ:
	Jj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Jj {
		goto fD
	}
	Jk = Jj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Jk
	if Jk != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
fD:
	arZ = m.G1
	ar0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ar1 = *(*int32)(unsafe.Add(a, uint32(arZ)+uint32(_consts[420])))
	Jl = Fn2722(m, ar0, ar1)
	a = m.M
	if !(0 <= Jl) {
		Jm = 0
		e = c
		f = 1358
		g = Jm
		h = Jm
		i = j
		goto a
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jn = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < Jn {
		goto fE
	}
	Jo = Jn + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = Jo
	if Jo != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
fE:
	Jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jp
	oi = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[1])))
	Jr = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[58])))
	Js = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[421])))
	if Jl == Jp {
		goto nK
	}
	Jt = m.G1
	Ju = 0
	ar2 = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[422])))
	oj = Fn2718(m, Jt+770912, Ju, Js, Jr, Jq, ar2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oj
	if oj == Ju {
		goto b4
	}
	ar3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oj)
	a = m.M
	ar4 = m.G1
	ar5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ok = *(*int32)(unsafe.Add(a, uint32(ar4)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(ar5)+64)) = ok
	Jv = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < Jv {
		goto nL
	}
	*(*int32)(unsafe.Add(a, uint32(ok))) = Jv + 1
nL:
	ar6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar7 = m.G9
	ar8 = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(ar8)+uint32(_consts[423])))
	Jx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar6 != ar7 {
		goto nM
	}
	ar9 = m.Env.PyDict_SetItem(m, c, Jw, Jx)
	a = m.M
	Jy = ar9
nN:
	if Jy < 0 {
		goto b4
	}
	ol = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Jz = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < Jz {
		goto v
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(ol))) = JA
	if JA == 0 {
		JJ = ol
		goto fF
	}
v:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = op
	dv = m.G1
	ask = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[424])))
	asl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[58])))
	asm = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	asn = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[425])))
	oq = Fn2718(m, dv+770944, op, ask, asl, asm, asn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oq
	if oq == op {
		goto b6
	}
	aso = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oq)
	a = m.M
	asp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asq = m.G9
	asr = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(asr)+uint32(_consts[426])))
	JL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if asp != asq {
		goto nO
	}
	ass = m.Env.PyDict_SetItem(m, c, JK, JL)
	a = m.M
	JM = ass
nP:
	if JM < 0 {
		goto b6
	}
	or = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JN = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < JN {
		goto fG
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = JO
	if JO != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
fG:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = os
	dw = m.G1
	asu = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[427])))
	asv = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[58])))
	asw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	asx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[428])))
	ot = Fn2718(m, dw+770960, os, asu, asv, asw, asx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ot
	if ot == os {
		goto b7
	}
	asy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ot)
	a = m.M
	asz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asA = m.G9
	asB = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(asB)+uint32(_consts[429])))
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if asz != asA {
		goto nQ
	}
	asC = m.Env.PyDict_SetItem(m, c, JP, JQ)
	a = m.M
	JR = asC
nR:
	if JR < 0 {
		goto b7
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JS = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < JS {
		goto fH
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(ou))) = JT
	if JT != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, ou)
	a = m.M
fH:
	JU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JU
	asE = m.G1
	asF = *(*int32)(unsafe.Add(a, uint32(asE)+uint32(_consts[23])))
	ov = Fn2717(m, asF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ov
	if ov == JU {
		goto b8
	}
	asG = m.G1
	asH = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[430])))
	JV = m.Env.PyObject_HasAttrWithError(m, ov, asH)
	a = m.M
	if JV == -1 {
		goto b8
	}
	ow = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JW = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < JW {
		goto fI
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = JX
	if JX != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
fI:
	JY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = JY
	ox = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[1])))
	J0 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[58])))
	J1 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[431])))
	if JV == JY {
		goto nS
	}
	J2 = m.G1
	J3 = 0
	asI = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[432])))
	oy = Fn2718(m, J2+770976, J3, J1, J0, JZ, asI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oy
	if oy == J3 {
		goto b9
	}
	asJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oy)
	a = m.M
	asK = m.G1
	asL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oz = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(asL)+64)) = oz
	J4 = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < J4 {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(oz))) = J4 + 1
nT:
	asM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asN = m.G9
	asO = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(asO)+uint32(_consts[433])))
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if asM != asN {
		goto nU
	}
	asP = m.Env.PyDict_SetItem(m, c, J5, J6)
	a = m.M
	J7 = asP
nV:
	if J7 < 0 {
		goto b9
	}
	oA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J8 = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < J8 {
		goto w
	}
	J9 = J8 + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = J9
	if J9 == 0 {
		Ki = oA
		goto fJ
	}
w:
	Kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kj
	as0 = m.G1
	as1 = *(*int32)(unsafe.Add(a, uint32(as0)+uint32(_consts[23])))
	oE = Fn2717(m, as1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oE
	if oE == Kj {
		goto cb
	}
	as2 = m.G1
	as3 = *(*int32)(unsafe.Add(a, uint32(as2)+uint32(_consts[434])))
	Kk = m.Env.PyObject_HasAttrWithError(m, oE, as3)
	a = m.M
	if Kk == -1 {
		goto cb
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kl = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < Kl {
		goto fK
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = Km
	if Km != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
fK:
	Kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kn
	oG = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	Kp = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[58])))
	Kq = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[435])))
	if Kk == Kn {
		goto nW
	}
	Kr = m.G1
	Ks = 0
	as4 = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[436])))
	oH = Fn2718(m, Kr+771008, Ks, Kq, Kp, Ko, as4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oH
	if oH == Ks {
		goto cc
	}
	as5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oH)
	a = m.M
	as6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as7 = m.G9
	as8 = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(as8)+uint32(_consts[437])))
	Ku = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as6 != as7 {
		goto nX
	}
	as9 = m.Env.PyDict_SetItem(m, c, Kt, Ku)
	a = m.M
	Kv = as9
nY:
	if Kv < 0 {
		goto cc
	}
	oI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kw = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < Kw {
		goto x
	}
	Kx = Kw + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = Kx
	if Kx == 0 {
		KF = oI
		goto fL
	}
x:
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oL
	dx = m.G1
	ati = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[438])))
	atj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[58])))
	atk = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	atl = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[439])))
	oM = Fn2718(m, dx+771040, oL, ati, atj, atk, atl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oM
	if oM == oL {
		goto ce
	}
	atm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oM)
	a = m.M
	atn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ato = m.G9
	atp = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(atp)+uint32(_consts[440])))
	KH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if atn != ato {
		goto nZ
	}
	atq = m.Env.PyDict_SetItem(m, c, KG, KH)
	a = m.M
	KI = atq
n0:
	if KI < 0 {
		goto ce
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KJ = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < KJ {
		goto fM
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = KK
	if KK != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
fM:
	KL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KL
	dy = m.G1
	ats = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[441])))
	att = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[58])))
	atu = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	atv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[442])))
	oO = Fn2718(m, dy+771056, 2, ats, att, atu, atv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oO
	if oO == KL {
		goto cg
	}
	atw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oO)
	a = m.M
	atx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU = Fn2721(m, atx)
	a = m.M
	if aU == 0 {
		goto cg
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KM = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < KM {
		goto fN
	}
	KN = KM + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = KN
	if KN != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aty = *(*int32)(unsafe.Add(a, uint32(c)+4))
	atz = m.G9
	atA = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(atA)+uint32(_consts[443])))
	if aty != atz {
		goto n1
	}
	atB = m.Env.PyDict_SetItem(m, c, KO, aU)
	a = m.M
	KP = atB
n2:
	if 0 <= KP {
		goto n3
	}
	MO = aU
	goto cf
fF:
	m.Env.X_Py_Dealloc(m, JJ)
	a = m.M
	goto v
nK:
	JB = m.G1
	JC = 0
	asb = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[444])))
	om = Fn2718(m, JB+770928, JC, Js, Jr, Jq, asb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = om
	if om == JC {
		goto b5
	}
	asc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, om)
	a = m.M
	asd = m.G1
	ase = *(*int32)(unsafe.Add(a, uint32(b)+52))
	on = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(ase)+64)) = on
	JD = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < JD {
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(on))) = JD + 1
n4:
	asf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asg = m.G9
	ash = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(ash)+uint32(_consts[423])))
	JF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if asf != asg {
		goto n5
	}
	asi = m.Env.PyDict_SetItem(m, c, JE, JF)
	a = m.M
	JG = asi
n6:
	if JG < 0 {
		goto b5
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JH = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < JH {
		goto v
	}
	JI = JH + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = JI
	if JI != 0 {
		goto v
	}
	JJ = oo
	goto fF
nM:
	asa = m.Env.PyObject_SetItem(m, c, Jw, Jx)
	a = m.M
	Jy = asa
	goto nN
n5:
	asj = m.Env.PyObject_SetItem(m, c, JE, JF)
	a = m.M
	JG = asj
	goto n6
nO:
	ast = m.Env.PyObject_SetItem(m, c, JK, JL)
	a = m.M
	JM = ast
	goto nP
nQ:
	asD = m.Env.PyObject_SetItem(m, c, JP, JQ)
	a = m.M
	JR = asD
	goto nR
fJ:
	m.Env.X_Py_Dealloc(m, Ki)
	a = m.M
	goto w
nS:
	Ka = m.G1
	Kb = 0
	asR = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[445])))
	oB = Fn2718(m, Ka+770992, Kb, J1, J0, JZ, asR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oB
	if oB == Kb {
		goto ca
	}
	asS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oB)
	a = m.M
	asT = m.G1
	asU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oC = *(*int32)(unsafe.Add(a, uint32(asT)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(asU)+64)) = oC
	Kc = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < Kc {
		goto n7
	}
	*(*int32)(unsafe.Add(a, uint32(oC))) = Kc + 1
n7:
	asV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	asW = m.G9
	asX = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[433])))
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if asV != asW {
		goto n8
	}
	asY = m.Env.PyDict_SetItem(m, c, Kd, Ke)
	a = m.M
	Kf = asY
n9:
	if Kf < 0 {
		goto ca
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kg = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Kg {
		goto w
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = Kh
	if Kh != 0 {
		goto w
	}
	Ki = oD
	goto fJ
nU:
	asQ = m.Env.PyObject_SetItem(m, c, J5, J6)
	a = m.M
	J7 = asQ
	goto nV
n8:
	asZ = m.Env.PyObject_SetItem(m, c, Kd, Ke)
	a = m.M
	Kf = asZ
	goto n9
fL:
	m.Env.X_Py_Dealloc(m, KF)
	a = m.M
	goto x
nW:
	Ky = m.G1
	Kz = 0
	atb = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[446])))
	oJ = Fn2718(m, Ky+771024, Kz, Kq, Kp, Ko, atb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oJ
	if oJ == Kz {
		goto cd
	}
	atc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oJ)
	a = m.M
	atd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ate = m.G9
	atf = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(atf)+uint32(_consts[437])))
	KB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if atd != ate {
		goto oa
	}
	atg = m.Env.PyDict_SetItem(m, c, KA, KB)
	a = m.M
	KC = atg
ob:
	if KC < 0 {
		goto cd
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KD = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < KD {
		goto x
	}
	KE = KD + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = KE
	if KE != 0 {
		goto x
	}
	KF = oK
	goto fL
nX:
	ata = m.Env.PyObject_SetItem(m, c, Kt, Ku)
	a = m.M
	Kv = ata
	goto nY
oa:
	ath = m.Env.PyObject_SetItem(m, c, KA, KB)
	a = m.M
	KC = ath
	goto ob
nZ:
	atr = m.Env.PyObject_SetItem(m, c, KG, KH)
	a = m.M
	KI = atr
	goto n0
n1:
	atC = m.Env.PyObject_SetItem(m, c, KO, aU)
	a = m.M
	KP = atC
	goto n2
n3:
	KQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < KQ {
		goto fO
	}
	KR = KQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = KR
	if KR != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
fO:
	dz = m.G1
	atD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[447])))
	atE = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[58])))
	atF = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	atG = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[448])))
	aB = Fn2718(m, dz+771072, 0, atD, atE, atF, atG)
	a = m.M
	if aB == 0 {
		MN = 0
		goto ch
	}
	atH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	atI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	atJ = m.G9
	atK = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(atK)+uint32(_consts[209])))
	if atI != atJ {
		goto oc
	}
	atL = m.Env.PyDict_SetItem(m, c, KS, aB)
	a = m.M
	KT = atL
od:
	if 0 <= KT {
		goto oe
	}
	MN = aB
	goto ch
oc:
	atM = m.Env.PyObject_SetItem(m, c, KS, aB)
	a = m.M
	KT = atM
	goto od
oe:
	KU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < KU {
		goto fP
	}
	KV = KU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = KV
	if KV != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
fP:
	dA = m.G1
	atN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[449])))
	atO = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[58])))
	atP = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	atQ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[450])))
	aV = Fn2718(m, dA+771088, 2, atN, atO, atP, atQ)
	a = m.M
	if aV == 0 {
		goto cj
	}
	atR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	KW = Fn2721(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KW
	if KW == 0 {
		MM = aV
		goto ci
	}
	KX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < KX {
		goto fQ
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = KY
	if KY != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
fQ:
	atS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	atT = m.G9
	atU = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(atU)+uint32(_consts[451])))
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if atS != atT {
		goto of
	}
	atV = m.Env.PyDict_SetItem(m, c, KZ, K0)
	a = m.M
	K1 = atV
og:
	if K1 < 0 {
		goto cj
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K2 = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < K2 {
		goto fR
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(oQ))) = K3
	if K3 != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, oQ)
	a = m.M
fR:
	K4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K4
	atX = m.G1
	atY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atZ = *(*int32)(unsafe.Add(a, uint32(atX)+uint32(_consts[55])))
	at0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oR = Fn2716(m, atY, atZ, at0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oR
	if oR == K4 {
		a3 = c
		a4 = eW
		a5 = j
		goto l
	}
	at1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oR)
	a = m.M
	K5 = m.G1
	at2 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[1])))
	at3 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[55])))
	at4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	at5 = m.Env.PyDict_SetItem(m, at2, at3, at4)
	a = m.M
	if at5 < 0 {
		a3 = c
		a4 = eW
		a5 = j
		goto l
	}
	oS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K6 = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < K6 {
		goto fS
	}
	K7 = K6 + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = K7
	if K7 != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	K8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K8 {
		goto fT
	}
	K9 = K8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K9
	if K9 != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
fT:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	La = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < La {
		goto fU
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = Lb
	if Lb != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
fU:
	Lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lc
	oU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ld = *(*int32)(unsafe.Add(a, uint32(oU)))
	if 1073741823 < Ld {
		goto fV
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(oU))) = Le
	if Le != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, oU)
	a = m.M
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	at6 = m.G1
	at7 = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[55])))
	Lf = Fn2717(m, at7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Lf
	if Lf != 0 {
		goto oh
	}
	r = Lc
	s = 1486
	t = j
	goto d
of:
	atW = m.Env.PyObject_SetItem(m, c, KZ, K0)
	a = m.M
	K1 = atW
	goto og
oh:
	at8 = m.G1
	at9 = *(*int32)(unsafe.Add(a, uint32(at8)+uint32(_consts[54])))
	oV = Fn2717(m, at9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oV
	if oV == 0 {
		aD = 1486
		aE = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oV
	aua = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aua
	Lg = 1
	Lh = 1486
	x = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if x == 0 {
		B = Lh
		C = Lg
		goto f
	}
	oW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Li = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < Li {
		goto fW
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = Lj
	if Lj != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lk = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < Lk {
		goto fX
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = Ll
	if Ll != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	Lm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Lm {
		Ln = x
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Lm + 1
	aub = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ln = aub
oi:
	Lo = Fn2713(m, Ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Lo
	if Lo == 0 {
		r = x
		s = Lh
		t = Lg
		goto d
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lp = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < Lp {
		goto fY
	}
	Lq = Lp + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = Lq
	if Lq != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
fY:
	Lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Lr
	auc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oZ = Fn2714(m, auc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oZ
	if oZ == 0 {
		l = x
		n = 1486
		o = Lr
		goto b
	}
	o0 = m.G1
	aud = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ls = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[56])))
	aue = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[58])))
	auf = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[452])))
	o1 = Fn2715(m, oZ, aud, Ls, Ls, aue, auf)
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
	aug = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aug == x {
		goto oj
	}
	auh = m.G1
	aui = m.Env.PyDict_SetItemString(m, o1, auh+95045, x)
	a = m.M
	if aui < 0 {
		a3 = x
		a4 = fg
		a5 = aW
		goto l
	}
oj:
	Lt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Lt {
		goto fZ
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Lu
	if Lu != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
fZ:
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	auj = *(*int32)(unsafe.Add(a, uint32(o2)+4))
	auk = m.G9
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[4])))
	Lx = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[42])))
	if auj != auk {
		goto ok
	}
	aul = m.Env.PyDict_SetItem(m, o2, Lx, Lw)
	a = m.M
	Ly = aul
ol:
	fh = 0
	if fh <= Ly {
		goto om
	}
	bg = 1491
	bh = fh
	bi = aW
	goto o
ok:
	aum = m.Env.PyObject_SetItem(m, o2, Lx, Lw)
	a = m.M
	Ly = aum
	goto ol
om:
	aun = m.G1
	auo = *(*int32)(unsafe.Add(a, uint32(aun)+uint32(_consts[23])))
	aC = Fn2717(m, auo)
	a = m.M
	if aC == 0 {
		pk = 0
		pl = fh
		goto aa
	}
	aup = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(aup)+uint32(_consts[178])))
	auq = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	LA = *(*int32)(unsafe.Add(a, uint32(auq)+72))
	if LA == 0 {
		goto on
	}
	aur = m.T0[LA].(func(*base.Module, int32, int32) int32)(m, aC, Lz)
	a = m.M
	aX = aur
oo:
	if aX != 0 {
		goto op
	}
	pk = aC
	pl = fh
	goto aa
on:
	aus = m.Env.PyObject_GetAttr(m, aC, Lz)
	a = m.M
	aX = aus
	goto oo
op:
	LB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < LB {
		goto f0
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = LC
	if LC != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
f0:
	aut = m.G1
	auu = *(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[420])))
	LD = Fn2722(m, aX, auu)
	a = m.M
	if !(0 <= LD) {
		pk = 0
		pl = aX
		goto aa
	}
	LE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < LE {
		goto f1
	}
	LF = LE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = LF
	if LF != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
f1:
	if LD == 0 {
		goto y
	}
	dB = m.G1
	auv = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[453])))
	auw = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[58])))
	aux = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	auy = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[454])))
	aY = Fn2718(m, dB+771104, 1, auv, auw, aux, auy)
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
	auE = m.G1
	auF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auG = *(*int32)(unsafe.Add(a, uint32(auE)+uint32(_consts[56])))
	auH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	auI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZ = Fn2716(m, auF, auG, auH, auI)
	a = m.M
	if aZ == 0 {
		B = fg
		C = aW
		goto f
	}
	auJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	LJ = m.G1
	auK = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[1])))
	auL = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[56])))
	auM = m.Env.PyDict_SetItem(m, auK, auL, aZ)
	a = m.M
	if 0 <= auM {
		goto or
	}
	LK = 0
	e = LK
	f = fg
	g = aZ
	h = LK
	i = aW
	goto a
oq:
	auz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	auA = m.G1
	auB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	auC = *(*int32)(unsafe.Add(a, uint32(auA)+uint32(_consts[81])))
	auD = Fn2719(m, auB, auC, aY)
	a = m.M
	if !(0 <= auD) {
		LG = 0
		e = LG
		f = 1494
		g = aY
		h = LG
		i = 1
		goto a
	}
	LH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < LH {
		goto y
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = LI
	if LI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto y
or:
	LL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < LL {
		goto f2
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = LM
	if LM != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
f2:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	LN = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < LN {
		goto f3
	}
	LO = LN + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = LO
	if LO != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LP = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 1073741823 < LP {
		goto f4
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = LQ
	if LQ != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	LR = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < LR {
		goto f5
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = LS
	if LS != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
f5:
	LT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = LT
	auN = m.G1
	auO = *(*int32)(unsafe.Add(a, uint32(auN)+uint32(_consts[55])))
	LU = Fn2717(m, auO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = LU
	if LU == 0 {
		r = LT
		s = 1498
		t = aW
		goto d
	}
	auP = m.G1
	auQ = *(*int32)(unsafe.Add(a, uint32(auP)+uint32(_consts[220])))
	o7 = Fn2717(m, auQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o7
	if o7 == 0 {
		aD = 1498
		aE = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o7
	auR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = auR
	LV = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = LV
	LW = 1
	LX = 1498
	if LV == 0 {
		B = LX
		C = LW
		goto f
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	LY = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < LY {
		goto f6
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = LZ
	if LZ != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, o8)
	a = m.M
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L0 = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < L0 {
		goto f7
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = L3
	if L3 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
f7:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fi
	L4 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < L4 {
		L6 = fi
		goto os
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = L4 + 1
	auS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L6 = auS
os:
	Ma = Fn2713(m, L6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ma
	if Ma == 0 {
		B = LX
		C = LW
		goto f
	}
	pa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mb = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < Mb {
		goto f8
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = Mc
	if Mc != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
f8:
	Md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Md
	auT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pb = Fn2714(m, auT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pb
	if pb == 0 {
		aD = 1498
		aE = Md
		goto k
	}
	pc = m.G1
	bf = 1
	fj = 1498
	auU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Me = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[41])))
	auV = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[58])))
	auW = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[455])))
	q = Fn2715(m, pb, auU, Me, Me, auV, auW)
	a = m.M
	if q != 0 {
		goto gP
	}
	B = fj
	C = bf
	goto f
gR:
	au4 = m.Env.PyObject_SetItem(m, q, Mj, Mi)
	a = m.M
	Mk = au4
	goto gS
gT:
	au5 = m.G1
	au6 = *(*int32)(unsafe.Add(a, uint32(au5)+uint32(_consts[23])))
	dC = Fn2717(m, au6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	if dC == 0 {
		pj = fl
		goto ab
	}
	au7 = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(au7)+uint32(_consts[178])))
	au8 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	Mm = *(*int32)(unsafe.Add(a, uint32(au8)+72))
	if Mm == 0 {
		goto ot
	}
	au9 = m.T0[Mm].(func(*base.Module, int32, int32) int32)(m, dC, Ml)
	a = m.M
	a0 = au9
ou:
	if a0 == 0 {
		pj = fl
		goto ab
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Mn = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < Mn {
		goto f9
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = Mo
	if Mo != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
f9:
	Mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mp
	avb = m.G1
	avc = *(*int32)(unsafe.Add(a, uint32(avb)+uint32(_consts[420])))
	Mq = Fn2723(m, a0, avc)
	a = m.M
	if Mp <= Mq {
		goto ov
	}
	pj = a0
	goto ab
ot:
	ava = m.Env.PyObject_GetAttr(m, dC, Ml)
	a = m.M
	a0 = ava
	goto ou
ov:
	Mr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Mr {
		goto ga
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = Ms
	if Ms != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ga:
	if Mq == 0 {
		goto z
	}
	dD = m.G1
	avd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[456])))
	ave = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[58])))
	avf = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	avg = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[457])))
	a1 = Fn2718(m, dD+771120, 1, avd, ave, avf, avg)
	a = m.M
	if a1 != 0 {
		goto ow
	}
	Mt = 0
	e = Mt
	f = 1506
	g = q
	h = Mt
	i = 1
	goto a
z:
	avl = m.G1
	avm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	avn = *(*int32)(unsafe.Add(a, uint32(avl)+uint32(_consts[41])))
	avo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2 = Fn2716(m, avm, avn, avo, q)
	a = m.M
	if a2 != 0 {
		goto gN
	}
	bg = fj
	bh = q
	bi = bf
	goto o
ow:
	avh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	avi = m.G1
	avj = *(*int32)(unsafe.Add(a, uint32(avi)+uint32(_consts[81])))
	avk = Fn2719(m, q, avj, a1)
	a = m.M
	if !(0 <= avk) {
		e = a1
		f = 1506
		g = q
		h = 0
		i = 1
		goto a
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Mu {
		goto z
	}
	Mv = Mu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Mv
	if Mv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto z
gO:
	My = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < My {
		goto gb
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = Mz
	if Mz != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
gb:
	MA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < MA {
		goto gc
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = MB
	if MB != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
gc:
	pf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MC = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < MC {
		goto gd
	}
	MD = MC + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = MD
	if MD != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
gd:
	ME = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ME
	pg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	MF = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < MF {
		goto ge
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = MG
	if MG != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, pg)
	a = m.M
ge:
	MH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = MH
	ph = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ph
	if ph == MH {
		u = ME
		goto c
	}
	MI = 0
	MJ = m.G1
	avt = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[1])))
	avu = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[458])))
	avv = m.Env.PyDict_SetItem(m, avt, avu, ph)
	a = m.M
	if avv < MI {
		u = MI
		goto c
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	MK = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < MK {
		goto j
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(pi))) = ML
	if ML != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, pi)
	a = m.M
	goto j
gi:
	avD = m.Env.PyErr_Occurred(m)
	a = m.M
	if avD != 0 {
		goto j
	}
	avE = m.G1
	avF = m.G3
	avG = *(*int32)(unsafe.Add(a, uint32(avF)))
	m.Env.PyErr_SetString(m, avG, avE+72801)
	a = m.M
	goto j
gk:
	Ow = 0
	goto gl
}
func Fn8254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 78838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 27185
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aq+122245, b)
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
	Fn8000(m, fG+78798, 1409, fG+3548)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 78838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 27185
	hi = m.G10
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, aY+122245, b+32)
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
	Fn8000(m, ft+78798, K, ft+3548)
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
	fP = Fn8137(m, l3, bT, b+72, b+64, l2, ap, fO+78838)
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
	fK = Fn8137(m, l3, bT, b+72, b+64, l2, ap, fJ+78838)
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
	f6 = m.G27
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
	f7 = Fn7993(m, ac, ch, ci)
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
	fY = m.G13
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
	ba = Fn8003(m, a9)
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
	f8 = m.G28
	if co == f8 {
		goto bm
	}
	f9 = m.G29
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
	gd = m.G28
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
	gf = m.G18
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = Fn8024(m, cB, gg)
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
	Fn8000(m, dC+78798, 1422, dC+3548)
	a = m.M
	Fn8152(m, n, b+100, b+104, b+108)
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
	gw = m.G13
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, dd, gx)
	a = m.M
	if gy != 0 {
		goto bN
	}
	Y = 1423
	goto d
aH:
	de = Fn8003(m, bl)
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
	gE = m.G15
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
	gK = m.G15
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
	gQ = m.G13
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, dY, gR)
	a = m.M
	if gS != 0 {
		goto b7
	}
	Y = 1425
	goto d
aN:
	dZ = Fn8003(m, bz)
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
	gY = m.G15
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
	g4 = m.G15
	if V == g4 {
		aj = aH
		goto k
	}
	goto j
b5:
	em = m.G1
	Fn8000(m, em+78798, 1422, em+3548)
	a = m.M
	Fn8152(m, n, b+100, b+104, b+108)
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
	Fn8152(m, F, b+96, b+92, b+88)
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
