//go:build !arm64 && !amd64

package p8

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p7"
	"unsafe"
)

func Fn6728(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6716(m, l0)
	return a
}
func Fn10065(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, Mf, b, Mg, qd, Mh, Mi, Mj, qe, qf, dc, N, qg, qh, qi, qj int32
	var qk, ql, fi, Mk, Ml, Mm, Mn, fj, qm, fk, qn, Mo, fl, Mp, qo, Mq int32
	var qp, qq, qr, qs, qt, qu, qv, qw, A, aA, qx, qy, fm, Mr, Ms, ag int32
	var dd, aa, Mt, Mu, qz, qA, Mv, qB, qC, fn, aB, Mw, Mx, fo, de, fp int32
	var fq, df, dg, fr, fs, dh, ft, My, Mz, qD, qE, di, MA, dj, qF, qG int32
	var MB, qH, qI, fu, dk, qJ, MC, qK, qL, fv, qM, qN, qO, qP, qQ, qR int32
	var fw, fx, MD, ME, MF, qS, qT, MG, qU, MH, qV, dl, MI, qW, MJ, qX int32
	var MK, qY, aC, ML, qZ, MM, aD, aE, q0, q1, q2, q3, q4, MN, q5, MO int32
	var MP, MQ, q6, aF, q7, q8, q9, ra, MR, MS, rb, MT, MU, MV, MW, fy int32
	var MX, MY, MZ, M0, fz, M1, M2, rc, rd, M3, M4, re, M5, rf, M6, rg int32
	var M7, rh, M8, ri, M9, rj, Na, rk, Nb, rl, Nc, rm, I, Nd, dm, Ne int32
	var Nf, dn, rn, ro, Ng, Nh, Ni, fA, rp, rq, aG, Nj, Nk, do, rr, rs int32
	var Nl, Nm, Nn, fB, rt, ru, aH, No, Np, dp, rv, rw, Nq, Nr, Ns, fC int32
	var rx, ry, aI, Nt, Nu, dq, rz, rA, rB, Nv, Nw, Nx, fD, rC, rD, dr int32
	var rE, Ny, ds, Nz, dt, fE, NA, NB, fF, rF, rG, NC, ND, NE, fG, rH int32
	var rI, fH, fI, rJ, rK, rL, rM, NF, du, NG, dv, fJ, NH, rN, fK, rO int32
	var NI, NJ, NK, fL, rP, rQ, fM, fN, rR, rS, rT, rU, NL, dw, NM, dx int32
	var fO, NN, NO, fP, rV, rW, NP, NQ, NR, fQ, rX, rY, fR, rZ, r0, r1 int32
	var aJ, r2, NS, NT, fS, NU, NV, fT, r3, NW, NX, NY, fU, r4, r5, fV int32
	var r6, r7, dy, NZ, N0, N1, N2, aK, N3, N4, N5, N6, dz, N7, fW, N8 int32
	var fX, N9, Oa, ah, r8, Ob, Oc, Od, r9, sa, fY, sb, sc, dA, Oe, Of int32
	var Og, Oh, Oi, Oj, k, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, Ot, Ou int32
	var Ov, Ow, Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK int32
	var OL, fZ, i, sd, se, OM, ON, OO, f0, sf, sg, dB, OP, OQ, aL, f1 int32
	var OR, sh, OS, si, OT, OU, f2, f3, sj, sk, sl, sm, OV, OW, OX, OY int32
	var f4, sn, so, dC, OZ, O0, aM, f5, O1, sp, O2, sq, O3, O4, f6, f7 int32
	var sr, ss, st, su, O5, O6, O7, O8, f8, sv, sw, dD, O9, Pa, aN, f9 int32
	var Pb, sx, Pc, sy, Pd, Pe, ga, gb, sz, sA, sB, sC, Pf, Pg, Ph, Pi int32
	var gc, sD, sE, dE, Pj, Pk, aO, gd, Pl, sF, Pm, sG, Pn, Po, ge, gf int32
	var sH, sI, sJ, sK, Pp, Pq, Pr, Ps, gg, sL, sM, dF, Pt, Pu, aP, gh int32
	var Pv, sN, Pw, sO, Px, Py, gi, gj, sP, sQ, sR, sS, Pz, PA, PB, PC int32
	var gk, sT, sU, dG, PD, PE, aQ, gl, PF, sV, PG, sW, PH, PI, gm, gn int32
	var sX, sY, sZ, s0, PJ, PK, PL, PM, gp, s1, s2, dH, PN, PO, aR, gq int32
	var PP, s3, PQ, s4, PR, PS, gr, gs, s5, s6, s7, s8, PT, PU, PV, PW int32
	var gt, s9, ta, dI, PX, PY, aS, gu, PZ, tb, P0, tc, P1, P2, gv, gw int32
	var td, te, tf, tg, P3, P4, P5, P6, gx, th, ti, dJ, P7, P8, aT, gy int32
	var P9, tj, Qa, tk, Qb, Qc, gz, gA, tl, tm, tn, to, Qd, Qe, Qf, Qg int32
	var gB, tp, tq, dK, Qh, Qi, aU, gC, Qj, tr, Qk, ts, Ql, Qm, gD, gE int32
	var tt, tu, tv, tw, Qn, Qo, Qp, Qq, gF, tx, ty, tz, aV, Qr, Qs, aW int32
	var gG, Qt, tA, Qu, tB, Qv, Qw, gH, gI, tC, tD, tE, Qx, Qy, tF, Qz int32
	var QA, gJ, tG, tH, tI, QB, QC, tJ, QD, QE, QF, QG, gK, tK, QH, QI int32
	var QJ, gL, tL, tM, dL, QK, QL, QM, ab, QN, ai, QO, QP, QQ, QR, QS int32
	var QT, dM, QU, QV, QW, QX, tN, QY, QZ, Q0, Q1, gM, Q2, Q3, Q4, Q5 int32
	var Q6, aX, Q7, Q8, aY, Q9, tO, Ra, tP, Rb, Rc, gN, gO, tQ, tR, tS int32
	var Rd, Re, tT, Rf, Rg, gP, tU, tV, dN, Rh, Ri, Rj, Rk, aj, Rl, Rm int32
	var Rn, Ro, Rp, Rq, dO, Rr, Rs, Rt, Ru, tW, Rv, Rw, Rx, Ry, gQ, Rz int32
	var RA, RB, RC, RD, RE, RF, aZ, RG, tX, RH, tY, RI, RJ, gR, gS, tZ int32
	var t0, gT, gU, t1, RK, RL, RM, RN, gV, t2, t3, t4, a0, RO, RP, a1 int32
	var RQ, t5, RR, t6, RS, RT, gW, gX, t7, t8, t9, RU, RV, ua, RW, RX int32
	var gY, ub, uc, dP, RY, RZ, R0, R1, a2, R2, R3, R4, R5, R6, R7, dQ int32
	var R8, R9, Sa, Sb, ud, Sc, Sd, Se, Sf, gZ, Sg, Sh, Si, Sj, Sk, Sl int32
	var Sm, a3, Sn, ue, So, uf, Sp, Sq, g0, g1, ug, uh, g2, ui, uj, Sr int32
	var Ss, St, Su, g3, uk, ul, um, un, uo, g4, Sv, up, Sw, Sx, uq, ur int32
	var a4, us, Sy, Sz, g5, SA, SB, g6, ut, SC, SD, SE, g7, uu, uv, g8 int32
	var uw, ux, dR, SF, SG, SH, SI, O, SJ, SK, SL, SM, SN, SO, dS, uy int32
	var SP, g9, SQ, ha, SR, uz, ak, SS, ST, SU, uA, uB, hb, uC, uD, dT int32
	var SV, SW, SX, SY, SZ, S0, uE, f, uF, S1, S2, S3, S4, uG, uH, S5 int32
	var S6, S7, S8, hc, a5, S9, Ta, Tb, Tc, hd, uI, Td, uJ, Te, Tf, Tg int32
	var Th, he, uK, uL, dU, a6, Ti, Tj, Tk, Tl, hf, uM, Tm, uN, Tn, To int32
	var Tp, Tq, hg, uO, uP, dV, a7, Tr, Ts, Tt, Tu, hh, uQ, Tv, uR, Tw int32
	var Tx, Ty, Tz, hi, uS, uT, dW, a8, TA, TB, TC, TD, hj, uU, TE, uV int32
	var TF, TG, TH, TI, hk, uW, uX, dX, a9, TJ, TK, TL, TM, hl, uY, TN int32
	var uZ, TO, TP, TQ, TR, hm, u0, u1, dY, ba, TS, TT, TU, TV, hn, u2 int32
	var TW, u3, TX, TY, TZ, T1, ho, u4, u5, hp, T2, T3, hq, u6, u7, T4 int32
	var T5, T6, hr, u8, u9, dZ, bb, T7, T8, T9, Ua, hs, va, Ub, vb, Uc int32
	var Ud, Ue, Uf, ht, vc, vd, d0, d1, Ug, ve, Uh, Ui, vf, hu, vg, bc int32
	var Uj, Uk, Ul, Um, hv, Un, hw, Uo, Up, Uq, vh, vi, Ur, Us, vj, hx int32
	var vk, vl, hy, bd, Ut, Uu, Uv, Uw, hz, Ux, hA, Uy, Uz, UA, vm, vn int32
	var UB, UC, vo, hB, vp, vq, hC, be, UD, UE, UF, UG, hD, UH, hE, UI int32
	var UJ, UK, vr, vs, UL, UM, vt, hF, vu, vv, hG, bf, UN, UO, UP, UQ int32
	var hH, UR, US, UT, hI, vw, hJ, UU, UV, UW, vx, vy, UX, UY, vz, hK int32
	var vA, vB, vC, UZ, U0, U1, hL, U2, U3, hM, hN, hO, U4, U5, U6, vD int32
	var U7, U8, vE, vF, hP, vG, vH, hQ, bg, U9, Va, Vb, Vc, hR, Vd, hS int32
	var Ve, Vf, Vg, vI, vJ, Vh, Vi, vK, hT, vL, vM, hU, bh, Vj, Vk, Vl int32
	var Vm, hV, Vn, hW, Vo, Vp, Vq, vN, vO, Vr, Vs, vP, hX, vQ, vR, hY int32
	var bi, Vt, Vu, Vv, Vw, hZ, Vx, h0, Vy, Vz, VA, vS, vT, VB, VC, vU int32
	var h1, vV, vW, h2, bj, VD, VE, VF, VG, h3, VH, h4, VI, VJ, VK, vX int32
	var vY, VL, VM, vZ, h5, v0, v1, h6, bk, VN, VO, VP, VQ, h7, VR, h8 int32
	var VS, VT, VU, v2, v3, VV, VW, v4, h9, v5, v6, ia, bl, VX, VY, VZ int32
	var V0, ib, V1, ic, V2, V3, V4, v7, v8, V5, V6, v9, id, wa, wb, ie int32
	var bm, V7, V8, V9, Wa, ig, Wb, ih, Wc, Wd, We, wc, wd, Wf, Wg, we int32
	var ii, wf, wg, ij, wh, Wh, Wi, Wj, Wk, ik, Wl, wi, Wm, Wn, Wo, Wp int32
	var il, wj, wk, wl, im, wm, wn, wo, Wq, Wr, in, wp, wq, Ws, Wt, Wu int32
	var io, wr, ws, d2, d3, Wv, wt, Ww, Wx, wu, ip, wv, bn, Wy, Wz, WA int32
	var WB, iq, WC, WD, WE, ir, ww, is, WF, WG, WH, wx, wy, WI, WJ, wz int32
	var it, wA, wB, iu, bo, WK, WL, WM, WN, iv, WO, iw, WP, WQ, WR, wC int32
	var wD, WS, WT, wE, ix, wF, wG, iy, bp, WU, WV, WW, WX, iz, WY, iA int32
	var WZ, W0, W1, wH, wI, W2, W3, wJ, iB, wK, wL, iC, bq, W4, W5, W6 int32
	var W7, iD, W8, iE, W9, Xa, Xb, wM, wN, Xc, Xd, wO, iF, wP, wQ, iG int32
	var br, Xe, Xf, Xg, Xh, iH, Xi, iI, Xj, Xk, Xl, wR, wS, Xm, Xn, wT int32
	var iJ, wU, wV, iK, bs, Xo, Xp, Xq, Xr, iL, Xs, iM, Xt, Xu, Xv, wW int32
	var wX, Xw, Xx, wY, iN, wZ, w0, iO, bt, Xy, Xz, XA, XB, iP, XC, iQ int32
	var XD, XE, XF, w1, w2, XG, XH, w3, iR, w4, w5, iS, bu, XI, XJ, XK int32
	var XL, iT, XM, iU, XN, XO, XP, w6, w7, XQ, XR, w8, iV, w9, xa, iW int32
	var bv, XS, XT, XU, XV, iX, XW, XX, XY, iY, xb, iZ, XZ, X0, X1, xc int32
	var xd, X2, X3, xe, i0, xf, xg, i1, bw, X4, X5, X6, X7, i2, X8, X9 int32
	var Ya, i3, xh, i4, Yb, Yc, Yd, xi, xj, Ye, Yf, xk, i5, xl, xm, i6 int32
	var bx, Yg, Yh, Yi, Yj, i7, Yk, Yl, Ym, i8, xn, i9, Yn, Yo, Yp, xo int32
	var xp, Yq, Yr, xq, ja, xr, xs, jb, by, Ys, Yt, Yu, Yv, jc, Yw, jd int32
	var Yx, Yy, Yz, xt, xu, YA, YB, xv, je, xw, xx, jf, bz, YC, YD, YE int32
	var YF, jg, YG, jh, YH, YI, YJ, xy, xz, YK, YL, xA, ji, xB, xC, jj int32
	var xD, YM, YN, YO, YP, jk, YQ, xE, YR, YS, YT, YU, jl, xF, xG, xH int32
	var jm, xI, xJ, jn, d4, YV, xK, YW, YX, xL, jo, xM, bA, YY, YZ, Y0 int32
	var Y1, jp, Y2, Y3, Y4, jq, xN, jr, Y5, Y6, Y7, xO, xP, Y8, Y9, xQ int32
	var js, xR, xS, jt, bB, Za, Zb, Zc, Zd, ju, Ze, jv, Zf, Zg, Zh, xT int32
	var xU, Zi, Zj, xV, jw, xW, xX, jx, bC, Zk, Zl, Zm, Zn, jy, Zo, Zp int32
	var Zq, jz, xY, jA, Zr, Zs, Zt, xZ, x0, Zu, Zv, x1, jB, x2, x3, x4 int32
	var Zw, Zx, Zy, jC, Zz, ZA, jD, jE, jF, ZB, ZC, ZD, x5, ZE, ZF, x6 int32
	var x7, jG, x8, x9, jH, bD, ZG, ZH, ZI, ZJ, jI, ZK, ZL, ZM, jJ, ya int32
	var jK, ZN, ZO, ZP, yb, yc, ZQ, ZR, yd, jL, ye, yf, jM, bE, ZS, ZT int32
	var ZU, ZV, jN, ZW, jO, ZX, ZY, ZZ, yg, yh, Z0, Z1, yi, jP, yj, yk int32
	var jQ, yl, Z2, Z3, Z4, Z5, jR, Z6, ym, Z7, Z8, Z9, aaa, jS, yn, yo int32
	var jT, jU, yp, yq, yr, aab, aac, jV, ys, yt, yu, jW, yv, yw, d5, yx int32
	var aad, yy, yz, jX, yA, yB, d6, aae, jY, D, al, jZ, aaf, yC, aag, aah int32
	var j0, aai, j1, yD, aaj, aak, aal, d7, yE, yF, d8, yG, yH, bF, aam, aan int32
	var aao, aap, G, aaq, aar, aas, aat, j2, yI, j3, aau, aav, aaw, yJ, aax, aay int32
	var yK, yL, yM, yN, bG, aaz, aaA, aaB, aaC, P, aaD, j4, aaE, aaF, aaG, yO int32
	var aaH, aaI, yP, yQ, yR, yS, bH, aaJ, aaK, aaL, aaM, J, aaN, aaO, j5, yT int32
	var j6, aaP, aaQ, aaR, yU, aaS, aaT, yV, yW, yX, aaU, aaV, aaW, aaX, aaY, Q int32
	var aaZ, aa0, j7, yY, yZ, y0, aa1, aa2, y1, aa3, y2, y3, j8, y4, y5, j9 int32
	var y6, y7, ka, y8, y9, kb, d9, aa4, za, aa5, aa6, zb, kc, bI, aa7, aa8 int32
	var aa9, aba, kd, t, zc, abb, ke, abc, abd, abe, zd, ze, abf, abg, zf, kf int32
	var zg, zh, ea, bJ, abh, abi, abj, abk, kg, zi, abl, kh, abm, abn, abo, zj int32
	var zk, abp, abq, zl, ki, zm, zn, eb, bK, abr, abs, abt, abu, kj, zo, abv int32
	var kk, abw, abx, aby, zp, zq, abz, abA, zr, kl, zs, zt, ec, bL, abB, abC int32
	var abD, abE, km, zu, abF, kn, abG, abH, abI, zv, zw, abJ, abK, zx, ko, zy int32
	var zz, ed, bM, abL, abM, abN, abO, kp, zA, abP, kq, abQ, abR, abS, zB, zC int32
	var abT, abU, zD, kr, zE, zF, ee, bN, abV, abW, abX, abY, ks, zG, abZ, kt int32
	var ab0, ab1, ab2, zH, zI, ab3, ab4, zJ, ku, zK, zL, ef, bO, ab5, ab6, ab7 int32
	var ab8, kv, zM, ab9, kw, aca, acb, acc, zN, zO, acd, ace, zP, kx, zQ, zR int32
	var eg, bP, acf, acg, ach, aci, ky, zS, acj, ack, acl, kz, zT, kA, acm, acn int32
	var aco, zU, zV, acp, acq, zW, kB, zX, zY, kC, zZ, acr, acs, act, acu, kD int32
	var z0, acv, z1, z2, acw, acx, acy, acz, kE, z3, z4, z5, kF, z6, z7, z8 int32
	var eh, acA, z9, acB, acC, Aa, kG, bQ, acD, acE, acF, acG, kH, j, Ab, acH int32
	var acI, acJ, kI, Ac, kJ, acK, acL, acM, Ad, Ae, acN, acO, Af, kK, Ag, Ah int32
	var ei, bR, acP, acQ, acR, acS, kL, Ai, acT, kM, acU, acV, acW, Aj, Ak, acX int32
	var acY, Al, kN, Am, An, ej, bS, acZ, ac0, ac1, ac2, kO, Ao, ac3, ac4, ac5 int32
	var kP, Ap, kQ, ac6, ac7, ac8, Aq, Ar, ac9, ada, As, kR, At, Au, ek, bT int32
	var adb, adc, add, ade, kS, Av, adf, kT, adg, adh, adi, Aw, Ax, adj, adk, Ay int32
	var kU, Az, AA, el, bU, adl, adm, adn, ado, kV, AB, adp, kW, adq, adr, ads int32
	var AC, AD, adt, adu, AE, kX, AF, AG, em, bV, adv, adw, adx, ady, kY, AH int32
	var adz, kZ, adA, adB, adC, AI, AJ, adD, adE, AK, k0, AL, AM, en, bW, adF int32
	var adG, adH, adI, k1, AN, adJ, k2, adK, adL, adM, AO, AP, adN, adO, AQ, k3 int32
	var AR, AS, eo, bX, adP, adQ, adR, adS, k4, AT, adT, k5, adU, adV, adW, AU int32
	var AV, adX, adY, AW, k6, AX, AY, ep, bY, adZ, ad0, ad1, ad2, k7, AZ, ad3 int32
	var k8, ad4, ad5, ad6, A0, A1, ad7, ad8, A2, k9, A3, A4, eq, bZ, ad9, aea int32
	var aeb, aec, la, A5, aed, lb, aee, aef, aeg, A6, A7, aeh, aei, A8, lc, A9 int32
	var Ba, b0, ld, b1, aej, aek, ael, aem, am, aen, aeo, aep, aeq, aer, aes, Bb int32
	var Bc, Bd, le, lf, aet, aeu, aev, Be, aew, aex, Bf, lg, Bg, Bh, er, b2 int32
	var aey, aez, aeA, aeB, lh, li, aeC, Bi, aeD, aeE, aeF, Bj, lj, Bk, Bl, aeG int32
	var es, Bm, lk, aeH, aeI, aeJ, Bn, aeK, aeL, Bo, ll, Bp, Bq, b3, lm, b4 int32
	var aeM, aeN, aeO, aeP, an, aeQ, aeR, aeS, aeT, aeU, aeV, Br, Bs, Bt, ln, lo int32
	var aeW, aeX, aeY, Bu, aeZ, ae0, Bv, lp, Bw, Bx, lq, By, ae1, ae2, ae3, ae4 int32
	var lr, Bz, ae5, BA, BB, ae6, ae7, ae8, ae9, ls, BC, BD, BE, lt, BF, BG int32
	var afa, afb, BH, ao, BI, afc, BJ, et, eu, B, lu, BK, BL, BM, lv, BN int32
	var BO, afd, BP, lw, lx, afe, aff, afg, ev, BQ, BR, afh, afi, afj, afk, ly int32
	var afl, g, BS, afm, afn, afo, afp, lz, BT, BU, lA, BV, BW, lB, BX, BY int32
	var BZ, B0, lC, ew, afq, B1, afr, afs, h, aft, afu, B2, B3, B4, afv, afw int32
	var B5, b5, afx, afy, afz, afA, lD, afB, afC, afD, afE, B6, B7, afF, afG, B8 int32
	var lE, B9, Ca, Cb, b6, afH, afI, afJ, afK, lF, afL, afM, afN, afO, Cc, Cd int32
	var afP, afQ, Ce, lG, Cf, Cg, Ch, b7, afR, afS, afT, afU, lH, afV, afW, afX int32
	var afY, Ci, Cj, afZ, af0, Ck, lI, Cl, Cm, Cn, b8, af1, af2, af3, af4, lJ int32
	var af5, af6, af7, af8, Co, Cp, af9, aga, Cq, lK, Cr, Cs, Ct, b9, agb, agc int32
	var agd, age, lL, agf, agg, agh, agi, Cu, Cv, agj, agk, Cw, lM, Cx, Cy, Cz int32
	var ca, agl, agm, agn, ago, lN, agp, agq, agr, ags, CA, CB, agt, agu, CC, lO int32
	var CD, CE, CF, CG, agv, agw, agx, lP, agy, CH, agz, agA, agB, agC, lQ, CI int32
	var CJ, CK, CL, CM, cb, agD, agE, agF, agG, ac, agH, CN, agI, agJ, agK, CO int32
	var CP, lR, CQ, cc, agL, agM, agN, agO, R, agP, agQ, lS, CR, CS, agR, agS int32
	var agT, CT, CU, lT, CV, lU, agU, CW, agV, n, agW, agX, CX, CY, CZ, agY int32
	var agZ, C0, cd, ag0, ag1, ag2, ag3, lV, ag4, ag5, ag6, ag7, C1, C2, ag8, ag9 int32
	var C3, lW, C4, C5, C6, ce, aha, ahb, ahc, ahd, lX, ahe, ahf, ahg, ahh, C7 int32
	var C8, ahi, ahj, C9, lY, Da, Db, Dc, cf, ahk, ahl, ahm, ahn, lZ, aho, ahp int32
	var ahq, ahr, Dd, De, ahs, aht, Df, l1, Dg, Dh, Di, Dj, ahu, ahv, ahw, l2 int32
	var ahx, Dk, ahy, ahz, ahA, ahB, l3, Dl, Dm, Dn, Do, ahC, ahD, l4, ex, ahE int32
	var ahF, ahG, S, ahH, Dp, l5, Dq, Dr, Ds, ahI, Dt, ahJ, Du, ahK, ahL, l6 int32
	var Dv, Dw, Dx, ahM, ahN, ahO, ahP, l7, Dy, Dz, ey, cg, ahQ, ahR, ahS, ahT int32
	var l8, DA, ahU, DB, ahV, ahW, ahX, ahY, l9, DC, DD, ma, ahZ, ah0, mb, mc int32
	var DE, md, DF, DG, ah1, me, mf, DH, ah2, ah3, ah4, mg, DI, DJ, mh, mi int32
	var DK, DL, ah5, ah6, ah7, mj, DM, DN, mk, ml, DO, DP, ah8, ah9, aia, mm int32
	var DQ, DR, ez, mn, aib, aic, ch, mo, aid, aie, aif, DS, DT, DU, DV, aig int32
	var aih, aii, mp, DW, DX, mq, eA, aij, DY, aik, ail, ci, aim, ain, aio, DZ int32
	var aip, aiq, air, ais, D0, mr, cj, F, ait, aiu, aiv, aiw, aix, aiy, aiz, aiA int32
	var ck, aiB, aiC, aiD, aiE, ms, aiF, aiG, D1, mt, D2, aiH, D3, cl, mu, aiI int32
	var aiJ, aiK, D4, D5, aiL, aiM, D6, mv, D7, D8, eB, cm, aiN, aiO, aiP, aiQ int32
	var mw, D9, aiR, aiS, aiT, mx, Ea, my, aiU, aiV, aiW, Eb, Ec, aiX, aiY, Ed int32
	var mz, Ee, Ef, eC, cn, aiZ, ai0, ai1, ai2, mA, Eg, ai3, mB, ai4, ai5, ai6 int32
	var Eh, Ei, ai7, ai8, Ej, mC, Ek, El, eD, co, ai9, aja, ajb, ajc, mD, Em int32
	var ajd, mE, aje, ajf, ajg, En, Eo, ajh, aji, Ep, mF, Eq, Er, eE, cp, ajj int32
	var ajk, ajl, ajm, mG, Es, ajn, mH, ajo, ajp, ajq, Et, Eu, ajr, ajs, Ev, mI int32
	var Ew, Ex, eF, cq, ajt, aju, ajv, ajw, mJ, Ey, ajx, mK, ajy, ajz, ajA, Ez int32
	var EA, ajB, ajC, EB, mL, EC, ED, eG, cr, ajD, ajE, ajF, ajG, mM, EE, ajH int32
	var mN, ajI, ajJ, ajK, EF, EG, ajL, ajM, EH, mO, EI, EJ, mP, ajN, ajO, T int32
	var EK, ajP, ajQ, ajR, ajS, EL, ajT, EM, eH, EN, EO, EP, cs, ajU, EQ, ajV int32
	var ajW, ajX, mQ, ER, ajY, mR, ajZ, aj0, aj1, ES, ET, aj2, aj3, EU, mS, EV int32
	var EW, mT, ct, aj4, aj5, aj6, aj7, mU, EX, aj8, mV, aj9, aka, akb, EY, EZ int32
	var akc, akd, E0, mW, E1, E2, eI, cu, ake, akf, akg, akh, mX, E3, aki, mY int32
	var akj, akk, akl, E4, E5, akm, akn, E6, mZ, E7, E8, eJ, cv, ako, akp, akq int32
	var akr, m0, E9, aks, m1, akt, aku, akv, Fa, Fb, akw, akx, Fc, m2, Fd, Fe int32
	var eK, cw, aky, akz, akA, akB, m3, Ff, akC, akD, akE, m4, Fg, m5, akF, akG int32
	var akH, Fh, Fi, akI, akJ, Fj, Fk, m6, Fl, Fm, Fn, cx, akK, akL, akM, akN int32
	var m7, Fo, Fp, akO, Fq, akP, akQ, akR, Fr, m8, Fs, Ft, akS, eL, Fu, m9 int32
	var akT, akU, akV, Fv, akW, akX, Fw, Fx, s, na, Fy, Fz, nb, akY, akZ, ak0 int32
	var FA, ak1, ak2, FB, U, ak3, FC, ak4, FD, ak5, ak6, nc, eM, FE, FF, nd int32
	var cy, ak7, ak8, ak9, ala, ap, alb, alc, ald, ale, alf, FG, FH, ne, FI, FJ int32
	var nf, ng, nh, alg, alh, ali, FK, alj, alk, FL, ni, FM, FN, cz, nj, cA int32
	var all, alm, aln, alo, aq, alp, alq, alr, als, alt, alu, FO, FP, nk, nl, alv int32
	var alw, alx, FQ, aly, alz, FR, nm, FS, FT, alA, alB, V, FU, alC, alD, alE int32
	var alF, FV, alG, eN, FW, FX, FY, cB, alH, alI, alJ, alK, nn, no, alL, alM int32
	var alN, alO, FZ, np, F0, F1, alP, eO, nq, alQ, alR, alS, F2, alT, alU, F3 int32
	var nr, F4, F5, cC, alV, alW, alX, alY, ns, F6, alZ, nt, al0, al1, al2, F7 int32
	var F8, al3, al4, F9, nu, Ga, Gb, nv, nw, cD, al5, al6, al7, al8, ar, al9 int32
	var ama, amb, amc, amd, ame, Gc, Gd, nx, ny, amf, amg, amh, Ge, ami, amj, Gf int32
	var nz, Gg, Gh, Gi, amk, aml, amm, nA, amn, amo, nB, eP, amp, Gj, amq, Gk int32
	var amr, ams, nC, nD, Gl, Gm, nE, cE, amt, amu, amv, amw, nF, amx, amy, amz int32
	var amA, nG, Gn, Go, nH, Gp, Gq, Gr, nI, nJ, amB, amC, amD, Gs, amE, amF int32
	var Gt, Gu, E, nK, Gv, Gw, Gx, cF, amG, amH, amI, amJ, nL, Gy, amK, nM int32
	var amL, amM, amN, Gz, GA, amO, amP, GB, nN, GC, GD, GE, cG, amQ, amR, amS int32
	var amT, nO, GF, amU, nP, amV, amW, amX, GG, GH, amY, amZ, GI, nQ, GJ, GK int32
	var GL, cH, am0, am1, am2, am3, nR, GM, am4, nS, am5, am6, am7, GN, GO, am8 int32
	var am9, GP, nT, GQ, GR, GS, cI, ana, anb, anc, and, nU, GT, ane, nV, anf int32
	var ang, anh, GU, GV, ani, anj, GW, nW, GX, GY, GZ, ank, anl, anm, ann, nX int32
	var ano, Ha, anp, anq, anr, ans, nY, Hb, Hc, nZ, Hd, He, Hf, cJ, n0, ant int32
	var anu, eQ, anv, n1, Hg, anw, anx, n2, Hh, anz, anA, anB, n3, Hi, Hj, Hk int32
	var anC, n4, Hl, anD, anE, anF, as, anG, W, anH, anI, anJ, anK, anL, anM, eR int32
	var anN, n5, anO, n6, anP, anQ, at, Hm, anR, anS, anT, n7, Hn, Ho, n8, Hp int32
	var Hq, eS, anU, anV, anW, Hr, Hs, n9, Ht, Hu, eT, Hv, anX, oa, anY, ob int32
	var anZ, Hw, au, an0, an1, an2, Hx, Hy, oc, Hz, HA, od, an3, an4, oe, of int32
	var og, an5, an6, av, oh, HB, HC, HD, an7, an8, HE, an9, HF, HG, oi, HH int32
	var cK, aoa, aob, aoc, aod, ad, aoe, HI, aof, aog, aoh, HJ, HK, oj, HL, cL int32
	var aoi, aoj, aok, aol, ae, aom, HM, aon, aoo, aop, HN, HO, aoq, ok, aor, aos int32
	var aot, aou, aov, aow, aox, ol, HP, HQ, aoy, aoz, aoA, om, HR, HS, on, cM int32
	var aoB, aoC, aoD, aoE, oo, aoF, HT, HU, aoG, aoH, aoI, aoJ, op, HV, HW, oq int32
	var aoK, aoL, or, os, HX, ot, HY, ou, HZ, H0, eU, H1, aoM, H2, H3, ov int32
	var H4, H5, ow, aoN, ox, oy, X, eV, aoO, H6, aoP, aoQ, r, aoR, oz, aoS int32
	var aoT, aoU, eW, H7, H8, oA, cN, aoV, aoW, aoX, aoY, oB, aoZ, ao0, ao1, oC int32
	var H9, ao2, ao3, ao4, Ia, Ib, ao5, ao6, Ic, oD, Id, Ie, oE, cO, ao7, ao8 int32
	var ao9, apa, oF, apb, apc, apd, ape, If, Ig, apf, apg, Ih, oG, Ii, Ij, oH int32
	var cP, aph, api, apj, apk, oI, apl, apm, apn, apo, Ik, Il, app, apq, Im, oJ int32
	var In, Io, apr, aps, apt, apu, oK, apv, Ip, apw, apx, apy, apz, oL, Iq, Ir int32
	var Is, It, oM, Iu, Iv, Iw, oN, Ix, Iy, apA, apB, oO, Iz, IA, oP, IB int32
	var IC, eX, ID, apC, IE, eY, eZ, v, oQ, IF, IG, IH, oR, II, IJ, apD int32
	var IK, oS, oT, apE, apF, apG, e0, IL, IM, IN, cQ, apH, apI, apJ, apK, oU int32
	var apL, oV, apM, apN, apO, IO, IP, apP, apQ, IQ, oW, IR, IS, apR, apS, apT int32
	var apU, oX, apV, H, IT, apW, apX, apY, apZ, oY, IU, IV, oZ, IW, IX, o0 int32
	var IY, IZ, I0, I1, ap0, ap1, o1, o2, I2, ap2, aw, ap3, o3, I3, I4, I5 int32
	var ap4, ap5, ap6, I6, I7, o4, e1, ap7, I8, ap8, ap9, w, cR, aqa, I9, aqb int32
	var aqc, aqd, o5, aqe, aqf, aqg, aqh, Ja, Jb, aqi, aqj, Jc, o6, Jd, Je, o7 int32
	var cS, aqk, aql, aqm, aqn, o8, aqo, aqp, aqq, aqr, Jf, Jg, aqs, aqt, o9, aqu int32
	var aqv, Jh, aqw, aqx, pa, e2, aqy, aqz, aqA, aqB, aqC, Ji, aqD, aqE, Jj, pb int32
	var Jk, Jl, Jm, aqF, aqG, aqH, pc, aqI, Jn, aqJ, aqK, aqL, aqM, pd, Jo, Jp int32
	var pe, Jq, Jr, e3, aqN, aqO, ax, e4, Js, Jt, Ju, af, Jv, Jw, Jx, Jy int32
	var aqP, u, Jz, aqQ, JA, aqR, pf, aqS, pg, aqT, aqU, aqV, e5, JB, JC, JD int32
	var cT, aqW, aqX, aqY, aqZ, ph, l, JE, aq0, pi, aq1, aq2, aq3, JF, JG, aq4 int32
	var aq5, JH, pj, JI, JJ, JK, cU, aq6, aq7, aq8, aq9, pk, JL, ara, pl, arb int32
	var arc, ard, JM, JN, are, arf, JO, pm, JP, JQ, JR, cV, arg, arh, ari, arj int32
	var pn, JS, ark, arl, arm, po, JT, pp, arn, aro, arp, JU, JV, arq, arr, JW int32
	var pq, JX, JY, JZ, cW, ars, art, aru, arv, pr, J0, arw, arx, ary, ps, J1 int32
	var pt, arz, arA, arB, J2, J3, arC, arD, J4, pu, J5, J6, arE, arF, arG, arH int32
	var pv, J7, arI, J8, arJ, arK, arL, arM, pw, J9, Ka, px, Kb, Kc, Kd, Ke int32
	var py, Kf, Kg, Kh, cX, arN, arO, arP, arQ, pz, Ki, arR, Kj, arS, arT, arU int32
	var arV, pA, Kk, Kl, Km, cY, arW, arX, arY, arZ, pB, Kn, ar0, Ko, ar1, ar2 int32
	var ar3, ar4, pC, Kp, Kq, Kr, cZ, ar5, ar6, ar7, ar8, pD, Ks, ar9, Kt, asa int32
	var asb, asc, asd, pE, Ku, Kv, Kw, c0, ase, asf, asg, ash, pF, Kx, asi, Ky int32
	var asj, ask, asl, asm, pG, Kz, KA, KB, c1, asn, aso, asp, asq, pH, KC, asr int32
	var KD, ass, ast, asu, asv, pI, KE, KF, KG, c2, asw, asx, asy, asz, pJ, KH int32
	var asA, KI, asB, asC, asD, asE, pK, KJ, KK, KL, pL, KM, KN, asF, asG, asH int32
	var pM, KO, KP, pN, KQ, asI, asJ, asK, asL, c3, asM, asN, asO, asP, pO, KR int32
	var asQ, KS, KT, asR, asS, asT, asU, pP, KU, KV, KW, asV, e6, asW, e7, pQ int32
	var asX, KX, ay, asY, asZ, as0, KY, KZ, pR, K0, K1, as1, as2, pS, K2, K3 int32
	var K4, pT, K5, K6, as3, pU, pV, K7, x, K8, as4, as5, as6, pW, K9, La int32
	var Lb, c4, as7, as8, as9, ata, pX, atb, Lc, atc, atd, ate, atf, pY, Ld, Le int32
	var Lf, c5, atg, ath, ati, atj, pZ, atk, Lg, atl, atm, atn, ato, p0, Lh, Li int32
	var Lj, c6, atp, atq, atr, ats, p1, att, Lk, atu, atv, atw, atx, p2, Ll, Lm int32
	var aty, atz, p3, atA, atB, Ln, p4, Lo, Lp, Lq, c7, atC, atD, Y, atE, Lr int32
	var atF, Ls, atG, atH, p5, Lt, Lu, atI, atJ, az, atK, atL, c8, Lv, atM, Lw int32
	var atN, atO, atP, Lx, Ly, p6, Lz, LA, LB, p7, LC, LD, LE, e8, LF, LG int32
	var p8, LH, LI, atQ, atR, atS, p9, LJ, LK, LL, y, z, atT, atU, atV, e9 int32
	var fa, atW, atX, atY, c9, fb, fc, atZ, at0, at1, LM, C, LN, at2, at3, at4 int32
	var qa, LO, LP, LQ, LR, LS, K, LT, c, d, e, fd, LU, LV, o, p int32
	var q, fe, LW, LX, Z, da, db, ff, LY, LZ, fg, L0, L3, L4, L6, at5 int32
	var Ma, at6, at7, qb, Mb, fh, at8, Mc, Md, at9, aua, aub, auc, aud, aue, Me int32
	var qc int32
	var auf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Mo, Td, Tm, Tv, TE, TN, TW, Ub, Un, Ux, UH, UR, Vd, Vn, Vx, VH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = VR, V1, Wb, Wl, WC, WO, WY, W8, Xi, Xs, XC, XM, XW, X8, Yk, Yw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = YG, YQ, Y2, Ze, Zo, ZK, ZW, Z6, aaq, aas, aaD, aaN, aaZ, abb, abl, abv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abF, abP, abZ, ab9, acj, acv, acH, acT, ac3, adf, adp, adz, adJ, adT, ad3, aed
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aen, aeC, aeQ, ae5, afl, afB, afL, afV, af5, agf, agp, agy, agH, agP, ag4, ahe
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aho, ahx, ahU, aiF, aiR, ai3, ajd, ajn, ajx, ajH, ajY, aj8, aki, aks, akC, akO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = alb, alp, alL, alZ, al9, amx, amK, amU, am4, ane, ano, aoe, aom, aoF, aoZ, apb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = apl, apv, apL, apV, aqe, aqo, aqI, aq0, ara, ark, arw, arI, arR, ar0, ar9, asi
	_, _, _, _, _, _ = asr, asA, asQ, atb, atk, att
	L = 0
	Mf = m.G0
	b = Mf - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	Mg = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[0])))
	if qd == L {
		goto es
	}
	if qd == l0 {
		qc = L
		goto w
	}
	Mh = m.G1
	Mi = m.G6
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)))
	m.Env.PyErr_SetString(m, Mj, Mh+102830)
	a = m.M
	qc = -1
w:
	m.G0 = b + 288
	return qc
es:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	qe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qe {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qe + 1
et:
	qf = m.G1
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[0]))) = l0
	dc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[1]))) = dc
	N = 1
	if dc == 0 {
		K = N
		goto e
	}
	qg = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < qg {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = qg + 1
eu:
	qh = m.G1
	qi = m.Env.PyImport_AddModuleRef(m, qh+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[2]))) = qi
	if qi == 0 {
		K = N
		goto e
	}
	qj = m.G1
	qk = m.Env.PyImport_AddModuleRef(m, qj+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[3]))) = qk
	if qk == 0 {
		K = N
		goto e
	}
	ql = 0
	fi = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[0])))
	Ml = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[2])))
	Mm = m.Env.PyObject_SetAttrString(m, Mk, fi+84169, Ml)
	a = m.M
	if ql <= Mm {
		goto ev
	}
	c = ql
	d = N
	e = 0
a:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fd == 0 {
		o = c
		p = d
		q = e
		goto b
	}
	LU = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < LU {
		o = c
		p = d
		q = e
		goto b
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = LV
	if LV != 0 {
		o = c
		p = d
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	o = c
	p = d
	q = e
b:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fe == 0 {
		Z = o
		da = p
		db = q
		goto i
	}
	LW = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < LW {
		Z = o
		da = p
		db = q
		goto i
	}
	LX = LW + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = LX
	if LX != 0 {
		Z = o
		da = p
		db = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	Z = o
	da = p
	db = q
i:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ff == 0 {
		goto o
	}
	LY = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < LY {
		goto o
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = LZ
	if LZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
o:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fg == 0 {
		goto p
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < L0 {
		goto p
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = L3
	if L3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
p:
	if Z == 0 {
		goto q
	}
	L4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < L4 {
		goto q
	}
	L6 = L4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = L6
	if L6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	at5 = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(at5)+uint32(_consts[0])))
	if Ma == 0 {
		goto ew
	}
	at6 = m.G1
	at7 = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[1])))
	if db^1|base.B2i32(at7 == 0) != 0 {
		fh = Ma
		goto ex
	}
	qb = m.G1
	Fn10080(m, qb+47519, da, qb+2360)
	a = m.M
	Mb = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[0])))
	if Mb == 0 {
		goto f
	}
	fh = Mb
ex:
	at8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(at8)+uint32(_consts[0]))) = 0
	Mc = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < Mc {
		goto f
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = Md
	if Md != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
f:
	aud = m.G1
	aue = *(*int32)(unsafe.Add(a, uint32(aud)+uint32(_consts[0])))
	if aue != 0 {
		goto ey
	}
	Me = -1
ez:
	qc = Me
	goto w
e:
	LT = 0
	c = LT
	d = K
	e = LT
	goto a
ev:
	Mn = m.G7
	fj = *(*int32)(unsafe.Add(a, uint32(Mn)))
	if fj&-65536 == 51314688 {
		goto eA
	}
	qm = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(fj) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(fj)>>(uint(qm)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	fk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fk + 47524
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fk + 46433
	qn = b + 80
	Mo = m.Env.PyOS_snprintf(m, qn, int32(200), fk+68343, b+qm)
	a = m.M
	fl = 0
	Mp = m.Env.PyErr_WarnEx(m, fl, qn, int32(1))
	a = m.M
	if Mp < fl {
		LS = fl
		goto x
	}
eA:
	qo = 0
	Mq = m.G1
	qp = m.Env.PyTuple_New(m, qo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[4]))) = qp
	if qp != 0 {
		goto eB
	}
	c = qo
	d = N
	e = 0
	goto a
x:
	c = LS
	d = 1
	e = 0
	goto a
eB:
	qq = 0
	qr = m.G1
	qs = m.Env.PyBytes_FromStringAndSize(m, qr+104833, qq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[5]))) = qs
	if qs == 0 {
		c = qq
		d = N
		e = 0
		goto a
	}
	qt = 0
	qu = m.G1
	qv = m.Env.PyUnicode_FromStringAndSize(m, qu+104833, qt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[6]))) = qv
	if qv == 0 {
		c = qt
		d = N
		e = 0
		goto a
	}
	qw = 0
	A = m.Env.PyBytes_FromStringAndSize(m, qw, int32(14819))
	a = m.M
	if A == 0 {
		c = qw
		d = N
		e = 0
		goto a
	}
	aA = A + 16
	qx = 0
	qy = qx
	fm = qx
eC:
	Mr = m.G1
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(Mr+536432+fm))))
	ag = qy
	dd = Ms | 65280
	aa = fm + 1
eD:
	if dd&1 == 0 {
		goto eE
	}
	Mt = m.G1
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(Mt+536432+aa))))
	*(*uint8)(unsafe.Add(a, uint32(aA+ag))) = uint8(Mu)
	qz = 1
	df = ag + qz
	dg = aa + qz
eF:
	if 14819 <= uint32(df) {
		goto eG
	}
	if dd&512 == 0 {
		qy = df
		fm = dg
		goto eC
	}
	ag = df
	dd = int32(uint32(dd) >> 1)
	aa = dg
	goto eD
eG:
	if dg != 8786 {
		goto eH
	}
	fr = 0
	fs = fr
	dh = fr
	ft = fr
eI:
	My = m.G1
	Mz = int32(*(*uint16)(unsafe.Add(a, uint32(My+534000+dh))))
	qD = Mz & 1023
	qE = 0
	di = m.Env.PyUnicode_DecodeUTF8(m, aA+fs, qD, qE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	if di == qE {
		dj = di
		goto y
	}
	if uint32(ft) < 76 {
		dj = di
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	MA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dj = MA
y:
	if dj != 0 {
		goto eJ
	}
	qF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qF {
		goto z
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qG
	if qG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	LS = 0
	goto x
eE:
	qA = aa + 2
	Mv = m.G1
	qB = Mv + 536432 + aa
	qC = int32(*(*int8)(unsafe.Add(a, uint32(qB))))
	fn = qC & 255
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(qB+1))))
	if qC <= -1 {
		goto eK
	}
	fo = qA
	de = aB
	fp = fn
A:
	fq = de + 3
	if fq == 0 {
		goto eL
	}
	base.MemoryCopy(m, aA+ag, aA+(ag-(fp+de))+-3, fq)
eL:
	df = fq + ag
	dg = fo
	goto eF
eK:
	if !(base.I32_extend8_s(aB) < 0) {
		fo = qA
		de = aB & 31
		fp = aB<<2&384 + fn
		goto A
	}
	Mw = m.G1
	Mx = int32(*(*uint8)(unsafe.Add(a, uint32(Mw+536432+aa+2))))
	fo = aa + 3
	de = Mx
	fp = aB<<7&16256 + fn
	goto A
B:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	K = LR
	goto e
eH:
	at2 = m.G1
	at3 = m.G6
	at4 = *(*int32)(unsafe.Add(a, uint32(at3)))
	m.Env.PyErr_SetString(m, at4, at2+67512)
	a = m.M
	qa = 1
	LO = *(*int32)(unsafe.Add(a, uint32(A)))
	if LO <= 1073741823 {
		goto eM
	}
	c = 0
	d = qa
	e = 0
	goto a
eN:
	fu = qH
	dk = -468
eO:
	qJ = m.G1
	MC = int32(*(*uint16)(unsafe.Add(a, uint32(qJ+535952+dk+468))))
	qK = MC & 511
	qL = m.Env.PyBytes_FromStringAndSize(m, aA+fu, qK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qJ+960436+dk+3124))) = qL
	if qL != 0 {
		goto eP
	}
	fv = 1
	qM = *(*int32)(unsafe.Add(a, uint32(A)))
	if qM <= 1073741823 {
		goto eQ
	}
	c = 0
	d = fv
	e = 0
	goto a
eJ:
	MB = m.G1
	*(*int32)(unsafe.Add(a, uint32(MB+960436+dh+704))) = dj
	qH = fs + qD
	qI = ft + 1
	if qI != 488 {
		fs = qH
		dh = dh + 4
		ft = qI
		goto eI
	}
	goto eN
eR:
	qQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qQ {
		goto C
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qR
	if qR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	fw = 704
eS:
	fx = 1
	MD = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(MD+960436+fw)))
	MF = m.Env.PyObject_Hash(m, ME)
	a = m.M
	if MF == -1 {
		K = fx
		goto e
	}
	qS = fw + 4
	if qS != 3124 {
		fw = qS
		goto eS
	}
	qT = 0
	MG = m.G1
	qU = m.Env.PyLong_FromLong(m, qT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[7]))) = qU
	if qU != 0 {
		goto eT
	}
	c = qT
	d = fx
	e = 0
	goto a
eP:
	qP = dk + 4
	if qP != 0 {
		fu = fu + qK
		dk = qP
		goto eO
	}
	goto eR
eQ:
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qN
	qO = 0
	if qN == qO {
		LR = fv
		goto B
	}
	c = 0
	d = fv
	e = qO
	goto a
eT:
	MH = m.G1
	qV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[8]))) = qV
	if qV == 0 {
		K = fx
		goto e
	}
	dl = 1
	MI = m.G1
	qW = m.Env.PyLong_FromLong(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[9]))) = qW
	if qW == 0 {
		K = dl
		goto e
	}
	MJ = m.G1
	qX = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[10]))) = qX
	if qX == 0 {
		K = dl
		goto e
	}
	MK = m.G1
	qY = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[11]))) = qY
	if qY == 0 {
		K = dl
		goto e
	}
	aC = 0
	ML = m.Env.PyErr_Occurred(m)
	a = m.M
	if ML != 0 {
		C = aC
		goto c
	}
	qZ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if qZ == 0 {
		goto j
	}
	MM = m.G1
	aD = m.Env.PyUnicode_FromStringAndSize(m, MM+94257, int32(9))
	a = m.M
	if aD == 0 {
		goto j
	}
	aE = m.Env.PyObject_GetItem(m, qZ, aD)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < q0 {
		goto D
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = q1
	if q1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	if aE == 0 {
		goto j
	}
	q2 = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < q3 {
		goto E
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = q4
	if q4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	if q2 == -1 {
		goto j
	}
	MN = m.G1
	*(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[12]))) = q2
eU:
	MQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = MQ
	q6 = 1
	aF = m.Env.PyTuple_Pack(m, q6, b)
	a = m.M
	if aF == 0 {
		goto eV
	}
	q7 = m.G1
	q8 = Fn10066(m, 0, q7+835520, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[13]))) = q8
	q9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < q9 {
		rb = q8
		goto eW
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ra
	if ra != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
eX:
	MR = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[13])))
	rb = MS
eW:
	if rb != 0 {
		goto F
	}
eV:
	MT = m.Env.PyErr_Occurred(m)
	a = m.M
	if MT == 0 {
		goto F
	}
	c = aC
	d = q6
	e = 1
	goto a
c:
	LN = 1
	c = C
	d = LN
	e = LN
	goto a
j:
	q5 = 1
	MO = m.G1
	*(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[12]))) = q5
	MP = m.Env.PyErr_Occurred(m)
	a = m.M
	if MP == 0 {
		goto eU
	}
	c = aC
	d = q5
	e = 1
	goto a
F:
	MU = m.Env.PyErr_Occurred(m)
	a = m.M
	if MU != 0 {
		C = aC
		goto c
	}
	MV = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[14])))
	if MW == 0 {
		goto eY
	}
	fy = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[0])))
	MY = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[15])))
	MZ = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[16])))
	M0 = m.Env.PyObject_SetAttr(m, MX, MY, MZ)
	a = m.M
	if M0 < 0 {
		goto G
	}
eY:
	fz = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fz == 0 {
		C = aC
		goto c
	}
	M1 = m.G1
	M2 = m.Env.PyDict_GetItemString(m, fz, M1+47524)
	a = m.M
	if M2 != 0 {
		goto eZ
	}
	rc = 0
	rd = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[0])))
	M4 = m.Env.PyDict_SetItemString(m, fz, rd+47524, M3)
	a = m.M
	if M4 < rc {
		C = rc
		goto c
	}
eZ:
	re = 0
	M5 = Fn10067(m)
	a = m.M
	if M5 < re {
		C = re
		goto c
	}
	rf = 0
	M6 = Fn10068(m)
	a = m.M
	if M6 < rf {
		C = rf
		goto c
	}
	rg = 0
	M7 = Fn10069(m)
	a = m.M
	if M7 < rg {
		C = rg
		goto c
	}
	rh = 0
	M8 = Fn10070(m)
	a = m.M
	if M8 < rh {
		C = rh
		goto c
	}
	ri = 0
	M9 = Fn10071(m)
	a = m.M
	if M9 < ri {
		C = ri
		goto c
	}
	rj = 0
	Na = Fn10072(m)
	a = m.M
	if Na < rj {
		C = rj
		goto c
	}
	rk = 0
	Nb = Fn10073(m)
	a = m.M
	if Nb < rk {
		C = rk
		goto c
	}
	rl = 0
	Nc = Fn10074(m)
	a = m.M
	if Nc < rl {
		C = rl
		goto c
	}
	rm = 0
	I = 1
	Nd = Fn10075(m)
	a = m.M
	if rm <= Nd {
		goto e0
	}
	c = rm
	d = 1
	e = I
	goto a
G:
	LM = 1
	c = 0
	d = LM
	e = LM
	goto a
e0:
	dm = 0
	Ne = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[17])))
	dn = Fn10076(m, Nf, dm, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	rn = 3
	if dn == dm {
		c = dm
		d = rn
		e = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	ro = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[1])))
	Nh = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[18])))
	Ni = m.Env.PyDict_SetItem(m, Ng, Nh, dn)
	a = m.M
	if !(0 <= Ni) {
		c = 0
		d = rn
		e = I
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rp = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < rp {
		goto H
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = rq
	if rq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
H:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	Nj = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[19])))
	do = Fn10076(m, Nk, aG, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = do
	rr = 4
	if do == aG {
		c = aG
		d = rr
		e = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	rs = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[1])))
	Nm = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[20])))
	Nn = m.Env.PyDict_SetItem(m, Nl, Nm, do)
	a = m.M
	if !(0 <= Nn) {
		c = 0
		d = rr
		e = I
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rt = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < rt {
		goto I
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = ru
	if ru != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
I:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	No = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[21])))
	dp = Fn10076(m, Np, aH, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	rv = 5
	if dp == aH {
		c = aH
		d = rv
		e = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	rw = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[1])))
	Nr = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[21])))
	Ns = m.Env.PyDict_SetItem(m, Nq, Nr, dp)
	a = m.M
	if !(0 <= Ns) {
		c = 0
		d = rv
		e = I
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rx = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < rx {
		goto J
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = ry
	if ry != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
J:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[22])))
	dq = Fn10076(m, Nu, aI, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dq
	rz = 6
	if dq == aI {
		c = aI
		d = rz
		e = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	rA = 0
	rB = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[1])))
	Nw = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[22])))
	Nx = m.Env.PyDict_SetItem(m, Nv, Nw, dq)
	a = m.M
	if Nx < rA {
		c = rA
		d = rz
		e = I
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rC = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < rC {
		goto K
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = rD
	if rD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
K:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	rE = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ny
	ds = 1
	Nz = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[24])))
	dt = Fn10076(m, Nz, b+80, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dt
	fE = 8
	if dt == dr {
		c = dr
		d = fE
		e = ds
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	NA = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[23])))
	fF = Fn10077(m, dt, NB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	if fF == 0 {
		c = dr
		d = fE
		e = ds
		goto a
	}
	rF = 0
	rG = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[1])))
	ND = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[25])))
	NE = m.Env.PyDict_SetItem(m, NC, ND, fF)
	a = m.M
	if NE < rF {
		c = rF
		d = fE
		e = ds
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	rH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < rH {
		goto L
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = rI
	if rI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
L:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < rJ {
		goto M
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = rK
	if rK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
M:
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rL
	rM = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = NF
	du = 1
	NG = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[27])))
	dv = Fn10076(m, NG, b+80, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
	fJ = 9
	if dv == rL {
		c = fH
		d = fJ
		e = du
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dv
	NH = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[26])))
	fK = Fn10077(m, dv, rN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fK
	if fK == 0 {
		c = fH
		d = fJ
		e = du
		goto a
	}
	rO = 0
	NI = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[1])))
	NK = m.Env.PyDict_SetItem(m, NJ, rN, fK)
	a = m.M
	if NK < rO {
		c = rO
		d = fJ
		e = du
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	rP = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < rP {
		goto N
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = rQ
	if rQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
N:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rR = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < rR {
		goto O
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = rS
	if rS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
O:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rT
	rU = m.G1
	NL = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = NL
	dw = 1
	NM = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[29])))
	dx = Fn10076(m, NM, b+80, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	fO = 10
	if dx == rT {
		c = fM
		d = fO
		e = dw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
	NN = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[28])))
	fP = Fn10077(m, dx, NO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fP
	if fP == 0 {
		c = fM
		d = fO
		e = dw
		goto a
	}
	rV = 0
	rW = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[1])))
	NQ = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[30])))
	NR = m.Env.PyDict_SetItem(m, NP, NQ, fP)
	a = m.M
	if NR < rV {
		c = rV
		d = fO
		e = dw
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	rX = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < rX {
		goto P
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = rY
	if rY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rZ = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < rZ {
		goto Q
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = r0
	if r0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
Q:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r1
	aJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10078(m, aJ, b+76, b+64, b+60)
	a = m.M
	r2 = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = NS
	NT = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[32])))
	fS = Fn10076(m, NT, b+80, 1)
	a = m.M
	if fS == r1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fS
	NU = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[31])))
	fT = Fn10077(m, fS, NV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fT
	if fT == 0 {
		goto r
	}
	r3 = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[1])))
	NX = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[33])))
	NY = m.Env.PyDict_SetItem(m, NW, NX, fT)
	a = m.M
	if NY < 0 {
		goto r
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r4 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < r4 {
		goto R
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = r5
	if r5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r6 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < r6 {
		goto S
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = r7
	if r7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
S:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dy
	NZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10064(m, NZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	N0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10064(m, N0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dy
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10064(m, N1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dy
e1:
	k = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ok
	Ol = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ol
	Om = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Om
	On = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = On
	Oo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Oo
	Op = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Op
	Oq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Oq
	Or = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Or
	Os = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Os
	auf = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = auf
	Ot = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Ot
	Ou = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ou
	Ov = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ov
	Ow = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Ow
	Ox = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Ox
	Oy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Oy
	Oz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Oz
	OA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = OA
	OB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = OB
	OC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = OC
	OD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = OD
	OE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = OE
	OF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = OF
	OG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = OG
	OH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = OH
	OI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = OI
	OJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = OJ
	OK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = OK
	OL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = OL
	fZ = Fn10083(m, b+80, 30)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fZ
	i = 1
	sd = 26
	if fZ != 0 {
		goto e2
	}
	c = 0
	d = sd
	e = i
	goto a
k:
	atZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	at0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	at1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10082(m, aJ, atZ, at0, at1)
	a = m.M
	c = fb
	d = fc
	e = 1
	goto a
r:
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, N2)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	N3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, N3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	N4 = m.G3
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)))
	N6 = Fn10079(m, aJ, N5)
	a = m.M
	if N6 == 0 {
		fb = aK
		fc = 12
		goto k
	}
	dz = m.G1
	Fn10080(m, dz+47524, 12, dz+2360)
	a = m.M
	Fn10081(m, aJ, b+72, b+68, b+56)
	a = m.M
	N7 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N7
	fW = 14
	N8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[63])))
	fX = Fn10076(m, N8, b+80, 1)
	a = m.M
	if fX == 0 {
		fb = aK
		fc = fW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fX
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[31])))
	ah = Fn10077(m, fX, Oa)
	a = m.M
	if ah == 0 {
		fb = aK
		fc = fW
		goto k
	}
	r8 = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[1])))
	Oc = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[33])))
	Od = m.Env.PyDict_SetItem(m, Ob, Oc, ah)
	a = m.M
	if !(0 <= Od) {
		fb = ah
		fc = fW
		goto k
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < r9 {
		goto T
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = sa
	if sa != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
T:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sb = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < sb {
		goto U
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = sc
	if sc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
U:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	Oe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, Oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
	Of = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, Of)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	Og = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, Og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dA
	Oh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Oi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Oj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10082(m, aJ, Oh, Oi, Oj)
	a = m.M
	goto e1
e2:
	se = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[1])))
	ON = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[64])))
	OO = m.Env.PyDict_SetItem(m, OM, ON, fZ)
	a = m.M
	if !(0 <= OO) {
		c = 0
		d = sd
		e = i
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sf = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < sf {
		goto V
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = sg
	if sg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
V:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dB
	OP = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[21])))
	aL = Fn10084(m, OQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	f1 = 36
	if aL == dB {
		c = dB
		d = f1
		e = i
		goto a
	}
	OR = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[65])))
	OS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	si = *(*int32)(unsafe.Add(a, uint32(OS)+72))
	if si == 0 {
		goto e3
	}
	OT = m.T0[si].(func(*base.Module, int32, int32) int32)(m, aL, sh)
	a = m.M
	f2 = OT
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f2
	if f2 == 0 {
		c = dB
		d = f1
		e = i
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sj = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < sj {
		goto W
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = sk
	if sk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
W:
	sl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sl
	sm = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[1])))
	OW = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[66])))
	OX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	OY = m.Env.PyDict_SetItem(m, OV, OW, OX)
	a = m.M
	if sl <= OY {
		goto e5
	}
	c = 0
	d = f1
	e = i
	goto a
e3:
	OU = m.Env.PyObject_GetAttr(m, aL, sh)
	a = m.M
	f2 = OU
	goto e4
e5:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sn = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < sn {
		goto X
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = so
	if so != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
X:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dC
	OZ = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[21])))
	aM = Fn10084(m, O0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	f5 = 37
	if aM == dC {
		c = dC
		d = f5
		e = i
		goto a
	}
	O1 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[67])))
	O2 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(O2)+72))
	if sq == 0 {
		goto e6
	}
	O3 = m.T0[sq].(func(*base.Module, int32, int32) int32)(m, aM, sp)
	a = m.M
	f6 = O3
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f6
	if f6 == 0 {
		c = dC
		d = f5
		e = i
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sr = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < sr {
		goto Y
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = ss
	if ss != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
Y:
	st = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = st
	su = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[1])))
	O6 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[68])))
	O7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O8 = m.Env.PyDict_SetItem(m, O5, O6, O7)
	a = m.M
	if st <= O8 {
		goto e8
	}
	c = 0
	d = f5
	e = i
	goto a
e6:
	O4 = m.Env.PyObject_GetAttr(m, aM, sp)
	a = m.M
	f6 = O4
	goto e7
e8:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sv = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < sv {
		goto Z
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = sw
	if sw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
Z:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	O9 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[21])))
	aN = Fn10084(m, Pa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	f9 = 38
	if aN == dD {
		c = dD
		d = f9
		e = i
		goto a
	}
	Pb = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[69])))
	Pc = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(Pc)+72))
	if sy == 0 {
		goto e9
	}
	Pd = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, aN, sx)
	a = m.M
	ga = Pd
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ga
	if ga == 0 {
		c = dD
		d = f9
		e = i
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sz = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < sz {
		goto aa
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = sA
	if sA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
aa:
	sB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sB
	sC = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[1])))
	Pg = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[70])))
	Ph = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Pi = m.Env.PyDict_SetItem(m, Pf, Pg, Ph)
	a = m.M
	if sB <= Pi {
		goto fb
	}
	c = 0
	d = f9
	e = i
	goto a
e9:
	Pe = m.Env.PyObject_GetAttr(m, aN, sx)
	a = m.M
	ga = Pe
	goto fa
fb:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sD = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < sD {
		goto ab
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = sE
	if sE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
ab:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dE
	Pj = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[21])))
	aO = Fn10084(m, Pk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	gd = 39
	if aO == dE {
		c = dE
		d = gd
		e = i
		goto a
	}
	Pl = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[71])))
	Pm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(Pm)+72))
	if sG == 0 {
		goto fc
	}
	Pn = m.T0[sG].(func(*base.Module, int32, int32) int32)(m, aO, sF)
	a = m.M
	ge = Pn
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	if ge == 0 {
		c = dE
		d = gd
		e = i
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sH = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < sH {
		goto ac
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = sI
	if sI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
ac:
	sJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sJ
	sK = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[1])))
	Pq = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[72])))
	Pr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ps = m.Env.PyDict_SetItem(m, Pp, Pq, Pr)
	a = m.M
	if sJ <= Ps {
		goto fe
	}
	c = 0
	d = gd
	e = i
	goto a
fc:
	Po = m.Env.PyObject_GetAttr(m, aO, sF)
	a = m.M
	ge = Po
	goto fd
fe:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sL = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < sL {
		goto ad
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = sM
	if sM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
ad:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dF
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[21])))
	aP = Fn10084(m, Pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	gh = 40
	if aP == dF {
		c = dF
		d = gh
		e = i
		goto a
	}
	Pv = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[73])))
	Pw = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(Pw)+72))
	if sO == 0 {
		goto ff
	}
	Px = m.T0[sO].(func(*base.Module, int32, int32) int32)(m, aP, sN)
	a = m.M
	gi = Px
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gi
	if gi == 0 {
		c = dF
		d = gh
		e = i
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sP = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < sP {
		goto ae
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = sQ
	if sQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ae:
	sR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sR
	sS = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[1])))
	PA = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[74])))
	PB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	PC = m.Env.PyDict_SetItem(m, Pz, PA, PB)
	a = m.M
	if sR <= PC {
		goto fh
	}
	c = 0
	d = gh
	e = i
	goto a
ff:
	Py = m.Env.PyObject_GetAttr(m, aP, sN)
	a = m.M
	gi = Py
	goto fg
fh:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sT = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < sT {
		goto af
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = sU
	if sU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
af:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[21])))
	aQ = Fn10084(m, PE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	gl = 41
	if aQ == dG {
		c = dG
		d = gl
		e = i
		goto a
	}
	PF = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[75])))
	PG = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(PG)+72))
	if sW == 0 {
		goto fi
	}
	PH = m.T0[sW].(func(*base.Module, int32, int32) int32)(m, aQ, sV)
	a = m.M
	gm = PH
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gm
	if gm == 0 {
		c = dG
		d = gl
		e = i
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sX = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < sX {
		goto ag
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = sY
	if sY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
ag:
	sZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sZ
	s0 = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[1])))
	PK = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[75])))
	PL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PM = m.Env.PyDict_SetItem(m, PJ, PK, PL)
	a = m.M
	if sZ <= PM {
		goto fk
	}
	c = 0
	d = gl
	e = i
	goto a
fi:
	PI = m.Env.PyObject_GetAttr(m, aQ, sV)
	a = m.M
	gm = PI
	goto fj
fk:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s1 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < s1 {
		goto ah
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = s2
	if s2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
ah:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dH
	PN = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[21])))
	aR = Fn10084(m, PO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	gq = 42
	if aR == dH {
		c = dH
		d = gq
		e = i
		goto a
	}
	PP = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[76])))
	PQ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(PQ)+72))
	if s4 == 0 {
		goto fl
	}
	PR = m.T0[s4].(func(*base.Module, int32, int32) int32)(m, aR, s3)
	a = m.M
	gr = PR
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gr
	if gr == 0 {
		c = dH
		d = gq
		e = i
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s5 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < s5 {
		goto ai
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = s6
	if s6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
ai:
	s7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s7
	s8 = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[1])))
	PU = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[76])))
	PV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	PW = m.Env.PyDict_SetItem(m, PT, PU, PV)
	a = m.M
	if s7 <= PW {
		goto fn
	}
	c = 0
	d = gq
	e = i
	goto a
fl:
	PS = m.Env.PyObject_GetAttr(m, aR, s3)
	a = m.M
	gr = PS
	goto fm
fn:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s9 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < s9 {
		goto aj
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = ta
	if ta != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
aj:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	PX = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[21])))
	aS = Fn10084(m, PY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	gu = 43
	if aS == dI {
		c = dI
		d = gu
		e = i
		goto a
	}
	PZ = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[34])))
	P0 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	tc = *(*int32)(unsafe.Add(a, uint32(P0)+72))
	if tc == 0 {
		goto fo
	}
	P1 = m.T0[tc].(func(*base.Module, int32, int32) int32)(m, aS, tb)
	a = m.M
	gv = P1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gv
	if gv == 0 {
		c = dI
		d = gu
		e = i
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	td = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < td {
		goto ak
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = te
	if te != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
ak:
	tf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tf
	tg = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[1])))
	P4 = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[34])))
	P5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P6 = m.Env.PyDict_SetItem(m, P3, P4, P5)
	a = m.M
	if tf <= P6 {
		goto fq
	}
	c = 0
	d = gu
	e = i
	goto a
fo:
	P2 = m.Env.PyObject_GetAttr(m, aS, tb)
	a = m.M
	gv = P2
	goto fp
fq:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	th = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < th {
		goto al
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = ti
	if ti != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
al:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dJ
	P7 = m.G1
	P8 = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[21])))
	aT = Fn10084(m, P8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	gy = 44
	if aT == dJ {
		c = dJ
		d = gy
		e = i
		goto a
	}
	P9 = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[77])))
	Qa = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(Qa)+72))
	if tk == 0 {
		goto fr
	}
	Qb = m.T0[tk].(func(*base.Module, int32, int32) int32)(m, aT, tj)
	a = m.M
	gz = Qb
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gz
	if gz == 0 {
		c = dJ
		d = gy
		e = i
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tl = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < tl {
		goto am
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = tm
	if tm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
am:
	tn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tn
	to = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[1])))
	Qe = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[77])))
	Qf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Qg = m.Env.PyDict_SetItem(m, Qd, Qe, Qf)
	a = m.M
	if tn <= Qg {
		goto ft
	}
	c = 0
	d = gy
	e = i
	goto a
fr:
	Qc = m.Env.PyObject_GetAttr(m, aT, tj)
	a = m.M
	gz = Qc
	goto fs
ft:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tp = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < tp {
		goto an
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = tq
	if tq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
an:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	Qh = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[21])))
	aU = Fn10084(m, Qi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	gC = 45
	if aU == dK {
		c = dK
		d = gC
		e = i
		goto a
	}
	Qj = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(Qj)+uint32(_consts[78])))
	Qk = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ts = *(*int32)(unsafe.Add(a, uint32(Qk)+72))
	if ts == 0 {
		goto fu
	}
	Ql = m.T0[ts].(func(*base.Module, int32, int32) int32)(m, aU, tr)
	a = m.M
	gD = Ql
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gD
	if gD == 0 {
		c = dK
		d = gC
		e = i
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tt = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < tt {
		goto ao
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = tu
	if tu != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
ao:
	tv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tv
	tw = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[1])))
	Qo = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[78])))
	Qp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qq = m.Env.PyDict_SetItem(m, Qn, Qo, Qp)
	a = m.M
	if tv <= Qq {
		goto fw
	}
	c = 0
	d = gC
	e = i
	goto a
fu:
	Qm = m.Env.PyObject_GetAttr(m, aU, tr)
	a = m.M
	gD = Qm
	goto fv
fw:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tx = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < tx {
		goto ap
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = ty
	if ty != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
ap:
	tz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tz
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10078(m, aV, b+60, b+64, b+76)
	a = m.M
	Qr = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[21])))
	aW = Fn10084(m, Qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	gG = 47
	if aW == tz {
		ab = gG
		goto g
	}
	Qt = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[79])))
	Qu = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(Qu)+72))
	if tB == 0 {
		goto fx
	}
	Qv = m.T0[tB].(func(*base.Module, int32, int32) int32)(m, aW, tA)
	a = m.M
	gH = Qv
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gH
	if gH == 0 {
		ab = gG
		goto g
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tC = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < tC {
		goto aq
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = tD
	if tD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
aq:
	tE = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[1])))
	Qy = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[79])))
	tF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tF
	Qz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	QA = m.Env.PyDict_SetItem(m, Qx, Qy, Qz)
	a = m.M
	if QA < tF {
		ab = gG
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tG = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < tG {
		goto ar
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = tH
	if tH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
ar:
	tI = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[1])))
	QC = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[80])))
	tJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tJ
	QD = m.G9
	QE = m.Env.PyDict_SetItem(m, QB, QC, QD)
	a = m.M
	if tJ <= QE {
		goto fz
	}
	ab = 48
g:
	QN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10064(m, QN)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	Fn10064(m, ai)
	a = m.M
	QO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, QO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	QP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, QP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	QQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, QQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	QR = m.G4
	QS = *(*int32)(unsafe.Add(a, uint32(QR)))
	QT = Fn10079(m, aV, QS)
	a = m.M
	if QT == ai {
		tN = ab
		goto fA
	}
	dM = m.G1
	Fn10080(m, dM+47524, ab, dM+2360)
	a = m.M
	Fn10081(m, aV, b+68, b+56, b+72)
	a = m.M
	QU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	QV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[80])))
	QW = m.G10
	QX = m.Env.PyDict_SetItem(m, QU, QV, QW)
	a = m.M
	if 0 <= QX {
		goto fB
	}
	tN = 51
fA:
	QY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	QZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10082(m, aV, QY, QZ, Q0)
	a = m.M
	c = 0
	d = tN
	e = i
	goto a
as:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10078(m, aX, b+76, b+64, b+60)
	a = m.M
	Q7 = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[21])))
	aY = Fn10084(m, Q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	if aY == 0 {
		goto s
	}
	Q9 = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[81])))
	Ra = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	tP = *(*int32)(unsafe.Add(a, uint32(Ra)+72))
	if tP == 0 {
		goto fC
	}
	Rb = m.T0[tP].(func(*base.Module, int32, int32) int32)(m, aY, tO)
	a = m.M
	gN = Rb
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gN
	if gN == 0 {
		goto s
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tQ = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < tQ {
		goto at
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = tR
	if tR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
at:
	tS = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[1])))
	Re = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[82])))
	tT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tT
	Rf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rg = m.Env.PyDict_SetItem(m, Rd, Re, Rf)
	a = m.M
	if Rg < tT {
		goto s
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tU = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < tU {
		goto au
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = tV
	if tV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
au:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dN
	Rh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10064(m, Rh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	Ri = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10064(m, Ri)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dN
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10064(m, Rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dN
fE:
	RE = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[21])))
	aZ = Fn10084(m, RF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	if aZ != 0 {
		goto fF
	}
	c = 0
	d = 56
	e = i
	goto a
fx:
	Qw = m.Env.PyObject_GetAttr(m, aW, tA)
	a = m.M
	gH = Qw
	goto fy
fz:
	QF = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[64])))
	gK = Fn10084(m, QG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gK
	tK = 49
	if gK == 0 {
		ab = tK
		goto g
	}
	QH = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[79])))
	QJ = Fn10085(m, gK, QI)
	a = m.M
	if QJ == -1 {
		ab = tK
		goto g
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tL = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < tL {
		goto av
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = tM
	if tM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
av:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	QK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10064(m, QK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	QL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10064(m, QL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	QM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10064(m, QM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	goto as
fB:
	Q1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, Q1)
	a = m.M
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gM
	Q2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, Q2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gM
	Q3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, Q3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gM
	Q4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10082(m, aV, Q4, Q5, Q6)
	a = m.M
	goto as
s:
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10064(m, Rk)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	Fn10064(m, aj)
	a = m.M
	Rl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, Rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	Rm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, Rm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	Rn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, Rn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	Ro = m.G4
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)))
	Rq = Fn10079(m, aX, Rp)
	a = m.M
	if Rq != 0 {
		goto fG
	}
	tW = 53
fH:
	Rv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Rw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Rx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10082(m, aX, Rv, Rw, Rx)
	a = m.M
	c = aj
	d = tW
	e = i
	goto a
fC:
	Rc = m.Env.PyObject_GetAttr(m, aY, tO)
	a = m.M
	gN = Rc
	goto fD
fI:
	Ry = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, Ry)
	a = m.M
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gQ
	Rz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, Rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gQ
	RA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, RA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	RB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	RC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	RD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10082(m, aX, RB, RC, RD)
	a = m.M
	goto fE
fG:
	dO = m.G1
	Fn10080(m, dO+47524, 53, dO+2360)
	a = m.M
	Fn10081(m, aX, b+56, b+72, b+68)
	a = m.M
	Rr = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	Rs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[82])))
	Rt = m.G5
	Ru = m.Env.PyDict_SetItem(m, Rr, Rs, Rt)
	a = m.M
	if 0 <= Ru {
		goto fI
	}
	tW = 55
	goto fH
fF:
	RG = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[83])))
	RH = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(RH)+72))
	if tY == 0 {
		goto fJ
	}
	RI = m.T0[tY].(func(*base.Module, int32, int32) int32)(m, aZ, tX)
	a = m.M
	gR = RI
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gR
	if gR != 0 {
		goto fL
	}
	c9 = 56
l:
	o = 0
	p = c9
	q = 1
	goto b
fJ:
	RJ = m.Env.PyObject_GetAttr(m, aZ, tX)
	a = m.M
	gR = RJ
	goto fK
fL:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tZ = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < tZ {
		goto aw
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = t0
	if t0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
aw:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gT
	gU = 1
	t1 = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[1])))
	RL = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[49])))
	RM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	RN = m.Env.PyDict_SetItem(m, RK, RL, RM)
	a = m.M
	if !(gT <= RN) {
		c = gT
		d = 56
		e = gU
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t2 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < t2 {
		goto ax
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = t3
	if t3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
ax:
	t4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t4
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10078(m, a0, b+60, b+64, b+76)
	a = m.M
	RO = m.G1
	RP = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[21])))
	a1 = Fn10084(m, RP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	if a1 == t4 {
		goto t
	}
	RQ = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[43])))
	RR = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(RR)+72))
	if t6 == 0 {
		goto fM
	}
	RS = m.T0[t6].(func(*base.Module, int32, int32) int32)(m, a1, t5)
	a = m.M
	gW = RS
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gW
	if gW == 0 {
		goto t
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t7 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < t7 {
		goto ay
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = t8
	if t8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
ay:
	t9 = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	RV = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[84])))
	ua = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ua
	RW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	RX = m.Env.PyDict_SetItem(m, RU, RV, RW)
	a = m.M
	if RX < ua {
		goto t
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ub = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < ub {
		goto az
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = uc
	if uc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
az:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	RY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10064(m, RY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dP
	RZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10064(m, RZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dP
	R0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10064(m, R0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dP
fO:
	Sl = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[21])))
	a3 = Fn10084(m, Sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	if a3 != 0 {
		goto fP
	}
	c = 0
	d = 61
	e = gU
	goto a
t:
	R1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10064(m, R1)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	Fn10064(m, a2)
	a = m.M
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, R2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, R3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	R4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, R4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	R5 = m.G4
	R6 = *(*int32)(unsafe.Add(a, uint32(R5)))
	R7 = Fn10079(m, a0, R6)
	a = m.M
	if R7 != 0 {
		goto fQ
	}
	ud = 58
fR:
	Sc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Sd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Se = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10082(m, a0, Sc, Sd, Se)
	a = m.M
	c = 0
	d = ud
	e = gU
	goto a
fM:
	RT = m.Env.PyObject_GetAttr(m, a1, t5)
	a = m.M
	gW = RT
	goto fN
fS:
	Sf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, Sf)
	a = m.M
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gZ
	Sg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, Sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gZ
	Sh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, Sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gZ
	Si = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Sj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Sk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10082(m, a0, Si, Sj, Sk)
	a = m.M
	goto fO
fQ:
	dQ = m.G1
	Fn10080(m, dQ+47524, 58, dQ+2360)
	a = m.M
	Fn10081(m, a0, b+68, b+72, b+56)
	a = m.M
	R8 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	R9 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[84])))
	Sa = m.G5
	Sb = m.Env.PyDict_SetItem(m, R8, R9, Sa)
	a = m.M
	if 0 <= Sb {
		goto fS
	}
	ud = 60
	goto fR
fP:
	Sn = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[40])))
	So = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(So)+72))
	if uf == 0 {
		goto fT
	}
	Sp = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, a3, ue)
	a = m.M
	g0 = Sp
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g0
	if g0 != 0 {
		goto fV
	}
	c9 = 61
	goto l
fT:
	Sq = m.Env.PyObject_GetAttr(m, a3, ue)
	a = m.M
	g0 = Sq
	goto fU
fV:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ug = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < ug {
		goto aA
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = uh
	if uh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
aA:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g2
	ui = 1
	uj = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[1])))
	Ss = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[40])))
	St = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Su = m.Env.PyDict_SetItem(m, Sr, Ss, St)
	a = m.M
	if !(g2 <= Su) {
		c = g2
		d = 61
		e = ui
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uk = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < uk {
		goto aB
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = ul
	if ul != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
aB:
	um = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = um
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[21])))
	g4 = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[0])))
	Sv = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	up = *(*int32)(unsafe.Add(a, uint32(Sv)+76))
	if up == um {
		goto fW
	}
	Sw = m.T0[up].(func(*base.Module, int32, int32, int32) int32)(m, g4, uo, 0)
	a = m.M
	uq = Sw
fX:
	ur = 0
	if ur <= uq {
		goto fY
	}
	c = ur
	d = 62
	e = ui
	goto a
fW:
	Sx = m.Env.PyObject_SetAttr(m, g4, uo, int32(0))
	a = m.M
	uq = Sx
	goto fX
fY:
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10078(m, a4, b+76, b+64, b+60)
	a = m.M
	us = m.G1
	Sy = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Sy
	Sz = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[21])))
	g5 = Fn10076(m, Sz, b+80, 1)
	a = m.M
	if g5 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g5
	SA = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[85])))
	g6 = Fn10077(m, g5, SB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g6
	if g6 == 0 {
		goto u
	}
	ut = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[1])))
	SD = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[52])))
	SE = m.Env.PyDict_SetItem(m, SC, SD, g6)
	a = m.M
	if SE < 0 {
		goto u
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uu = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < uu {
		goto aC
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = uv
	if uv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uw = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < uw {
		goto aD
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = ux
	if ux != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
aD:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dR
	SF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10064(m, SF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dR
	SG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10064(m, SG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR
	SH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10064(m, SH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dR
fZ:
	uE = 0
	f = 1
	uF = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[1])))
	S2 = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[86])))
	S3 = m.G5
	S4 = m.Env.PyDict_SetItem(m, S1, S2, S3)
	a = m.M
	if uE <= S4 {
		goto f0
	}
	c = uE
	d = 74
	e = f
	goto a
m:
	atW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	atX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	atY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10082(m, a4, atW, atX, atY)
	a = m.M
	c = e9
	d = fa
	e = 1
	goto a
u:
	SI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10064(m, SI)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	Fn10064(m, O)
	a = m.M
	SJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, SJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	SK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, SK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	SL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, SL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	SM = m.G3
	SN = *(*int32)(unsafe.Add(a, uint32(SM)))
	SO = Fn10079(m, a4, SN)
	a = m.M
	if SO == 0 {
		e9 = O
		fa = 68
		goto m
	}
	dS = m.G1
	uy = 68
	Fn10080(m, dS+47524, uy, dS+2360)
	a = m.M
	Fn10081(m, a4, b+72, b+56, b+uy)
	a = m.M
	SP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = SP
	g9 = 70
	SQ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[87])))
	ha = Fn10076(m, SQ, b+80, 1)
	a = m.M
	if ha == 0 {
		e9 = O
		fa = g9
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ha
	SR = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[52])))
	ak = Fn10077(m, ha, uz)
	a = m.M
	if ak == 0 {
		e9 = O
		fa = g9
		goto m
	}
	SS = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[1])))
	SU = m.Env.PyDict_SetItem(m, ST, uz, ak)
	a = m.M
	if !(0 <= SU) {
		e9 = ak
		fa = g9
		goto m
	}
	uA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < uA {
		goto aE
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = uB
	if uB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uC = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < uC {
		goto aF
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = uD
	if uD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
aF:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	SV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, SV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dT
	SW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, SW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	SX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, SX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dT
	SY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	SZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10082(m, a4, SY, SZ, S0)
	a = m.M
	goto fZ
f0:
	uG = 0
	uH = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[1])))
	S6 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[88])))
	S7 = m.G5
	S8 = m.Env.PyDict_SetItem(m, S5, S6, S7)
	a = m.M
	if !(uG <= S8) {
		c = uG
		d = 75
		e = f
		goto a
	}
	hc = 0
	a5 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[50])))
	Ta = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[89])))
	Tb = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	Tc = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[90])))
	hd = Fn10086(m, a5+833632, S9, hc, Ta, Tb, Tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hd
	uI = 77
	if hd == hc {
		c = hc
		d = uI
		e = f
		goto a
	}
	Td = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hd)
	a = m.M
	uJ = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[1])))
	Tf = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[50])))
	Tg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Th = m.Env.PyDict_SetItem(m, Te, Tf, Tg)
	a = m.M
	if !(0 <= Th) {
		c = 0
		d = uI
		e = f
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+68))
	uK = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < uK {
		goto aG
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = uL
	if uL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
aG:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dU
	a6 = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[61])))
	Tj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[89])))
	Tk = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	Tl = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[91])))
	hf = Fn10086(m, a6+833648, Ti, dU, Tj, Tk, Tl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hf
	uM = 86
	if hf == dU {
		c = dU
		d = uM
		e = f
		goto a
	}
	Tm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hf)
	a = m.M
	uN = m.G1
	Tn = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[1])))
	To = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[61])))
	Tp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Tq = m.Env.PyDict_SetItem(m, Tn, To, Tp)
	a = m.M
	if !(0 <= Tq) {
		c = 0
		d = uM
		e = f
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	uO = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < uO {
		goto aH
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = uP
	if uP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
aH:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	a7 = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[57])))
	Ts = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[89])))
	Tt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	Tu = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[92])))
	hh = Fn10086(m, a7+833664, Tr, dV, Ts, Tt, Tu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hh
	uQ = 96
	if hh == dV {
		c = dV
		d = uQ
		e = f
		goto a
	}
	Tv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hh)
	a = m.M
	uR = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[1])))
	Tx = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[57])))
	Ty = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Tz = m.Env.PyDict_SetItem(m, Tw, Tx, Ty)
	a = m.M
	if !(0 <= Tz) {
		c = 0
		d = uQ
		e = f
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	uS = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < uS {
		goto aI
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = uT
	if uT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
aI:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	a8 = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[51])))
	TB = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[89])))
	TC = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	TD = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[93])))
	hj = Fn10086(m, a8+833680, TA, dW, TB, TC, TD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hj
	uU = 100
	if hj == dW {
		c = dW
		d = uU
		e = f
		goto a
	}
	TE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hj)
	a = m.M
	uV = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[1])))
	TG = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[51])))
	TH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	TI = m.Env.PyDict_SetItem(m, TF, TG, TH)
	a = m.M
	if !(0 <= TI) {
		c = 0
		d = uU
		e = f
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	uW = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < uW {
		goto aJ
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = uX
	if uX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
aJ:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	a9 = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[62])))
	TK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[89])))
	TL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	TM = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[94])))
	hl = Fn10086(m, a9+833696, TJ, dX, TK, TL, TM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hl
	uY = 109
	if hl == dX {
		c = dX
		d = uY
		e = f
		goto a
	}
	TN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	uZ = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[1])))
	TP = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[62])))
	TQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	TR = m.Env.PyDict_SetItem(m, TO, TP, TQ)
	a = m.M
	if !(0 <= TR) {
		c = 0
		d = uY
		e = f
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u0 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < u0 {
		goto aK
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = u1
	if u1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
aK:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	ba = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[56])))
	TT = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[89])))
	TU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	TV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[95])))
	hn = Fn10086(m, ba+833712, TS, dY, TT, TU, TV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hn
	u2 = 119
	if hn == dY {
		c = dY
		d = u2
		e = f
		goto a
	}
	TW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	u3 = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[1])))
	TY = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[56])))
	TZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	T1 = m.Env.PyDict_SetItem(m, TX, TY, TZ)
	a = m.M
	if !(0 <= T1) {
		c = 0
		d = u2
		e = f
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u4 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < u4 {
		goto aL
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = u5
	if u5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
aL:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hp
	T2 = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[72])))
	hq = Fn10084(m, T3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hq
	u6 = 125
	if hq == hp {
		c = hp
		d = u6
		e = f
		goto a
	}
	u7 = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[1])))
	T5 = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[42])))
	T6 = m.Env.PyDict_SetItem(m, T4, T5, hq)
	a = m.M
	if !(0 <= T6) {
		c = 0
		d = u6
		e = f
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u8 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < u8 {
		goto aM
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = u9
	if u9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
aM:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	bb = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[43])))
	T8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[89])))
	T9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	Ua = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[96])))
	hs = Fn10086(m, bb+833728, T7, dZ, T8, T9, Ua)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hs
	va = 127
	if hs == dZ {
		c = dZ
		d = va
		e = f
		goto a
	}
	Ub = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hs)
	a = m.M
	vb = m.G1
	Uc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[1])))
	Ud = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[43])))
	Ue = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Uf = m.Env.PyDict_SetItem(m, Uc, Ud, Ue)
	a = m.M
	if !(0 <= Uf) {
		c = 0
		d = va
		e = f
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+68))
	vc = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < vc {
		goto aN
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = vd
	if vd != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
aN:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	d1 = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[4])))
	ve = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[97])))
	Uh = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[89])))
	Ui = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[98])))
	vf = Fn10087(m, d0, Ug, ve, ve, Uh, Ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vf
	hu = 140
	if vf == d0 {
		c = d0
		d = hu
		e = f
		goto a
	}
	vg = 0
	bc = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[99])))
	Uk = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[89])))
	Ul = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	Um = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[100])))
	hv = Fn10086(m, bc+833744, Uj, vg, Uk, Ul, Um)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hv
	if hv == 0 {
		c = vg
		d = 150
		e = f
		goto a
	}
	Un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hv)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Uo = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	Up = m.G11
	Uq = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[101])))
	vi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Uo != Up {
		goto f1
	}
	Ur = m.Env.PyDict_SetItem(m, hw, vh, vi)
	a = m.M
	vj = Ur
f2:
	if 0 <= vj {
		goto f3
	}
	c = 0
	d = 150
	e = f
	goto a
f1:
	Us = m.Env.PyObject_SetItem(m, hw, vh, vi)
	a = m.M
	vj = Us
	goto f2
f3:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vk = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < vk {
		goto aO
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = vl
	if vl != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
aO:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hy
	bd = m.G1
	Ut = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[102])))
	Uu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[89])))
	Uv = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	Uw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[103])))
	hz = Fn10086(m, bd+833760, Ut, hy, Uu, Uv, Uw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hz
	if hz == 0 {
		c = hy
		d = 155
		e = f
		goto a
	}
	Ux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hz)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Uy = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	Uz = m.G11
	UA = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[104])))
	vn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Uy != Uz {
		goto f4
	}
	UB = m.Env.PyDict_SetItem(m, hA, vm, vn)
	a = m.M
	vo = UB
f5:
	if 0 <= vo {
		goto f6
	}
	c = 0
	d = 155
	e = f
	goto a
f4:
	UC = m.Env.PyObject_SetItem(m, hA, vm, vn)
	a = m.M
	vo = UC
	goto f5
f6:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vp = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < vp {
		goto aP
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = vq
	if vq != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
aP:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	be = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[105])))
	UE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	UF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	UG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[106])))
	hD = Fn10086(m, be+833776, UD, hC, UE, UF, UG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	if hD == 0 {
		c = hC
		d = 170
		e = f
		goto a
	}
	UH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	UI = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	UJ = m.G11
	UK = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[107])))
	vs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if UI != UJ {
		goto f7
	}
	UL = m.Env.PyDict_SetItem(m, hE, vr, vs)
	a = m.M
	vt = UL
f8:
	if 0 <= vt {
		goto f9
	}
	c = 0
	d = 170
	e = f
	goto a
f7:
	UM = m.Env.PyObject_SetItem(m, hE, vr, vs)
	a = m.M
	vt = UM
	goto f8
f9:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vu = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < vu {
		goto aQ
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = vv
	if vv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
aQ:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	bf = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[108])))
	UO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[89])))
	UP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	UQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[109])))
	hH = Fn10086(m, bf+833792, UN, hG, UO, UP, UQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hH
	if hH == 0 {
		c = hG
		d = 175
		e = f
		goto a
	}
	UR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hH)
	a = m.M
	US = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hI = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(UT)+64)) = hI
	vw = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < vw {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = vw + 1
ga:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	UU = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	UV = m.G11
	UW = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[111])))
	vy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if UU != UV {
		goto gb
	}
	UX = m.Env.PyDict_SetItem(m, hJ, vx, vy)
	a = m.M
	vz = UX
gc:
	if 0 <= vz {
		goto gd
	}
	c = 0
	d = 175
	e = f
	goto a
gb:
	UY = m.Env.PyObject_SetItem(m, hJ, vx, vy)
	a = m.M
	vz = UY
	goto gc
gd:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vA = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < vA {
		goto aR
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = vB
	if vB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
aR:
	vC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vC
	UZ = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	U1 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[111])))
	hL = m.Env.PyObject_GetItem(m, U0, U1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hL
	if hL != 0 {
		hN = hL
		goto aS
	}
	U2 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	U3 = *(*int32)(unsafe.Add(a, uint32(U2)+uint32(_consts[111])))
	hM = Fn10084(m, U3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hM
	if hM != 0 {
		hN = hM
		goto aS
	}
	c = vC
	d = 211
	e = f
	goto a
aS:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	U4 = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	U5 = m.G11
	U6 = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[112])))
	if U4 != U5 {
		goto ge
	}
	U7 = m.Env.PyDict_SetItem(m, hO, vD, hN)
	a = m.M
	vE = U7
gf:
	vF = 0
	if vF <= vE {
		goto gg
	}
	c = vF
	d = 211
	e = f
	goto a
ge:
	U8 = m.Env.PyObject_SetItem(m, hO, vD, hN)
	a = m.M
	vE = U8
	goto gf
gg:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vG = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < vG {
		goto aT
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = vH
	if vH != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
aT:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hQ
	bg = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[113])))
	Va = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	Vb = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	Vc = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[114])))
	hR = Fn10086(m, bg+833808, U9, hQ, Va, Vb, Vc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hR
	if hR == 0 {
		c = hQ
		d = 213
		e = f
		goto a
	}
	Vd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hR)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ve = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	Vf = m.G11
	Vg = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[115])))
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ve != Vf {
		goto gh
	}
	Vh = m.Env.PyDict_SetItem(m, hS, vI, vJ)
	a = m.M
	vK = Vh
gi:
	if 0 <= vK {
		goto gj
	}
	c = 0
	d = 213
	e = f
	goto a
gh:
	Vi = m.Env.PyObject_SetItem(m, hS, vI, vJ)
	a = m.M
	vK = Vi
	goto gi
gj:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vL = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < vL {
		goto aU
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = vM
	if vM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
aU:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	bh = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[116])))
	Vk = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	Vl = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	Vm = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[117])))
	hV = Fn10086(m, bh+833824, Vj, hU, Vk, Vl, Vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	if hV == 0 {
		c = hU
		d = 236
		e = f
		goto a
	}
	Vn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Vo = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	Vp = m.G11
	Vq = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[118])))
	vO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Vo != Vp {
		goto gk
	}
	Vr = m.Env.PyDict_SetItem(m, hW, vN, vO)
	a = m.M
	vP = Vr
gl:
	if 0 <= vP {
		goto gm
	}
	c = 0
	d = 236
	e = f
	goto a
gk:
	Vs = m.Env.PyObject_SetItem(m, hW, vN, vO)
	a = m.M
	vP = Vs
	goto gl
gm:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vQ = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < vQ {
		goto aV
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = vR
	if vR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
aV:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	bi = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[119])))
	Vu = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[89])))
	Vv = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	Vw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[120])))
	hZ = Fn10086(m, bi+833840, Vt, hY, Vu, Vv, Vw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	if hZ == 0 {
		c = hY
		d = 239
		e = f
		goto a
	}
	Vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hZ)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Vy = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	Vz = m.G11
	VA = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[121])))
	vT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Vy != Vz {
		goto gn
	}
	VB = m.Env.PyDict_SetItem(m, h0, vS, vT)
	a = m.M
	vU = VB
gp:
	if 0 <= vU {
		goto gq
	}
	c = 0
	d = 239
	e = f
	goto a
gn:
	VC = m.Env.PyObject_SetItem(m, h0, vS, vT)
	a = m.M
	vU = VC
	goto gp
gq:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vV = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < vV {
		goto aW
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = vW
	if vW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
aW:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h2
	bj = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[122])))
	VE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	VF = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	VG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[123])))
	h3 = Fn10086(m, bj+833856, VD, h2, VE, VF, VG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h3
	if h3 == 0 {
		c = h2
		d = 245
		e = f
		goto a
	}
	VH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h3)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	VI = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	VJ = m.G11
	VK = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[124])))
	vY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if VI != VJ {
		goto gr
	}
	VL = m.Env.PyDict_SetItem(m, h4, vX, vY)
	a = m.M
	vZ = VL
gs:
	if 0 <= vZ {
		goto gt
	}
	c = 0
	d = 245
	e = f
	goto a
gr:
	VM = m.Env.PyObject_SetItem(m, h4, vX, vY)
	a = m.M
	vZ = VM
	goto gs
gt:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v0 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < v0 {
		goto aX
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = v1
	if v1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
aX:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h6
	bk = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[125])))
	VO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[89])))
	VP = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	VQ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[126])))
	h7 = Fn10086(m, bk+833872, VN, h6, VO, VP, VQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	if h7 == 0 {
		c = h6
		d = 249
		e = f
		goto a
	}
	VR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h7)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	VS = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	VT = m.G11
	VU = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[127])))
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if VS != VT {
		goto gu
	}
	VV = m.Env.PyDict_SetItem(m, h8, v2, v3)
	a = m.M
	v4 = VV
gv:
	if 0 <= v4 {
		goto gw
	}
	c = 0
	d = 249
	e = f
	goto a
gu:
	VW = m.Env.PyObject_SetItem(m, h8, v2, v3)
	a = m.M
	v4 = VW
	goto gv
gw:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v5 = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < v5 {
		goto aY
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = v6
	if v6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
aY:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ia
	bl = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[128])))
	VY = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[89])))
	VZ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	V0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[129])))
	ib = Fn10086(m, bl+833888, VX, ia, VY, VZ, V0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ib
	if ib == 0 {
		c = ia
		d = 259
		e = f
		goto a
	}
	V1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ib)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(b)+68))
	V2 = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	V3 = m.G11
	V4 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[130])))
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V2 != V3 {
		goto gx
	}
	V5 = m.Env.PyDict_SetItem(m, ic, v7, v8)
	a = m.M
	v9 = V5
gy:
	if 0 <= v9 {
		goto gz
	}
	c = 0
	d = 259
	e = f
	goto a
gx:
	V6 = m.Env.PyObject_SetItem(m, ic, v7, v8)
	a = m.M
	v9 = V6
	goto gy
gz:
	id = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wa = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < wa {
		goto aZ
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = wb
	if wb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
aZ:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	bm = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[131])))
	V8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[89])))
	V9 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	Wa = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[132])))
	ig = Fn10086(m, bm+833904, V7, ie, V8, V9, Wa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ig
	if ig == 0 {
		c = ie
		d = 264
		e = f
		goto a
	}
	Wb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Wc = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	Wd = m.G11
	We = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[133])))
	wd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Wc != Wd {
		goto gA
	}
	Wf = m.Env.PyDict_SetItem(m, ih, wc, wd)
	a = m.M
	we = Wf
gB:
	if 0 <= we {
		goto gC
	}
	c = 0
	d = 264
	e = f
	goto a
gA:
	Wg = m.Env.PyObject_SetItem(m, ih, wc, wd)
	a = m.M
	we = Wg
	goto gB
gC:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wf = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < wf {
		goto a0
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = wg
	if wg != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
a0:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ij
	wh = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[97])))
	Wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[4])))
	Wj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Wk = m.G8
	ik = Fn10088(m, Wk, Wh, Wi, Wj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	if ik == ij {
		c = ij
		d = hu
		e = f
		goto a
	}
	Wl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ik)
	a = m.M
	wi = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[1])))
	Wn = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[97])))
	Wo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wp = m.Env.PyDict_SetItem(m, Wm, Wn, Wo)
	a = m.M
	if !(0 <= Wp) {
		c = 0
		d = hu
		e = f
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wj = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < wj {
		goto a1
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = wk
	if wk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
a1:
	wl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wl
	im = *(*int32)(unsafe.Add(a, uint32(b)+68))
	wm = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < wm {
		goto a2
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = wn
	if wn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
a2:
	wo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wo
	Wq = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[97])))
	in = Fn10084(m, Wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = in
	wp = 269
	if in == wo {
		c = wl
		d = wp
		e = f
		goto a
	}
	wq = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[1])))
	Wt = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[134])))
	Wu = m.Env.PyDict_SetItem(m, Ws, Wt, in)
	a = m.M
	if !(0 <= Wu) {
		c = 0
		d = wp
		e = f
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+68))
	wr = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < wr {
		goto a3
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = ws
	if ws != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
a3:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d2
	d3 = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[4])))
	wt = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[36])))
	Ww = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[89])))
	Wx = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[135])))
	wu = Fn10087(m, d2, Wv, wt, wt, Ww, Wx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wu
	ip = 272
	if wu == d2 {
		c = d2
		d = ip
		e = f
		goto a
	}
	wv = 0
	bn = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[136])))
	Wz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[89])))
	WA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	WB = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[137])))
	iq = Fn10086(m, bn+833920, Wy, wv, Wz, WA, WB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iq
	if iq == 0 {
		c = wv
		d = 284
		e = f
		goto a
	}
	WC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iq)
	a = m.M
	WD = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ir = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(WE)+64)) = ir
	ww = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < ww {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(ir))) = ww + 1
gD:
	is = *(*int32)(unsafe.Add(a, uint32(b)+68))
	WF = *(*int32)(unsafe.Add(a, uint32(is)+4))
	WG = m.G11
	WH = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[101])))
	wy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if WF != WG {
		goto gE
	}
	WI = m.Env.PyDict_SetItem(m, is, wx, wy)
	a = m.M
	wz = WI
gF:
	if 0 <= wz {
		goto gG
	}
	c = 0
	d = 284
	e = f
	goto a
gE:
	WJ = m.Env.PyObject_SetItem(m, is, wx, wy)
	a = m.M
	wz = WJ
	goto gF
gG:
	it = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wA = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < wA {
		goto a4
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = wB
	if wB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
a4:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iu
	bo = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[139])))
	WL = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[89])))
	WM = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	WN = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[140])))
	iv = Fn10086(m, bo+833936, WK, iu, WL, WM, WN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iv
	if iv == 0 {
		c = iu
		d = 303
		e = f
		goto a
	}
	WO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iv)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	WP = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	WQ = m.G11
	WR = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[107])))
	wD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if WP != WQ {
		goto gH
	}
	WS = m.Env.PyDict_SetItem(m, iw, wC, wD)
	a = m.M
	wE = WS
gI:
	if 0 <= wE {
		goto gJ
	}
	c = 0
	d = 303
	e = f
	goto a
gH:
	WT = m.Env.PyObject_SetItem(m, iw, wC, wD)
	a = m.M
	wE = WT
	goto gI
gJ:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wF = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < wF {
		goto a5
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = wG
	if wG != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
a5:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iy
	bp = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[141])))
	WV = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[89])))
	WW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	WX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[142])))
	iz = Fn10086(m, bp+833952, WU, iy, WV, WW, WX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iz
	if iz == 0 {
		c = iy
		d = 307
		e = f
		goto a
	}
	WY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	WZ = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	W0 = m.G11
	W1 = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[112])))
	wI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if WZ != W0 {
		goto gK
	}
	W2 = m.Env.PyDict_SetItem(m, iA, wH, wI)
	a = m.M
	wJ = W2
gL:
	if 0 <= wJ {
		goto gM
	}
	c = 0
	d = 307
	e = f
	goto a
gK:
	W3 = m.Env.PyObject_SetItem(m, iA, wH, wI)
	a = m.M
	wJ = W3
	goto gL
gM:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wK = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < wK {
		goto a6
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = wL
	if wL != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
a6:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iC
	bq = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[143])))
	W5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[89])))
	W6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	W7 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[144])))
	iD = Fn10086(m, bq+833968, W4, iC, W5, W6, W7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iD
	if iD == 0 {
		c = iC
		d = 310
		e = f
		goto a
	}
	W8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	W9 = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	Xa = m.G11
	Xb = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[118])))
	wN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W9 != Xa {
		goto gN
	}
	Xc = m.Env.PyDict_SetItem(m, iE, wM, wN)
	a = m.M
	wO = Xc
gO:
	if 0 <= wO {
		goto gP
	}
	c = 0
	d = 310
	e = f
	goto a
gN:
	Xd = m.Env.PyObject_SetItem(m, iE, wM, wN)
	a = m.M
	wO = Xd
	goto gO
gP:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wP = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < wP {
		goto a7
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = wQ
	if wQ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
a7:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iG
	br = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[145])))
	Xf = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89])))
	Xg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	Xh = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[146])))
	iH = Fn10086(m, br+833984, Xe, iG, Xf, Xg, Xh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iH
	if iH == 0 {
		c = iG
		d = 313
		e = f
		goto a
	}
	Xi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iH)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Xj = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	Xk = m.G11
	Xl = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[104])))
	wS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Xj != Xk {
		goto gQ
	}
	Xm = m.Env.PyDict_SetItem(m, iI, wR, wS)
	a = m.M
	wT = Xm
gR:
	if 0 <= wT {
		goto gS
	}
	c = 0
	d = 313
	e = f
	goto a
gQ:
	Xn = m.Env.PyObject_SetItem(m, iI, wR, wS)
	a = m.M
	wT = Xn
	goto gR
gS:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wU = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < wU {
		goto a8
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = wV
	if wV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
a8:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iK
	bs = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[147])))
	Xp = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[89])))
	Xq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	Xr = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[148])))
	iL = Fn10086(m, bs+834000, Xo, iK, Xp, Xq, Xr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iL
	if iL == 0 {
		c = iK
		d = 316
		e = f
		goto a
	}
	Xs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iL)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Xt = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	Xu = m.G11
	Xv = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[127])))
	wX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Xt != Xu {
		goto gT
	}
	Xw = m.Env.PyDict_SetItem(m, iM, wW, wX)
	a = m.M
	wY = Xw
gU:
	if 0 <= wY {
		goto gV
	}
	c = 0
	d = 316
	e = f
	goto a
gT:
	Xx = m.Env.PyObject_SetItem(m, iM, wW, wX)
	a = m.M
	wY = Xx
	goto gU
gV:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wZ = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < wZ {
		goto a9
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = w0
	if w0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
a9:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	bt = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[149])))
	Xz = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89])))
	XA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	XB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[150])))
	iP = Fn10086(m, bt+834016, Xy, iO, Xz, XA, XB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iP
	if iP == 0 {
		c = iO
		d = 319
		e = f
		goto a
	}
	XC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iP)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	XD = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	XE = m.G11
	XF = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[124])))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if XD != XE {
		goto gW
	}
	XG = m.Env.PyDict_SetItem(m, iQ, w1, w2)
	a = m.M
	w3 = XG
gX:
	if 0 <= w3 {
		goto gY
	}
	c = 0
	d = 319
	e = f
	goto a
gW:
	XH = m.Env.PyObject_SetItem(m, iQ, w1, w2)
	a = m.M
	w3 = XH
	goto gX
gY:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w4 = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < w4 {
		goto ba
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = w5
	if w5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
ba:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iS
	bu = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[151])))
	XJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[89])))
	XK = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	XL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[152])))
	iT = Fn10086(m, bu+834032, XI, iS, XJ, XK, XL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iT
	if iT == 0 {
		c = iS
		d = 322
		e = f
		goto a
	}
	XM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	XN = *(*int32)(unsafe.Add(a, uint32(iU)+4))
	XO = m.G11
	XP = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[130])))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if XN != XO {
		goto gZ
	}
	XQ = m.Env.PyDict_SetItem(m, iU, w6, w7)
	a = m.M
	w8 = XQ
g0:
	if 0 <= w8 {
		goto g1
	}
	c = 0
	d = 322
	e = f
	goto a
gZ:
	XR = m.Env.PyObject_SetItem(m, iU, w6, w7)
	a = m.M
	w8 = XR
	goto g0
g1:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w9 = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < w9 {
		goto bb
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = xa
	if xa != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
bb:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iW
	bv = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[153])))
	XT = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[89])))
	XU = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	XV = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[154])))
	iX = Fn10086(m, bv+834048, XS, iW, XT, XU, XV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iX
	if iX == 0 {
		c = iW
		d = 331
		e = f
		goto a
	}
	XW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iX)
	a = m.M
	XX = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iY = *(*int32)(unsafe.Add(a, uint32(XX)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(XY)+64)) = iY
	xb = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < xb {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = xb + 1
g2:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	XZ = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	X0 = m.G11
	X1 = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[155])))
	xd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if XZ != X0 {
		goto g3
	}
	X2 = m.Env.PyDict_SetItem(m, iZ, xc, xd)
	a = m.M
	xe = X2
g4:
	if 0 <= xe {
		goto g5
	}
	c = 0
	d = 331
	e = f
	goto a
g3:
	X3 = m.Env.PyObject_SetItem(m, iZ, xc, xd)
	a = m.M
	xe = X3
	goto g4
g5:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xf = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < xf {
		goto bc
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = xg
	if xg != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
bc:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i1
	bw = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[156])))
	X5 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[89])))
	X6 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	X7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[157])))
	i2 = Fn10086(m, bw+834064, X4, i1, X5, X6, X7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i2
	if i2 == 0 {
		c = i1
		d = 380
		e = f
		goto a
	}
	X8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i2)
	a = m.M
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i3 = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(Ya)+64)) = i3
	xh = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < xh {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = xh + 1
g6:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Yb = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	Yc = m.G11
	Yd = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[158])))
	xj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Yb != Yc {
		goto g7
	}
	Ye = m.Env.PyDict_SetItem(m, i4, xi, xj)
	a = m.M
	xk = Ye
g8:
	if 0 <= xk {
		goto g9
	}
	c = 0
	d = 380
	e = f
	goto a
g7:
	Yf = m.Env.PyObject_SetItem(m, i4, xi, xj)
	a = m.M
	xk = Yf
	goto g8
g9:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xl = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < xl {
		goto bd
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = xm
	if xm != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
bd:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i6
	bx = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[159])))
	Yh = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[89])))
	Yi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	Yj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[160])))
	i7 = Fn10086(m, bx+834080, Yg, i6, Yh, Yi, Yj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7
	if i7 == 0 {
		c = i6
		d = 403
		e = f
		goto a
	}
	Yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i8 = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(Ym)+64)) = i8
	xn = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < xn {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = xn + 1
ha:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Yn = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	Yo = m.G11
	Yp = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(Yp)+uint32(_consts[162])))
	xp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Yn != Yo {
		goto hb
	}
	Yq = m.Env.PyDict_SetItem(m, i9, xo, xp)
	a = m.M
	xq = Yq
hc:
	if 0 <= xq {
		goto hd
	}
	c = 0
	d = 403
	e = f
	goto a
hb:
	Yr = m.Env.PyObject_SetItem(m, i9, xo, xp)
	a = m.M
	xq = Yr
	goto hc
hd:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xr = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < xr {
		goto be
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = xs
	if xs != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
be:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jb
	by = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[163])))
	Yt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[89])))
	Yu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	Yv = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[164])))
	jc = Fn10086(m, by+834096, Ys, jb, Yt, Yu, Yv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jc
	if jc == 0 {
		c = jb
		d = 433
		e = f
		goto a
	}
	Yw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jc)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Yx = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	Yy = m.G11
	Yz = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[165])))
	xu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Yx != Yy {
		goto he
	}
	YA = m.Env.PyDict_SetItem(m, jd, xt, xu)
	a = m.M
	xv = YA
hf:
	if 0 <= xv {
		goto hg
	}
	c = 0
	d = 433
	e = f
	goto a
he:
	YB = m.Env.PyObject_SetItem(m, jd, xt, xu)
	a = m.M
	xv = YB
	goto hf
hg:
	je = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xw = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < xw {
		goto bf
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = xx
	if xx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
bf:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jf
	bz = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[166])))
	YD = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89])))
	YE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	YF = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[167])))
	jg = Fn10086(m, bz+834112, YC, jf, YD, YE, YF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg
	if jg == 0 {
		c = jf
		d = 442
		e = f
		goto a
	}
	YG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jg)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	YH = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	YI = m.G11
	YJ = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[168])))
	xz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if YH != YI {
		goto hh
	}
	YK = m.Env.PyDict_SetItem(m, jh, xy, xz)
	a = m.M
	xA = YK
hi:
	if 0 <= xA {
		goto hj
	}
	c = 0
	d = 442
	e = f
	goto a
hh:
	YL = m.Env.PyObject_SetItem(m, jh, xy, xz)
	a = m.M
	xA = YL
	goto hi
hj:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xB = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < xB {
		goto bg
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = xC
	if xC != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
bg:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jj
	xD = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[36])))
	YN = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[4])))
	YO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	YP = m.G8
	jk = Fn10088(m, YP, YM, YN, YO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk
	if jk == jj {
		c = jj
		d = ip
		e = f
		goto a
	}
	YQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jk)
	a = m.M
	xE = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[1])))
	YS = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[36])))
	YT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YU = m.Env.PyDict_SetItem(m, YR, YS, YT)
	a = m.M
	if !(0 <= YU) {
		c = 0
		d = ip
		e = f
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xF = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < xF {
		goto bh
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = xG
	if xG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
bh:
	xH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xH
	jm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	xI = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < xI {
		goto bi
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = xJ
	if xJ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
bi:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jn
	d4 = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[4])))
	xK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[169])))
	YW = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[89])))
	YX = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[170])))
	xL = Fn10087(m, jn, YV, xK, xK, YW, YX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xL
	jo = 454
	if xL == jn {
		c = xH
		d = jo
		e = f
		goto a
	}
	xM = 0
	bA = m.G1
	YY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[171])))
	YZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[89])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[172])))
	jp = Fn10086(m, bA+834128, YY, xM, YZ, Y0, Y1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jp
	if jp == 0 {
		c = xM
		d = 466
		e = f
		goto a
	}
	Y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jp)
	a = m.M
	Y3 = m.G1
	Y4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = *(*int32)(unsafe.Add(a, uint32(Y3)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(Y4)+64)) = jq
	xN = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < xN {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = xN + 1
hk:
	jr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y5 = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	Y6 = m.G11
	Y7 = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[101])))
	xP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y5 != Y6 {
		goto hl
	}
	Y8 = m.Env.PyDict_SetItem(m, jr, xO, xP)
	a = m.M
	xQ = Y8
hm:
	if 0 <= xQ {
		goto hn
	}
	c = 0
	d = 466
	e = f
	goto a
hl:
	Y9 = m.Env.PyObject_SetItem(m, jr, xO, xP)
	a = m.M
	xQ = Y9
	goto hm
hn:
	js = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xR = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < xR {
		goto bj
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = xS
	if xS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
bj:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jt
	bB = m.G1
	Za = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[173])))
	Zb = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[89])))
	Zc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	Zd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[174])))
	ju = Fn10086(m, bB+834144, Za, jt, Zb, Zc, Zd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ju
	if ju == 0 {
		c = jt
		d = 472
		e = f
		goto a
	}
	Ze = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Zf = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	Zg = m.G11
	Zh = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(Zh)+uint32(_consts[104])))
	xU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Zf != Zg {
		goto ho
	}
	Zi = m.Env.PyDict_SetItem(m, jv, xT, xU)
	a = m.M
	xV = Zi
hp:
	if 0 <= xV {
		goto hq
	}
	c = 0
	d = 472
	e = f
	goto a
ho:
	Zj = m.Env.PyObject_SetItem(m, jv, xT, xU)
	a = m.M
	xV = Zj
	goto hp
hq:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xW = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < xW {
		goto bk
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = xX
	if xX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
bk:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jx
	bC = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[175])))
	Zl = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[89])))
	Zm = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	Zn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[176])))
	jy = Fn10086(m, bC+834160, Zk, jx, Zl, Zm, Zn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jy
	if jy == 0 {
		c = jx
		d = 477
		e = f
		goto a
	}
	Zo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jy)
	a = m.M
	Zp = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jz = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(Zq)+64)) = jz
	xY = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < xY {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = xY + 1
hr:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Zr = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	Zs = m.G11
	Zt = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[111])))
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Zr != Zs {
		goto hs
	}
	Zu = m.Env.PyDict_SetItem(m, jA, xZ, x0)
	a = m.M
	x1 = Zu
ht:
	if 0 <= x1 {
		goto hu
	}
	c = 0
	d = 477
	e = f
	goto a
hs:
	Zv = m.Env.PyObject_SetItem(m, jA, xZ, x0)
	a = m.M
	x1 = Zv
	goto ht
hu:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x2 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < x2 {
		goto bl
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = x3
	if x3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
bl:
	x4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x4
	Zw = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Zy = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[111])))
	jC = m.Env.PyObject_GetItem(m, Zx, Zy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jC
	if jC != 0 {
		jE = jC
		goto bm
	}
	Zz = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ZA = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[111])))
	jD = Fn10084(m, ZA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD
	if jD != 0 {
		jE = jD
		goto bm
	}
	c = x4
	d = 522
	e = f
	goto a
bm:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ZB = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	ZC = m.G11
	ZD = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[112])))
	if ZB != ZC {
		goto hv
	}
	ZE = m.Env.PyDict_SetItem(m, jF, x5, jE)
	a = m.M
	x6 = ZE
hw:
	x7 = 0
	if x7 <= x6 {
		goto hx
	}
	c = x7
	d = 522
	e = f
	goto a
hv:
	ZF = m.Env.PyObject_SetItem(m, jF, x5, jE)
	a = m.M
	x6 = ZF
	goto hw
hx:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x8 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < x8 {
		goto bn
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = x9
	if x9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
bn:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH
	bD = m.G1
	ZG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[178])))
	ZH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[89])))
	ZI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[179])))
	jI = Fn10086(m, bD+834176, ZG, jH, ZH, ZI, ZJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jI
	if jI == 0 {
		c = jH
		d = 524
		e = f
		goto a
	}
	ZK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jI)
	a = m.M
	ZL = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jJ = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(ZM)+64)) = jJ
	ya = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < ya {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ya + 1
hy:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ZN = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	ZO = m.G11
	ZP = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[115])))
	yc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ZN != ZO {
		goto hz
	}
	ZQ = m.Env.PyDict_SetItem(m, jK, yb, yc)
	a = m.M
	yd = ZQ
hA:
	if 0 <= yd {
		goto hB
	}
	c = 0
	d = 524
	e = f
	goto a
hz:
	ZR = m.Env.PyObject_SetItem(m, jK, yb, yc)
	a = m.M
	yd = ZR
	goto hA
hB:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ye = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < ye {
		goto bo
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = yf
	if yf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
bo:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jM
	bE = m.G1
	ZS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[180])))
	ZT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[89])))
	ZU = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	ZV = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[181])))
	jN = Fn10086(m, bE+834192, ZS, jM, ZT, ZU, ZV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jN
	if jN == 0 {
		c = jM
		d = 537
		e = f
		goto a
	}
	ZW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jN)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ZX = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	ZY = m.G11
	ZZ = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(ZZ)+uint32(_consts[118])))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ZX != ZY {
		goto hC
	}
	Z0 = m.Env.PyDict_SetItem(m, jO, yg, yh)
	a = m.M
	yi = Z0
hD:
	if 0 <= yi {
		goto hE
	}
	c = 0
	d = 537
	e = f
	goto a
hC:
	Z1 = m.Env.PyObject_SetItem(m, jO, yg, yh)
	a = m.M
	yi = Z1
	goto hD
hE:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yj = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < yj {
		goto bp
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = yk
	if yk != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
bp:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jQ
	yl = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[169])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[4])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z5 = m.G8
	jR = Fn10088(m, Z5, Z2, Z3, Z4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jR
	if jR == jQ {
		c = jQ
		d = jo
		e = f
		goto a
	}
	Z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jR)
	a = m.M
	ym = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[1])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[169])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaa = m.Env.PyDict_SetItem(m, Z7, Z8, Z9)
	a = m.M
	if !(0 <= aaa) {
		c = 0
		d = jo
		e = f
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yn = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < yn {
		goto bq
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = yo
	if yo != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
bq:
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	yp = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < yp {
		goto br
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = yq
	if yq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
br:
	yr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yr
	aab = m.G1
	aac = *(*int32)(unsafe.Add(a, uint32(aab)+uint32(_consts[169])))
	jV = Fn10084(m, aac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jV
	ys = 541
	if jV == yr {
		c = jT
		d = ys
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jV
	yt = 1
	yu = m.Env.PyTuple_FromArray(m, b+80, yt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yu
	if yu == 0 {
		c = jT
		d = ys
		e = yt
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	yv = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < yv {
		goto bs
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = yw
	if yw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
bs:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	yx = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < yx {
		yy = d5
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = yx + 1
	aad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	yy = aad
hF:
	yz = Fn10089(m, yy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yz
	if yz == 0 {
		c9 = 541
		goto l
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	yA = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < yA {
		goto bt
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = yB
	if yB != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
bt:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d6
	aae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jY = Fn10090(m, aae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jY
	D = 1
	al = 541
	if jY == d6 {
		c = d6
		d = al
		e = D
		goto a
	}
	jZ = m.G1
	aaf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	yC = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[44])))
	aag = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[89])))
	aah = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[182])))
	j0 = Fn10087(m, jY, aaf, yC, yC, aag, aah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j0
	if j0 == 0 {
		c = d6
		d = al
		e = D
		goto a
	}
	aai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aai == j1 {
		d7 = j1
		goto hG
	}
	yD = 0
	aaj = m.G1
	aak = m.Env.PyDict_SetItemString(m, j0, aaj+84701, j1)
	a = m.M
	if aak < yD {
		c = yD
		d = al
		e = D
		goto a
	}
	aal = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d7 = aal
hG:
	yE = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < yE {
		goto bu
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = yF
	if yF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bu:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d8
	yG = m.Env.PyList_New(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yG
	if yG == d8 {
		c = d8
		d = al
		e = D
		goto a
	}
	yH = 0
	bF = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[183])))
	aan = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[89])))
	aao = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	aap = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[184])))
	G = Fn10086(m, bF+834208, aam, yH, aan, aao, aap)
	a = m.M
	if G == 0 {
		c = yH
		d = 558
		e = D
		goto a
	}
	aaq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	aar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aas = m.Env.PyList_Append(m, aar, G)
	a = m.M
	aat = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(aat)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = j2
	yI = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < yI {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = yI + 1
hH:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aau = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	aav = m.G11
	aaw = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[101])))
	if aau != aav {
		goto hI
	}
	aax = m.Env.PyDict_SetItem(m, j3, yJ, G)
	a = m.M
	yK = aax
hJ:
	if 0 <= yK {
		goto hK
	}
	c = G
	d = 558
	e = D
	goto a
hI:
	aay = m.Env.PyObject_SetItem(m, j3, yJ, G)
	a = m.M
	yK = aay
	goto hJ
hK:
	yL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yL {
		goto bv
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yM
	if yM != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bv:
	yN = 0
	bG = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[185])))
	aaA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[89])))
	aaB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	aaC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[186])))
	P = Fn10086(m, bG+834224, aaz, yN, aaA, aaB, aaC)
	a = m.M
	if P == 0 {
		c = yN
		d = 562
		e = D
		goto a
	}
	aaD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aaE = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	aaF = m.G11
	aaG = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[104])))
	if aaE != aaF {
		goto hL
	}
	aaH = m.Env.PyDict_SetItem(m, j4, yO, P)
	a = m.M
	yP = aaH
hM:
	if 0 <= yP {
		goto hN
	}
	c = P
	d = 562
	e = D
	goto a
hL:
	aaI = m.Env.PyObject_SetItem(m, j4, yO, P)
	a = m.M
	yP = aaI
	goto hM
hN:
	yQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < yQ {
		goto bw
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = yR
	if yR != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bw:
	yS = 0
	bH = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[187])))
	aaK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[89])))
	aaL = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	aaM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[188])))
	J = Fn10086(m, bH+834240, aaJ, yS, aaK, aaL, aaM)
	a = m.M
	if J == 0 {
		c = yS
		d = 567
		e = D
		goto a
	}
	aaN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	aaO = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = j5
	yT = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < yT {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(j5))) = yT + 1
hO:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aaP = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	aaQ = m.G11
	aaR = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[115])))
	if aaP != aaQ {
		goto hP
	}
	aaS = m.Env.PyDict_SetItem(m, j6, yU, J)
	a = m.M
	yV = aaS
hQ:
	if 0 <= yV {
		goto hR
	}
	c = J
	d = 567
	e = D
	goto a
hP:
	aaT = m.Env.PyObject_SetItem(m, j6, yU, J)
	a = m.M
	yV = aaT
	goto hQ
hR:
	yW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < yW {
		goto bx
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = yX
	if yX != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bx:
	aaU = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aaW = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[44])))
	aaX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aaY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Q = Fn10088(m, aaV, aaW, aaX, aaY)
	a = m.M
	if Q == 0 {
		c = 0
		d = al
		e = D
		goto a
	}
	aaZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	aa0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10091(m, aa0, Q)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yY = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < yY {
		goto by
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = yZ
	if yZ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
by:
	y0 = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[1])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[44])))
	y1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y1
	aa3 = m.Env.PyDict_SetItem(m, aa1, aa2, Q)
	a = m.M
	if !(y1 <= aa3) {
		c = Q
		d = al
		e = D
		goto a
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < y2 {
		goto bz
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = y3
	if y3 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bz:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y4 = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < y4 {
		goto bA
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = y5
	if y5 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y6 = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < y6 {
		goto bB
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = y7
	if y7 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y8 = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < y8 {
		goto bC
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = y9
	if y9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
bC:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kb
	d9 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[4])))
	za = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[41])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[89])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[189])))
	zb = Fn10087(m, kb, aa4, za, za, aa5, aa6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zb
	if zb == 0 {
		o = kb
		p = 586
		q = 1
		goto b
	}
	kc = 0
	bI = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[190])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[89])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	aba = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[191])))
	kd = Fn10086(m, bI+834256, aa7, kc, aa8, aa9, aba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kd
	t = 1
	zc = 597
	if kd == kc {
		c = kc
		d = zc
		e = t
		goto a
	}
	abb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kd)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abc = *(*int32)(unsafe.Add(a, uint32(ke)+4))
	abd = m.G11
	abe = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[101])))
	ze = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if abc != abd {
		goto hS
	}
	abf = m.Env.PyDict_SetItem(m, ke, zd, ze)
	a = m.M
	zf = abf
hT:
	if 0 <= zf {
		goto hU
	}
	c = 0
	d = zc
	e = t
	goto a
hS:
	abg = m.Env.PyObject_SetItem(m, ke, zd, ze)
	a = m.M
	zf = abg
	goto hT
hU:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zg = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < zg {
		goto bD
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = zh
	if zh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
bD:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ea
	bJ = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[192])))
	abi = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[89])))
	abj = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[1])))
	abk = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[193])))
	kg = Fn10086(m, bJ+834272, abh, ea, abi, abj, abk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kg
	zi = 601
	if kg == ea {
		c = ea
		d = zi
		e = t
		goto a
	}
	abl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kg)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abm = *(*int32)(unsafe.Add(a, uint32(kh)+4))
	abn = m.G11
	abo = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[104])))
	zk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if abm != abn {
		goto hV
	}
	abp = m.Env.PyDict_SetItem(m, kh, zj, zk)
	a = m.M
	zl = abp
hW:
	if 0 <= zl {
		goto hX
	}
	c = 0
	d = zi
	e = t
	goto a
hV:
	abq = m.Env.PyObject_SetItem(m, kh, zj, zk)
	a = m.M
	zl = abq
	goto hW
hX:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zm = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < zm {
		goto bE
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = zn
	if zn != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
bE:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb
	bK = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[194])))
	abs = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[89])))
	abt = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[1])))
	abu = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[195])))
	kj = Fn10086(m, bK+834288, abr, eb, abs, abt, abu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kj
	zo = 606
	if kj == eb {
		c = eb
		d = zo
		e = t
		goto a
	}
	abv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kj)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abw = *(*int32)(unsafe.Add(a, uint32(kk)+4))
	abx = m.G11
	aby = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[107])))
	zq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if abw != abx {
		goto hY
	}
	abz = m.Env.PyDict_SetItem(m, kk, zp, zq)
	a = m.M
	zr = abz
hZ:
	if 0 <= zr {
		goto h0
	}
	c = 0
	d = zo
	e = t
	goto a
hY:
	abA = m.Env.PyObject_SetItem(m, kk, zp, zq)
	a = m.M
	zr = abA
	goto hZ
h0:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zs = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < zs {
		goto bF
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = zt
	if zt != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
bF:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ec
	bL = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[196])))
	abC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[89])))
	abD = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[1])))
	abE = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[197])))
	km = Fn10086(m, bL+834304, abB, ec, abC, abD, abE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = km
	zu = 610
	if km == ec {
		c = ec
		d = zu
		e = t
		goto a
	}
	abF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, km)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abG = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	abH = m.G11
	abI = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(abI)+uint32(_consts[198])))
	zw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if abG != abH {
		goto h1
	}
	abJ = m.Env.PyDict_SetItem(m, kn, zv, zw)
	a = m.M
	zx = abJ
h2:
	if 0 <= zx {
		goto h3
	}
	c = 0
	d = zu
	e = t
	goto a
h1:
	abK = m.Env.PyObject_SetItem(m, kn, zv, zw)
	a = m.M
	zx = abK
	goto h2
h3:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zy = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < zy {
		goto bG
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = zz
	if zz != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
bG:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	bM = m.G1
	abL = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[199])))
	abM = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[89])))
	abN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	abO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[200])))
	kp = Fn10086(m, bM+834320, abL, ed, abM, abN, abO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kp
	zA = 614
	if kp == ed {
		c = ed
		d = zA
		e = t
		goto a
	}
	abP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kp)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abQ = *(*int32)(unsafe.Add(a, uint32(kq)+4))
	abR = m.G11
	abS = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(abS)+uint32(_consts[201])))
	zC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if abQ != abR {
		goto h4
	}
	abT = m.Env.PyDict_SetItem(m, kq, zB, zC)
	a = m.M
	zD = abT
h5:
	if 0 <= zD {
		goto h6
	}
	c = 0
	d = zA
	e = t
	goto a
h4:
	abU = m.Env.PyObject_SetItem(m, kq, zB, zC)
	a = m.M
	zD = abU
	goto h5
h6:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zE = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < zE {
		goto bH
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = zF
	if zF != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
bH:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	bN = m.G1
	abV = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[202])))
	abW = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[89])))
	abX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	abY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[203])))
	ks = Fn10086(m, bN+834336, abV, ee, abW, abX, abY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ks
	zG = 625
	if ks == ee {
		c = ee
		d = zG
		e = t
		goto a
	}
	abZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab0 = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	ab1 = m.G11
	ab2 = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(ab2)+uint32(_consts[204])))
	zI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab0 != ab1 {
		goto h7
	}
	ab3 = m.Env.PyDict_SetItem(m, kt, zH, zI)
	a = m.M
	zJ = ab3
h8:
	if 0 <= zJ {
		goto h9
	}
	c = 0
	d = zG
	e = t
	goto a
h7:
	ab4 = m.Env.PyObject_SetItem(m, kt, zH, zI)
	a = m.M
	zJ = ab4
	goto h8
h9:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zK = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < zK {
		goto bI
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = zL
	if zL != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
bI:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ef
	bO = m.G1
	ab5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[205])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[89])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[206])))
	kv = Fn10086(m, bO+834352, ab5, ef, ab6, ab7, ab8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kv
	zM = 636
	if kv == ef {
		c = ef
		d = zM
		e = t
		goto a
	}
	ab9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kv)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aca = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	acb = m.G11
	acc = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[207])))
	zO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aca != acb {
		goto ia
	}
	acd = m.Env.PyDict_SetItem(m, kw, zN, zO)
	a = m.M
	zP = acd
ib:
	if 0 <= zP {
		goto ic
	}
	c = 0
	d = zM
	e = t
	goto a
ia:
	ace = m.Env.PyObject_SetItem(m, kw, zN, zO)
	a = m.M
	zP = ace
	goto ib
ic:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zQ = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < zQ {
		goto bJ
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = zR
	if zR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
bJ:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	bP = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[208])))
	acg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[89])))
	ach = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	aci = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[209])))
	ky = Fn10086(m, bP+834368, acf, eg, acg, ach, aci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ky
	zS = 646
	if ky == eg {
		c = eg
		d = zS
		e = t
		goto a
	}
	acj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ky)
	a = m.M
	ack = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kz = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(acl)+64)) = kz
	zT = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < zT {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(kz))) = zT + 1
id:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acm = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	acn = m.G11
	aco = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(aco)+uint32(_consts[155])))
	zV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if acm != acn {
		goto ie
	}
	acp = m.Env.PyDict_SetItem(m, kA, zU, zV)
	a = m.M
	zW = acp
ig:
	if 0 <= zW {
		goto ih
	}
	c = 0
	d = zS
	e = t
	goto a
ie:
	acq = m.Env.PyObject_SetItem(m, kA, zU, zV)
	a = m.M
	zW = acq
	goto ig
ih:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	zX = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < zX {
		goto bK
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = zY
	if zY != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
bK:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kC
	zZ = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[41])))
	acs = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[4])))
	act = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acu = m.G8
	kD = Fn10088(m, acu, acr, acs, act)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kD
	z0 = 586
	if kD == kC {
		c = kC
		d = z0
		e = t
		goto a
	}
	acv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	z1 = 0
	z2 = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[1])))
	acx = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[41])))
	acy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	acz = m.Env.PyDict_SetItem(m, acw, acx, acy)
	a = m.M
	if acz < z1 {
		c = z1
		d = z0
		e = t
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z3 = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < z3 {
		goto bL
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = z4
	if z4 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
bL:
	z5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z5
	kF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z6 = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < z6 {
		goto bM
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = z7
	if z7 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
bM:
	z8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z8
	eh = m.G1
	acA = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[4])))
	z9 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[46])))
	acB = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[89])))
	acC = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[210])))
	Aa = Fn10087(m, z8, acA, z9, z9, acB, acC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Aa
	if Aa == 0 {
		o = z5
		p = 680
		q = 1
		goto b
	}
	kG = 0
	bQ = m.G1
	acD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[211])))
	acE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[89])))
	acF = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[1])))
	acG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[212])))
	kH = Fn10086(m, bQ+834384, acD, kG, acE, acF, acG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kH
	j = 1
	Ab = 689
	if kH == kG {
		c = kG
		d = Ab
		e = j
		goto a
	}
	acH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kH)
	a = m.M
	acI = m.G1
	acJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kI = *(*int32)(unsafe.Add(a, uint32(acI)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(acJ)+64)) = kI
	Ac = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < Ac {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(kI))) = Ac + 1
ii:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acK = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	acL = m.G11
	acM = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[101])))
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if acK != acL {
		goto ij
	}
	acN = m.Env.PyDict_SetItem(m, kJ, Ad, Ae)
	a = m.M
	Af = acN
ik:
	if 0 <= Af {
		goto il
	}
	c = 0
	d = Ab
	e = j
	goto a
ij:
	acO = m.Env.PyObject_SetItem(m, kJ, Ad, Ae)
	a = m.M
	Af = acO
	goto ik
il:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ag = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < Ag {
		goto bN
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = Ah
	if Ah != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
bN:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ei
	bR = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[214])))
	acQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[89])))
	acR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	acS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[215])))
	kL = Fn10086(m, bR+834400, acP, ei, acQ, acR, acS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kL
	Ai = 707
	if kL == ei {
		c = ei
		d = Ai
		e = j
		goto a
	}
	acT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kL)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acU = *(*int32)(unsafe.Add(a, uint32(kM)+4))
	acV = m.G11
	acW = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[104])))
	Ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if acU != acV {
		goto im
	}
	acX = m.Env.PyDict_SetItem(m, kM, Aj, Ak)
	a = m.M
	Al = acX
in:
	if 0 <= Al {
		goto io
	}
	c = 0
	d = Ai
	e = j
	goto a
im:
	acY = m.Env.PyObject_SetItem(m, kM, Aj, Ak)
	a = m.M
	Al = acY
	goto in
io:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Am = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < Am {
		goto bO
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = An
	if An != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
bO:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	bS = m.G1
	acZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[216])))
	ac0 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[89])))
	ac1 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[1])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[217])))
	kO = Fn10086(m, bS+834416, acZ, ej, ac0, ac1, ac2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kO
	Ao = 714
	if kO == ej {
		c = ej
		d = Ao
		e = j
		goto a
	}
	ac3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kO)
	a = m.M
	ac4 = m.G1
	ac5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kP = *(*int32)(unsafe.Add(a, uint32(ac4)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(ac5)+64)) = kP
	Ap = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Ap {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = Ap + 1
ip:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac6 = *(*int32)(unsafe.Add(a, uint32(kQ)+4))
	ac7 = m.G11
	ac8 = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(ac8)+uint32(_consts[155])))
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac6 != ac7 {
		goto iq
	}
	ac9 = m.Env.PyDict_SetItem(m, kQ, Aq, Ar)
	a = m.M
	As = ac9
ir:
	if 0 <= As {
		goto is
	}
	c = 0
	d = Ao
	e = j
	goto a
iq:
	ada = m.Env.PyObject_SetItem(m, kQ, Aq, Ar)
	a = m.M
	As = ada
	goto ir
is:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	At = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < At {
		goto bP
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = Au
	if Au != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
bP:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ek
	bT = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[218])))
	adc = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[89])))
	add = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	ade = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[219])))
	kS = Fn10086(m, bT+834432, adb, ek, adc, add, ade)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kS
	Av = 744
	if kS == ek {
		c = ek
		d = Av
		e = j
		goto a
	}
	adf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kS)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adg = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	adh = m.G11
	adi = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[220])))
	Ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if adg != adh {
		goto it
	}
	adj = m.Env.PyDict_SetItem(m, kT, Aw, Ax)
	a = m.M
	Ay = adj
iu:
	if 0 <= Ay {
		goto iv
	}
	c = 0
	d = Av
	e = j
	goto a
it:
	adk = m.Env.PyObject_SetItem(m, kT, Aw, Ax)
	a = m.M
	Ay = adk
	goto iu
iv:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Az = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < Az {
		goto bQ
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = AA
	if AA != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
bQ:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	bU = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[221])))
	adm = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[89])))
	adn = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	ado = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[222])))
	kV = Fn10086(m, bU+834448, adl, el, adm, adn, ado)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kV
	AB = 755
	if kV == el {
		c = el
		d = AB
		e = j
		goto a
	}
	adp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kV)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adq = *(*int32)(unsafe.Add(a, uint32(kW)+4))
	adr = m.G11
	ads = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[223])))
	AD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if adq != adr {
		goto iw
	}
	adt = m.Env.PyDict_SetItem(m, kW, AC, AD)
	a = m.M
	AE = adt
ix:
	if 0 <= AE {
		goto iy
	}
	c = 0
	d = AB
	e = j
	goto a
iw:
	adu = m.Env.PyObject_SetItem(m, kW, AC, AD)
	a = m.M
	AE = adu
	goto ix
iy:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AF = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < AF {
		goto bR
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = AG
	if AG != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
bR:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	bV = m.G1
	adv = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[224])))
	adw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[89])))
	adx = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1])))
	ady = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[225])))
	kY = Fn10086(m, bV+834464, adv, em, adw, adx, ady)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kY
	AH = 769
	if kY == em {
		c = em
		d = AH
		e = j
		goto a
	}
	adz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kY)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adA = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	adB = m.G11
	adC = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[226])))
	AJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if adA != adB {
		goto iz
	}
	adD = m.Env.PyDict_SetItem(m, kZ, AI, AJ)
	a = m.M
	AK = adD
iA:
	if 0 <= AK {
		goto iB
	}
	c = 0
	d = AH
	e = j
	goto a
iz:
	adE = m.Env.PyObject_SetItem(m, kZ, AI, AJ)
	a = m.M
	AK = adE
	goto iA
iB:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AL = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < AL {
		goto bS
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = AM
	if AM != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
bS:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = en
	bW = m.G1
	adF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[227])))
	adG = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[89])))
	adH = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	adI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[228])))
	k1 = Fn10086(m, bW+834480, adF, en, adG, adH, adI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k1
	AN = 780
	if k1 == en {
		c = en
		d = AN
		e = j
		goto a
	}
	adJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k1)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adK = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	adL = m.G11
	adM = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[229])))
	AP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if adK != adL {
		goto iC
	}
	adN = m.Env.PyDict_SetItem(m, k2, AO, AP)
	a = m.M
	AQ = adN
iD:
	if 0 <= AQ {
		goto iE
	}
	c = 0
	d = AN
	e = j
	goto a
iC:
	adO = m.Env.PyObject_SetItem(m, k2, AO, AP)
	a = m.M
	AQ = adO
	goto iD
iE:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AR = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < AR {
		goto bT
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = AS
	if AS != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
bT:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eo
	bX = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[230])))
	adQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[89])))
	adR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	adS = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[231])))
	k4 = Fn10086(m, bX+834496, adP, eo, adQ, adR, adS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k4
	AT = 787
	if k4 == eo {
		c = eo
		d = AT
		e = j
		goto a
	}
	adT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k4)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adU = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	adV = m.G11
	adW = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[232])))
	AV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if adU != adV {
		goto iF
	}
	adX = m.Env.PyDict_SetItem(m, k5, AU, AV)
	a = m.M
	AW = adX
iG:
	if 0 <= AW {
		goto iH
	}
	c = 0
	d = AT
	e = j
	goto a
iF:
	adY = m.Env.PyObject_SetItem(m, k5, AU, AV)
	a = m.M
	AW = adY
	goto iG
iH:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AX = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < AX {
		goto bU
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = AY
	if AY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
bU:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	bY = m.G1
	adZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[233])))
	ad0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[89])))
	ad1 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	ad2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[234])))
	k7 = Fn10086(m, bY+834512, adZ, ep, ad0, ad1, ad2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k7
	AZ = 807
	if k7 == ep {
		c = ep
		d = AZ
		e = j
		goto a
	}
	ad3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k7)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad4 = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	ad5 = m.G11
	ad6 = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(ad6)+uint32(_consts[235])))
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad4 != ad5 {
		goto iI
	}
	ad7 = m.Env.PyDict_SetItem(m, k8, A0, A1)
	a = m.M
	A2 = ad7
iJ:
	if 0 <= A2 {
		goto iK
	}
	c = 0
	d = AZ
	e = j
	goto a
iI:
	ad8 = m.Env.PyObject_SetItem(m, k8, A0, A1)
	a = m.M
	A2 = ad8
	goto iJ
iK:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A3 = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < A3 {
		goto bV
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = A4
	if A4 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
bV:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eq
	bZ = m.G1
	ad9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[236])))
	aea = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[89])))
	aeb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	aec = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[237])))
	la = Fn10086(m, bZ+834528, ad9, eq, aea, aeb, aec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = la
	A5 = 817
	if la == eq {
		c = eq
		d = A5
		e = j
		goto a
	}
	aed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, la)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aee = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	aef = m.G11
	aeg = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[238])))
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aee != aef {
		goto iL
	}
	aeh = m.Env.PyDict_SetItem(m, lb, A6, A7)
	a = m.M
	A8 = aeh
iM:
	if 0 <= A8 {
		goto iN
	}
	c = 0
	d = A5
	e = j
	goto a
iL:
	aei = m.Env.PyObject_SetItem(m, lb, A6, A7)
	a = m.M
	A8 = aei
	goto iM
iN:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A9 = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < A9 {
		goto bW
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = Ba
	if Ba != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
bW:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	ld = 823
	b1 = m.G1
	aej = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[239])))
	aek = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[89])))
	ael = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	aem = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[240])))
	am = Fn10086(m, b1+834544, aej, b0, aek, ael, aem)
	a = m.M
	if am == b0 {
		c = b0
		d = ld
		e = j
		goto a
	}
	aen = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	aeo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aeo
	aep = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(aep)+uint32(_consts[241])))
	aer = Fn10092(m, aeq, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aer
	aes = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10064(m, aes)
	a = m.M
	Bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bb
	Bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Bc {
		goto bX
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Bd
	if Bd != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bX:
	le = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if le == 0 {
		c = Bb
		d = ld
		e = j
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aet = *(*int32)(unsafe.Add(a, uint32(lf)+4))
	aeu = m.G11
	aev = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(aev)+uint32(_consts[242])))
	if aet != aeu {
		goto iO
	}
	aew = m.Env.PyDict_SetItem(m, lf, Be, le)
	a = m.M
	Bf = aew
iP:
	if 0 <= Bf {
		goto iQ
	}
	c = 0
	d = ld
	e = j
	goto a
iO:
	aex = m.Env.PyObject_SetItem(m, lf, Be, le)
	a = m.M
	Bf = aex
	goto iP
iQ:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Bg = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < Bg {
		goto bY
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = Bh
	if Bh != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
bY:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = er
	b2 = m.G1
	aey = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[243])))
	aez = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[89])))
	aeA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[1])))
	aeB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[244])))
	lh = Fn10086(m, b2+834560, aey, er, aez, aeA, aeB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lh
	li = 828
	if lh == er {
		c = er
		d = li
		e = j
		goto a
	}
	aeC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lh)
	a = m.M
	Bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Bi
	aeD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aeD
	aeE = m.G1
	aeF = *(*int32)(unsafe.Add(a, uint32(aeE)+uint32(_consts[241])))
	Bj = Fn10092(m, aeF, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Bj
	lj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Bk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < Bk {
		es = Bj
		goto iR
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = Bl
	if Bl != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
iS:
	aeG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	es = aeG
iR:
	Bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bm
	if es == Bm {
		c = Bi
		d = li
		e = j
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aeH = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	aeI = m.G11
	aeJ = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(aeJ)+uint32(_consts[245])))
	if aeH != aeI {
		goto iT
	}
	aeK = m.Env.PyDict_SetItem(m, lk, Bn, es)
	a = m.M
	Bo = aeK
iU:
	if 0 <= Bo {
		goto iV
	}
	c = 0
	d = li
	e = j
	goto a
iT:
	aeL = m.Env.PyObject_SetItem(m, lk, Bn, es)
	a = m.M
	Bo = aeL
	goto iU
iV:
	ll = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Bp = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < Bp {
		goto bZ
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = Bq
	if Bq != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
bZ:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	lm = 837
	b4 = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[246])))
	aeN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
	aeO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	aeP = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[247])))
	an = Fn10086(m, b4+834576, aeM, b3, aeN, aeO, aeP)
	a = m.M
	if an == b3 {
		c = b3
		d = lm
		e = j
		goto a
	}
	aeQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	aeR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aeR
	aeS = m.G1
	aeT = *(*int32)(unsafe.Add(a, uint32(aeS)+uint32(_consts[241])))
	aeU = Fn10092(m, aeT, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aeU
	aeV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10064(m, aeV)
	a = m.M
	Br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Br
	Bs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < Bs {
		goto b0
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = Bt
	if Bt != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b0:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ln == 0 {
		c = Br
		d = lm
		e = j
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aeW = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	aeX = m.G11
	aeY = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(aeY)+uint32(_consts[248])))
	if aeW != aeX {
		goto iW
	}
	aeZ = m.Env.PyDict_SetItem(m, lo, Bu, ln)
	a = m.M
	Bv = aeZ
iX:
	if 0 <= Bv {
		goto iY
	}
	c = 0
	d = lm
	e = j
	goto a
iW:
	ae0 = m.Env.PyObject_SetItem(m, lo, Bu, ln)
	a = m.M
	Bv = ae0
	goto iX
iY:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Bw = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < Bw {
		goto b1
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = Bx
	if Bx != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
b1:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lq
	By = m.G1
	ae1 = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[46])))
	ae2 = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[4])))
	ae3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae4 = m.G8
	lr = Fn10088(m, ae4, ae1, ae2, ae3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lr
	Bz = 680
	if lr == lq {
		c = lq
		d = Bz
		e = j
		goto a
	}
	ae5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lr)
	a = m.M
	BA = 0
	BB = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[1])))
	ae7 = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[46])))
	ae8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae9 = m.Env.PyDict_SetItem(m, ae6, ae7, ae8)
	a = m.M
	if ae9 < BA {
		c = BA
		d = Bz
		e = j
		goto a
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+68))
	BC = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < BC {
		goto b2
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = BD
	if BD != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
b2:
	BE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BE
	lt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BF = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < BF {
		goto b3
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = BG
	if BG != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	afa = m.G6
	afb = *(*int32)(unsafe.Add(a, uint32(afa)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = afb
	BH = 1
	ao = m.Env.PyTuple_FromArray(m, b+80, BH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if ao == 0 {
		o = BE
		p = 843
		q = BH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	BI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < BI {
		BJ = ao
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = BI + 1
	afc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	BJ = afc
iZ:
	et = 1
	eu = 843
	B = Fn10089(m, BJ)
	a = m.M
	if B == 0 {
		c = 0
		d = eu
		e = et
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	BK = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < BK {
		goto b4
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = BL
	if BL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
b4:
	BM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BM
	lv = Fn10090(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lv
	if lv == BM {
		c = B
		d = eu
		e = et
		goto a
	}
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[47])))
	afd = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[89])))
	BP = 0
	lw = Fn10087(m, lv, B, BO, BO, afd, BP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lw
	if lw == BP {
		c = B
		d = eu
		e = et
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == lx {
		ev = lx
		goto i0
	}
	afe = m.G1
	aff = m.Env.PyDict_SetItemString(m, lw, afe+84701, lx)
	a = m.M
	if aff < 0 {
		c = B
		d = eu
		e = et
		goto a
	}
	afg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ev = afg
i0:
	BQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < BQ {
		goto b5
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = BR
	if BR != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	afh = m.G1
	afi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	afj = *(*int32)(unsafe.Add(a, uint32(afh)+uint32(_consts[47])))
	afk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ly = Fn10088(m, afi, afj, B, afk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ly
	if ly == 0 {
		o = B
		p = 843
		q = 1
		goto b
	}
	afl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ly)
	a = m.M
	g = 1
	BS = m.G1
	afm = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[1])))
	afn = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[47])))
	afo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afp = m.Env.PyDict_SetItem(m, afm, afn, afo)
	a = m.M
	if !(0 <= afp) {
		c = B
		d = 843
		e = g
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BT = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < BT {
		goto b6
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = BU
	if BU != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	lA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	BV = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < BV {
		goto b7
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = BW
	if BW != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	lB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	BX = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < BX {
		goto b8
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = BY
	if BY != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	BZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < BZ {
		goto b9
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = B0
	if B0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
b9:
	lC = 849
	ew = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[4])))
	B1 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[58])))
	afr = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[89])))
	afs = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[249])))
	h = Fn10087(m, 0, afq, B1, B1, afr, afs)
	a = m.M
	if h == 0 {
		c = 0
		d = lC
		e = g
		goto a
	}
	aft = *(*int32)(unsafe.Add(a, uint32(h)+4))
	afu = m.G11
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[250])))
	B4 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[251])))
	if aft != afu {
		goto i1
	}
	afv = m.Env.PyDict_SetItem(m, h, B4, B3)
	a = m.M
	B5 = afv
i2:
	if 0 <= B5 {
		goto i3
	}
	c = h
	d = 866
	e = g
	goto a
i1:
	afw = m.Env.PyObject_SetItem(m, h, B4, B3)
	a = m.M
	B5 = afw
	goto i2
i3:
	b5 = m.G1
	afx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[252])))
	afy = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[89])))
	afz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	afA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[253])))
	lD = Fn10086(m, b5+834592, afx, 0, afy, afz, afA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lD
	if lD == 0 {
		c = h
		d = 868
		e = g
		goto a
	}
	afB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lD)
	a = m.M
	afC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	afD = m.G11
	afE = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(afE)+uint32(_consts[101])))
	B7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if afC != afD {
		goto i4
	}
	afF = m.Env.PyDict_SetItem(m, h, B6, B7)
	a = m.M
	B8 = afF
i5:
	if 0 <= B8 {
		goto i6
	}
	c = h
	d = 868
	e = g
	goto a
i4:
	afG = m.Env.PyObject_SetItem(m, h, B6, B7)
	a = m.M
	B8 = afG
	goto i5
i6:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B9 = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < B9 {
		goto ca
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = Ca
	if Ca != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
ca:
	Cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cb
	b6 = m.G1
	afH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[254])))
	afI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[89])))
	afJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	afK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[255])))
	lF = Fn10086(m, b6+834608, afH, Cb, afI, afJ, afK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lF
	if lF == 0 {
		c = h
		d = 872
		e = g
		goto a
	}
	afL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lF)
	a = m.M
	afM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	afN = m.G11
	afO = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(afO)+uint32(_consts[256])))
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if afM != afN {
		goto i7
	}
	afP = m.Env.PyDict_SetItem(m, h, Cc, Cd)
	a = m.M
	Ce = afP
i8:
	if 0 <= Ce {
		goto i9
	}
	c = h
	d = 872
	e = g
	goto a
i7:
	afQ = m.Env.PyObject_SetItem(m, h, Cc, Cd)
	a = m.M
	Ce = afQ
	goto i8
i9:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Cf = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < Cf {
		goto cb
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = Cg
	if Cg != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
cb:
	Ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ch
	b7 = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[257])))
	afS = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[89])))
	afT = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	afU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[258])))
	lH = Fn10086(m, b7+834624, afR, Ch, afS, afT, afU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lH
	if lH == 0 {
		c = h
		d = 875
		e = g
		goto a
	}
	afV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lH)
	a = m.M
	afW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	afX = m.G11
	afY = m.G1
	Ci = *(*int32)(unsafe.Add(a, uint32(afY)+uint32(_consts[259])))
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if afW != afX {
		goto ja
	}
	afZ = m.Env.PyDict_SetItem(m, h, Ci, Cj)
	a = m.M
	Ck = afZ
jb:
	if 0 <= Ck {
		goto jc
	}
	c = h
	d = 875
	e = g
	goto a
ja:
	af0 = m.Env.PyObject_SetItem(m, h, Ci, Cj)
	a = m.M
	Ck = af0
	goto jb
jc:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Cl = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < Cl {
		goto cc
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = Cm
	if Cm != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
cc:
	Cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cn
	b8 = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[260])))
	af2 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[89])))
	af3 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	af4 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[261])))
	lJ = Fn10086(m, b8+834640, af1, Cn, af2, af3, af4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lJ
	if lJ == 0 {
		c = h
		d = 879
		e = g
		goto a
	}
	af5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lJ)
	a = m.M
	af6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af7 = m.G11
	af8 = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(af8)+uint32(_consts[262])))
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af6 != af7 {
		goto jd
	}
	af9 = m.Env.PyDict_SetItem(m, h, Co, Cp)
	a = m.M
	Cq = af9
je:
	if 0 <= Cq {
		goto jf
	}
	c = h
	d = 879
	e = g
	goto a
jd:
	aga = m.Env.PyObject_SetItem(m, h, Co, Cp)
	a = m.M
	Cq = aga
	goto je
jf:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Cr = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < Cr {
		goto cd
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = Cs
	if Cs != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
cd:
	Ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ct
	b9 = m.G1
	agb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[263])))
	agc = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[89])))
	agd = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	age = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[264])))
	lL = Fn10086(m, b9+834656, agb, Ct, agc, agd, age)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lL
	if lL == 0 {
		c = h
		d = 887
		e = g
		goto a
	}
	agf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lL)
	a = m.M
	agg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	agh = m.G11
	agi = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(agi)+uint32(_consts[265])))
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if agg != agh {
		goto jg
	}
	agj = m.Env.PyDict_SetItem(m, h, Cu, Cv)
	a = m.M
	Cw = agj
jh:
	if 0 <= Cw {
		goto ji
	}
	c = h
	d = 887
	e = g
	goto a
jg:
	agk = m.Env.PyObject_SetItem(m, h, Cu, Cv)
	a = m.M
	Cw = agk
	goto jh
ji:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Cx = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < Cx {
		goto ce
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = Cy
	if Cy != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
ce:
	Cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cz
	ca = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[266])))
	agm = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[89])))
	agn = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	ago = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[267])))
	lN = Fn10086(m, ca+834672, agl, Cz, agm, agn, ago)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lN
	if lN == 0 {
		c = h
		d = 895
		e = g
		goto a
	}
	agp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lN)
	a = m.M
	agq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	agr = m.G11
	ags = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[268])))
	CB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if agq != agr {
		goto jj
	}
	agt = m.Env.PyDict_SetItem(m, h, CA, CB)
	a = m.M
	CC = agt
jk:
	if 0 <= CC {
		goto jl
	}
	c = h
	d = 895
	e = g
	goto a
jj:
	agu = m.Env.PyObject_SetItem(m, h, CA, CB)
	a = m.M
	CC = agu
	goto jk
jl:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	CD = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < CD {
		goto cf
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = CE
	if CE != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
cf:
	CF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CF
	CG = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[58])))
	agw = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[4])))
	agx = m.G8
	lP = Fn10088(m, agx, agv, agw, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lP
	if lP == CF {
		c = h
		d = lC
		e = g
		goto a
	}
	agy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lP)
	a = m.M
	CH = m.G1
	agz = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[1])))
	agA = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[58])))
	agB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	agC = m.Env.PyDict_SetItem(m, agz, agA, agB)
	a = m.M
	if agC < 0 {
		c = h
		d = lC
		e = g
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	CI = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < CI {
		goto cg
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = CJ
	if CJ != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	CK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < CK {
		goto ch
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = CL
	if CL != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ch:
	CM = 904
	cb = m.G1
	agD = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[59])))
	agE = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[89])))
	agF = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	agG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[269])))
	ac = Fn10086(m, cb+834688, agD, 0, agE, agF, agG)
	a = m.M
	if ac == 0 {
		c = 0
		d = CM
		e = g
		goto a
	}
	agH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	CN = m.G1
	agI = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[1])))
	agJ = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[59])))
	agK = m.Env.PyDict_SetItem(m, agI, agJ, ac)
	a = m.M
	if !(0 <= agK) {
		c = ac
		d = CM
		e = g
		goto a
	}
	CO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < CO {
		goto ci
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = CP
	if CP != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ci:
	lR = 0
	CQ = 937
	cc = m.G1
	agL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[60])))
	agM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[89])))
	agN = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	agO = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[270])))
	R = Fn10086(m, cc+834704, agL, lR, agM, agN, agO)
	a = m.M
	if R == lR {
		c = lR
		d = CQ
		e = g
		goto a
	}
	agP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	agQ = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(agQ)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = lS
	CR = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < CR {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(lS))) = CR + 1
jm:
	CS = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[1])))
	agS = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[60])))
	agT = m.Env.PyDict_SetItem(m, agR, agS, R)
	a = m.M
	if !(0 <= agT) {
		c = R
		d = CQ
		e = g
		goto a
	}
	CT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < CT {
		goto cj
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = CU
	if CU != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cj:
	lT = 960
	CV = 0
	lU = m.G1
	agU = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[4])))
	CW = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[272])))
	agV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[89])))
	n = Fn10087(m, CV, agU, CW, CW, agV, CV)
	a = m.M
	if n == 0 {
		c = 0
		d = lT
		e = g
		goto a
	}
	agW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	agX = m.G11
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[273])))
	CZ = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[251])))
	if agW != agX {
		goto jn
	}
	agY = m.Env.PyDict_SetItem(m, n, CZ, CY)
	a = m.M
	C0 = agY
jo:
	if 0 <= C0 {
		goto jp
	}
	c = n
	d = 961
	e = g
	goto a
jn:
	agZ = m.Env.PyObject_SetItem(m, n, CZ, CY)
	a = m.M
	C0 = agZ
	goto jo
jp:
	cd = m.G1
	ag0 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[274])))
	ag1 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[89])))
	ag2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1])))
	ag3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[275])))
	lV = Fn10086(m, cd+834720, ag0, 0, ag1, ag2, ag3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lV
	if lV == 0 {
		c = n
		d = 963
		e = g
		goto a
	}
	ag4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lV)
	a = m.M
	ag5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag6 = m.G11
	ag7 = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(ag7)+uint32(_consts[101])))
	C2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag5 != ag6 {
		goto jq
	}
	ag8 = m.Env.PyDict_SetItem(m, n, C1, C2)
	a = m.M
	C3 = ag8
jr:
	if 0 <= C3 {
		goto js
	}
	c = n
	d = 963
	e = g
	goto a
jq:
	ag9 = m.Env.PyObject_SetItem(m, n, C1, C2)
	a = m.M
	C3 = ag9
	goto jr
js:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C4 = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < C4 {
		goto ck
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = C5
	if C5 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
ck:
	C6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C6
	ce = m.G1
	aha = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[276])))
	ahb = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[89])))
	ahc = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	ahd = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[277])))
	lX = Fn10086(m, ce+834736, aha, C6, ahb, ahc, ahd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lX
	if lX == 0 {
		c = n
		d = 973
		e = g
		goto a
	}
	ahe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lX)
	a = m.M
	ahf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ahg = m.G11
	ahh = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[256])))
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ahf != ahg {
		goto jt
	}
	ahi = m.Env.PyDict_SetItem(m, n, C7, C8)
	a = m.M
	C9 = ahi
ju:
	if 0 <= C9 {
		goto jv
	}
	c = n
	d = 973
	e = g
	goto a
jt:
	ahj = m.Env.PyObject_SetItem(m, n, C7, C8)
	a = m.M
	C9 = ahj
	goto ju
jv:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Da = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < Da {
		goto cl
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = Db
	if Db != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
cl:
	Dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Dc
	cf = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[278])))
	ahl = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[89])))
	ahm = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[1])))
	ahn = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[279])))
	lZ = Fn10086(m, cf+834752, ahk, Dc, ahl, ahm, ahn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lZ
	if lZ == 0 {
		c = n
		d = 976
		e = g
		goto a
	}
	aho = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lZ)
	a = m.M
	ahp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ahq = m.G11
	ahr = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[259])))
	De = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ahp != ahq {
		goto jw
	}
	ahs = m.Env.PyDict_SetItem(m, n, Dd, De)
	a = m.M
	Df = ahs
jx:
	if 0 <= Df {
		goto jy
	}
	c = n
	d = 976
	e = g
	goto a
jw:
	aht = m.Env.PyObject_SetItem(m, n, Dd, De)
	a = m.M
	Df = aht
	goto jx
jy:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Dg {
		goto cm
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Dh
	if Dh != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
cm:
	Di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Di
	Dj = m.G1
	ahu = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[272])))
	ahv = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[4])))
	ahw = m.G8
	l2 = Fn10088(m, ahw, ahu, ahv, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	if l2 == Di {
		c = n
		d = lT
		e = g
		goto a
	}
	ahx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l2)
	a = m.M
	Dk = m.G1
	ahy = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[1])))
	ahz = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[272])))
	ahA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ahB = m.Env.PyDict_SetItem(m, ahy, ahz, ahA)
	a = m.M
	if ahB < 0 {
		c = n
		d = lT
		e = g
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Dl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Dl {
		goto cn
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = Dm
	if Dm != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Dn {
		goto co
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Do
	if Do != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ahC = m.G1
	ahD = *(*int32)(unsafe.Add(a, uint32(ahC)+uint32(_consts[30])))
	l4 = Fn10084(m, ahD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	ex = 990
	if l4 == 0 {
		c = 0
		d = ex
		e = g
		goto a
	}
	ahE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ahE
	ahF = m.G1
	ahG = *(*int32)(unsafe.Add(a, uint32(ahF)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ahG
	S = Fn10092(m, l4, b+84, -2147483647)
	a = m.M
	ahH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, ahH)
	a = m.M
	Dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Dp
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < Dq {
		goto cp
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = Dr
	if Dr != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
cp:
	Ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ds
	if S == Ds {
		c = Dp
		d = ex
		e = g
		goto a
	}
	ahI = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(ahI)+uint32(_consts[259])))
	ahJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Du = *(*int32)(unsafe.Add(a, uint32(ahJ)+72))
	if Du == 0 {
		goto jz
	}
	ahK = m.T0[Du].(func(*base.Module, int32, int32) int32)(m, S, Dt)
	a = m.M
	l6 = ahK
jA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l6
	if l6 != 0 {
		goto jB
	}
	c = S
	d = ex
	e = g
	goto a
jz:
	ahL = m.Env.PyObject_GetAttr(m, S, Dt)
	a = m.M
	l6 = ahL
	goto jA
jB:
	Dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Dv {
		goto cq
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Dw
	if Dw != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cq:
	Dx = m.G1
	ahM = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[1])))
	ahN = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[280])))
	ahO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ahP = m.Env.PyDict_SetItem(m, ahM, ahN, ahO)
	a = m.M
	if !(0 <= ahP) {
		c = 0
		d = ex
		e = g
		goto a
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dy = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < Dy {
		goto cr
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = Dz
	if Dz != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
cr:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	cg = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[281])))
	ahR = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[89])))
	ahS = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[1])))
	ahT = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[282])))
	l8 = Fn10086(m, cg+834768, ahQ, ey, ahR, ahS, ahT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	DA = 991
	if l8 == ey {
		c = ey
		d = DA
		e = g
		goto a
	}
	ahU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l8)
	a = m.M
	DB = m.G1
	ahV = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[1])))
	ahW = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[281])))
	ahX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ahY = m.Env.PyDict_SetItem(m, ahV, ahW, ahX)
	a = m.M
	if !(0 <= ahY) {
		c = 0
		d = DA
		e = g
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DC = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < DC {
		goto cs
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = DD
	if DD != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
cs:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ma
	ahZ = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(ahZ)+uint32(_consts[43])))
	mb = Fn10084(m, ah0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mb
	mc = 998
	if mb == ma {
		c = ma
		d = mc
		e = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	DE = Fn10092(m, mb, b+84, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DE
	md = *(*int32)(unsafe.Add(a, uint32(b)+68))
	DF = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < DF {
		me = DE
		goto jC
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = DG
	if DG != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
jD:
	ah1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	me = ah1
jC:
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mf
	if me == mf {
		c = mf
		d = mc
		e = g
		goto a
	}
	DH = m.G1
	ah2 = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[1])))
	ah3 = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[283])))
	ah4 = m.Env.PyDict_SetItem(m, ah2, ah3, me)
	a = m.M
	if !(0 <= ah4) {
		c = 0
		d = mc
		e = g
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DI = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < DI {
		goto ct
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = DJ
	if DJ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
ct:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mh
	mi = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mi
	DK = 999
	if mi == mh {
		c = mh
		d = DK
		e = g
		goto a
	}
	DL = m.G1
	ah5 = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[1])))
	ah6 = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[284])))
	ah7 = m.Env.PyDict_SetItem(m, ah5, ah6, mi)
	a = m.M
	if !(0 <= ah7) {
		c = 0
		d = DK
		e = g
		goto a
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DM = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < DM {
		goto cu
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = DN
	if DN != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
cu:
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mk
	ml = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ml
	DO = 1000
	if ml == mk {
		c = mk
		d = DO
		e = g
		goto a
	}
	DP = m.G1
	ah8 = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[1])))
	ah9 = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[285])))
	aia = m.Env.PyDict_SetItem(m, ah8, ah9, ml)
	a = m.M
	if !(0 <= aia) {
		c = 0
		d = DO
		e = g
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DQ = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < DQ {
		goto cv
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = DR
	if DR != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
cv:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	mn = 1001
	aib = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[26])))
	ch = Fn10084(m, aic)
	a = m.M
	if ch == ez {
		c = ez
		d = mn
		e = g
		goto a
	}
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mo
	aid = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aid
	aie = Fn10092(m, ch, b+84, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aie
	aif = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, aif)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mo
	DS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < DS {
		goto cw
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = DT
	if DT != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cw:
	DU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if DU == 0 {
		c = mo
		d = mn
		e = g
		goto a
	}
	DV = m.G1
	aig = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[1])))
	aih = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[286])))
	aii = m.Env.PyDict_SetItem(m, aig, aih, DU)
	a = m.M
	if !(0 <= aii) {
		c = 0
		d = mn
		e = g
		goto a
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	DW = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < DW {
		goto cx
	}
	DX = DW + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = DX
	if DX != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
cx:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mq
	eA = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[4])))
	DY = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[45])))
	aik = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[89])))
	ail = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[287])))
	ci = Fn10087(m, mq, aij, DY, DY, aik, ail)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	if ci == 0 {
		c = mq
		d = 1006
		e = g
		goto a
	}
	aim = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	ain = m.G11
	aio = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[288])))
	if aim != ain {
		goto jE
	}
	aip = m.G10
	aiq = m.Env.PyDict_SetItem(m, ci, DZ, aip)
	a = m.M
	D0 = aiq
jF:
	mr = 0
	if mr <= D0 {
		goto jG
	}
	c = mr
	d = 1015
	e = g
	goto a
jE:
	air = m.G10
	ais = m.Env.PyObject_SetItem(m, ci, DZ, air)
	a = m.M
	D0 = ais
	goto jF
jG:
	cj = 1017
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = mr
		d = cj
		e = g
		goto a
	}
	ait = m.G1
	aiu = *(*int32)(unsafe.Add(a, uint32(ait)+uint32(_consts[289])))
	aiv = m.G5
	aiw = m.Env.PyDict_SetItem(m, F, aiu, aiv)
	a = m.M
	if !(0 <= aiw) {
		c = F
		d = cj
		e = g
		goto a
	}
	aix = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[290])))
	aiz = m.G5
	aiA = m.Env.PyDict_SetItem(m, F, aiy, aiz)
	a = m.M
	if !(0 <= aiA) {
		c = F
		d = cj
		e = g
		goto a
	}
	ck = m.G1
	aiB = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[291])))
	aiC = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[89])))
	aiD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	aiE = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[292])))
	ms = Fn10086(m, ck+834784, aiB, 0, aiC, aiD, aiE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ms
	if ms == 0 {
		c = F
		d = cj
		e = g
		goto a
	}
	aiF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ms)
	a = m.M
	aiG = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mt = *(*int32)(unsafe.Add(a, uint32(aiG)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(D1)+64)) = mt
	D2 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < D2 {
		D3 = D1
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(mt))) = D2 + 1
	aiH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D3 = aiH
jH:
	*(*int32)(unsafe.Add(a, uint32(D3)+68)) = F
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cl + 1
	if cl == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aiI = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	aiJ = m.G11
	aiK = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(aiK)+uint32(_consts[101])))
	D5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aiI != aiJ {
		goto jI
	}
	aiL = m.Env.PyDict_SetItem(m, mu, D4, D5)
	a = m.M
	D6 = aiL
jJ:
	if 0 <= D6 {
		goto jK
	}
	c = 0
	d = cj
	e = g
	goto a
jI:
	aiM = m.Env.PyObject_SetItem(m, mu, D4, D5)
	a = m.M
	D6 = aiM
	goto jJ
jK:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D7 = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < D7 {
		goto cy
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = D8
	if D8 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
cy:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eB
	cm = m.G1
	aiN = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[294])))
	aiO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[89])))
	aiP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[1])))
	aiQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[295])))
	mw = Fn10086(m, cm+834800, aiN, eB, aiO, aiP, aiQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mw
	D9 = 1085
	if mw == eB {
		c = eB
		d = D9
		e = g
		goto a
	}
	aiR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mw)
	a = m.M
	aiS = m.G1
	aiT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mx = *(*int32)(unsafe.Add(a, uint32(aiS)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(aiT)+64)) = mx
	Ea = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < Ea {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(mx))) = Ea + 1
jL:
	my = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aiU = *(*int32)(unsafe.Add(a, uint32(my)+4))
	aiV = m.G11
	aiW = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(aiW)+uint32(_consts[296])))
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aiU != aiV {
		goto jM
	}
	aiX = m.Env.PyDict_SetItem(m, my, Eb, Ec)
	a = m.M
	Ed = aiX
jN:
	if 0 <= Ed {
		goto jO
	}
	c = 0
	d = D9
	e = g
	goto a
jM:
	aiY = m.Env.PyObject_SetItem(m, my, Eb, Ec)
	a = m.M
	Ed = aiY
	goto jN
jO:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ee = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < Ee {
		goto cz
	}
	Ef = Ee + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = Ef
	if Ef != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
cz:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eC
	cn = m.G1
	aiZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[297])))
	ai0 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[89])))
	ai1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	ai2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[298])))
	mA = Fn10086(m, cn+834816, aiZ, eC, ai0, ai1, ai2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mA
	Eg = 1099
	if mA == eC {
		c = eC
		d = Eg
		e = g
		goto a
	}
	ai3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mA)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ai4 = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	ai5 = m.G11
	ai6 = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(ai6)+uint32(_consts[104])))
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai4 != ai5 {
		goto jP
	}
	ai7 = m.Env.PyDict_SetItem(m, mB, Eh, Ei)
	a = m.M
	Ej = ai7
jQ:
	if 0 <= Ej {
		goto jR
	}
	c = 0
	d = Eg
	e = g
	goto a
jP:
	ai8 = m.Env.PyObject_SetItem(m, mB, Eh, Ei)
	a = m.M
	Ej = ai8
	goto jQ
jR:
	mC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ek = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < Ek {
		goto cA
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(mC))) = El
	if El != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, mC)
	a = m.M
cA:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD
	co = m.G1
	ai9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[299])))
	aja = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[89])))
	ajb = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	ajc = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[300])))
	mD = Fn10086(m, co+834832, ai9, eD, aja, ajb, ajc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mD
	Em = 1112
	if mD == eD {
		c = eD
		d = Em
		e = g
		goto a
	}
	ajd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mD)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aje = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	ajf = m.G11
	ajg = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[301])))
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aje != ajf {
		goto jS
	}
	ajh = m.Env.PyDict_SetItem(m, mE, En, Eo)
	a = m.M
	Ep = ajh
jT:
	if 0 <= Ep {
		goto jU
	}
	c = 0
	d = Em
	e = g
	goto a
jS:
	aji = m.Env.PyObject_SetItem(m, mE, En, Eo)
	a = m.M
	Ep = aji
	goto jT
jU:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Eq = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < Eq {
		goto cB
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = Er
	if Er != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
cB:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	cp = m.G1
	ajj = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[302])))
	ajk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[89])))
	ajl = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	ajm = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[303])))
	mG = Fn10086(m, cp+834848, ajj, eE, ajk, ajl, ajm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mG
	Es = 1150
	if mG == eE {
		c = eE
		d = Es
		e = g
		goto a
	}
	ajn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mG)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ajo = *(*int32)(unsafe.Add(a, uint32(mH)+4))
	ajp = m.G11
	ajq = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(ajq)+uint32(_consts[304])))
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ajo != ajp {
		goto jV
	}
	ajr = m.Env.PyDict_SetItem(m, mH, Et, Eu)
	a = m.M
	Ev = ajr
jW:
	if 0 <= Ev {
		goto jX
	}
	c = 0
	d = Es
	e = g
	goto a
jV:
	ajs = m.Env.PyObject_SetItem(m, mH, Et, Eu)
	a = m.M
	Ev = ajs
	goto jW
jX:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ew = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < Ew {
		goto cC
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = Ex
	if Ex != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
cC:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eF
	cq = m.G1
	ajt = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[305])))
	aju = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[89])))
	ajv = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	ajw = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[306])))
	mJ = Fn10086(m, cq+834864, ajt, eF, aju, ajv, ajw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mJ
	Ey = 1167
	if mJ == eF {
		c = eF
		d = Ey
		e = g
		goto a
	}
	ajx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mJ)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ajy = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	ajz = m.G11
	ajA = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[307])))
	EA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ajy != ajz {
		goto jY
	}
	ajB = m.Env.PyDict_SetItem(m, mK, Ez, EA)
	a = m.M
	EB = ajB
jZ:
	if 0 <= EB {
		goto j0
	}
	c = 0
	d = Ey
	e = g
	goto a
jY:
	ajC = m.Env.PyObject_SetItem(m, mK, Ez, EA)
	a = m.M
	EB = ajC
	goto jZ
j0:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	EC = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < EC {
		goto cD
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = ED
	if ED != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
cD:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eG
	cr = m.G1
	ajD = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[308])))
	ajE = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[89])))
	ajF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	ajG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[309])))
	mM = Fn10086(m, cr+834880, ajD, eG, ajE, ajF, ajG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mM
	EE = 1187
	if mM == eG {
		c = eG
		d = EE
		e = g
		goto a
	}
	ajH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mM)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ajI = *(*int32)(unsafe.Add(a, uint32(mN)+4))
	ajJ = m.G11
	ajK = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(ajK)+uint32(_consts[310])))
	EG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ajI != ajJ {
		goto j1
	}
	ajL = m.Env.PyDict_SetItem(m, mN, EF, EG)
	a = m.M
	EH = ajL
j2:
	if 0 <= EH {
		goto j3
	}
	c = 0
	d = EE
	e = g
	goto a
j1:
	ajM = m.Env.PyObject_SetItem(m, mN, EF, EG)
	a = m.M
	EH = ajM
	goto j2
j3:
	mO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	EI = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < EI {
		goto cE
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = EJ
	if EJ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
cE:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mP
	ajN = m.G1
	ajO = *(*int32)(unsafe.Add(a, uint32(ajN)+uint32(_consts[80])))
	T = Fn10084(m, ajO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	EK = 1190
	if T == mP {
		c = mP
		d = EK
		e = g
		goto a
	}
	ajP = m.G9
	if T == ajP {
		goto cF
	}
	ajQ = m.G10
	if T == ajQ {
		goto cF
	}
	ajR = m.G5
	if T != ajR {
		goto j4
	}
cF:
	ajS = m.G9
	EM = base.B2i32(T != ajS)
	eH = T
j5:
	EN = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < EN {
		goto cG
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = EO
	if EO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
cG:
	EP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = EP
	if EM != 0 {
		goto cH
	}
	cs = m.G1
	ajU = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[311])))
	EQ = 0
	ajV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[89])))
	ajW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	ajX = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[312])))
	mQ = Fn10086(m, cs+834896, ajU, EQ, ajV, ajW, ajX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mQ
	ER = 1191
	if mQ == EQ {
		c = EP
		d = ER
		e = g
		goto a
	}
	ajY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mQ)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ajZ = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	aj0 = m.G11
	aj1 = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(aj1)+uint32(_consts[313])))
	ET = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ajZ != aj0 {
		goto j6
	}
	aj2 = m.Env.PyDict_SetItem(m, mR, ES, ET)
	a = m.M
	EU = aj2
j7:
	if 0 <= EU {
		goto j8
	}
	c = 0
	d = ER
	e = g
	goto a
j4:
	EL = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if !(0 <= EL) {
		c = 0
		d = EK
		e = g
		goto a
	}
	ajT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	EM = base.B2i32(EL == 0)
	eH = ajT
	goto j5
cH:
	mT = 0
	ct = m.G1
	aj4 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[314])))
	aj5 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[89])))
	aj6 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	aj7 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[315])))
	mU = Fn10086(m, ct+834912, aj4, mT, aj5, aj6, aj7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mU
	EX = 1194
	if mU == mT {
		c = mT
		d = EX
		e = g
		goto a
	}
	aj8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mU)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aj9 = *(*int32)(unsafe.Add(a, uint32(mV)+4))
	aka = m.G11
	akb = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[316])))
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj9 != aka {
		goto j9
	}
	akc = m.Env.PyDict_SetItem(m, mV, EY, EZ)
	a = m.M
	E0 = akc
ka:
	if 0 <= E0 {
		goto kb
	}
	c = 0
	d = EX
	e = g
	goto a
j6:
	aj3 = m.Env.PyObject_SetItem(m, mR, ES, ET)
	a = m.M
	EU = aj3
	goto j7
j8:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	EV = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < EV {
		goto cI
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = EW
	if EW != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto cH
j9:
	akd = m.Env.PyObject_SetItem(m, mV, EY, EZ)
	a = m.M
	E0 = akd
	goto ka
kb:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E1 = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < E1 {
		goto cJ
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = E2
	if E2 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
cJ:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	cu = m.G1
	ake = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[317])))
	akf = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[89])))
	akg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	akh = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[318])))
	mX = Fn10086(m, cu+834928, ake, eI, akf, akg, akh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mX
	E3 = 1202
	if mX == eI {
		c = eI
		d = E3
		e = g
		goto a
	}
	aki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, mX)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	akj = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	akk = m.G11
	akl = m.G1
	E4 = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[319])))
	E5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if akj != akk {
		goto kc
	}
	akm = m.Env.PyDict_SetItem(m, mY, E4, E5)
	a = m.M
	E6 = akm
kd:
	if 0 <= E6 {
		goto ke
	}
	c = 0
	d = E3
	e = g
	goto a
kc:
	akn = m.Env.PyObject_SetItem(m, mY, E4, E5)
	a = m.M
	E6 = akn
	goto kd
ke:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E7 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < E7 {
		goto cK
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = E8
	if E8 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, mZ)
	a = m.M
cK:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ
	cv = m.G1
	ako = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[320])))
	akp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[89])))
	akq = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	akr = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[321])))
	m0 = Fn10086(m, cv+834944, ako, eJ, akp, akq, akr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m0
	E9 = 1225
	if m0 == eJ {
		c = eJ
		d = E9
		e = g
		goto a
	}
	aks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m0)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	akt = *(*int32)(unsafe.Add(a, uint32(m1)+4))
	aku = m.G11
	akv = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(akv)+uint32(_consts[322])))
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if akt != aku {
		goto kf
	}
	akw = m.Env.PyDict_SetItem(m, m1, Fa, Fb)
	a = m.M
	Fc = akw
kg:
	if 0 <= Fc {
		goto kh
	}
	c = 0
	d = E9
	e = g
	goto a
kf:
	akx = m.Env.PyObject_SetItem(m, m1, Fa, Fb)
	a = m.M
	Fc = akx
	goto kg
kh:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fd = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < Fd {
		goto cL
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = Fe
	if Fe != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
cL:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK
	cw = m.G1
	aky = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[323])))
	akz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[89])))
	akA = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	akB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[324])))
	m3 = Fn10086(m, cw+834960, aky, eK, akz, akA, akB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m3
	Ff = 1234
	if m3 == eK {
		c = eK
		d = Ff
		e = g
		goto a
	}
	akC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m3)
	a = m.M
	akD = m.G1
	akE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m4 = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(akE)+64)) = m4
	Fg = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < Fg {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(m4))) = Fg + 1
ki:
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	akF = *(*int32)(unsafe.Add(a, uint32(m5)+4))
	akG = m.G11
	akH = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(akH)+uint32(_consts[325])))
	Fi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if akF != akG {
		goto kj
	}
	akI = m.Env.PyDict_SetItem(m, m5, Fh, Fi)
	a = m.M
	Fj = akI
kk:
	Fk = 0
	if Fj < Fk {
		c = Fk
		d = Ff
		e = g
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fl = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < Fl {
		goto cM
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = Fm
	if Fm != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
cM:
	Fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Fn
	cx = m.G1
	akK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[326])))
	akL = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[89])))
	akM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[1])))
	akN = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[327])))
	m7 = Fn10086(m, cx+834976, akK, Fn, akL, akM, akN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = m7
	Fo = 1272
	Fp = 1
	if m7 != 0 {
		goto kl
	}
	o = 0
	p = Fo
	q = Fp
	goto b
kj:
	akJ = m.Env.PyObject_SetItem(m, m5, Fh, Fi)
	a = m.M
	Fj = akJ
	goto kk
kl:
	akO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, m7)
	a = m.M
	Fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Fq
	akP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = akP
	akQ = m.G1
	akR = *(*int32)(unsafe.Add(a, uint32(akQ)+uint32(_consts[241])))
	Fr = Fn10092(m, akR, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Fr
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fs = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Fs {
		eL = Fr
		goto km
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = Ft
	if Ft != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
kn:
	akS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eL = akS
km:
	Fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Fu
	if eL == Fu {
		o = Fq
		p = Fo
		q = Fp
		goto b
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	akT = *(*int32)(unsafe.Add(a, uint32(m9)+4))
	akU = m.G11
	akV = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(akV)+uint32(_consts[328])))
	if akT != akU {
		goto ko
	}
	akW = m.Env.PyDict_SetItem(m, m9, Fv, eL)
	a = m.M
	Fw = akW
kp:
	Fx = 0
	s = 1
	if Fx <= Fw {
		goto kq
	}
	c = Fx
	d = 1272
	e = s
	goto a
ko:
	akX = m.Env.PyObject_SetItem(m, m9, Fv, eL)
	a = m.M
	Fw = akX
	goto kp
kq:
	na = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fy = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < Fy {
		goto cN
	}
	Fz = Fy + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = Fz
	if Fz != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
cN:
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nb
	akY = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak0 = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[328])))
	FA = m.Env.PyObject_GetItem(m, akZ, ak0)
	a = m.M
	if FA != 0 {
		U = FA
		goto cO
	}
	ak1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ak2 = *(*int32)(unsafe.Add(a, uint32(ak1)+uint32(_consts[328])))
	FB = Fn10084(m, ak2)
	a = m.M
	if FB != 0 {
		U = FB
		goto cO
	}
	c = nb
	d = 1283
	e = s
	goto a
cO:
	ak3 = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(ak3)+uint32(_consts[329])))
	ak4 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	FD = *(*int32)(unsafe.Add(a, uint32(ak4)+72))
	if FD == 0 {
		goto kr
	}
	ak5 = m.T0[FD].(func(*base.Module, int32, int32) int32)(m, U, FC)
	a = m.M
	nc = ak5
ks:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nc
	eM = 1283
	if nc != 0 {
		goto kt
	}
	c = U
	d = eM
	e = s
	goto a
kr:
	ak6 = m.Env.PyObject_GetAttr(m, U, FC)
	a = m.M
	nc = ak6
	goto ks
kt:
	FE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < FE {
		goto cP
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = FF
	if FF != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cP:
	nd = 0
	cy = m.G1
	ak7 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[326])))
	ak8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[89])))
	ak9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	ala = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[330])))
	ap = Fn10086(m, cy+834992, ak7, nd, ak8, ak9, ala)
	a = m.M
	if ap == nd {
		c = nd
		d = eM
		e = s
		goto a
	}
	alb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	alc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = alc
	ald = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ale = Fn10092(m, ald, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ale
	alf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, alf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	FG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < FG {
		goto cQ
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = FH
	if FH != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cQ:
	ne = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FI = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < FI {
		goto cR
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = FJ
	if FJ != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
cR:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ng == nf {
		c = nf
		d = eM
		e = s
		goto a
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alg = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	alh = m.G11
	ali = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[328])))
	if alg != alh {
		goto ku
	}
	alj = m.Env.PyDict_SetItem(m, nh, FK, ng)
	a = m.M
	FL = alj
kv:
	if 0 <= FL {
		goto kw
	}
	c = 0
	d = eM
	e = s
	goto a
ku:
	alk = m.Env.PyObject_SetItem(m, nh, FK, ng)
	a = m.M
	FL = alk
	goto kv
kw:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+68))
	FM = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < FM {
		goto cS
	}
	FN = FM + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = FN
	if FN != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
cS:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	nj = 1290
	cA = m.G1
	all = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[331])))
	alm = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[89])))
	aln = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[1])))
	alo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[332])))
	aq = Fn10086(m, cA+835008, all, cz, alm, aln, alo)
	a = m.M
	if aq == cz {
		c = cz
		d = nj
		e = s
		goto a
	}
	alp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	alq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = alq
	alr = m.G1
	als = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[241])))
	alt = Fn10092(m, als, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = alt
	alu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, alu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	FO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < FO {
		goto cT
	}
	FP = FO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = FP
	if FP != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cT:
	nk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if nk == 0 {
		c = 0
		d = nj
		e = s
		goto a
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alv = *(*int32)(unsafe.Add(a, uint32(nl)+4))
	alw = m.G11
	alx = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[333])))
	if alv != alw {
		goto kx
	}
	aly = m.Env.PyDict_SetItem(m, nl, FQ, nk)
	a = m.M
	FR = aly
ky:
	if 0 <= FR {
		goto kz
	}
	c = 0
	d = nj
	e = s
	goto a
kx:
	alz = m.Env.PyObject_SetItem(m, nl, FQ, nk)
	a = m.M
	FR = alz
	goto ky
kz:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	FS = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < FS {
		goto cU
	}
	FT = FS + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = FT
	if FT != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	alA = m.G1
	alB = *(*int32)(unsafe.Add(a, uint32(alA)+uint32(_consts[80])))
	V = Fn10084(m, alB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	FU = 1302
	if V == 0 {
		c = 0
		d = FU
		e = s
		goto a
	}
	alC = m.G9
	if V == alC {
		goto cV
	}
	alD = m.G10
	if V == alD {
		goto cV
	}
	alE = m.G5
	if V != alE {
		goto kA
	}
cV:
	alF = m.G9
	eN = V
	FW = base.B2i32(V != alF)
kB:
	FX = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < FX {
		goto cW
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = FY
	if FY != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if FW != 0 {
		goto cX
	}
	cB = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[334])))
	alI = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[89])))
	alJ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	alK = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[335])))
	nn = Fn10086(m, cB+835024, alH, 0, alI, alJ, alK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nn
	no = 1303
	if nn != 0 {
		goto kC
	}
	c = 0
	d = no
	e = s
	goto a
kA:
	FV = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if !(0 <= FV) {
		c = 0
		d = FU
		e = s
		goto a
	}
	alG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eN = alG
	FW = base.B2i32(FV == 0)
	goto kB
cX:
	cC = m.G1
	alV = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[336])))
	alW = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[89])))
	alX = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[1])))
	alY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[337])))
	ns = Fn10086(m, cC+835040, alV, 0, alW, alX, alY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ns
	F6 = 1314
	if ns != 0 {
		goto kD
	}
	c = 0
	d = F6
	e = s
	goto a
kC:
	alL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	alM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = alM
	alN = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(alN)+uint32(_consts[241])))
	FZ = Fn10092(m, alO, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = FZ
	np = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F0 = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < F0 {
		eO = FZ
		goto kE
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = F1
	if F1 != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
kF:
	alP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eO = alP
kE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if eO == 0 {
		c = 0
		d = no
		e = s
		goto a
	}
	nq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alQ = *(*int32)(unsafe.Add(a, uint32(nq)+4))
	alR = m.G11
	alS = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[338])))
	if alQ != alR {
		goto kG
	}
	alT = m.Env.PyDict_SetItem(m, nq, F2, eO)
	a = m.M
	F3 = alT
kH:
	if 0 <= F3 {
		goto kI
	}
	c = 0
	d = no
	e = s
	goto a
kG:
	alU = m.Env.PyObject_SetItem(m, nq, F2, eO)
	a = m.M
	F3 = alU
	goto kH
kI:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F4 = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < F4 {
		goto cY
	}
	F5 = F4 + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = F5
	if F5 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto cX
kD:
	alZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ns)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	al0 = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	al1 = m.G11
	al2 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(al2)+uint32(_consts[339])))
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al0 != al1 {
		goto kJ
	}
	al3 = m.Env.PyDict_SetItem(m, nt, F7, F8)
	a = m.M
	F9 = al3
kK:
	if 0 <= F9 {
		goto kL
	}
	c = 0
	d = F6
	e = s
	goto a
kJ:
	al4 = m.Env.PyObject_SetItem(m, nt, F7, F8)
	a = m.M
	F9 = al4
	goto kK
kL:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ga = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < Ga {
		goto cZ
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = Gb
	if Gb != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
cZ:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nv
	nw = 1325
	cD = m.G1
	al5 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[340])))
	al6 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[89])))
	al7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	al8 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[341])))
	ar = Fn10086(m, cD+835056, al5, nv, al6, al7, al8)
	a = m.M
	if ar == 0 {
		c = 0
		d = nw
		e = s
		goto a
	}
	al9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	ama = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ama
	amb = m.G1
	amc = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[241])))
	amd = Fn10092(m, amc, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = amd
	ame = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, ame)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Gc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Gc {
		goto c0
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Gd
	if Gd != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
c0:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if nx == 0 {
		c = 0
		d = nw
		e = s
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amf = *(*int32)(unsafe.Add(a, uint32(ny)+4))
	amg = m.G11
	amh = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(amh)+uint32(_consts[289])))
	if amf != amg {
		goto kM
	}
	ami = m.Env.PyDict_SetItem(m, ny, Ge, nx)
	a = m.M
	Gf = ami
kN:
	if 0 <= Gf {
		goto kO
	}
	c = 0
	d = nw
	e = s
	goto a
kM:
	amj = m.Env.PyObject_SetItem(m, ny, Ge, nx)
	a = m.M
	Gf = amj
	goto kN
kO:
	nz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Gg = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < Gg {
		goto c1
	}
	Gh = Gg + -1
	*(*int32)(unsafe.Add(a, uint32(nz))) = Gh
	if Gh != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, nz)
	a = m.M
c1:
	Gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Gi
	amk = m.G1
	aml = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amm = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[289])))
	nA = m.Env.PyObject_GetItem(m, aml, amm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nA
	if nA != 0 {
		eP = nA
		goto c2
	}
	amn = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	amo = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[289])))
	nB = Fn10084(m, amo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nB
	if nB != 0 {
		eP = nB
		goto c2
	}
	c = Gi
	d = 1340
	e = s
	goto a
c2:
	amp = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(amp)+uint32(_consts[329])))
	amq = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	Gk = *(*int32)(unsafe.Add(a, uint32(amq)+72))
	if Gk == 0 {
		goto kP
	}
	amr = m.T0[Gk].(func(*base.Module, int32, int32) int32)(m, eP, Gj)
	a = m.M
	nC = amr
kQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nC
	if nC != 0 {
		goto kR
	}
	c9 = 1340
	goto l
kP:
	ams = m.Env.PyObject_GetAttr(m, eP, Gj)
	a = m.M
	nC = ams
	goto kQ
kR:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Gl = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < Gl {
		goto c3
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = Gm
	if Gm != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
c3:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nE
	cE = m.G1
	amt = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[340])))
	amu = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[89])))
	amv = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	amw = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[342])))
	nF = Fn10086(m, cE+835072, amt, nE, amu, amv, amw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nF
	if nF == 0 {
		c = nE
		d = 1340
		e = 1
		goto a
	}
	amx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	amy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = amy
	amz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	amA = Fn10092(m, amz, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = amA
	nG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Gn = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Gn {
		goto c4
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = Go
	if Go != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Gp = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < Gp {
		goto c5
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = Gq
	if Gq != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
c5:
	Gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Gr
	nI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if nI == 0 {
		Z = Gr
		da = 1340
		db = 1
		goto i
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amB = *(*int32)(unsafe.Add(a, uint32(nJ)+4))
	amC = m.G11
	amD = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(amD)+uint32(_consts[289])))
	if amB != amC {
		goto kS
	}
	amE = m.Env.PyDict_SetItem(m, nJ, Gs, nI)
	a = m.M
	Gt = amE
kT:
	Gu = 0
	E = 1
	if Gu <= Gt {
		goto kU
	}
	c = Gu
	d = 1340
	e = E
	goto a
kS:
	amF = m.Env.PyObject_SetItem(m, nJ, Gs, nI)
	a = m.M
	Gt = amF
	goto kT
kU:
	nK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Gv = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < Gv {
		goto c6
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = Gw
	if Gw != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
c6:
	Gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Gx
	cF = m.G1
	amG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[343])))
	amH = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[89])))
	amI = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	amJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[344])))
	nL = Fn10086(m, cF+835088, amG, Gx, amH, amI, amJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nL
	Gy = 1350
	if nL == 0 {
		c = 0
		d = Gy
		e = E
		goto a
	}
	amK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nL)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amL = *(*int32)(unsafe.Add(a, uint32(nM)+4))
	amM = m.G11
	amN = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(amN)+uint32(_consts[345])))
	GA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if amL != amM {
		goto kV
	}
	amO = m.Env.PyDict_SetItem(m, nM, Gz, GA)
	a = m.M
	GB = amO
kW:
	if 0 <= GB {
		goto kX
	}
	c = 0
	d = Gy
	e = E
	goto a
kV:
	amP = m.Env.PyObject_SetItem(m, nM, Gz, GA)
	a = m.M
	GB = amP
	goto kW
kX:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	GC = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < GC {
		goto c7
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = GD
	if GD != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
c7:
	GE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GE
	cG = m.G1
	amQ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[346])))
	amR = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[89])))
	amS = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[1])))
	amT = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[347])))
	nO = Fn10086(m, cG+835104, amQ, GE, amR, amS, amT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nO
	GF = 1361
	if nO == 0 {
		c = 0
		d = GF
		e = E
		goto a
	}
	amU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nO)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amV = *(*int32)(unsafe.Add(a, uint32(nP)+4))
	amW = m.G11
	amX = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[348])))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if amV != amW {
		goto kY
	}
	amY = m.Env.PyDict_SetItem(m, nP, GG, GH)
	a = m.M
	GI = amY
kZ:
	if 0 <= GI {
		goto k0
	}
	c = 0
	d = GF
	e = E
	goto a
kY:
	amZ = m.Env.PyObject_SetItem(m, nP, GG, GH)
	a = m.M
	GI = amZ
	goto kZ
k0:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	GJ = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < GJ {
		goto c8
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = GK
	if GK != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, nQ)
	a = m.M
c8:
	GL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GL
	cH = m.G1
	am0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[349])))
	am1 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[89])))
	am2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	am3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[350])))
	nR = Fn10086(m, cH+835120, am0, GL, am1, am2, am3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nR
	GM = 1372
	if nR == 0 {
		c = 0
		d = GM
		e = E
		goto a
	}
	am4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nR)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	am5 = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	am6 = m.G11
	am7 = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(am7)+uint32(_consts[351])))
	GO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am5 != am6 {
		goto k1
	}
	am8 = m.Env.PyDict_SetItem(m, nS, GN, GO)
	a = m.M
	GP = am8
k2:
	if 0 <= GP {
		goto k3
	}
	c = 0
	d = GM
	e = E
	goto a
k1:
	am9 = m.Env.PyObject_SetItem(m, nS, GN, GO)
	a = m.M
	GP = am9
	goto k2
k3:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	GQ = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < GQ {
		goto c9
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = GR
	if GR != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
c9:
	GS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GS
	cI = m.G1
	ana = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[352])))
	anb = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[89])))
	anc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	and = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[353])))
	nU = Fn10086(m, cI+835136, ana, GS, anb, anc, and)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nU
	GT = 1383
	if nU == 0 {
		c = 0
		d = GT
		e = E
		goto a
	}
	ane = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nU)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	anf = *(*int32)(unsafe.Add(a, uint32(nV)+4))
	ang = m.G11
	anh = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(anh)+uint32(_consts[354])))
	GV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if anf != ang {
		goto k4
	}
	ani = m.Env.PyDict_SetItem(m, nV, GU, GV)
	a = m.M
	GW = ani
k5:
	if 0 <= GW {
		goto k6
	}
	c = 0
	d = GT
	e = E
	goto a
k4:
	anj = m.Env.PyObject_SetItem(m, nV, GU, GV)
	a = m.M
	GW = anj
	goto k5
k6:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	GX = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < GX {
		goto da
	}
	GY = GX + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = GY
	if GY != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	GZ = m.G1
	ank = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[45])))
	anl = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[4])))
	anm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ann = m.G8
	nX = Fn10088(m, ann, ank, anl, anm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nX
	if nX == 0 {
		c = 0
		d = 1006
		e = E
		goto a
	}
	ano = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nX)
	a = m.M
	Ha = m.G1
	anp = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[1])))
	anq = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[45])))
	anr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ans = m.Env.PyDict_SetItem(m, anp, anq, anr)
	a = m.M
	if !(0 <= ans) {
		c = 0
		d = 1006
		e = E
		goto a
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Hb = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < Hb {
		goto db
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(nY))) = Hc
	if Hc != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, nY)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hd = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < Hd {
		goto dc
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = He
	if He != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
dc:
	Hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hf
	cJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10078(m, cJ, b+60, b+64, b+76)
	a = m.M
	n0 = m.G1
	ant = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ant
	anu = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = anu
	eQ = 1396
	anv = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[21])))
	n1 = Fn10076(m, anv, b+80, 2)
	a = m.M
	if n1 == Hf {
		as = eQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n1
	Hg = m.G1
	anw = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[356])))
	anx = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[355])))
	n2 = Fn10077(m, n1, anx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n2
	if n2 == 0 {
		as = eQ
		goto n
	}
	Hh = m.G1
	anz = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[1])))
	anA = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[54])))
	anB = m.Env.PyDict_SetItem(m, anz, anA, n2)
	a = m.M
	if anB < 0 {
		as = eQ
		goto n
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Hi = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < Hi {
		goto dd
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = Hj
	if Hj != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
dd:
	Hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Hk
	anC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n4 = Fn10077(m, anC, anw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n4
	if n4 == Hk {
		as = eQ
		goto n
	}
	Hl = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[1])))
	anE = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[55])))
	anF = m.Env.PyDict_SetItem(m, anD, anE, n4)
	a = m.M
	if 0 <= anF {
		goto k7
	}
	as = 1397
n:
	anG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10064(m, anG)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	anH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, anH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	anI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, anI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	anJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10064(m, anJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	anK = m.G3
	anL = *(*int32)(unsafe.Add(a, uint32(anK)))
	anM = Fn10079(m, cJ, anL)
	a = m.M
	if anM == W {
		y = W
		z = as
		goto d
	}
	eR = m.G1
	Fn10080(m, eR+47524, as, eR+2360)
	a = m.M
	Fn10081(m, cJ, b+52, b+68, b+72)
	a = m.M
	anN = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = anN
	n5 = 1400
	anO = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[358])))
	n6 = Fn10076(m, anO, b+80, 1)
	a = m.M
	if n6 == 0 {
		y = W
		z = n5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n6
	anP = m.G1
	anQ = *(*int32)(unsafe.Add(a, uint32(anP)+uint32(_consts[357])))
	at = Fn10077(m, n6, anQ)
	a = m.M
	if at == 0 {
		y = W
		z = n5
		goto d
	}
	Hm = m.G1
	anR = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[1])))
	anS = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[359])))
	anT = m.Env.PyDict_SetItem(m, anR, anS, at)
	a = m.M
	if 0 <= anT {
		goto k8
	}
	y = at
	z = n5
d:
	atT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	atU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	atV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10082(m, cJ, atT, atU, atV)
	a = m.M
	c = y
	d = z
	e = E
	goto a
de:
	aow = m.G1
	aox = *(*int32)(unsafe.Add(a, uint32(aow)+uint32(_consts[54])))
	ol = Fn10084(m, aox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ol
	if ol != 0 {
		goto k9
	}
	c9 = 1442
	goto l
k8:
	Hr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < Hr {
		goto df
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Hs
	if Hs != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
df:
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ht = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < Ht {
		goto dg
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(n9))) = Hu
	if Hu != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, n9)
	a = m.M
dg:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eT
	Hv = m.G1
	anX = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = anX
	oa = 1401
	anY = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[63])))
	ob = Fn10076(m, anY, b+80, 1)
	a = m.M
	if ob == eT {
		y = eT
		z = oa
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ob
	anZ = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(anZ)+uint32(_consts[360])))
	au = Fn10077(m, ob, Hw)
	a = m.M
	if au == 0 {
		y = eT
		z = oa
		goto d
	}
	an0 = m.G1
	an1 = *(*int32)(unsafe.Add(a, uint32(an0)+uint32(_consts[1])))
	an2 = m.Env.PyDict_SetItem(m, an1, Hw, au)
	a = m.M
	if 0 <= an2 {
		goto la
	}
	y = au
	z = oa
	goto d
k7:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Hn = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < Hn {
		goto dh
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(n7))) = Ho
	if Ho != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, n7)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hp = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < Hp {
		goto di
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = Hq
	if Hq != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
di:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eS
	anU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10064(m, anU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eS
	anV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10064(m, anV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	anW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10064(m, anW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eS
	goto de
la:
	Hx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < Hx {
		goto dj
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = Hy
	if Hy != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
dj:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Hz = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < Hz {
		goto dk
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = HA
	if HA != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
dk:
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = od
	an3 = m.G1
	an4 = *(*int32)(unsafe.Add(a, uint32(an3)+uint32(_consts[360])))
	oe = Fn10084(m, an4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oe
	of = 1403
	if oe == od {
		y = od
		z = of
		goto d
	}
	og = 0
	an5 = m.G1
	an6 = *(*int32)(unsafe.Add(a, uint32(an5)+uint32(_consts[361])))
	av = Fn10093(m, oe, an6, og)
	a = m.M
	if av == og {
		y = og
		z = of
		goto d
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HB = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < HB {
		goto dl
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = HC
	if HC != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
dl:
	HD = m.G1
	an7 = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[1])))
	an8 = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[356])))
	HE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HE
	an9 = m.Env.PyDict_SetItem(m, an7, an8, av)
	a = m.M
	if !(HE <= an9) {
		y = av
		z = of
		goto d
	}
	HF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < HF {
		goto dm
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = HG
	if HG != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
dm:
	oi = 0
	HH = 1407
	cK = m.G1
	aoa = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[55])))
	aob = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[89])))
	aoc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[1])))
	aod = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[362])))
	ad = Fn10086(m, cK+835152, aoa, oi, aob, aoc, aod)
	a = m.M
	if ad == oi {
		y = oi
		z = HH
		goto d
	}
	aoe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	HI = m.G1
	aof = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[1])))
	aog = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[55])))
	aoh = m.Env.PyDict_SetItem(m, aof, aog, ad)
	a = m.M
	if !(0 <= aoh) {
		y = ad
		z = HH
		goto d
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < HJ {
		goto dn
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = HK
	if HK != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dn:
	oj = 0
	HL = 1410
	cL = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[54])))
	aoj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[89])))
	aok = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	aol = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[363])))
	ae = Fn10086(m, cL+835168, aoi, oj, aoj, aok, aol)
	a = m.M
	if ae == oj {
		y = oj
		z = HL
		goto d
	}
	aom = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	HM = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[1])))
	aoo = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[54])))
	aop = m.Env.PyDict_SetItem(m, aon, aoo, ae)
	a = m.M
	if !(0 <= aop) {
		y = ae
		z = HL
		goto d
	}
	HN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < HN {
		goto do
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = HO
	if HO != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
do:
	aoq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10064(m, aoq)
	a = m.M
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ok
	aor = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10064(m, aor)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ok
	aos = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, aos)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ok
	aot = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aou = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aov = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10082(m, cJ, aot, aou, aov)
	a = m.M
	goto de
k9:
	HP = 0
	HQ = m.G1
	aoy = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[1])))
	aoz = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[364])))
	aoA = m.Env.PyDict_SetItem(m, aoy, aoz, ol)
	a = m.M
	if !(HP <= aoA) {
		c = HP
		d = 1442
		e = 1
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HR = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < HR {
		goto dp
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(om))) = HS
	if HS != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
dp:
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = on
	cM = m.G1
	aoB = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[365])))
	aoC = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[89])))
	aoD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	aoE = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[366])))
	oo = Fn10086(m, cM+835184, aoB, on, aoC, aoD, aoE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oo
	if oo == 0 {
		o = on
		p = 1445
		q = 1
		goto b
	}
	aoF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oo)
	a = m.M
	HT = 0
	HU = m.G1
	aoG = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[1])))
	aoH = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[365])))
	aoI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aoJ = m.Env.PyDict_SetItem(m, aoG, aoH, aoI)
	a = m.M
	if !(HT <= aoJ) {
		c = HT
		d = 1445
		e = 1
		goto a
	}
	op = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HV = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < HV {
		goto dq
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = HW
	if HW != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
dq:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oq
	aoK = m.G1
	aoL = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[45])))
	or = Fn10084(m, aoL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = or
	if or == oq {
		LL = oq
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = or
	os = 1
	HX = m.Env.PyTuple_FromArray(m, b+80, os)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = HX
	ot = 0
	HY = 1498
	if HX == ot {
		c = ot
		d = HY
		e = os
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HZ = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < HZ {
		goto ds
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(ou))) = H0
	if H0 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, ou)
	a = m.M
ds:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	H1 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < H1 {
		H2 = eU
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = H1 + 1
	aoM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H2 = aoM
lb:
	H3 = Fn10089(m, H2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H3
	if H3 == 0 {
		c = ot
		d = HY
		e = os
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H4 = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < H4 {
		goto dt
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = H5
	if H5 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
dt:
	ow = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ow
	aoN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ox = Fn10090(m, aoN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ox
	if ox == ow {
		LL = ow
		goto dr
	}
	oy = m.G1
	X = 1
	eV = 1498
	aoO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H6 = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[48])))
	aoP = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[89])))
	aoQ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[367])))
	r = Fn10087(m, ox, aoO, H6, H6, aoP, aoQ)
	a = m.M
	if r != 0 {
		goto lc
	}
	c = 0
	d = eV
	e = X
	goto a
dr:
	o = LL
	p = 1498
	q = 1
	goto b
lc:
	aoR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aoR == oz {
		eW = oz
		goto du
	}
	aoS = m.G1
	aoT = m.Env.PyDict_SetItemString(m, r, aoS+84701, oz)
	a = m.M
	if 0 <= aoT {
		goto ld
	}
	c = r
	d = eV
	e = X
	goto a
du:
	H7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < H7 {
		goto dv
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = H8
	if H8 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
dv:
	oA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oA
	cN = m.G1
	aoV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[368])))
	aoW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[89])))
	aoX = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[1])))
	aoY = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[369])))
	oB = Fn10086(m, cN+835200, aoV, oA, aoW, aoX, aoY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oB
	if oB == oA {
		goto dw
	}
	aoZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oB)
	a = m.M
	ao0 = m.G1
	ao1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oC = *(*int32)(unsafe.Add(a, uint32(ao0)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(ao1)+64)) = oC
	H9 = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < H9 {
		goto le
	}
	*(*int32)(unsafe.Add(a, uint32(oC))) = H9 + 1
le:
	ao2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ao3 = m.G11
	ao4 = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[101])))
	Ib = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ao2 != ao3 {
		goto lf
	}
	ao5 = m.Env.PyDict_SetItem(m, r, Ia, Ib)
	a = m.M
	Ic = ao5
lg:
	if Ic < 0 {
		goto dw
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Id = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Id {
		goto dx
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = Ie
	if Ie != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
dx:
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oE
	cO = m.G1
	ao7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[370])))
	ao8 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[89])))
	ao9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	apa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[371])))
	oF = Fn10086(m, cO+835216, ao7, oE, ao8, ao9, apa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oF
	if oF == oE {
		goto dy
	}
	apb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oF)
	a = m.M
	apc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	apd = m.G11
	ape = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[372])))
	Ig = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if apc != apd {
		goto lh
	}
	apf = m.Env.PyDict_SetItem(m, r, If, Ig)
	a = m.M
	Ih = apf
li:
	if Ih < 0 {
		goto dy
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ii = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < Ii {
		goto dz
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = Ij
	if Ij != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
dz:
	oH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oH
	cP = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[373])))
	api = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[89])))
	apj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	apk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[374])))
	oI = Fn10086(m, cP+835232, aph, oH, api, apj, apk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oI
	if oI == oH {
		goto dA
	}
	apl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oI)
	a = m.M
	apm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	apn = m.G11
	apo = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[304])))
	Il = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if apm != apn {
		goto lj
	}
	app = m.Env.PyDict_SetItem(m, r, Ik, Il)
	a = m.M
	Im = app
lk:
	if Im < 0 {
		goto dA
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	In = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < In {
		goto dB
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(oJ))) = Io
	if Io != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	apr = m.G1
	aps = *(*int32)(unsafe.Add(a, uint32(b)+72))
	apt = *(*int32)(unsafe.Add(a, uint32(apr)+uint32(_consts[48])))
	apu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oK = Fn10088(m, aps, apt, apu, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oK
	if oK != 0 {
		goto ll
	}
	c = r
	d = eV
	e = X
	goto a
ld:
	aoU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eW = aoU
	goto du
dw:
	c = r
	d = 1507
	e = X
	goto a
lf:
	ao6 = m.Env.PyObject_SetItem(m, r, Ia, Ib)
	a = m.M
	Ic = ao6
	goto lg
dy:
	c = r
	d = 1515
	e = X
	goto a
lh:
	apg = m.Env.PyObject_SetItem(m, r, If, Ig)
	a = m.M
	Ih = apg
	goto li
dA:
	c = r
	d = 1519
	e = X
	goto a
lj:
	apq = m.Env.PyObject_SetItem(m, r, Ik, Il)
	a = m.M
	Im = apq
	goto lk
ll:
	apv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oK)
	a = m.M
	Ip = m.G1
	apw = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[1])))
	apx = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[48])))
	apy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	apz = m.Env.PyDict_SetItem(m, apw, apx, apy)
	a = m.M
	if !(0 <= apz) {
		c = r
		d = eV
		e = X
		goto a
	}
	oL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Iq = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < Iq {
		goto dC
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = Ir
	if Ir != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Is = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Is {
		goto dD
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = It
	if It != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dD:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Iu = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < Iu {
		goto dE
	}
	Iv = Iu + -1
	*(*int32)(unsafe.Add(a, uint32(oM))) = Iv
	if Iv != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, oM)
	a = m.M
dE:
	Iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Iw
	oN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ix = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < Ix {
		goto dF
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = Iy
	if Iy != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	apA = m.G1
	apB = *(*int32)(unsafe.Add(a, uint32(apA)+uint32(_consts[45])))
	oO = Fn10084(m, apB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oO
	if oO == 0 {
		c = Iw
		d = 1528
		e = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oO
	Iz = 1
	IA = m.Env.PyTuple_FromArray(m, b+80, Iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = IA
	if IA == 0 {
		o = 0
		p = 1528
		q = Iz
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IB = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < IB {
		goto dG
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = IC
	if IC != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
dG:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	ID = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ID {
		IE = eX
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = ID + 1
	apC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IE = apC
lm:
	eY = 1
	eZ = 1528
	v = Fn10089(m, IE)
	a = m.M
	if v == 0 {
		c = 0
		d = eZ
		e = eY
		goto a
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IF = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < IF {
		goto dH
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(oQ))) = IG
	if IG != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, oQ)
	a = m.M
dH:
	IH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = IH
	oR = Fn10090(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oR
	if oR == IH {
		c = v
		d = eZ
		e = eY
		goto a
	}
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[375])))
	apD = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[89])))
	IK = 0
	oS = Fn10087(m, oR, v, IJ, IJ, apD, IK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oS
	if oS == IK {
		c = v
		d = eZ
		e = eY
		goto a
	}
	oT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == oT {
		e0 = oT
		goto ln
	}
	apE = m.G1
	apF = m.Env.PyDict_SetItemString(m, oS, apE+84701, oT)
	a = m.M
	if apF < 0 {
		c = v
		d = eZ
		e = eY
		goto a
	}
	apG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e0 = apG
ln:
	IL = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < IL {
		goto dI
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = IM
	if IM != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
dI:
	IN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = IN
	cQ = m.G1
	apH = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[376])))
	apI = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[89])))
	apJ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	apK = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[377])))
	oU = Fn10086(m, cQ+835248, apH, IN, apI, apJ, apK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oU
	if oU == 0 {
		o = v
		p = 1530
		q = 1
		goto b
	}
	apL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oU)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	apM = *(*int32)(unsafe.Add(a, uint32(oV)+4))
	apN = m.G11
	apO = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(apO)+uint32(_consts[101])))
	IP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if apM != apN {
		goto lo
	}
	apP = m.Env.PyDict_SetItem(m, oV, IO, IP)
	a = m.M
	IQ = apP
lp:
	if 0 <= IQ {
		goto lq
	}
	c = v
	d = 1530
	e = 1
	goto a
lo:
	apQ = m.Env.PyObject_SetItem(m, oV, IO, IP)
	a = m.M
	IQ = apQ
	goto lp
lq:
	oW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	IR = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < IR {
		goto dJ
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = IS
	if IS != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	apR = m.G1
	apS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	apT = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[375])))
	apU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oX = Fn10088(m, apS, apT, v, apU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oX
	if oX == 0 {
		o = v
		p = 1528
		q = 1
		goto b
	}
	apV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oX)
	a = m.M
	H = 1
	IT = m.G1
	apW = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[1])))
	apX = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[375])))
	apY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	apZ = m.Env.PyDict_SetItem(m, apW, apX, apY)
	a = m.M
	if !(0 <= apZ) {
		c = v
		d = 1528
		e = H
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	IU = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < IU {
		goto dK
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = IV
	if IV != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	IW = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < IW {
		goto dL
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = IX
	if IX != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	IY = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < IY {
		goto dM
	}
	IZ = IY + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = IZ
	if IZ != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	I0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I0 {
		goto dN
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = I1
	if I1 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ap0 = m.G1
	ap1 = *(*int32)(unsafe.Add(a, uint32(ap0)+uint32(_consts[52])))
	o1 = Fn10084(m, ap1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o1
	o2 = 1543
	if o1 == 0 {
		c = 0
		d = o2
		e = H
		goto a
	}
	I2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I2
	ap2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap2
	aw = Fn10092(m, o1, b+84, -2147483648)
	a = m.M
	ap3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn10064(m, ap3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I2
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I3 = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < I3 {
		goto dO
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(o3))) = I4
	if I4 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, o3)
	a = m.M
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if aw == 0 {
		c = 0
		d = o2
		e = H
		goto a
	}
	I5 = m.G1
	ap4 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[1])))
	ap5 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[378])))
	ap6 = m.Env.PyDict_SetItem(m, ap4, ap5, aw)
	a = m.M
	if !(0 <= ap6) {
		c = aw
		d = o2
		e = H
		goto a
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < I6 {
		goto dP
	}
	I7 = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = I7
	if I7 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
dP:
	o4 = 1546
	e1 = m.G1
	ap7 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[4])))
	I8 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[379])))
	ap8 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[89])))
	ap9 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[380])))
	w = Fn10087(m, 0, ap7, I8, I8, ap8, ap9)
	a = m.M
	if w == 0 {
		c = 0
		d = o4
		e = H
		goto a
	}
	cR = m.G1
	aqa = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[381])))
	I9 = 0
	aqb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[89])))
	aqc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	aqd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[382])))
	o5 = Fn10086(m, cR+835264, aqa, I9, aqb, aqc, aqd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o5
	if o5 == I9 {
		goto dQ
	}
	aqe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o5)
	a = m.M
	aqf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aqg = m.G11
	aqh = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(aqh)+uint32(_consts[101])))
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aqf != aqg {
		goto lr
	}
	aqi = m.Env.PyDict_SetItem(m, w, Ja, Jb)
	a = m.M
	Jc = aqi
ls:
	if Jc < 0 {
		goto dQ
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Jd = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < Jd {
		goto dR
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = Je
	if Je != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
dR:
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o7
	cS = m.G1
	aqk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[383])))
	aql = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[89])))
	aqm = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	aqn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[384])))
	o8 = Fn10086(m, cS+835280, aqk, o7, aql, aqm, aqn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o8
	if o8 == o7 {
		goto h
	}
	aqo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o8)
	a = m.M
	aqp = m.G1
	aqq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aqr = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[385])))
	Jf = 0
	Jg = m.Env.PyObject_CallObject(m, aqr, Jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aqq)+56)) = Jg
	if Jg == Jf {
		goto h
	}
	aqs = m.G1
	aqt = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[283])))
	o9 = Fn10084(m, aqt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o9
	if o9 == 0 {
		goto h
	}
	aqu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aqv = *(*int32)(unsafe.Add(a, uint32(aqu)+56))
	*(*int32)(unsafe.Add(a, uint32(aqv)+8)) = o9
	Jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jh
	aqw = m.G1
	aqx = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[284])))
	pa = Fn10084(m, aqx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pa
	if pa == Jh {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aqy = *(*int32)(unsafe.Add(a, uint32(e2)+56))
	*(*int32)(unsafe.Add(a, uint32(aqy)+12)) = pa
	aqz = m.G2
	*(*int32)(unsafe.Add(a, uint32(e2)+72)) = aqz + 5630
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aqA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aqB = m.G11
	aqC = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[386])))
	if aqA != aqB {
		goto lt
	}
	aqD = m.Env.PyDict_SetItem(m, w, Ji, e2)
	a = m.M
	Jj = aqD
lu:
	if Jj < 0 {
		goto h
	}
	pb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Jk = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < Jk {
		goto dS
	}
	Jl = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(pb))) = Jl
	if Jl != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Jm = m.G1
	aqF = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[379])))
	aqG = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[4])))
	aqH = m.G8
	pc = Fn10088(m, aqH, aqF, aqG, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pc
	if pc != 0 {
		goto lv
	}
	c = w
	d = o4
	e = H
	goto a
dQ:
	c = w
	d = 1551
	e = H
	goto a
lr:
	aqj = m.Env.PyObject_SetItem(m, w, Ja, Jb)
	a = m.M
	Jc = aqj
	goto ls
h:
	c = w
	d = 1562
	e = H
	goto a
lt:
	aqE = m.Env.PyObject_SetItem(m, w, Ji, e2)
	a = m.M
	Jj = aqE
	goto lu
lv:
	aqI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pc)
	a = m.M
	Jn = m.G1
	aqJ = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[1])))
	aqK = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[379])))
	aqL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aqM = m.Env.PyDict_SetItem(m, aqJ, aqK, aqL)
	a = m.M
	if !(0 <= aqM) {
		c = w
		d = o4
		e = H
		goto a
	}
	pd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Jo = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < Jo {
		goto dT
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(pd))) = Jp
	if Jp != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, pd)
	a = m.M
dT:
	pe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pe
	Jq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Jq {
		goto dU
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Jr
	if Jr != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
dU:
	e3 = 1575
	aqN = m.G1
	aqO = *(*int32)(unsafe.Add(a, uint32(aqN)+uint32(_consts[45])))
	ax = Fn10084(m, aqO)
	a = m.M
	if ax == 0 {
		c = pe
		d = e3
		e = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	e4 = 1
	Js = m.Env.PyTuple_FromArray(m, b+80, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Js
	if Js == 0 {
		c = ax
		d = e3
		e = e4
		goto a
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Jt {
		goto dV
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Ju
	if Ju != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dV:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Jv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Jv {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = Jv + 1
lw:
	Jw = Fn10089(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jw
	if Jw == 0 {
		c = af
		d = e3
		e = e4
		goto a
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Jx {
		goto dW
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Jy
	if Jy != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
dW:
	aqP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = Fn10090(m, aqP)
	a = m.M
	if u == 0 {
		c = pe
		d = e3
		e = e4
		goto a
	}
	Jz = m.G1
	aqQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[387])))
	aqR = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[89])))
	pf = Fn10087(m, u, aqQ, JA, JA, aqR, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pf
	if pf == 0 {
		o = u
		p = 1575
		q = 1
		goto b
	}
	aqS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aqS == pg {
		e5 = pg
		goto dX
	}
	aqT = m.G1
	aqU = m.Env.PyDict_SetItemString(m, pf, aqT+84701, pg)
	a = m.M
	if 0 <= aqU {
		goto lx
	}
	c = u
	d = 1575
	e = 1
	goto a
dX:
	JB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < JB {
		goto dY
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = JC
	if JC != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
dY:
	JD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = JD
	cT = m.G1
	aqW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[388])))
	aqX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[89])))
	aqY = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[389])))
	ph = Fn10086(m, cT+835296, aqW, JD, aqX, aqY, aqZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ph
	l = 1
	JE = 1577
	if ph != 0 {
		goto ly
	}
	c = u
	d = JE
	e = l
	goto a
lx:
	aqV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e5 = aqV
	goto dX
ly:
	aq0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ph)
	a = m.M
	pi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq1 = *(*int32)(unsafe.Add(a, uint32(pi)+4))
	aq2 = m.G11
	aq3 = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(aq3)+uint32(_consts[101])))
	JG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq1 != aq2 {
		goto lz
	}
	aq4 = m.Env.PyDict_SetItem(m, pi, JF, JG)
	a = m.M
	JH = aq4
lA:
	if 0 <= JH {
		goto lB
	}
	c = u
	d = JE
	e = l
	goto a
lz:
	aq5 = m.Env.PyObject_SetItem(m, pi, JF, JG)
	a = m.M
	JH = aq5
	goto lA
lB:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	JI = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < JI {
		goto dZ
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = JJ
	if JJ != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
dZ:
	JK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = JK
	cU = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[390])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[89])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[391])))
	pk = Fn10086(m, cU+835312, aq6, JK, aq7, aq8, aq9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pk
	JL = 1589
	if pk == 0 {
		c = u
		d = JL
		e = l
		goto a
	}
	ara = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pk)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	arb = *(*int32)(unsafe.Add(a, uint32(pl)+4))
	arc = m.G11
	ard = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(ard)+uint32(_consts[339])))
	JN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if arb != arc {
		goto lC
	}
	are = m.Env.PyDict_SetItem(m, pl, JM, JN)
	a = m.M
	JO = are
lD:
	if 0 <= JO {
		goto lE
	}
	c = u
	d = JL
	e = l
	goto a
lC:
	arf = m.Env.PyObject_SetItem(m, pl, JM, JN)
	a = m.M
	JO = arf
	goto lD
lE:
	pm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	JP = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < JP {
		goto d0
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = JQ
	if JQ != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, pm)
	a = m.M
d0:
	JR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = JR
	cV = m.G1
	arg = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[392])))
	arh = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[89])))
	ari = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	arj = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[393])))
	pn = Fn10086(m, cV+835328, arg, JR, arh, ari, arj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pn
	JS = 1594
	if pn == 0 {
		c = u
		d = JS
		e = l
		goto a
	}
	ark = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pn)
	a = m.M
	arl = m.G1
	arm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	po = *(*int32)(unsafe.Add(a, uint32(arl)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(arm)+64)) = po
	JT = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < JT {
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(po))) = JT + 1
lF:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	arn = *(*int32)(unsafe.Add(a, uint32(pp)+4))
	aro = m.G11
	arp = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(arp)+uint32(_consts[325])))
	JV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if arn != aro {
		goto lG
	}
	arq = m.Env.PyDict_SetItem(m, pp, JU, JV)
	a = m.M
	JW = arq
lH:
	if 0 <= JW {
		goto lI
	}
	c = u
	d = JS
	e = l
	goto a
lG:
	arr = m.Env.PyObject_SetItem(m, pp, JU, JV)
	a = m.M
	JW = arr
	goto lH
lI:
	pq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	JX = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < JX {
		goto d1
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = JY
	if JY != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, pq)
	a = m.M
d1:
	JZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = JZ
	cW = m.G1
	ars = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[394])))
	art = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[89])))
	aru = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	arv = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[395])))
	pr = Fn10086(m, cW+835344, ars, JZ, art, aru, arv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pr
	J0 = 1597
	if pr == 0 {
		c = u
		d = J0
		e = l
		goto a
	}
	arw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pr)
	a = m.M
	arx = m.G1
	ary = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ps = *(*int32)(unsafe.Add(a, uint32(arx)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(ary)+64)) = ps
	J1 = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < J1 {
		goto lJ
	}
	*(*int32)(unsafe.Add(a, uint32(ps))) = J1 + 1
lJ:
	pt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	arz = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	arA = m.G11
	arB = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(arB)+uint32(_consts[296])))
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if arz != arA {
		goto lK
	}
	arC = m.Env.PyDict_SetItem(m, pt, J2, J3)
	a = m.M
	J4 = arC
lL:
	if 0 <= J4 {
		goto lM
	}
	c = u
	d = J0
	e = l
	goto a
lK:
	arD = m.Env.PyObject_SetItem(m, pt, J2, J3)
	a = m.M
	J4 = arD
	goto lL
lM:
	pu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J5 = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < J5 {
		goto d2
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = J6
	if J6 != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, pu)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	arE = m.G1
	arF = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[387])))
	arG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	arH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pv = Fn10088(m, u, arF, arG, arH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pv
	J7 = 1575
	if pv == 0 {
		c = u
		d = J7
		e = l
		goto a
	}
	arI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pv)
	a = m.M
	J8 = m.G1
	arJ = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[1])))
	arK = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[387])))
	arL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	arM = m.Env.PyDict_SetItem(m, arJ, arK, arL)
	a = m.M
	if !(0 <= arM) {
		c = u
		d = J7
		e = l
		goto a
	}
	pw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J9 = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < J9 {
		goto d3
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = Ka
	if Ka != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	px = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Kb = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < Kb {
		goto d4
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = Kc
	if Kc != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Kd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Kd {
		goto d5
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Ke
	if Ke != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d5:
	py = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kf = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < Kf {
		goto d6
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = Kg
	if Kg != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
d6:
	Kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kh
	cX = m.G1
	arN = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[37])))
	arO = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[89])))
	arP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	arQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[396])))
	pz = Fn10086(m, cX+835360, arN, Kh, arO, arP, arQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pz
	Ki = 1607
	if pz == 0 {
		c = 0
		d = Ki
		e = l
		goto a
	}
	arR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pz)
	a = m.M
	Kj = m.G1
	arS = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[1])))
	arT = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[37])))
	arU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	arV = m.Env.PyDict_SetItem(m, arS, arT, arU)
	a = m.M
	if !(0 <= arV) {
		c = 0
		d = Ki
		e = l
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kk = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < Kk {
		goto d7
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(pA))) = Kl
	if Kl != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
d7:
	Km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Km
	cY = m.G1
	arW = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[397])))
	arX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[89])))
	arY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	arZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[398])))
	pB = Fn10086(m, cY+835376, arW, Km, arX, arY, arZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pB
	Kn = 1619
	if pB == 0 {
		c = 0
		d = Kn
		e = l
		goto a
	}
	ar0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pB)
	a = m.M
	Ko = m.G1
	ar1 = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[1])))
	ar2 = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[397])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ar4 = m.Env.PyDict_SetItem(m, ar1, ar2, ar3)
	a = m.M
	if !(0 <= ar4) {
		c = 0
		d = Kn
		e = l
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kp = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < Kp {
		goto d8
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = Kq
	if Kq != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
d8:
	Kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kr
	cZ = m.G1
	ar5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[35])))
	ar6 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[89])))
	ar7 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	ar8 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[399])))
	pD = Fn10086(m, cZ+835392, ar5, Kr, ar6, ar7, ar8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pD
	Ks = 1630
	if pD == 0 {
		c = 0
		d = Ks
		e = l
		goto a
	}
	ar9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pD)
	a = m.M
	Kt = m.G1
	asa = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[1])))
	asb = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[35])))
	asc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asd = m.Env.PyDict_SetItem(m, asa, asb, asc)
	a = m.M
	if !(0 <= asd) {
		c = 0
		d = Ks
		e = l
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ku = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < Ku {
		goto d9
	}
	Kv = Ku + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = Kv
	if Kv != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
d9:
	Kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Kw
	c0 = m.G1
	ase = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[400])))
	asf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[89])))
	asg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	ash = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[401])))
	pF = Fn10086(m, c0+835408, ase, Kw, asf, asg, ash)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pF
	Kx = 1642
	if pF == 0 {
		c = 0
		d = Kx
		e = l
		goto a
	}
	asi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pF)
	a = m.M
	Ky = m.G1
	asj = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[1])))
	ask = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[400])))
	asl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asm = m.Env.PyDict_SetItem(m, asj, ask, asl)
	a = m.M
	if !(0 <= asm) {
		c = 0
		d = Kx
		e = l
		goto a
	}
	pG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Kz = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < Kz {
		goto ea
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = KA
	if KA != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
ea:
	KB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KB
	c1 = m.G1
	asn = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[402])))
	aso = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[89])))
	asp = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	asq = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[403])))
	pH = Fn10086(m, c1+835424, asn, KB, aso, asp, asq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pH
	KC = 1653
	if pH == 0 {
		c = 0
		d = KC
		e = l
		goto a
	}
	asr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pH)
	a = m.M
	KD = m.G1
	ass = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[1])))
	ast = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[402])))
	asu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asv = m.Env.PyDict_SetItem(m, ass, ast, asu)
	a = m.M
	if !(0 <= asv) {
		c = 0
		d = KC
		e = l
		goto a
	}
	pI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KE = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < KE {
		goto eb
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = KF
	if KF != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
eb:
	KG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KG
	c2 = m.G1
	asw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[38])))
	asx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[89])))
	asy = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	asz = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[404])))
	pJ = Fn10086(m, c2+835440, asw, KG, asx, asy, asz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pJ
	KH = 1657
	if pJ == 0 {
		c = 0
		d = KH
		e = l
		goto a
	}
	asA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pJ)
	a = m.M
	KI = m.G1
	asB = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[1])))
	asC = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[38])))
	asD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asE = m.Env.PyDict_SetItem(m, asB, asC, asD)
	a = m.M
	if !(0 <= asE) {
		c = 0
		d = KH
		e = l
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KJ = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < KJ {
		goto ec
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = KK
	if KK != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, pK)
	a = m.M
ec:
	KL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KL
	pL = m.Env.PyList_New(m, KL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pL
	KM = 1669
	if pL == 0 {
		c = 0
		d = KM
		e = l
		goto a
	}
	KN = m.G1
	asF = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[1])))
	asG = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[405])))
	asH = m.Env.PyDict_SetItem(m, asF, asG, pL)
	a = m.M
	if !(0 <= asH) {
		c = 0
		d = KM
		e = l
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KO = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 1073741823 < KO {
		goto ed
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(pM))) = KP
	if KP != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, pM)
	a = m.M
ed:
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pN
	KQ = m.G1
	asI = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[1])))
	asJ = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[406])))
	asK = m.G10
	asL = m.Env.PyDict_SetItem(m, asI, asJ, asK)
	a = m.M
	if !(pN <= asL) {
		c = pN
		d = 1670
		e = l
		goto a
	}
	c3 = m.G1
	asM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[407])))
	asN = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[89])))
	asO = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	asP = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[408])))
	pO = Fn10086(m, c3+835456, asM, 0, asN, asO, asP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pO
	KR = 1672
	if pO == 0 {
		c = 0
		d = KR
		e = l
		goto a
	}
	asQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pO)
	a = m.M
	KS = 0
	KT = m.G1
	asR = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[1])))
	asS = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[407])))
	asT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asU = m.Env.PyDict_SetItem(m, asR, asS, asT)
	a = m.M
	if asU < KS {
		c = KS
		d = KR
		e = l
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	KU = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < KU {
		goto ee
	}
	KV = KU + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = KV
	if KV != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	KW = m.G1
	asV = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = asV
	e6 = 1
	asW = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[21])))
	e7 = Fn10076(m, asW, b+80, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e7
	pQ = 1688
	if e7 == 0 {
		c = 0
		d = pQ
		e = e6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	asX = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[53])))
	ay = Fn10077(m, e7, KX)
	a = m.M
	if ay == 0 {
		c = 0
		d = pQ
		e = e6
		goto a
	}
	asY = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(asY)+uint32(_consts[1])))
	as0 = m.Env.PyDict_SetItem(m, asZ, KX, ay)
	a = m.M
	if !(0 <= as0) {
		c = ay
		d = pQ
		e = e6
		goto a
	}
	KY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < KY {
		goto ef
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = KZ
	if KZ != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ef:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K0 = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < K0 {
		goto eg
	}
	K1 = K0 + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = K1
	if K1 != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, pR)
	a = m.M
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	as1 = m.G1
	as2 = *(*int32)(unsafe.Add(a, uint32(as1)+uint32(_consts[375])))
	pS = Fn10084(m, as2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pS
	K2 = 1694
	K3 = 1
	if pS == 0 {
		o = 0
		p = K2
		q = K3
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K4 = Fn10092(m, pS, b+84, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K4
	pT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K5 = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < K5 {
		pU = K4
		goto lN
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = K6
	if K6 != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
lO:
	as3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pU = as3
lN:
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pV
	if pU == pV {
		o = pV
		p = K2
		q = K3
		goto b
	}
	K7 = 0
	x = 1
	K8 = m.G1
	as4 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[1])))
	as5 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[409])))
	as6 = m.Env.PyDict_SetItem(m, as4, as5, pU)
	a = m.M
	if !(K7 <= as6) {
		c = K7
		d = 1694
		e = x
		goto a
	}
	pW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K9 = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < K9 {
		goto eh
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(pW))) = La
	if La != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, pW)
	a = m.M
eh:
	Lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lb
	c4 = m.G1
	as7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[73])))
	as8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[89])))
	as9 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	ata = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[410])))
	pX = Fn10086(m, c4+835472, as7, Lb, as8, as9, ata)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pX
	if pX == 0 {
		c = 0
		d = 1696
		e = x
		goto a
	}
	atb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pX)
	a = m.M
	Lc = m.G1
	atc = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[1])))
	atd = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[73])))
	ate = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atf = m.Env.PyDict_SetItem(m, atc, atd, ate)
	a = m.M
	if !(0 <= atf) {
		c = 0
		d = 1696
		e = x
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ld = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < Ld {
		goto ei
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = Le
	if Le != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
ei:
	Lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lf
	c5 = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[39])))
	ath = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[89])))
	ati = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	atj = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[411])))
	pZ = Fn10086(m, c5+835488, atg, Lf, ath, ati, atj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pZ
	if pZ == 0 {
		c = 0
		d = 1724
		e = x
		goto a
	}
	atk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pZ)
	a = m.M
	Lg = m.G1
	atl = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[1])))
	atm = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[39])))
	atn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ato = m.Env.PyDict_SetItem(m, atl, atm, atn)
	a = m.M
	if !(0 <= ato) {
		c = 0
		d = 1724
		e = x
		goto a
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Lh = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < Lh {
		goto ej
	}
	Li = Lh + -1
	*(*int32)(unsafe.Add(a, uint32(p0))) = Li
	if Li != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
ej:
	Lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lj
	c6 = m.G1
	atp = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[296])))
	atq = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[89])))
	atr = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	ats = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[412])))
	p1 = Fn10086(m, c6+835504, atp, Lj, atq, atr, ats)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p1
	if p1 == 0 {
		c = 0
		d = 1734
		e = x
		goto a
	}
	att = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p1)
	a = m.M
	Lk = m.G1
	atu = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[1])))
	atv = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[296])))
	atw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atx = m.Env.PyDict_SetItem(m, atu, atv, atw)
	a = m.M
	if !(0 <= atx) {
		c = 0
		d = 1734
		e = x
		goto a
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ll = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < Ll {
		goto ek
	}
	Lm = Ll + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = Lm
	if Lm != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aty = m.G1
	atz = *(*int32)(unsafe.Add(a, uint32(aty)+uint32(_consts[18])))
	p3 = Fn10084(m, atz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p3
	if p3 == 0 {
		c = 0
		d = 1779
		e = x
		goto a
	}
	atA = m.G1
	atB = *(*int32)(unsafe.Add(a, uint32(atA)+uint32(_consts[413])))
	Ln = m.Env.PyObject_HasAttrWithError(m, p3, atB)
	a = m.M
	if Ln == -1 {
		c = 0
		d = 1779
		e = x
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Lo = *(*int32)(unsafe.Add(a, uint32(p4)))
	if 1073741823 < Lo {
		goto el
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(p4))) = Lp
	if Lp != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, p4)
	a = m.M
el:
	Lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Lq
	if Ln == Lq {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c7 = 1780
	atC = m.G1
	atD = *(*int32)(unsafe.Add(a, uint32(atC)+uint32(_consts[18])))
	Y = Fn10084(m, atD)
	a = m.M
	if Y != 0 {
		goto lP
	}
	c = 0
	d = c7
	e = x
	goto a
em:
	p8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p8
	if p8 == 0 {
		goto G
	}
	LH = 0
	LI = m.G1
	atQ = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[1])))
	atR = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[414])))
	atS = m.Env.PyDict_SetItem(m, atQ, atR, p8)
	a = m.M
	if atS < LH {
		C = LH
		goto c
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	LJ = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < LJ {
		goto f
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = LK
	if LK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
	goto f
lP:
	atE = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(atE)+uint32(_consts[413])))
	atF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Ls = *(*int32)(unsafe.Add(a, uint32(atF)+72))
	if Ls == 0 {
		goto lQ
	}
	atG = m.T0[Ls].(func(*base.Module, int32, int32) int32)(m, Y, Lr)
	a = m.M
	p5 = atG
lR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p5
	if p5 != 0 {
		goto lS
	}
	c = Y
	d = c7
	e = x
	goto a
lQ:
	atH = m.Env.PyObject_GetAttr(m, Y, Lr)
	a = m.M
	p5 = atH
	goto lR
lS:
	Lt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Lt {
		goto en
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Lu
	if Lu != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
en:
	atI = m.G1
	atJ = *(*int32)(unsafe.Add(a, uint32(atI)+uint32(_consts[296])))
	az = Fn10084(m, atJ)
	a = m.M
	if az == 0 {
		c = 0
		d = c7
		e = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	atK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = atK
	atL = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(atL)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c8
	if c8 == 0 {
		c = az
		d = c7
		e = x
		goto a
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Lv {
		Lw = c8
		goto lT
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = Lv + 1
	atM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lw = atM
lT:
	atN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	atO = m.Env.PyObject_Vectorcall(m, atN, b+84, int32(-2147483648), Lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = atO
	atP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10064(m, atP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Lx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Lx {
		goto eo
	}
	Ly = Lx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Ly
	if Ly != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
eo:
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lz = *(*int32)(unsafe.Add(a, uint32(p6)))
	if 1073741823 < Lz {
		goto ep
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(p6))) = LA
	if LA != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, p6)
	a = m.M
ep:
	LB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = LB
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	LC = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < LC {
		goto eq
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = LD
	if LD != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, p7)
	a = m.M
eq:
	LE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = LE
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if e8 == LE {
		c = LB
		d = c7
		e = x
		goto a
	}
	LF = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < LF {
		goto er
	}
	LG = LF + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = LG
	if LG != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
er:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto em
eM:
	LP = LO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = LP
	LQ = 0
	if LP == LQ {
		LR = qa
		goto B
	}
	c = LQ
	d = qa
	e = 0
	goto a
ew:
	at9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if at9 != 0 {
		goto f
	}
	aua = m.G1
	aub = m.G3
	auc = *(*int32)(unsafe.Add(a, uint32(aub)))
	m.Env.PyErr_SetString(m, auc, aua+47519)
	a = m.M
	goto f
ey:
	Me = 0
	goto ez
}
func Fn10324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, hb, b, hc, bV, bW, cK, bX, hd, he, G, aW, hf, hg, hh, aX int32
	var cL, k, U, d, aY, ap, hi, bY, H, hj, cM, bZ, aZ, hk, hl, hm int32
	var cN, cO, cP, b0, cQ, hn, cR, cS, ho, b1, hp, aq, cT, cU, hq, hr int32
	var hs, cV, a0, ht, a1, cW, hu, hv, hw, hx, cX, hy, a2, hz, cY, hA int32
	var cZ, hB, c, c0, hC, b2, hD, ar, c1, c2, hE, hF, hG, c3, b3, I int32
	var a3, c4, hH, hI, hJ, c5, hK, s, hL, hM, as, at, c6, c7, b4, b5 int32
	var c8, c9, t, J, a4, a5, da, e, db, dc, dd, de, df, a6, hN, hO int32
	var hP, b6, dg, dh, b7, hQ, j, b8, di, hR, b9, dj, hS, dk, hT, hU int32
	var hV, hW, V, au, dl, dm, ca, cb, dn, do, u, a7, K, a8, av, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, hX, hY, cc, cd, dz, dA, ce int32
	var cf, dB, dC, a9, ba, aw, bb, ax, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var bc, dL, dM, dN, bd, dO, dP, cg, be, dQ, dR, dS, ay, az, aA, L int32
	var N, O, P, bf, dT, dU, ch, l, v, f, n, dV, bg, dW, dX, dY int32
	var bh, dZ, d0, W, d1, d2, d3, hZ, Q, w, h0, d4, h1, h2, h3, h4 int32
	var h5, ci, d5, d6, cj, h6, d7, ck, d8, h7, h8, cl, d9, o, ea, h9 int32
	var eb, ia, ec, ib, ic, id, ie, ed, X, ee, ef, aB, eg, ig, ih, ii int32
	var ij, ik, eh, il, ei, im, in, Y, cm, ej, ek, el, io, bi, em, ip int32
	var iq, ir, is, en, it, eo, iu, iv, cn, iw, ep, ix, eq, iy, iz, co int32
	var p, bj, er, iA, iB, iC, es, iD, x, iE, iF, cp, cq, et, eu, ev int32
	var ew, Z, R, ex, ey, iG, ez, iH, S, eA, bk, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, aC, eM, iI, iJ, iK, iL, iM, eN, iN, eO int32
	var iO, iP, aa, cr, eP, eQ, eR, iQ, bl, eS, iR, iS, iT, iU, eT, iV int32
	var eU, iW, iX, cs, bm, eV, iY, iZ, i0, eW, i1, h, bn, eX, i2, i3 int32
	var i4, eY, eZ, i5, y, i6, i7, aD, aE, e0, e1, ct, cu, e2, e3, z int32
	var bo, T, bp, e4, i, e5, e6, e7, e8, cv, ab, i8, i9, e9, fa, fb int32
	var cw, ja, cx, bq, fc, g, jb, fd, jc, jd, cy, fe, je, jf, jg, jh int32
	var cz, ff, br, fg, fh, fi, fj, bs, fk, fl, fm, bt, fn, fo, fp, bu int32
	var fq, fr, fs, bv, ji, ft, bw, bx, fu, fv, fw, fx, fy, fz, ac, ad int32
	var ae, cA, aF, aG, fA, fB, fC, fD, fE, cB, by, bz, af, A, B, aH int32
	var C, D, aI, E, aJ, aK, bA, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var q, cC, jj, fO, fP, cD, fQ, aL, fR, cE, fS, aM, aN, fT, fU, fV int32
	var fW, bB, fX, fY, fZ, f0, f1, f2, ag, bC, bD, jk, jl, bE, f3, f4 int32
	var f5, f6, f7, f8, cF, aO, aP, aQ, f9, bF, jm, bG, bH, ga, gb, gc int32
	var gd, ge, gf, aR, bI, bJ, gg, gh, gi, bK, gj, gk, gl, bL, gm, gn int32
	var gp, r, cG, jn, gq, gr, gs, cH, gt, aS, gu, cI, gv, aT, aU, gw int32
	var jo, gx, jp, gy, gz, gA, bM, gB, gC, gD, gE, gF, gG, ah, bN, bO int32
	var jq, jr, bP, gH, gI, gJ, gK, gL, gM, bQ, bR, gN, gO, bS, gP, gQ int32
	var bT, gR, gS, gT, ai, aj, F, ak, js, gU, jt, gV, gW, gX, gY, gZ int32
	var al, am, an, ao, g0, g1, ju, g2, jv, g3, jw, g4, g5, g6, g7, bU int32
	var g8, g9, ha, aV int32
	var jx int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hh, hm, hw, hJ, ii, ir, iC, iK, iT, i0, i4, jl, jr
	cJ = 0
	hb = m.G0
	b = hb - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
	hc = m.G1
	jx = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jx
	if l3 == cJ {
		goto as
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bV < 0 {
		goto a
	}
	if bV == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ + 44614
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ + 104833
	hk = m.G12
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, aZ+104287, b+144)
	a = m.M
a:
	ha = m.G1
	Fn10080(m, ha+44580, 1461, ha+2360)
	a = m.M
	aV = 0
d:
	m.G0 = b + 272
	return aV
au:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cR
	cS = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[54])))
	hp = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, ho, b1, hp)
	a = m.M
	if aq == 0 {
		goto a3
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cT {
		a0 = aq
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT + 1
	a0 = aq
av:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	ht = m.G5
	if a0 != ht {
		c = a0
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a1 != 0 {
		goto a4
	}
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW + 44632
	hu = m.G13
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, cW+57119, b+112)
	a = m.M
	hx = m.G5
	ay = hx
	az = 0
	aA = 1466
f:
	L = ay
	N = az
	O = 0
	P = aA
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bf == 0 {
		l = L
		v = N
		f = O
		n = P
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dT {
		l = L
		v = N
		f = O
		n = P
		goto g
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dU
	if dU != 0 {
		l = L
		v = N
		f = O
		n = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	l = L
	v = N
	f = O
	n = P
g:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dV
	bg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bg == dV {
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dW {
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dX
	if dX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
m:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dY
	bh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bh == dY {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
n:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = W
	if v == W {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	d3 = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	hZ = m.G16
	if d3 != 0 {
		goto a5
	}
	aO = 0
	aP = W
	aQ = n
h:
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bF = *(*int32)(unsafe.Add(a, uint32(f9)))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(f9))) = jm
	bG = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bF == 0 {
		goto p
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ga {
		goto p
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gb
	if gb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
p:
	if bH == 0 {
		goto q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gc {
		goto q
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gd
	if gd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	if bG == 0 {
		goto r
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ge {
		goto r
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gf
	if gf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
r:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bJ == bI {
		goto s
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gg {
		goto s
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gh
	if gh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
s:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gi
	bK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bK == gi {
		goto t
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gj {
		goto t
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gk
	if gk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
t:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gl
	bL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bL == gl {
		goto u
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gm {
		goto u
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gn
	if gn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
u:
	gp = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	r = *(*int32)(unsafe.Add(a, uint32(gp)))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(gp))) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cG
	if r == cG {
		goto a6
	}
	jn = m.G5
	if r != jn {
		goto a7
	}
a6:
	gq = 0
	if r == gq {
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gr {
		goto v
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gs
	if gs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	gv = 0
	aT = gv
	aU = gv
	gw = gq
a8:
	Fn10081(m, aR, b+260, b+264, b+268)
	a = m.M
	jo = m.G5
	gx = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < gx {
		goto a9
	}
	jp = m.G5
	*(*int32)(unsafe.Add(a, uint32(jp))) = gx + 1
a9:
	if f == 0 {
		goto w
	}
	gy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gy {
		goto w
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gz
	if gz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	gA = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gw
	if bM == 0 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gB {
		goto x
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gC
	if gC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
x:
	if aU == 0 {
		goto y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gD {
		goto y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gE
	if gE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
y:
	if aT == 0 {
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gF {
		goto z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gG
	if gG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+268))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bO == 0 {
		goto aw
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if jq == ah {
		goto aw
	}
	jr = m.Env.PyException_SetTraceback(m, bO, ah)
	a = m.M
aw:
	bP = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	*(*int32)(unsafe.Add(a, uint32(aR)+88)) = bO
	if bP == 0 {
		goto A
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gH {
		goto A
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gI
	if gI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
A:
	if bN == 0 {
		goto B
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gJ {
		goto B
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gK
	if gK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
B:
	if ah == 0 {
		goto C
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gL {
		goto C
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gM
	if gM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bR == bQ {
		goto D
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gN {
		goto D
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gO
	if gO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
D:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bS == 0 {
		goto E
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gP {
		goto E
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gQ
	if gQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
E:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bT == 0 {
		goto F
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gR {
		goto F
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gS
	if gS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
F:
	gT = m.G1
	Fn10080(m, gT+44580, aQ, gT+2360)
	a = m.M
	al = l
	am = 0
	an = aO
	ao = aP
ax:
	if al == 0 {
		goto G
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g0 {
		goto G
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g1
	if g1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	ju = m.G5
	g2 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < g2 {
		goto ay
	}
	jv = m.G5
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = g3
	if g3 != 0 {
		goto ay
	}
	jw = m.G5
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
ay:
	if an == 0 {
		goto H
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g4 {
		goto H
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g5
	if g5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	if ao == 0 {
		goto I
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g6 {
		goto I
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g7
	if g7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bU == 0 {
		aV = am
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g8 {
		aV = am
		goto d
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = g9
	if g9 != 0 {
		aV = am
		goto d
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	aV = am
	goto d
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = H
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cP + 1
bb:
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b0
	cQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cQ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cQ + 1
bc:
	hn = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	cR = hn
	goto au
bd:
	if G == 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto a
J:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = U
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aY = b + 212
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bY = hi
be:
	H = *(*int32)(unsafe.Add(a, uint32(bY)))
	if H == 0 {
		goto bf
	}
	hj = m.G5
	if H != hj {
		goto ba
	}
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if cM != 0 {
		bY = cM
		goto be
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bZ
	cR = bZ
	goto au
as:
	if l2 != 1 {
		goto a2
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cL {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cL + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aX
	k = aX
	goto J
at:
	bX = 0
	hd = m.G1
	he = Fn10172(m, l3, l1+l2<<2, b+208, bX, b+204, l2, bV, hd+44614, bX)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if he < bX {
		goto bd
	}
	if l2 != 0 {
		k = G
		goto J
	}
	if G != 0 {
		k = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW + 44614
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW + 104833
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, aW+104287, b+176)
	a = m.M
	goto a
a1:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cK + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bW
	goto at
b:
	js = m.G5
	gU = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < gU {
		goto bi
	}
	jt = m.G5
	*(*int32)(unsafe.Add(a, uint32(jt))) = gU + 1
bi:
	if F == 0 {
		goto K
	}
	gV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gV {
		goto K
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gW
	if gW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	gX = m.G5
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < gY {
		al = ai
		am = gX
		an = aj
		ao = ak
		goto ax
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = gY + 1
	al = ai
	am = gZ
	an = aj
	ao = ak
	goto ax
az:
	ch = 0
	l = ch
	v = ch
	f = ch
	n = 1464
	goto g
a3:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bj
	}
	hq = m.G16
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, cU, hr)
	a = m.M
	if hs == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cV = Fn10099(m, b1)
	a = m.M
	if cV == 0 {
		goto az
	}
	a0 = cV
	goto av
e:
	c0 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[55])))
	hD = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hC, b2, hD)
	a = m.M
	if ar == 0 {
		goto bk
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = c1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ar
	I = ar
bm:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a3 != 0 {
		goto bn
	}
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4 + 36696
	hH = m.G13
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, c4+57119, b+128)
	a = m.M
bo:
	ay = c
	az = 0
	aA = 1468
	goto f
a4:
	cX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cX {
		a2 = a1
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cX + 1
	hy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = hy
bp:
	hz = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < cY {
		c = a2
		goto e
	}
	hA = m.G5
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = cZ
	if cZ != 0 {
		c = a2
		goto e
	}
	hB = m.G5
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
	c = a2
	goto e
bn:
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c5 {
		s = a3
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c5 + 1
	hK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = hK
bq:
	hL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hM = m.G21
	if hL == hM {
		goto br
	}
	t = 0
	J = s
	a4 = aY
	a5 = -2147483648
L:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t
	e = Fn10092(m, J, a4, a5)
	a = m.M
	if t == da {
		goto M
	}
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		goto M
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dc
	if dc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dd {
		goto aA
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = de
	if de != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	df = 0
	a6 = 1468
	if e != 0 {
		goto bs
	}
	L = c
	N = 0
	O = df
	P = a6
	goto l
bk:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aB
	}
	hE = m.G16
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, c2, hF)
	a = m.M
	if hG != 0 {
		goto bt
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c3
	ay = c
	az = c3
	aA = 1468
	goto f
aB:
	b3 = Fn10099(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b3
	if b3 == 0 {
		goto bo
	}
	I = b3
	goto bm
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
br:
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	at = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c6 + 1
bu:
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c7 + 1
bv:
	b4 = 1
	b5 = b + 208
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		t = at
		J = as
		a4 = b5
		a5 = b4
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		t = at
		J = as
		a4 = b5
		a5 = b4
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = at
	J = as
	a4 = b5
	a5 = b4
	goto L
bs:
	hN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hO = m.G32
	if hN != hO {
		goto aC
	}
	hP = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if hP == 0 {
		goto aC
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		dh = b6
		goto bw
	}
	dg = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	dh = dg
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e
	j = e
	b8 = dh
bx:
	if 1073741823 < b8 {
		goto aD
	}
	di = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	hR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hR <= b9 {
		goto by
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dj + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b9 + 1
	hS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(hS+b9<<2))) = k
bA:
	hU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hV = m.G21
	if hU == hV {
		goto bB
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	u = 0
	a7 = -2147483647
	K = hW
	a8 = aY
N:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	av = Fn10092(m, K, a8, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = av
	if u == 0 {
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto O
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dr {
		goto aE
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ds
	if ds != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		goto aF
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dw
	if av == dw {
		ay = c
		az = dt
		aA = a6
		goto f
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dy + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hY = m.G21
	if hX != hY {
		a9 = -2147483647
		ba = aY
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dz + 1
bD:
	dA = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dA {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dA + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cd
	ce = 2
	cf = b + 208
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		a9 = ce
		ba = cf
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		a9 = ce
		ba = cf
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a9 = ce
	ba = cf
P:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aw
	bb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ax = Fn10092(m, bb, ba, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ax
	if aw == 0 {
		goto Q
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto Q
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dG {
		goto aG
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dH
	if dH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if ax != 0 {
		goto bF
	}
	L = c
	N = dF
	O = av
	P = 1470
	goto l
aC:
	b7 = m.Env.PySequence_List(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b7
	if b7 == 0 {
		L = c
		N = e
		O = df
		P = a6
		goto l
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	j = b7
	b8 = hQ
	goto bx
by:
	dk = 0
	hT = m.Env.PyList_Append(m, j, k)
	a = m.M
	if hT < dk {
		ay = c
		az = dk
		aA = a6
		goto f
	}
	goto bA
bB:
	V = *(*int32)(unsafe.Add(a, uint32(I)+8))
	au = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dl + 1
bG:
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dm {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dm + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = V
	ca = 2
	cb = b + 208
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dn {
		u = au
		a7 = ca
		K = V
		a8 = cb
		goto N
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = do
	if do != 0 {
		u = au
		a7 = ca
		K = V
		a8 = cb
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = au
	a7 = ca
	K = V
	a8 = cb
	goto N
bF:
	dI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dI {
		goto aH
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ
	if dJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aH:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dK
	bc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bc == dK {
		goto R
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dL {
		goto R
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dM
	if dM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dN
	bd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bd == dN {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dO {
		goto S
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dP
	if dP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
S:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cg
	be = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if be == cg {
		goto T
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
T:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dS
	ai = c
	aj = dS
	F = av
	ak = cg
	goto b
a5:
	Q = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	w = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if Q == w {
		goto U
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(h0)+84))
	if d4&67108864 == 0 {
		goto bI
	}
	h1 = Fn10097(m, Q, w)
	a = m.M
	cl = h1
aI:
	if cl == 0 {
		aO = 0
		aP = W
		aQ = n
		goto h
	}
U:
	d9 = m.G1
	Fn10080(m, d9+44580, n, d9+2360)
	a = m.M
	Fn10081(m, ap, b+256, b+248, b+252)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ea + 1
bJ:
	h9 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[417])))
	ia = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ia)+76))
	if ec == 0 {
		goto bK
	}
	ib = m.G9
	ic = m.T0[ec].(func(*base.Module, int32, int32, int32) int32)(m, o, eb, ib)
	a = m.M
	ed = ic
bL:
	if 0 <= ed {
		goto bM
	}
	X = 0
	A = o
	B = X
	aH = X
	C = X
	D = X
	aI = X
	E = X
	aJ = 1472
i:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bA
	if E == bA {
		goto V
	}
	fF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fF {
		goto V
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fG
	if fG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if B == 0 {
		goto W
	}
	fH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fH {
		goto W
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fI
	if fI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	if C == 0 {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto X
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fK
	if fK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	if D == 0 {
		goto Y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	fN = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	q = *(*int32)(unsafe.Add(a, uint32(fN)))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(fN))) = cC
	if q == cC {
		goto bN
	}
	jj = m.G5
	if q != jj {
		goto bO
	}
bN:
	if q == 0 {
		goto Z
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		goto Z
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	fS = 0
	aM = fS
	aN = fS
	fT = cC
bP:
	Fn10081(m, aK, b+244, b+240, b+236)
	a = m.M
	if A == 0 {
		goto aa
	}
	fU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fU {
		goto aa
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fV
	if fV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	fW = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fT
	if bB == 0 {
		goto ab
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fX {
		goto ab
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fY
	if fY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	if aN == 0 {
		goto ac
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fZ {
		goto ac
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f0
	if f0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ac:
	if aM == 0 {
		goto ad
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		goto ad
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+236))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bD == 0 {
		goto aJ
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if jk == ag {
		goto aJ
	}
	jl = m.Env.PyException_SetTraceback(m, bD, ag)
	a = m.M
aJ:
	bE = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bD
	if bE == 0 {
		goto ae
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f3 {
		goto ae
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f4
	if f4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ae:
	if bC == 0 {
		goto af
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f5 {
		goto af
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f6
	if f6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
af:
	if ag == 0 {
		goto ag
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f7 {
		goto ag
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f8
	if f8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cF
	aO = aH
	aP = aI
	aQ = aJ
	goto h
bI:
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+84))
	if -1 < h3 {
		goto j
	}
	if -1 < d4 {
		goto j
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if h4&1073741824 == 0 {
		goto j
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if h5&64 == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if ci == 0 {
		goto bQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if 1 <= d5 {
		goto bR
	}
	aO = 0
	aP = W
	aQ = n
	goto h
j:
	h8 = m.Env.PyErr_GivenExceptionMatches(m, Q, w)
	a = m.M
	cl = h8
	goto aI
bQ:
	ck = Q
bS:
	if ck == 0 {
		goto bT
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ck)+128))
	if d8 == w {
		goto U
	}
	ck = d8
	goto bS
bR:
	d6 = d5
	cj = ci + 16
bU:
	h6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if h6 == w {
		goto U
	}
	d7 = d6 + -1
	if d7 != 0 {
		d6 = d7
		cj = cj + 4
		goto bU
	}
	aO = 0
	aP = W
	aQ = n
	goto h
bT:
	h7 = m.G18
	cl = base.B2i32(w == h7)
	goto aI
bK:
	id = m.G9
	ie = m.Env.PyObject_SetAttr(m, o, eb, id)
	a = m.M
	ed = ie
	goto bL
bM:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aK
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aK:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aB != 0 {
		goto bV
	}
	eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eg + 11700
	ig = m.G13
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, eg+57119, b)
	a = m.M
	ej = 0
bW:
	by = ej
	bz = 1475
ah:
	af = 0
	A = af
	B = by
	aH = af
	C = af
	D = af
	aI = af
	E = af
	aJ = bz
	goto i
aL:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj != 0 {
		goto bX
	}
	er = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = er + 7212
	iA = m.G13
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, er+57119, b+16)
	a = m.M
	aF = 0
	aG = 1480
k:
	fA = 0
	fB = aF
	fC = fA
	fD = fA
	fE = aG
bY:
	cB = 0
	A = cB
	B = fB
	aH = p
	C = cB
	D = fC
	aI = cB
	E = fD
	aJ = fE
	goto i
aM:
	iw = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[418])))
	ix = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if eq == 0 {
		goto bZ
	}
	iy = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, k, ep)
	a = m.M
	co = iy
b0:
	if co != 0 {
		p = co
		goto aL
	}
	by = 0
	bz = 1478
	goto ah
b1:
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ek {
		goto aN
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = el
	if el != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aN:
	io = m.G5
	if Y == io {
		goto aM
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bi != 0 {
		goto b2
	}
	em = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = em + 11700
	ip = m.G13
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, em+57119, b+96)
	a = m.M
	by = cm
	bz = 1476
	goto ah
bV:
	ij = m.G5
	if aB == ij {
		goto aM
	}
	ik = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[419])))
	il = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if ei == 0 {
		goto b3
	}
	im = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, aB, eh)
	a = m.M
	Y = im
b4:
	cm = 0
	if Y != 0 {
		goto b1
	}
	ej = cm
	goto bW
b3:
	in = m.Env.PyObject_GetAttr(m, aB, eh)
	a = m.M
	Y = in
	goto b4
b2:
	is = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[419])))
	it = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if eo == 0 {
		goto b5
	}
	iu = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, bi, en)
	a = m.M
	cn = iu
b6:
	if cn != 0 {
		p = cn
		goto aL
	}
	by = cm
	bz = 1476
	goto ah
b5:
	iv = m.Env.PyObject_GetAttr(m, bi, en)
	a = m.M
	cn = iv
	goto b6
bZ:
	iz = m.Env.PyObject_GetAttr(m, k, ep)
	a = m.M
	co = iz
	goto b0
bX:
	es = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < es {
		x = bj
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = es + 1
	iD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = iD
b7:
	iE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iF = m.G21
	if iE == iF {
		goto b8
	}
	Z = x
	R = 0
	ex = -2147483647
	ey = b + 208 | 4
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = R
	iG = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = p
	ez = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iH
	S = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[421])))
	if S == 0 {
		eI = Z
		eJ = R
		goto ca
	}
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eA + 1
cb:
	bk = m.Env.PyObject_Vectorcall(m, Z, ey, ex, S)
	a = m.M
	if R == 0 {
		goto ai
	}
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eB {
		goto ai
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eC
	if eC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	eD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eD {
		goto aO
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eE
	if eE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	eF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eF {
		goto aP
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eG
	if eG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	if bk != 0 {
		goto cc
	}
	eH = 0
	eI = eH
	eJ = eH
ca:
	fB = eI
	fC = eJ
	fD = 0
	fE = 1480
	goto bY
b8:
	cp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	et = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < et {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = et + 1
cd:
	eu = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eu {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eu + 1
ce:
	ev = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ev {
		goto aQ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ew
	if ew != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	Z = cp
	R = cq
	ex = 2
	ey = b + 208
	goto b9
cc:
	eK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eK {
		goto aR
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eL
	if eL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aR:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC != 0 {
		goto cf
	}
	eM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eM + 11700
	iI = m.G13
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, eM+57119, b+32)
	a = m.M
	eP = 0
cg:
	aF = eP
	aG = 1483
	goto k
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bn != 0 {
		goto ch
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eX + 36696
	i2 = m.G13
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_Format(m, i3, eX+57119, b+64)
	a = m.M
	eY = 0
	ac = eY
	ad = eY
	ae = 1488
c:
	cA = 0
	A = cA
	B = ac
	aH = p
	C = cA
	D = cA
	aI = h
	E = ad
	aJ = ae
	goto i
aS:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bm != 0 {
		goto ci
	}
	eV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eV + 44472
	iY = m.G13
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, eV+57119, b+48)
	a = m.M
	aF = 0
	aG = 1486
	goto k
cj:
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eQ {
		goto aT
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eR
	if eR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aT:
	iQ = m.G5
	if aa == iQ {
		goto aS
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bl != 0 {
		goto ck
	}
	eS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eS + 11700
	iR = m.G13
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, eS+57119, b+80)
	a = m.M
	aF = cr
	aG = 1484
	goto k
cf:
	iL = m.G5
	if aC == iL {
		goto aS
	}
	iM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[54])))
	iN = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if eO == 0 {
		goto cl
	}
	iO = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, aC, eN)
	a = m.M
	aa = iO
cm:
	cr = 0
	if aa != 0 {
		goto cj
	}
	eP = cr
	goto cg
cl:
	iP = m.Env.PyObject_GetAttr(m, aC, eN)
	a = m.M
	aa = iP
	goto cm
ck:
	iU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[54])))
	iV = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eU == 0 {
		goto cn
	}
	iW = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, bl, eT)
	a = m.M
	cs = iW
co:
	if cs != 0 {
		h = cs
		goto aj
	}
	aF = cr
	aG = 1484
	goto k
cn:
	iX = m.Env.PyObject_GetAttr(m, bl, eT)
	a = m.M
	cs = iX
	goto co
ci:
	eW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eW {
		h = bm
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eW + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = i1
	goto aj
ch:
	eZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eZ {
		y = bn
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eZ + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	y = i5
cp:
	i6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i7 = m.G21
	if i6 == i7 {
		goto cq
	}
	z = 0
	bo = -2147483648
	T = y
	bp = aY
ak:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = z
	i = Fn10092(m, T, bp, bo)
	a = m.M
	if z == e4 {
		goto al
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e5 {
		goto al
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e6
	if e6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	e7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e7 {
		goto aU
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e8
	if e8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	cv = 0
	ab = 1488
	if i != 0 {
		goto cr
	}
	ac = cv
	ad = 0
	ae = ab
	goto c
cq:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = e0 + 1
cs:
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e1 + 1
ct:
	ct = 1
	cu = b + 208
	e2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e2 {
		z = aE
		bo = ct
		T = aD
		bp = cu
		goto ak
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e3
	if e3 != 0 {
		z = aE
		bo = ct
		T = aD
		bp = cu
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	z = aE
	bo = ct
	T = aD
	bp = cu
	goto ak
cr:
	i8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i9 = m.G31
	if i8 != i9 {
		goto cu
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if e9 <= 1073741823 {
		goto cv
	}
	g = i
am:
	jb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(jb)+64))
	if fd == 0 {
		goto cw
	}
	jc = m.G1
	jd = m.Env.Py_EnterRecursiveCall(m, jc+11065)
	a = m.M
	if jd != 0 {
		ac = cv
		ad = g
		ae = ab
		goto c
	}
	cy = 0
	fe = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, h, g, cy)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fe != 0 {
		br = fe
		goto aV
	}
	je = m.Env.PyErr_Occurred(m)
	a = m.M
	if je != 0 {
		ac = cy
		ad = g
		ae = ab
		goto c
	}
	jf = m.G1
	jg = m.G19
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	m.Env.PyErr_SetString(m, jh, jf+43629)
	a = m.M
	ac = cy
	ad = g
	ae = ab
	goto c
aW:
	if 1073741823 < cx {
		g = bq
		goto am
	}
	fc = cx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fc
	if fc != 0 {
		g = bq
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = bq
	goto am
cu:
	fb = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if fb != 0 {
		goto cx
	}
	cw = 0
	A = cw
	B = cv
	aH = p
	C = i
	D = cw
	aI = h
	E = cw
	aJ = ab
	goto i
cv:
	fa = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	cx = fa
	bq = i
	goto aW
cx:
	ja = *(*int32)(unsafe.Add(a, uint32(i)))
	cx = ja
	bq = fb
	goto aW
aV:
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fg {
		goto aX
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fh
	if fh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	fi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fi {
		goto aY
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fj
	if fj != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aY:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bs == 0 {
		goto an
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
an:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fm
	bt = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bt == fm {
		goto ao
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fn {
		goto ao
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fo
	if fo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ao:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fp
	bu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bu == fp {
		goto ap
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fq {
		goto ap
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ap:
	fs = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(fs)))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ji
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ft
	bw = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bv == ft {
		goto aq
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aq:
	if bx == 0 {
		goto ar
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fw {
		goto ar
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fx
	if fx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ar:
	if bw == 0 {
		ai = l
		aj = p
		F = f
		ak = h
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fy {
		ai = l
		aj = p
		F = f
		ak = h
		goto b
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz
	if fz != 0 {
		ai = l
		aj = p
		F = f
		ak = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ai = l
	aj = p
	F = f
	ak = h
	goto b
cw:
	cz = 0
	ff = m.Env.PyObject_Call(m, h, g, cz)
	a = m.M
	if ff == cz {
		ac = cz
		ad = g
		ae = ab
		goto c
	}
	br = ff
	goto aV
bO:
	cD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fQ {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fQ + 1
cy:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aL != 0 {
		goto cz
	}
	cE = 0
aZ:
	aM = cE
	aN = cD
	fT = q
	goto bP
cz:
	fR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fR {
		cE = aL
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fR + 1
	cE = aL
	goto aZ
a7:
	cH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gt {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gt + 1
cA:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aS != 0 {
		goto cB
	}
	cI = 0
a0:
	aT = cI
	aU = cH
	gw = r
	goto a8
cB:
	gu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gu {
		cI = aS
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gu + 1
	cI = aS
	goto a0
}
